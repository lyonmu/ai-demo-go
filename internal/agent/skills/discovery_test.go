package skills

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func putSkill(t *testing.T, root, dir, raw string) {
	t.Helper()
	pkg := filepath.Join(root, dir)
	if err := os.MkdirAll(pkg, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pkg, Manifest), []byte(raw), 0600); err != nil {
		t.Fatal(err)
	}
}

func TestDiscoveryPrecedenceAndProjectCase(t *testing.T) {
	home := t.TempDir()
	project := filepath.Join(home, "project")
	const doc = "---\nname: review\ndescription: Check changes\n---\nInstructions."
	putSkill(t, filepath.Join(project, ".Skill"), "review", doc)
	putSkill(t, filepath.Join(home, ".kaguya/skills"), "review", doc)
	putSkill(t, filepath.Join(home, ".agents/skills"), "review", doc)
	putSkill(t, filepath.Join(home, ".agents/skills"), "broken", "---\nname: bad\nname: duplicate\ndescription: broken\n---\n")
	scope := Scope{Home: home, ProjectID: "1", ProjectPath: project}
	catalog, err := Discover(t.Context(), scope)
	if err != nil || len(catalog.Entries) != 4 || len(catalog.Diagnostics) != 0 {
		t.Fatalf("entries=%+v diagnostics=%+v err=%v", catalog.Entries, catalog.Diagnostics, err)
	}
	if entry := catalog.Entries[0]; entry.RelativeDir != ".Skill/review" || entry.ProjectID != "1" {
		t.Fatalf("project spelling and scope: %+v", entry)
	}
	if !catalog.Entries[2].Invalid {
		t.Fatalf("duplicate name was accepted: %+v", catalog.Entries[2])
	}
	enabled := map[string]bool{}
	for _, entry := range catalog.Entries {
		enabled[entry.ID] = true
	}
	for _, source := range []Source{Project, User, Shared} {
		effective := Effective(catalog.Entries, enabled)
		if len(effective) != 1 || effective[0].Root.Source != source {
			t.Fatalf("want %s, got %+v", source, effective)
		}
		delete(enabled, effective[0].ID)
	}
	ordinary, err := Discover(t.Context(), Scope{Home: home})
	if err != nil || len(ordinary.Entries) != 3 {
		t.Fatalf("ordinary entries=%+v err=%v", ordinary.Entries, err)
	}
	// On a case-sensitive filesystem both names can exist; on APFS the test above
	// already checks that the shared directory has exactly one entry.
	if err := os.Mkdir(filepath.Join(project, ".skill"), 0700); err == nil {
		putSkill(t, filepath.Join(project, ".skill"), "review", doc)
		both, err := Discover(t.Context(), scope)
		if err != nil || len(both.Entries) != 5 || both.Entries[0].Root.Name != ".skill" || both.Entries[1].Root.Name != ".Skill" {
			t.Fatalf("both spellings: %+v err=%v", both.Entries, err)
		}
	} else if !errors.Is(err, os.ErrExist) {
		t.Fatal(err)
	}
}

func TestReadSkillPinsEntryAndLimitsResources(t *testing.T) {
	home := t.TempDir()
	parent := filepath.Join(home, ".kaguya/skills")
	putSkill(t, parent, "review", "\ufeff---\r\nname: review\r\ndescription: Check changes\r\n---\r\nInstructions.")
	pkg := filepath.Join(parent, "review")
	if err := os.WriteFile(filepath.Join(pkg, "notes.md"), []byte("notes"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(t.TempDir(), filepath.Join(pkg, "outside")); err != nil {
		t.Fatal(err)
	}
	catalog, err := Discover(t.Context(), Scope{Home: home})
	if err != nil || len(catalog.Entries) != 1 {
		t.Fatalf("catalog=%+v err=%v", catalog, err)
	}
	entry := catalog.Entries[0]
	doc, err := entry.ReadDocument(t.Context())
	if err != nil || doc.Body != "Instructions." || doc.Name != "review" || doc.Revision == "" {
		t.Fatalf("doc=%+v err=%v", doc, err)
	}
	if text, err := entry.ReadResource(t.Context(), "notes.md"); err != nil || text != "notes" {
		t.Fatalf("text=%s err=%v", text, err)
	}
	for _, path := range []string{"../review/notes.md", "outside/secret", "/etc/passwd", Manifest} {
		if _, err := entry.ReadResource(t.Context(), path); err == nil {
			t.Fatalf("resource accepted %q", path)
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := entry.ReadDocument(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancel: %v", err)
	}
	if err := os.Rename(filepath.Join(pkg, Manifest), filepath.Join(pkg, "old")); err != nil {
		t.Fatal(err)
	}
	putSkill(t, parent, "review", "---\nname: review\ndescription: replaced\n---\nNew.")
	if _, err := entry.ReadDocument(t.Context()); !errors.Is(err, ErrChanged) {
		t.Fatalf("replaced document: %v", err)
	}
}
