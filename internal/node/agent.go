package node

import (
	"context"
	"crypto/subtle"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	"x-ui/config"
	"x-ui/internal/logger"
	"x-ui/xray"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/mem"
)

// AgentConfig defines runtime options for the standalone remote node agent.
type AgentConfig struct {
	Listen   string
	Port     int
	Token    string
	CertFile string
	KeyFile  string
	DataDir  string
}

type persistedState struct {
	Config     json.RawMessage `json:"config"`
	ConfigHash string          `json:"configHash"`
}

type pendingTrafficBatch struct {
	BatchID        string
	Traffics       []*xray.Traffic
	ClientTraffics []*xray.ClientTraffic
	OnlineClients  []string
}

// Agent runs on a remote server, exposes an authenticated HTTPS control plane,
// and manages the local Xray core process on behalf of the central TX-UI panel.
type Agent struct {
	cfg AgentConfig

	mu              sync.Mutex
	proc            *xray.Process
	currentConfig   *xray.Config
	currentHash     string
	lastConfigJSON  json.RawMessage
	lastErr         string
	manuallyStopped bool
	crashStrikes    int
	pendingTraffic  *pendingTrafficBatch

	startTime  time.Time
	httpServer *http.Server
	stopCh     chan struct{}
	stopOnce   sync.Once
}

func NewAgent(cfg AgentConfig) *Agent {
	if cfg.Listen == "" {
		cfg.Listen = "0.0.0.0"
	}
	if cfg.Port <= 0 {
		cfg.Port = 62050
	}
	if cfg.DataDir == "" {
		cfg.DataDir = filepath.Join(config.GetDBFolderPath(), "node")
	}
	return &Agent{
		cfg:       cfg,
		startTime: time.Now(),
		stopCh:    make(chan struct{}),
	}
}

func (a *Agent) stateFilePath() string {
	return filepath.Join(a.cfg.DataDir, "state.json")
}

func (a *Agent) saveState(rawConfig json.RawMessage, hash string) {
	if err := os.MkdirAll(a.cfg.DataDir, 0o750); err != nil {
		logger.Warningf("node agent: mkdir data dir failed: %v", err)
		return
	}
	st := persistedState{Config: rawConfig, ConfigHash: hash}
	data, err := json.Marshal(st)
	if err != nil {
		return
	}
	if err := os.WriteFile(a.stateFilePath(), data, 0o600); err != nil {
		logger.Warningf("node agent: save state failed: %v", err)
	}
}

func (a *Agent) restorePersistedState() {
	data, err := os.ReadFile(a.stateFilePath())
	if err != nil || len(data) == 0 {
		return
	}
	var st persistedState
	if err := json.Unmarshal(data, &st); err != nil || len(st.Config) == 0 {
		return
	}
	logger.Infof("Restoring last Xray config from %s...", a.stateFilePath())
	if _, err := a.applyConfig(st.Config, st.ConfigHash, true); err != nil {
		logger.Warningf("node agent: restore state failed (waiting for panel sync): %v", err)
	}
}

func (a *Agent) ensureCertificate() (tls.Certificate, error) {
	certFile := strings.TrimSpace(a.cfg.CertFile)
	keyFile := strings.TrimSpace(a.cfg.KeyFile)

	if certFile != "" && keyFile != "" {
		return tls.LoadX509KeyPair(certFile, keyFile)
	}

	if err := os.MkdirAll(a.cfg.DataDir, 0o750); err != nil {
		return tls.Certificate{}, err
	}
	autoCert := filepath.Join(a.cfg.DataDir, "node.crt")
	autoKey := filepath.Join(a.cfg.DataDir, "node.key")
	if _, err := os.Stat(autoCert); err == nil {
		if _, kErr := os.Stat(autoKey); kErr == nil {
			return tls.LoadX509KeyPair(autoCert, autoKey)
		}
	}

	certPEM, keyPEM, err := GenerateNodeCertificate("")
	if err != nil {
		return tls.Certificate{}, err
	}
	if err := os.WriteFile(autoCert, []byte(certPEM), 0o644); err != nil {
		return tls.Certificate{}, err
	}
	if err := os.WriteFile(autoKey, []byte(keyPEM), 0o600); err != nil {
		return tls.Certificate{}, err
	}
	logger.Infof("Generated self-signed node TLS certificate at %s", autoCert)
	return tls.X509KeyPair([]byte(certPEM), []byte(keyPEM))
}

func (a *Agent) Run() error {
	if strings.TrimSpace(a.cfg.Token) == "" {
		return errors.New("node authentication token is required (-token or XUI_NODE_TOKEN)")
	}

	cert, err := a.ensureCertificate()
	if err != nil {
		return fmt.Errorf("load node TLS certificate: %w", err)
	}

	// Prime initial CPU percent reading so /health stays non-blocking.
	_, _ = cpu.Percent(0, false)

	// Resume previously pushed config immediately across node reboots.
	a.restorePersistedState()

	mux := http.NewServeMux()
	mux.HandleFunc("/api/node/health", a.withAuth(a.handleHealth))
	mux.HandleFunc("/api/node/start", a.withAuth(a.handleStart))
	mux.HandleFunc("/api/node/stop", a.withAuth(a.handleStop))
	mux.HandleFunc("/api/node/traffic", a.withAuth(a.handleTraffic))
	mux.HandleFunc("/api/node/hotSync", a.withAuth(a.handleHotSync))
	mux.HandleFunc("/api/node/logs", a.withAuth(a.handleLogs))

	addr := net.JoinHostPort(a.cfg.Listen, fmt.Sprintf("%d", a.cfg.Port))
	a.httpServer = &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		TLSConfig: &tls.Config{
			MinVersion:   tls.VersionTLS12,
			Certificates: []tls.Certificate{cert},
		},
	}

	ln, err := tls.Listen("tcp", addr, a.httpServer.TLSConfig)
	if err != nil {
		return fmt.Errorf("listen %s: %w", addr, err)
	}

	go a.watchdogLoop()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	errCh := make(chan error, 1)
	go func() {
		logger.Infof("TX-UI Node Agent %s listening on https://%s", config.GetVersion(), addr)
		if serveErr := a.httpServer.Serve(ln); serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
			errCh <- serveErr
		} else {
			errCh <- nil
		}
	}()

	select {
	case <-sigCh:
		logger.Info("Shutting down TX-UI Node Agent...")
		a.Stop()
		return nil
	case serveErr := <-errCh:
		a.Stop()
		return serveErr
	}
}

func (a *Agent) Stop() {
	a.stopOnce.Do(func() {
		close(a.stopCh)
		if a.httpServer != nil {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			_ = a.httpServer.Shutdown(ctx)
			cancel()
		}
		a.mu.Lock()
		if a.proc != nil && a.proc.IsRunning() {
			_ = a.proc.Stop()
		}
		a.mu.Unlock()
	})
}

func (a *Agent) watchdogLoop() {
	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-a.stopCh:
			return
		case <-ticker.C:
			a.mu.Lock()
			crashed := !a.manuallyStopped && len(a.lastConfigJSON) > 0 && (a.proc == nil || !a.proc.IsRunning())
			raw := a.lastConfigJSON
			hash := a.currentHash
			if crashed {
				a.crashStrikes++
			} else {
				a.crashStrikes = 0
			}
			shouldRecover := crashed && a.crashStrikes >= 2
			a.mu.Unlock()

			if shouldRecover {
				logger.Warning("node agent: local Xray core stopped unexpectedly, restarting...")
				if _, err := a.applyConfig(raw, hash, true); err != nil {
					logger.Errorf("node agent: Xray restart failed: %v", err)
				}
			}
		}
	}
}

func (a *Agent) withAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		if !strings.HasPrefix(auth, "Bearer ") {
			writeJSON(w, http.StatusUnauthorized, map[string]interface{}{"ok": false, "error": "unauthorized"})
			return
		}
		token := strings.TrimPrefix(auth, "Bearer ")
		if subtle.ConstantTimeCompare([]byte(token), []byte(a.cfg.Token)) != 1 {
			writeJSON(w, http.StatusUnauthorized, map[string]interface{}{"ok": false, "error": "invalid token"})
			return
		}
		next(w, r)
	}
}

func writeJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func (a *Agent) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}

	a.mu.Lock()
	running := a.proc != nil && a.proc.IsRunning()
	xrayVer := ""
	xrayErr := a.lastErr
	if a.proc != nil {
		xrayVer = a.proc.GetVersion()
		if !running {
			if res := a.proc.GetResult(); res != "" {
				xrayErr = res
			} else if err := a.proc.GetErr(); err != nil {
				xrayErr = err.Error()
			}
		}
	}
	hash := a.currentHash
	a.mu.Unlock()

	cpuPct := 0.0
	if vals, err := cpu.Percent(0, false); err == nil && len(vals) > 0 {
		cpuPct = vals[0]
	}
	var memUsed, memTotal uint64
	if vm, err := mem.VirtualMemory(); err == nil && vm != nil {
		memUsed = vm.Used
		memTotal = vm.Total
	}

	writeJSON(w, http.StatusOK, HealthResponse{
		Version:     config.GetVersion(),
		XrayVersion: xrayVer,
		XrayRunning: running,
		XrayError:   xrayErr,
		ConfigHash:  hash,
		CpuUsage:    cpuPct,
		MemUsed:     memUsed,
		MemTotal:    memTotal,
		Uptime:      uint64(time.Since(a.startTime).Seconds()),
		Timestamp:   time.Now().Unix(),
	})
}

func (a *Agent) handleStart(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}

	var req StartRequest
	if err := json.NewDecoder(io.LimitReader(r.Body, 32*1024*1024)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, StartResponse{OK: false, Error: err.Error()})
		return
	}
	if len(req.Config) == 0 {
		writeJSON(w, http.StatusBadRequest, StartResponse{OK: false, Error: "empty config"})
		return
	}
	if req.ConfigHash == "" {
		req.ConfigHash = ConfigHash(req.Config)
	}

	resp, err := a.applyConfig(req.Config, req.ConfigHash, req.Force)
	if err != nil {
		resp.OK = false
		resp.Error = err.Error()
		writeJSON(w, http.StatusOK, resp)
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func sanitizeNodeXrayConfig(cfg *xray.Config) {
	if cfg == nil {
		return
	}

	// Ensure log directories exist or fall back cleanly on the remote host.
	if len(cfg.LogConfig) > 0 {
		var logMap map[string]interface{}
		if json.Unmarshal(cfg.LogConfig, &logMap) == nil && logMap != nil {
			changed := false
			for _, key := range []string{"access", "error"} {
				if val, ok := logMap[key].(string); ok && val != "" && val != "none" {
					dir := filepath.Dir(val)
					if dir != "" && dir != "." {
						if err := os.MkdirAll(dir, 0o750); err != nil {
							logMap[key] = ""
							changed = true
						}
					} else {
						nodeLogDir := config.GetLogFolder()
						_ = os.MkdirAll(nodeLogDir, 0o750)
						logMap[key] = filepath.Join(nodeLogDir, filepath.Base(val))
						changed = true
					}
				}
			}
			if changed {
				if raw, err := json.Marshal(logMap); err == nil {
					cfg.LogConfig = raw
				}
			}
		}
	}

	// Pick an open loopback port for internal HandlerService/StatsService if template's API port is busy.
	for i := range cfg.InboundConfigs {
		if cfg.InboundConfigs[i].Tag != "api" {
			continue
		}
		port := cfg.InboundConfigs[i].Port
		if port <= 0 {
			port = 62789
		}
		if ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port)); err == nil {
			ln.Close()
		} else if ln2, err2 := net.Listen("tcp", "127.0.0.1:0"); err2 == nil {
			freePort := ln2.Addr().(*net.TCPAddr).Port
			ln2.Close()
			cfg.InboundConfigs[i].Port = freePort
		}
		break
	}
}

func (a *Agent) applyConfig(rawConfig json.RawMessage, hash string, force bool) (StartResponse, error) {
	cfg := &xray.Config{}
	if err := json.Unmarshal(rawConfig, cfg); err != nil {
		return StartResponse{}, fmt.Errorf("invalid xray config json: %w", err)
	}
	sanitizeNodeXrayConfig(cfg)

	a.mu.Lock()
	defer a.mu.Unlock()

	if !force && a.proc != nil && a.proc.IsRunning() && a.currentHash == hash {
		return StartResponse{
			OK:          true,
			XrayVersion: a.proc.GetVersion(),
			XrayRunning: true,
			ConfigHash:  a.currentHash,
		}, nil
	}

	if a.proc != nil && a.proc.IsRunning() {
		a.collectLockedTraffic()
		_ = a.proc.Stop()
	}

	a.manuallyStopped = false
	proc := xray.NewProcess(cfg)
	if err := proc.Start(); err != nil {
		a.lastErr = err.Error()
		a.proc = proc
		return StartResponse{
			OK:          false,
			Error:       err.Error(),
			XrayVersion: proc.GetVersion(),
			XrayRunning: false,
			ConfigHash:  a.currentHash,
		}, err
	}

	a.proc = proc
	a.currentConfig = cfg
	a.currentHash = hash
	a.lastConfigJSON = rawConfig
	a.lastErr = ""
	a.crashStrikes = 0
	a.saveState(rawConfig, hash)

	return StartResponse{
		OK:          true,
		XrayVersion: proc.GetVersion(),
		XrayRunning: true,
		ConfigHash:  hash,
	}, nil
}

func (a *Agent) handleStop(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	a.mu.Lock()
	a.manuallyStopped = true
	var stopErr error
	if a.proc != nil && a.proc.IsRunning() {
		a.collectLockedTraffic()
		stopErr = a.proc.Stop()
	}
	a.mu.Unlock()
	if stopErr != nil {
		writeJSON(w, http.StatusOK, map[string]interface{}{"ok": false, "error": stopErr.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"ok": true})
}

func mergeTrafficBatches(existing *pendingTrafficBatch, traffics []*xray.Traffic, clientTraffics []*xray.ClientTraffic, onlines []string) *pendingTrafficBatch {
	if existing == nil {
		if len(traffics) == 0 && len(clientTraffics) == 0 {
			return &pendingTrafficBatch{
				OnlineClients: onlines,
			}
		}
		return &pendingTrafficBatch{
			BatchID:        fmt.Sprintf("%d", time.Now().UnixNano()),
			Traffics:       traffics,
			ClientTraffics: clientTraffics,
			OnlineClients:  onlines,
		}
	}

	// Merge deltas into unacknowledged pending batch so no byte is ever dropped on transient errors.
	tagMap := make(map[string]*xray.Traffic, len(existing.Traffics))
	for _, t := range existing.Traffics {
		key := fmt.Sprintf("%t:%s", t.IsInbound, t.Tag)
		tagMap[key] = t
	}
	for _, t := range traffics {
		key := fmt.Sprintf("%t:%s", t.IsInbound, t.Tag)
		if cur, ok := tagMap[key]; ok {
			cur.Up += t.Up
			cur.Down += t.Down
		} else {
			cp := *t
			tagMap[key] = &cp
			existing.Traffics = append(existing.Traffics, &cp)
		}
	}

	emailMap := make(map[string]*xray.ClientTraffic, len(existing.ClientTraffics))
	for _, ct := range existing.ClientTraffics {
		emailMap[ct.Email] = ct
	}
	for _, ct := range clientTraffics {
		if cur, ok := emailMap[ct.Email]; ok {
			cur.Up += ct.Up
			cur.Down += ct.Down
		} else {
			cp := *ct
			emailMap[ct.Email] = &cp
			existing.ClientTraffics = append(existing.ClientTraffics, &cp)
		}
	}

	existing.OnlineClients = onlines
	if existing.BatchID == "" && (len(existing.Traffics) > 0 || len(existing.ClientTraffics) > 0) {
		existing.BatchID = fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return existing
}

// collectLockedTraffic queries Xray StatsService (resetting Xray's counters) and merges
// deltas into pendingTraffic so no traffic is lost across restarts or transient errors.
// Caller must hold a.mu.
func (a *Agent) collectLockedTraffic() (bool, *pendingTrafficBatch, []string) {
	running := a.proc != nil && a.proc.IsRunning()
	var traffics []*xray.Traffic
	var clientTraffics []*xray.ClientTraffic
	var onlines []string

	if running && a.proc.GetAPIPort() > 0 {
		var api xray.XrayAPI
		if err := api.Init(a.proc.GetAPIPort()); err == nil {
			t, ct, qErr := api.GetTraffic(true)
			api.Close()
			if qErr == nil {
				traffics = t
				clientTraffics = ct
				seenOnline := make(map[string]struct{})
				for _, c := range ct {
					if c.Email != "" && (c.Up+c.Down) > 0 {
						if _, dup := seenOnline[c.Email]; !dup {
							seenOnline[c.Email] = struct{}{}
							onlines = append(onlines, c.Email)
						}
					}
				}
			}
		}
	}

	merged := mergeTrafficBatches(a.pendingTraffic, traffics, clientTraffics, onlines)
	if merged.BatchID != "" {
		a.pendingTraffic = merged
	} else {
		a.pendingTraffic = nil
	}
	return running, merged, onlines
}

func (a *Agent) handleTraffic(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}

	var req TrafficRequest
	if r.Body != nil {
		_ = json.NewDecoder(io.LimitReader(r.Body, 1024*1024)).Decode(&req)
	}

	a.mu.Lock()
	defer a.mu.Unlock()

	if a.pendingTraffic != nil && req.AckBatchID != "" && req.AckBatchID == a.pendingTraffic.BatchID {
		a.pendingTraffic = nil
	}

	running, merged, onlines := a.collectLockedTraffic()

	writeJSON(w, http.StatusOK, TrafficResponse{
		BatchID:        merged.BatchID,
		Traffics:       merged.Traffics,
		ClientTraffics: merged.ClientTraffics,
		OnlineClients:  onlines,
		XrayRunning:    running,
		ConfigHash:     a.currentHash,
	})
}

func (a *Agent) handleHotSync(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}

	var req HotSyncRequest
	if err := json.NewDecoder(io.LimitReader(r.Body, 16*1024*1024)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, HotSyncResponse{OK: false, Error: err.Error()})
		return
	}

	a.mu.Lock()
	defer a.mu.Unlock()

	if a.proc == nil || !a.proc.IsRunning() || a.proc.GetAPIPort() <= 0 {
		writeJSON(w, http.StatusOK, HotSyncResponse{OK: false, NeedRestart: true, Error: "xray is not running"})
		return
	}

	var api xray.XrayAPI
	if err := api.Init(a.proc.GetAPIPort()); err != nil {
		writeJSON(w, http.StatusOK, HotSyncResponse{OK: false, NeedRestart: true, Error: err.Error()})
		return
	}
	defer api.Close()

	applied := 0
	for _, op := range req.Ops {
		var opErr error
		switch op.Action {
		case "add_user":
			opErr = api.AddUser(op.Protocol, op.InboundTag, op.User)
			if opErr != nil && strings.Contains(opErr.Error(), "already exists") {
				_ = api.RemoveUser(op.InboundTag, op.Email)
				opErr = api.AddUser(op.Protocol, op.InboundTag, op.User)
			}
		case "remove_user":
			opErr = api.RemoveUser(op.InboundTag, op.Email)
			if opErr != nil && strings.Contains(strings.ToLower(opErr.Error()), "not found") {
				opErr = nil
			}
		case "add_inbound":
			opErr = api.AddInbound(op.InboundJSON)
		case "del_inbound":
			opErr = api.DelInbound(op.InboundTag)
			if opErr != nil && strings.Contains(strings.ToLower(opErr.Error()), "not found") {
				opErr = nil
			}
		default:
			opErr = fmt.Errorf("unknown hotSync action: %s", op.Action)
		}

		if opErr != nil {
			writeJSON(w, http.StatusOK, HotSyncResponse{
				OK:          false,
				NeedRestart: true,
				Applied:     applied,
				Error:       opErr.Error(),
				ConfigHash:  a.currentHash,
			})
			return
		}
		applied++
	}

	if req.NewConfigHash != "" {
		a.currentHash = req.NewConfigHash
	}

	writeJSON(w, http.StatusOK, HotSyncResponse{
		OK:          true,
		NeedRestart: false,
		Applied:     applied,
		ConfigHash:  a.currentHash,
	})
}

func (a *Agent) handleLogs(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}

	a.mu.Lock()
	var xrayRes string
	if a.proc != nil {
		xrayRes = a.proc.GetResult()
	}
	logPath := ""
	if a.currentConfig != nil && len(a.currentConfig.LogConfig) > 0 {
		var logMap map[string]interface{}
		if json.Unmarshal(a.currentConfig.LogConfig, &logMap) == nil {
			if ep, ok := logMap["error"].(string); ok && ep != "" && ep != "none" {
				logPath = ep
			}
		}
	}
	a.mu.Unlock()

	var lines []string
	if logPath != "" {
		if data, err := os.ReadFile(logPath); err == nil {
			all := strings.Split(strings.TrimRight(string(data), "\r\n"), "\n")
			if len(all) > 100 {
				all = all[len(all)-100:]
			}
			lines = all
		}
	}
	if len(lines) == 0 && xrayRes != "" {
		lines = []string{xrayRes}
	}

	writeJSON(w, http.StatusOK, LogsResponse{
		Lines:      lines,
		XrayResult: xrayRes,
	})
}
