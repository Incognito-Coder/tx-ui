package service

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net"
	"net/http"
	"sync"
	"time"

	"x-ui/internal/database"
	"x-ui/internal/database/model"
	"x-ui/internal/logger"
	"x-ui/internal/node"
	"x-ui/internal/util/wireguard"
	"x-ui/xray"

	"gorm.io/gorm"
	"strconv"
	"strings"
)

type cachedNodeClient struct {
	certHash string
	client   *http.Client
}

var (
	nodeClientMu      sync.RWMutex
	nodeClients       = make(map[int]*cachedNodeClient)
	nodeOpLocksMu     sync.Mutex
	nodeOpLocks       = make(map[int]*sync.Mutex)
	nodeDirtyMu       sync.Mutex
	nodeDirty         = make(map[int]uint64)
	nodeForceSync     = make(map[int]uint64)
	nodeConfigCheckMu sync.Mutex
	nodeConfigCheckAt = make(map[int]time.Time)
	nodeAckMu         sync.Mutex
	nodeAckBatchIDs   = make(map[int]string)
	nodeOnlineMu      sync.RWMutex
	nodeOnlineMap     = make(map[int][]string)

	nodePollMu        sync.Mutex

	// trafficPersistMu serializes traffic commits and node telemetry writes to prevent SQLite contention.
	trafficPersistMu sync.Mutex
)

const (
	nodeConfigDriftCheckInterval = time.Minute
	maxConcurrentNodePolls       = 8
)

func LockTrafficPersist() {
	trafficPersistMu.Lock()
}

func UnlockTrafficPersist() {
	trafficPersistMu.Unlock()
}

func getNodeOpLock(nodeId int) *sync.Mutex {
	nodeOpLocksMu.Lock()
	defer nodeOpLocksMu.Unlock()
	if l, ok := nodeOpLocks[nodeId]; ok {
		return l
	}
	l := &sync.Mutex{}
	nodeOpLocks[nodeId] = l
	return l
}

func MarkNodeDirty(nodeId int) {
	if nodeId <= 0 {
		return
	}
	nodeDirtyMu.Lock()
	nodeDirty[nodeId]++
	nodeDirtyMu.Unlock()
}

// MarkNodeForceSync marks a node as needing an unconditional Xray restart on the next sync
// so active sessions of exhausted/expired/disabled clients are terminated immediately.
func MarkNodeForceSync(nodeId int) {
	if nodeId <= 0 {
		return
	}
	nodeDirtyMu.Lock()
	nodeDirty[nodeId]++
	nodeForceSync[nodeId]++
	nodeDirtyMu.Unlock()
}

func snapshotNodeSyncState(nodeId int) (uint64, uint64) {
	nodeDirtyMu.Lock()
	defer nodeDirtyMu.Unlock()
	return nodeDirty[nodeId], nodeForceSync[nodeId]
}

func clearNodeDirty(nodeId int) {
	nodeDirtyMu.Lock()
	delete(nodeDirty, nodeId)
	delete(nodeForceSync, nodeId)
	nodeDirtyMu.Unlock()
}

func clearNodeSyncStateIfUnchanged(nodeId int, dirtyGen, forceGen uint64) {
	nodeDirtyMu.Lock()
	if nodeDirty[nodeId] == dirtyGen {
		delete(nodeDirty, nodeId)
	}
	if nodeForceSync[nodeId] == forceGen {
		delete(nodeForceSync, nodeId)
	}
	nodeDirtyMu.Unlock()
}

func nodeConfigDriftCheckDue(nodeId int) bool {
	nodeConfigCheckMu.Lock()
	defer nodeConfigCheckMu.Unlock()
	checkedAt, ok := nodeConfigCheckAt[nodeId]
	return !ok || time.Since(checkedAt) >= nodeConfigDriftCheckInterval
}

func markNodeConfigChecked(nodeId int) {
	nodeConfigCheckMu.Lock()
	nodeConfigCheckAt[nodeId] = time.Now()
	nodeConfigCheckMu.Unlock()
}

func isNodeDirty(nodeId int) bool {
	nodeDirtyMu.Lock()
	defer nodeDirtyMu.Unlock()
	return nodeDirty[nodeId] > 0
}

func isNodeForceSync(nodeId int) bool {
	nodeDirtyMu.Lock()
	defer nodeDirtyMu.Unlock()
	return nodeForceSync[nodeId] > 0
}

func ResetNodeClientCache(nodeId int) {
	nodeClientMu.Lock()
	delete(nodeClients, nodeId)
	nodeClientMu.Unlock()
}

func SetNodeOnlineClients(nodeId int, emails []string) {
	nodeOnlineMu.Lock()
	defer nodeOnlineMu.Unlock()
	if len(emails) == 0 {
		delete(nodeOnlineMap, nodeId)
		return
	}
	cp := make([]string, len(emails))
	copy(cp, emails)
	nodeOnlineMap[nodeId] = cp
}

func GetRemoteOnlineClients() []string {
	nodeOnlineMu.RLock()
	defer nodeOnlineMu.RUnlock()
	if len(nodeOnlineMap) == 0 {
		return nil
	}
	seen := make(map[string]struct{})
	var res []string
	for _, list := range nodeOnlineMap {
		for _, e := range list {
			if e == "" {
				continue
			}
			if _, ok := seen[e]; !ok {
				seen[e] = struct{}{}
				res = append(res, e)
			}
		}
	}
	return res
}

func CleanupNodeRuntime(nodeId int) {
	ResetNodeClientCache(nodeId)
	clearNodeDirty(nodeId)
	nodeConfigCheckMu.Lock()
	delete(nodeConfigCheckAt, nodeId)
	nodeConfigCheckMu.Unlock()
	SetNodeOnlineClients(nodeId, nil)
	nodeAckMu.Lock()
	delete(nodeAckBatchIDs, nodeId)
	nodeAckMu.Unlock()
}

func getHTTPClientForNode(n *model.Node) (*http.Client, error) {
	certKey := node.ConfigHash([]byte(n.Certificate))

	nodeClientMu.RLock()
	if cached, ok := nodeClients[n.Id]; ok && cached.certHash == certKey {
		nodeClientMu.RUnlock()
		return cached.client, nil
	}
	nodeClientMu.RUnlock()

	tlsCfg := &tls.Config{
		MinVersion:         tls.VersionTLS12,
		InsecureSkipVerify: true, // Pin against exact PEM certificate SHA-256 below.
	}

	if n.Certificate != "" {
		expectedFP, err := node.ParseCertificateFingerprint(n.Certificate)
		if err != nil {
			return nil, fmt.Errorf("invalid node certificate stored on panel: %w", err)
		}
		tlsCfg.VerifyPeerCertificate = func(rawCerts [][]byte, _ [][]*x509.Certificate) error {
			if len(rawCerts) == 0 {
				return fmt.Errorf("node presented no TLS certificates")
			}
			actualFP := sha256.Sum256(rawCerts[0])
			if subtle.ConstantTimeCompare(actualFP[:], expectedFP[:]) != 1 {
				return fmt.Errorf("node TLS certificate fingerprint mismatch")
			}
			return nil
		}
	}

	transport := &http.Transport{
		TLSClientConfig:     tlsCfg,
		MaxIdleConnsPerHost: 4,
		IdleConnTimeout:     60 * time.Second,
		DialContext: (&net.Dialer{
			Timeout:   4 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
	}
	client := &http.Client{
		Transport: transport,
		Timeout:   10 * time.Second,
	}

	nodeClientMu.Lock()
	nodeClients[n.Id] = &cachedNodeClient{
		certHash: certKey,
		client:   client,
	}
	nodeClientMu.Unlock()
	return client, nil
}

func nodeBaseURL(n *model.Node) string {
	hostPort := net.JoinHostPort(n.Address, fmt.Sprintf("%d", n.Port))
	return "https://" + hostPort
}

func doNodeRequest(ctx context.Context, n *model.Node, method, path string, reqBody interface{}, respOut interface{}) error {
	client, err := getHTTPClientForNode(n)
	if err != nil {
		return err
	}

	var bodyReader io.Reader
	if reqBody != nil {
		b, err := json.Marshal(reqBody)
		if err != nil {
			return err
		}
		bodyReader = bytes.NewReader(b)
	}

	req, err := http.NewRequestWithContext(ctx, method, nodeBaseURL(n)+path, bodyReader)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+n.Token)
	if reqBody != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(io.LimitReader(resp.Body, 16*1024*1024))
	if err != nil {
		return err
	}
	if resp.StatusCode == http.StatusUnauthorized {
		return fmt.Errorf("authentication rejected by node (check token)")
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("node HTTP %d: %s", resp.StatusCode, string(respBytes))
	}
	if respOut != nil && len(respBytes) > 0 {
		if err := json.Unmarshal(respBytes, respOut); err != nil {
			return fmt.Errorf("decode node response: %w", err)
		}
	}
	return nil
}

func TestNode(nodeId int) (*node.HealthResponse, int64, error) {
	var ns NodeService
	n, err := ns.GetNode(nodeId)
	if err != nil {
		return nil, 0, err
	}
	return testNodeModel(n)
}

func testNodeModel(n *model.Node) (*node.HealthResponse, int64, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()

	start := time.Now()
	var health node.HealthResponse
	err := doNodeRequest(ctx, n, http.MethodGet, "/api/node/health", nil, &health)
	pingMs := time.Since(start).Milliseconds()
	if err != nil {
		return nil, 0, err
	}
	return &health, pingMs, nil
}

func SyncNode(nodeId int, force bool) error {
	return SyncNodeWithConfig(nodeId, nil, "", force)
}

// SyncNodeWithConfig synchronizes a remote node, reusing a prebuilt Xray config/hash when supplied.
func SyncNodeWithConfig(nodeId int, prebuiltRaw json.RawMessage, prebuiltHash string, force bool) error {
	if nodeId <= 0 {
		return nil
	}
	mu := getNodeOpLock(nodeId)
	mu.Lock()
	defer mu.Unlock()

	var ns NodeService
	n, err := ns.GetNode(nodeId)
	if err != nil {
		return err
	}
	if !n.Enable {
		return stopNodeInternal(n)
	}

	dirtyGen, forceGen := snapshotNodeSyncState(n.Id)
	effectiveForce := force || forceGen > 0

	rawCfg := prebuiltRaw
	cfgHash := prebuiltHash
	if len(rawCfg) == 0 || cfgHash == "" {
		var xs XrayService
		_, rawCfg, cfgHash, err = xs.GetXrayConfigForNode(n.Id, n)
		if err != nil {
			_ = ns.UpdateNodeStatus(n.Id, map[string]interface{}{
				"status":         "error",
				"status_message": err.Error(),
				"updated_at":     time.Now().Unix(),
			})
			MarkNodeDirty(n.Id)
			return err
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	var startResp node.StartResponse
	err = doNodeRequest(ctx, n, http.MethodPost, "/api/node/start", node.StartRequest{
		Config:     rawCfg,
		ConfigHash: cfgHash,
		Force:      effectiveForce,
	}, &startResp)
	if err != nil {
		_ = ns.UpdateNodeStatus(n.Id, map[string]interface{}{
			"status":         "error",
			"status_message": err.Error(),
			"updated_at":     time.Now().Unix(),
		})
		MarkNodeDirty(n.Id)
		return err
	}
	if !startResp.OK {
		errMsg := startResp.Error
		if errMsg == "" {
			errMsg = "node failed to start Xray"
		}
		_ = ns.UpdateNodeStatus(n.Id, map[string]interface{}{
			"status":         "error",
			"status_message": errMsg,
			"xray_version":   startResp.XrayVersion,
			"updated_at":     time.Now().Unix(),
		})
		MarkNodeDirty(n.Id)
		return fmt.Errorf("%s", errMsg)
	}

	clearNodeSyncStateIfUnchanged(n.Id, dirtyGen, forceGen)
	markNodeConfigChecked(n.Id)
	_ = ns.UpdateNodeStatus(n.Id, map[string]interface{}{
		"status":         "connected",
		"status_message": "",
		"xray_version":   startResp.XrayVersion,
		"last_seen":      time.Now().Unix(),
		"updated_at":     time.Now().Unix(),
	})
	return nil
}

func StopNode(nodeId int) error {
	if nodeId <= 0 {
		return nil
	}
	mu := getNodeOpLock(nodeId)
	mu.Lock()
	defer mu.Unlock()

	var ns NodeService
	n, err := ns.GetNode(nodeId)
	if err != nil {
		return err
	}
	return stopNodeInternal(n)
}

func stopNodeInternal(n *model.Node) error {
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	defer cancel()

	err := doNodeRequest(ctx, n, http.MethodPost, "/api/node/stop", nil, nil)
	SetNodeOnlineClients(n.Id, nil)
	if err == nil {
		clearNodeDirty(n.Id)
	}
	status := "offline"
	if !n.Enable {
		status = "disabled"
	}
	var ns NodeService
	_ = ns.UpdateNodeStatus(n.Id, map[string]interface{}{
		"status":       status,
		"online_count": 0,
		"updated_at":   time.Now().Unix(),
	})
	return err
}

// HotSyncNode sends incremental HandlerService updates to a remote node without restarting Xray,
// automatically falling back to full config SyncNode if the node requests a restart or fails.
func HotSyncNode(nodeId int, ops []node.HotSyncOp) {
	if nodeId <= 0 || len(ops) == 0 {
		return
	}
	mu := getNodeOpLock(nodeId)
	mu.Lock()
	var ns NodeService
	n, err := ns.GetNode(nodeId)
	if err != nil || !n.Enable {
		mu.Unlock()
		return
	}

	var xs XrayService
	_, rawCfg, expectedHash, hashErr := xs.GetXrayConfigForNode(n.Id, n)
	if hashErr != nil {
		mu.Unlock()
		MarkNodeDirty(nodeId)
		return
	}
	markNodeConfigChecked(n.Id)

	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	var resp node.HotSyncResponse
	callErr := doNodeRequest(ctx, n, http.MethodPost, "/api/node/hotSync", node.HotSyncRequest{
		Ops:           ops,
		NewConfig:     rawCfg,
		NewConfigHash: expectedHash,
	}, &resp)
	cancel()
	mu.Unlock()

	if callErr != nil || !resp.OK || resp.NeedRestart {
		if err := SyncNode(nodeId, false); err != nil {
			logger.Debugf("HotSync fallback SyncNode(%d) failed: %v", nodeId, err)
		}
	}
}

func SyncAllEnabledNodes(force bool) {
	var ns NodeService
	nodes, err := ns.GetAllNodes()
	if err != nil {
		return
	}
	var wg sync.WaitGroup
	for _, n := range nodes {
		if !n.Enable {
			continue
		}
		wg.Add(1)
		go func(nodeId int) {
			defer wg.Done()
			if err := SyncNode(nodeId, force); err != nil {
				logger.Debugf("SyncAllEnabledNodes node %d: %v", nodeId, err)
			}
		}(n.Id)
	}
	wg.Wait()
}

func GetRemoteNodeLogs(nodeId int, limit ...int) (*node.LogsResponse, error) {
	var ns NodeService
	n, err := ns.GetNode(nodeId)
	if err != nil {
		return nil, err
	}
	path := "/api/node/logs"
	if len(limit) > 0 && limit[0] > 0 {
		path = fmt.Sprintf("/api/node/logs?limit=%d", limit[0])
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var resp node.LogsResponse
	if err := doNodeRequest(ctx, n, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func scaleTrafficValue(v int64, coeff float64) int64 {
	if v <= 0 || coeff == 1.0 || coeff <= 0 {
		return v
	}
	return int64(math.Round(float64(v) * coeff))
}

type nodePollOutcome struct {
	nodeId         int
	batchId        string
	traffics       []*xray.Traffic
	clientTraffics []*xray.ClientTraffic
	nodeUp         int64
	nodeDown       int64
	statusFields   map[string]interface{}
}

// PollAllNodes inspects health, auto-heals out-of-sync nodes, and collects traffic deltas concurrently,
// coalescing all database writes into minimal serialized transactions to avoid SQLite lock contention.
func PollAllNodes() {
	if !nodePollMu.TryLock() {
		return
	}
	defer nodePollMu.Unlock()

	var ns NodeService
	nodes, err := ns.GetAllNodes()
	if err != nil || len(nodes) == 0 {
		return
	}

	var xs XrayService
	var is InboundService
	var osSvc OutboundService

	enabledNodes := make([]*model.Node, 0, len(nodes))
	for _, n := range nodes {
		if !n.Enable {
			SetNodeOnlineClients(n.Id, nil)
			if n.Status != "disabled" {
				_ = ns.UpdateNodeStatus(n.Id, map[string]interface{}{
					"status":       "disabled",
					"online_count": 0,
					"ping_ms":      0,
				})
			}
			continue
		}
		enabledNodes = append(enabledNodes, n)
	}

	outcomes := make([]nodePollOutcome, len(enabledNodes))
	workerCount := min(len(enabledNodes), maxConcurrentNodePolls)
	if workerCount > 0 {
		type job struct {
			idx  int
			node *model.Node
		}
		nodeQueue := make(chan job, len(enabledNodes))
		var wg sync.WaitGroup
		for range workerCount {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for j := range nodeQueue {
					outcomes[j.idx] = pollSingleNodeNetwork(j.node, &xs)
				}
			}()
		}
		for idx, n := range enabledNodes {
			nodeQueue <- job{idx: idx, node: n}
		}
		close(nodeQueue)
		wg.Wait()
	}

	// Coalesce traffic across all polled nodes into one batched DB commit.
	var totalTraffics int
	var totalClientTraffics int
	for i := range outcomes {
		totalTraffics += len(outcomes[i].traffics)
		totalClientTraffics += len(outcomes[i].clientTraffics)
	}

	var needLocalSweep bool
	var needRestart bool
	trafficOK := true

	if totalTraffics > 0 || totalClientTraffics > 0 {
		allTraffics := make([]*xray.Traffic, 0, totalTraffics)
		allClientTraffics := make([]*xray.ClientTraffic, 0, totalClientTraffics)
		for i := range outcomes {
			allTraffics = append(allTraffics, outcomes[i].traffics...)
			allClientTraffics = append(allClientTraffics, outcomes[i].clientTraffics...)
		}
		LockTrafficPersist()
		err0, nr0 := is.AddTrafficFromSource(allTraffics, allClientTraffics, false)
		if err0 != nil {
			trafficOK = false
			logger.Warningf("node batch AddTraffic failed: %v", err0)
		}
		err1, nr1 := osSvc.AddTraffic(allTraffics, allClientTraffics)
		if err1 != nil {
			logger.Warningf("node batch AddOutboundTraffic failed: %v", err1)
		}
		UnlockTrafficPersist()
		needRestart = nr0 || nr1
	} else if !xs.IsXrayRunning() {
		// Keep the idle expiry sweep when local Xray is stopped while remote nodes are active.
		LockTrafficPersist()
		_, needLocalSweep = is.AddTrafficFromSource(nil, nil, false)
		UnlockTrafficPersist()
	}

	for i := range outcomes {
		o := outcomes[i]
		if o.nodeId == 0 {
			continue
		}
		if trafficOK && (len(o.traffics) > 0 || len(o.clientTraffics) > 0) {
			if o.batchId != "" {
				nodeAckMu.Lock()
				nodeAckBatchIDs[o.nodeId] = o.batchId
				nodeAckMu.Unlock()
			}
			_ = ns.AddNodeTraffic(o.nodeId, o.nodeUp, o.nodeDown)
		}
		if len(o.statusFields) > 0 {
			_ = ns.UpdateNodeStatus(o.nodeId, o.statusFields)
		}
	}

	var forceSyncIDs []int
	for _, n := range nodes {
		if n.Enable && isNodeForceSync(n.Id) {
			forceSyncIDs = append(forceSyncIDs, n.Id)
		}
	}
	if len(forceSyncIDs) > 0 {
		var fsWg sync.WaitGroup
		for _, id := range forceSyncIDs {
			fsWg.Add(1)
			go func(nid int) {
				defer fsWg.Done()
				logger.Infof("Node %d traffic update exhausted or expired clients; forcing node Xray sync...", nid)
				if syncErr := SyncNode(nid, false); syncErr != nil {
					logger.Debugf("PollAllNodes force SyncNode(%d) failed: %v", nid, syncErr)
				}
			}(id)
		}
		fsWg.Wait()
	}

	if (needRestart || needLocalSweep) && xs.IsXrayRunning() {
		if err := xs.RestartXray(true); err != nil {
			xs.SetToNeedRestart()
		}
	}
}

func pollSingleNodeNetwork(n *model.Node, xs *XrayService) nodePollOutcome {
	nodeAckMu.Lock()
	ackBatch := nodeAckBatchIDs[n.Id]
	nodeAckMu.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	start := time.Now()
	var trResp node.TrafficResponse
	trErr := doNodeRequest(ctx, n, http.MethodPost, "/api/node/traffic", node.TrafficRequest{
		AckBatchID: ackBatch,
	}, &trResp)
	pingMs := time.Since(start).Milliseconds()
	cancel()

	now := time.Now().Unix()
	if trErr != nil {
		SetNodeOnlineClients(n.Id, nil)
		return nodePollOutcome{
			nodeId: n.Id,
			statusFields: map[string]interface{}{
				"status":         "error",
				"status_message": trErr.Error(),
				"ping_ms":        0,
				"online_count":   0,
				"updated_at":     now,
			},
		}
	}

	version := trResp.Version
	xrayVersion := trResp.XrayVersion
	xrayError := trResp.XrayError
	cpuUsage := trResp.CpuUsage
	memUsed := trResp.MemUsed
	memTotal := trResp.MemTotal
	uptime := trResp.Uptime

	// Backwards-compatible fallback for pre-v1.0.0 node agents that omit telemetry from /traffic.
	if version == "" {
		if health, hPing, hErr := testNodeModel(n); hErr == nil {
			version = health.Version
			xrayVersion = health.XrayVersion
			xrayError = health.XrayError
			cpuUsage = health.CpuUsage
			memUsed = health.MemUsed
			memTotal = health.MemTotal
			uptime = health.Uptime
			pingMs = hPing
		}
	}

	SetNodeOnlineClients(n.Id, trResp.OnlineClients)

	dirty := isNodeDirty(n.Id)
	forceSync := isNodeForceSync(n.Id)
	syncStatus := "connected"
	statusMsg := xrayError

	if dirty || forceSync || !trResp.XrayRunning || trResp.ConfigHash == "" || nodeConfigDriftCheckDue(n.Id) {
		_, rawCfg, expectedHash, hashErr := xs.GetXrayConfigForNode(n.Id, n)
		if hashErr == nil {
			markNodeConfigChecked(n.Id)
			if dirty || forceSync || !trResp.XrayRunning || trResp.ConfigHash != expectedHash {
				if syncErr := SyncNodeWithConfig(n.Id, rawCfg, expectedHash, !trResp.XrayRunning); syncErr != nil {
					logger.Debugf("pollSingleNode SyncNode(%d) failed: %v", n.Id, syncErr)
					syncStatus = "error"
					statusMsg = syncErr.Error()
				} else {
					syncStatus = "connected"
					statusMsg = ""
				}
			}
		}
	}

	var nodeUp, nodeDown int64
	coeff := n.UsageCoefficient
	if coeff <= 0 {
		coeff = 1
	}
	for _, t := range trResp.Traffics {
		if t.IsInbound {
			t.Up = scaleTrafficValue(t.Up, coeff)
			t.Down = scaleTrafficValue(t.Down, coeff)
			nodeUp += t.Up
			nodeDown += t.Down
		} else if coeff != 1 {
			t.Up = scaleTrafficValue(t.Up, coeff)
			t.Down = scaleTrafficValue(t.Down, coeff)
		}
	}
	for _, ct := range trResp.ClientTraffics {
		ct.Up = scaleTrafficValue(ct.Up, coeff)
		ct.Down = scaleTrafficValue(ct.Down, coeff)
	}

	return nodePollOutcome{
		nodeId:         n.Id,
		batchId:        trResp.BatchID,
		traffics:       trResp.Traffics,
		clientTraffics: trResp.ClientTraffics,
		nodeUp:         nodeUp,
		nodeDown:       nodeDown,
		statusFields: map[string]interface{}{
			"status":         syncStatus,
			"status_message": statusMsg,
			"xray_version":   xrayVersion,
			"version":        version,
			"cpu_usage":      cpuUsage,
			"mem_used":       memUsed,
			"mem_total":      memTotal,
			"uptime":         uptime,
			"ping_ms":        pingMs,
			"online_count":   len(trResp.OnlineClients),
			"last_seen":      now,
			"updated_at":     now,
		},
	}
}

// HotSyncSession batches live Xray HandlerService operations across the local Xray process
// (NodeId == 0) and any affected remote nodes (NodeId > 0) cleanly in one shared helper.
type HotSyncSession struct {
	xrayApi          xray.XrayAPI
	localInited      bool
	localAvailable   bool
	needLocalRestart bool
	remoteOps        map[int][]node.HotSyncOp
	dirtyNodes       map[int]bool
	forceNodes       map[int]bool
}

func NewHotSyncSession() *HotSyncSession {
	return &HotSyncSession{
		remoteOps:  make(map[int][]node.HotSyncOp),
		dirtyNodes: make(map[int]bool),
		forceNodes: make(map[int]bool),
	}
}

func (h *HotSyncSession) ensureLocalAPI() bool {
	if h.localInited {
		return h.localAvailable
	}
	h.localInited = true
	if p == nil || !p.IsRunning() {
		h.localAvailable = false
		return false
	}
	if err := h.xrayApi.Init(p.GetAPIPort()); err != nil {
		h.localAvailable = false
		return false
	}
	h.localAvailable = true
	return true
}

func (h *HotSyncSession) MarkLocalRestart() {
	h.needLocalRestart = true
}

func (h *HotSyncSession) MarkNodeDirty(nodeId int) {
	if nodeId > 0 {
		h.dirtyNodes[nodeId] = true
	}
}

func (h *HotSyncSession) ForceSyncNode(nodeId int) {
	if nodeId > 0 {
		h.forceNodes[nodeId] = true
	}
}

func isNonXraySidecarProtocol(proto model.Protocol) bool {
	return proto == model.MTProto || proto == model.AmneziaWG || proto == "mtproto" || proto == "amneziawg"
}

// AddRawUser hot-adds a client map to either the local Xray core or the target remote node.
func (h *HotSyncSession) AddRawUser(inbound *model.Inbound, user map[string]interface{}, email string) {
	if inbound == nil || !inbound.Enable {
		return
	}
	if isNonXraySidecarProtocol(inbound.Protocol) {
		if inbound.NodeId == 0 {
			h.needLocalRestart = true
		} else {
			h.dirtyNodes[inbound.NodeId] = true
		}
		return
	}
	if inbound.NodeId > 0 {
		h.remoteOps[inbound.NodeId] = append(h.remoteOps[inbound.NodeId], node.HotSyncOp{
			Action:     "add_user",
			InboundTag: inbound.Tag,
			Protocol:   string(inbound.Protocol),
			Email:      email,
			User:       user,
		})
		return
	}
	if !h.ensureLocalAPI() {
		h.needLocalRestart = true
		return
	}
	err := h.xrayApi.AddUser(string(inbound.Protocol), inbound.Tag, user)
	if err != nil {
		if strings.Contains(err.Error(), "already exists") {
			return
		}
		h.needLocalRestart = true
	}
}

// RemoveUser hot-removes a client email from either local Xray core or the target remote node.
func (h *HotSyncSession) RemoveUser(inbound *model.Inbound, email string) {
	if inbound == nil || email == "" {
		return
	}
	if isNonXraySidecarProtocol(inbound.Protocol) {
		if inbound.NodeId == 0 {
			h.needLocalRestart = true
		} else {
			h.dirtyNodes[inbound.NodeId] = true
		}
		return
	}
	if inbound.NodeId > 0 {
		h.remoteOps[inbound.NodeId] = append(h.remoteOps[inbound.NodeId], node.HotSyncOp{
			Action:     "remove_user",
			InboundTag: inbound.Tag,
			Email:      email,
		})
		return
	}
	if !h.ensureLocalAPI() {
		return
	}
	err := h.xrayApi.RemoveUser(inbound.Tag, email)
	if err != nil {
		if strings.Contains(err.Error(), fmt.Sprintf("User %s not found.", email)) || strings.Contains(strings.ToLower(err.Error()), "not found") {
			return
		}
		h.needLocalRestart = true
	}
}

// BuildClientUserMap builds an Xray HandlerService user map from a *model.Client and inbound settings.
func BuildClientUserMap(inbound *model.Inbound, client *model.Client) (map[string]interface{}, bool) {
	if inbound == nil || client == nil {
		return nil, false
	}
	var settings map[string]interface{}
	_ = json.Unmarshal([]byte(inbound.Settings), &settings)

	cipher := ""
	pwd := client.Password
	pass := client.Pass
	if inbound.Protocol == model.Shadowsocks || inbound.Protocol == "shadowsocks" {
		if client.SSPassword != "" {
			pwd = client.SSPassword
		}
		if m, ok := settings["method"].(string); ok {
			if xray.IsShadowsocks2022SingleUserOnly(m) {
				return nil, false
			}
			cipher = m
		}
	} else if inbound.Protocol == model.Masque || inbound.Protocol == "masque" {
		if client.MasquePass != "" {
			pass = client.MasquePass
			pwd = client.MasquePass
		} else if pass != "" {
			pwd = pass
		}
	}

	psk := client.PreSharedKey
	if psk == "" {
		psk = client.Psk
	}

	flow := client.Flow
	if flow == "xtls-rprx-vision-udp443" {
		flow = "xtls-rprx-vision"
	}
	user := map[string]interface{}{
		"email":        client.Email,
		"id":           client.ID,
		"publicKey":    client.PublicKey,
		"privateKey":   client.PrivateKey,
		"allowedIPs":   client.AllowedIPs,
		"psk":          psk,
		"preSharedKey": psk,
		"keepAlive":    strconv.Itoa(client.KeepAlive),
		"auth":         client.Auth,
		"security":     client.Security,
		"flow":         flow,
		"password":     pwd,
		"pass":         pass,
		"cipher":       cipher,
	}
	if inbound.Protocol == model.VLESS && client.Reverse != nil && client.Reverse.Tag != "" {
		reverse := map[string]interface{}{"tag": client.Reverse.Tag}
		var sniffing map[string]interface{}
		if json.Unmarshal([]byte(client.Reverse.Sniffing), &sniffing) == nil && len(sniffing) > 0 {
			reverse["sniffing"] = sniffing
		}
		user["reverse"] = reverse
	}
	return user, true
}

// BuildNodeClientXrayMap builds an Xray HandlerService user map from a NodeClient linked to an inbound.
func BuildNodeClientXrayMap(inbound *model.Inbound, nc *model.NodeClient, flow string) (map[string]interface{}, bool) {
	if inbound == nil || nc == nil {
		return nil, false
	}
	if isNonXraySidecarProtocol(inbound.Protocol) {
		return nil, false
	}

	password := nc.Password
	cipher := ""
	var allowedIPs []string

	var settings map[string]interface{}
	_ = json.Unmarshal([]byte(inbound.Settings), &settings)

	if inbound.Protocol == "shadowsocks" {
		if nc.SSPassword != "" {
			password = nc.SSPassword
		}
		if m, ok := settings["method"].(string); ok {
			if xray.IsShadowsocks2022SingleUserOnly(m) {
				return nil, false
			}
			cipher = m
			if length := xray.Shadowsocks2022KeyLength(m); length > 0 {
				if !xray.ValidShadowsocks2022Key(password, length) {
					password = xray.NewShadowsocks2022Key(length)
				}
			}
		}
	} else if inbound.Protocol == "masque" {
		if nc.MasquePass != "" {
			password = nc.MasquePass
		}
	} else if inbound.Protocol == model.WireGuard || inbound.Protocol == "wireguard" {
		var cList []interface{}
		if raw, ok := settings["clients"].([]interface{}); ok {
			cList = raw
		} else if rawPeers, ok := settings["peers"].([]interface{}); ok {
			cList = rawPeers
		}
		for _, item := range cList {
			if cm, ok := item.(map[string]interface{}); ok {
				if e, ok := cm["email"].(string); ok && strings.EqualFold(e, nc.Email) {
					if ips, ok := cm["allowedIPs"]; ok && ips != nil {
						switch a := ips.(type) {
						case []string:
							allowedIPs = a
						case []interface{}:
							for _, it := range a {
								if s, ok := it.(string); ok {
									allowedIPs = append(allowedIPs, s)
								}
							}
						case string:
							allowedIPs = []string{a}
						}
					}
					break
				}
			}
		}
		_ = wireguard.IsValidWireguardKey // ensure wireguard helpers available if needed
	}

	clientFlow := flow
	if clientFlow == "" {
		clientFlow = nc.Flow
	}
	if clientFlow == "xtls-rprx-vision-udp443" {
		clientFlow = "xtls-rprx-vision"
	}

	user := map[string]interface{}{
		"email":        nc.Email,
		"id":           nc.UUID,
		"publicKey":    nc.PublicKey,
		"privateKey":   nc.PrivateKey,
		"allowedIPs":   allowedIPs,
		"preSharedKey": nc.PreSharedKey,
		"psk":          nc.PreSharedKey,
		"auth":         nc.Auth,
		"security":     nc.Security,
		"flow":         clientFlow,
		"password":     password,
		"cipher":       cipher,
	}
	if inbound.Protocol == model.VLESS {
		if rawClients, ok := settings["clients"].([]interface{}); ok {
			for _, rawClient := range rawClients {
				storedClient, _ := rawClient.(map[string]interface{})
				if email, _ := storedClient["email"].(string); !strings.EqualFold(email, nc.Email) {
					continue
				}
				if reverse, ok := storedClient["reverse"].(map[string]interface{}); ok && reverse["tag"] != "" {
					user["reverse"] = reverse
				}
				break
			}
		}
	}
	return user, true
}

func (h *HotSyncSession) AddNodeClient(inbound *model.Inbound, nc *model.NodeClient, flow string, dbs ...*gorm.DB) {
	if inbound == nil || nc == nil {
		return
	}
	checkDB := database.GetDB()
	if len(dbs) > 0 && dbs[0] != nil {
		checkDB = dbs[0]
	}
	if inbound.NodeId > 0 {
		if !inbound.Enable || !isNodeClientEligible(checkDB, nc) {
			return
		}
		userMap, ok := BuildNodeClientXrayMap(inbound, nc, flow)
		if !ok {
			h.dirtyNodes[inbound.NodeId] = true
			return
		}
		h.remoteOps[inbound.NodeId] = append(h.remoteOps[inbound.NodeId], node.HotSyncOp{
			Action:     "add_user",
			InboundTag: inbound.Tag,
			Protocol:   string(inbound.Protocol),
			Email:      nc.Email,
			User:       userMap,
		})
		return
	}

	if !h.ensureLocalAPI() {
		h.needLocalRestart = true
		return
	}
	var ncSvc NodeClientService
	if ncSvc.hotAddUserToInbound(&h.xrayApi, inbound, nc, flow) {
		h.needLocalRestart = true
	}
}

// Flush closes local API connections, dispatches remote node updates asynchronously,
// and marks local restart if needed. Returns true when local Xray requires a restart.
func (h *HotSyncSession) Flush() bool {
	if h.localAvailable {
		h.xrayApi.Close()
		h.localAvailable = false
	}
	for nodeId := range h.forceNodes {
		MarkNodeForceSync(nodeId)
		go func(id int) {
			_ = SyncNode(id, false)
		}(nodeId)
	}
	for nodeId := range h.dirtyNodes {
		if h.forceNodes[nodeId] {
			continue
		}
		MarkNodeDirty(nodeId)
		go func(id int) {
			_ = SyncNode(id, false)
		}(nodeId)
	}
	for nodeId, ops := range h.remoteOps {
		if h.forceNodes[nodeId] || h.dirtyNodes[nodeId] || len(ops) == 0 {
			continue
		}
		go HotSyncNode(nodeId, ops)
	}
	if h.needLocalRestart {
		isNeedXrayRestart.Store(true)
	}
	return h.needLocalRestart
}
