package xray

import (
	"encoding/json"
	"net/url"
	"slices"
	"strings"

	"x-ui/internal/util/json_util"
)

// Xray-core v26.9.30 dropped "finalmask.quicParams.udpHop" in favour of a
// client-only "udphop" UDP mask. The panel still keeps the port range in the
// inbound's quicParams, because share links and subscriptions are generated
// from it, but the core must only ever see the mask, and only on the client.

// TakeUDPHop removes quicParams.udpHop from a stream settings map and returns
// it, dropping quicParams entirely once nothing else is left in it.
func TakeUDPHop(stream map[string]any) map[string]any {
	finalmask, _ := stream["finalmask"].(map[string]any)
	quicParams, _ := finalmask["quicParams"].(map[string]any)
	udpHop, ok := quicParams["udpHop"].(map[string]any)
	if !ok {
		return nil
	}
	delete(quicParams, "udpHop")
	if len(quicParams) == 0 {
		delete(finalmask, "quicParams")
	}
	if len(finalmask) == 0 {
		delete(stream, "finalmask")
	}
	return udpHop
}

// MoveUDPHopToMask rewrites quicParams.udpHop of a client stream into the
// "udphop" UDP mask, which reproduces the old hopping: a fresh local socket to
// another server port on every interval. The mask goes last, since the core
// rejects a mask that opens its own sockets anywhere else (see SortUDPMasks).
func MoveUDPHopToMask(stream map[string]any) bool {
	udpHop := TakeUDPHop(stream)
	ports, ok := udpHop["ports"]
	if !ok || ports == nil || ports == "" {
		return udpHop != nil
	}

	settings := map[string]any{
		"mode":        "intervalLocal,intervalRemote",
		"remotePorts": ports,
	}
	if interval, ok := udpHop["interval"]; ok && interval != nil && interval != "" {
		settings["interval"] = interval
	}

	finalmask, _ := stream["finalmask"].(map[string]any)
	if finalmask == nil {
		finalmask = map[string]any{}
		stream["finalmask"] = finalmask
	}
	udp, _ := finalmask["udp"].([]any)
	for _, mask := range udp {
		if m, _ := mask.(map[string]any); m["type"] == "udphop" {
			SortUDPMasks(stream)
			return true
		}
	}
	finalmask["udp"] = append(udp, map[string]any{"type": "udphop", "settings": settings})
	SortUDPMasks(stream)
	return true
}

func udpMaskOrder(mask any) int {
	m, _ := mask.(map[string]any)
	typeName, _ := m["type"].(string)
	switch strings.ToLower(typeName) {
	case "udphop", "xicmp", "turn":
		return 3
	case "xdns":
		return 2
	case "realm":
		return 1
	default:
		return 0
	}
}

// SortUDPMasks orders UDP masks so Xray-core accepts their socket layering.
// The core reverses this list: regular masks come first, followed by Realm,
// xDNS, and masks that open their own sockets.
func SortUDPMasks(stream map[string]any) bool {
	if stream == nil {
		return false
	}
	finalmask, _ := stream["finalmask"].(map[string]any)
	udp, ok := finalmask["udp"].([]any)
	compare := func(a, b any) int { return udpMaskOrder(a) - udpMaskOrder(b) }
	if !ok || slices.IsSortedFunc(udp, compare) {
		return false
	}
	slices.SortStableFunc(udp, compare)
	return true
}

// Xray-core v26.10.10 changed the xDNS mask: a domain lists its "names"
// instead of a single "name", and resolvers are {"addrs": [...]} written as
// "udp://host:port" or "tcp://host:port".

var xdnsRecordTypes = map[string]float64{"a": 1, "cname": 5, "txt": 16, "aaaa": 28}

// UpgradeXDNSMasks rewrites every xDNS mask in a stream settings map to the
// v26.10.10 schema and reports whether anything changed.
func UpgradeXDNSMasks(stream map[string]any) bool {
	finalmask, _ := stream["finalmask"].(map[string]any)
	udp, _ := finalmask["udp"].([]any)
	changed := false
	for _, mask := range udp {
		m, _ := mask.(map[string]any)
		if m["type"] != "xdns" {
			continue
		}
		if settings, _ := m["settings"].(map[string]any); settings != nil && upgradeXDNSSettings(settings) {
			changed = true
		}
	}
	return changed
}

func upgradeXDNSSettings(settings map[string]any) bool {
	changed := false
	var domains []any
	var addrs []any

	addType := func(name string, recordType float64) {
		for _, d := range domains {
			domain, _ := d.(map[string]any)
			names, _ := domain["names"].([]any)
			for _, n := range names {
				if n != name {
					continue
				}
				types, _ := domain["types"].([]any)
				for _, t := range types {
					if t == recordType {
						return
					}
				}
				domain["types"] = append(types, recordType)
				return
			}
		}
		domains = append(domains, map[string]any{"names": []any{name}, "types": []any{recordType}})
	}

	var listed []any
	if d, ok := settings["domain"]; ok {
		delete(settings, "domain")
		changed = true
		if s, ok := d.(string); ok {
			listed = append(listed, s)
		} else if list, ok := d.([]any); ok {
			listed = append(listed, list...)
		}
	}
	if list, ok := settings["domains"].([]any); ok {
		listed = append(listed, list...)
	}
	for _, d := range listed {
		switch domain := d.(type) {
		case string:
			if domain != "" {
				domains = append(domains, map[string]any{"names": []any{domain}})
			}
			changed = true
		case map[string]any:
			if _, ok := domain["names"]; !ok {
				if name, _ := domain["name"].(string); name != "" {
					domain["names"] = []any{name}
				}
				delete(domain, "name")
				changed = true
			}
			domains = append(domains, domain)
		}
	}

	var resolvers []any
	stored, _ := settings["resolvers"].([]any)
	for _, r := range stored {
		switch resolver := r.(type) {
		case string:
			changed = true
			addr := resolver
			head, rest, hasHead := strings.Cut(resolver, "+")
			if hasHead {
				addr = rest
				name, recordType, _ := strings.Cut(head, ":")
				code, ok := xdnsRecordTypes[strings.ToLower(recordType)]
				if !ok {
					code = 16
				}
				if name != "" {
					addType(name, code)
				}
			}
			if !strings.Contains(addr, "://") {
				addr = "udp://" + addr
			}
			addrs = append(addrs, addr)
		case map[string]any:
			if _, ok := resolver["addrs"]; ok {
				resolvers = append(resolvers, resolver)
				continue
			}
			changed = true
			inner, _ := resolver["settings"].(map[string]any)
			addr, _ := inner["addr"].(string)
			if addr == "" {
				continue
			}
			network, _ := resolver["type"].(string)
			if network == "" {
				network = "udp"
			}
			addrs = append(addrs, network+"://"+addr)
		}
	}
	if !changed {
		return false
	}

	if len(addrs) > 0 {
		resolvers = append(resolvers, map[string]any{"addrs": addrs})
	}
	if len(domains) > 0 {
		settings["domains"] = domains
	} else {
		delete(settings, "domains")
	}
	if len(resolvers) > 0 {
		settings["resolvers"] = resolvers
	} else {
		delete(settings, "resolvers")
	}
	return true
}

// StripFilterMasks removes any "filter" masks from TCP and UDP masks in a stream settings map.
// Filter masks are server-side source IP ACLs and must not be distributed to clients.
func StripFilterMasks(stream map[string]any) bool {
	if stream == nil {
		return false
	}
	finalmask, ok := stream["finalmask"].(map[string]any)
	if !ok || finalmask == nil {
		return false
	}
	changed := false
	if tcp, ok := finalmask["tcp"].([]any); ok {
		var filteredTCP []any
		for _, m := range tcp {
			if mask, ok := m.(map[string]any); ok && mask["type"] == "filter" {
				changed = true
				continue
			}
			filteredTCP = append(filteredTCP, m)
		}
		if len(filteredTCP) > 0 {
			finalmask["tcp"] = filteredTCP
		} else {
			delete(finalmask, "tcp")
			changed = true
		}
	}
	if udp, ok := finalmask["udp"].([]any); ok {
		var filteredUDP []any
		for _, m := range udp {
			if mask, ok := m.(map[string]any); ok && mask["type"] == "filter" {
				changed = true
				continue
			}
			filteredUDP = append(filteredUDP, m)
		}
		if len(filteredUDP) > 0 {
			finalmask["udp"] = filteredUDP
		} else {
			delete(finalmask, "udp")
			changed = true
		}
	}
	if len(finalmask) == 0 {
		delete(stream, "finalmask")
	}
	return changed
}

func ensureFinalMaskMap(outbound map[string]any) map[string]any {
	streamSettings, _ := outbound["streamSettings"].(map[string]any)
	if streamSettings == nil {
		streamSettings = map[string]any{}
		outbound["streamSettings"] = streamSettings
	}
	finalmask, _ := streamSettings["finalmask"].(map[string]any)
	if finalmask == nil {
		finalmask = map[string]any{}
		streamSettings["finalmask"] = finalmask
	}
	return finalmask
}

// NormalizeFreedomLegacyMasks migrates deprecated Freedom outbound settings
// ("noises", "fragment", "proxyProtocol", and "finalRules"/"blockDelay") to
// streamSettings.finalmask ("noise", "fragment", "proxy-protocol") and "firewall".
func NormalizeFreedomLegacyMasks(outbound map[string]any) bool {
	if outbound == nil {
		return false
	}
	proto, _ := outbound["protocol"].(string)
	if !strings.EqualFold(proto, "freedom") {
		return false
	}
	settings, ok := outbound["settings"].(map[string]any)
	if !ok || settings == nil {
		return false
	}

	changed := false
	if noises, hasNoises := settings["noises"]; hasNoises {
		delete(settings, "noises")
		changed = true

		if nList, ok := noises.([]any); ok && len(nList) > 0 {
			maskItems := make([]any, 0, len(nList))
			for _, item := range nList {
				m, ok := item.(map[string]any)
				if !ok {
					continue
				}
				noiseItem := map[string]any{}
				t, _ := m["type"].(string)
				pkt, _ := m["packet"].(string)
				delay, _ := m["delay"].(string)
				randStr, _ := m["rand"].(string)
				randRange, _ := m["randRange"].(string)
				if delay != "" {
					noiseItem["delay"] = delay
				}
				if strings.EqualFold(t, "rand") {
					if pkt != "" {
						noiseItem["rand"] = pkt
					} else if randStr != "" {
						noiseItem["rand"] = randStr
					}
					if randRange != "" {
						noiseItem["randRange"] = randRange
					}
				} else if t != "" {
					noiseItem["type"] = t
					if pkt != "" {
						noiseItem["packet"] = pkt
					}
					if randStr != "" {
						noiseItem["rand"] = randStr
					}
					if randRange != "" {
						noiseItem["randRange"] = randRange
					}
				} else {
					if pkt != "" {
						noiseItem["packet"] = pkt
					}
					if randStr != "" {
						noiseItem["rand"] = randStr
					}
					if randRange != "" {
						noiseItem["randRange"] = randRange
					}
				}
				if len(noiseItem) > 0 {
					maskItems = append(maskItems, noiseItem)
				}
			}
			if len(maskItems) > 0 {
				finalmask := ensureFinalMaskMap(outbound)
				udp, _ := finalmask["udp"].([]any)
				udp = append(udp, map[string]any{
					"type": "noise",
					"settings": map[string]any{
						"noise": maskItems,
					},
				})
				finalmask["udp"] = udp
			}
		}
	}

	if fragment, hasFragment := settings["fragment"]; hasFragment {
		delete(settings, "fragment")
		changed = true

		if fMap, ok := fragment.(map[string]any); ok && len(fMap) > 0 {
			fragSettings := map[string]any{}
			if packets, ok := fMap["packets"].(string); ok && packets != "" {
				fragSettings["packets"] = packets
			}
			if length, ok := fMap["length"].(string); ok && length != "" {
				fragSettings["length"] = length
			}
			if delay, ok := fMap["delay"].(string); ok && delay != "" {
				fragSettings["delay"] = delay
			} else if interval, ok := fMap["interval"].(string); ok && interval != "" {
				fragSettings["delay"] = interval
			}
			if maxSplit, ok := fMap["maxSplit"].(string); ok && maxSplit != "" {
				fragSettings["maxSplit"] = maxSplit
			}
			if len(fragSettings) > 0 {
				finalmask := ensureFinalMaskMap(outbound)
				tcp, _ := finalmask["tcp"].([]any)
				tcp = append(tcp, map[string]any{
					"type":     "fragment",
					"settings": fragSettings,
				})
				finalmask["tcp"] = tcp
			}
		}
	}

	if rawPP, hasPP := settings["proxyProtocol"]; hasPP {
		delete(settings, "proxyProtocol")
		changed = true
		var version int
		switch v := rawPP.(type) {
		case float64:
			version = int(v)
		case int:
			version = v
		}
		if version == 1 || version == 2 {
			finalmask := ensureFinalMaskMap(outbound)
			tcp, _ := finalmask["tcp"].([]any)
			hasMask := false
			for _, m := range tcp {
				if mask, ok := m.(map[string]any); ok && strings.EqualFold(stringFromAny(mask["type"]), "proxy-protocol") {
					hasMask = true
					break
				}
			}
			if !hasMask {
				tcp = append(tcp, map[string]any{
					"type":     "proxy-protocol",
					"settings": map[string]any{"version": version},
				})
				finalmask["tcp"] = tcp
			}
		}
	}

	if finalRules, hasFinalRules := settings["finalRules"]; hasFinalRules {
		delete(settings, "finalRules")
		if _, hasFirewall := settings["firewall"]; !hasFirewall && finalRules != nil {
			settings["firewall"] = finalRules
		}
		changed = true
	}

	if firewall, ok := settings["firewall"].([]any); ok {
		for _, item := range firewall {
			rule, ok := item.(map[string]any)
			if !ok {
				continue
			}
			if bd, hasBD := rule["blockDelay"]; hasBD {
				if _, hasDelay := rule["delay"]; !hasDelay {
					rule["delay"] = bd
				}
				delete(rule, "blockDelay")
				changed = true
			}
		}
	}

	return changed
}

func stringFromAny(v any) string {
	s, _ := v.(string)
	return s
}

func nonNegativeInt(v any) (int, bool) {
	var n int
	switch val := v.(type) {
	case float64:
		n = int(val)
	case int:
		n = val
	case int32:
		n = int(val)
	case int64:
		n = int(val)
	default:
		return 0, false
	}
	if n < 0 {
		n = 0
	}
	return n, true
}

// NormalizeMultiplexLegacy flattens legacy VLESS/VMess "settings.vnext" objects
// and migrates deprecated outbound-level "mux" objects into "settings.multiplex".
func NormalizeMultiplexLegacy(outbound map[string]any) bool {
	if outbound == nil {
		return false
	}
	protocol, _ := outbound["protocol"].(string)
	if !strings.EqualFold(protocol, "vless") && !strings.EqualFold(protocol, "vmess") {
		return false
	}
	settings, ok := outbound["settings"].(map[string]any)
	if !ok || settings == nil {
		return false
	}

	changed := false
	if rawVnext, hasVnext := settings["vnext"]; hasVnext {
		delete(settings, "vnext")
		if vnext, ok := rawVnext.([]any); ok && len(vnext) > 0 {
			if firstDest, ok := vnext[0].(map[string]any); ok {
				if users, ok := firstDest["users"].([]any); ok && len(users) > 0 {
					if user, ok := users[0].(map[string]any); ok {
						for k, v := range user {
							if _, exists := settings[k]; !exists {
								settings[k] = v
							}
						}
					}
				}
				for k, v := range firstDest {
					if k == "users" {
						continue
					}
					if _, exists := settings[k]; !exists {
						settings[k] = v
					}
				}
			}
		}
		changed = true
	}

	if rawMux, hasMux := outbound["mux"]; hasMux {
		delete(outbound, "mux")
		changed = true
		if muxMap, ok := rawMux.(map[string]any); ok {
			enabled, hasEnabled := muxMap["enabled"].(bool)
			if !hasEnabled || enabled {
				if _, hasMultiplex := settings["multiplex"]; !hasMultiplex {
					multiplex := map[string]any{}
					maxInner := 0
					xudpMaxInner := 0
					if v, ok := nonNegativeInt(muxMap["maxInnerConns"]); ok {
						maxInner = v
					} else if v, ok := nonNegativeInt(muxMap["concurrency"]); ok {
						maxInner = v
					}
					if v, ok := nonNegativeInt(muxMap["xudpMaxInnerConns"]); ok {
						xudpMaxInner = v
					} else if v, ok := nonNegativeInt(muxMap["xudpConcurrency"]); ok {
						xudpMaxInner = v
					}
					if maxInner > 0 {
						multiplex["maxInnerConns"] = maxInner
					}
					if xudpMaxInner > 0 {
						multiplex["xudpMaxInnerConns"] = xudpMaxInner
					}
					if maxInner > 0 || xudpMaxInner > 0 {
						if v, ok := muxMap["xudpProxyUDP443"].(string); ok && v != "" {
							multiplex["xudpProxyUDP443"] = v
						}
						if v, ok := nonNegativeInt(muxMap["maxReuseTimes"]); ok && v > 0 {
							multiplex["maxReuseTimes"] = v
						}
						if v, ok := nonNegativeInt(muxMap["xudpMaxReuseTimes"]); ok && v > 0 {
							multiplex["xudpMaxReuseTimes"] = v
						}
						settings["multiplex"] = multiplex
					}
				}
			}
		}
	}

	return changed
}

// NormalizeFreedomStrategy moves the deprecated freedom/domainStrategy and
// outbound/targetStrategy values into the socket options Xray-core reads.
func NormalizeFreedomStrategy(outbound map[string]any) bool {
	if outbound == nil {
		return false
	}
	protocol, _ := outbound["protocol"].(string)
	if !strings.EqualFold(protocol, "freedom") {
		return false
	}
	settings, _ := outbound["settings"].(map[string]any)
	strategy, _ := outbound["targetStrategy"].(string)
	if strategy == "" || strategy == "AsIs" {
		strategy, _ = settings["domainStrategy"].(string)
	}
	changed := false
	if _, ok := outbound["targetStrategy"]; ok {
		delete(outbound, "targetStrategy")
		changed = true
	}
	if settings != nil {
		if _, ok := settings["domainStrategy"]; ok {
			delete(settings, "domainStrategy")
			changed = true
		}
	}
	if strategy == "" || strategy == "AsIs" {
		return changed
	}
	stream, _ := outbound["streamSettings"].(map[string]any)
	if stream == nil {
		stream = map[string]any{}
		outbound["streamSettings"] = stream
		changed = true
	}
	sockopt, _ := stream["sockopt"].(map[string]any)
	if sockopt == nil {
		sockopt = map[string]any{}
		stream["sockopt"] = sockopt
		changed = true
	}
	if _, exists := sockopt["domainStrategy"]; !exists {
		sockopt["domainStrategy"] = strategy
		changed = true
	}
	return changed
}

// NormalizeXDriveLegacy rewrites legacy XDRIVE v26.12.22 stream settings
// ("Google Drive" alias, remoteFolder, and s3.{endpoint,bucket,pathStyle}) to
// the v26.12.31 schema (service "google-drive", unified endpoint, s3.prefix).
func NormalizeXDriveLegacy(stream map[string]any) bool {
	if stream == nil {
		return false
	}
	xdriveSettings, ok := stream["xdriveSettings"].(map[string]any)
	if !ok || xdriveSettings == nil {
		return false
	}
	changed := false
	service, _ := xdriveSettings["service"].(string)
	if service == "Google Drive" {
		xdriveSettings["service"] = "google-drive"
		service = "google-drive"
		changed = true
	}

	remoteFolder, hasRF := xdriveSettings["remoteFolder"].(string)
	if service == "s3" {
		s3Map, _ := xdriveSettings["s3"].(map[string]any)
		if s3Map != nil {
			oldEndpoint, hasOldEndpoint := s3Map["endpoint"]
			oldBucket, hasOldBucket := s3Map["bucket"]
			oldPathStyle, hasOldPathStyle := s3Map["pathStyle"]
			if hasOldEndpoint || hasOldBucket || hasOldPathStyle {
				if ep, _ := xdriveSettings["endpoint"].(string); ep == "" {
					if rawURL, _ := oldEndpoint.(string); strings.TrimSpace(rawURL) != "" {
						if u, err := url.Parse(strings.TrimSpace(rawURL)); err == nil && u.Host != "" {
							bucket, _ := oldBucket.(string)
							bucket = strings.Trim(strings.TrimSpace(bucket), "/")
							pathStyle := true
							if ps, ok := oldPathStyle.(bool); ok {
								pathStyle = ps
							}
							if bucket != "" {
								if pathStyle {
									basePath := strings.TrimSuffix(u.Path, "/")
									u.Path = basePath + "/" + bucket
								} else if !strings.HasPrefix(strings.ToLower(u.Hostname()), strings.ToLower(bucket)+".") {
									u.Host = bucket + "." + u.Host
								}
							}
							xdriveSettings["endpoint"] = strings.TrimSuffix(u.String(), "/")
						}
					}
				}
				delete(s3Map, "endpoint")
				delete(s3Map, "bucket")
				delete(s3Map, "pathStyle")
				changed = true
			}
		}
		if hasRF {
			if strings.TrimSpace(remoteFolder) != "" {
				if s3Map == nil {
					s3Map = map[string]any{}
					xdriveSettings["s3"] = s3Map
				}
				if pfx, _ := s3Map["prefix"].(string); strings.TrimSpace(pfx) == "" {
					s3Map["prefix"] = strings.Trim(strings.TrimSpace(remoteFolder), "/")
				}
			}
			delete(xdriveSettings, "remoteFolder")
			changed = true
		}
		if s3Map != nil && len(s3Map) == 0 {
			delete(xdriveSettings, "s3")
			changed = true
		}
	} else if hasRF {
		ep, _ := xdriveSettings["endpoint"].(string)
		if ep == "" {
			if strings.TrimSpace(remoteFolder) != "" {
				xdriveSettings["endpoint"] = remoteFolder
			}
			delete(xdriveSettings, "remoteFolder")
			changed = true
		} else if ep == remoteFolder {
			delete(xdriveSettings, "remoteFolder")
			changed = true
		}
	}

	return changed
}

// NormalizeOutboundsJSON normalizes legacy outbound fields across a raw JSON outbounds array.
func NormalizeOutboundsJSON(raw json_util.RawMessage) (json_util.RawMessage, bool, error) {
	if len(raw) == 0 {
		return raw, false, nil
	}
	var outbounds []map[string]any
	if err := json.Unmarshal(raw, &outbounds); err != nil {
		return nil, false, err
	}
	changed := false
	for _, outbound := range outbounds {
		if NormalizeFreedomStrategy(outbound) {
			changed = true
		}
		if NormalizeMultiplexLegacy(outbound) {
			changed = true
		}
		if NormalizeFreedomLegacyMasks(outbound) {
			changed = true
		}
	}
	if !changed {
		return raw, false, nil
	}
	res, err := json.Marshal(outbounds)
	if err != nil {
		return nil, false, err
	}
	return json_util.RawMessage(res), true, nil
}
