package service

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"x-ui/internal/database"
	"x-ui/internal/database/model"
	"x-ui/xray"
)

func initServiceTestDB(t *testing.T) {
	t.Helper()
	dbDir := t.TempDir()
	t.Setenv("XUI_DB_FOLDER", dbDir)
	if err := database.InitDB(filepath.Join(dbDir, "x-ui.db")); err != nil {
		t.Fatalf("InitDB failed: %v", err)
	}
	t.Cleanup(func() {
		_ = database.CloseDB()
	})
}

func TestInboundDBAgnosticHelpersAndMigrations(t *testing.T) {
	initServiceTestDB(t)
	db := database.GetDB()

	ib1 := &model.Inbound{
		UserId:   1,
		Remark:   "vless-1",
		Enable:   true,
		Listen:   "0.0.0.0",
		Port:     10001,
		Protocol: model.VLESS,
		Tag:      "0.0.0.0:10001",
		Settings: `{
			"clients": [
				{"id":"id-a","email":"alpha@example.com","reverse":{"tag":"rev-a"}},
				{"id":"id-b","email":"beta@example.com","reverse":{"tag":""}}
			],
			"fallbacks": []
		}`,
		StreamSettings: `{"security":"tls","tlsSettings":{"settings":{"domains":[{"domain":"ext.example.com"}]}}}`,
		Sniffing:       `{"enabled":false}`,
	}
	ib2 := &model.Inbound{
		UserId:   1,
		Remark:   "wg-2",
		Enable:   true,
		Listen:   "0.0.0.0",
		Port:     10002,
		Protocol: model.WireGuard,
		Tag:      "inbound-10002",
		Settings: `{
			"peers": [
				{"publicKey":"pub1","email":"peer1@example.com"},
				{"publicKey":"pub2","email":"ALPHA@example.com"}
			]
		}`,
		StreamSettings: `{}`,
		Sniffing:       `{"enabled":false}`,
	}
	if err := db.Create(ib1).Error; err != nil {
		t.Fatalf("create ib1: %v", err)
	}
	if err := db.Create(ib2).Error; err != nil {
		t.Fatalf("create ib2: %v", err)
	}

	svc := &InboundService{}

	// 1. GetClientReverseTags
	tagsJSON, err := svc.GetClientReverseTags()
	if err != nil {
		t.Fatalf("GetClientReverseTags failed: %v", err)
	}
	if tagsJSON != `["rev-a"]` {
		t.Fatalf("GetClientReverseTags = %s, want [\"rev-a\"]", tagsJSON)
	}

	// 2. getAllEmails (includes clients + peers)
	emails, err := svc.getAllEmails()
	if err != nil {
		t.Fatalf("getAllEmails failed: %v", err)
	}
	joined := strings.Join(emails, ",")
	for _, want := range []string{"alpha@example.com", "beta@example.com", "peer1@example.com"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("getAllEmails missing %q in %v", want, emails)
		}
	}

	// 3. isEmailInOtherInbounds (case-insensitive across peers & clients)
	inOther, err := svc.isEmailInOtherInbounds(db, "alpha@example.com", ib1.Id)
	if err != nil || !inOther {
		t.Fatalf("expected alpha@example.com in other inbound (ib2), got inOther=%v err=%v", inOther, err)
	}
	inOtherBeta, err := svc.isEmailInOtherInbounds(db, "beta@example.com", ib1.Id)
	if err != nil || inOtherBeta {
		t.Fatalf("expected beta@example.com NOT in other inbound, got inOther=%v err=%v", inOtherBeta, err)
	}

	// 4. GetClientTrafficByID
	if err := db.Create(&xray.ClientTraffic{InboundId: ib1.Id, Email: "alpha@example.com", Enable: true}).Error; err != nil {
		t.Fatalf("create traffic alpha: %v", err)
	}
	if err := db.Create(&xray.ClientTraffic{InboundId: ib1.Id, Email: "orphan@example.com", Enable: true}).Error; err != nil {
		t.Fatalf("create traffic orphan: %v", err)
	}
	nc := &model.NodeClient{Email: "preserved-nc@example.com", SubID: "sub-preserved"}
	if err := db.Create(nc).Error; err != nil {
		t.Fatalf("create node client: %v", err)
	}
	ncID := nc.Id
	if err := db.Create(&xray.ClientTraffic{InboundId: 0, Email: "preserved-nc@example.com", NodeClientId: &ncID, Enable: true}).Error; err != nil {
		t.Fatalf("create preserved node client traffic: %v", err)
	}

	byID, err := svc.GetClientTrafficByID("id-a")
	if err != nil || len(byID) != 1 || byID[0].Email != "alpha@example.com" {
		t.Fatalf("GetClientTrafficByID(id-a) = %+v, err=%v", byID, err)
	}

	// 5. MigrationRemoveOrphanedTraffics deletes orphan@example.com while retaining active & preserved nodeClient stats
	svc.MigrationRemoveOrphanedTraffics()
	var remaining []xray.ClientTraffic
	db.Find(&remaining)
	var orphanFound, ncFound bool
	for _, r := range remaining {
		if r.Email == "orphan@example.com" {
			orphanFound = true
		}
		if r.Email == "preserved-nc@example.com" {
			ncFound = true
		}
	}
	if orphanFound {
		t.Fatalf("expected orphan@example.com traffic to be removed")
	}
	if !ncFound {
		t.Fatalf("expected active node_client preserved traffic to be kept")
	}

	// 6. MigrationRequirements (0.0.0.0: tag replacement & domains -> externalProxy)
	svc.MigrationRequirements()
	var updatedIb1 model.Inbound
	if err := db.First(&updatedIb1, ib1.Id).Error; err != nil {
		t.Fatalf("reload ib1: %v", err)
	}
	if strings.Contains(updatedIb1.Tag, "0.0.0.0:") {
		t.Fatalf("expected 0.0.0.0: prefix stripped from tag, got %q", updatedIb1.Tag)
	}
	if !strings.Contains(updatedIb1.StreamSettings, `"externalProxy"`) {
		t.Fatalf("expected domains migrated to externalProxy in %s", updatedIb1.StreamSettings)
	}

	// 7. DelInbound preserves unrelated unlinked NodeClient
	if _, err := svc.DelInbound(ib2.Id); err != nil {
		t.Fatalf("DelInbound(ib2) failed: %v", err)
	}
	var stillNC model.NodeClient
	if err := db.First(&stillNC, nc.Id).Error; err != nil {
		t.Fatalf("DelInbound wrongly deleted unlinked NodeClient: %v", err)
	}
}

func TestDeleteNodeForceCleansOrphanClientIPs(t *testing.T) {
	initServiceTestDB(t)
	db := database.GetDB()

	nodeRec := &model.Node{
		Name:    "test-node",
		Address: "127.0.0.1",
		Port:    62050,
		Token:   "secret-token",
	}
	if err := db.Create(nodeRec).Error; err != nil {
		t.Fatalf("create node: %v", err)
	}

	nodeInbound := &model.Inbound{
		UserId:         1,
		NodeId:         nodeRec.Id,
		Remark:         "remote-ib",
		Enable:         false,
		Listen:         "0.0.0.0",
		Port:           12001,
		Protocol:       model.VLESS,
		Tag:            "inbound-12001",
		Settings:       `{"clients":[{"id":"u1","email":"node-only@example.com"},{"id":"u2","email":"shared@example.com"}]}`,
		StreamSettings: `{}`,
		Sniffing:       `{"enabled":false}`,
	}
	otherInbound := &model.Inbound{
		UserId:         1,
		NodeId:         0,
		Remark:         "local-ib",
		Enable:         false,
		Listen:         "0.0.0.0",
		Port:           12002,
		Protocol:       model.VLESS,
		Tag:            "inbound-12002",
		Settings:       `{"clients":[{"id":"u3","email":"shared@example.com"}]}`,
		StreamSettings: `{}`,
		Sniffing:       `{"enabled":false}`,
	}
	if err := db.Create(nodeInbound).Error; err != nil {
		t.Fatalf("create node inbound: %v", err)
	}
	if err := db.Create(otherInbound).Error; err != nil {
		t.Fatalf("create other inbound: %v", err)
	}

	if err := db.Create(&model.InboundClientIps{ClientEmail: "node-only@example.com", Ips: `["1.1.1.1"]`}).Error; err != nil {
		t.Fatalf("create node-only client ips: %v", err)
	}
	if err := db.Create(&model.InboundClientIps{ClientEmail: "shared@example.com", Ips: `["2.2.2.2"]`}).Error; err != nil {
		t.Fatalf("create shared client ips: %v", err)
	}

	var ns NodeService
	if err := ns.DeleteNode(nodeRec.Id, true); err != nil {
		t.Fatalf("DeleteNode force failed: %v", err)
	}

	var countOrphan int64
	db.Model(&model.InboundClientIps{}).Where("client_email = ?", "node-only@example.com").Count(&countOrphan)
	if countOrphan != 0 {
		t.Fatalf("expected node-only client IPs deleted, count=%d", countOrphan)
	}

	var countShared int64
	db.Model(&model.InboundClientIps{}).Where("client_email = ?", "shared@example.com").Count(&countShared)
	if countShared != 1 {
		t.Fatalf("expected shared@example.com client IPs preserved, count=%d", countShared)
	}
}

func TestParseKeyPairOutputAndGetXrayLogsBounds(t *testing.T) {
	priv, pub, err := parseKeyPairOutput("Private key: abc\nPublic key: def\n")
	if err != nil || priv != "abc" || pub != "def" {
		t.Fatalf("parseKeyPairOutput valid failed: priv=%q pub=%q err=%v", priv, pub, err)
	}
	if _, _, err := parseKeyPairOutput("malformed single line"); err == nil {
		t.Fatalf("expected error on single line output")
	}
	if _, _, err := parseKeyPairOutput("no colon here\nsecond line no colon"); err == nil {
		t.Fatalf("expected error on missing colons")
	}

	svc := &ServerService{}
	entries := svc.GetXrayLogs("-5", "true", "true", "true", "", nil, nil)
	if entries != nil {
		t.Fatalf("expected nil entries without panic for negative count, got len=%d", len(entries))
	}
}

func TestXraySettingSaveAndOutboundTestNormalizeFreedomMasks(t *testing.T) {
	initServiceTestDB(t)

	legacyTemplate := `{
		"log": {"loglevel": "warning"},
		"outbounds": [
			{
				"tag": "direct",
				"protocol": "freedom",
				"settings": {
					"domainStrategy": "AsIs",
					"noises": [{"type": "rand", "packet": "10-20", "delay": "10-16", "applyTo": "ip"}],
					"fragment": {"packets": "tlshello", "length": "100-200", "interval": "10-20"}
				}
			}
		]
	}`

	xs := &XraySettingService{}
	if err := xs.SaveXraySetting(legacyTemplate); err != nil {
		t.Fatalf("SaveXraySetting failed: %v", err)
	}

	saved, err := xs.SettingService.GetXrayConfigTemplate()
	if err != nil {
		t.Fatalf("GetXrayConfigTemplate failed: %v", err)
	}
	if strings.Contains(saved, `"noises"`) || strings.Contains(saved, `"fragment":{"`) {
		t.Fatalf("expected saved xrayTemplateConfig to migrate noises/fragment, got: %s", saved)
	}
	if !strings.Contains(saved, `"finalmask"`) || !strings.Contains(saved, `"noise"`) {
		t.Fatalf("expected finalmask in saved xrayTemplateConfig, got: %s", saved)
	}

	osvc := &OutboundService{}
	allOutbounds := []any{
		map[string]any{
			"tag":      "direct",
			"protocol": "freedom",
			"settings": map[string]any{
				"noises": []any{
					map[string]any{"type": "rand", "packet": "10-20", "delay": "10-16"},
				},
			},
		},
	}
	testCfg := osvc.createTestConfig("direct", allOutbounds, 10809)
	rawOut, _ := json.Marshal(testCfg.OutboundConfigs)
	if strings.Contains(string(rawOut), `"noises"`) {
		t.Fatalf("createTestConfig left deprecated settings.noises: %s", string(rawOut))
	}
	if !strings.Contains(string(rawOut), `"finalmask"`) {
		t.Fatalf("createTestConfig did not migrate noises to finalmask: %s", string(rawOut))
	}
}
