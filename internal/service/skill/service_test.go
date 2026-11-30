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
	if err != nil || len(snapshot.Entries) != 2 || len(snapshot.Effective) != 0 {
		t.Fatalf("default snapshot=%+v err=%v", snapshot, err)
	}
	for _, entry := range snapshot.Entries {
		if err := setState(ctx, db.EntClient, entry, true); err != nil {
			t.Fatal(err)
		}
	}
	if err := db.EntClient.Close(); err != nil {
		t.Fatal(err)
	}
	db.EntClient, err = db.InitSQLite(&cfg)
	if err != nil {
		t.Fatal(err)
	}
	snapshot, err = (Service{}).Discover(ctx, "")
	if err != nil || len(snapshot.Effective) != 1 || snapshot.Effective[0].Root.Source != skills.User {
		t.Fatalf("reopened snapshot=%+v err=%v", snapshot, err)
	}
	if err := setState(ctx, db.EntClient, snapshot.Effective[0], false); err != nil {
		t.Fatal(err)
	}
	snapshot, err = (Service{}).Discover(ctx, "")
	if err != nil || len(snapshot.Effective) != 1 || snapshot.Effective[0].Root.Source != skills.Shared {
		t.Fatalf("fallback snapshot=%+v err=%v", snapshot, err)
	}
}
