package node

import (
	"bufio"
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
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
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

	// Lock ordering rule: always acquire configMu before mu if both are needed.
	configMu      sync.Mutex
	apiClient     *xray.XrayAPI
	apiClientPort int

	mu              sync.RWMutex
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
		baseDir := config.GetDBFolderPath()
		portDir := filepath.Join(baseDir, fmt.Sprintf("node-%d", cfg.Port))
		legacyDir := filepath.Join(baseDir, "node")
		if _, err := os.Stat(portDir); err == nil || cfg.Port != 62050 {
			cfg.DataDir = portDir
		} else if _, err := os.Stat(legacyDir); err == nil {
			cfg.DataDir = legacyDir
		} else {
			cfg.DataDir = portDir
		}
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

func (a *Agent) xrayConfigFilePath() string {
	return filepath.Join(a.cfg.DataDir, "config.json")
}

func (a *Agent) defaultErrorLogPath() string {
	return filepath.Join(a.cfg.DataDir, "xray-error.log")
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
	target := a.stateFilePath()
	tmp := target + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		logger.Warningf("node agent: write state failed: %v", err)
		return
	}
	if err := os.Rename(tmp, target); err != nil {
		_ = os.Remove(tmp)
		logger.Warningf("node agent: save state rename failed: %v", err)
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

	if (certFile != "") != (keyFile != "") {
		return tls.Certificate{}, errors.New("both node TLS certificate (-cert) and private key (-key) must be provided together")
	}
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
		a.configMu.Lock()
		a.closeAPIClientLocked()
		a.mu.RLock()
		proc := a.proc
		a.mu.RUnlock()
		if proc != nil && proc.IsRunning() {
			_ = proc.Stop()
		}
		a.configMu.Unlock()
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

var hostTelemetry struct {
	mu         sync.Mutex
	lastSample time.Time
	cpuPct     float64
	memUsed    uint64
	memTotal   uint64
}

func collectHostTelemetry() (cpuPct float64, memUsed uint64, memTotal uint64) {
	hostTelemetry.mu.Lock()
	defer hostTelemetry.mu.Unlock()

	if !hostTelemetry.lastSample.IsZero() && time.Since(hostTelemetry.lastSample) < 2*time.Second {
		return hostTelemetry.cpuPct, hostTelemetry.memUsed, hostTelemetry.memTotal
	}
	if vals, err := cpu.Percent(0, false); err == nil && len(vals) > 0 {
		hostTelemetry.cpuPct = vals[0]
	}
	if vm, err := mem.VirtualMemory(); err == nil && vm != nil {
		hostTelemetry.memUsed = vm.Used
		hostTelemetry.memTotal = vm.Total
	}
	hostTelemetry.lastSample = time.Now()
	return hostTelemetry.cpuPct, hostTelemetry.memUsed, hostTelemetry.memTotal
}

func (a *Agent) statusSnapshot() (running bool, xrayVer, xrayErr, hash string) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	running = a.proc != nil && a.proc.IsRunning()
	xrayErr = a.lastErr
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
	hash = a.currentHash
	return running, xrayVer, xrayErr, hash
}

func (a *Agent) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}

	running, xrayVer, xrayErr, hash := a.statusSnapshot()
	cpuPct, memUsed, memTotal := collectHostTelemetry()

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

func sanitizeNodeXrayConfig(cfg *xray.Config, dataDir string) {
	if cfg == nil {
		return
	}
	defaultErrLog := filepath.Join(dataDir, "xray-error.log")
	_ = os.MkdirAll(dataDir, 0o750)

	// Ensure Xray log paths are writable and isolated per node data directory,
	// falling back to <dataDir>/xray-error.log whenever error logging is left blank.
	var logMap map[string]interface{}
	if len(cfg.LogConfig) > 0 {
		_ = json.Unmarshal(cfg.LogConfig, &logMap)
	}
	if logMap == nil {
		logMap = make(map[string]interface{})
	}
	changed := false
	for _, key := range []string{"error", "access"} {
		val, _ := logMap[key].(string)
		val = strings.TrimSpace(val)
		if val == "none" {
			continue
		}
		if val == "" {
			if key == "error" {
				logMap[key] = defaultErrLog
				changed = true
			}
			continue
		}
		if !filepath.IsAbs(val) {
			logMap[key] = filepath.Join(dataDir, filepath.Base(val))
			changed = true
			continue
		}
		dir := filepath.Dir(val)
		if dir != "" && dir != "." {
			if err := os.MkdirAll(dir, 0o750); err != nil {
				if key == "error" {
					logMap[key] = defaultErrLog
				} else {
					logMap[key] = "none"
				}
				changed = true
			}
		}
	}
	if lvl, _ := logMap["loglevel"].(string); strings.TrimSpace(lvl) == "" {
		logMap["loglevel"] = "warning"
		changed = true
	}
	if changed || len(cfg.LogConfig) == 0 {
		if raw, err := json.Marshal(logMap); err == nil {
			cfg.LogConfig = raw
		}
	}

	// Pick an open loopback port for internal HandlerService/StatsService if template's API port is busy.
	for i := range cfg.InboundConfigs {
		if cfg.InboundConfigs[i].Tag != "api" {
			continue
		}
		origPort := cfg.InboundConfigs[i].PrimaryPort()
		port := origPort
		if port <= 0 {
			port = 62789
		}
		if ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port)); err == nil {
			ln.Close()
			if origPort <= 0 {
				cfg.InboundConfigs[i].Port, _ = json.Marshal(port)
			}
		} else if ln2, err2 := net.Listen("tcp", "127.0.0.1:0"); err2 == nil {
			freePort := ln2.Addr().(*net.TCPAddr).Port
			ln2.Close()
			cfg.InboundConfigs[i].Port, _ = json.Marshal(freePort)
		}
		break
	}
}

func (a *Agent) getAPIClientLocked(apiPort int) (*xray.XrayAPI, error) {
	if apiPort <= 0 {
		return nil, fmt.Errorf("invalid api port: %d", apiPort)
	}
	if a.apiClient != nil && a.apiClientPort == apiPort {
		return a.apiClient, nil
	}
	a.closeAPIClientLocked()
	client := &xray.XrayAPI{}
	if err := client.Init(apiPort); err != nil {
		return nil, err
	}
	a.apiClient = client
	a.apiClientPort = apiPort
	return client, nil
}

func (a *Agent) closeAPIClientLocked() {
	if a.apiClient != nil {
		a.apiClient.Close()
		a.apiClient = nil
		a.apiClientPort = 0
	}
}

func (a *Agent) applyConfig(rawConfig json.RawMessage, hash string, force bool) (StartResponse, error) {
	a.configMu.Lock()
	defer a.configMu.Unlock()

	// Fast path: identical hash already running avoids JSON decoding and Xray restart.
	if !force && hash != "" {
		a.mu.RLock()
		if a.proc != nil && a.proc.IsRunning() && a.currentHash == hash {
			ver := a.proc.GetVersion()
			a.mu.RUnlock()
			return StartResponse{
				OK:          true,
				XrayVersion: ver,
				XrayRunning: true,
				ConfigHash:  hash,
			}, nil
		}
		a.mu.RUnlock()
	}

	cfg := &xray.Config{}
	if err := json.Unmarshal(rawConfig, cfg); err != nil {
		return StartResponse{}, fmt.Errorf("invalid xray config json: %w", err)
	}

	a.mu.RLock()
	oldProc := a.proc
	prevHash := a.currentHash
	a.mu.RUnlock()

	if oldProc != nil && oldProc.IsRunning() {
		a.collectTrafficUnderConfigLock()
		a.closeAPIClientLocked()
		_ = oldProc.Stop()
	} else {
		a.closeAPIClientLocked()
	}

	sanitizeNodeXrayConfig(cfg, a.cfg.DataDir)

	if err := os.MkdirAll(a.cfg.DataDir, 0o750); err != nil {
		return StartResponse{}, fmt.Errorf("prepare node data dir: %w", err)
	}

	proc := xray.NewNodeProcess(cfg, a.xrayConfigFilePath())
	if err := proc.Start(); err != nil {
		a.mu.Lock()
		a.lastErr = err.Error()
		a.proc = proc
		a.currentConfig = cfg
		a.mu.Unlock()
		return StartResponse{
			OK:          false,
			Error:       err.Error(),
			XrayVersion: proc.GetVersion(),
			XrayRunning: false,
			ConfigHash:  prevHash,
		}, err
	}

	a.mu.Lock()
	a.manuallyStopped = false
	a.proc = proc
	a.currentConfig = cfg
	a.currentHash = hash
	a.lastConfigJSON = rawConfig
	a.lastErr = ""
	a.crashStrikes = 0
	a.mu.Unlock()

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
	a.configMu.Lock()
	defer a.configMu.Unlock()

	a.mu.Lock()
	a.manuallyStopped = true
	proc := a.proc
	a.mu.Unlock()

	var stopErr error
	if proc != nil && proc.IsRunning() {
		a.collectTrafficUnderConfigLock()
		a.closeAPIClientLocked()
		stopErr = proc.Stop()
	} else {
		a.closeAPIClientLocked()
	}
	if stopErr != nil {
		writeJSON(w, http.StatusOK, map[string]interface{}{"ok": false, "error": stopErr.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"ok": true})
}

var trafficBatchSeq atomic.Uint64

func nextTrafficBatchID() string {
	return fmt.Sprintf("%d-%d", time.Now().UnixNano(), trafficBatchSeq.Add(1))
}

func mergeTrafficBatches(existing *pendingTrafficBatch, traffics []*xray.Traffic, clientTraffics []*xray.ClientTraffic, onlines []string) *pendingTrafficBatch {
	if existing == nil {
		if len(traffics) == 0 && len(clientTraffics) == 0 {
			return &pendingTrafficBatch{
				OnlineClients: onlines,
			}
		}
		return &pendingTrafficBatch{
			BatchID:        nextTrafficBatchID(),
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
	if len(traffics) > 0 || len(clientTraffics) > 0 || (existing.BatchID == "" && (len(existing.Traffics) > 0 || len(existing.ClientTraffics) > 0)) {
		existing.BatchID = nextTrafficBatchID()
	}
	return existing
}

// collectTrafficUnderConfigLock queries Xray StatsService using the pooled gRPC client
// and merges deltas into pendingTraffic. Caller must hold a.configMu.
func (a *Agent) collectTrafficUnderConfigLock() (bool, *pendingTrafficBatch, []string) {
	a.mu.RLock()
	proc := a.proc
	a.mu.RUnlock()

	running := proc != nil && proc.IsRunning()
	var traffics []*xray.Traffic
	var clientTraffics []*xray.ClientTraffic
	var onlines []string

	if running && proc.GetAPIPort() > 0 {
		apiPort := proc.GetAPIPort()
		if api, err := a.getAPIClientLocked(apiPort); err == nil {
			t, ct, qErr := api.GetTraffic(true)
			if qErr != nil {
				// Reconnect once if pooled gRPC channel went stale.
				a.closeAPIClientLocked()
				if api2, err2 := a.getAPIClientLocked(apiPort); err2 == nil {
					t, ct, qErr = api2.GetTraffic(true)
				}
			}
			if qErr == nil {
				traffics = t
				clientTraffics = ct
				seenOnline := make(map[string]struct{}, len(ct))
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

	a.mu.Lock()
	merged := mergeTrafficBatches(a.pendingTraffic, traffics, clientTraffics, onlines)
	if merged.BatchID != "" {
		a.pendingTraffic = merged
	} else {
		a.pendingTraffic = nil
	}
	a.mu.Unlock()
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

	a.configMu.Lock()
	if req.AckBatchID != "" {
		a.mu.Lock()
		if a.pendingTraffic != nil && req.AckBatchID == a.pendingTraffic.BatchID {
			a.pendingTraffic = nil
		}
		a.mu.Unlock()
	}

	running, merged, onlines := a.collectTrafficUnderConfigLock()
	a.configMu.Unlock()

	_, xrayVer, xrayErr, currentHash := a.statusSnapshot()
	cpuPct, memUsed, memTotal := collectHostTelemetry()

	writeJSON(w, http.StatusOK, TrafficResponse{
		BatchID:        merged.BatchID,
		Traffics:       merged.Traffics,
		ClientTraffics: merged.ClientTraffics,
		OnlineClients:  onlines,
		XrayRunning:    running,
		ConfigHash:     currentHash,
		Version:        config.GetVersion(),
		XrayVersion:    xrayVer,
		XrayError:      xrayErr,
		CpuUsage:       cpuPct,
		MemUsed:        memUsed,
		MemTotal:       memTotal,
		Uptime:         uint64(time.Since(a.startTime).Seconds()),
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

	a.configMu.Lock()
	defer a.configMu.Unlock()

	a.mu.RLock()
	proc := a.proc
	currentHash := a.currentHash
	a.mu.RUnlock()

	if proc == nil || !proc.IsRunning() || proc.GetAPIPort() <= 0 {
		writeJSON(w, http.StatusOK, HotSyncResponse{OK: false, NeedRestart: true, Error: "xray is not running"})
		return
	}

	api, err := a.getAPIClientLocked(proc.GetAPIPort())
	if err != nil {
		writeJSON(w, http.StatusOK, HotSyncResponse{OK: false, NeedRestart: true, Error: err.Error()})
		return
	}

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
			a.closeAPIClientLocked()
			writeJSON(w, http.StatusOK, HotSyncResponse{
				OK:          false,
				NeedRestart: true,
				Applied:     applied,
				Error:       opErr.Error(),
				ConfigHash:  currentHash,
			})
			return
		}
		applied++
	}

	if req.NewConfigHash != "" {
		a.mu.Lock()
		a.currentHash = req.NewConfigHash
		if len(req.NewConfig) > 0 {
			a.lastConfigJSON = req.NewConfig
		}
		savedConfig := a.lastConfigJSON
		savedHash := a.currentHash
		currentHash = req.NewConfigHash
		a.mu.Unlock()
		if len(savedConfig) > 0 {
			a.saveState(savedConfig, savedHash)
		}
	}

	writeJSON(w, http.StatusOK, HotSyncResponse{
		OK:          true,
		NeedRestart: false,
		Applied:     applied,
		ConfigHash:  currentHash,
	})
}

// readLastLines tails up to maxLines from the final maxBytes of path without reading the whole file into memory.
func readLastLines(path string, maxLines int, maxBytes int64) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	size := info.Size()
	if size == 0 {
		return nil, nil
	}

	seeked := false
	if maxBytes > 0 && size > maxBytes {
		if _, err := f.Seek(size-maxBytes, io.SeekStart); err != nil {
			return nil, err
		}
		seeked = true
	}

	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 16*1024), 512*1024)
	if seeked && !scanner.Scan() {
		return nil, scanner.Err()
	}

	ring := make([]string, 0, maxLines)
	for scanner.Scan() {
		line := strings.TrimRight(scanner.Text(), "\r\n")
		if line == "" {
			continue
		}
		if len(ring) < maxLines {
			ring = append(ring, line)
		} else {
			copy(ring, ring[1:])
			ring[len(ring)-1] = line
		}
	}
	if err := scanner.Err(); err != nil {
		return ring, err
	}
	return ring, nil
}

func (a *Agent) handleLogs(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}

	limit := 200
	if rawLim := strings.TrimSpace(r.URL.Query().Get("limit")); rawLim != "" {
		if v, err := strconv.Atoi(rawLim); err == nil && v > 0 {
			if v > 500 {
				v = 500
			}
			limit = v
		}
	}

	a.mu.RLock()
	proc := a.proc
	lastErr := a.lastErr
	cfg := a.currentConfig
	a.mu.RUnlock()

	var xrayRes string
	var procLines []string
	if proc != nil {
		xrayRes = proc.GetResult()
		procLines = proc.GetRecentLogs(limit)
	}
	if xrayRes == "" && lastErr != "" {
		xrayRes = lastErr
	}

	logPath := ""
	explicitNone := false
	if cfg != nil && len(cfg.LogConfig) > 0 {
		var logMap map[string]interface{}
		if json.Unmarshal(cfg.LogConfig, &logMap) == nil && logMap != nil {
			if ep, ok := logMap["error"].(string); ok {
				ep = strings.TrimSpace(ep)
				if ep == "none" {
					explicitNone = true
				} else if ep != "" {
					logPath = ep
				}
			}
		}
	}
	if logPath == "" && !explicitNone {
		logPath = a.defaultErrorLogPath()
	}

	var lines []string
	source := ""
	if logPath != "" {
		if tailed, err := readLastLines(logPath, limit, 128*1024); err == nil && len(tailed) > 0 {
			lines = tailed
			source = "file"
		}
	}
	if len(lines) == 0 && len(procLines) > 0 {
		lines = procLines
		source = "buffer"
	} else if len(lines) == 0 && xrayRes != "" {
		lines = []string{xrayRes}
		source = "status"
	}

	writeJSON(w, http.StatusOK, LogsResponse{
		Lines:      lines,
		XrayResult: xrayRes,
		LogPath:    logPath,
		Source:     source,
	})
}
