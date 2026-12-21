package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"runtime"
	"strings"
	"sync"
	"time"

	"x-ui/internal/amneziawg"
	"x-ui/internal/amneziawgnet"
	"x-ui/internal/database"
	"x-ui/internal/database/model"
	"x-ui/internal/logger"
	"x-ui/internal/node"
	"x-ui/internal/util/common"
	"x-ui/internal/util/json_util"
	"x-ui/xray"

	"go.uber.org/atomic"
)

var (
	p                  *xray.Process
	lock               sync.Mutex
	isRestarting       atomic.Bool
	isNeedXrayRestart  atomic.Bool
	isManuallyStopped  atomic.Bool
	result             string
	isRolledBack       atomic.Bool
	lastRollbackReason atomic.String
	lastRollbackTime   atomic.Int64

	sharedTrafficAPIMu   sync.Mutex
	sharedTrafficAPI     *xray.XrayAPI
	sharedTrafficAPIPort int
)

func closeSharedTrafficAPILocked() {
	if sharedTrafficAPI != nil {
		sharedTrafficAPI.Close()
		sharedTrafficAPI = nil
		sharedTrafficAPIPort = 0
	}
}

type XrayService struct {
	inboundService     InboundService
	settingService     SettingService
	xraySettingService XraySettingService
	xrayAPI            xray.XrayAPI
}

func (s *XrayService) IsXrayRunning() bool {
	if isRestarting.Load() {
		return false
	}
	return p != nil && p.IsRunning()
}

func (s *XrayService) IsXrayRestarting() bool {
	return isRestarting.Load()
}

func (s *XrayService) GetXrayErr() error {
	if p == nil {
		return nil
	}
	err := p.GetErr()
	if err == nil {
		return nil
	}
	if runtime.GOOS == "windows" && err.Error() == "exit status 1" {
		// exit status 1 on Windows means that Xray process was killed
		// as we kill process to stop in on Windows, this is not an error
		return nil
	}

	return err
}

func (s *XrayService) GetXrayResult() string {
	if result != "" {
		return result
	}
	if s.IsXrayRunning() {
		return ""
	}
	if p == nil {
		return ""
	}
	result = p.GetResult()
	if runtime.GOOS == "windows" && result == "exit status 1" {
		// exit status 1 on Windows means that Xray process was killed
		// as we kill process to stop in on Windows, this is not an error
		return ""
	}
	return result
}

func (s *XrayService) GetXrayVersion() string {
	if p == nil {
		return "Unknown"
	}
	return p.GetVersion()
}

func RemoveIndex(s []interface{}, index int) []interface{} {
	return append(s[:index], s[index+1:]...)
}

func (s *XrayService) GetXrayConfig() (*xray.Config, error) {
	templateConfig, err := s.settingService.GetXrayConfigTemplate()
	if err != nil {
		return nil, err
	}
	return s.buildXrayConfigForTarget(0, templateConfig, true)
}

// GetXrayConfigForNode builds the Xray configuration JSON and canonical SHA-256 hash
// scoped strictly to inbounds belonging to nodeId.
func (s *XrayService) GetXrayConfigForNode(nodeId int, n *model.Node) (*xray.Config, []byte, string, error) {
	templateConfig := xrayTemplateConfig
	if n != nil {
		if n.XrayConfigTemplate != "" {
			templateConfig = n.XrayConfigTemplate
		} else if n.UsePanelTemplate {
			if panelTpl, err := s.settingService.GetXrayConfigTemplate(); err == nil && panelTpl != "" {
				templateConfig = panelTpl
			}
		}
	}

	cfg, err := s.buildXrayConfigForTarget(nodeId, templateConfig, false)
	if err != nil {
		return nil, nil, "", err
	}
	raw, err := json.Marshal(cfg)
	if err != nil {
		return nil, nil, "", err
	}
	return cfg, raw, node.ConfigHash(raw), nil
}

func (s *XrayService) buildXrayConfigForTarget(nodeId int, templateConfig string, isLocal bool) (*xray.Config, error) {
	xrayConfig := &xray.Config{}
	if err := json.Unmarshal([]byte(templateConfig), xrayConfig); err != nil {
		return nil, err
	}
	var err error
	xrayConfig.OutboundConfigs, err = normalizeLegacyOutbounds(xrayConfig.OutboundConfigs)
	if err != nil {
		return nil, err
	}

	if isLocal {
		if err = s.xraySettingService.ensureLocalLogFile(xrayConfig, false); err != nil {
			return nil, err
		}
		s.inboundService.AddTrafficFromSource(nil, nil, false)
	}

	// Node health polling rebuilds this config regularly. Query only this node's
	// inbounds and avoid preloading ClientStats: BuildInboundConfig loads the
	// traffic rows it needs for each selected inbound itself.
	inboundQuery := database.GetDB().Model(&model.Inbound{}).Order("COALESCE(sort, id) ASC, id ASC")
	if !isLocal {
		inboundQuery = inboundQuery.Where("node_id = ?", nodeId)
	}
	var inbounds []*model.Inbound
	if err := inboundQuery.Find(&inbounds).Error; err != nil {
		return nil, err
	}

	nodeInbounds := make([]*model.Inbound, 0, len(inbounds))
	for _, inbound := range inbounds {
		if !inbound.Enable || inbound.NodeId != nodeId {
			continue
		}
		nodeInbounds = append(nodeInbounds, inbound)
		if inbound.Protocol == model.MTProto || inbound.Protocol == model.AmneziaWG {
			continue
		}
		inboundConfig, err := s.inboundService.BuildInboundConfig(inbound)
		if err != nil {
			logger.Warningf("GetXrayConfig(node=%d): BuildInboundConfig failed for inbound %d: %v", nodeId, inbound.Id, err)
			continue
		}
		if inboundConfig == nil {
			continue
		}
		xrayConfig.InboundConfigs = append(xrayConfig.InboundConfigs, *inboundConfig)
	}

	if isLocal {
		if err := injectAmneziawgnetSocks(xrayConfig, nodeInbounds); err != nil {
			logger.Warningf("GetXrayConfig: injectAmneziawgnetSocks failed: %v", err)
		}
		if err := injectMtprotoEgress(xrayConfig, nodeInbounds); err != nil {
			logger.Warningf("GetXrayConfig: injectMtprotoEgress failed: %v", err)
		}
	}
	if err := transformAmneziaWGOutbounds(xrayConfig); err != nil {
		logger.Warningf("GetXrayConfig: transformAmneziaWGOutbounds failed: %v", err)
	}
	return xrayConfig, nil
}

func injectAmneziawgnetSocks(cfg *xray.Config, inbounds []*model.Inbound) error {
	for _, ib := range inbounds {
		if !ib.Enable || ib.Protocol != model.AmneziaWG {
			continue
		}
		var parsed amneziawg.InboundSettings
		if err := json.Unmarshal([]byte(ib.Settings), &parsed); err != nil {
			logger.Warningf("injectAmneziawgnetSocks: parse settings for inbound %d: %v", ib.Id, err)
			continue
		}
		emails := make([]string, 0, len(parsed.Clients))
		for _, c := range parsed.Clients {
			if c.Enable && c.Email != "" {
				emails = append(emails, c.Email)
			}
		}
		if len(emails) == 0 {
			emails = append(emails, fmt.Sprintf("inbound-%d", ib.Id))
		}
		settingsJSON, err := amneziawgnet.SocksInboundSettings(emails, amneziawgnet.SocksPassword())
		if err != nil {
			return err
		}
		port := amneziawgnet.SOCKSPortForInbound(ib.Id)
		inboundCfg := xray.InboundConfig{
			Listen:   json_util.RawMessage(`"127.0.0.1"`),
			Port:     json_util.RawMessage(fmt.Sprint(port)),
			Protocol: "socks",
			Settings: json_util.RawMessage(settingsJSON),
			Tag:      ib.Tag,
		}
		if ib.Sniffing != "" {
			inboundCfg.Sniffing = json_util.RawMessage(ib.Sniffing)
		}
		cfg.InboundConfigs = append(cfg.InboundConfigs, inboundCfg)
	}
	return nil
}

func injectMtprotoEgress(cfg *xray.Config, inbounds []*model.Inbound) error {
	for _, ib := range inbounds {
		if !ib.Enable || ib.Protocol != model.MTProto {
			continue
		}
		var parsed struct {
			RouteThroughXray bool `json:"routeThroughXray"`
			RouteXrayPort    int  `json:"routeXrayPort"`
		}
		if err := json.Unmarshal([]byte(ib.Settings), &parsed); err != nil {
			continue
		}
		if !parsed.RouteThroughXray {
			continue
		}
		port := parsed.RouteXrayPort
		if port <= 0 {
			port = 64100 + (ib.Id % 500)
		}
		settingsJSON := `{"auth":"noauth","udp":true}`
		inboundCfg := xray.InboundConfig{
			Listen:   json_util.RawMessage(`"127.0.0.1"`),
			Port:     json_util.RawMessage(fmt.Sprint(port)),
			Protocol: "socks",
			Settings: json_util.RawMessage(settingsJSON),
			Tag:      ib.Tag,
		}
		if ib.Sniffing != "" {
			inboundCfg.Sniffing = json_util.RawMessage(ib.Sniffing)
		}
		cfg.InboundConfigs = append(cfg.InboundConfigs, inboundCfg)
	}
	return nil
}

func normalizeLegacyVMessUser(user map[string]interface{}) {
	security, ok := user["security"].(string)
	if !ok {
		return
	}
	switch security {
	case "none", "zero", "plain", "":
		user["security"] = "auto"
	}
}

// NormalizeStreamSettings normalizes finalmask and stream settings for compatibility with Xray-core v26.10.10+
func NormalizeStreamSettings(stream map[string]interface{}) bool {
	if stream == nil {
		return false
	}
	changed := false
	if tlsSettings, ok := stream["tlsSettings"].(map[string]interface{}); ok {
		if _, exists := tlsSettings["echForceQuery"]; exists {
			delete(tlsSettings, "echForceQuery")
			changed = true
		}
		if _, exists := tlsSettings["allowInsecure"]; exists {
			delete(tlsSettings, "allowInsecure")
			changed = true
		}
	}
	if finalmask, ok := stream["finalmask"].(map[string]interface{}); ok {
		for _, maskListKey := range []string{"tcp", "udp"} {
			if masks, ok := finalmask[maskListKey].([]interface{}); ok {
				for _, maskObj := range masks {
					mask, ok := maskObj.(map[string]interface{})
					if !ok {
						continue
					}
					mType, _ := mask["type"].(string)
					if mType == "xdns" {
						settings, ok := mask["settings"].(map[string]interface{})
						if !ok || settings == nil {
							continue
						}
						// Normalize domains: if []interface{} of strings, convert to []map[string]interface{}
						if rawDomains, exists := settings["domains"]; exists {
							if strArr, ok := rawDomains.([]interface{}); ok && len(strArr) > 0 {
								var names []string
								hasNonString := false
								for _, item := range strArr {
									if s, ok := item.(string); ok && s != "" {
										names = append(names, s)
									} else {
										hasNonString = true
									}
								}
								if !hasNonString && len(names) > 0 {
									settings["domains"] = []map[string]interface{}{
										{
											"names":      names,
											"lenLimit":   255,
											"labelLimit": 63,
										},
									}
									changed = true
								}
							}
						}
						// Normalize resolvers: if []interface{} of strings, convert to []map[string]interface{}
						if rawResolvers, exists := settings["resolvers"]; exists {
							if strArr, ok := rawResolvers.([]interface{}); ok && len(strArr) > 0 {
								var addrs []string
								hasNonString := false
								for _, item := range strArr {
									if s, ok := item.(string); ok && s != "" {
										addrs = append(addrs, s)
									} else {
										hasNonString = true
									}
								}
								if !hasNonString && len(addrs) > 0 {
									settings["resolvers"] = []map[string]interface{}{
										{
											"addrs":  addrs,
											"worker": 32,
										},
									}
									changed = true
								}
							}
						}
					}
				}
			}
		}
	}
	if xray.UpgradeXDNSMasks(stream) {
		changed = true
	}
	if xray.SortUDPMasks(stream) {
		changed = true
	}
	if xray.FixUplinkDataPlacement(stream) {
		changed = true
	}
	if xray.DropLegacyXHTTPSessionKeys(stream) {
		changed = true
	}
	return changed
}

func normalizeLegacyOutbounds(raw json_util.RawMessage) (json_util.RawMessage, error) {
	if len(raw) == 0 {
		return raw, nil
	}

	var outbounds []map[string]interface{}
	if err := json.Unmarshal(raw, &outbounds); err != nil {
		return nil, err
	}
	changed := false
	for _, outbound := range outbounds {
		if xray.NormalizeFreedomStrategy(outbound) {
			changed = true
		}
		protocol, _ := outbound["protocol"].(string)
		if protocol == "dns" {
			settings, _ := outbound["settings"].(map[string]interface{})
			if settings != nil {
				nonIPQuery, hasMode := settings["nonIPQuery"]
				blockTypes, hasTypes := settings["blockTypes"]
				if hasMode || hasTypes {
					delete(settings, "nonIPQuery")
					delete(settings, "blockTypes")
					if _, hasRules := settings["rules"]; !hasRules {
						mode, _ := nonIPQuery.(string)
						if mode == "" {
							mode = "reject"
						}
						rules := []interface{}{}
						if types, ok := blockTypes.([]interface{}); ok && len(types) > 0 {
							queryTypes := make([]string, 0, len(types))
							for _, queryType := range types {
								queryTypes = append(queryTypes, fmt.Sprint(queryType))
							}
							rule := map[string]interface{}{"action": "drop", "qType": strings.Join(queryTypes, ",")}
							if mode == "reject" {
								rule["action"] = "return"
								rule["rCode"] = 5
							}
							rules = append(rules, rule)
						}
						rules = append(rules, map[string]interface{}{"action": "hijack", "qType": "1,28"})
						switch mode {
						case "drop":
							rules = append(rules, map[string]interface{}{"action": "drop"})
						case "skip":
							rules = append(rules, map[string]interface{}{"action": "direct"})
						default:
							rules = append(rules, map[string]interface{}{"action": "return", "rCode": 5})
						}
						settings["rules"] = rules
					}
					changed = true
				}
			}
		} else if protocol == "trojan" || protocol == "shadowsocks" || protocol == "socks" || protocol == "http" {
			settings, _ := outbound["settings"].(map[string]interface{})
			if settings != nil {
				if servers, ok := settings["servers"].([]interface{}); ok {
					delete(settings, "servers")
					if len(servers) > 0 {
						server, _ := servers[0].(map[string]interface{})
						users, _ := server["users"].([]interface{})
						if len(users) > 0 {
							if user, ok := users[0].(map[string]interface{}); ok {
								for key, value := range user {
									settings[key] = value
								}
							}
						}
						for key, value := range server {
							if key != "users" {
								settings[key] = value
							}
						}
					}
					changed = true
				}
			}
		} else if protocol == "vless" {
			settings, _ := outbound["settings"].(map[string]interface{})
			if settings != nil {
				if _, flatOutbound := settings["address"]; flatOutbound {
					if encryption, _ := settings["encryption"].(string); encryption == "" {
						settings["encryption"] = "none"
						changed = true
					}
				} else if vnext, _ := settings["vnext"].([]interface{}); vnext != nil {
					for _, destinationValue := range vnext {
						destination, _ := destinationValue.(map[string]interface{})
						users, _ := destination["users"].([]interface{})
						for _, userValue := range users {
							user, _ := userValue.(map[string]interface{})
							if encryption, _ := user["encryption"].(string); encryption == "" {
								user["encryption"] = "none"
								changed = true
							}
						}
					}
				}
			}
		} else if protocol == "vmess" {
			settings, _ := outbound["settings"].(map[string]interface{})
			vnext, _ := settings["vnext"].([]interface{})
			for _, destinationValue := range vnext {
				destination, _ := destinationValue.(map[string]interface{})
				users, _ := destination["users"].([]interface{})
				for _, userValue := range users {
					user, _ := userValue.(map[string]interface{})
					before, _ := user["security"].(string)
					normalizeLegacyVMessUser(user)
					after, _ := user["security"].(string)
					changed = changed || before != after
				}
			}
		} else if protocol == "wireguard" {
			settings, ok := outbound["settings"].(map[string]interface{})
			if ok {
				if _, hasDS := settings["domainStrategy"]; hasDS {
					delete(settings, "domainStrategy")
					changed = true
				}
			}
		} else if xray.NormalizeFreedomLegacyMasks(outbound) {
			changed = true
		}
		if streamSettings, ok := outbound["streamSettings"].(map[string]interface{}); ok {
			if NormalizeStreamSettings(streamSettings) {
				changed = true
			}
		}
	}
	if !changed {
		return raw, nil
	}

	result, err := json.Marshal(outbounds)
	if err != nil {
		return nil, err
	}
	return json_util.RawMessage(result), nil
}

func (s *XrayService) GetXrayTraffic() ([]*xray.Traffic, []*xray.ClientTraffic, error) {
	if isRestarting.Load() || !s.IsXrayRunning() {
		return nil, nil, errors.New("xray is not running")
	}
	if p == nil {
		return nil, nil, errors.New("xray process is nil")
	}
	apiPort := p.GetAPIPort()
	if apiPort <= 0 {
		return nil, nil, errors.New("invalid xray api port")
	}

	sharedTrafficAPIMu.Lock()
	defer sharedTrafficAPIMu.Unlock()

	if sharedTrafficAPI == nil || sharedTrafficAPIPort != apiPort {
		closeSharedTrafficAPILocked()
		api := &xray.XrayAPI{}
		if err := api.Init(apiPort); err != nil {
			return nil, nil, err
		}
		sharedTrafficAPI = api
		sharedTrafficAPIPort = apiPort
	}

	traffic, clientTraffic, err := sharedTrafficAPI.GetTraffic(true)
	if err != nil {
		// Reconnect once if pooled gRPC stream went stale after an Xray reload.
		closeSharedTrafficAPILocked()
		api := &xray.XrayAPI{}
		if initErr := api.Init(apiPort); initErr != nil {
			return nil, nil, err
		}
		sharedTrafficAPI = api
		sharedTrafficAPIPort = apiPort
		traffic, clientTraffic, err = sharedTrafficAPI.GetTraffic(true)
		if err != nil {
			closeSharedTrafficAPILocked()
			return nil, nil, err
		}
	}
	return traffic, clientTraffic, nil
}

func (s *XrayService) ClearOnlineClients() {
	clearOnlineActivity()
	if p != nil {
		p.SetOnlineClients(nil)
	}
}

func (s *XrayService) RestartXray(isForce bool) error {
	lock.Lock()
	defer lock.Unlock()
	isRestarting.Store(true)
	defer isRestarting.Store(false)

	logger.Debug("restart xray, force:", isForce)
	isManuallyStopped.Store(false)

	xrayConfig, err := s.GetXrayConfig()
	if err != nil {
		return err
	}

	if p != nil && p.IsRunning() {
		if !isForce && p.GetConfig() != nil && p.GetConfig().Equals(xrayConfig) && !isNeedXrayRestart.Load() {
			logger.Debug("It does not need to restart Xray")
			return nil
		}
		s.ClearOnlineClients()
		p.Stop()
	} else {
		s.ClearOnlineClients()
	}

	p = xray.NewProcess(xrayConfig)
	result = ""
	err = p.Start()
	if err != nil {
		logger.Errorf("Failed to start Xray with new config: %v", err)
		if xray.HasLastWorkingConfig() {
			logger.Warning("Core exited with error in config.json. Automatically rolling back to last working state of config.json...")
			s.recordRollback(err.Error())

			// Restore template in DB if available
			if lastTpl, tplErr := s.settingService.GetLastWorkingXrayConfigTemplate(); tplErr == nil && lastTpl != "" {
				_ = s.settingService.SetXrayConfigTemplate(lastTpl)
			}

			// Rollback config.json on disk
			_ = xray.RollbackToLastWorkingConfig()

			// Start from the restored last working config file
			lastWorkingProcess := xray.NewProcessFromConfigFile(xray.GetConfigPath())
			if startErr := lastWorkingProcess.Start(); startErr == nil {
				p = lastWorkingProcess
				isNeedXrayRestart.Store(false)
				isManuallyStopped.Store(false)
				logger.Info("Successfully rolled back to last working state of config.json and restarted Xray")
				return common.NewErrorf("Xray core exited with error in config.json (%v); automatically rolled back to last working state", err)
			} else {
				logger.Errorf("Failed to start Xray even with last working config: %v", startErr)
			}
		}
		return err
	}

	// Success! If this config ran and was verified, record working template
	s.clearRollback()
	if currentTpl, tplErr := s.settingService.GetXrayConfigTemplate(); tplErr == nil && currentTpl != "" {
		_ = s.settingService.SetLastWorkingXrayConfigTemplate(currentTpl)
	}
	isNeedXrayRestart.Store(false)

	return nil
}

func (s *XrayService) RollbackToLastWorkingConfig() error {
	lock.Lock()
	defer lock.Unlock()
	isRestarting.Store(true)
	defer isRestarting.Store(false)

	if !xray.HasLastWorkingConfig() {
		return errors.New("no last working config.json backup exists")
	}
	s.ClearOnlineClients()

	if p != nil && p.IsRunning() {
		p.Stop()
	}

	if err := xray.RollbackToLastWorkingConfig(); err != nil {
		return err
	}

	if lastTpl, err := s.settingService.GetLastWorkingXrayConfigTemplate(); err == nil && lastTpl != "" {
		_ = s.settingService.SetXrayConfigTemplate(lastTpl)
	}

	lastWorkingProcess := xray.NewProcessFromConfigFile(xray.GetConfigPath())
	result = ""
	if err := lastWorkingProcess.Start(); err != nil {
		return common.NewErrorf("failed to start Xray with restored config: %v", err)
	}
	p = lastWorkingProcess
	isNeedXrayRestart.Store(false)
	isManuallyStopped.Store(false)
	s.clearRollback()
	logger.Info("Successfully manually rolled back to last working state of config.json")
	return nil
}

func (s *XrayService) HasLastWorkingConfig() bool {
	return xray.HasLastWorkingConfig()
}

func (s *XrayService) IsRolledBack() bool {
	return isRolledBack.Load()
}

func (s *XrayService) GetLastRollbackReason() string {
	return lastRollbackReason.Load()
}

func (s *XrayService) GetRollbackStatus() map[string]interface{} {
	return map[string]interface{}{
		"hasLastWorkingConfig": xray.HasLastWorkingConfig(),
		"isRolledBack":         isRolledBack.Load(),
		"lastRollbackReason":   lastRollbackReason.Load(),
		"lastRollbackTime":     lastRollbackTime.Load(),
	}
}

func (s *XrayService) recordRollback(reason string) {
	isRolledBack.Store(true)
	lastRollbackReason.Store(reason)
	lastRollbackTime.Store(time.Now().Unix())
}

func (s *XrayService) clearRollback() {
	isRolledBack.Store(false)
	lastRollbackReason.Store("")
	lastRollbackTime.Store(0)
}

func (s *XrayService) StopXray() error {
	lock.Lock()
	defer lock.Unlock()
	isManuallyStopped.Store(true)
	sharedTrafficAPIMu.Lock()
	closeSharedTrafficAPILocked()
	sharedTrafficAPIMu.Unlock()
	logger.Debug("Attempting to stop Xray...")
	s.ClearOnlineClients()
	if p != nil && p.IsRunning() {
		return p.Stop()
	}
	return errors.New("xray is not running")
}

func (s *XrayService) SetToNeedRestart() {
	isNeedXrayRestart.Store(true)
}

func (s *XrayService) IsNeedRestartAndSetFalse() bool {
	return isNeedXrayRestart.CompareAndSwap(true, false)
}

func (s *XrayService) DidXrayCrash() bool {
	if isRestarting.Load() {
		return false
	}
	return !s.IsXrayRunning() && !isManuallyStopped.Load()
}
