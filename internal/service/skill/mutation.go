package skill

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"

	"github.com/lyonmu/kaguya/internal/agent/skills"
	"github.com/lyonmu/kaguya/internal/agent/workspace"
	"github.com/lyonmu/kaguya/internal/db"
	dto "github.com/lyonmu/kaguya/internal/dto/skill"
	"github.com/lyonmu/kaguya/internal/service/project"
)

var (
	ErrReadOnly = errors.New("shared skill source is read-only")
	ErrConflict = errors.New("skill package was changed or already exists")
	ErrQuota    = errors.New("skill package exceeds copy limits")
	ErrRemoval  = errors.New("skill was disabled but could not be removed")
)

const (
	maxCopyFiles     = 256
	maxCopyFileBytes = 8 << 20
	maxCopyBytes     = 32 << 20
)

func (s Service) SetEnabled(ctx context.Context, projectID, id string, enabled bool) (dto.Item, error) {
	e, snapshot, err := s.find(ctx, projectID, id)
	if err != nil {
		return dto.Item{}, err
	}
	unlock := project.LockWorkspaceMutation(projectID)
	defer unlock()
	if err := revalidate(ctx, e); err != nil {
		return dto.Item{}, err
	}
	if enabled {
		if e.Invalid {
			return dto.Item{}, skills.ErrInvalid
		}
		if _, err = e.ReadDocument(ctx); err != nil {
			return dto.Item{}, err
		}
	}
	if err := setState(ctx, db.EntClient, e, enabled); err != nil {
		return dto.Item{}, err
	}
	// Refresh the states, including concurrent changes to inherited sources.
	snapshot.Enabled, err = loadStates(ctx, db.EntClient, snapshot.Entries)
	if err != nil {
		return dto.Item{}, err
	}
	snapshot.Effective = skills.Effective(snapshot.Entries, snapshot.Enabled)
	return indexEffective(snapshot).item(e), nil
}

func (s Service) Create(ctx context.Context, req dto.CreateReq) (dto.Item, error) {
	source := skills.Source(req.Source)
	if (source == skills.Project) != (req.ProjectID != "") || source != skills.User && source != skills.Project {
		if source == skills.Shared {
			return dto.Item{}, ErrReadOnly
		}
		return dto.Item{}, ErrScope
	}
	var manifest []byte
	var origin *os.Root
	var err error
	switch req.Operation {
	case "create":
		if req.SourceID != "" {
			return dto.Item{}, ErrScope
		}
		manifest, err = skills.NewDocument(req.Name, req.Description, req.Body)
	case "copy":
		if req.Name != "" || req.Description != "" || req.Body != "" {
			return dto.Item{}, ErrScope
		}
		var e skills.Entry
		e, _, err = s.find(ctx, "", req.SourceID)
		if err != nil {
			return dto.Item{}, err
		}
		if e.Invalid || e.Root.Source == source {
			return dto.Item{}, skills.ErrInvalid
		}
		var doc skills.Document
		doc, err = e.ReadDocument(ctx)
		if err != nil {
			return dto.Item{}, err
		}
		req.Name = doc.Name
		manifest = []byte(doc.Text)
		origin, err = e.Open()
		if err == nil {
			defer origin.Close()
		}
	default:
		return dto.Item{}, ErrScope
	}
	if err != nil {
		return dto.Item{}, err
	}

	dest, parent, scope, err := openDestination(ctx, req.ProjectID, source)
	if err != nil {
		return dto.Item{}, err
	}
	defer parent.Close()
	stageName := ".kaguya-stage-" + rand.Text()
	if err := parent.Mkdir(stageName, 0700); err != nil {
		return dto.Item{}, err
	}
	stage, stageInfo, err := openPackageDirectory(parent, stageName)
	if err != nil {
		return dto.Item{}, err
	}
	defer func() {
		stage.Close()
		removeOwnedDirectory(parent, stageName, stageInfo)
	}()
	if origin != nil {
		if err := copyPackage(ctx, origin, stage, ".", &copyQuota{files: 1, bytes: int64(len(manifest))}, true); err != nil {
			return dto.Item{}, err
		}
	}
	if err := writeFile(stage, skills.Manifest, manifest); err != nil {
		return dto.Item{}, err
	}

	if err := publish(ctx, dest, scope, stage, req.Name); err != nil {
		return dto.Item{}, err
	}
	result, _, err := s.find(ctx, req.ProjectID, dest.Entry(req.Name).ID)
	if err != nil {
		return dto.Item{}, err
	}
	return dto.Item{Candidate: candidate(result), ProjectID: result.ProjectID, Status: "disabled", CanDelete: true}, nil
}

func openDestination(ctx context.Context, projectID string, source skills.Source) (skills.Root, *os.Root, skills.Scope, error) {
	unlock := project.LockWorkspaceMutation(projectID)
	defer unlock()
	scope, err := currentScope(ctx, projectID)
	if err != nil {
		return skills.Root{}, nil, skills.Scope{}, err
	}
	root, open, err := scope.OpenWritableRoot(source)
	return root, open, scope, err
}

func publish(ctx context.Context, dest skills.Root, scope skills.Scope, stage *os.Root, name string) error {
	unlock := project.LockWorkspaceMutation(scope.ProjectID)
	defer unlock()
	current, err := currentScope(ctx, scope.ProjectID)
	if err != nil {
		return err
	}
	if current != scope {
		return ErrConflict
	}
	parent, err := dest.Open()
	if err != nil {
		return err
	}
	defer parent.Close()
	if err := parent.Mkdir(name, 0700); err != nil {
		if errors.Is(err, fs.ErrExist) {
			return ErrConflict
		}
		return err
	}
	target, identity, err := openPackageDirectory(parent, name)
	if err != nil {
		return err
	}
	defer target.Close()
	finished := false
	defer func() {
		if !finished {
			removeOwnedDirectory(parent, name, identity)
		}
	}()
	if err := writeFile(target, skills.InstallMarker, nil); err != nil {
		return err
	}
	if err := copyPackage(ctx, stage, target, ".", &copyQuota{}, false); err != nil {
		return err
	}
	if err := setState(ctx, db.EntClient, dest.Entry(name), false); err != nil {
		return err
	}
	currentInfo, err := parent.Lstat(name)
	if err != nil || !os.SameFile(identity, currentInfo) {
		return ErrConflict
	}
	if err := target.Remove(skills.InstallMarker); err != nil {
		return err
	}
	finished = true
	return nil
}

func (s Service) Delete(ctx context.Context, projectID, id, revision string) (dto.DeleteResp, error) {
	e, _, err := s.find(ctx, projectID, id)
	if err != nil {
		return dto.DeleteResp{}, err
	}
	if !e.CanDelete() {
		return dto.DeleteResp{}, ErrReadOnly
	}
	parent, removed, err := remove(ctx, e, revision)
	if err != nil {
		return dto.DeleteResp{}, err
	}
	defer parent.Close()
	return dto.DeleteResp{Removed: true, CleanupFailed: parent.RemoveAll(removed) != nil}, nil
}

// remove publishes removal under the mutation gate, then lets the caller clean up
// the quarantined package without holding up operations for the same project.
func remove(ctx context.Context, e skills.Entry, revision string) (*os.Root, string, error) {
	unlock := project.LockWorkspaceMutation(e.ProjectID)
	defer unlock()
	if err := revalidate(ctx, e); err != nil {
		return nil, "", err
	}
	doc, err := e.ReadDocument(ctx)
	if err != nil && doc.Revision == "" {
		return nil, "", err
	}
	if revision == "" || revision != doc.Revision {
		return nil, "", ErrConflict
	}
	parent, err := e.Root.Open()
	if err != nil {
		return nil, "", err
	}
	if err := setState(ctx, db.EntClient, e, false); err != nil {
		parent.Close()
		return nil, "", err
	}
	removed := ".kaguya-removed-" + rand.Text()
	if err := parent.Mkdir(removed, 0700); err != nil {
		parent.Close()
		return nil, "", ErrRemoval
	}
	if err := e.Revalidate(); err != nil {
		_ = parent.Remove(removed)
		parent.Close()
		return nil, "", ErrRemoval
	}
	if err := parent.Rename(e.Directory, filepath.Join(removed, "package")); err != nil {
		_ = parent.Remove(removed)
		parent.Close()
		return nil, "", ErrRemoval
	}
	return parent, removed, nil
}

func revalidate(ctx context.Context, entry skills.Entry) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if entry.ProjectID != "" {
		scope, err := currentScope(ctx, entry.ProjectID)
		if err != nil {
			return err
		}
		if filepath.Join(scope.ProjectPath, entry.Root.Name) != entry.Root.Path() {
			return ErrConflict
		}
	}
	if err := entry.Revalidate(); isChanged(err) {
		return ErrConflict
	} else {
		return err
	}
}

func currentScope(ctx context.Context, projectID string) (skills.Scope, error) {
	var root string
	var err error
	if projectID != "" {
		root, err = (&project.ProjectSvc{}).Workspace(ctx, projectID)
		if err != nil {
			return skills.Scope{}, err
		}
	}
	return makeScope(projectID, root)
}

func openPackageDirectory(parent *os.Root, name string) (*os.Root, fs.FileInfo, error) {
	identity, err := parent.Lstat(name)
	if err != nil {
		return nil, nil, err
	}
	if !identity.IsDir() {
		return nil, nil, ErrConflict
	}
	root, err := parent.OpenRoot(name)
	if err != nil {
		return nil, nil, err
	}
	info, err := root.Stat(".")
	if err != nil || !os.SameFile(identity, info) {
		root.Close()
		return nil, nil, errors.Join(ErrConflict, err)
	}
	return root, identity, nil
}

func removeOwnedDirectory(parent *os.Root, name string, identity fs.FileInfo) {
	current, err := parent.Lstat(name)
	if err == nil && os.SameFile(identity, current) {
		_ = parent.RemoveAll(name)
	}
}

func writeFile(root *os.Root, name string, data []byte) error {
	f, err := root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	return errors.Join(err, f.Close())
}

type copyQuota struct {
	dirs, files int
	bytes       int64
}

func copyPackage(ctx context.Context, from, to *os.Root, dir string, quota *copyQuota, excludeManifest bool) error {
	quota.dirs++
	if quota.dirs > maxCopyFiles || len(dir) > 1024 {
		return ErrQuota
	}
	f, err := from.Open(".")
	if err != nil {
		return err
	}
	defer f.Close()
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		entries, readErr := f.ReadDir(32)
		for _, entry := range entries {
			name := path.Join(dir, entry.Name())
			if name == skills.Manifest && excludeManifest {
				continue
			}
			if entry.IsDir() {
				if err := to.Mkdir(name, 0700); err != nil {
					return err
				}
				// Bind the child as a directory. Opening its path as a file
				// could wait on a FIFO substituted after enumeration.
				child, _, err := openPackageDirectory(from, entry.Name())
				if err != nil {
					return err
				}
				err = copyPackage(ctx, child, to, name, quota, excludeManifest)
				child.Close()
				if err != nil {
					return err
				}
			} else if err := copyFile(from, to, name, entry, quota); err != nil {
				return err
			}
		}
		if errors.Is(readErr, io.EOF) {
			return nil
		}
		if readErr != nil {
			return readErr
		}
	}
}

func copyFile(from, to *os.Root, name string, entry fs.DirEntry, quota *copyQuota) error {
	quota.files++
	if quota.files > maxCopyFiles || len(name) > 1024 {
		return ErrQuota
	}
	expected, err := entry.Info()
	if err != nil {
		return err
	}
	if !expected.Mode().IsRegular() {
		return fmt.Errorf("%w: Skill 包只能复制普通文件和目录", skills.ErrInvalid)
	}
	input, info, err := workspace.OpenRegular(from, entry.Name())
	if err != nil {
		return err
	}
	defer input.Close()
	if !os.SameFile(expected, info) {
		return ErrConflict
	}
	limit := min(int64(maxCopyFileBytes), maxCopyBytes-quota.bytes)
	if info.Size() > limit {
		return ErrQuota
	}
	output, err := to.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600|info.Mode().Perm()&0100)
	if err != nil {
		return err
	}
	n, err := io.Copy(output, io.LimitReader(input, limit+1))
	if err = errors.Join(err, output.Close()); err != nil {
		return err
	}
	if n > limit {
		return ErrQuota
	}
	after, err := input.Stat()
	if err != nil {
		return err
	}
	if n != info.Size() || info.Size() != after.Size() || !info.ModTime().Equal(after.ModTime()) {
		return ErrConflict
	}
	quota.bytes += n
	return nil
}
