package service

import (
	"archive/zip"
	"bufio"
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"html/template"
	"io"
	"io/fs"
	"math/big"
	"mime/multipart"
	stdnet "net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/hashicorp/go-version"
	"github.com/tcnksm/go-latest"
	"golang.org/x/crypto/ssh"

	"x-ui/config"
	"x-ui/internal/database"
	"x-ui/internal/logger"
	"x-ui/internal/util/common"
	"x-ui/internal/util/sys"
	"x-ui/xray"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/disk"
	"github.com/shirou/gopsutil/v4/host"
	"github.com/shirou/gopsutil/v4/load"
	"github.com/shirou/gopsutil/v4/mem"
	"github.com/shirou/gopsutil/v4/net"
)

var (
	isOutdated    bool
	latestVersion string
	checkErr      error

	dbOpsMu sync.Mutex

	statusNetworkCache = struct {
		sync.Mutex
		connectionCountsUpdatedAt time.Time
		tcpCount                  int
		udpCount                  int
		publicIPUpdatedAt         time.Time
		ipv4                      string
		ipv6                      string
	}{}

	cachedCpuCores    int
	cachedCpuSpeedMhz float64
	cachedLogicalPro  int
	cachedHostName    string
	lastHardwareCheck time.Time
	hardwareMutex     sync.RWMutex

	statusCpuCache = struct {
		sync.Mutex
		sampledAt time.Time
		percent   float64
	}{}

	geoVersionCacheMu sync.RWMutex
	geoVersionCache   = make(map[string]cachedGeoVersion)
)

type cachedGeoVersion struct {
	size      int64
	modUnix   int64
	version   string
	checkedAt time.Time
}

const (
	statusConnectionCountCacheTTL = 15 * time.Second
	statusPublicIPCacheTTL        = 5 * time.Minute
)

type ProcessState string

const (
	Running ProcessState = "running"
	Stop    ProcessState = "stop"
	Error   ProcessState = "error"
)

type Status struct {
	T           time.Time `json:"-"`
	Cpu         float64   `json:"cpu"`
	CpuCores    int       `json:"cpuCores"`
	LogicalPro  int       `json:"logicalPro"`
	CpuSpeedMhz float64   `json:"cpuSpeedMhz"`
	Mem         struct {
		Current uint64 `json:"current"`
		Total   uint64 `json:"total"`
	} `json:"mem"`
	Swap struct {
		Current uint64 `json:"current"`
		Total   uint64 `json:"total"`
	} `json:"swap"`
	Disk struct {
		Current uint64 `json:"current"`
		Total   uint64 `json:"total"`
	} `json:"disk"`
	Xray struct {
		State            ProcessState `json:"state"`
		ErrorMsg         string       `json:"errorMsg"`
		Version          string       `json:"version"`
		IsRolledBack     bool         `json:"isRolledBack"`
		HasWorkingConfig bool         `json:"hasWorkingConfig"`
		RollbackReason   string       `json:"rollbackReason"`
	} `json:"xray"`
	Uptime   uint64    `json:"uptime"`
	HostName string    `json:"hostname"`
	Loads    []float64 `json:"loads"`
	TcpCount int       `json:"tcpCount"`
	UdpCount int       `json:"udpCount"`
	NetIO    struct {
		Up   uint64 `json:"up"`
		Down uint64 `json:"down"`
	} `json:"netIO"`
	NetTraffic struct {
		Sent uint64 `json:"sent"`
		Recv uint64 `json:"recv"`
	} `json:"netTraffic"`
	PublicIP struct {
		IPv4 string `json:"ipv4"`
		IPv6 string `json:"ipv6"`
	} `json:"publicIP"`
	GeoFiles struct {
		GeoIP struct {
			Exists    bool   `json:"exists"`
			Size      uint64 `json:"size"`
			UpdatedAt int64  `json:"updatedAt"`
			Version   string `json:"version"`
		} `json:"geoip"`
		GeoSite struct {
			Exists    bool   `json:"exists"`
			Size      uint64 `json:"size"`
			UpdatedAt int64  `json:"updatedAt"`
			Version   string `json:"version"`
		} `json:"geosite"`
	} `json:"geoFiles"`
	AppStats struct {
		Threads      uint32 `json:"threads"`
		Mem          uint64 `json:"mem"`
		Uptime       uint64 `json:"uptime"`
		TXUpdate     string `json:"tx_update"`
		PanelVersion string `json:"panel_version"`
	} `json:"appStats"`
}

type Release struct {
	TagName    string `json:"tag_name"`
	Draft      bool   `json:"draft"`
	Prerelease bool   `json:"prerelease"`
}

const minSupportedXrayVersion = "26.12.22"

func validateXrayVersion(rawVersion string) error {
	versionTag := strings.TrimSpace(strings.TrimPrefix(rawVersion, "v"))
	requested, err := version.NewVersion(versionTag)
	if err != nil {
		return fmt.Errorf("invalid Xray-core version %q", rawVersion)
	}
	minimum, _ := version.NewVersion(minSupportedXrayVersion)
	if requested.LessThan(minimum) {
		return fmt.Errorf("Xray-core version %q is below the minimum supported version v%s", rawVersion, minSupportedXrayVersion)
	}
	return nil
}

type ServerService struct {
	xrayService    XrayService
	inboundService InboundService
	settingService SettingService
}

type LogEntry struct {
	DateTime    time.Time
	FromAddress string
	ToAddress   string
	Inbound     string
	Outbound    string
	Email       string
	Event       int
}

func getPublicIP(url string) string {
	conn, err := stdnet.Dial("udp", url)
	if err != nil {
		return "N/A"
	}
	defer conn.Close()
	return conn.LocalAddr().(*stdnet.UDPAddr).IP.String()
}

func getCachedStatusNetworkMetrics(now time.Time) (tcpCount, udpCount int, ipv4, ipv6 string) {
	statusNetworkCache.Lock()
	defer statusNetworkCache.Unlock()

	if statusNetworkCache.connectionCountsUpdatedAt.IsZero() ||
		now.Sub(statusNetworkCache.connectionCountsUpdatedAt) >= statusConnectionCountCacheTTL {
		var err error
		statusNetworkCache.tcpCount, err = sys.GetTCPCount()
		if err != nil {
			logger.Warning("get tcp connections failed:", err)
		}
		statusNetworkCache.udpCount, err = sys.GetUDPCount()
		if err != nil {
			logger.Warning("get udp connections failed:", err)
		}
		statusNetworkCache.connectionCountsUpdatedAt = now
	}

	if statusNetworkCache.publicIPUpdatedAt.IsZero() ||
		now.Sub(statusNetworkCache.publicIPUpdatedAt) >= statusPublicIPCacheTTL {
		statusNetworkCache.ipv4 = getPublicIP("8.8.8.8:80")
		statusNetworkCache.ipv6 = getPublicIP("[2001:4860:4860::8888]:80")
		statusNetworkCache.publicIPUpdatedAt = now
	}

	return statusNetworkCache.tcpCount, statusNetworkCache.udpCount, statusNetworkCache.ipv4, statusNetworkCache.ipv6
}

func (s *ServerService) GetStatus(lastStatus *Status) *Status {
	now := time.Now()
	status := &Status{
		T: now,
	}

	statusCpuCache.Lock()
	if statusCpuCache.sampledAt.IsZero() || now.Sub(statusCpuCache.sampledAt) >= 1500*time.Millisecond {
		percents, err := cpu.Percent(0, false)
		if err != nil {
			logger.Warning("get cpu percent failed:", err)
		} else if len(percents) == 0 {
			logger.Warning("get cpu percent returned no values")
		} else {
			statusCpuCache.percent = percents[0]
			statusCpuCache.sampledAt = now
		}
	}
	status.Cpu = statusCpuCache.percent
	statusCpuCache.Unlock()

	// Use cached hardware properties to avoid heavy queries (WMI / /proc/cpuinfo) on every status poll
	hardwareMutex.RLock()
	hwExpired := time.Since(lastHardwareCheck) > 5*time.Minute || cachedCpuCores == 0
	hardwareMutex.RUnlock()

	if hwExpired {
		hardwareMutex.Lock()
		if time.Since(lastHardwareCheck) > 5*time.Minute || cachedCpuCores == 0 {
			cores, err := cpu.Counts(false)
			if err == nil && cores > 0 {
				cachedCpuCores = cores
			}
			cachedLogicalPro = runtime.NumCPU()

			cpuInfos, err := cpu.Info()
			if err == nil && len(cpuInfos) > 0 {
				cachedCpuSpeedMhz = cpuInfos[0].Mhz
			}

			hName, err := os.Hostname()
			if err == nil && hName != "" {
				cachedHostName = hName
			}
			lastHardwareCheck = now
		}
		hardwareMutex.Unlock()
	}

	hardwareMutex.RLock()
	status.CpuCores = cachedCpuCores
	status.LogicalPro = cachedLogicalPro
	status.CpuSpeedMhz = cachedCpuSpeedMhz
	hardwareMutex.RUnlock()

	if p != nil && p.IsRunning() {
		status.AppStats.Uptime = p.GetUptime()
	} else {
		status.AppStats.Uptime = 0
	}

	upTime, err := host.Uptime()
	if err != nil {
		logger.Warning("get uptime failed:", err)
	} else {
		status.Uptime = upTime
	}

	memInfo, err := mem.VirtualMemory()
	if err != nil {
		logger.Warning("get virtual memory failed:", err)
	} else {
		status.Mem.Current = memInfo.Used
		status.Mem.Total = memInfo.Total
	}

	swapInfo, err := mem.SwapMemory()
	if err != nil {
		logger.Warning("get swap memory failed:", err)
	} else {
		status.Swap.Current = swapInfo.Used
		status.Swap.Total = swapInfo.Total
	}

	distInfo, err := disk.Usage("/")
	if err != nil {
		logger.Warning("get dist usage failed:", err)
	} else {
		status.Disk.Current = distInfo.Used
		status.Disk.Total = distInfo.Total
	}

	avgState, err := load.Avg()
	if err != nil {
		logger.Warning("get load avg failed:", err)
	} else {
		status.Loads = []float64{avgState.Load1, avgState.Load5, avgState.Load15}
	}

	ioStats, err := net.IOCounters(false)
	if err != nil {
		logger.Warning("get io counters failed:", err)
	} else if len(ioStats) > 0 {
		ioStat := ioStats[0]
		status.NetTraffic.Sent = ioStat.BytesSent
		status.NetTraffic.Recv = ioStat.BytesRecv

		if lastStatus != nil {
			seconds := now.Sub(lastStatus.T).Seconds()
			if seconds > 0 {
				if status.NetTraffic.Sent >= lastStatus.NetTraffic.Sent {
					status.NetIO.Up = uint64(float64(status.NetTraffic.Sent-lastStatus.NetTraffic.Sent) / seconds)
				}
				if status.NetTraffic.Recv >= lastStatus.NetTraffic.Recv {
					status.NetIO.Down = uint64(float64(status.NetTraffic.Recv-lastStatus.NetTraffic.Recv) / seconds)
				}
			}
		}
	} else {
		logger.Warning("can not find io counters")
	}

	status.TcpCount, status.UdpCount, status.PublicIP.IPv4, status.PublicIP.IPv6 =
		getCachedStatusNetworkMetrics(now)
	fillGeoFileStatus := func(path string, dest *struct {
		Exists    bool   `json:"exists"`
		Size      uint64 `json:"size"`
		UpdatedAt int64  `json:"updatedAt"`
		Version   string `json:"version"`
	}) {
		info, err := os.Stat(path)
		if err != nil {
			dest.Exists = false
			dest.Size = 0
			dest.UpdatedAt = 0
			dest.Version = ""
			return
		}
		dest.Exists = true
		dest.Size = uint64(info.Size())
		dest.UpdatedAt = info.ModTime().Unix()
		dest.Version = s.readGeoFileVersionCached(path, info.Size(), info.ModTime().Unix())
	}
	fillGeoFileStatus(xray.GetGeoipPath(), &status.GeoFiles.GeoIP)
	fillGeoFileStatus(xray.GetGeositePath(), &status.GeoFiles.GeoSite)

	hardwareMutex.RLock()
	status.HostName = cachedHostName
	hardwareMutex.RUnlock()

	if s.xrayService.IsXrayRunning() {
		status.Xray.State = Running
		status.Xray.ErrorMsg = ""
	} else {
		err := s.xrayService.GetXrayErr()
		if err != nil {
			status.Xray.State = Error
		} else {
			status.Xray.State = Stop
		}
		status.Xray.ErrorMsg = s.xrayService.GetXrayResult()
	}
	status.Xray.Version = s.xrayService.GetXrayVersion()
	status.Xray.IsRolledBack = s.xrayService.IsRolledBack()
	status.Xray.HasWorkingConfig = s.xrayService.HasLastWorkingConfig()
	status.Xray.RollbackReason = s.xrayService.GetLastRollbackReason()
	var rtm runtime.MemStats
	runtime.ReadMemStats(&rtm)

	status.AppStats.Mem = rtm.Sys
	status.AppStats.Threads = uint32(runtime.NumGoroutine())
	if p != nil && p.IsRunning() {
		status.AppStats.Uptime = p.GetUptime()
	} else {
		status.AppStats.Uptime = 0
	}

	if isOutdated {
		status.AppStats.TXUpdate = latestVersion
		status.AppStats.PanelVersion = config.GetVersion()
	} else {
		status.AppStats.PanelVersion = config.GetVersion()
		status.AppStats.TXUpdate = latestVersion
	}
	return status
}

func (s *ServerService) CheckForUpdate(owner, repo, currentVersion string) (bool, string, error) {
	versions, err := s.GetPanelVersions()
	if err == nil {
		if len(versions) > 0 {
			isOutdated = true
			latestVersion = strings.TrimPrefix(versions[0], "v")
			logger.Info("A new version is available: ", latestVersion)
		} else {
			isOutdated = false
			latestVersion = strings.TrimPrefix(currentVersion, "v")
			logger.Info("You are using the latest version.")
		}
		checkErr = nil
		return isOutdated, latestVersion, nil
	}

	// Fallback to go-latest if GetPanelVersions failed
	g := &latest.GithubTag{
		Owner:      owner,
		Repository: repo,
	}

	res, err := latest.Check(g, strings.TrimPrefix(currentVersion, "v"))
	if err != nil || res == nil {
		checkErr = err
		return isOutdated, latestVersion, err
	}

	isOutdated = res.Outdated
	latestVersion = strings.TrimPrefix(res.Current, "v")
	if isOutdated {
		logger.Info("A new version is available: ", latestVersion)
	} else {
		logger.Info("You are using the latest version.")
	}

	return isOutdated, latestVersion, checkErr
}

func filterNewerPanelVersions(releases []Release, currentVersion string) []string {
	curVerStr := strings.TrimSpace(currentVersion)
	currentVer, err := version.NewVersion(curVerStr)
	if err != nil {
		currentVer, _ = version.NewVersion(strings.TrimPrefix(curVerStr, "v"))
	}

	type versionItem struct {
		tag string
		ver *version.Version
	}
	var newerItems []versionItem

	for _, release := range releases {
		if release.Draft {
			continue
		}
		tagName := strings.TrimSpace(release.TagName)
		if tagName == "" {
			continue
		}
		relVer, err := version.NewVersion(tagName)
		if err != nil {
			relVer, err = version.NewVersion(strings.TrimPrefix(tagName, "v"))
		}
		if err != nil {
			continue
		}

		if currentVer != nil {
			if relVer.GreaterThan(currentVer) {
				newerItems = append(newerItems, versionItem{tag: tagName, ver: relVer})
			}
		} else {
			newerItems = append(newerItems, versionItem{tag: tagName, ver: relVer})
		}
	}

	// Sort descending (highest version first)
	sort.Slice(newerItems, func(i, j int) bool {
		return newerItems[i].ver.GreaterThan(newerItems[j].ver)
	})

	result := make([]string, 0, len(newerItems))
	for _, item := range newerItems {
		result = append(result, item.tag)
	}
	return result
}

func (s *ServerService) GetPanelVersions() ([]string, error) {
	const PanelURL = "https://api.github.com/repos/Incognito-Coder/tx-ui/releases?per_page=30"

	req, err := http.NewRequest("GET", PanelURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "tx-ui/1.0")

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub API returned HTTP %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var releases []Release
	if err := json.Unmarshal(body, &releases); err != nil {
		return nil, err
	}

	return filterNewerPanelVersions(releases, config.GetVersion()), nil
}

func (s *ServerService) GetXrayVersions() ([]string, error) {
	const XrayURL = "https://api.github.com/repos/XTLS/Xray-core/releases?per_page=30"

	req, err := http.NewRequest("GET", XrayURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "tx-ui/1.0")

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub API returned HTTP %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var releases []Release
	if err := json.Unmarshal(body, &releases); err != nil {
		return nil, err
	}

	var versions []string
	for _, release := range releases {
		if !release.Draft && validateXrayVersion(release.TagName) == nil {
			versions = append(versions, release.TagName)
		}
	}
	return versions, nil
}

func (s *ServerService) StopXrayService() error {
	err := s.xrayService.StopXray()
	if err != nil {
		logger.Error("stop xray failed:", err)
		return err
	}

	return nil
}

func (s *ServerService) RestartXrayService() error {
	return s.xrayService.RestartXray(true)
}

func (s *ServerService) RollbackXrayConfig() error {
	return s.xrayService.RollbackToLastWorkingConfig()
}

func (s *ServerService) GetXrayRollbackStatus() map[string]interface{} {
	return s.xrayService.GetRollbackStatus()
}

func (s *ServerService) downloadXRay(version string) (string, error) {
	osName := runtime.GOOS
	arch := runtime.GOARCH

	switch osName {
	case "darwin":
		osName = "macos"
	}

	switch arch {
	case "amd64":
		arch = "64"
	case "arm64":
		arch = "arm64-v8a"
	case "armv7", "arm":
		arch = "arm32-v7a"
	case "armv6":
		arch = "arm32-v6"
	case "armv5":
		arch = "arm32-v5"
	case "386":
		arch = "32"
	case "s390x":
		arch = "s390x"
	case "mips64":
		arch = "mips64"
	case "mips64le":
		arch = "mips64le"
	case "mips":
		arch = "mips32"
	case "mipsle":
		arch = "mips32le"
	case "riscv64":
		arch = "riscv64"
	case "ppc64":
		arch = "ppc64"
	case "ppc64le":
		arch = "ppc64le"
	case "loong64":
		arch = "loong64"
	}

	fileName := fmt.Sprintf("Xray-%s-%s.zip", osName, arch)
	url := fmt.Sprintf("https://github.com/XTLS/Xray-core/releases/download/%s/%s", version, fileName)
	httpClient := &http.Client{Timeout: 5 * time.Minute}
	resp, err := httpClient.Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("failed to download xray-core release (%s): HTTP %d", fileName, resp.StatusCode)
	}

	os.Remove(fileName)
	file, err := os.Create(fileName)
	if err != nil {
		return "", err
	}
	defer file.Close()

	_, err = io.Copy(file, resp.Body)
	if err != nil {
		return "", err
	}

	return fileName, nil
}

func (s *ServerService) UpdateXray(version string) error {
	if err := validateXrayVersion(version); err != nil {
		return err
	}
	if err := s.StopXrayService(); err != nil {
		logger.Warning("failed to stop xray before update:", err)
	}

	zipFileName, err := s.downloadXRay(version)
	if err != nil {
		return err
	}
	defer os.Remove(zipFileName)

	zipFile, err := os.Open(zipFileName)
	if err != nil {
		return err
	}
	defer zipFile.Close()

	stat, err := zipFile.Stat()
	if err != nil {
		return err
	}
	reader, err := zip.NewReader(zipFile, stat.Size())
	if err != nil {
		return err
	}

	copyZipFile := func(zipName string, fileName string) error {
		zipFile, err := reader.Open(zipName)
		if err != nil {
			return err
		}
		defer zipFile.Close()
		os.MkdirAll(filepath.Dir(fileName), 0755)
		os.Remove(fileName)
		file, err := os.OpenFile(fileName, os.O_CREATE|os.O_RDWR|os.O_TRUNC, fs.ModePerm)
		if err != nil {
			return err
		}
		defer file.Close()
		_, err = io.Copy(file, zipFile)
		return err
	}

	zipEntryName := "xray"
	if runtime.GOOS == "windows" {
		zipEntryName = "xray.exe"
	}
	err = copyZipFile(zipEntryName, xray.GetBinaryPath())
	if err != nil {
		return err
	}
	if err := s.xrayService.RestartXray(true); err != nil {
		logger.Error("start xray failed:", err)
		return err
	}

	return nil
}

func (s *ServerService) GetGeoVersions() ([]string, error) {
	const GeoURL = "https://api.github.com/repos/Loyalsoldier/v2ray-rules-dat/releases?per_page=10"

	req, err := http.NewRequest("GET", GeoURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "tx-ui/1.0")

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub API returned HTTP %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var releases []Release
	if err := json.Unmarshal(body, &releases); err != nil {
		return nil, err
	}

	var versions []string
	for _, release := range releases {
		if release.Draft {
			continue
		}
		if release.TagName != "" {
			versions = append(versions, release.TagName)
		}
		if len(versions) >= 10 {
			break
		}
	}
	return versions, nil
}

func (s *ServerService) UpdateGeoFiles(targetVersion ...string) error {
	versionTag := ""
	if len(targetVersion) > 0 {
		versionTag = strings.TrimSpace(targetVersion[0])
	}
	if versionTag == "latest" {
		versionTag = ""
	}

	var geoipURL, geositeURL string
	if versionTag != "" {
		geoipURL = fmt.Sprintf("https://github.com/Loyalsoldier/v2ray-rules-dat/releases/download/%s/geoip.dat", versionTag)
		geositeURL = fmt.Sprintf("https://github.com/Loyalsoldier/v2ray-rules-dat/releases/download/%s/geosite.dat", versionTag)
	} else {
		geoipURL = "https://github.com/Loyalsoldier/v2ray-rules-dat/releases/latest/download/geoip.dat"
		geositeURL = "https://github.com/Loyalsoldier/v2ray-rules-dat/releases/latest/download/geosite.dat"
	}

	files := []struct {
		url  string
		path string
		name string
	}{
		{
			url:  geoipURL,
			path: xray.GetGeoipPath(),
			name: "geoip.dat",
		},
		{
			url:  geositeURL,
			path: xray.GetGeositePath(),
			name: "geosite.dat",
		},
	}

	client := &http.Client{Timeout: 2 * time.Minute}
	for _, file := range files {
		version := versionTag
		if version == "" {
			var err error
			version, err = getLatestReleaseTag(file.url, file.name)
			if err != nil {
				logger.Warningf("failed to detect %s version: %v", file.name, err)
				version = ""
			}
		}

		req, err := http.NewRequest(http.MethodGet, file.url, nil)
		if err != nil {
			return fmt.Errorf("create request for %s: %w", file.name, err)
		}
		req.Header.Set("User-Agent", "tx-ui")

		resp, err := client.Do(req)
		if err != nil {
			return fmt.Errorf("download %s: %w", file.name, err)
		}
		if resp.StatusCode != http.StatusOK {
			resp.Body.Close()
			return fmt.Errorf("download %s: unexpected status %s", file.name, resp.Status)
		}

		if err := os.MkdirAll(filepath.Dir(file.path), 0o755); err != nil {
			resp.Body.Close()
			return fmt.Errorf("prepare directory for %s: %w", file.name, err)
		}

		tmpPath := file.path + ".tmp"
		tmpFile, err := os.OpenFile(tmpPath, os.O_CREATE|os.O_RDWR|os.O_TRUNC, 0o644)
		if err != nil {
			resp.Body.Close()
			return fmt.Errorf("create temp file for %s: %w", file.name, err)
		}

		_, copyErr := io.Copy(tmpFile, resp.Body)
		closeErr := tmpFile.Close()
		resp.Body.Close()
		if copyErr != nil {
			_ = os.Remove(tmpPath)
			return fmt.Errorf("write %s: %w", file.name, copyErr)
		}
		if closeErr != nil {
			_ = os.Remove(tmpPath)
			return fmt.Errorf("close temp file for %s: %w", file.name, closeErr)
		}
		if err := os.Rename(tmpPath, file.path); err != nil {
			_ = os.Remove(tmpPath)
			return fmt.Errorf("replace %s: %w", file.name, err)
		}

		if version != "" {
			if err := os.WriteFile(file.path+".version", []byte(version), 0o644); err != nil {
				logger.Warningf("failed to write %s version file: %v", file.name, err)
			}
			dbFolder := config.GetDBFolderPath()
			_ = os.WriteFile(filepath.Join(dbFolder, file.name+".version"), []byte(version), 0o644)
			settingKey := "geoipVersion"
			if strings.Contains(strings.ToLower(file.name), "geosite") {
				settingKey = "geositeVersion"
			}
			_ = s.settingService.saveSetting(settingKey, version)
		}
	}

	if err := s.xrayService.RestartXray(true); err != nil {
		logger.Error("restart xray after geo files update failed:", err)
		return err
	}

	return nil
}

func extractReleaseTag(path string, fileName string) string {
	parts := strings.Split(path, "/")
	for i := 0; i < len(parts)-2; i++ {
		if parts[i] == "download" && parts[i+2] == fileName {
			return strings.TrimSpace(parts[i+1])
		}
	}
	return ""
}

func getLatestReleaseTag(assetURL string, assetName string) (string, error) {
	noRedirectClient := &http.Client{
		Timeout: 20 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	req, err := http.NewRequest(http.MethodGet, assetURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "tx-ui")

	resp, err := noRedirectClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	location := resp.Header.Get("Location")
	if location == "" {
		// Some proxies may still follow redirects. Try current request URL path as fallback.
		return extractReleaseTag(resp.Request.URL.Path, assetName), nil
	}

	return extractReleaseTag(location, assetName), nil
}

var (
	geoResolveMutex sync.Mutex
	geoResolving    = make(map[string]bool)
	lastGeoResolve  = make(map[string]time.Time)
)

func (s *ServerService) readGeoFileVersionCached(path string, size, modUnix int64) string {
	geoVersionCacheMu.RLock()
	entry, ok := geoVersionCache[path]
	geoVersionCacheMu.RUnlock()
	if ok && entry.size == size && entry.modUnix == modUnix {
		if entry.version != "" || time.Since(entry.checkedAt) < 60*time.Second {
			return entry.version
		}
	}
	v := s.readGeoFileVersion(path)
	geoVersionCacheMu.Lock()
	geoVersionCache[path] = cachedGeoVersion{
		size:      size,
		modUnix:   modUnix,
		version:   v,
		checkedAt: time.Now(),
	}
	geoVersionCacheMu.Unlock()
	return v
}

func (s *ServerService) readGeoFileVersion(path string) string {
	fileName := filepath.Base(path)
	versionFile := path + ".version"

	// 1. Check direct .version file in bin/
	if data, err := os.ReadFile(versionFile); err == nil {
		v := strings.TrimSpace(string(data))
		if v != "" {
			return v
		}
	}

	settingKey := "geoipVersion"
	if strings.Contains(strings.ToLower(fileName), "geosite") {
		settingKey = "geositeVersion"
	}

	// 2. Check persistent folder (/etc/x-ui/<fileName>.version)
	dbFolder := config.GetDBFolderPath()
	etcVersionFile := filepath.Join(dbFolder, fileName+".version")
	if data, err := os.ReadFile(etcVersionFile); err == nil {
		v := strings.TrimSpace(string(data))
		if v != "" {
			_ = os.WriteFile(versionFile, []byte(v), 0o644)
			_ = s.settingService.saveSetting(settingKey, v)
			return v
		}
	}

	// 3. Check database setting
	if dbVer, err := s.settingService.getString(settingKey); err == nil {
		v := strings.TrimSpace(dbVer)
		if v != "" {
			_ = os.WriteFile(versionFile, []byte(v), 0o644)
			_ = os.WriteFile(etcVersionFile, []byte(v), 0o644)
			return v
		}
	}

	// 4. If the geo file exists on disk but has no version recorded anywhere,
	// auto-resolve it in the background so GetStatus is not blocked.
	if info, err := os.Stat(path); err == nil && info.Size() > 0 {
		geoResolveMutex.Lock()
		resolving := geoResolving[fileName]
		lastAttempt := lastGeoResolve[fileName]
		if !resolving && time.Since(lastAttempt) > 5*time.Minute {
			geoResolving[fileName] = true
			geoResolveMutex.Unlock()

			go func() {
				defer func() {
					geoResolveMutex.Lock()
					geoResolving[fileName] = false
					lastGeoResolve[fileName] = time.Now()
					geoResolveMutex.Unlock()
				}()

				tag, err := getLatestReleaseTag("https://github.com/Loyalsoldier/v2ray-rules-dat/releases/latest/download/"+fileName, fileName)
				if err != nil || tag == "" {
					logger.Warningf("auto-detect %s version failed: %v", fileName, err)
					return
				}
				tag = strings.TrimSpace(tag)
				_ = os.WriteFile(versionFile, []byte(tag), 0o644)
				_ = os.WriteFile(etcVersionFile, []byte(tag), 0o644)
				_ = s.settingService.saveSetting(settingKey, tag)
				logger.Infof("Successfully auto-detected and saved %s version: %s", fileName, tag)
			}()
		} else {
			geoResolveMutex.Unlock()
		}
	}

	return ""
}

func readGeoFileVersion(path string) string {
	data, err := os.ReadFile(path + ".version")
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(data))
}

func getPanelArch() (string, error) {
	switch runtime.GOARCH {
	case "amd64":
		return "amd64", nil
	case "arm64":
		return "arm64", nil
	case "386":
		return "386", nil
	case "s390x":
		return "s390x", nil
	case "riscv64":
		return "riscv64", nil
	case "mips":
		return "mips", nil
	case "mipsle":
		return "mipsle", nil
	case "mips64":
		return "mips64", nil
	case "mips64le":
		return "mips64le", nil
	case "ppc64le":
		return "ppc64le", nil
	case "loong64":
		return "loong64", nil
	case "arm":
		out, err := exec.Command("uname", "-m").Output()
		if err == nil {
			m := strings.ToLower(strings.TrimSpace(string(out)))
			if strings.Contains(m, "armv5") {
				return "armv5", nil
			} else if strings.Contains(m, "armv6") {
				return "armv6", nil
			} else if strings.Contains(m, "armv7") {
				return "armv7", nil
			}
		}
		return "armv7", nil
	default:
		out, err := exec.Command("uname", "-m").Output()
		if err == nil {
			archMap := map[string]string{
				"x86_64": "amd64", "x64": "amd64", "amd64": "amd64",
				"i386": "386", "i686": "386", "x86": "386",
				"armv8": "arm64", "arm64": "arm64", "aarch64": "arm64",
				"armv7l": "armv7", "armv7": "armv7", "arm": "armv7",
				"armv6l": "armv6", "armv6": "armv6", "armv5": "armv5",
				"s390x": "s390x",
				"riscv64": "riscv64",
				"mips": "mips", "mipsel": "mipsle", "mipsle": "mipsle",
				"mips64": "mips64", "mips64el": "mips64le", "mips64le": "mips64le",
				"ppc64le": "ppc64le", "loong64": "loong64", "loongarch64": "loong64",
			}
			if val, exists := archMap[strings.TrimSpace(string(out))]; exists {
				return val, nil
			}
		}
		return "", fmt.Errorf("unsupported CPU architecture: %s", runtime.GOARCH)
	}
}

func downloadFile(url, dest string) error {
	client := &http.Client{Timeout: 3 * time.Minute}
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "tx-ui/1.0")

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}

	out, err := os.Create(dest)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, resp.Body)
	return err
}

func (s *ServerService) UpdatePanel(version string) error {
	logger.Info("Starting x-ui installation...")

	// Detect system architecture
	arch, err := getPanelArch()
	if err != nil {
		logger.Error("Unsupported CPU architecture:", err)
		return err
	}

	// Get latest version if not provided
	version = strings.TrimSpace(version)
	if version == "" {
		logger.Info("Fetching latest version...")
		client := &http.Client{Timeout: 15 * time.Second}
		req, err := http.NewRequest("GET", "https://api.github.com/repos/Incognito-Coder/tx-ui/releases/latest", nil)
		if err != nil {
			return err
		}
		req.Header.Set("User-Agent", "tx-ui/1.0")
		resp, err := client.Do(req)
		if err != nil {
			logger.Error("Failed to fetch latest version:", err)
			return err
		}
		defer resp.Body.Close()

		var latestRel Release
		if err := json.NewDecoder(resp.Body).Decode(&latestRel); err != nil {
			logger.Error("Failed to decode latest release:", err)
			return err
		}
		version = strings.TrimSpace(latestRel.TagName)
		if version == "" {
			return fmt.Errorf("failed to determine latest panel version")
		}
	}

	if !strings.HasPrefix(version, "v") {
		version = "v" + version
	}

	// Download x-ui
	_ = os.MkdirAll("/usr/local", 0o755)
	url := fmt.Sprintf("https://github.com/Incognito-Coder/tx-ui/releases/download/%s/x-ui-linux-%s.tar.gz", version, arch)
	filePath := fmt.Sprintf("/usr/local/x-ui-linux-%s.tar.gz", arch)
	logger.Infof("Downloading %s to %s", url, filePath)

	err = downloadFile(url, filePath)
	if err != nil {
		logger.Warningf("Go HTTP download failed (%v), falling back to curl/wget...", err)
		var dlErr error
		if _, curlErr := exec.LookPath("curl"); curlErr == nil {
			dlErr = exec.Command("curl", "-fsSL", "-o", filePath, url).Run()
		} else {
			dlErr = exec.Command("wget", "-q", "-O", filePath, url).Run()
			if dlErr != nil {
				dlErr = exec.Command("wget", "-N", "--no-check-certificate", "-O", filePath, url).Run()
			}
		}
		if dlErr != nil {
			logger.Errorf("Download failed: %v", dlErr)
			return fmt.Errorf("download failed: %w", dlErr)
		}
	}

	// Backup geo version files before removing /usr/local/x-ui/
	dbFolder := config.GetDBFolderPath()
	_ = os.MkdirAll(dbFolder, 0o755)
	if geoipVer := s.readGeoFileVersion(xray.GetGeoipPath()); geoipVer != "" {
		_ = os.WriteFile(filepath.Join(dbFolder, "geoip.dat.version"), []byte(geoipVer), 0o644)
		_ = s.settingService.saveSetting("geoipVersion", geoipVer)
	}
	if geositeVer := s.readGeoFileVersion(xray.GetGeositePath()); geositeVer != "" {
		_ = os.WriteFile(filepath.Join(dbFolder, "geosite.dat.version"), []byte(geositeVer), 0o644)
		_ = s.settingService.saveSetting("geositeVersion", geositeVer)
	}

	_ = os.RemoveAll("/usr/local/x-ui/")

	// Extract, configure, and install
	logger.Debug("Extracting...")
	extractErr := exec.Command("tar", "-zxf", filePath, "-C", "/usr/local/").Run()
	_ = os.Remove(filePath)
	if extractErr != nil {
		logger.Errorf("Tar extract failed: %v", extractErr)
		return fmt.Errorf("tar extract failed: %w", extractErr)
	}

	// Restore geo version files if missing after tar extraction
	restoreGeoVersion := func(geoPath, settingKey string) {
		fileName := filepath.Base(geoPath)
		targetVersionFile := geoPath + ".version"
		if _, err := os.Stat(targetVersionFile); os.IsNotExist(err) {
			if data, err := os.ReadFile(filepath.Join(dbFolder, fileName+".version")); err == nil && len(strings.TrimSpace(string(data))) > 0 {
				_ = os.WriteFile(targetVersionFile, data, 0o644)
			} else if dbVer, err := s.settingService.getString(settingKey); err == nil && dbVer != "" {
				_ = os.WriteFile(targetVersionFile, []byte(dbVer), 0o644)
			}
		}
	}
	restoreGeoVersion(xray.GetGeoipPath(), "geoipVersion")
	restoreGeoVersion(xray.GetGeositePath(), "geositeVersion")

	_ = exec.Command("chmod", "+x", "/usr/local/x-ui/x-ui").Run()
	if arch == "armv5" || arch == "armv6" || arch == "armv7" {
		_ = os.Rename(fmt.Sprintf("/usr/local/x-ui/bin/xray-linux-%s", arch), "/usr/local/x-ui/bin/xray-linux-arm")
		_ = exec.Command("chmod", "+x", "/usr/local/x-ui/bin/xray-linux-arm").Run()
		_ = os.Rename(fmt.Sprintf("/usr/local/x-ui/bin/mtg-linux-%s", arch), "/usr/local/x-ui/bin/mtg-linux-arm")
		_ = exec.Command("chmod", "+x", "/usr/local/x-ui/bin/mtg-linux-arm").Run()
	}
	xrayLinux := fmt.Sprintf("/usr/local/x-ui/bin/xray-linux-%s", arch)
	_ = exec.Command("chmod", "+x", xrayLinux).Run()
	_ = exec.Command("chmod", "+x", "/usr/local/x-ui/bin/xray-linux-arm").Run()
	_ = exec.Command("chmod", "+x", fmt.Sprintf("/usr/local/x-ui/bin/mtg-linux-%s", arch)).Run()

	// Update management script via Go HTTP client (compatible with OpenWrt without GNU wget flags).
	scriptURL := "https://raw.githubusercontent.com/Incognito-Coder/tx-ui/main/x-ui.sh"
	if err := downloadFile(scriptURL, "/usr/bin/x-ui"); err != nil {
		if data, readErr := os.ReadFile("/usr/local/x-ui/x-ui.sh"); readErr == nil && len(data) > 0 {
			_ = os.WriteFile("/usr/bin/x-ui", data, 0o755)
		}
	}
	_ = exec.Command("chmod", "+x", "/usr/bin/x-ui").Run()
	_ = exec.Command("chmod", "+x", "/usr/local/x-ui/x-ui.sh").Run()
	_ = exec.Command("ln", "-sf", "/usr/bin/x-ui", "/usr/bin/tx-ui").Run()

	if _, err := exec.LookPath("systemctl"); err == nil {
		if _, err := os.Stat("/usr/local/x-ui/x-ui.service"); err == nil {
			_ = os.MkdirAll("/etc/systemd/system", 0o755)
			_ = exec.Command("cp", "-f", "/usr/local/x-ui/x-ui.service", "/etc/systemd/system/").Run()
		}
		_ = exec.Command("systemctl", "daemon-reload").Run()
		_ = exec.Command("systemctl", "enable", "x-ui").Run()
	} else if _, err := os.Stat("/etc/rc.common"); err == nil || func() bool { _, e := os.Stat("/etc/openwrt_release"); return e == nil }() {
		if _, err := os.Stat("/usr/local/x-ui/x-ui.init"); err == nil {
			_ = exec.Command("cp", "-f", "/usr/local/x-ui/x-ui.init", "/etc/init.d/x-ui").Run()
		} else {
			_ = downloadFile("https://raw.githubusercontent.com/Incognito-Coder/tx-ui/main/x-ui.init", "/etc/init.d/x-ui")
		}
		_ = exec.Command("chmod", "+x", "/etc/init.d/x-ui").Run()
		_ = exec.Command("/etc/init.d/x-ui", "enable").Run()
	}

	logger.Infof("x-ui %s installation finished successfully!", version)
	return nil
}

func (s *ServerService) ApplyTunnel(ip string, port string, username string, password string) error {
	if out, err := exec.Command("wget", "--no-check-certificate", "https://raw.githubusercontent.com/Incognito-Coder/6to4/master/sender.py").CombinedOutput(); err != nil {
		logger.Warningf("Failed to download tunnel sender script: %v (%s)", err, strings.TrimSpace(string(out)))
	}
	if out, err := exec.Command("python3", "sender.py", ip).CombinedOutput(); err != nil {
		logger.Warningf("Tunnel sender script returned error: %v (%s)", err, strings.TrimSpace(string(out)))
	}
	config := &ssh.ClientConfig{
		User: username,
		Auth: []ssh.AuthMethod{
			ssh.Password(password),
		},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		Timeout:         15 * time.Second,
	}

	client, err := ssh.Dial("tcp", stdnet.JoinHostPort(ip, port), config)
	if err != nil {
		logger.Errorf("Failed to dial: %s", err)
		return err
	}
	defer client.Close()

	session, err := client.NewSession()
	if err != nil {
		logger.Errorf("Failed to create session: %s", err)
		return err
	}
	defer session.Close()
	if out, err := session.CombinedOutput("wget https://raw.githubusercontent.com/Incognito-Coder/6to4/master/receiver.py && python3 receiver.py " + getPublicIP("8.8.8.8:80")); err != nil {
		logger.Errorf("Failed to execute remote tunnel script: %v (%s)", err, strings.TrimSpace(string(out)))
		return err
	}
	return nil
}

func (s *ServerService) GetLogs(count string, level string, syslog string) []string {
	c, _ := strconv.Atoi(count)
	var lines []string

	if syslog == "true" {
		if _, err := exec.LookPath("journalctl"); err == nil {
			cmdArgs := []string{"journalctl", "-u", "x-ui", "--no-pager", "-n", count, "-p", level}
			cmd := exec.Command(cmdArgs[0], cmdArgs[1:]...)
			var out bytes.Buffer
			cmd.Stdout = &out
			if err := cmd.Run(); err != nil {
				return []string{"Failed to run journalctl command!"}
			}
			lines = strings.Split(out.String(), "\n")
		} else if _, err := exec.LookPath("logread"); err == nil {
			// OpenWrt syslog uses logread rather than journalctl.
			cmd := exec.Command("logread")
			var out bytes.Buffer
			cmd.Stdout = &out
			if err := cmd.Run(); err != nil {
				return []string{"Failed to run logread command!"}
			}
			allLines := strings.Split(strings.TrimSpace(out.String()), "\n")
			var filtered []string
			for _, l := range allLines {
				if strings.Contains(l, "x-ui") || strings.Contains(l, "xray") {
					filtered = append(filtered, l)
				}
			}
			if len(filtered) == 0 {
				filtered = allLines
			}
			if c > 0 && len(filtered) > c {
				filtered = filtered[len(filtered)-c:]
			}
			lines = filtered
		} else {
			lines = logger.GetLogs(c, level)
		}
	} else {
		lines = logger.GetLogs(c, level)
	}

	return lines
}

func (s *ServerService) GetXrayLogs(
	count string,
	filter string,
	showDirect string,
	showBlocked string,
	showProxy string,
	freedoms []string,
	blackholes []string) []LogEntry {

	const (
		Direct = iota
		Blocked
		Proxied
	)

	countInt, _ := strconv.Atoi(count)
	var entries []LogEntry

	pathToAccessLog, err := xray.GetAccessLogPath()
	if err != nil {
		return nil
	}

	file, err := os.Open(pathToAccessLog)
	if err != nil {
		return nil
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		if line == "" || strings.Contains(line, "api -> api") {
			continue
		}
		if filter != "" && !strings.Contains(line, filter) {
			//applying filter if it's not empty
			continue
		}

		var entry LogEntry
		parts := strings.Fields(line)

		for i, part := range parts {

			if i == 0 && len(parts) >= 2 {
				dateTime, err := time.Parse("2006/01/02 15:04:05.999999", parts[0]+" "+parts[1])
				if err != nil {
					continue
				}
				entry.DateTime = dateTime
			}

			if part == "from" && i+1 < len(parts) {
				entry.FromAddress = parts[i+1]
			} else if part == "accepted" && i+1 < len(parts) {
				entry.ToAddress = parts[i+1]
			} else if strings.HasPrefix(part, "[") {
				entry.Inbound = part[1:]
			} else if strings.HasSuffix(part, "]") {
				entry.Outbound = part[:len(part)-1]
			} else if part == "email:" && i+1 < len(parts) {
				entry.Email = parts[i+1]
			}
		}

		if logEntryContains(line, freedoms) {
			if showDirect == "false" {
				continue
			}
			entry.Event = Direct
		} else if logEntryContains(line, blackholes) {
			if showBlocked == "false" {
				continue
			}
			entry.Event = Blocked
		} else {
			if showProxy == "false" {
				continue
			}
			entry.Event = Proxied
		}

		entries = append(entries, entry)
	}

	if countInt <= 0 {
		entries = nil
	} else if len(entries) > countInt {
		entries = entries[len(entries)-countInt:]
	}

	return entries
}

func logEntryContains(line string, suffixes []string) bool {
	for _, sfx := range suffixes {
		if strings.Contains(line, sfx+"]") {
			return true
		}
	}
	return false
}

func (s *ServerService) GetConfigJson() (interface{}, error) {
	config, err := s.xrayService.GetXrayConfig()
	if err != nil {
		return nil, err
	}
	contents, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return nil, err
	}

	var jsonData interface{}
	err = json.Unmarshal(contents, &jsonData)
	if err != nil {
		return nil, err
	}

	return jsonData, nil
}

func (s *ServerService) GetDb() ([]byte, error) {
	dbOpsMu.Lock()
	defer dbOpsMu.Unlock()

	if database.IsPostgres() {
		f, err := os.CreateTemp(filepath.Dir(config.GetDBPath()), "x-ui-export-*.db")
		if err != nil {
			return nil, err
		}
		tempExport := f.Name()
		_ = f.Close()
		defer func() {
			_ = os.Remove(tempExport)
			_ = os.Remove(tempExport + "-wal")
			_ = os.Remove(tempExport + "-shm")
		}()
		if err := database.ExportPostgresToSQLite(tempExport); err != nil {
			return nil, err
		}
		return os.ReadFile(tempExport)
	}

	// Update by manually trigger a checkpoint operation
	err := database.Checkpoint()
	if err != nil {
		return nil, err
	}
	// Open the file for reading
	file, err := os.Open(config.GetDBPath())
	if err != nil {
		return nil, err
	}
	defer file.Close()

	// Read the file contents
	fileContents, err := io.ReadAll(file)
	if err != nil {
		return nil, err
	}

	return fileContents, nil
}

func (s *ServerService) ImportDB(file multipart.File) (retErr error) {
	dbOpsMu.Lock()
	defer dbOpsMu.Unlock()

	// 1. Seek to beginning of multipart file
	if seeker, ok := file.(io.Seeker); ok {
		_, _ = seeker.Seek(0, io.SeekStart)
	}

	// 2. Validate SQLite database signature
	isValidDb, err := database.IsSQLiteDB(file)
	if err != nil {
		return common.NewErrorf("Error checking db file format: %v", err)
	}
	if !isValidDb {
		return common.NewError("Invalid db file format: file is not a valid SQLite database")
	}

	// Reset seeker to beginning before copying
	if seeker, ok := file.(io.Seeker); ok {
		_, err = seeker.Seek(0, io.SeekStart)
		if err != nil {
			return common.NewErrorf("Error resetting file reader: %v", err)
		}
	}

	// 3. Save uploaded file to a unique temporary file on the same filesystem
	tempFile, err := os.CreateTemp(filepath.Dir(config.GetDBPath()), "x-ui-import-*.db")
	if err != nil {
		return common.NewErrorf("Error creating temporary db file: %v", err)
	}
	tempPath := tempFile.Name()

	_, err = io.Copy(tempFile, file)
	if err != nil {
		tempFile.Close()
		_ = os.Remove(tempPath)
		return common.NewErrorf("Error saving uploaded db: %v", err)
	}

	// Explicitly flush buffers and CLOSE tempFile immediately so SQLite can open and lock it cleanly
	if err := tempFile.Sync(); err != nil {
		tempFile.Close()
		_ = os.Remove(tempPath)
		return common.NewErrorf("Error syncing db to disk: %v", err)
	}
	if err := tempFile.Close(); err != nil {
		_ = os.Remove(tempPath)
		return common.NewErrorf("Error closing temporary db file: %v", err)
	}

	defer func() {
		_ = os.Remove(tempPath)
		_ = os.Remove(tempPath + "-wal")
		_ = os.Remove(tempPath + "-shm")
	}()

	// 4. Validate temporary database in isolation (ensures tables and integrity are valid without altering global state)
	if err := database.ValidateSQLiteDB(tempPath); err != nil {
		return common.NewErrorf("Database verification failed: %v", err)
	}

	// Both import targets stop Xray before replacing its configuration. Restart it
	// once on every exit path, including failed imports, and return startup errors.
	_ = s.StopXrayService()
	defer func() {
		if restartErr := s.RestartXrayService(); restartErr != nil {
			if retErr == nil {
				retErr = common.NewErrorf("database import finished, but failed to start Xray: %v", restartErr)
			} else {
				logger.Error("failed to restart Xray after database import error:", restartErr)
			}
		}
	}()

	// 5. If running on PostgreSQL, import tables from SQLite temp file directly into PostgreSQL
	if database.IsPostgres() {
		if err := database.ImportSQLiteToPostgres(tempPath); err != nil {
			return common.NewErrorf("Failed to import database into PostgreSQL: %v", err)
		}
		s.inboundService.MigrateDB()
		return nil
	}

	// 6. If running on SQLite:
	// Checkpoint and close current live DB so locks and active connection handles are completely released
	_ = database.Checkpoint()
	if err := database.CloseDB(); err != nil {
		return common.NewErrorf("Error closing current database: %v", err)
	}

	dbPath := config.GetDBPath()
	walPath := dbPath + "-wal"
	shmPath := dbPath + "-shm"
	fallbackPath := dbPath + ".backup"
	fallbackWalPath := dbPath + ".backup-wal"

	// Remove old fallback backups if any
	_ = os.Remove(fallbackPath)
	_ = os.Remove(fallbackWalPath)

	// Move current DB to fallback
	if err := os.Rename(dbPath, fallbackPath); err != nil {
		_ = database.InitDB(dbPath)
		return common.NewErrorf("Error backing up current db file: %v", err)
	}
	if _, err := os.Stat(walPath); err == nil {
		_ = os.Rename(walPath, fallbackWalPath)
	}
	_ = os.Remove(shmPath)

	// CRITICAL: Clean up any stale wal/shm at target dbPath so new DB doesn't inherit old WAL!
	_ = os.Remove(walPath)
	_ = os.Remove(shmPath)

	// Ensure temp wal/shm are truncated/removed before moving
	_ = os.Remove(tempPath + "-wal")
	_ = os.Remove(tempPath + "-shm")

	// Move temp to DB path
	if err := os.Rename(tempPath, dbPath); err != nil {
		// Rollback from fallback
		_ = os.Rename(fallbackPath, dbPath)
		if _, errW := os.Stat(fallbackWalPath); errW == nil {
			_ = os.Rename(fallbackWalPath, walPath)
		}
		_ = database.InitDB(dbPath)
		return common.NewErrorf("Error moving new db file into place: %v", err)
	}

	// Initialize and migrate the newly imported database
	if err := database.InitDB(dbPath); err != nil {
		// Rollback from fallback
		_ = database.CloseDB()
		_ = os.Remove(dbPath)
		_ = os.Remove(walPath)
		_ = os.Remove(shmPath)
		_ = os.Rename(fallbackPath, dbPath)
		if _, errW := os.Stat(fallbackWalPath); errW == nil {
			_ = os.Rename(fallbackWalPath, walPath)
		}
		_ = database.InitDB(dbPath)
		return common.NewErrorf("Error migrating imported db: %v", err)
	}

	// Clean up fallback backups
	_ = os.Remove(fallbackPath)
	_ = os.Remove(fallbackWalPath)

	s.inboundService.MigrateDB()

	return nil
}

func parseKeyPairOutput(output string) (string, string, error) {
	lines := strings.Split(strings.TrimSpace(output), "\n")
	if len(lines) < 2 {
		return "", "", fmt.Errorf("unexpected xray key output format: %q", strings.TrimSpace(output))
	}
	firstParts := strings.SplitN(lines[0], ":", 2)
	secondParts := strings.SplitN(lines[1], ":", 2)
	if len(firstParts) != 2 || len(secondParts) != 2 {
		return "", "", fmt.Errorf("unexpected xray key line format: %q", strings.TrimSpace(output))
	}
	return strings.TrimSpace(firstParts[1]), strings.TrimSpace(secondParts[1]), nil
}

func runXrayKeyPairCmd(subcommand string, firstKey string, secondKey string) (map[string]any, error) {
	cmd := exec.Command(xray.GetBinaryPath(), subcommand)
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		return nil, err
	}
	firstVal, secondVal, err := parseKeyPairOutput(out.String())
	if err != nil {
		return nil, err
	}
	return map[string]any{
		firstKey:  firstVal,
		secondKey: secondVal,
	}, nil
}

func (s *ServerService) GetNewX25519Cert() (interface{}, error) {
	return runXrayKeyPairCmd("x25519", "privateKey", "publicKey")
}

func (s *ServerService) GetNewmldsa65() (any, error) {
	return runXrayKeyPairCmd("mldsa65", "seed", "verify")
}
func (s *ServerService) GetNewCert() (any, error) {
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, err
	}

	notBefore := time.Now()
	notAfter := notBefore.Add(365 * 24 * time.Hour)

	serialNumberLimit := new(big.Int).Lsh(big.NewInt(1), 128)
	serialNumber, err := rand.Int(rand.Reader, serialNumberLimit)
	if err != nil {
		return nil, err
	}

	template := x509.Certificate{
		SerialNumber: serialNumber,
		Subject: pkix.Name{
			Organization: []string{"Xray Self Signed"},
			CommonName:   "www.example.com",
		},
		NotBefore:             notBefore,
		NotAfter:              notAfter,
		KeyUsage:              x509.KeyUsageKeyEncipherment | x509.KeyUsageDigitalSignature,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
		DNSNames:              []string{"www.example.com", "example.com"},
	}

	derBytes, err := x509.CreateCertificate(rand.Reader, &template, &template, &priv.PublicKey, priv)
	if err != nil {
		return nil, err
	}

	certPem := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: derBytes})

	privBytes, err := x509.MarshalPKCS8PrivateKey(priv)
	if err != nil {
		return nil, err
	}
	keyPem := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: privBytes})

	return map[string]string{
		"cert": string(certPem),
		"key":  string(keyPem),
	}, nil
}

func (s *ServerService) GetNewEchCert(sni string) (interface{}, error) {
	sni = strings.TrimSpace(sni)
	if sni == "" {
		return nil, common.NewError("sni cannot be empty")
	}
	// Run the command
	cmd := exec.Command(xray.GetBinaryPath(), "tls", "ech", "--serverName", sni)
	var out bytes.Buffer
	cmd.Stdout = &out
	err := cmd.Run()
	if err != nil {
		return nil, err
	}

	lines := strings.Split(strings.ReplaceAll(out.String(), "\r\n", "\n"), "\n")
	var configList, serverKeys string
	for i := 0; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])
		if strings.HasPrefix(line, "ECH config list:") && i+1 < len(lines) {
			configList = strings.TrimSpace(lines[i+1])
		} else if strings.HasPrefix(line, "ECH server keys:") && i+1 < len(lines) {
			serverKeys = strings.TrimSpace(lines[i+1])
		}
	}

	if configList == "" || serverKeys == "" {
		return nil, common.NewError("invalid ech cert")
	}

	return map[string]interface{}{
		"echServerKeys": serverKeys,
		"echConfigList": configList,
	}, nil
}

func (s *ServerService) GetNewVlessEnc() (any, error) {
	cmd := exec.Command(xray.GetBinaryPath(), "vlessenc")
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		return nil, err
	}

	lines := strings.Split(out.String(), "\n")

	var auths []map[string]string
	var current map[string]string

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "Authentication:") {
			if current != nil {
				auths = append(auths, current)
			}
			current = map[string]string{
				"label": strings.TrimSpace(strings.TrimPrefix(line, "Authentication:")),
			}
		} else if strings.HasPrefix(line, `"decryption"`) || strings.HasPrefix(line, `"encryption"`) {
			parts := strings.SplitN(line, ":", 2)
			if len(parts) == 2 && current != nil {
				key := strings.Trim(parts[0], `" `)
				val := strings.Trim(parts[1], `" `)
				current[key] = val
			}
		}
	}

	if current != nil {
		auths = append(auths, current)
	}

	return map[string]any{
		"auths": auths,
	}, nil
}

func (s *ServerService) GetNewUUID() (map[string]string, error) {
	newUUID, err := uuid.NewRandom()
	if err != nil {
		return nil, fmt.Errorf("failed to generate UUID: %w", err)
	}

	return map[string]string{
		"uuid": newUUID.String(),
	}, nil
}

func (s *ServerService) GetNewmlkem768() (any, error) {
	return runXrayKeyPairCmd("mlkem768", "seed", "client")
}

type MetricsSummary struct {
	AllocBytes    uint64           `json:"allocBytes"`
	SysBytes      uint64           `json:"sysBytes"`
	HeapAlloc     uint64           `json:"heapAlloc"`
	HeapSys       uint64           `json:"heapSys"`
	HeapObjects   uint64           `json:"heapObjects"`
	Goroutines    uint64           `json:"goroutines"`
	NumGC         uint64           `json:"numGC"`
	StatsTraffic  map[string]int64 `json:"statsTraffic"`
}

type XrayMetrics struct {
	Enabled    bool                   `json:"enabled"`
	Listen     string                 `json:"listen"`
	Tag        string                 `json:"tag"`
	RawMetrics string                 `json:"rawMetrics,omitempty"`
	ParsedData map[string]interface{} `json:"parsedData,omitempty"`
	Summary    *MetricsSummary        `json:"summary,omitempty"`
	Error      string                 `json:"error,omitempty"`
}

func parseUint64Val(v interface{}) (uint64, bool) {
	if v == nil {
		return 0, false
	}
	switch val := v.(type) {
	case float64:
		return uint64(val), true
	case float32:
		return uint64(val), true
	case int:
		return uint64(val), true
	case int64:
		return uint64(val), true
	case uint64:
		return val, true
	case uint:
		return uint64(val), true
	case json.Number:
		if i, err := val.Int64(); err == nil {
			return uint64(i), true
		}
		if f, err := val.Float64(); err == nil {
			return uint64(f), true
		}
	case string:
		clean := strings.TrimSpace(val)
		if i, err := strconv.ParseUint(clean, 10, 64); err == nil {
			return i, true
		}
		if f, err := strconv.ParseFloat(clean, 64); err == nil {
			return uint64(f), true
		}
	}
	return 0, false
}

func extractMetricsSummary(body []byte, parsed map[string]interface{}) *MetricsSummary {
	summary := &MetricsSummary{
		StatsTraffic: make(map[string]int64),
	}

	if parsed != nil {
		for _, gKey := range []string{"goroutines", "goroutine", "num_goroutine", "NumGoroutine", "go_goroutines", "goroutines_count"} {
			if v, ok := parsed[gKey]; ok {
				if n, valid := parseUint64Val(v); valid && n > 0 {
					summary.Goroutines = n
					break
				}
			}
		}

		if ms, ok := parsed["memstats"].(map[string]interface{}); ok {
			if v, ok := ms["Alloc"]; ok {
				if n, valid := parseUint64Val(v); valid {
					summary.AllocBytes = n
				}
			}
			if v, ok := ms["Sys"]; ok {
				if n, valid := parseUint64Val(v); valid {
					summary.SysBytes = n
				}
			}
			if v, ok := ms["HeapAlloc"]; ok {
				if n, valid := parseUint64Val(v); valid {
					summary.HeapAlloc = n
				}
			}
			if v, ok := ms["HeapSys"]; ok {
				if n, valid := parseUint64Val(v); valid {
					summary.HeapSys = n
				}
			}
			if v, ok := ms["HeapObjects"]; ok {
				if n, valid := parseUint64Val(v); valid {
					summary.HeapObjects = n
				}
			}
			if v, ok := ms["NumGC"]; ok {
				if n, valid := parseUint64Val(v); valid {
					summary.NumGC = n
				}
			}
		}

		if statsMap, ok := parsed["stats"].(map[string]interface{}); ok {
			for catName, catVal := range statsMap {
				if tagMap, ok := catVal.(map[string]interface{}); ok {
					for tagName, tagVal := range tagMap {
						if dirMap, ok := tagVal.(map[string]interface{}); ok {
							for dirName, val := range dirMap {
								if n, valid := parseUint64Val(val); valid {
									metricKey := fmt.Sprintf("%s.%s.%s", catName, tagName, dirName)
									summary.StatsTraffic[metricKey] = int64(n)
								}
							}
						} else if n, valid := parseUint64Val(tagVal); valid {
							metricKey := fmt.Sprintf("%s.%s", catName, tagName)
							summary.StatsTraffic[metricKey] = int64(n)
						}
					}
				}
			}
		}

		for k, v := range parsed {
			if strings.HasPrefix(k, "stats.") || strings.HasPrefix(k, "stat.") || strings.HasPrefix(k, "xray.") || strings.HasPrefix(k, "stats_") || strings.HasPrefix(k, "xray_") {
				if n, valid := parseUint64Val(v); valid {
					summary.StatsTraffic[k] = int64(n)
				}
			}
		}
	}

	lines := strings.Split(string(body), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "#") || line == "" {
			continue
		}

		cleanLine := strings.TrimSuffix(line, ",")
		var key string
		var valStr string

		if idx := strings.Index(cleanLine, ":"); idx != -1 && !strings.HasPrefix(cleanLine, "http") {
			key = strings.Trim(cleanLine[:idx], "\" \t")
			valStr = strings.Trim(cleanLine[idx+1:], "\" \t")
		} else {
			parts := strings.Fields(cleanLine)
			if len(parts) >= 2 {
				key = parts[0]
				valStr = parts[1]
			}
		}

		if idx := strings.Index(key, "{"); idx != -1 {
			key = key[:idx]
		}

		valStr = strings.Trim(valStr, "\" \t")
		val, err := strconv.ParseFloat(valStr, 64)
		if err != nil {
			continue
		}
		uVal := uint64(val)

		if key == "go_goroutines" || key == "goroutines" || strings.HasSuffix(key, "_goroutines") {
			if summary.Goroutines == 0 {
				summary.Goroutines = uVal
			}
		}
		if key == "go_memstats_alloc_bytes" || key == "alloc_bytes" || key == "Alloc" {
			if summary.AllocBytes == 0 {
				summary.AllocBytes = uVal
			}
		}
		if key == "go_memstats_sys_bytes" || key == "sys_bytes" || key == "Sys" {
			if summary.SysBytes == 0 {
				summary.SysBytes = uVal
			}
		}
		if key == "go_memstats_heap_alloc_bytes" || key == "heap_alloc_bytes" || key == "HeapAlloc" {
			if summary.HeapAlloc == 0 {
				summary.HeapAlloc = uVal
			}
		}
		if key == "go_memstats_heap_sys_bytes" || key == "heap_sys_bytes" || key == "HeapSys" {
			if summary.HeapSys == 0 {
				summary.HeapSys = uVal
			}
		}
		if key == "go_memstats_heap_objects" || key == "heap_objects" || key == "HeapObjects" {
			if summary.HeapObjects == 0 {
				summary.HeapObjects = uVal
			}
		}
		if key == "go_memstats_gc_sys_bytes" || key == "go_gc_duration_seconds_count" || key == "num_gc" || key == "NumGC" {
			if summary.NumGC == 0 {
				summary.NumGC = uVal
			}
		}

		if strings.HasPrefix(key, "xray_") || strings.HasPrefix(key, "stats_") || strings.HasPrefix(key, "stat_") {
			summary.StatsTraffic[key] = int64(val)
		}
	}

	return summary
}

func (s *ServerService) GetXrayMetrics() (*XrayMetrics, error) {
	metrics := &XrayMetrics{
		Enabled: false,
	}

	xrayConfig, err := s.xrayService.GetXrayConfig()
	if err != nil {
		metrics.Error = "Failed to load Xray config: " + err.Error()
		return metrics, nil
	}

	if len(xrayConfig.Metrics) == 0 {
		metrics.Error = "Metrics service is not configured or disabled in Xray Configs"
		return metrics, nil
	}

	var metricsConf struct {
		Listen string `json:"listen"`
		Tag    string `json:"tag"`
	}
	if err := json.Unmarshal(xrayConfig.Metrics, &metricsConf); err != nil {
		metrics.Error = "Invalid metrics configuration in Xray Configs: " + err.Error()
		return metrics, nil
	}

	metrics.Enabled = true
	metrics.Listen = metricsConf.Listen
	metrics.Tag = metricsConf.Tag

	if metrics.Listen == "" {
		metrics.Listen = "127.0.0.1:11111"
	}

	addr := metrics.Listen
	if strings.HasPrefix(addr, "0.0.0.0:") {
		addr = "127.0.0.1:" + strings.TrimPrefix(addr, "0.0.0.0:")
	} else if strings.HasPrefix(addr, ":") {
		addr = "127.0.0.1" + addr
	}

	client := &http.Client{
		Timeout: 3 * time.Second,
	}

	metricsUrl := "http://" + addr + "/debug/vars"
	resp, err := client.Get(metricsUrl)
	if err != nil || (resp != nil && resp.StatusCode != http.StatusOK) {
		if resp != nil {
			resp.Body.Close()
		}
		metricsUrl = "http://" + addr + "/metrics"
		resp, err = client.Get(metricsUrl)
	}

	if err != nil || (resp != nil && resp.StatusCode != http.StatusOK) {
		statusStr := ""
		if resp != nil {
			statusStr = fmt.Sprintf(" (HTTP %d)", resp.StatusCode)
			resp.Body.Close()
		}
		metrics.Error = fmt.Sprintf("Failed to connect to Xray metrics listener (%s)%s: %v", addr, statusStr, err)
		return metrics, nil
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		metrics.Error = "Failed to read metrics response: " + err.Error()
		return metrics, nil
	}

	metrics.RawMetrics = string(body)
	var parsed map[string]interface{}
	if err := json.Unmarshal(body, &parsed); err == nil {
		metrics.ParsedData = parsed
	}

	metrics.Summary = extractMetricsSummary(body, parsed)

	if metrics.Summary.Goroutines == 0 {
		pprofUrl := "http://" + addr + "/debug/pprof/goroutine?debug=1"
		if pprofResp, err := client.Get(pprofUrl); err == nil && pprofResp != nil {
			if pprofResp.StatusCode == http.StatusOK {
				bodyPprof, _ := io.ReadAll(pprofResp.Body)
				pprofResp.Body.Close()
				pprofStr := string(bodyPprof)
				if idx := strings.Index(pprofStr, "\n"); idx != -1 {
					firstLine := strings.TrimSpace(pprofStr[:idx])
					const prefix = "goroutine profile: total "
					if strings.HasPrefix(firstLine, prefix) {
						countStr := strings.TrimSpace(strings.TrimPrefix(firstLine, prefix))
						if count, err := strconv.ParseUint(countStr, 10, 64); err == nil && count > 0 {
							metrics.Summary.Goroutines = count
						}
					}
				}
			} else {
				pprofResp.Body.Close()
			}
		}
	}
	if metrics.Summary.Goroutines == 0 {
		metrics.Summary.Goroutines = uint64(runtime.NumGoroutine())
	}

	return metrics, nil
}

type SubTemplateTheme struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Author      string `json:"author"`
	RepoURL     string `json:"repoUrl"`
	RawURL      string `json:"rawUrl"`
	PreviewTag  string `json:"previewTag"`
	IsDefault   bool   `json:"isDefault"`
}

type SubTemplateResult struct {
	ActiveTheme string             `json:"activeTheme"`
	IsCustom    bool               `json:"isCustom"`
	Themes      []SubTemplateTheme `json:"themes"`
}

func (s *ServerService) GetSubTemplates() (*SubTemplateResult, error) {
	customUI, _ := s.settingService.GetSubCustomUI()

	themes := []SubTemplateTheme{
		{
			ID:          "vazirmatn-default",
			Name:        "Standard Vazirmatn Dark (Embedded)",
			Description: "Official RTL Iranian dark subscription theme with Vazirmatn typography, usage meters, and QR codes.",
			Author:      "x-ui Team",
			RepoURL:     "https://github.com/AghayeCoder/tx-ui",
			RawURL:      "",
			PreviewTag:  "RTL • Dark • Vazirmatn",
			IsDefault:   true,
		},
	}

	githubThemes, err := fetchThemeHubFromGithub()
	if err == nil && len(githubThemes) > 0 {
		themes = append(themes, githubThemes...)
	} else {
		themes = append(themes, []SubTemplateTheme{
			{
				ID:          "glassmorphism-cyber",
				Name:        "Glassmorphism Cyber Theme",
				Description: "Modern dark glassmorphic subscription UI from TX-ThemeHub repository.",
				Author:      "Incognito-Coder",
				RepoURL:     "https://github.com/Incognito-Coder/TX-ThemeHub/tree/main/themes/glassmorphism",
				RawURL:      "https://raw.githubusercontent.com/Incognito-Coder/TX-ThemeHub/main/themes/glassmorphism/sub.html",
				PreviewTag:  "TX-ThemeHub • Glassmorphism",
				IsDefault:   false,
			},
			{
				ID:          "minimal-dark",
				Name:        "Minimalist Mobile Dark UI",
				Description: "Ultra-lightweight mobile-first subscription template from TX-ThemeHub repository.",
				Author:      "Incognito-Coder",
				RepoURL:     "https://github.com/Incognito-Coder/TX-ThemeHub/tree/main/themes/minimal",
				RawURL:      "https://raw.githubusercontent.com/Incognito-Coder/TX-ThemeHub/main/themes/minimal/sub.html",
				PreviewTag:  "TX-ThemeHub • Minimal",
				IsDefault:   false,
			},
		}...)
	}

	active := "vazirmatn-default"
	if customUI {
		active = "custom-github"
	}

	return &SubTemplateResult{
		ActiveTheme: active,
		IsCustom:    customUI,
		Themes:      themes,
	}, nil
}

func fetchThemeHubFromGithub() ([]SubTemplateTheme, error) {
	apiURL := "https://api.github.com/repos/Incognito-Coder/TX-ThemeHub/contents/themes"
	req, err := http.NewRequest("GET", apiURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "tx-ui-themehub-fetcher/1.0")
	req.Header.Set("Accept", "application/vnd.github.v3+json")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("github api returned status %d", resp.StatusCode)
	}

	type ghItem struct {
		Name        string `json:"name"`
		Path        string `json:"path"`
		Type        string `json:"type"`
		DownloadURL string `json:"download_url"`
		HTMLURL     string `json:"html_url"`
	}

	var items []ghItem
	if err := json.NewDecoder(resp.Body).Decode(&items); err != nil {
		return nil, err
	}

	var themes []SubTemplateTheme
	for _, item := range items {
		if item.Type == "dir" {
			name := item.Name
			cleanTitle := strings.Title(strings.ReplaceAll(name, "-", " "))
			rawUrl := fmt.Sprintf("https://raw.githubusercontent.com/Incognito-Coder/TX-ThemeHub/main/themes/%s/sub.html", name)
			repoUrl := fmt.Sprintf("https://github.com/Incognito-Coder/TX-ThemeHub/tree/main/themes/%s", name)

			themes = append(themes, SubTemplateTheme{
				ID:          "themehub-" + name,
				Name:        cleanTitle + " Theme",
				Description: fmt.Sprintf("Official TX-ThemeHub subscription template (%s).", name),
				Author:      "Incognito-Coder",
				RepoURL:     repoUrl,
				RawURL:      rawUrl,
				PreviewTag:  "TX-ThemeHub • " + cleanTitle,
				IsDefault:   false,
			})
		} else if item.Type == "file" && strings.HasSuffix(item.Name, ".html") {
			name := strings.TrimSuffix(item.Name, ".html")
			cleanTitle := strings.Title(strings.ReplaceAll(name, "-", " "))
			rawUrl := item.DownloadURL
			if rawUrl == "" {
				rawUrl = fmt.Sprintf("https://raw.githubusercontent.com/Incognito-Coder/TX-ThemeHub/main/themes/%s", item.Name)
			}
			themes = append(themes, SubTemplateTheme{
				ID:          "themehub-" + name,
				Name:        cleanTitle + " Theme",
				Description: fmt.Sprintf("TX-ThemeHub subscription template (%s).", item.Name),
				Author:      "Incognito-Coder",
				RepoURL:     item.HTMLURL,
				RawURL:      rawUrl,
				PreviewTag:  "TX-ThemeHub • HTML",
				IsDefault:   false,
			})
		}
	}
	return themes, nil
}

func (s *ServerService) ApplySubTemplateFromGithub(targetURL string) error {
	targetURL = strings.TrimSpace(targetURL)
	if targetURL == "" {
		return common.NewError("Template URL cannot be empty")
	}

	// Normalize GitHub tree or blob links to Raw URLs
	// e.g. https://github.com/Incognito-Coder/TX-ThemeHub/tree/main/themes/dark-cyber
	// -> https://raw.githubusercontent.com/Incognito-Coder/TX-ThemeHub/main/themes/dark-cyber/sub.html
	if strings.Contains(targetURL, "github.com/") {
		if strings.Contains(targetURL, "/tree/") || strings.Contains(targetURL, "/blob/") {
			targetURL = strings.Replace(targetURL, "github.com/", "raw.githubusercontent.com/", 1)
			targetURL = strings.Replace(targetURL, "/tree/", "/", 1)
			targetURL = strings.Replace(targetURL, "/blob/", "/", 1)
		}
		if !strings.HasSuffix(targetURL, ".html") {
			targetURL = strings.TrimSuffix(targetURL, "/") + "/sub.html"
		}
	}

	if !strings.HasPrefix(targetURL, "https://") {
		return common.NewError("Invalid URL protocol. Must start with https://")
	}
	parsedURL, err := url.Parse(targetURL)
	if err != nil {
		return common.NewErrorf("Invalid URL: %v", err)
	}
	host := strings.ToLower(parsedURL.Hostname())
	if host != "github.com" && host != "raw.githubusercontent.com" {
		return common.NewError("Only GitHub template URLs are allowed")
	}

	req, err := http.NewRequest("GET", targetURL, nil)
	if err != nil {
		return common.NewErrorf("Failed to create HTTP request: %v", err)
	}
	req.Header.Set("User-Agent", "tx-ui-sub-template-installer/1.0")

	client := &http.Client{
		Timeout: 15 * time.Second,
		CheckRedirect: func(r *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return fmt.Errorf("too many redirects")
			}
			h := strings.ToLower(r.URL.Hostname())
			if r.URL.Scheme != "https" || (h != "github.com" && h != "raw.githubusercontent.com") {
				return fmt.Errorf("redirect to disallowed host %q", h)
			}
			return nil
		},
	}
	resp, err := client.Do(req)
	if err != nil {
		return common.NewErrorf("Failed to fetch template from GitHub: %v", err)
	}
	defer func() {
		if resp != nil && resp.Body != nil {
			_ = resp.Body.Close()
		}
	}()

	if resp.StatusCode == http.StatusNotFound && strings.HasSuffix(targetURL, "/sub.html") {
		// Fallback to index.html if sub.html returns 404
		altURL := strings.TrimSuffix(targetURL, "/sub.html") + "/index.html"
		reqAlt, _ := http.NewRequest("GET", altURL, nil)
		reqAlt.Header.Set("User-Agent", "tx-ui-sub-template-installer/1.0")
		respAlt, errAlt := client.Do(reqAlt)
		if errAlt == nil {
			if respAlt.StatusCode == http.StatusOK {
				_ = resp.Body.Close()
				resp = respAlt
			} else {
				_ = respAlt.Body.Close()
			}
		}
	}

	if resp.StatusCode != http.StatusOK {
		return common.NewErrorf("GitHub returned HTTP status %d for URL (%s)", resp.StatusCode, targetURL)
	}

	bodyBytes, err := io.ReadAll(io.LimitReader(resp.Body, 4*1024*1024))
	if err != nil {
		return common.NewErrorf("Failed to read template content: %v", err)
	}

	content := string(bodyBytes)
	if len(strings.TrimSpace(content)) < 20 {
		return common.NewError("Downloaded template content is too short or invalid")
	}
	tmpl, parseErr := template.New("sub.html").Parse(content)
	if parseErr != nil {
		return common.NewErrorf("Downloaded template has invalid HTML template syntax: %v", parseErr)
	}
	var testBuf bytes.Buffer
	mockData := map[string]interface{}{
		"result":       []string{"vless://demo@127.0.0.1:443#Demo"},
		"total":        "100.00 GB",
		"expire":       "2026-12-31 23:59:59",
		"upload":       "10.00 GB",
		"download":     "20.00 GB",
		"totalByte":    int64(100 * 1024 * 1024 * 1024),
		"uploadByte":   int64(10 * 1024 * 1024 * 1024),
		"downloadByte": int64(20 * 1024 * 1024 * 1024),
		"sId":          "demo",
		"emails":       []string{"demo@example.com"},
		"subUrl":       "https://example.com/sub/demo",
		"jsonUrl":      "https://example.com/json/demo",
	}
	if execErr := tmpl.Execute(&testBuf, mockData); execErr != nil {
		return common.NewErrorf("Downloaded template failed execution check: %v", execErr)
	}

	targetDirs := []string{
		"sub/html",
		"/etc/x-ui/html",
	}

	written := false
	for _, dir := range targetDirs {
		if err := os.MkdirAll(dir, 0755); err == nil {
			subPath := filepath.Join(dir, "sub.html")
			indexPath := filepath.Join(dir, "index.html")
			_ = os.WriteFile(subPath, bodyBytes, 0644)
			_ = os.WriteFile(indexPath, bodyBytes, 0644)
			written = true
		}
	}

	if !written {
		return common.NewError("Failed to write sub template to filesystem")
	}

	// Update setting subCustomUI to true
	err = s.settingService.SetSubCustomUI(true)
	if err != nil {
		logger.Error("Failed to set subCustomUI setting:", err)
	}

	// Trigger panel restart after 1 second so new template loads immediately
	panelService := PanelService{}
	_ = panelService.RestartPanel(time.Second * 1)

	return nil
}

func (s *ServerService) ResetSubTemplate() error {
	targetDirs := []string{
		"sub/html",
		"/etc/x-ui/html",
	}

	for _, dir := range targetDirs {
		_ = os.Remove(filepath.Join(dir, "sub.html"))
		_ = os.Remove(filepath.Join(dir, "index.html"))
	}

	// Reset subCustomUI setting to false
	err := s.settingService.SetSubCustomUI(false)
	if err != nil {
		logger.Error("Failed to reset subCustomUI setting:", err)
	}

	// Trigger panel restart after 1 second so default template loads immediately
	panelService := PanelService{}
	_ = panelService.RestartPanel(time.Second * 1)

	return nil
}
