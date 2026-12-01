package controller

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"x-ui/internal/database"
	"x-ui/internal/web/service"
)

func TestServerControllerStatusHydratesWhenNilOrStale(t *testing.T) {
	dbDir := t.TempDir()
	t.Setenv("XUI_DB_FOLDER", dbDir)
	if err := database.InitDB(filepath.Join(dbDir, "x-ui.db")); err != nil {
		t.Fatalf("InitDB failed: %v", err)
	}
	t.Cleanup(func() {
		_ = database.CloseDB()
	})

	gin.SetMode(gin.TestMode)
	r := gin.New()
	ctrl := &ServerController{
		lastGetStatusTime: time.Now().Add(-time.Minute),
	}
	r.GET("/status", ctrl.status)

	// Case 1: lastStatus == nil triggers synchronous refresh before response
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/status", nil)
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /status code = %d, want 200", rec.Code)
	}

	var payload struct {
		Success bool            `json:"success"`
		Obj     *service.Status `json:"obj"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if !payload.Success || payload.Obj == nil {
		t.Fatalf("expected non-nil hydrated Status on first call, got: %s", rec.Body.String())
	}
	if payload.Obj.LogicalPro <= 0 {
		t.Fatalf("expected LogicalPro > 0 in hydrated status, got %d", payload.Obj.LogicalPro)
	}

	// Case 2: stale lastStatus (>10s old) refreshes synchronously on demand
	ctrl.statusMu.Lock()
	ctrl.lastStatus.T = time.Now().Add(-30 * time.Second)
	oldTime := ctrl.lastStatus.T
	ctrl.statusMu.Unlock()

	rec2 := httptest.NewRecorder()
	r.ServeHTTP(rec2, httptest.NewRequest(http.MethodGet, "/status", nil))
	if rec2.Code != http.StatusOK {
		t.Fatalf("second GET /status code = %d, want 200", rec2.Code)
	}
	ctrl.statusMu.RLock()
	newTime := ctrl.lastStatus.T
	ctrl.statusMu.RUnlock()
	if !newTime.After(oldTime) {
		t.Fatalf("expected stale status timestamp %v to be refreshed cleanly, still %v", oldTime, newTime)
	}
}
