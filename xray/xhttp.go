package xray

// DropLegacyXHTTPSessionKeys removes session fields the panel used to write
// under names Xray-core does not read. The session ID therefore stayed in the
// path on both ends; adopting those values could disconnect existing clients.
func DropLegacyXHTTPSessionKeys(stream map[string]any) bool {
	if stream == nil {
		return false
	}
	var xhttp map[string]any
	for _, key := range []string{"xhttpSettings", "splithttpSettings"} {
		if candidate, ok := stream[key].(map[string]any); ok {
			xhttp = candidate
			break
		}
	}
	if xhttp == nil {
		return false
	}
	changed := false
	for _, settings := range []map[string]any{xhttp, xhttpSettingsMap(xhttp["extra"])} {
		if settings == nil {
			continue
		}
		for _, key := range []string{"sessionPlacement", "sessionKey"} {
			if _, ok := settings[key]; ok {
				delete(settings, key)
				changed = true
			}
		}
		if download := xhttpSettingsMap(settings["downloadSettings"]); download != nil && DropLegacyXHTTPSessionKeys(download) {
			changed = true
		}
	}
	return changed
}

func xhttpSettingsMap(value any) map[string]any {
	settings, _ := value.(map[string]any)
	return settings
}

// FixUplinkDataPlacement removes XHTTP placements that Xray-core rejects.
// Header and cookie placements are valid only in packet-up mode; "query" and
// unknown values are not supported by the current core.
func FixUplinkDataPlacement(stream map[string]any) bool {
	xhttp, _ := stream["xhttpSettings"].(map[string]any)
	if xhttp == nil {
		return false
	}
	extra, _ := xhttp["extra"].(map[string]any)
	mode, _ := xhttp["mode"].(string)
	if extraMode, ok := extra["mode"].(string); ok && extraMode != "" {
		mode = extraMode
	}
	changed := false
	for _, settings := range []map[string]any{xhttp, extra} {
		if settings == nil {
			continue
		}
		placement, ok := settings["uplinkDataPlacement"].(string)
		if !ok || placement == "" {
			continue
		}
		valid := placement == "auto" || placement == "body" ||
			(mode == "packet-up" && (placement == "header" || placement == "cookie"))
		if !valid {
			delete(settings, "uplinkDataPlacement")
			changed = true
		}
	}
	return changed
}
