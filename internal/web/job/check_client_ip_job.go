package job

import (
	"bufio"
	"encoding/json"
	"errors"
	"io"
	"log"
	"os"
	"os/exec"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"x-ui/internal/database"
	"x-ui/internal/database/model"
	"x-ui/internal/logger"
	"x-ui/xray"

	"gorm.io/gorm"
)

var (
	clientIPRegex        = regexp.MustCompile(`from (?:tcp:|udp:)?\[?([0-9a-fA-F\.:]+)\]?:\d+ accepted`)
	clientEmailRegex     = regexp.MustCompile(`email: (.+)$`)
	limitIPPositiveRegex = regexp.MustCompile(`"limitIp"\s*:\s*[1-9]`)

	cachedF2bInstalled bool
	lastF2bCheck       time.Time
	f2bCheckMutex      sync.RWMutex
)

type CheckClientIpJob struct {
	lastClear          int64
	lastLogPathCheck   int64
	cachedLogAvailable bool
	disAllowedIps      []string
	accessLogOffset    int64
	accessLogFileInfo  os.FileInfo
	accessLogClientIPs map[string]map[string]struct{}
	pendingLogEmails   map[string]struct{}
}

var job *CheckClientIpJob

func NewCheckClientIpJob() *CheckClientIpJob {
	job = new(CheckClientIpJob)
	return job
}

func (j *CheckClientIpJob) Run() {
	nowUnix := time.Now().Unix()
	if j.lastClear == 0 {
		j.lastClear = nowUnix
	}

	shouldClearAccessLog := false
	iplimitActive := j.hasLimitIp()

	var isAccessLogAvailable bool
	if iplimitActive || j.lastLogPathCheck == 0 || nowUnix-j.lastLogPathCheck >= 60 {
		j.cachedLogAvailable = j.checkAccessLogAvailable(iplimitActive)
		j.lastLogPathCheck = nowUnix
	}
	isAccessLogAvailable = j.cachedLogAvailable

	if iplimitActive {
		f2bInstalled := j.checkFail2BanInstalled()
		if f2bInstalled && isAccessLogAvailable {
			shouldClearAccessLog = j.processLogFile()
		} else {
			j.resetAccessLogCache()
			if !f2bInstalled {
				logger.Warning("[LimitIP] Fail2Ban is not installed, Please install Fail2Ban from the x-ui bash menu.")
			}
		}
	} else {
		j.resetAccessLogCache()
	}

	if shouldClearAccessLog || (isAccessLogAvailable && nowUnix-j.lastClear > 3600) {
		j.clearAccessLog()
	}
}

func (j *CheckClientIpJob) clearAccessLog() {
	logAccessP, err := os.OpenFile(xray.GetAccessPersistentLogPath(), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		j.checkError(err)
		return
	}
	defer logAccessP.Close()

	accessLogPath, err := xray.GetAccessLogPath()
	if err != nil {
		j.checkError(err)
		return
	}

	file, err := os.Open(accessLogPath)
	if err != nil {
		j.checkError(err)
		return
	}
	defer file.Close()

	_, err = io.Copy(logAccessP, file)
	if err != nil {
		j.checkError(err)
		return
	}

	err = os.Truncate(accessLogPath, 0)
	if err != nil {
		j.checkError(err)
		return
	}
	j.lastClear = time.Now().Unix()
	j.resetAccessLogCache()
}

func (j *CheckClientIpJob) resetAccessLogCache() {
	j.accessLogOffset = 0
	j.accessLogFileInfo = nil
	j.accessLogClientIPs = make(map[string]map[string]struct{})
	j.pendingLogEmails = make(map[string]struct{})
}

func (j *CheckClientIpJob) hasLimitIp() bool {
	db := database.GetDB()
	var rawSettings []string

	err := db.Model(&model.Inbound{}).Select("settings").Where("enable = ?", true).Pluck("settings", &rawSettings).Error
	if err != nil {
		return false
	}

	for _, raw := range rawSettings {
		if raw == "" || !limitIPPositiveRegex.MatchString(raw) {
			continue
		}

		settings := map[string][]model.Client{}
		if err := json.Unmarshal([]byte(raw), &settings); err != nil {
			continue
		}
		for _, client := range settings["clients"] {
			if client.LimitIP > 0 {
				return true
			}
		}
	}

	return false
}

func (j *CheckClientIpJob) processLogFile() bool {
	accessLogPath, err := xray.GetAccessLogPath()
	if err != nil {
		logger.Warning("client ip job: get access log path:", err)
		return false
	}
	file, err := os.Open(accessLogPath)
	if err != nil {
		logger.Warning("client ip job: open access log:", err)
		return false
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		logger.Warning("client ip job: stat access log:", err)
		return false
	}
	if j.accessLogFileInfo == nil ||
		!os.SameFile(j.accessLogFileInfo, info) ||
		info.Size() < j.accessLogOffset {
		j.resetAccessLogCache()
	}
	if j.accessLogClientIPs == nil {
		j.accessLogClientIPs = make(map[string]map[string]struct{}, 100)
	}
	if j.pendingLogEmails == nil {
		j.pendingLogEmails = make(map[string]struct{})
	}

	j.accessLogOffset, err = processNewAccessLogLines(file, j.accessLogOffset, info.Size(), func(line string) {
		ipMatches := clientIPRegex.FindStringSubmatch(line)
		if len(ipMatches) < 2 {
			return
		}

		ip := ipMatches[1]
		if ip == "127.0.0.1" || ip == "::1" {
			return
		}

		emailMatches := clientEmailRegex.FindStringSubmatch(line)
		if len(emailMatches) < 2 {
			return
		}
		email := emailMatches[1]
		if _, exists := j.accessLogClientIPs[email]; !exists {
			j.accessLogClientIPs[email] = make(map[string]struct{})
		}
		j.accessLogClientIPs[email][ip] = struct{}{}
		j.pendingLogEmails[email] = struct{}{}
	})
	if err != nil {
		logger.Warning("client ip job: read access log:", err)
	}

	j.accessLogFileInfo = info

	shouldCleanLog := false
	for email := range j.pendingLogEmails {
		uniqueIps := j.accessLogClientIPs[email]
		ips := make([]string, 0, len(uniqueIps))
		for ip := range uniqueIps {
			ips = append(ips, ip)
		}
		sort.Strings(ips)

		clientIpsRecord, err := j.getInboundClientIps(email)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				if err := j.addInboundClientIps(email, ips); err != nil {
					logger.Warning("failed to add inbound client IPs:", err)
					continue
				}
				delete(j.pendingLogEmails, email)
				continue
			}
			logger.Warning("failed to get inbound client IPs:", err)
			continue
		}

		shouldClean, success := j.updateInboundClientIps(clientIpsRecord, email, ips)
		shouldCleanLog = shouldClean || shouldCleanLog
		if success {
			delete(j.pendingLogEmails, email)
		}
	}

	return shouldCleanLog
}

func processNewAccessLogLines(file *os.File, offset, size int64, processLine func(string)) (int64, error) {
	if offset > size {
		offset = 0
	}

	reader := bufio.NewReader(io.NewSectionReader(file, offset, size-offset))
	processedOffset := offset
	for {
		line, err := reader.ReadString('\n')
		if len(line) > 0 && line[len(line)-1] == '\n' {
			processedOffset += int64(len(line))
			line = strings.TrimSuffix(strings.TrimSuffix(line, "\n"), "\r")
			processLine(line)
		}
		if err != nil {
			if err == io.EOF {
				return processedOffset, nil
			}
			return processedOffset, err
		}
	}
}

func (j *CheckClientIpJob) checkFail2BanInstalled() bool {
	f2bCheckMutex.RLock()
	if time.Since(lastF2bCheck) < 5*time.Minute {
		installed := cachedF2bInstalled
		f2bCheckMutex.RUnlock()
		return installed
	}
	f2bCheckMutex.RUnlock()

	f2bCheckMutex.Lock()
	defer f2bCheckMutex.Unlock()
	if time.Since(lastF2bCheck) < 5*time.Minute {
		return cachedF2bInstalled
	}

	_, err := exec.LookPath("fail2ban-client")
	cachedF2bInstalled = (err == nil)
	lastF2bCheck = time.Now()
	return cachedF2bInstalled
}

func (j *CheckClientIpJob) checkAccessLogAvailable(iplimitActive bool) bool {
	accessLogPath, err := xray.GetAccessLogPath()
	if err != nil {
		return false
	}

	if accessLogPath == "none" || accessLogPath == "" {
		if iplimitActive {
			logger.Warning("[LimitIP] Access log path is not set, Please configure the access log path in Xray configs.")
		}
		return false
	}

	return true
}

func (j *CheckClientIpJob) checkError(e error) {
	if e != nil {
		logger.Warning("client ip job err:", e)
	}
}

func (j *CheckClientIpJob) contains(s []string, str string) bool {
	for _, v := range s {
		if v == str {
			return true
		}
	}

	return false
}

func (j *CheckClientIpJob) getInboundClientIps(clientEmail string) (*model.InboundClientIps, error) {
	db := database.GetDB()
	InboundClientIps := &model.InboundClientIps{}
	err := db.Model(model.InboundClientIps{}).Where("client_email = ?", clientEmail).First(InboundClientIps).Error
	if err != nil {
		return nil, err
	}
	return InboundClientIps, nil
}

func (j *CheckClientIpJob) addInboundClientIps(clientEmail string, ips []string) error {
	inboundClientIps := &model.InboundClientIps{}
	jsonIps, err := json.Marshal(ips)
	if err != nil {
		return err
	}

	inboundClientIps.ClientEmail = clientEmail
	inboundClientIps.Ips = string(jsonIps)

	db := database.GetDB()
	tx := db.Begin()
	if tx.Error != nil {
		return tx.Error
	}
	if err := tx.Save(inboundClientIps).Error; err != nil {
		tx.Rollback()
		return err
	}
	return tx.Commit().Error
}

func (j *CheckClientIpJob) updateInboundClientIps(inboundClientIps *model.InboundClientIps, clientEmail string, ips []string) (bool, bool) {
	jsonIps, err := json.Marshal(ips)
	if err != nil {
		logger.Error("failed to marshal IPs to JSON:", err)
		return false, false
	}

	inboundClientIps.ClientEmail = clientEmail
	inboundClientIps.Ips = string(jsonIps)

	inbound, err := j.getInboundByEmail(clientEmail)
	if err != nil {
		logger.Errorf("failed to fetch inbound settings for email %s: %s", clientEmail, err)
		return false, false
	}

	if inbound.Settings == "" {
		logger.Debug("wrong data:", inbound)
		return false, true
	}

	settings := map[string][]model.Client{}
	json.Unmarshal([]byte(inbound.Settings), &settings)
	clients := settings["clients"]
	shouldCleanLog := false
	j.disAllowedIps = []string{}

	logIpFile, err := os.OpenFile(xray.GetIPLimitLogPath(), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		logger.Errorf("failed to open IP limit log file: %s", err)
		return false, false
	}
	defer logIpFile.Close()
	ipLogger := log.New(logIpFile, "", log.LstdFlags)

	for _, client := range clients {
		if client.Email == clientEmail {
			limitIp := client.LimitIP

			if limitIp > 0 && inbound.Enable {
				shouldCleanLog = true

				if limitIp < len(ips) {
					j.disAllowedIps = append(j.disAllowedIps, ips[limitIp:]...)
					for i := limitIp; i < len(ips); i++ {
						ipLogger.Printf("[LIMIT_IP] Email = %s || SRC = %s", clientEmail, ips[i])
					}
				}
			}
		}
	}

	sort.Strings(j.disAllowedIps)

	if len(j.disAllowedIps) > 0 {
		logger.Debug("disAllowedIps:", j.disAllowedIps)
	}

	db := database.GetDB()
	err = db.Save(inboundClientIps).Error
	if err != nil {
		logger.Error("failed to save inboundClientIps:", err)
		return false, false
	}

	return shouldCleanLog, true
}

func (j *CheckClientIpJob) getInboundByEmail(clientEmail string) (*model.Inbound, error) {
	db := database.GetDB()
	inbound := &model.Inbound{}

	err := db.Model(&model.Inbound{}).Where("settings LIKE ?", "%"+clientEmail+"%").First(inbound).Error
	if err != nil {
		return nil, err
	}

	return inbound, nil
}
