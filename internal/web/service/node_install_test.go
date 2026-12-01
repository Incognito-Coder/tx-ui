package service

import (
	"path/filepath"
	"strings"
	"testing"

	"x-ui/internal/database"
	"x-ui/internal/database/model"
)

func TestNodeServiceGetInstallDetailsPortScoped(t *testing.T) {
	dbDir := t.TempDir()
	t.Setenv("XUI_DB_FOLDER", dbDir)

	dbPath := filepath.Join(dbDir, "x-ui.db")
	if err := database.InitDB(dbPath); err != nil {
		t.Fatalf("InitDB failed: %v", err)
	}
	t.Cleanup(func() {
		_ = database.CloseDB()
	})

	svc := &NodeService{}
	nodeA, err := svc.CreateNode(&model.Node{
		Name:    "panel-a-eu",
		Address: "203.0.113.10",
		Port:    62050,
		Enable:  true,
	})
	if err != nil {
		t.Fatalf("CreateNode A failed: %v", err)
	}

	nodeB, err := svc.CreateNode(&model.Node{
		Name:    "panel-b-eu",
		Address: "203.0.113.10",
		Port:    62051,
		Enable:  true,
	})
	if err != nil {
		t.Fatalf("CreateNode B failed: %v", err)
	}

	detailsA, err := svc.GetInstallDetails(nodeA.Id)
	if err != nil {
		t.Fatalf("GetInstallDetails A failed: %v", err)
	}
	detailsB, err := svc.GetInstallDetails(nodeB.Id)
	if err != nil {
		t.Fatalf("GetInstallDetails B failed: %v", err)
	}

	if got := detailsA["serviceName"]; got != "x-ui-node-62050" {
		t.Fatalf("nodeA serviceName = %v, want x-ui-node-62050", got)
	}
	if got := detailsA["envFile"]; got != "/etc/x-ui/x-ui-node-62050.env" {
		t.Fatalf("nodeA envFile = %v, want /etc/x-ui/x-ui-node-62050.env", got)
	}
	if got := detailsA["dataDir"]; got != "/etc/x-ui/node-62050" {
		t.Fatalf("nodeA dataDir = %v, want /etc/x-ui/node-62050", got)
	}

	if got := detailsB["serviceName"]; got != "x-ui-node-62051" {
		t.Fatalf("nodeB serviceName = %v, want x-ui-node-62051", got)
	}
	if got := detailsB["envFile"]; got != "/etc/x-ui/x-ui-node-62051.env" {
		t.Fatalf("nodeB envFile = %v, want /etc/x-ui/x-ui-node-62051.env", got)
	}
	if got := detailsB["dataDir"]; got != "/etc/x-ui/node-62051" {
		t.Fatalf("nodeB dataDir = %v, want /etc/x-ui/node-62051", got)
	}

	scriptB, _ := detailsB["installScript"].(string)
	for _, want := range []string{
		"x-ui-node-62051",
		"/etc/x-ui/x-ui-node-62051.env",
		"/etc/x-ui/node-62051",
		`name="x-ui-node-62051"`,
		"procd_set_param command /usr/local/x-ui/x-ui node --port 62051 --env /etc/x-ui/x-ui-node-62051.env",
		"XUI_NODE_PORT=62051",
	} {
		if !strings.Contains(scriptB, want) {
			t.Errorf("installScript missing %q", want)
		}
	}

	// Ensure per-port install script does not stop another panel's legacy service unconditionally
	// (only migrates legacy x-ui-node when its XUI_NODE_PORT matches this port).
	if !strings.Contains(scriptB, "grep -Eq '^XUI_NODE_PORT=62051([[:space:]]|$)' /etc/x-ui/x-ui-node.env") {
		t.Errorf("installScript missing safe legacy port guard")
	}
}
