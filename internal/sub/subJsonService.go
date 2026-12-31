package sub

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"

	"x-ui/internal/database/model"
	"x-ui/internal/logger"
	"x-ui/internal/util/json_util"
	"x-ui/internal/util/random"
	"x-ui/internal/util/wireguard"
	"x-ui/internal/web/service"
	"x-ui/xray"
)

//go:embed default.json
var defaultJson string

type SubJsonService struct {
	configJson       map[string]interface{}
	defaultOutbounds []json_util.RawMessage
	fragmentOrNoises bool
	mux              string

	inboundService service.InboundService
	SubService     *SubService
}

func NewSubJsonService(fragment string, noises string, mux string, rules string, subService *SubService) *SubJsonService {
	if subService == nil {
		subService = NewSubService(false, "-ieo")
	}
	var configJson map[string]interface{}
	var defaultOutbounds []json_util.RawMessage
	json.Unmarshal([]byte(defaultJson), &configJson)
	if outboundSlices, ok := configJson["outbounds"].([]interface{}); ok {
		for _, defaultOutbound := range outboundSlices {
			jsonBytes, _ := json.Marshal(defaultOutbound)
			defaultOutbounds = append(defaultOutbounds, jsonBytes)
		}
	}

	fragmentOrNoises := false
	if fragment != "" || noises != "" {
		fragmentOrNoises = true
		defaultOutboundsSettings := map[string]interface{}{
			"redirect": "",
		}

		if fragment != "" {
			var fragVal interface{}
			if err := json.Unmarshal([]byte(fragment), &fragVal); err == nil {
				defaultOutboundsSettings["fragment"] = fragVal
			} else {
				defaultOutboundsSettings["fragment"] = json_util.RawMessage(fragment)
			}
		}

		if noises != "" {
			var noiseVal interface{}
			if err := json.Unmarshal([]byte(noises), &noiseVal); err == nil {
				defaultOutboundsSettings["noises"] = noiseVal
			} else {
				defaultOutboundsSettings["noises"] = json_util.RawMessage(noises)
			}
		}

		defaultDirectOutbound := map[string]interface{}{
			"protocol": "freedom",
			"settings": defaultOutboundsSettings,
			"streamSettings": map[string]interface{}{
				"sockopt": map[string]interface{}{
					"domainStrategy": "UseIP",
				},
			},
			"tag": "direct_out",
		}
		xray.NormalizeFreedomLegacyMasks(defaultDirectOutbound)
		jsonBytes, _ := json.MarshalIndent(defaultDirectOutbound, "", "  ")
		defaultOutbounds = append(defaultOutbounds, jsonBytes)
	}

	if rules != "" {
		var newRules []interface{}
		routing, _ := configJson["routing"].(map[string]interface{})
		defaultRules, _ := routing["rules"].([]interface{})
		json.Unmarshal([]byte(rules), &newRules)
		defaultRules = append(newRules, defaultRules...)
		routing["rules"] = defaultRules
		configJson["routing"] = routing
	}

	return &SubJsonService{
		configJson:       configJson,
		defaultOutbounds: defaultOutbounds,
		fragmentOrNoises: fragmentOrNoises,
		mux:              mux,
		SubService:       subService,
	}
}

func (s *SubJsonService) GetJson(subId string, host string) (string, string, error) {
	inbounds, err := s.SubService.getInboundsBySubId(subId)
	if err != nil || len(inbounds) == 0 {
		return "", "", err
	}

	var header string
	var traffic xray.ClientTraffic
	var clientTraffics []xray.ClientTraffic
	var configArray []json_util.RawMessage

	nodeHosts := s.SubService.getNodeHostMap()
	clientsByInbound := make([][]model.Client, len(inbounds))
	for i, inbound := range inbounds {
		clients, err := s.SubService.getClients(inbound)
		if err != nil {
			logger.Error("SubJsonService - GetClients: Unable to get clients from inbound")
		}
		clientsByInbound[i] = clients
	}
	clientTrafficByInboundEmail := s.SubService.loadSubscriptionClientTraffics(inbounds, clientsByInbound, subId)
	for inboundIndex, inbound := range inbounds {
		inbound.ClientStats = inbound.ClientStats[:0]
		for _, client := range clientsByInbound[inboundIndex] {
			if client.SubID == subId {
				if traffic, ok := clientTrafficByInboundEmail[inboundClientTrafficKey{inboundID: inbound.Id, email: client.Email}]; ok {
					inbound.ClientStats = append(inbound.ClientStats, traffic)
				}
			}
		}
	}

	// Prepare Inbounds
	for inboundIndex, inbound := range inbounds {
		clients := clientsByInbound[inboundIndex]
		if len(clients) == 0 {
			continue
		}
		if len(inbound.Listen) > 0 && inbound.Listen[0] == '@' {
			listen, port, streamSettings, err := s.SubService.getFallbackMaster(inbound.Listen, inbound.StreamSettings)
			if err == nil {
				inbound.Listen = listen
				inbound.Port = port
				inbound.StreamSettings = streamSettings
			}
		}

		effectiveHost := s.SubService.resolveInboundAddress(inbound, host, nodeHosts)
		for _, client := range clients {
			if client.SubID == subId {
				clientTraffics = append(clientTraffics, s.SubService.getClientTraffics(clientTrafficByInboundEmail, inbound.Id, client.Email))
				newConfigs := s.getConfig(inbound, client, effectiveHost)
				configArray = append(configArray, newConfigs...)
			}
		}
	}

	if len(configArray) == 0 {
		return "", "", nil
	}

	// Prepare statistics
	traffic = s.SubService.prepareSubscriptionTraffic(subId, clientTraffics)

	// Combile outbounds
	var finalJson []byte
	if len(configArray) == 1 {
		finalJson, _ = json.MarshalIndent(configArray[0], "", "  ")
	} else {
		finalJson, _ = json.MarshalIndent(configArray, "", "  ")
	}

	header = fmt.Sprintf("upload=%d; download=%d; total=%d; expire=%d", traffic.Up, traffic.Down, traffic.Total, traffic.ExpiryTime/1000)
	return string(finalJson), header, nil
}

func (s *SubJsonService) getConfig(inbound *model.Inbound, client model.Client, host string) []json_util.RawMessage {
	localJson := &SubJsonService{
		configJson:       s.configJson,
		defaultOutbounds: s.defaultOutbounds,
		fragmentOrNoises: s.fragmentOrNoises,
		mux:              s.mux,
	}
	if s.SubService != nil {
		localSub := s.SubService.cloneWith(s.SubService.remarkModel, s.SubService.datepicker)
		localSub.address = host
		localJson.SubService = localSub
	}

	var newJsonArray []json_util.RawMessage
	stream := localJson.streamData(inbound.StreamSettings)

	externalProxies, ok := stream["externalProxy"].([]interface{})
	if !ok || len(externalProxies) == 0 {
		externalProxies = []interface{}{
			map[string]interface{}{
				"forceTls": "same",
				"dest":     host,
				"port":     float64(inbound.Port),
				"remark":   "",
			},
		}
	}

	delete(stream, "externalProxy")

	for _, ep := range externalProxies {
		extPrxy, ok := ep.(map[string]interface{})
		if !ok {
			continue
		}
		inboundCopy := *inbound
		if dest, ok := extPrxy["dest"].(string); ok && strings.TrimSpace(dest) != "" {
			inboundCopy.Listen = strings.TrimSpace(dest)
		} else if inboundCopy.Listen == "" || inboundCopy.Listen == "0.0.0.0" || inboundCopy.Listen == "::" {
			inboundCopy.Listen = host
		}
		if port, ok := extPrxy["port"].(float64); ok && port > 0 {
			inboundCopy.Port = int(port)
		} else if portInt, ok := extPrxy["port"].(int); ok && portInt > 0 {
			inboundCopy.Port = portInt
		}
		newStream := make(map[string]interface{}, len(stream))
		for k, v := range stream {
			newStream[k] = v
		}
		if fm, ok := newStream["finalmask"].(map[string]any); ok && len(fm) > 0 {
			if raw, err := json.Marshal(fm); err == nil {
				var clonedFM map[string]any
				if json.Unmarshal(raw, &clonedFM) == nil {
					newStream["finalmask"] = clonedFM
					xray.MoveUDPHopToMask(newStream)
					xray.StripFilterMasks(newStream)
				}
			}
		}
		if xd, ok := newStream["xdriveSettings"].(map[string]any); ok && len(xd) > 0 {
			if raw, err := json.Marshal(xd); err == nil {
				var clonedXD map[string]any
				if json.Unmarshal(raw, &clonedXD) == nil {
					newStream["xdriveSettings"] = clonedXD
					xray.NormalizeXDriveLegacy(newStream)
				}
			}
		}
		forceTls, _ := extPrxy["forceTls"].(string)
		switch forceTls {
		case "tls":
			newStream["security"] = "tls"
			if epTls, ok := extPrxy["tlsSettings"].(map[string]interface{}); ok && epTls != nil {
				newStream["tlsSettings"] = localJson.tlsData(epTls)
			} else if _, ok := newStream["tlsSettings"]; !ok {
				newStream["tlsSettings"] = map[string]interface{}{}
			}
		case "none":
			if newStream["security"] != "none" {
				newStream["security"] = "none"
				delete(newStream, "tlsSettings")
			}
		}
		streamSettings, _ := json.MarshalIndent(newStream, "", "  ")

		var newOutbounds []json_util.RawMessage

		switch inboundCopy.Protocol {
		case "vmess":
			newOutbounds = append(newOutbounds, localJson.genVnext(&inboundCopy, streamSettings, newStream, client, ""))
		case "vless":
			var vlessSettings model.VLESSSettings
			_ = json.Unmarshal([]byte(inboundCopy.Settings), &vlessSettings)

			enc := vlessSettings.Encryption
			if (enc == "" || enc == "none") && vlessSettings.Decryption != "" && vlessSettings.Decryption != "none" {
				enc = vlessSettings.Decryption
			}

			newOutbounds = append(newOutbounds,
				localJson.genVnext(&inboundCopy, streamSettings, newStream, client, enc))
		case "trojan", "shadowsocks":
			newOutbounds = append(newOutbounds, localJson.genServer(&inboundCopy, streamSettings, client))
		case "hysteria":
			newOutbounds = append(newOutbounds, localJson.genHy(&inboundCopy, newStream, client))
		case "wireguard":
			newOutbounds = append(newOutbounds, localJson.genWireguard(&inboundCopy, client))
		case "masque":
			newOutbounds = append(newOutbounds, localJson.genMasque(&inboundCopy, newStream, client))
		case "amneziawg", "mtproto":
			continue
		}

		newOutbounds = append(newOutbounds, localJson.defaultOutbounds...)
		newConfigJson := make(map[string]interface{})
		for key, value := range localJson.configJson {
			newConfigJson[key] = value
		}
		newConfigJson["outbounds"] = newOutbounds
		remark, _ := extPrxy["remark"].(string)
		newConfigJson["remarks"] = localJson.SubService.genRemark(inbound, client.Email, remark)

		newConfig, _ := json.MarshalIndent(newConfigJson, "", "  ")
		newJsonArray = append(newJsonArray, newConfig)
	}

	return newJsonArray
}

func (s *SubJsonService) genMasque(inbound *model.Inbound, newStream map[string]any, client model.Client) json_util.RawMessage {
	outbound := Outbound{}

	outbound.Protocol = "masque"
	outbound.Tag = "proxy"

	address := inbound.Listen
	if address == "" || address == "0.0.0.0" {
		address = s.SubService.address
	}

	outbound.Settings = OutboundSettings{
		Address: address,
		Port:    inbound.Port,
	}

	var stream map[string]any
	json.Unmarshal([]byte(inbound.StreamSettings), &stream)

	clientPass := client.Password
	if clientPass == "" {
		clientPass = client.Pass
	}
	if clientPass == "" {
		clientPass = client.ID
	}

	outMasqueStream := map[string]any{}
	if stream != nil {
		if masqueStream, ok := stream["masqueSettings"].(map[string]any); ok {
			for k, v := range masqueStream {
				outMasqueStream[k] = v
			}
		}
		if _, exists := newStream["finalmask"]; !exists {
			if finalmask, ok := stream["finalmask"].(map[string]any); ok {
				if raw, err := json.Marshal(finalmask); err == nil {
					var clonedFM map[string]any
					if json.Unmarshal(raw, &clonedFM) == nil {
						newStream["finalmask"] = clonedFM
					}
				}
			}
		}
		xray.MoveUDPHopToMask(newStream)
		xray.StripFilterMasks(newStream)
	}

	if clientPass == "" {
		if p, ok := outMasqueStream["pass"].(string); ok && p != "" {
			clientPass = p
		}
	}

	outMasqueStream["user"] = client.Email
	outMasqueStream["pass"] = clientPass
	newStream["masqueSettings"] = outMasqueStream

	newStream["network"] = "masque"
	sec, _ := newStream["security"].(string)
	if sec == "" || sec == "none" {
		newStream["security"] = "tls"
	}
	if _, ok := newStream["tlsSettings"]; !ok {
		newStream["tlsSettings"] = map[string]any{}
	}
	if tls, ok := newStream["tlsSettings"].(map[string]any); ok {
		if alpns, ok := tls["alpn"].([]interface{}); !ok || len(alpns) == 0 {
			tls["alpn"] = []string{"h3"}
		}
		if sn, ok := tls["serverName"].(string); !ok || sn == "" {
			if h, ok := outMasqueStream["host"].(string); ok && h != "" {
				tls["serverName"] = h
			}
		}
	}

	outbound.StreamSettings, _ = json.MarshalIndent(newStream, "", "  ")

	result, _ := json.MarshalIndent(outbound, "", "  ")
	return result
}

func (s *SubJsonService) genHy(inbound *model.Inbound, newStream map[string]any, client model.Client) json_util.RawMessage {
	outbound := Outbound{}

	outbound.Protocol = string(inbound.Protocol)
	outbound.Tag = "proxy"

	var settings, stream map[string]any
	json.Unmarshal([]byte(inbound.Settings), &settings)
	var version float64
	if settings != nil {
		version, _ = settings["version"].(float64)
	}
	outbound.Settings = OutboundSettings{
		Version: int(version),
		Address: inbound.Listen,
		Port:    inbound.Port,
	}

	json.Unmarshal([]byte(inbound.StreamSettings), &stream)
	auth := client.Auth
	outHyStream := map[string]any{
		"version": int(version),
	}
	if stream != nil {
		if hyStream, ok := stream["hysteriaSettings"].(map[string]any); ok {
			if auth == "" {
				if a, ok := hyStream["auth"].(string); ok {
					auth = a
				}
			}
			if udpIdleTimeout, ok := hyStream["udpIdleTimeout"].(float64); ok {
				outHyStream["udpIdleTimeout"] = int(udpIdleTimeout)
			}
			if _, exists := newStream["finalmask"]; !exists {
				if finalmask, ok := hyStream["finalmask"].(map[string]any); ok {
					if raw, err := json.Marshal(finalmask); err == nil {
						var clonedFM map[string]any
						if json.Unmarshal(raw, &clonedFM) == nil {
							newStream["finalmask"] = clonedFM
						}
					}
				}
			}
		}
		if _, exists := newStream["finalmask"]; !exists {
			if finalmask, ok := stream["finalmask"].(map[string]any); ok {
				if raw, err := json.Marshal(finalmask); err == nil {
					var clonedFM map[string]any
					if json.Unmarshal(raw, &clonedFM) == nil {
						newStream["finalmask"] = clonedFM
					}
				}
			}
		}
		xray.MoveUDPHopToMask(newStream)
		xray.StripFilterMasks(newStream)
	}
	outHyStream["auth"] = auth
	newStream["hysteriaSettings"] = outHyStream

	newStream["network"] = "hysteria"
	newStream["security"] = "tls"

	outbound.StreamSettings, _ = json.MarshalIndent(newStream, "", "  ")

	result, _ := json.MarshalIndent(outbound, "", "  ")
	return result
}

func (s *SubJsonService) streamData(stream string) map[string]interface{} {
	var streamSettings map[string]interface{}
	json.Unmarshal([]byte(stream), &streamSettings)
	security, _ := streamSettings["security"].(string)
	if security == "tls" {
		if tlsMap, ok := streamSettings["tlsSettings"].(map[string]interface{}); ok {
			streamSettings["tlsSettings"] = s.tlsData(tlsMap)
		}
	} else if security == "reality" {
		if realityMap, ok := streamSettings["realitySettings"].(map[string]interface{}); ok {
			streamSettings["realitySettings"] = s.realityData(realityMap)
		}
	}
	delete(streamSettings, "sockopt")
	xray.StripFilterMasks(streamSettings)

	if s.fragmentOrNoises {
		streamSettings["sockopt"] = json_util.RawMessage(`{"dialerProxy": "direct_out", "tcpKeepAliveIdle": 100}`)
	}

	// remove proxy protocol
	network, _ := streamSettings["network"].(string)
	switch network {
	case "tcp":
		streamSettings["tcpSettings"] = s.removeAcceptProxy(streamSettings["tcpSettings"])
	case "ws":
		streamSettings["wsSettings"] = s.removeAcceptProxy(streamSettings["wsSettings"])
	case "httpupgrade":
		streamSettings["httpupgradeSettings"] = s.removeAcceptProxy(streamSettings["httpupgradeSettings"])
	case "xhttp", "splithttp":
		if xh := s.removeAcceptProxy(streamSettings["xhttpSettings"]); xh != nil {
			streamSettings["xhttpSettings"] = xh
		}
		if sh := s.removeAcceptProxy(streamSettings["splithttpSettings"]); sh != nil {
			streamSettings["splithttpSettings"] = sh
		}
	}
	return streamSettings
}

func (s *SubJsonService) removeAcceptProxy(setting interface{}) map[string]interface{} {
	netSettings, ok := setting.(map[string]interface{})
	if ok {
		delete(netSettings, "acceptProxyProtocol")
	}
	return netSettings
}

func (s *SubJsonService) tlsData(tData map[string]interface{}) map[string]interface{} {
	tlsData := make(map[string]interface{}, 1)
	if tData == nil {
		return tlsData
	}
	tlsClientSettings, _ := tData["settings"].(map[string]interface{})

	tlsData["serverName"] = tData["serverName"]
	tlsData["alpn"] = tData["alpn"]
	if fingerprint, ok := tlsClientSettings["fingerprint"].(string); ok && fingerprint != "" {
		tlsData["fingerprint"] = fingerprint
	} else if fingerprint, ok := tData["fingerprint"].(string); ok && fingerprint != "" {
		tlsData["fingerprint"] = fingerprint
	}
	// allowInsecure is a share-link hint only; Xray-core refuses it in config
	// JSON, which checks self-signed servers with pinned cert settings instead.
	if minVersion, ok := tData["minVersion"].(string); ok && minVersion != "" {
		tlsData["minVersion"] = minVersion
	}
	if maxVersion, ok := tData["maxVersion"].(string); ok && maxVersion != "" {
		tlsData["maxVersion"] = maxVersion
	}
	if cipherSuites, ok := tData["cipherSuites"].(string); ok && cipherSuites != "" {
		tlsData["cipherSuites"] = cipherSuites
	}
	if useSystemCA, ok := tData["useSystemCA"].(bool); ok {
		tlsData["useSystemCA"] = useSystemCA
	}
	if echConfigList, ok := tlsClientSettings["echConfigList"].(string); ok && strings.TrimSpace(echConfigList) != "" {
		tlsData["echConfigList"] = strings.TrimSpace(echConfigList)
	} else if echConfigList, ok := tData["echConfigList"].(string); ok && strings.TrimSpace(echConfigList) != "" {
		tlsData["echConfigList"] = strings.TrimSpace(echConfigList)
	}
	return tlsData
}

func (s *SubJsonService) realityData(rData map[string]interface{}) map[string]interface{} {
	rltyData := make(map[string]interface{}, 1)
	if rData == nil {
		return rltyData
	}
	rltyClientSettings, _ := rData["settings"].(map[string]interface{})

	rltyData["show"] = false
	if rltyClientSettings != nil {
		rltyData["publicKey"] = rltyClientSettings["publicKey"]
		rltyData["fingerprint"] = rltyClientSettings["fingerprint"]
		rltyData["mldsa65Verify"] = rltyClientSettings["mldsa65Verify"]
	}

	// Set spiderX (custom or random)
	if spx, ok := rltyClientSettings["spiderX"].(string); ok && spx != "" {
		rltyData["spiderX"] = spx
	} else {
		rltyData["spiderX"] = "/" + random.Seq(15)
	}
	if shortIds, ok := rData["shortIds"].([]interface{}); ok && len(shortIds) > 0 {
		idx := random.Num(len(shortIds))
		if str, ok := shortIds[idx].(string); ok {
			rltyData["shortId"] = str
		} else {
			rltyData["shortId"] = fmt.Sprint(shortIds[idx])
		}
	} else {
		rltyData["shortId"] = ""
	}
	if serverNames, ok := rData["serverNames"].([]interface{}); ok && len(serverNames) > 0 {
		idx := random.Num(len(serverNames))
		if str, ok := serverNames[idx].(string); ok {
			rltyData["serverName"] = str
		} else {
			rltyData["serverName"] = fmt.Sprint(serverNames[idx])
		}
	} else {
		rltyData["serverName"] = ""
	}

	return rltyData
}

func (s *SubJsonService) genVnext(inbound *model.Inbound, streamSettings json_util.RawMessage, streamMap map[string]any, client model.Client, encryption string) json_util.RawMessage {
	outbound := Outbound{
		Protocol:       string(inbound.Protocol),
		Tag:            "proxy",
		StreamSettings: streamSettings,
		Settings: OutboundSettings{
			Address: inbound.Listen,
			Port:    inbound.Port,
			Level:   8,
			ID:      client.ID,
		},
	}

	if inbound.Protocol == model.VMESS {
		outbound.Settings.Security = client.Security
	}
	if inbound.Protocol == model.VLESS {
		outbound.Settings.Flow = client.Flow
		if encryption == "" {
			encryption = "none"
		}
		outbound.Settings.Encryption = encryption
	}
	if s.mux != "" && (inbound.Protocol == model.VMESS || (inbound.Protocol == model.VLESS && client.Flow == "")) {
		if network, _ := streamMap["network"].(string); network != "xhttp" && network != "splithttp" {
			outbound.Settings.Multiplex = parseSubJsonMultiplex(s.mux, network)
		}
	}

	result, _ := json.MarshalIndent(outbound, "", "  ")
	return result
}

func parseSubJsonMultiplex(muxJSON string, network string) *MultiplexSetting {
	if strings.TrimSpace(muxJSON) == "" {
		return nil
	}
	var raw map[string]any
	if json.Unmarshal([]byte(muxJSON), &raw) != nil || len(raw) == 0 {
		return nil
	}
	if enabled, hasEnabled := raw["enabled"].(bool); hasEnabled && !enabled {
		return nil
	}

	int32Field := func(keys ...string) int32 {
		for _, k := range keys {
			switch v := raw[k].(type) {
			case float64:
				if v < 0 {
					return 0
				}
				return int32(v)
			case int:
				if v < 0 {
					return 0
				}
				return int32(v)
			}
		}
		return 0
	}

	maxInner := int32Field("maxInnerConns", "concurrency")
	xudpMaxInner := int32Field("xudpMaxInnerConns", "xudpConcurrency")
	if maxInner == 0 && xudpMaxInner == 0 {
		return nil
	}
	udp443, _ := raw["xudpProxyUDP443"].(string)
	if network == "xdrive" && udp443 == "skip" {
		udp443 = "reject"
	}
	return &MultiplexSetting{
		MaxInnerConns:     maxInner,
		XudpMaxInnerConns: xudpMaxInner,
		XudpProxyUDP443:   udp443,
		MaxReuseTimes:     int32Field("maxReuseTimes"),
		XudpMaxReuseTimes: int32Field("xudpMaxReuseTimes"),
	}
}

func (s *SubJsonService) genServer(inbound *model.Inbound, streamSettings json_util.RawMessage, client model.Client) json_util.RawMessage {
	outbound := Outbound{
		Protocol:       string(inbound.Protocol),
		Tag:            "proxy",
		StreamSettings: streamSettings,
		Settings: OutboundSettings{
			Address:  inbound.Listen,
			Port:     inbound.Port,
			Level:    8,
			Password: client.Password,
		},
	}

	if inbound.Protocol == model.Shadowsocks {
		var inboundSettings map[string]interface{}
		json.Unmarshal([]byte(inbound.Settings), &inboundSettings)
		method, _ := inboundSettings["method"].(string)
		outbound.Settings.Method = method

		clientPwd := client.Password
		if client.SSPassword != "" {
			clientPwd = client.SSPassword
		}

		// server password in multi-user 2022 protocols
		if strings.HasPrefix(method, "2022") {
			if serverPassword, ok := inboundSettings["password"].(string); ok {
				if clientPwd != "" {
					outbound.Settings.Password = fmt.Sprintf("%s:%s", serverPassword, clientPwd)
				} else {
					outbound.Settings.Password = serverPassword
				}
			}
		} else if clientPwd != "" {
			outbound.Settings.Password = clientPwd
		} else if serverPassword, ok := inboundSettings["password"].(string); ok {
			outbound.Settings.Password = serverPassword
		}
	}

	result, _ := json.MarshalIndent(outbound, "", "  ")
	return result
}

type Outbound struct {
	Protocol       string                 `json:"protocol"`
	Tag            string                 `json:"tag"`
	StreamSettings json_util.RawMessage   `json:"streamSettings"`
	ProxySettings  map[string]interface{} `json:"proxySettings,omitempty"`
	Settings       OutboundSettings       `json:"settings,omitempty"`
}

type MultiplexSetting struct {
	MaxInnerConns     int32  `json:"maxInnerConns,omitempty"`
	XudpMaxInnerConns int32  `json:"xudpMaxInnerConns,omitempty"`
	XudpProxyUDP443   string `json:"xudpProxyUDP443,omitempty"`
	MaxReuseTimes     int32  `json:"maxReuseTimes,omitempty"`
	XudpMaxReuseTimes int32  `json:"xudpMaxReuseTimes,omitempty"`
}

type OutboundSettings struct {
	Version    int               `json:"version,omitempty"`
	Address    string            `json:"address,omitempty"`
	Port       int               `json:"port,omitempty"`
	Level      int               `json:"level,omitempty"`
	ID         string            `json:"id,omitempty"`
	Flow       string            `json:"flow,omitempty"`
	Encryption string            `json:"encryption,omitempty"`
	Security   string            `json:"security,omitempty"`
	Password   string            `json:"password,omitempty"`
	Method     string            `json:"method,omitempty"`
	Multiplex  *MultiplexSetting `json:"multiplex,omitempty"`
}

func (s *SubJsonService) genWireguard(inbound *model.Inbound, client model.Client) json_util.RawMessage {
	var settings map[string]interface{}
	json.Unmarshal([]byte(inbound.Settings), &settings)

	serverPubKey, _ := settings["pubKey"].(string)
	if serverPubKey == "" {
		serverPubKey, _ = settings["publicKey"].(string)
	}
	if serverPubKey == "" {
		if secKey, ok := settings["secretKey"].(string); ok && secKey != "" {
			if pub, err := wireguard.PublicKeyFromPrivate(secKey); err == nil && pub != "" {
				serverPubKey = pub
			} else {
				serverPubKey = getWireguardPubKey(secKey)
			}
		} else if secKey, ok := settings["privateKey"].(string); ok && secKey != "" {
			if pub, err := wireguard.PublicKeyFromPrivate(secKey); err == nil && pub != "" {
				serverPubKey = pub
			} else {
				serverPubKey = getWireguardPubKey(secKey)
			}
		}
	}
	serverPubKey = strings.TrimSpace(serverPubKey)

	privKey := strings.TrimSpace(client.PrivateKey)
	if privKey == "" {
		privKey = strings.TrimSpace(client.Password)
	}
	allowedIps := []string{"10.0.0.2/32"}
	if len(client.AllowedIPs) > 0 {
		allowedIps = client.AllowedIPs
	}

	address := s.SubService.address
	if inbound.Listen != "" && inbound.Listen != "0.0.0.0" {
		address = inbound.Listen
	}

	peer := map[string]interface{}{
		"publicKey":  serverPubKey,
		"public_key": serverPubKey,
		"endpoint":   fmt.Sprintf("%s:%d", address, inbound.Port),
	}
	psk := strings.TrimSpace(client.Psk)
	if psk == "" {
		psk = strings.TrimSpace(client.PreSharedKey)
	}
	if psk != "" {
		peer["preSharedKey"] = psk
		peer["presharedKey"] = psk
		peer["pre_shared_key"] = psk
		peer["psk"] = psk
	}
	if client.KeepAlive > 0 {
		peer["keepAlive"] = client.KeepAlive
		peer["keep_alive"] = client.KeepAlive
	}
	if reserved, ok := settings["reserved"].([]interface{}); ok && len(reserved) > 0 {
		peer["reserved"] = reserved
	}

	wgSettings := map[string]interface{}{
		"secretKey":  privKey,
		"secret_key": privKey,
		"address":    allowedIps,
		"peers":      []interface{}{peer},
	}
	if mtu, ok := settings["mtu"].(float64); ok && mtu > 0 {
		wgSettings["mtu"] = int(mtu)
	}

	outbound := map[string]interface{}{
		"protocol": "wireguard",
		"tag":      "proxy",
		"settings": wgSettings,
	}

	res, _ := json.Marshal(outbound)
	return json_util.RawMessage(res)
}
