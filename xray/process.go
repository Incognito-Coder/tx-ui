package xray

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"

	"x-ui/config"
	"x-ui/internal/logger"
	"x-ui/internal/util/common"

	"go.uber.org/atomic"
)

func GetBinaryName() string {
	ext := ""
	if runtime.GOOS == "windows" {
		ext = ".exe"
	}
	return fmt.Sprintf("xray-%s-%s%s", runtime.GOOS, runtime.GOARCH, ext)
}

func GetBinaryPath() string {
	binDir := config.GetBinFolderPath()
	basePath := binDir + "/" + fmt.Sprintf("xray-%s-%s", runtime.GOOS, runtime.GOARCH)
	if runtime.GOOS == "windows" {
		if _, err := os.Stat(basePath + ".exe"); err == nil {
			return basePath + ".exe"
		}
		if _, err := os.Stat(basePath); err == nil {
			return basePath
		}
		return basePath + ".exe"
	}
	if fi, err := os.Stat(basePath); err == nil && !fi.IsDir() {
		return basePath
	}
	// Fallback for manual installs or unrenamed armv7/armv6/armv5 archives.
	if runtime.GOOS == "linux" && runtime.GOARCH == "arm" {
		for _, variant := range []string{"xray-linux-armv7", "xray-linux-armv6", "xray-linux-armv5"} {
			candidate := binDir + "/" + variant
			if fi, err := os.Stat(candidate); err == nil && !fi.IsDir() {
				return candidate
			}
		}
	}
	if fi, err := os.Stat(binDir + "/xray"); err == nil && !fi.IsDir() {
		return binDir + "/xray"
	}
	return basePath
}

func GetConfigPath() string {
	return config.GetBinFolderPath() + "/config.json"
}

func GetLastWorkingConfigPath() string {
	return config.GetBinFolderPath() + "/config.json.last_working"
}

func GetLastFailedConfigPath() string {
	return config.GetBinFolderPath() + "/config.json.failed"
}

func HasLastWorkingConfig() bool {
	info, err := os.Stat(GetLastWorkingConfigPath())
	return err == nil && info.Size() > 0
}

func BackupLastWorkingConfig() error {
	src := GetConfigPath()
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	if len(data) == 0 {
		return errors.New("cannot backup empty config")
	}
	return os.WriteFile(GetLastWorkingConfigPath(), data, fs.ModePerm)
}

func SaveLastFailedConfig(data []byte) error {
	if len(data) == 0 {
		return nil
	}
	return os.WriteFile(GetLastFailedConfigPath(), data, fs.ModePerm)
}

func RollbackToLastWorkingConfig() error {
	src := GetLastWorkingConfigPath()
	data, err := os.ReadFile(src)
	if err != nil {
		return common.NewErrorf("cannot read last working config: %v", err)
	}
	if len(data) == 0 {
		return errors.New("last working config is empty")
	}
	dst := GetConfigPath()
	return os.WriteFile(dst, data, fs.ModePerm)
}

func TestConfigFile(configPath string) (bool, string, error) {
	cmd := exec.Command(GetBinaryPath(), "-test", "-c", configPath)
	out, err := cmd.CombinedOutput()
	outputStr := strings.TrimSpace(string(out))
	if err != nil {
		return false, outputStr, err
	}
	return true, outputStr, nil
}

func GetGeositePath() string {
	return config.GetBinFolderPath() + "/geosite.dat"
}

func GetGeoipPath() string {
	return config.GetBinFolderPath() + "/geoip.dat"
}

func GetIPLimitLogPath() string {
	return config.GetLogFolder() + "/3xipl.log"
}

func GetIPLimitBannedLogPath() string {
	return config.GetLogFolder() + "/3xipl-banned.log"
}

func GetIPLimitBannedPrevLogPath() string {
	return config.GetLogFolder() + "/3xipl-banned.prev.log"
}

func GetAccessPersistentLogPath() string {
	return config.GetLogFolder() + "/3xipl-ap.log"
}

func GetAccessPersistentPrevLogPath() string {
	return config.GetLogFolder() + "/3xipl-ap.prev.log"
}

var (
	accessLogCacheMu      sync.RWMutex
	cachedAccessConfig    string
	cachedAccessLogPath   string
	cachedAccessSize      int64
	cachedAccessModUnixNs int64
)

func GetAccessLogPath() (string, error) {
	cfgPath := GetConfigPath()
	info, err := os.Stat(cfgPath)
	if err != nil {
		logger.Warningf("Failed to read configuration file: %s", err)
		return "", err
	}

	accessLogCacheMu.RLock()
	if cachedAccessConfig == cfgPath &&
		cachedAccessSize == info.Size() &&
		cachedAccessModUnixNs == info.ModTime().UnixNano() {
		cached := cachedAccessLogPath
		accessLogCacheMu.RUnlock()
		return cached, nil
	}
	accessLogCacheMu.RUnlock()

	configBytes, err := os.ReadFile(cfgPath)
	if err != nil {
		logger.Warningf("Failed to read configuration file: %s", err)
		return "", err
	}

	jsonConfig := map[string]interface{}{}
	if err = json.Unmarshal(configBytes, &jsonConfig); err != nil {
		logger.Warningf("Failed to parse JSON configuration: %s", err)
		return "", err
	}

	accessLogPath := ""
	if jsonLog, ok := jsonConfig["log"].(map[string]interface{}); ok && jsonLog != nil {
		if p, ok := jsonLog["access"].(string); ok {
			accessLogPath = p
		}
	}

	accessLogCacheMu.Lock()
	cachedAccessConfig = cfgPath
	cachedAccessSize = info.Size()
	cachedAccessModUnixNs = info.ModTime().UnixNano()
	cachedAccessLogPath = accessLogPath
	accessLogCacheMu.Unlock()

	return accessLogPath, nil
}

func stopProcess(p *Process) {
	p.Stop()
}

type Process struct {
	*process
}

func NewProcess(xrayConfig *Config) *Process {
	p := &Process{newProcess(xrayConfig)}
	runtime.SetFinalizer(p, stopProcess)
	return p
}

// NewTestProcess creates a new Xray process that uses a specific config file path.
// Used for test runs (e.g. outbound test) so the main config.json is not overwritten.
// The config file at configPath is removed when the process is stopped.
func NewTestProcess(xrayConfig *Config, configPath string) *Process {
	p := &Process{newTestProcess(xrayConfig, configPath)}
	p.deleteOnStop = true
	runtime.SetFinalizer(p, stopProcess)
	return p
}

// NewNodeProcess creates an isolated Xray process for a remote node agent instance,
// keeping its config file at configPath without colliding with bin/config.json or other node ports.
func NewNodeProcess(xrayConfig *Config, configPath string) *Process {
	p := &Process{newTestProcess(xrayConfig, configPath)}
	p.testBeforeStart = true
	runtime.SetFinalizer(p, stopProcess)
	return p
}

// NewProcessFromConfigFile creates an Xray process that starts directly from an existing config file on disk.
func NewProcessFromConfigFile(configPath string) *Process {
	p := &Process{newProcess(nil)}
	p.configPath = configPath
	runtime.SetFinalizer(p, stopProcess)
	return p
}

type process struct {
	mu sync.RWMutex

	cmd *exec.Cmd

	version string
	apiPort int

	onlineClients []string

	config          *Config
	configPath      string
	deleteOnStop    bool
	testBeforeStart bool
	logWriter       *LogWriter
	exitErr         error
	startTime       time.Time

	isStopping atomic.Bool
	doneChan   chan struct{}
	doneOnce   sync.Once
}

func newProcess(config *Config) *process {
	p := &process{
		version:   "Unknown",
		config:    config,
		logWriter: NewLogWriter(),
		startTime: time.Now(),
		doneChan:  make(chan struct{}),
	}
	p.refreshAPIPort()
	return p
}

// newTestProcess creates a process that writes and runs with a specific config path.
func newTestProcess(config *Config, configPath string) *process {
	p := newProcess(config)
	p.configPath = configPath
	return p
}

func (p *process) IsRunning() bool {
	if p.isStopping.Load() {
		return false
	}
	p.mu.RLock()
	cmd := p.cmd
	done := p.doneChan
	p.mu.RUnlock()
	if cmd == nil || cmd.Process == nil || done == nil {
		return false
	}
	select {
	case <-done:
		return false
	default:
		return true
	}
}

func (p *process) GetErr() error {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.exitErr
}

func (p *process) GetResult() string {
	lastLine := p.logWriter.LastLine()
	p.mu.RLock()
	exitErr := p.exitErr
	p.mu.RUnlock()
	if len(lastLine) == 0 && exitErr != nil {
		return exitErr.Error()
	}
	return lastLine
}

// GetRecentLogs returns up to limit recent Xray stdout/stderr log lines.
func (p *Process) GetRecentLogs(limit int) []string {
	if p == nil || p.process == nil || p.logWriter == nil {
		return nil
	}
	return p.logWriter.RecentLines(limit)
}

func (p *process) GetVersion() string {
	if p == nil {
		return "Unknown"
	}
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.version
}

func (p *Process) IsRunning() bool {
	if p == nil || p.process == nil {
		return false
	}
	return p.process.IsRunning()
}

func (p *Process) GetAPIPort() int {
	if p == nil || p.process == nil {
		return 0
	}
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.apiPort
}

func (p *Process) GetConfig() *Config {
	if p == nil || p.process == nil {
		return nil
	}
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.config
}

func (p *Process) GetOnlineClients() []string {
	if p == nil || p.process == nil {
		return nil
	}
	p.mu.RLock()
	defer p.mu.RUnlock()
	if len(p.onlineClients) == 0 {
		return nil
	}
	out := make([]string, len(p.onlineClients))
	copy(out, p.onlineClients)
	return out
}

func (p *Process) SetOnlineClients(users []string) {
	if p == nil || p.process == nil {
		return
	}
	p.mu.Lock()
	if len(users) == 0 {
		p.onlineClients = nil
	} else {
		p.onlineClients = make([]string, len(users))
		copy(p.onlineClients, users)
	}
	p.mu.Unlock()
}

func (p *Process) GetUptime() uint64 {
	if p == nil || p.process == nil {
		return 0
	}
	p.mu.RLock()
	defer p.mu.RUnlock()
	return uint64(time.Since(p.startTime).Seconds())
}

func (p *process) refreshAPIPort() {
	if p == nil || p.config == nil {
		return
	}
	for _, inbound := range p.config.InboundConfigs {
		if inbound.Tag == "api" {
			p.apiPort = inbound.PrimaryPort()
			break
		}
	}
}

var (
	versionCacheMu      sync.RWMutex
	versionCachePath    string
	versionCacheSize    int64
	versionCacheModTime int64
	versionCacheVal     string
)

func (p *process) refreshVersion() {
	binPath := GetBinaryPath()
	info, statErr := os.Stat(binPath)
	if statErr == nil {
		versionCacheMu.RLock()
		if versionCacheVal != "" &&
			versionCachePath == binPath &&
			versionCacheSize == info.Size() &&
			versionCacheModTime == info.ModTime().UnixNano() {
			p.mu.Lock()
			p.version = versionCacheVal
			p.mu.Unlock()
			versionCacheMu.RUnlock()
			return
		}
		versionCacheMu.RUnlock()
	}

	cmd := exec.Command(binPath, "-version")
	data, err := cmd.Output()
	if err != nil {
		p.mu.Lock()
		p.version = "Unknown"
		p.mu.Unlock()
		return
	}
	datas := bytes.Split(data, []byte(" "))
	if len(datas) <= 1 {
		p.mu.Lock()
		p.version = "Unknown"
		p.mu.Unlock()
		return
	}
	ver := string(datas[1])
	p.mu.Lock()
	p.version = ver
	p.mu.Unlock()
	if statErr == nil {
		versionCacheMu.Lock()
		versionCachePath = binPath
		versionCacheSize = info.Size()
		versionCacheModTime = info.ModTime().UnixNano()
		versionCacheVal = ver
		versionCacheMu.Unlock()
	}
}

func (p *process) Start() (err error) {
	if p.IsRunning() {
		return errors.New("xray is already running")
	}

	defer func() {
		if err != nil {
			// On Windows, killing the process results in "exit status 1" which isn't an error for us
			if runtime.GOOS == "windows" {
				errStr := strings.ToLower(err.Error())
				if strings.Contains(errStr, "exit status 1") {
					// Suppress noisy log on graceful stop
					p.mu.Lock()
					p.exitErr = err
					p.mu.Unlock()
					return
				}
			}
			logger.Error("Failure in running xray-core process: ", err)
			p.mu.Lock()
			p.exitErr = err
			p.mu.Unlock()
		}
	}()

	err = os.MkdirAll(config.GetLogFolder(), 0o770)
	if err != nil {
		logger.Warningf("Failed to create log folder: %s", err)
	}

	configPath := GetConfigPath()
	if p.configPath != "" {
		configPath = p.configPath
	}

	isMainInstance := (p.configPath == "" || p.configPath == GetConfigPath())

	p.mu.RLock()
	fromFile := p.config == nil
	p.mu.RUnlock()
	var data []byte
	if !fromFile {
		if normalized, changed, normErr := NormalizeOutboundsJSON(p.config.OutboundConfigs); normErr == nil && changed {
			p.config.OutboundConfigs = normalized
		}
		data, err = json.MarshalIndent(p.config, "", "  ")
		if err != nil {
			return common.NewErrorf("Failed to generate XRAY configuration files: %v", err)
		}
	} else {
		data, err = os.ReadFile(configPath)
		if err != nil {
			return common.NewErrorf("Failed to read configuration file: %v", err)
		}
		cfg := &Config{}
		if uErr := json.Unmarshal(data, cfg); uErr != nil {
			return common.NewErrorf("Failed to parse configuration file: %v", uErr)
		}
		if normalized, changed, normErr := NormalizeOutboundsJSON(cfg.OutboundConfigs); normErr == nil && changed {
			cfg.OutboundConfigs = normalized
			if reencoded, mErr := json.MarshalIndent(cfg, "", "  "); mErr == nil {
				data = reencoded
				_ = os.WriteFile(configPath, data, fs.ModePerm)
			}
		}
		p.mu.Lock()
		p.config = cfg
		p.mu.Unlock()
	}

	// Pre-flight test new config before applying for main and remote node instances
	if (isMainInstance || p.testBeforeStart) && p.config != nil {
		testConfigPath := configPath + ".test.json"
		if isMainInstance {
			testConfigPath = config.GetBinFolderPath() + "/config_test.json"
		}
		if writeErr := os.WriteFile(testConfigPath, data, fs.ModePerm); writeErr == nil {
			defer os.Remove(testConfigPath)
			ok, testOut, testErr := TestConfigFile(testConfigPath)
			if !ok {
				if isMainInstance {
					_ = SaveLastFailedConfig(data)
				}
				logger.Errorf("Xray config pre-test failed: %v\nOutput: %s", testErr, testOut)
				errMsg := testOut
				if errMsg == "" && testErr != nil {
					errMsg = testErr.Error()
				}
				return common.NewErrorf("Config test failed: %s", errMsg)
			}
		}
	}

	// If main instance and a valid working config already exists on disk, backup before overwriting
	if isMainInstance && !fromFile {
		if curData, readErr := os.ReadFile(configPath); readErr == nil && len(curData) > 0 {
			if !HasLastWorkingConfig() {
				_ = BackupLastWorkingConfig()
			}
		}
	}

	if !fromFile {
		err = os.WriteFile(configPath, data, fs.ModePerm)
		if err != nil {
			return common.NewErrorf("Failed to write configuration file: %v", err)
		}
	}

	p.refreshAPIPort()

	cmd := exec.Command(GetBinaryPath(), "-c", configPath)
	doneChan := make(chan struct{})
	p.isStopping.Store(false)
	p.mu.Lock()
	p.cmd = cmd
	p.exitErr = nil
	p.startTime = time.Now()
	p.doneChan = doneChan
	p.doneOnce = sync.Once{}
	p.mu.Unlock()

	cmd.Stdout = p.logWriter
	cmd.Stderr = p.logWriter

	err = cmd.Start()
	if err != nil {
		p.mu.Lock()
		p.cmd = nil
		p.mu.Unlock()
		if isMainInstance {
			_ = SaveLastFailedConfig(data)
		}
		return common.NewErrorf("Failed to execute xray-core binary: %v", err)
	}

	exitChan := make(chan error, 1)
	go func() {
		waitErr := cmd.Wait()
		if waitErr != nil {
			if !(runtime.GOOS == "windows" && strings.Contains(strings.ToLower(waitErr.Error()), "exit status 1")) {
				logger.Error("Failure in running xray-core:", waitErr)
				p.mu.Lock()
				p.exitErr = waitErr
				p.mu.Unlock()
			}
		}
		p.doneOnce.Do(func() {
			close(doneChan)
		})
		exitChan <- waitErr
	}()

	// Health-check window: wait until API port is actively accepting connections, or detect premature exit
	if p.apiPort > 0 {
		ready := false
		deadline := time.Now().Add(3 * time.Second)
		for time.Now().Before(deadline) {
			select {
			case waitErr := <-exitChan:
				if waitErr != nil && !(runtime.GOOS == "windows" && strings.Contains(strings.ToLower(waitErr.Error()), "exit status 1")) {
					if isMainInstance {
						_ = SaveLastFailedConfig(data)
					}
					lastLog := p.GetResult()
					return common.NewErrorf("Xray core exited with error: %v (last log: %s)", waitErr, lastLog)
				}
				return common.NewErrorf("Xray core exited prematurely with code 0")
			default:
			}

			conn, dialErr := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", p.apiPort), 50*time.Millisecond)
			if dialErr == nil {
				conn.Close()
				ready = true
				break
			}
			time.Sleep(40 * time.Millisecond)
		}

		if !ready {
			select {
			case waitErr := <-exitChan:
				if waitErr != nil && !(runtime.GOOS == "windows" && strings.Contains(strings.ToLower(waitErr.Error()), "exit status 1")) {
					if isMainInstance {
						_ = SaveLastFailedConfig(data)
					}
					lastLog := p.GetResult()
					return common.NewErrorf("Xray core exited with error: %v (last log: %s)", waitErr, lastLog)
				}
				return common.NewErrorf("Xray core exited prematurely with code 0")
			default:
				logger.Warningf("Xray core started, but API port %d did not respond within 3 seconds", p.apiPort)
			}
		} else {
			if isMainInstance {
				_ = BackupLastWorkingConfig()
			}
		}
	} else {
		// Fallback for instances without an API port: brief 400ms health check
		select {
		case waitErr := <-exitChan:
			if waitErr != nil && !(runtime.GOOS == "windows" && strings.Contains(strings.ToLower(waitErr.Error()), "exit status 1")) {
				if isMainInstance {
					_ = SaveLastFailedConfig(data)
				}
				lastLog := p.GetResult()
				return common.NewErrorf("Xray core exited with error: %v (last log: %s)", waitErr, lastLog)
			}
			return common.NewErrorf("Xray core exited prematurely with code 0")
		case <-time.After(400 * time.Millisecond):
			if isMainInstance {
				_ = BackupLastWorkingConfig()
			}
		}
	}

	p.refreshVersion()

	return nil
}

func (p *process) Stop() error {
	if !p.IsRunning() {
		return errors.New("xray is not running")
	}
	p.isStopping.Store(true)

	p.mu.RLock()
	cmd := p.cmd
	doneChan := p.doneChan
	p.mu.RUnlock()

	if p.deleteOnStop && p.configPath != "" && p.configPath != GetConfigPath() {
		if _, err := os.Stat(p.configPath); err == nil {
			_ = os.Remove(p.configPath)
		}
	}
	if cmd == nil || cmd.Process == nil {
		return errors.New("xray is not running")
	}
	var err error
	if runtime.GOOS == "windows" {
		err = cmd.Process.Kill()
	} else {
		err = cmd.Process.Signal(syscall.SIGTERM)
	}

	// Wait for process to exit to ensure sockets and ports are fully released
	if doneChan != nil {
		select {
		case <-doneChan:
		case <-time.After(3 * time.Second):
			logger.Warning("Xray core did not terminate within 3 seconds; sending SIGKILL")
			_ = cmd.Process.Kill()
			select {
			case <-doneChan:
			case <-time.After(1 * time.Second):
			}
		}
	}

	return err
}

func writeCrashReport(m []byte) error {
	crashReportPath := config.GetBinFolderPath() + "/core_crash_" + time.Now().Format("20060102_150405") + ".log"
	return os.WriteFile(crashReportPath, m, os.ModePerm)
}
