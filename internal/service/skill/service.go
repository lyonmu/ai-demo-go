package skill

import (
	"context"
	"errors"
	"os"
	"path/filepath"

	"github.com/lyonmu/kaguya/internal/agent/skills"
	"github.com/lyonmu/kaguya/internal/db"
	"github.com/lyonmu/kaguya/internal/ent"
	"github.com/lyonmu/kaguya/internal/ent/kaguyaskillstate"
	"github.com/lyonmu/kaguya/internal/service/project"
)

var (
	ErrNotFound = errors.New("skill not found")
	ErrScope    = errors.New("invalid skill scope")
)

type Service struct{}

type Snapshot struct {
	skills.Catalog
	Enabled   map[string]bool
	Effective []skills.Entry
}

func (Service) Discover(ctx context.Context, projectID string) (Snapshot, error) {
	var path string
	var err error
	if projectID != "" {
		path, err = (&project.ProjectSvc{}).Workspace(ctx, projectID)
		if err != nil {
			return Snapshot{}, err
		}
	}
	return (Service{}).DiscoverWorkspace(ctx, projectID, path)
}

// DiscoverWorkspace accepts a workspace already resolved by the chat service.
func (Service) DiscoverWorkspace(ctx context.Context, projectID, path string) (Snapshot, error) {
	scope, err := makeScope(projectID, path)
	if err != nil {
		return Snapshot{}, err
	}
	catalog, err := skills.Discover(ctx, scope)
	if err != nil {
		return Snapshot{}, err
	}
	enabled, err := loadStates(ctx, db.EntClient, catalog.Entries)
	if err != nil {
		return Snapshot{}, err
	}
	return Snapshot{Catalog: catalog, Enabled: enabled, Effective: skills.Effective(catalog.Entries, enabled)}, nil
}

func makeScope(projectID, path string) (skills.Scope, error) {
	if (projectID == "") != (path == "") {
		return skills.Scope{}, ErrScope
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return skills.Scope{}, err
	}
	home, err = filepath.EvalSymlinks(home)
	if err != nil {
		return skills.Scope{}, err
	}
	return skills.Scope{Home: home, ProjectID: projectID, ProjectPath: path}, nil
}

func loadStates(ctx context.Context, client *ent.Client, entries []skills.Entry) (map[string]bool, error) {
	enabled := make(map[string]bool, len(entries))
	if len(entries) == 0 {
		return enabled, nil
	}
	ids := make([]string, len(entries))
	for i, entry := range entries {
		ids[i] = entry.ID
		enabled[entry.ID] = !entry.Invalid
	}
	// 有效包默认可用。扫描只读取停用记录，不为新发现的目录写入状态。
	rows, err := client.KaguyaSkillState.Query().
		Where(kaguyaskillstate.IDIn(ids...), kaguyaskillstate.Enabled(false)).
		Select(kaguyaskillstate.FieldID).All(ctx)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		enabled[row.ID] = false
	}
	return enabled, nil
}

func setState(ctx context.Context, client *ent.Client, entry skills.Entry, enabled bool) error {
	return client.KaguyaSkillState.Create().
		SetID(entry.ID).SetSource(kaguyaskillstate.Source(entry.Root.Source)).
		SetProjectID(entry.ProjectID).SetWorkspaceKey(entry.WorkspaceKey).SetRelativeDir(entry.RelativeDir).
		SetEnabled(enabled).OnConflictColumns(kaguyaskillstate.FieldID).UpdateEnabled().Exec(ctx)
}
