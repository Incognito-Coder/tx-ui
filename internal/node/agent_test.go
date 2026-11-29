package node

import (
	"bytes"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"x-ui/xray"
)

func TestCertAndTokenGeneration(t *testing.T) {
	certPEM, keyPEM, err := GenerateNodeCertificate("node1.example.com")
	if err != nil {
		t.Fatalf("GenerateNodeCertificate failed: %v", err)
	}
	if certPEM == "" || keyPEM == "" {
		t.Fatal("expected non-empty cert and key PEM")
	}
	fp, err := ParseCertificateFingerprint(certPEM)
	if err != nil {
		t.Fatalf("ParseCertificateFingerprint failed: %v", err)
	}
	var zero [32]byte
	if fp == zero {
		t.Fatal("expected non-zero 32-byte sha256 fingerprint")
	}

	tok1, err := GenerateNodeToken()
	if err != nil {
		t.Fatalf("GenerateNodeToken failed: %v", err)
	}
	tok2, err := GenerateNodeToken()
	if err != nil {
		t.Fatalf("GenerateNodeToken failed: %v", err)
	}
	if len(tok1) < 32 || tok1 == tok2 {
		t.Fatalf("unexpected node token generation: %q vs %q", tok1, tok2)
	}

	if h1, h2 := ConfigHash([]byte(`{"a":1}`)), ConfigHash([]byte(`{"a":1}`)); h1 == "" || h1 != h2 {
		t.Fatalf("ConfigHash should be deterministic: %q != %q", h1, h2)
	}
}

func TestAgentAuthAndEndpoints(t *testing.T) {
	tmpDir := t.TempDir()
	agent := NewAgent(AgentConfig{
		Listen:  "127.0.0.1",
		Port:    62050,
		Token:   "super-secret-token",
		DataDir: tmpDir,
	})

	// Unauthenticated request must fail with 401
	req := httptest.NewRequest(http.MethodGet, "/api/node/health", nil)
	rec := httptest.NewRecorder()
	agent.withAuth(agent.handleHealth)(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without token, got %d", rec.Code)
	}

	// Wrong token must fail with 401
	reqBad := httptest.NewRequest(http.MethodGet, "/api/node/health", nil)
	reqBad.Header.Set("Authorization", "Bearer wrong-token")
	recBad := httptest.NewRecorder()
	agent.withAuth(agent.handleHealth)(recBad, reqBad)
	if recBad.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 with wrong token, got %d", recBad.Code)
	}

	// Valid token returns 200 JSON HealthResponse
	reqOK := httptest.NewRequest(http.MethodGet, "/api/node/health", nil)
	reqOK.Header.Set("Authorization", "Bearer super-secret-token")
	recOK := httptest.NewRecorder()
	agent.withAuth(agent.handleHealth)(recOK, reqOK)
	if recOK.Code != http.StatusOK {
		t.Fatalf("expected 200 with valid token, got %d", recOK.Code)
	}
	var hr HealthResponse
	if err := json.NewDecoder(recOK.Body).Decode(&hr); err != nil {
		t.Fatalf("decode HealthResponse: %v", err)
	}
	if hr.XrayRunning {
		t.Fatal("expected xrayRunning=false before config pushed")
	}

	// State persistence round-trip
	rawCfg := json.RawMessage(`{"log":{"loglevel":"warning"}}`)
	agent.saveState(rawCfg, "abc123")
	loaded, err := osReadState(agent.stateFilePath())
	if err != nil {
		t.Fatalf("load persisted state: %v", err)
	}
	if loaded.ConfigHash != "abc123" || string(loaded.Config) != string(rawCfg) {
		t.Fatalf("state mismatch: %+v", loaded)
	}
}

func osReadState(path string) (persistedState, error) {
	var st persistedState
	data, err := os.ReadFile(path)
	if err != nil {
		return st, err
	}
	err = json.Unmarshal(data, &st)
	return st, err
}

func TestMergeTrafficBatchesAndAck(t *testing.T) {
	agent := NewAgent(AgentConfig{Token: "tok"})
	b1 := mergeTrafficBatches(
		nil,
		[]*xray.Traffic{{IsInbound: true, Tag: "inbound-n1-443", Up: 100, Down: 200}},
		[]*xray.ClientTraffic{{Email: "alice@example.com", Up: 100, Down: 200}},
		[]string{"alice@example.com"},
	)
	if b1.BatchID == "" {
		t.Fatal("expected generated BatchID")
	}

	// Simulate panel timeout before ACK -> second batch merges deltas onto pending batch
	b2 := mergeTrafficBatches(
		b1,
		[]*xray.Traffic{{IsInbound: true, Tag: "inbound-n1-443", Up: 50, Down: 25}},
		[]*xray.ClientTraffic{{Email: "alice@example.com", Up: 50, Down: 25}},
		[]string{"alice@example.com"},
	)
	if b2.BatchID != b1.BatchID {
		t.Fatal("pending batch ID must remain stable until acknowledged")
	}
	if b2.ClientTraffics[0].Up != 150 || b2.ClientTraffics[0].Down != 225 {
		t.Fatalf("unexpected merged client delta: %+v", b2.ClientTraffics[0])
	}

	agent.pendingTraffic = b2
	ackBody, _ := json.Marshal(TrafficRequest{AckBatchID: b2.BatchID})
	req := httptest.NewRequest(http.MethodPost, "/api/node/traffic", bytes.NewReader(ackBody))
	rec := httptest.NewRecorder()
	agent.handleTraffic(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if agent.pendingTraffic != nil {
		t.Fatal("expected pendingTraffic cleared after matching AckBatchID")
	}
}

func TestSanitizeNodeXrayConfigPicksFreeAPIPort(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Skipf("cannot bind loopback port: %v", err)
	}
	defer ln.Close()
	busyPort := ln.Addr().(*net.TCPAddr).Port

	cfg := &xray.Config{
		InboundConfigs: []xray.InboundConfig{
			{Tag: "api", Port: busyPort, Protocol: "dokodemo-door"},
		},
	}
	sanitizeNodeXrayConfig(cfg)
	if cfg.InboundConfigs[0].Port == busyPort || cfg.InboundConfigs[0].Port <= 0 {
		t.Fatalf("expected busy API port %d to be reassigned, got %d", busyPort, cfg.InboundConfigs[0].Port)
	}
}
