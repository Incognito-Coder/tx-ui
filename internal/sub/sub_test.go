package sub

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"x-ui/internal/database"
	"x-ui/internal/database/model"
	"x-ui/xray"
)

func initSubTestDB(t *testing.T) {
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

func TestEndedOrDisabledClientsStillServeSubscriptionAndJson(t *testing.T) {
	initSubTestDB(t)
	db := database.GetDB()

	localSubID := "ended-local-sub"
	ncSubID := "ended-nc-sub"

	// 1. Enabled inbound with a disabled/exhausted local VLESS client
	localInbound := &model.Inbound{
		UserId:   1,
		Remark:   "local-vless",
		Enable:   true,
		Listen:   "0.0.0.0",
		Port:     4431,
		Protocol: model.VLESS,
		Tag:      "inbound-4431",
		Settings: `{
			"clients": [{
				"id": "11111111-1111-4111-8111-111111111111",
				"email": "ended-local@example.com",
				"enable": false,
				"subId": "ended-local-sub",
				"totalGB": 1073741824,
				"expiryTime": 1700000000000
			}],
			"decryption": "none",
			"fallbacks": []
		}`,
		StreamSettings: `{"network":"tcp","security":"none"}`,
		Sniffing:       `{"enabled":false}`,
	}
	if err := db.Create(localInbound).Error; err != nil {
		t.Fatalf("create local inbound: %v", err)
	}
	if err := db.Create(&xray.ClientTraffic{
		InboundId:  localInbound.Id,
		Enable:     false,
		Email:      "ended-local@example.com",
		Up:         500,
		Down:       600,
		Total:      1073741824,
		ExpiryTime: 1700000000000,
	}).Error; err != nil {
		t.Fatalf("create local traffic: %v", err)
	}

	// 2. Enabled inbound linked to a disabled/exhausted NodeClient
	linkedInbound := &model.Inbound{
		UserId:         1,
		Remark:         "linked-vless",
		Enable:         true,
		Listen:         "0.0.0.0",
		Port:           4432,
		Protocol:       model.VLESS,
		Tag:            "inbound-4432",
		Settings:       `{"clients":[],"decryption":"none","fallbacks":[]}`,
		StreamSettings: `{"network":"tcp","security":"none"}`,
		Sniffing:       `{"enabled":false}`,
	}
	if err := db.Create(linkedInbound).Error; err != nil {
		t.Fatalf("create linked inbound: %v", err)
	}
	nc := &model.NodeClient{
		Email:      "ended-nc@example.com",
		SubID:      ncSubID,
		UUID:       "22222222-2222-4222-8222-222222222222",
		Enable:     false,
		TotalGB:    2147483648,
		ExpiryTime: 1700000000000,
	}
	if err := db.Create(nc).Error; err != nil {
		t.Fatalf("create node client: %v", err)
	}
	if err := db.Create(&model.NodeClientLink{
		NodeClientId: nc.Id,
		InboundId:    linkedInbound.Id,
	}).Error; err != nil {
		t.Fatalf("create node client link: %v", err)
	}

	subSvc := NewSubService(false, "-ieo")
	jsonSvc := NewSubJsonService("", "", "", "", subSvc)

	for _, tc := range []struct {
		name      string
		subID     string
		wantEmail string
	}{
		{name: "ended local client", subID: localSubID, wantEmail: "ended-local@example.com"},
		{name: "ended node client", subID: ncSubID, wantEmail: "ended-nc@example.com"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			links, header, emails, err := subSvc.GetSubs(tc.subID, "example.com")
			if err != nil {
				t.Fatalf("GetSubs(%s) failed: %v", tc.subID, err)
			}
			if len(links) == 0 {
				t.Fatalf("GetSubs(%s) returned 0 links for ended client", tc.subID)
			}
			if len(emails) == 0 || emails[0] != tc.wantEmail {
				t.Fatalf("GetSubs(%s) emails = %v, want [%s]", tc.subID, emails, tc.wantEmail)
			}
			if !strings.Contains(header, "total=") || !strings.Contains(header, "expire=") {
				t.Fatalf("GetSubs(%s) invalid header %q", tc.subID, header)
			}

			rawJSON, jsonHeader, err := jsonSvc.GetJson(tc.subID, "example.com")
			if err != nil {
				t.Fatalf("GetJson(%s) failed: %v", tc.subID, err)
			}
			if strings.TrimSpace(rawJSON) == "" || !strings.Contains(jsonHeader, "total=") {
				t.Fatalf("GetJson(%s) returned empty json or bad header: jsonLen=%d header=%q", tc.subID, len(rawJSON), jsonHeader)
			}
			var decoded interface{}
			if err := json.Unmarshal([]byte(rawJSON), &decoded); err != nil {
				t.Fatalf("GetJson(%s) invalid JSON: %v", tc.subID, err)
			}
		})
	}
}

func TestGetFallbackMasterDBAgnosticAndNilSafe(t *testing.T) {
	initSubTestDB(t)
	db := database.GetDB()

	master := &model.Inbound{
		UserId:   1,
		Remark:   "master-tls",
		Enable:   true,
		Listen:   "0.0.0.0",
		Port:     443,
		Protocol: model.VLESS,
		Tag:      "inbound-443",
		Settings: `{
			"clients": [],
			"fallbacks": [
				{"dest": "@fallback-ws"},
				{"dest": 8080}
			]
		}`,
		StreamSettings: `{"network":"tcp","security":"tls","tlsSettings":{"serverName":"example.com"},"externalProxy":[]}`,
		Sniffing:       `{"enabled":false}`,
	}
	if err := db.Create(master).Error; err != nil {
		t.Fatalf("create master inbound: %v", err)
	}

	subSvc := NewSubService(false, "-ieo")

	listen, port, stream, err := subSvc.getFallbackMaster("@fallback-ws", `{"network":"ws","security":"none"}`)
	if err != nil {
		t.Fatalf("getFallbackMaster string dest failed: %v", err)
	}
	if listen != "0.0.0.0" || port != 443 || !strings.Contains(stream, `"tls"`) {
		t.Fatalf("unexpected fallback master result: listen=%q port=%d stream=%s", listen, port, stream)
	}

	_, portNum, _, err := subSvc.getFallbackMaster("8080", `{"network":"tcp","security":"none"}`)
	if err != nil || portNum != 443 {
		t.Fatalf("getFallbackMaster numeric dest failed: port=%d err=%v", portNum, err)
	}

	if _, _, _, err := subSvc.getFallbackMaster("@missing", `{}`); err == nil {
		t.Fatalf("expected error for missing fallback master instead of nil dereference")
	}
}

func TestSubJsonServiceFreedomNoisesAndFragmentUsesFinalMask(t *testing.T) {
	frag := `{"packets":"tlshello","length":"100-200","interval":"10-20","maxSplit":"300-400"}`
	noises := `[{"type":"rand","packet":"10-20","delay":"10-16","applyTo":"ip"}]`
	svc := NewSubJsonService(frag, noises, "", "", nil)

	var directOut map[string]interface{}
	for _, raw := range svc.defaultOutbounds {
		var ob map[string]interface{}
		if err := json.Unmarshal(raw, &ob); err == nil && ob["tag"] == "direct_out" {
			directOut = ob
			break
		}
	}
	if directOut == nil {
		t.Fatalf("expected direct_out outbound in SubJsonService")
	}

	settings, _ := directOut["settings"].(map[string]interface{})
	if _, hasNoises := settings["noises"]; hasNoises {
		t.Fatalf("direct_out must not emit deprecated settings.noises")
	}
	if _, hasFrag := settings["fragment"]; hasFrag {
		t.Fatalf("direct_out must not emit deprecated settings.fragment")
	}
	if _, hasDS := settings["domainStrategy"]; hasDS {
		t.Fatalf("direct_out must not emit deprecated settings.domainStrategy")
	}

	stream, _ := directOut["streamSettings"].(map[string]interface{})
	sockopt, _ := stream["sockopt"].(map[string]interface{})
	if sockopt["domainStrategy"] != "UseIP" {
		t.Fatalf("expected sockopt.domainStrategy=UseIP, got %v", sockopt["domainStrategy"])
	}
	fm, _ := stream["finalmask"].(map[string]interface{})
	tcpMasks, _ := fm["tcp"].([]interface{})
	udpMasks, _ := fm["udp"].([]interface{})
	if len(tcpMasks) != 1 || len(udpMasks) != 1 {
		t.Fatalf("expected 1 tcp and 1 udp finalmask on direct_out, got tcp=%v udp=%v", tcpMasks, udpMasks)
	}
}
