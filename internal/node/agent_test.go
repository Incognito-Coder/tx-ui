package node

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"x-ui/internal/util/json_util"
	"x-ui/xray"
)

func TestNewAgentPortScopedDataDir(t *testing.T) {
	base := t.TempDir()
	t.Setenv("XUI_DB_FOLDER", base)

	// Fresh install on default port uses port-scoped node-62050
	aDefault := NewAgent(AgentConfig{Port: 62050})
	if filepath.Base(aDefault.cfg.DataDir) != "node-62050" {
		t.Fatalf("fresh port 62050 DataDir base = %q, want \"node-62050\"", aDefault.cfg.DataDir)
	}

	// Custom port always isolates into node-<port> even if legacy node dir exists
	legacyDir := filepath.Join(base, "node")
	if err := os.MkdirAll(legacyDir, 0755); err != nil {
		t.Fatalf("mkdir legacy: %v", err)
	}
	aLegacy := NewAgent(AgentConfig{Port: 62050})
	if aLegacy.cfg.DataDir != legacyDir {
		t.Fatalf("port 62050 with existing legacy dir got %q, want %q", aLegacy.cfg.DataDir, legacyDir)
	}

	aCustom := NewAgent(AgentConfig{Port: 62051})
	if filepath.Base(aCustom.cfg.DataDir) != "node-62051" {
		t.Fatalf("custom port DataDir base = %q, want \"node-62051\"", aCustom.cfg.DataDir)
	}
	if !strings.HasSuffix(filepath.ToSlash(aCustom.xrayConfigFilePath()), "/node-62051/config.json") {
		t.Fatalf("unexpected xrayConfigFilePath: %s", aCustom.xrayConfigFilePath())
	}

	explicit := filepath.Join(t.TempDir(), "custom-dir")
	aExplicit := NewAgent(AgentConfig{Port: 62051, DataDir: explicit})
	if aExplicit.cfg.DataDir != explicit {
		t.Fatalf("explicit DataDir = %q, want %q", aExplicit.cfg.DataDir, explicit)
	}
}

func TestSanitizeNodeXrayConfigLogs(t *testing.T) {
	dataDir := t.TempDir()

	// Empty LogConfig should default error log into dataDir/xray-error.log
	cfgEmpty := &xray.Config{}
	sanitizeNodeXrayConfig(cfgEmpty, dataDir)
	var logMap map[string]interface{}
	if err := json.Unmarshal(cfgEmpty.LogConfig, &logMap); err != nil {
		t.Fatalf("unmarshal sanitized LogConfig: %v", err)
	}
	wantErrLog := filepath.Join(dataDir, "xray-error.log")
	if logMap["error"] != wantErrLog {
		t.Fatalf("default error log = %v, want %q", logMap["error"], wantErrLog)
	}

	// Relative error/access paths are isolated inside dataDir; "none" stays untouched
	cfgRelative := &xray.Config{
		LogConfig: json_util.RawMessage(`{"loglevel":"info","access":"none","error":"err.log"}`),
	}
	sanitizeNodeXrayConfig(cfgRelative, dataDir)
	logMap = nil
	if err := json.Unmarshal(cfgRelative.LogConfig, &logMap); err != nil {
		t.Fatalf("unmarshal relative LogConfig: %v", err)
	}
	if logMap["access"] != "none" {
		t.Fatalf("access = %v, want \"none\"", logMap["access"])
	}
	if logMap["error"] != filepath.Join(dataDir, "err.log") {
		t.Fatalf("relative error log = %v, want %q", logMap["error"], filepath.Join(dataDir, "err.log"))
	}
}

func TestReadLastLinesAndHandleLogs(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, "xray-error.log")
	var content strings.Builder
	for i := 1; i <= 10; i++ {
		content.WriteString("2026/12/01 line-" + string(rune('0'+i%10)) + "\n")
	}
	if err := os.WriteFile(logPath, []byte("l1\nl2\nl3\nl4\nl5\n"), 0644); err != nil {
		t.Fatalf("write test log: %v", err)
	}

	lines, err := readLastLines(logPath, 3, 128*1024)
	if err != nil {
		t.Fatalf("readLastLines failed: %v", err)
	}
	want := []string{"l3", "l4", "l5"}
	if !reflect.DeepEqual(lines, want) {
		t.Fatalf("readLastLines(3) = %v, want %v", lines, want)
	}

	agent := NewAgent(AgentConfig{
		Port:    62052,
		Token:   "secret-token",
		DataDir: dir,
	})

	req := httptest.NewRequest(http.MethodGet, "/api/node/logs?limit=2", nil)
	rec := httptest.NewRecorder()
	agent.handleLogs(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("handleLogs status = %d, want 200", rec.Code)
	}

	var resp LogsResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode LogsResponse: %v", err)
	}
	if resp.Source != "file" || resp.LogPath != logPath {
		t.Fatalf("unexpected log source/path: %+v", resp)
	}
	if !reflect.DeepEqual(resp.Lines, []string{"l4", "l5"}) {
		t.Fatalf("resp.Lines = %v, want [l4 l5]", resp.Lines)
	}

	// When log file does not exist and no process is started, handleLogs should return empty lines gracefully
	emptyDir := t.TempDir()
	agentNoLogs := NewAgent(AgentConfig{Port: 62053, Token: "t", DataDir: emptyDir})
	rec2 := httptest.NewRecorder()
	agentNoLogs.handleLogs(rec2, httptest.NewRequest(http.MethodGet, "/api/node/logs?count=20", nil))
	var resp2 LogsResponse
	if err := json.Unmarshal(rec2.Body.Bytes(), &resp2); err != nil {
		t.Fatalf("decode empty LogsResponse: %v", err)
	}
	if resp2.Source != "" || len(resp2.Lines) != 0 {
		t.Fatalf("expected empty source & 0 lines, got %+v", resp2)
	}
}
