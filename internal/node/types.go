package node

import (
	"encoding/json"
	"x-ui/xray"
)

// HealthResponse reports the node agent and local Xray runtime telemetry.
type HealthResponse struct {
	Version     string  `json:"version"`
	XrayVersion string  `json:"xrayVersion"`
	XrayRunning bool    `json:"xrayRunning"`
	XrayError   string  `json:"xrayError,omitempty"`
	ConfigHash  string  `json:"configHash"`
	CpuUsage    float64 `json:"cpuUsage"`
	MemUsed     uint64  `json:"memUsed"`
	MemTotal    uint64  `json:"memTotal"`
	Uptime      uint64  `json:"uptime"`
	Timestamp   int64   `json:"timestamp"`
}

// StartRequest pushes a compiled Xray configuration and hash to the remote node.
type StartRequest struct {
	Config     json.RawMessage `json:"config"`
	ConfigHash string          `json:"configHash"`
	Force      bool            `json:"force,omitempty"`
}

// StartResponse returns the start/sync result from the remote node.
type StartResponse struct {
	OK          bool   `json:"ok"`
	Error       string `json:"error,omitempty"`
	XrayVersion string `json:"xrayVersion,omitempty"`
	XrayRunning bool   `json:"xrayRunning"`
	ConfigHash  string `json:"configHash,omitempty"`
}

// TrafficRequest acknowledges the previously fetched traffic batch.
type TrafficRequest struct {
	AckBatchID string `json:"ackBatchId,omitempty"`
}

// TrafficResponse returns Xray inbound/outbound/client traffic deltas and online emails.
type TrafficResponse struct {
	BatchID        string                `json:"batchId,omitempty"`
	Traffics       []*xray.Traffic       `json:"traffics"`
	ClientTraffics []*xray.ClientTraffic `json:"clientTraffics"`
	OnlineClients  []string              `json:"onlineClients"`
	XrayRunning    bool                  `json:"xrayRunning"`
	ConfigHash     string                `json:"configHash"`
	Version        string                `json:"version,omitempty"`
	XrayVersion    string                `json:"xrayVersion,omitempty"`
	XrayError      string                `json:"xrayError,omitempty"`
	CpuUsage       float64               `json:"cpuUsage,omitempty"`
	MemUsed        uint64                `json:"memUsed,omitempty"`
	MemTotal       uint64                `json:"memTotal,omitempty"`
	Uptime         uint64                `json:"uptime,omitempty"`
}

// HotSyncOp represents an incremental Xray HandlerService update on a remote node.
type HotSyncOp struct {
	Action      string                 `json:"action"` // add_user, remove_user, add_inbound, del_inbound
	InboundTag  string                 `json:"inboundTag,omitempty"`
	Protocol    string                 `json:"protocol,omitempty"`
	User        map[string]interface{} `json:"user,omitempty"`
	Email       string                 `json:"email,omitempty"`
	InboundJSON json.RawMessage        `json:"inboundJson,omitempty"`
}

// HotSyncRequest batches one or more incremental HandlerService operations.
type HotSyncRequest struct {
	Ops           []HotSyncOp     `json:"ops"`
	NewConfig     json.RawMessage `json:"newConfig,omitempty"`
	NewConfigHash string          `json:"newConfigHash,omitempty"`
}

// HotSyncResponse reports whether incremental sync succeeded or a full restart is needed.
type HotSyncResponse struct {
	OK          bool   `json:"ok"`
	NeedRestart bool   `json:"needRestart"`
	Applied     int    `json:"applied"`
	Error       string `json:"error,omitempty"`
	ConfigHash  string `json:"configHash,omitempty"`
}

// LogsResponse contains recent log lines from the remote node.
type LogsResponse struct {
	Lines      []string `json:"lines"`
	XrayResult string   `json:"xrayResult,omitempty"`
	LogPath    string   `json:"logPath,omitempty"`
	Source     string   `json:"source,omitempty"`
}
