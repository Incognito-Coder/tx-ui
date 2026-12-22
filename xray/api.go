package xray

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"strings"
	"sync"
	"time"

	"x-ui/internal/logger"
	"x-ui/internal/util/common"

	"github.com/xtls/xray-core/app/proxyman/command"
	statsService "github.com/xtls/xray-core/app/stats/command"
	"github.com/xtls/xray-core/common/protocol"
	"github.com/xtls/xray-core/common/serial"
	"github.com/xtls/xray-core/infra/conf"
	hysteriaAccount "github.com/xtls/xray-core/proxy/hysteria/account"
	"github.com/xtls/xray-core/proxy/masque"
	"github.com/xtls/xray-core/proxy/shadowsocks"
	"github.com/xtls/xray-core/proxy/shadowsocks_2022"
	"github.com/xtls/xray-core/proxy/trojan"
	"github.com/xtls/xray-core/proxy/vless"
	"github.com/xtls/xray-core/proxy/vmess"
	wireguardProxy "github.com/xtls/xray-core/proxy/wireguard"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	wgutil "x-ui/internal/util/wireguard"
)

var (
	trafficStatRegex       = regexp.MustCompile(`(inbound|outbound)>>>([^>]+)>>>traffic>>>(downlink|uplink)`)
	clientTrafficStatRegex = regexp.MustCompile(`user>>>([^>]+)>>>traffic>>>(downlink|uplink)`)
)

type XrayAPI struct {
	mu                   sync.Mutex
	HandlerServiceClient *command.HandlerServiceClient
	StatsServiceClient   *statsService.StatsServiceClient
	grpcClient           *grpc.ClientConn
	isConnected          bool
}

func (x *XrayAPI) Init(apiPort int) error {
	if apiPort <= 0 || apiPort > math.MaxUint16 {
		return fmt.Errorf("invalid Xray API port: %d", apiPort)
	}

	addr := fmt.Sprintf("127.0.0.1:%d", apiPort)
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return fmt.Errorf("failed to connect to Xray API: %w", err)
	}

	hsClient := command.NewHandlerServiceClient(conn)
	ssClient := statsService.NewStatsServiceClient(conn)

	x.mu.Lock()
	oldConn := x.grpcClient
	x.grpcClient = conn
	x.isConnected = true
	x.HandlerServiceClient = &hsClient
	x.StatsServiceClient = &ssClient
	x.mu.Unlock()

	if oldConn != nil {
		_ = oldConn.Close()
	}

	return nil
}

func (x *XrayAPI) Close() {
	x.mu.Lock()
	conn := x.grpcClient
	x.grpcClient = nil
	x.HandlerServiceClient = nil
	x.StatsServiceClient = nil
	x.isConnected = false
	x.mu.Unlock()

	if conn != nil {
		_ = conn.Close()
	}
}

func safeGetString(m map[string]interface{}, key string) string {
	if m == nil {
		return ""
	}
	if v, ok := m[key]; ok && v != nil {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

func safeGetStringSlice(m map[string]interface{}, key string) []string {
	if m == nil {
		return nil
	}
	v, ok := m[key]
	if !ok || v == nil {
		return nil
	}
	switch a := v.(type) {
	case []string:
		return a
	case []interface{}:
		var res []string
		for _, item := range a {
			if s, ok := item.(string); ok && s != "" {
				res = append(res, s)
			}
		}
		return res
	case string:
		if a != "" {
			var res []string
			for _, part := range strings.Split(a, ",") {
				if trimmed := strings.TrimSpace(part); trimmed != "" {
					res = append(res, trimmed)
				}
			}
			return res
		}
	}
	return nil
}

func (x *XrayAPI) AddInbound(inbound []byte) error {
	x.mu.Lock()
	hs := x.HandlerServiceClient
	x.mu.Unlock()
	if hs == nil {
		return common.NewError("xray api is not initialized")
	}
	client := *hs

	conf := new(conf.InboundDetourConfig)
	err := json.Unmarshal(inbound, conf)
	if err != nil {
		logger.Debug("Failed to unmarshal inbound:", err)
		return err
	}
	config, err := conf.Build()
	if err != nil {
		logger.Debug("Failed to build inbound Detour:", err)
		return err
	}
	inboundConfig := command.AddInboundRequest{Inbound: config}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err = client.AddInbound(ctx, &inboundConfig)

	return err
}

func (x *XrayAPI) DelInbound(tag string) error {
	x.mu.Lock()
	hs := x.HandlerServiceClient
	x.mu.Unlock()
	if hs == nil {
		return common.NewError("xray api is not initialized")
	}
	client := *hs

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := client.RemoveInbound(ctx, &command.RemoveInboundRequest{
		Tag: tag,
	})
	return err
}

func (x *XrayAPI) AddUser(Protocol string, inboundTag string, user map[string]interface{}) error {
	x.mu.Lock()
	hs := x.HandlerServiceClient
	x.mu.Unlock()
	if hs == nil {
		return common.NewError("xray api is not initialized")
	}

	var account *serial.TypedMessage
	switch Protocol {
	case "vmess":
		account = serial.ToTypedMessage(&vmess.Account{
			Id: safeGetString(user, "id"),
		})
	case "vless":
		flow := safeGetString(user, "flow")
		if flow == "xtls-rprx-vision-udp443" {
			flow = "xtls-rprx-vision"
		}
		vlessAccount := &vless.Account{Id: safeGetString(user, "id"), Flow: flow}
		if reverse, ok := user["reverse"]; ok && reverse != nil {
			raw, err := json.Marshal(reverse)
			if err != nil {
				return err
			}
			reverseConfig := new(conf.VLessReverseConfig)
			if err := json.Unmarshal(raw, reverseConfig); err != nil {
				return err
			}
			if reverseConfig.Tag != "" {
				vlessAccount.Reverse, err = reverseConfig.Build()
				if err != nil {
					return err
				}
			}
		}
		account = serial.ToTypedMessage(vlessAccount)
	case "trojan":
		account = serial.ToTypedMessage(&trojan.Account{
			Password: safeGetString(user, "password"),
		})
	case "shadowsocks":
		var ssCipherType shadowsocks.CipherType
		cipher := safeGetString(user, "cipher")
		if cipher == "" {
			cipher = safeGetString(user, "method")
		}
		switch strings.ToLower(cipher) {
		case "aes-128-gcm":
			ssCipherType = shadowsocks.CipherType_AES_128_GCM
		case "aes-256-gcm":
			ssCipherType = shadowsocks.CipherType_AES_256_GCM
		case "chacha20-poly1305", "chacha20-ietf-poly1305":
			ssCipherType = shadowsocks.CipherType_CHACHA20_POLY1305
		case "xchacha20-poly1305", "xchacha20-ietf-poly1305":
			ssCipherType = shadowsocks.CipherType_XCHACHA20_POLY1305
		default:
			ssCipherType = shadowsocks.CipherType_UNKNOWN
		}

		if ssCipherType != shadowsocks.CipherType_UNKNOWN {
			account = serial.ToTypedMessage(&shadowsocks.Account{
				Password:   safeGetString(user, "password"),
				CipherType: ssCipherType,
			})
		} else {
			account = serial.ToTypedMessage(&shadowsocks_2022.Account{
				Key: safeGetString(user, "password"),
			})
		}
	case "hysteria":
		account = serial.ToTypedMessage(&hysteriaAccount.Account{
			Auth: safeGetString(user, "auth"),
		})
	case "masque":
		pass := safeGetString(user, "pass")
		if pass == "" {
			pass = safeGetString(user, "password")
		}
		if pass == "" {
			pass = safeGetString(user, "id")
		}
		account = serial.ToTypedMessage(&masque.Account{
			Password: pass,
		})
	case "wireguard":
		pub := safeGetString(user, "publicKey")
		if pub == "" {
			pub = safeGetString(user, "id")
		}
		pubHex, err := wgutil.KeyToHex(pub)
		if err != nil || pubHex == "" {
			return common.NewError("wireguard: invalid public key: ", pub)
		}
		psk := safeGetString(user, "preSharedKey")
		if psk == "" {
			psk = safeGetString(user, "psk")
		}
		pskHex, pskErr := wgutil.KeyToHex(psk)
		if psk != "" && pskErr != nil {
			return common.NewError("wireguard: invalid pre-shared key: ", pskErr)
		}
		allowedIPs := safeGetStringSlice(user, "allowedIPs")
		for i, aip := range allowedIPs {
			aip = strings.TrimSpace(aip)
			if aip != "" && !strings.Contains(aip, "/") {
				if strings.Contains(aip, ":") {
					allowedIPs[i] = aip + "/128"
				} else {
					allowedIPs[i] = aip + "/32"
				}
			}
		}
		if len(allowedIPs) == 0 {
			allowedIPs = []string{"10.0.0.2/32"}
		}
		keepAlive := safeGetString(user, "keepAlive")
		account = serial.ToTypedMessage(&wireguardProxy.PeerConfig{
			PublicKey:    pubHex,
			PreSharedKey: pskHex,
			AllowedIps:   allowedIPs,
			KeepAlive:    keepAlive,
		})
	default:
		return common.NewErrorf("unsupported protocol for dynamic add user: %s", Protocol)
	}

	x.mu.Lock()
	hs = x.HandlerServiceClient
	x.mu.Unlock()
	if hs == nil {
		return common.NewError("xray api is not initialized")
	}
	client := *hs

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := client.AlterInbound(ctx, &command.AlterInboundRequest{
		Tag: inboundTag,
		Operation: serial.ToTypedMessage(&command.AddUserOperation{
			User: &protocol.User{
				Email:   safeGetString(user, "email"),
				Account: account,
			},
		}),
	})
	return err
}

func (x *XrayAPI) RemoveUser(inboundTag, email string) error {
	x.mu.Lock()
	hs := x.HandlerServiceClient
	x.mu.Unlock()
	if hs == nil {
		return common.NewError("xray api is not initialized")
	}
	client := *hs

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	op := &command.RemoveUserOperation{Email: email}
	req := &command.AlterInboundRequest{
		Tag:       inboundTag,
		Operation: serial.ToTypedMessage(op),
	}

	_, err := client.AlterInbound(ctx, req)
	if err != nil {
		return fmt.Errorf("failed to remove user: %w", err)
	}

	return nil
}

func (x *XrayAPI) GetTraffic(reset bool) ([]*Traffic, []*ClientTraffic, error) {
	x.mu.Lock()
	ss := x.StatsServiceClient
	conn := x.grpcClient
	x.mu.Unlock()
	if conn == nil || ss == nil {
		return nil, nil, common.NewError("xray api is not initialized")
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*10)
	defer cancel()

	if x.StatsServiceClient == nil {
		return nil, nil, common.NewError("xray StatusServiceClient is not initialized")
	}

	resp, err := (*x.StatsServiceClient).QueryStats(ctx, &statsService.QueryStatsRequest{Reset_: reset})
	if err != nil {
		logger.Debug("Failed to query Xray stats:", err)
		return nil, nil, err
	}

	tagTrafficMap := make(map[string]*Traffic)
	emailTrafficMap := make(map[string]*ClientTraffic)

	for _, stat := range resp.GetStat() {
		if matches := trafficStatRegex.FindStringSubmatch(stat.Name); len(matches) == 4 {
			processTraffic(matches, stat.Value, tagTrafficMap)
		} else if matches := clientTrafficStatRegex.FindStringSubmatch(stat.Name); len(matches) == 3 {
			processClientTraffic(matches, stat.Value, emailTrafficMap)
		}
	}
	return mapToSlice(tagTrafficMap), mapToSlice(emailTrafficMap), nil
}

func processTraffic(matches []string, value int64, trafficMap map[string]*Traffic) {
	isInbound := matches[1] == "inbound"
	tag := matches[2]
	isDown := matches[3] == "downlink"

	if tag == "api" {
		return
	}

	traffic, ok := trafficMap[tag]
	if !ok {
		traffic = &Traffic{
			IsInbound:  isInbound,
			IsOutbound: !isInbound,
			Tag:        tag,
		}
		trafficMap[tag] = traffic
	}

	if isDown {
		traffic.Down = value
	} else {
		traffic.Up = value
	}
}

func processClientTraffic(matches []string, value int64, clientTrafficMap map[string]*ClientTraffic) {
	email := matches[1]
	isDown := matches[2] == "downlink"

	traffic, ok := clientTrafficMap[email]
	if !ok {
		traffic = &ClientTraffic{Email: email}
		clientTrafficMap[email] = traffic
	}

	if isDown {
		traffic.Down = value
	} else {
		traffic.Up = value
	}
}

func mapToSlice[T any](m map[string]*T) []*T {
	result := make([]*T, 0, len(m))
	for _, v := range m {
		result = append(result, v)
	}
	return result
}
