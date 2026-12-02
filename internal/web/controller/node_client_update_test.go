package controller

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"

	"x-ui/internal/database"
	"x-ui/internal/database/model"
	"x-ui/internal/util/wireguard"
)

func TestNodeClientControllerUpdateJSONAndFormFields(t *testing.T) {
	dbDir := t.TempDir()
	t.Setenv("XUI_DB_FOLDER", dbDir)
	if err := database.InitDB(filepath.Join(dbDir, "x-ui.db")); err != nil {
		t.Fatalf("InitDB failed: %v", err)
	}
	t.Cleanup(func() {
		_ = database.CloseDB()
	})

	db := database.GetDB()
	nc := &model.NodeClient{
		Email:  "update-test@example.com",
		SubID:  "sub-update-test",
		Enable: true,
	}
	if err := db.Create(nc).Error; err != nil {
		t.Fatalf("create node client: %v", err)
	}

	admin := &model.User{
		Id:              1,
		Username:        "admin",
		Role:            "admin",
		Permissions:     "*",
		AllowedInbounds: "*",
		Status:          "active",
	}
	r := newTestGinEngine(admin)
	ctrl := &NodeClientController{}
	ctrl.initRouter(r.Group("/panel/api/nodeClients"))

	updatePath := fmt.Sprintf("/panel/api/nodeClients/update/%d", nc.Id)

	priv1, pub1, err := wireguard.GenerateWireguardKeypair()
	if err != nil {
		t.Fatalf("GenerateWireguardKeypair #1: %v", err)
	}
	psk1, err := wireguard.GenerateWireguardPSK()
	if err != nil {
		t.Fatalf("GenerateWireguardPSK #1: %v", err)
	}
	secret1 := model.EnsureMtprotoSecret("", "")

	// 1. JSON payload updates WireGuard / MTProto / AmneziaWG / LimitIP / Auth fields
	jsonBody, _ := json.Marshal(map[string]interface{}{
		"secret":         secret1,
		"adTag":          "ad-tag-1",
		"psk":            psk1,
		"publicKey":      pub1,
		"privateKey":     priv1,
		"forwardedPorts": "51820,51821",
		"limitIp":        3,
		"tgId":           998877,
		"auth":           "auth-token-1",
		"security":       "chacha20-poly1305",
	})
	reqJSON := httptest.NewRequest(http.MethodPost, updatePath, bytes.NewReader(jsonBody))
	reqJSON.Header.Set("Content-Type", "application/json")
	recJSON := httptest.NewRecorder()
	r.ServeHTTP(recJSON, reqJSON)
	if recJSON.Code != http.StatusOK {
		t.Fatalf("JSON update HTTP %d: %s", recJSON.Code, recJSON.Body.String())
	}

	var afterJSON model.NodeClient
	if err := db.First(&afterJSON, nc.Id).Error; err != nil {
		t.Fatalf("reload after JSON update: %v", err)
	}
	if afterJSON.Secret != secret1 || afterJSON.AdTag != "ad-tag-1" ||
		afterJSON.PreSharedKey != psk1 || afterJSON.PublicKey != pub1 ||
		afterJSON.PrivateKey != priv1 || afterJSON.ForwardedPorts != "51820,51821" ||
		afterJSON.LimitIP != 3 || afterJSON.TgID != 998877 ||
		afterJSON.Auth != "auth-token-1" || afterJSON.Security != "chacha20-poly1305" {
		t.Fatalf("JSON update did not persist all fields: %+v", afterJSON)
	}

	priv2, pub2, err := wireguard.GenerateWireguardKeypair()
	if err != nil {
		t.Fatalf("GenerateWireguardKeypair #2: %v", err)
	}
	psk2, err := wireguard.GenerateWireguardPSK()
	if err != nil {
		t.Fatalf("GenerateWireguardPSK #2: %v", err)
	}
	secret2 := model.EnsureMtprotoSecret("", "")

	// 2. Form payload (even WITHOUT email in form) binds & updates all fields
	form := url.Values{
		"secret":          {secret2},
		"ad_tag":          {"ad-tag-form"},
		"pre_shared_key":  {psk2},
		"public_key":      {pub2},
		"private_key":     {priv2},
		"forwarded_ports": {"51900"},
		"limit_ip":        {"5"},
		"tg_id":           {"123456"},
		"auth":            {"auth-form-2"},
		"security":        {"aes-128-gcm"},
	}
	reqForm := httptest.NewRequest(http.MethodPost, updatePath, strings.NewReader(form.Encode()))
	reqForm.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	recForm := httptest.NewRecorder()
	r.ServeHTTP(recForm, reqForm)
	if recForm.Code != http.StatusOK {
		t.Fatalf("Form update HTTP %d: %s", recForm.Code, recForm.Body.String())
	}

	var afterForm model.NodeClient
	if err := db.First(&afterForm, nc.Id).Error; err != nil {
		t.Fatalf("reload after form update: %v", err)
	}
	if afterForm.Secret != secret2 || afterForm.AdTag != "ad-tag-form" ||
		afterForm.PreSharedKey != psk2 || afterForm.PublicKey != pub2 ||
		afterForm.PrivateKey != priv2 || afterForm.ForwardedPorts != "51900" ||
		afterForm.LimitIP != 5 || afterForm.TgID != 123456 ||
		afterForm.Auth != "auth-form-2" || afterForm.Security != "aes-128-gcm" {
		t.Fatalf("Form update did not persist all fields: %+v", afterForm)
	}
}
