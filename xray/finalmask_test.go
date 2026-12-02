package xray

import (
	"encoding/json"
	"testing"

	"x-ui/internal/util/json_util"
)

func TestNormalizeFreedomLegacyMasksAndOutboundsJSON(t *testing.T) {
	raw := json_util.RawMessage(`[
		{
			"tag": "direct",
			"protocol": "freedom",
			"settings": {
				"domainStrategy": "AsIs",
				"noises": [],
				"fragment": {}
			}
		},
		{
			"tag": "direct-masked",
			"protocol": "freedom",
			"settings": {
				"redirect": "",
				"noises": [
					{"type": "rand", "packet": "10-20", "delay": "10-16", "applyTo": "ip"},
					{"type": "str", "packet": "hello", "delay": "5-10"}
				],
				"fragment": {
					"packets": "tlshello",
					"length": "100-200",
					"interval": "10-20",
					"maxSplit": "300-400"
				}
			}
		}
	]`)

	normalized, changed, err := NormalizeOutboundsJSON(raw)
	if err != nil {
		t.Fatalf("NormalizeOutboundsJSON failed: %v", err)
	}
	if !changed {
		t.Fatalf("expected changed=true")
	}

	var outbounds []map[string]any
	if err := json.Unmarshal(normalized, &outbounds); err != nil {
		t.Fatalf("unmarshal normalized outbounds: %v", err)
	}
	if len(outbounds) != 2 {
		t.Fatalf("expected 2 outbounds, got %d", len(outbounds))
	}

	// Empty noises/fragment removed without adding empty finalmask
	directSettings, _ := outbounds[0]["settings"].(map[string]any)
	if _, exists := directSettings["noises"]; exists {
		t.Fatalf("expected empty noises deleted from direct outbound")
	}
	if _, exists := directSettings["fragment"]; exists {
		t.Fatalf("expected empty fragment deleted from direct outbound")
	}
	if _, exists := outbounds[0]["streamSettings"]; exists {
		t.Fatalf("expected no streamSettings added when masks were empty")
	}

	// Active noises + fragment migrated to streamSettings.finalmask
	maskedSettings, _ := outbounds[1]["settings"].(map[string]any)
	if _, exists := maskedSettings["noises"]; exists {
		t.Fatalf("expected legacy noises deleted from freedom settings")
	}
	if _, exists := maskedSettings["fragment"]; exists {
		t.Fatalf("expected legacy fragment deleted from freedom settings")
	}

	stream, ok := outbounds[1]["streamSettings"].(map[string]any)
	if !ok {
		t.Fatalf("expected streamSettings on migrated freedom outbound")
	}
	fm, ok := stream["finalmask"].(map[string]any)
	if !ok {
		t.Fatalf("expected finalmask on streamSettings")
	}

	tcpMasks, _ := fm["tcp"].([]any)
	if len(tcpMasks) != 1 {
		t.Fatalf("expected 1 tcp mask, got %d", len(tcpMasks))
	}
	tcp0 := tcpMasks[0].(map[string]any)
	if tcp0["type"] != "fragment" {
		t.Fatalf("tcp mask type = %v, want fragment", tcp0["type"])
	}
	tcpSettings := tcp0["settings"].(map[string]any)
	if tcpSettings["packets"] != "tlshello" || tcpSettings["delay"] != "10-20" || tcpSettings["maxSplit"] != "300-400" {
		t.Fatalf("unexpected fragment settings: %+v", tcpSettings)
	}

	udpMasks, _ := fm["udp"].([]any)
	if len(udpMasks) != 1 {
		t.Fatalf("expected 1 udp mask, got %d", len(udpMasks))
	}
	udp0 := udpMasks[0].(map[string]any)
	if udp0["type"] != "noise" {
		t.Fatalf("udp mask type = %v, want noise", udp0["type"])
	}
	udpSettings := udp0["settings"].(map[string]any)
	items := udpSettings["noise"].([]any)
	if len(items) != 2 {
		t.Fatalf("expected 2 noise items, got %d", len(items))
	}
	n0 := items[0].(map[string]any)
	n1 := items[1].(map[string]any)
	if n0["rand"] != "10-20" || n0["delay"] != "10-16" {
		t.Fatalf("unexpected rand noise item: %+v", n0)
	}
	if _, hasApplyTo := n0["applyTo"]; hasApplyTo {
		t.Fatalf("applyTo should not remain in migrated noise item: %+v", n0)
	}
	if n1["type"] != "str" || n1["packet"] != "hello" || n1["delay"] != "5-10" {
		t.Fatalf("unexpected str noise item: %+v", n1)
	}
}
