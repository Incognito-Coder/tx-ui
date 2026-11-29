package service

import (
	"path/filepath"
	"strings"
	"testing"

	"x-ui/internal/database"
	"x-ui/internal/database/model"
)

func initTestDB(t *testing.T) {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "test-nodes.db")
	if err := database.InitDB(dbPath); err != nil {
		t.Fatalf("InitDB failed: %v", err)
	}
	t.Cleanup(func() {
		database.CloseDB()
	})
}

func TestScaleTrafficValue(t *testing.T) {
	if got := scaleTrafficValue(1000, 1.0); got != 1000 {
		t.Fatalf("coeff 1.0: got %d, want 1000", got)
	}
	if got := scaleTrafficValue(1000, 2.0); got != 2000 {
		t.Fatalf("coeff 2.0: got %d, want 2000", got)
	}
	if got := scaleTrafficValue(1000, 0.5); got != 500 {
		t.Fatalf("coeff 0.5: got %d, want 500", got)
	}
	if got := scaleTrafficValue(1000, 1.5); got != 1500 {
		t.Fatalf("coeff 1.5: got %d, want 1500", got)
	}
}

func TestNodeServiceAndScopedXrayConfigs(t *testing.T) {
	initTestDB(t)

	ns := &NodeService{}
	created, err := ns.CreateNode(&model.Node{
		Name:             "Germany-DE1",
		Address:          "de1.example.com",
		Port:             62050,
		UsageCoefficient: 1.5,
		Enable:           true,
	})
	if err != nil {
		t.Fatalf("CreateNode failed: %v", err)
	}
	if created.Id <= 0 || created.Token == "" || created.Certificate == "" || created.PrivateKey == "" {
		t.Fatalf("expected generated credentials, got id=%d tokenLen=%d", created.Id, len(created.Token))
	}

	details, err := ns.GetInstallDetails(created.Id)
	if err != nil {
		t.Fatalf("GetInstallDetails failed: %v", err)
	}
	script, _ := details["installScript"].(string)
	if !strings.Contains(script, "/etc/systemd/system/x-ui-node.service") || !strings.Contains(script, "/etc/init.d/x-ui-node") {
		t.Fatal("install script missing systemd or OpenWrt procd setup")
	}

	db := database.GetDB()
	localInbound := &model.Inbound{
		UserId:         1,
		NodeId:         0,
		Port:           443,
		Protocol:       model.VLESS,
		Tag:            "inbound-443",
		Remark:         "Local",
		Enable:         true,
		Settings:       `{"clients":[{"id":"11111111-1111-1111-1111-111111111111","email":"local@test","enable":true}],"decryption":"none"}`,
		StreamSettings: `{"network":"tcp","security":"none"}`,
		Sniffing:       `{"enabled":true}`,
	}
	remoteInbound := &model.Inbound{
		UserId:         1,
		NodeId:         created.Id,
		Port:           443,
		Protocol:       model.VLESS,
		Tag:            "inbound-n1-443",
		Remark:         "DE1",
		Enable:         true,
		Settings:       `{"clients":[{"id":"22222222-2222-2222-2222-222222222222","email":"de1@test","enable":true}],"decryption":"none"}`,
		StreamSettings: `{"network":"tcp","security":"none"}`,
		Sniffing:       `{"enabled":true}`,
	}
	if err := db.Create(localInbound).Error; err != nil {
		t.Fatalf("create local inbound: %v", err)
	}
	if err := db.Create(remoteInbound).Error; err != nil {
		t.Fatalf("create remote inbound: %v", err)
	}

	// Port uniqueness must be scoped per node_id: same port allowed on different nodes, blocked on same node.
	var is InboundService
	conflictOtherNode, err := is.checkPortExist("", 443, 0, created.Id+99)
	if err != nil || conflictOtherNode {
		t.Fatalf("port 443 should NOT conflict on another node (conflict=%v err=%v)", conflictOtherNode, err)
	}
	conflictSameNode, err := is.checkPortExist("", 443, 0, created.Id)
	if err != nil || !conflictSameNode {
		t.Fatalf("port 443 SHOULD conflict on same node %d (conflict=%v err=%v)", created.Id, conflictSameNode, err)
	}

	// Scoped Xray config builders must isolate NodeId == 0 from NodeId == created.Id
	var xs XrayService
	localCfg, err := xs.GetXrayConfig()
	if err != nil {
		t.Fatalf("GetXrayConfig failed: %v", err)
	}
	for _, ib := range localCfg.InboundConfigs {
		if ib.Tag == remoteInbound.Tag {
			t.Fatalf("local Xray config leaked remote inbound %s", ib.Tag)
		}
	}

	_, rawNodeCfg, cfgHash, err := xs.GetXrayConfigForNode(created.Id, created)
	if err != nil {
		t.Fatalf("GetXrayConfigForNode failed: %v", err)
	}
	if cfgHash == "" || len(rawNodeCfg) == 0 {
		t.Fatal("expected non-empty node config and hash")
	}
	if !strings.Contains(string(rawNodeCfg), remoteInbound.Tag) {
		t.Fatalf("remote node config missing %s", remoteInbound.Tag)
	}
	if strings.Contains(string(rawNodeCfg), `"tag": "inbound-443"`) {
		t.Fatal("remote node config leaked local inbound-443")
	}

	// DeleteNode without force must fail while inbounds exist; force=true cleans up
	if err := ns.DeleteNode(created.Id, false); err == nil {
		t.Fatal("expected DeleteNode(force=false) to fail while inbounds are attached")
	}
	if err := ns.DeleteNode(created.Id, true); err != nil {
		t.Fatalf("DeleteNode(force=true) failed: %v", err)
	}
}
