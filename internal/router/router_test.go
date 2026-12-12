package router

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/lyonmu/kaguya/internal/config"
	"github.com/lyonmu/kaguya/internal/db"
	dtoskill "github.com/lyonmu/kaguya/internal/dto/skill"
	_ "github.com/lyonmu/kaguya/internal/ent/runtime"
	"github.com/lyonmu/kaguya/internal/global"
	"go.uber.org/zap"
)

// 已删除的接口必须返回 404，不能经 SPA fallback 返回 200 HTML。
func TestRemovedRoutesReturnNotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)
	originalPrefix, originalLogger := global.Cfg.RouterPrefix, global.Logger
	global.Cfg.RouterPrefix = "/kaguya/api"
	global.Logger = zap.NewNop()
	t.Cleanup(func() { global.Cfg.RouterPrefix, global.Logger = originalPrefix, originalLogger })

	engine := gin.New()
	InitRouter(engine)

	for _, target := range []string{"/kaguya/api/v1/memory/pages", "/kaguya/api/v1/memory/compile", "/kaguya/api/v1/chat/ws", "/kaguya/api/v1/system/info/tls"} {
		request := httptest.NewRequest(http.MethodGet, target, nil)
		request.Header.Set("Accept", "text/html")
		response := httptest.NewRecorder()
		engine.ServeHTTP(response, request)
		if response.Code != http.StatusNotFound {
			t.Fatalf("%s status=%d body=%s", target, response.Code, response.Body)
		}
	}
}

func TestSkillManagementRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	cfg := config.DatabaseConfig{Path: filepath.Join(home, "data.db"), KeyFile: filepath.Join(home, "key")}
	if err := os.WriteFile(cfg.KeyFile, []byte(strings.Repeat("34", 32)+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := cfg.EnsureSQLiteDatabase(); err != nil {
		t.Fatal(err)
	}
	client, err := db.InitSQLite(&cfg)
	if err != nil {
		t.Fatal(err)
	}
	prefix, logger, previous := global.Cfg.RouterPrefix, global.Logger, db.EntClient
	global.Cfg.RouterPrefix, global.Logger, db.EntClient = "/kaguya/api", zap.NewNop(), client
	t.Cleanup(func() {
		global.Cfg.RouterPrefix, global.Logger, db.EntClient = prefix, logger, previous
		_ = client.Close()
	})
	engine := gin.New()
	InitRouter(engine)
	call := func(method, slug, body, revision string, out any) {
		t.Helper()
		request := httptest.NewRequest(method, "/kaguya/api/v1/skills"+slug, strings.NewReader(body))
		request.Header.Set("Content-Type", "application/json")
		if revision != "" {
			request.Header.Set("If-Match", "\""+revision+"\"")
		}
		response := httptest.NewRecorder()
		engine.ServeHTTP(response, request)
		var envelope struct {
			Code int
			Data json.RawMessage
		}
		if err := json.Unmarshal(response.Body.Bytes(), &envelope); err != nil || response.Code != 200 || envelope.Code != 100000 {
			t.Fatalf("%s %s status=%d body=%s err=%v", method, slug, response.Code, response.Body, err)
		}
		if err := json.Unmarshal(envelope.Data, out); err != nil {
			t.Fatal(err)
		}
	}
	var item dtoskill.Item
	call(http.MethodPost, "", `{"operation":"create","source":"user","name":"test-skill","description":"A test","body":"Instructions"}`, "", &item)
	if item.ID == "" || !item.Enabled || item.Status != "active" {
		t.Fatalf("created=%+v", item)
	}
	var effective dtoskill.EffectiveResp
	call(http.MethodGet, "/effective", "", "", &effective)
	if len(effective.Items) != 1 || effective.Items[0].ID != item.ID {
		t.Fatalf("effective=%+v", effective)
	}
	call(http.MethodPut, "/"+item.ID+"/state", `{"enabled":false}`, "", &item)
	var preview dtoskill.DetailResp
	call(http.MethodGet, "/"+item.ID, "", "", &preview)
	if preview.Enabled || !strings.Contains(preview.Document, "Instructions") {
		t.Fatalf("preview=%+v", preview)
	}
	call(http.MethodGet, "/effective", "", "", &effective)
	if len(effective.Items) != 0 {
		t.Fatalf("disabled skill still effective: %+v", effective)
	}
	call(http.MethodPut, "/"+item.ID+"/state", `{"enabled":true}`, "", &item)
	if !item.Enabled || item.Status != "active" {
		t.Fatalf("re-enabled=%+v", item)
	}
	var deleted dtoskill.DeleteResp
	call(http.MethodDelete, "/"+item.ID, "", preview.Revision, &deleted)
	if !deleted.Removed {
		t.Fatalf("deleted=%+v", deleted)
	}
}
