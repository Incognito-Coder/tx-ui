package xray

import (
	"encoding/json"
	"fmt"
	"net/netip"
	"os"
	"strings"

	"x-ui/config"
	"x-ui/internal/util/common"

	"github.com/xtls/xray-core/common/platform"
	"github.com/xtls/xray-core/infra/conf"
)

// CheckInboundForCore builds an inbound with Xray-core's config code before
// the panel saves it. A malformed inbound can prevent the entire core from
// starting.
func CheckInboundForCore(inbound *InboundConfig) error {
	raw, err := json.Marshal(inbound)
	if err != nil {
		return err
	}
	raw, err = withoutCertificateFiles(raw)
	if err != nil {
		return err
	}
	ensureGeodataAssetPath()
	detour := new(conf.InboundDetourConfig)
	if err := json.Unmarshal(raw, detour); err != nil {
		return coreError(err)
	}
	if err := buildSafely(func() error { _, err := detour.Build(); return err }); err != nil {
		return coreError(err)
	}
	if inbound.Protocol == "wireguard" {
		if err := checkWireGuardAddresses(inbound.Settings); err != nil {
			return err
		}
	}
	return checkVLESSTestseed(inbound.Protocol, inbound.Settings)
}

func ensureGeodataAssetPath() {
	if binPath := config.GetBinFolderPath(); binPath != "" {
		_ = os.Setenv(platform.AssetLocation, binPath)
	}
}

func coreError(err error) error {
	return common.NewErrorf("Xray-core refuses this config: %v", err)
}

func buildSafely(build func() error) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("%v", r)
		}
	}()
	return build()
}

// withoutCertificateFiles leaves certificates kept in files out of the check:
// the core reads them only when it starts, and those files may not exist yet.
func withoutCertificateFiles(raw []byte) ([]byte, error) {
	var config map[string]json.RawMessage
	if err := json.Unmarshal(raw, &config); err != nil {
		return nil, err
	}
	var stream map[string]any
	if json.Unmarshal(config["streamSettings"], &stream) != nil {
		return raw, nil
	}
	tlsSettings, _ := stream["tlsSettings"].(map[string]any)
	certs, _ := tlsSettings["certificates"].([]any)
	if len(certs) == 0 {
		return raw, nil
	}
	kept := make([]any, 0, len(certs))
	for _, cert := range certs {
		c, _ := cert.(map[string]any)
		if c["certificateFile"] != nil || c["keyFile"] != nil {
			continue
		}
		kept = append(kept, cert)
	}
	tlsSettings["certificates"] = kept
	streamRaw, err := json.Marshal(stream)
	if err != nil {
		return nil, err
	}
	config["streamSettings"] = streamRaw
	return json.Marshal(config)
}

func checkVLESSTestseed(protocol string, settings []byte) error {
	if protocol != "vless" || len(settings) == 0 {
		return nil
	}
	var parsed struct {
		Testseed []int64 `json:"testseed"`
		Clients  []struct {
			Testseed []int64 `json:"testseed"`
		} `json:"clients"`
	}
	if json.Unmarshal(settings, &parsed) != nil {
		return nil
	}
	seeds := [][]int64{parsed.Testseed}
	for _, client := range parsed.Clients {
		seeds = append(seeds, client.Testseed)
	}
	for _, seed := range seeds {
		if len(seed) >= 4 && (seed[1] <= 0 || seed[3] <= 0) {
			return common.NewError(`VLESS "testseed": the second and the fourth value must be above 0`)
		}
	}
	return nil
}

func checkWireGuardAddresses(settings []byte) error {
	var parsed struct {
		Address   []string `json:"address"`
		RemoteDNS []string `json:"remoteDNS"`
	}
	if json.Unmarshal(settings, &parsed) != nil {
		return nil
	}
	for _, address := range parsed.Address {
		if _, err := netip.ParseAddr(address); err == nil {
			continue
		}
		if _, err := netip.ParsePrefix(address); err != nil {
			return common.NewErrorf(`WireGuard "address" %q is not an IP or a CIDR`, strings.TrimSpace(address))
		}
	}
	for _, dns := range parsed.RemoteDNS {
		if _, err := netip.ParseAddr(dns); err != nil {
			return common.NewErrorf(`WireGuard "remoteDNS" %q is not an IP address`, dns)
		}
	}
	return nil
}
