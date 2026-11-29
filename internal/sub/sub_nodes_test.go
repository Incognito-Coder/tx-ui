package sub

import (
	"path/filepath"
	"strings"
	"testing"

	"x-ui/internal/database"
	"x-ui/internal/database/model"
	"x-ui/internal/web/service"
)

func TestSubscriptionResolvesRemoteNodeAddresses(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "test-sub.db")
	if err := database.InitDB(dbPath); err != nil {
		t.Fatalf("InitDB failed: %v", err)
	}
	defer database.CloseDB()

	ns := &service.NodeService{}
	remoteNode, err := ns.CreateNode(&model.Node{
		Name:    "Finland-FI",
		Address: "fi.example.net",
		Port:    62050,
		Enable:  true,
	})
	if err != nil {
		t.Fatalf("CreateNode failed: %v", err)
	}

	db := database.GetDB()
	localInbound := &model.Inbound{
		UserId:         1,
		NodeId:         0,
		Port:           8443,
		Protocol:       model.VLESS,
		Tag:            "inbound-8443",
		Remark:         "LocalPanel",
		Enable:         true,
		Settings:       `{"clients":[{"id":"aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa","email":"local-sub@test","subId":"subshared1","enable":true}],"decryption":"none"}`,
		StreamSettings: `{"network":"tcp","security":"none"}`,
		Sniffing:       `{"enabled":true}`,
	}
	remoteInbound := &model.Inbound{
		UserId:         1,
		NodeId:         remoteNode.Id,
		Port:           8443,
		Protocol:       model.VLESS,
		Tag:            "inbound-n1-8443",
		Remark:         "Finland",
		Enable:         true,
		Settings:       `{"clients":[{"id":"bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb","email":"fi-sub@test","subId":"subshared1","enable":true}],"decryption":"none"}`,
		StreamSettings: `{"network":"tcp","security":"none"}`,
		Sniffing:       `{"enabled":true}`,
	}
	if err := db.Create(localInbound).Error; err != nil {
		t.Fatalf("create local inbound: %v", err)
	}
	if err := db.Create(remoteInbound).Error; err != nil {
		t.Fatalf("create remote inbound: %v", err)
	}

	subSvc := NewSubService(false, "-ieo")
	links, _, _, err := subSvc.GetSubs("subshared1", "panel.example.com")
	if err != nil {
		t.Fatalf("GetSubs failed: %v", err)
	}
	if len(links) != 2 {
		t.Fatalf("expected 2 links, got %d: %v", len(links), links)
	}
	joined := strings.Join(links, "\n")
	if !strings.Contains(joined, "@panel.example.com:8443") {
		t.Fatalf("expected local inbound link to use panel.example.com, got: %s", joined)
	}
	if !strings.Contains(joined, "@fi.example.net:8443") {
		t.Fatalf("expected remote node inbound link to use fi.example.net, got: %s", joined)
	}

	jsonSvc := NewSubJsonService("", "", "", "", subSvc)
	jsonOut, _, err := jsonSvc.GetJson("subshared1", "panel.example.com")
	if err != nil {
		t.Fatalf("GetJson failed: %v", err)
	}
	if !strings.Contains(jsonOut, "panel.example.com") || !strings.Contains(jsonOut, "fi.example.net") {
		t.Fatalf("expected JSON subscription to contain both panel.example.com and fi.example.net, got: %s", jsonOut)
	}
}
