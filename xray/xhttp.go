package xray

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
