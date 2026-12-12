package skill

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lyonmu/kaguya/internal/agent/skills"
	"github.com/lyonmu/kaguya/internal/config"
	"github.com/lyonmu/kaguya/internal/db"
	_ "github.com/lyonmu/kaguya/internal/ent/runtime"
)

func setupSkillDB(t *testing.T) config.DatabaseConfig {
	t.Helper()
	home, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	cfg := config.DatabaseConfig{Path: filepath.Join(home, "skills.db"), KeyFile: filepath.Join(home, "key")}
	if err := os.WriteFile(cfg.KeyFile, []byte(strings.Repeat("34", 32)+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := cfg.EnsureSQLiteDatabase(); err != nil {
		t.Fatal(err)
	}
	prior := db.EntClient
	db.EntClient, err = db.InitSQLite(&cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = db.EntClient.Close()
		db.EntClient = prior
	})
	return cfg
}

func TestSkillStateSurvivesRestartAndFallsBack(t *testing.T) {
	cfg := setupSkillDB(t)
	for _, root := range []string{".agents/skills", ".kaguya/skills"} {
		dir := filepath.Join(filepath.Dir(cfg.Path), root, "review")
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
		raw, err := skills.NewDocument("review", "Check changes", "Review the diff.")
		if err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(filepath.Join(dir, skills.Manifest), raw, 0600); err != nil {
			t.Fatal(err)
		}
	}
	ctx := t.Context()
	snapshot, err := (Service{}).Discover(ctx, "")
	if err != nil || len(snapshot.Entries) != 2 || len(snapshot.Effective) != 1 || snapshot.Effective[0].Root.Source != skills.User {
		t.Fatalf("default snapshot=%+v err=%v", snapshot, err)
	}
	for _, entry := range snapshot.Entries {
		if !snapshot.Enabled[entry.ID] {
			t.Fatalf("expected both sources enabled: %+v", entry)
		}
	}
	if n, err := db.EntClient.KaguyaSkillState.Query().Count(ctx); err != nil || n != 0 {
		t.Fatalf("discovery wrote %d states: %v", n, err)
	}
	user := snapshot.Effective[0]
	if _, err := (Service{}).SetEnabled(ctx, "", user.ID, false); err != nil {
		t.Fatal(err)
	}
	if err := db.EntClient.Close(); err != nil {
		t.Fatal(err)
	}
	db.EntClient, err = db.InitSQLite(&cfg)
	if err != nil {
		t.Fatal(err)
	}
	snapshot, err = (Service{}).Discover(ctx, "")
	if err != nil || snapshot.Enabled[user.ID] || len(snapshot.Effective) != 1 || snapshot.Effective[0].Root.Source != skills.Shared {
		t.Fatalf("reopened fallback snapshot=%+v err=%v", snapshot, err)
	}
	item, err := (Service{}).SetEnabled(ctx, "", user.ID, true)
	if err != nil || !item.Enabled || item.Status != "active" || item.Fallback == nil || item.Fallback.ID != snapshot.Effective[0].ID {
		t.Fatalf("re-enabled item=%+v err=%v", item, err)
	}
}

func TestDiscoveredProjectSkillBecomesAvailableWhenValid(t *testing.T) {
	cfg := setupSkillDB(t)
	ctx := t.Context()
	workspace := filepath.Join(filepath.Dir(cfg.Path), "project")
	dir := filepath.Join(workspace, ".skill", "review")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	manifest := filepath.Join(dir, skills.Manifest)
	if err := os.WriteFile(manifest, []byte("no front matter"), 0600); err != nil {
		t.Fatal(err)
	}
	snapshot, err := (Service{}).DiscoverWorkspace(ctx, "1", workspace)
	if err != nil || len(snapshot.Entries) != 1 || !snapshot.Entries[0].Invalid || snapshot.Enabled[snapshot.Entries[0].ID] || len(snapshot.Effective) != 0 {
		t.Fatalf("invalid package=%+v err=%v", snapshot, err)
	}
	doc, err := skills.NewDocument("review", "Check changes", "Review the diff.")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(manifest, doc, 0600); err != nil {
		t.Fatal(err)
	}
	snapshot, err = (Service{}).DiscoverWorkspace(ctx, "1", workspace)
	if err != nil || len(snapshot.Effective) != 1 || snapshot.Effective[0].Root.Source != skills.Project {
		t.Fatalf("discovered project skill=%+v err=%v", snapshot, err)
	}
}
