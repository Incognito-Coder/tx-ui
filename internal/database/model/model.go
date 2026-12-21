package model

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"x-ui/internal/util/json_util"
	"x-ui/xray"
)

type Protocol string

const (
	VMESS       Protocol = "vmess"
	VLESS       Protocol = "vless"
	Tunnel      Protocol = "tunnel"
	HTTP        Protocol = "http"
	Trojan      Protocol = "trojan"
	Shadowsocks Protocol = "shadowsocks"
	Mixed       Protocol = "mixed"
	WireGuard   Protocol = "wireguard"
	Hysteria    Protocol = "hysteria"
	Masque      Protocol = "masque"
	MTProto     Protocol = "mtproto"
	AmneziaWG   Protocol = "amneziawg"
)

type User struct {
	Id              int       `json:"id" gorm:"primaryKey;autoIncrement"`
	Username        string    `json:"username" gorm:"unique"`
	Password        string    `json:"password"`
	LoginSecret     string    `json:"loginSecret"`
	Role            string    `json:"role" gorm:"default:'admin'"`             // "admin", "staff", "viewer"
	Permissions     string    `json:"permissions" gorm:"default:'*'"`          // JSON array e.g. ["inbounds:read", "inbounds:write", ...] or "*"
	AllowedInbounds string    `json:"allowedInbounds" gorm:"default:'*'"`      // JSON array of inbound IDs e.g. [1, 2, 5] or "*"
	CanResetTraffic bool      `json:"canResetTraffic" gorm:"default:true"`     // permission to reset client traffic
	CanBackupDB     bool      `json:"canBackupDB" gorm:"default:false"`        // permission to export/backup database
	CanRestoreDB    bool      `json:"canRestoreDB" gorm:"default:false"`       // permission to import/restore database
	CanOperateXray  bool      `json:"canOperateXray" gorm:"default:false"`     // permission to stop/restart/install Xray
	CanOperateGeo   bool      `json:"canOperateGeo" gorm:"default:false"`      // permission to update geo files
	CanViewLinks    bool      `json:"canViewLinks" gorm:"default:true"`        // permission to view configs and QR codes
	Status          string    `json:"status" gorm:"default:'active'"`          // "active", "disabled"
	CreatedAt       time.Time `json:"createdAt"`
	UpdatedAt       time.Time `json:"updatedAt"`
}

func (u *User) IsAdmin() bool {
	return u != nil && (u.Role == "admin" || u.Role == "")
}

func (u *User) CanBackup() bool {
	if u == nil || u.Role == "viewer" {
		return false
	}
	if u.IsAdmin() {
		return true
	}
	return u.CanBackupDB || u.HasPermission("database:backup")
}

func (u *User) CanRestore() bool {
	if u == nil || u.Role == "viewer" {
		return false
	}
	if u.IsAdmin() {
		return true
	}
	return u.CanRestoreDB || u.HasPermission("database:restore")
}

func (u *User) CanXray() bool {
	if u == nil || u.Role == "viewer" {
		return false
	}
	if u.IsAdmin() {
		return true
	}
	return u.CanOperateXray || u.HasPermission("xray:operate")
}

func (u *User) CanGeo() bool {
	if u == nil || u.Role == "viewer" {
		return false
	}
	if u.IsAdmin() {
		return true
	}
	return u.CanOperateGeo || u.HasPermission("geofiles:update")
}

func (u *User) CanViewConfigLinks() bool {
	if u == nil {
		return false
	}
	if u.Role == "viewer" {
		return true // Viewer can view configs and QR codes of clients
	}
	if u.IsAdmin() {
		return true
	}
	return u.CanViewLinks || u.HasPermission("clients:view_links") || u.HasPermission("clients:export")
}

func matchPermission(p, perm string) bool {
	p = strings.TrimSpace(p)
	perm = strings.TrimSpace(perm)
	if p == "*" || p == perm {
		return true
	}
	if strings.HasSuffix(p, ":*") && strings.HasPrefix(perm, strings.TrimSuffix(p, "*")) {
		return true
	}
	// Action aliases: edit <-> update, write -> create/edit/update/delete
	pParts := strings.SplitN(p, ":", 2)
	permParts := strings.SplitN(perm, ":", 2)
	if len(pParts) == 2 && len(permParts) == 2 && pParts[0] == permParts[0] {
		pAct, permAct := pParts[1], permParts[1]
		if (pAct == "edit" || pAct == "update") && (permAct == "edit" || permAct == "update") {
			return true
		}
		if pAct == "write" && (permAct == "create" || permAct == "edit" || permAct == "update" || permAct == "delete") {
			return true
		}
	}
	return false
}

func (u *User) HasPermission(perm string) bool {
	if u == nil {
		return false
	}
	if u.Role == "viewer" {
		// Viewer explicitly denied for database, xray, and geofiles operations
		if strings.HasPrefix(perm, "database:") || strings.HasPrefix(perm, "xray:") || strings.HasPrefix(perm, "geofiles:") {
			return false
		}
		// Viewer explicitly allowed to view configs and QR codes
		if perm == "clients:view_links" || perm == "clients:view_qr" || perm == "clients:export" {
			return true
		}
		// Viewer has read-only access to view inbounds and clients
		return strings.HasSuffix(perm, ":read") || strings.HasSuffix(perm, ":view") || strings.HasSuffix(perm, ":get") || perm == "read"
	}
	if u.IsAdmin() || u.Permissions == "*" || u.Permissions == "" {
		return true
	}
	var perms []string
	if err := json.Unmarshal([]byte(u.Permissions), &perms); err != nil {
		// Fallback to comma-separated permissions string
		for _, p := range strings.Split(u.Permissions, ",") {
			if matchPermission(p, perm) {
				return true
			}
		}
		return false
	}
	for _, p := range perms {
		if matchPermission(p, perm) {
			return true
		}
	}
	return false
}

func (u *User) CanAccessInbound(inboundId int) bool {
	if u == nil {
		return false
	}
	trimmed := strings.TrimSpace(u.AllowedInbounds)
	if u.IsAdmin() || trimmed == "*" || trimmed == "" {
		return true
	}
	var ids []int
	if err := json.Unmarshal([]byte(trimmed), &ids); err == nil {
		for _, id := range ids {
			if id == inboundId {
				return true
			}
		}
		return false
	}
	// Fallback to comma-separated format e.g. "1, 2, 5" or "1,2,5"
	parts := strings.Split(trimmed, ",")
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if n, err := strconv.Atoi(p); err == nil {
			if n == inboundId {
				return true
			}
		}
	}
	return false
}

type Inbound struct {
	Id          int                  `json:"id" form:"id" gorm:"primaryKey;autoIncrement"`
	UserId      int                  `json:"-"`
	Up          int64                `json:"up" form:"up"`
	Down        int64                `json:"down" form:"down"`
	Total       int64                `json:"total" form:"total"`
	Remark      string               `json:"remark" form:"remark"`
	Enable      bool                 `json:"enable" form:"enable"`
	ExpiryTime  int64                `json:"expiryTime" form:"expiryTime"`
	ClientStats []xray.ClientTraffic `gorm:"foreignKey:InboundId;references:Id" json:"clientStats" form:"clientStats"`

	// config part
	Listen         string   `json:"listen" form:"listen"`
	Port           int      `json:"port" form:"port"`
	ExtraPorts     string   `json:"extraPorts" form:"extraPorts"`
	Protocol       Protocol `json:"protocol" form:"protocol"`
	Settings       string   `json:"settings" form:"settings"`
	StreamSettings string   `json:"streamSettings" form:"streamSettings"`
	Tag            string   `json:"tag" form:"tag" gorm:"unique"`
	Sniffing       string   `json:"sniffing" form:"sniffing"`

	// Sort order for UI listing. Lower numbers appear first.
	Sort int `json:"sort" form:"sort" gorm:"column:sort;default:0"`

	// NodeId links this inbound to a remote Node (0 = local panel server).
	NodeId int `json:"nodeId" form:"nodeId" gorm:"column:node_id;default:0;index"`
}

// Node represents an external TX-UI Xray node controlled remotely by this panel.
type Node struct {
	Id                 int     `json:"id"                 form:"id"                 gorm:"primaryKey;autoIncrement"`
	Name               string  `json:"name"               form:"name"`
	Address            string  `json:"address"            form:"address"`
	Port               int     `json:"port"               form:"port"               gorm:"default:62050"`
	Token              string  `json:"token"              form:"token"`
	Certificate        string  `json:"certificate"        form:"certificate"`
	PrivateKey         string  `json:"-"                  form:"privateKey"`
	UsageCoefficient   float64 `json:"usageCoefficient"   form:"usageCoefficient"   gorm:"default:1"`
	Enable             bool    `json:"enable"             form:"enable"             gorm:"default:true"`
	UsePanelTemplate   bool    `json:"usePanelTemplate"   form:"usePanelTemplate"   gorm:"default:false"`
	XrayConfigTemplate string  `json:"xrayConfigTemplate" form:"xrayConfigTemplate"`
	Status             string  `json:"status"             gorm:"default:'offline'"`
	StatusMessage      string  `json:"statusMessage"`
	XrayVersion        string  `json:"xrayVersion"`
	Version            string  `json:"version"`
	Up                 int64   `json:"up"                 gorm:"default:0"`
	Down               int64   `json:"down"               gorm:"default:0"`
	OnlineCount        int     `json:"onlineCount"        gorm:"default:0"`
	CpuUsage           float64 `json:"cpuUsage"           gorm:"default:0"`
	MemUsed            uint64  `json:"memUsed"            gorm:"default:0"`
	MemTotal           uint64  `json:"memTotal"           gorm:"default:0"`
	Uptime             uint64  `json:"uptime"             gorm:"default:0"`
	PingMs             int64   `json:"pingMs"             gorm:"default:0"`
	LastSeen           int64   `json:"lastSeen"           gorm:"default:0"`
	CreatedAt          int64   `json:"createdAt"`
	UpdatedAt          int64   `json:"updatedAt"`
}

type OutboundTraffics struct {
	Id    int    `json:"id" form:"id" gorm:"primaryKey;autoIncrement"`
	Tag   string `json:"tag" form:"tag" gorm:"unique"`
	Up    int64  `json:"up" form:"up" gorm:"default:0"`
	Down  int64  `json:"down" form:"down" gorm:"default:0"`
	Total int64  `json:"total" form:"total" gorm:"default:0"`
}

type InboundClientIps struct {
	Id          int    `json:"id" gorm:"primaryKey;autoIncrement"`
	ClientEmail string `json:"clientEmail" form:"clientEmail" gorm:"unique"`
	Ips         string `json:"ips" form:"ips"`
}

type HistoryOfSeeders struct {
	Id         int    `json:"id" gorm:"primaryKey;autoIncrement"`
	SeederName string `json:"seederName"`
}

func (i *Inbound) GenXrayInboundConfig() *xray.InboundConfig {
	listen := i.Listen
	if listen == "" {
		listen = "0.0.0.0"
	}
	listen = fmt.Sprintf("\"%v\"", listen)
	settings := i.Settings
	if i.Protocol == WireGuard {
		settings = wireguardClientsAsPeers(settings)
	} else if i.Protocol == Masque {
		settings = masqueSettingsNormalize(settings)
	}
	streamSettings := i.StreamSettings
	if streamSettings != "" {
		var stream map[string]any
		if err := json.Unmarshal([]byte(streamSettings), &stream); err == nil && stream != nil {
			if xray.TakeUDPHop(stream) != nil {
				if b, err := json.Marshal(stream); err == nil {
					streamSettings = string(b)
				}
			}
		}
	}
	proto := string(i.Protocol)
	if proto == "dokodemo-door" {
		proto = "tunnel"
	}
	port := strconv.Itoa(i.Port)
	if extra := strings.TrimSpace(i.ExtraPorts); extra != "" {
		port = strconv.Quote(port + "," + extra)
	}
	return &xray.InboundConfig{
		Listen:         json_util.RawMessage(listen),
		Port:           json_util.RawMessage(port),
		Protocol:       proto,
		Settings:       json_util.RawMessage(settings),
		StreamSettings: json_util.RawMessage(streamSettings),
		Tag:            i.Tag,
		Sniffing:       json_util.RawMessage(i.Sniffing),
	}
}

// CanAddClient returns true if the inbound protocol supports adding individual multi-user clients.
// Protocols like tunnel, http, mixed (socks), tun, or single-user shadowsocks do not accept clients.
func (i *Inbound) CanAddClient() bool {
	switch i.Protocol {
	case VMESS, VLESS, Trojan, WireGuard, Hysteria, Masque, MTProto, AmneziaWG:
		return true
	case Shadowsocks:
		if i.Settings == "" {
			return false
		}
		var settings map[string]interface{}
		if err := json.Unmarshal([]byte(i.Settings), &settings); err != nil {
			return false
		}
		if method, ok := settings["method"].(string); ok {
			if xray.Shadowsocks2022KeyLength(method) > 0 {
				return true
			}
		}
		if rawClients, ok := settings["clients"]; ok && rawClients != nil {
			if list, ok := rawClients.([]interface{}); ok && len(list) > 0 {
				return true
			}
		}
		return false
	default:
		return false
	}
}

func wireguardClientsAsPeers(settings string) string {
	var raw map[string]any
	if err := json.Unmarshal([]byte(settings), &raw); err != nil {
		return settings
	}

	// Normalize server address as []string
	if addr, ok := raw["address"]; ok && addr != nil {
		switch a := addr.(type) {
		case []string:
			if len(a) > 0 {
				raw["address"] = a
			} else {
				raw["address"] = []string{"10.0.0.1/24"}
			}
		case []any:
			arr := make([]string, 0, len(a))
			for _, item := range a {
				if s, ok := item.(string); ok && s != "" {
					arr = append(arr, s)
				}
			}
			if len(arr) > 0 {
				raw["address"] = arr
			} else {
				raw["address"] = []string{"10.0.0.1/24"}
			}
		case string:
			if a != "" {
				raw["address"] = []string{a}
			} else {
				raw["address"] = []string{"10.0.0.1/24"}
			}
		default:
			raw["address"] = []string{"10.0.0.1/24"}
		}
	} else {
		raw["address"] = []string{"10.0.0.1/24"}
	}

	if sec, ok := raw["privateKey"].(string); ok && sec != "" {
		if rawSec, ok2 := raw["secretKey"].(string); !ok2 || rawSec == "" {
			raw["secretKey"] = sec
		}
	}

	clients, ok := raw["clients"]
	if !ok || clients == nil {
		clients = raw["peers"]
	}
	if clientList, isList := clients.([]any); isList && len(clientList) == 0 {
		if peers, ok := raw["peers"].([]any); ok && len(peers) > 0 {
			clients = peers
		}
	}
	if clientList, isList := clients.([]any); isList {
		var peers []any
		for _, clientItem := range clientList {
			c, isMap := clientItem.(map[string]any)
			if !isMap {
				continue
			}
			if enable, ok := c["enable"].(bool); ok && !enable {
				continue
			}
			peer := map[string]any{}
			for k, v := range c {
				peer[k] = v
			}
			if psk, ok := c["psk"].(string); ok && psk != "" {
				peer["preSharedKey"] = psk
				peer["psk"] = psk
			} else if psk, ok := c["preSharedKey"].(string); ok && psk != "" {
				peer["preSharedKey"] = psk
				peer["psk"] = psk
			}
			if pubKey, ok := c["publicKey"].(string); ok && pubKey != "" {
				peer["publicKey"] = pubKey
			} else if id, ok := c["id"].(string); ok && id != "" {
				peer["publicKey"] = id
			}

			// Normalize AllowedIPs to always include CIDR prefix (/32 or /128)
			var rawIPs []string
			if v, ok := c["allowedIPs"]; ok && v != nil {
				switch a := v.(type) {
				case []string:
					rawIPs = a
				case []any:
					for _, item := range a {
						if s, ok := item.(string); ok && s != "" {
							rawIPs = append(rawIPs, s)
						}
					}
				case string:
					if a != "" {
						for _, part := range strings.Split(a, ",") {
							if trimmed := strings.TrimSpace(part); trimmed != "" {
								rawIPs = append(rawIPs, trimmed)
							}
						}
					}
				}
			}
			var normalizedIPs []string
			for _, ip := range rawIPs {
				ip = strings.TrimSpace(ip)
				if ip == "" {
					continue
				}
				if !strings.Contains(ip, "/") {
					if strings.Contains(ip, ":") {
						ip += "/128"
					} else {
						ip += "/32"
					}
				}
				normalizedIPs = append(normalizedIPs, ip)
			}
			if len(normalizedIPs) > 0 {
				peer["allowedIPs"] = normalizedIPs
			} else {
				peer["allowedIPs"] = []string{fmt.Sprintf("10.0.0.%d/32", len(peers)+2)}
			}
			peers = append(peers, peer)
		}
		raw["peers"] = peers
	}
	delete(raw, "clients")
	converted, err := json.Marshal(raw)
	if err != nil {
		return settings
	}
	return string(converted)
}

func masqueSettingsNormalize(settings string) string {
	var raw map[string]any
	if err := json.Unmarshal([]byte(settings), &raw); err != nil {
		return settings
	}
	if addr, ok := raw["address"]; ok && addr != nil {
		switch a := addr.(type) {
		case []string:
			raw["address"] = a
		case []any:
			arr := make([]string, 0, len(a))
			for _, item := range a {
				if s, ok := item.(string); ok && s != "" {
					arr = append(arr, s)
				}
			}
			if len(arr) > 0 {
				raw["address"] = arr
			} else {
				raw["address"] = []string{"10.13.0.1/24"}
			}
		case string:
			if a != "" {
				raw["address"] = []string{a}
			} else {
				raw["address"] = []string{"10.13.0.1/24"}
			}
		default:
			raw["address"] = []string{"10.13.0.1/24"}
		}
	} else {
		raw["address"] = []string{"10.13.0.1/24"}
	}

	clients, ok := raw["clients"]
	if !ok {
		clients = raw["users"]
	}
	if clientList, isList := clients.([]any); isList {
		var finalUsers []any
		for _, clientItem := range clientList {
			c, isMap := clientItem.(map[string]any)
			if !isMap {
				continue
			}
			if enable, ok := c["enable"].(bool); ok && !enable {
				continue
			}
			user := map[string]any{}
			if email, ok := c["email"].(string); ok && email != "" {
				user["email"] = email
			}
			pass := ""
			if p, ok := c["pass"].(string); ok && p != "" {
				pass = p
			} else if p, ok := c["password"].(string); ok && p != "" {
				pass = p
			} else if p, ok := c["id"].(string); ok && p != "" {
				pass = p
			}
			user["pass"] = pass
			if level, ok := c["level"].(float64); ok {
				user["level"] = uint32(level)
			}
			finalUsers = append(finalUsers, user)
		}
		raw["clients"] = finalUsers
		delete(raw, "users")
	}

	if mtu, ok := raw["mtu"].(float64); !ok || mtu == 0 {
		raw["mtu"] = 1500
	}

	result, err := json.Marshal(raw)
	if err != nil {
		return settings
	}
	return string(result)
}

type Setting struct {
	Id    int    `json:"id" form:"id" gorm:"primaryKey;autoIncrement"`
	Key   string `json:"key" form:"key"`
	Value string `json:"value" form:"value"`
}

type ClientReverse struct {
	Tag      string `json:"tag"`
	Sniffing string `json:"sniffing" omitEmpty:"true"`
}

type Client struct {
	ID         string         `json:"id,omitempty"`
	Security   string         `json:"security"`
	Password   string         `json:"password,omitempty"` // Client password
	SSPassword string         `json:"ssPassword,omitempty"` // Shadowsocks password / key
	MasquePass string         `json:"masquePass,omitempty"` // MASQUE password
	Pass       string         `json:"pass,omitempty"`     // MASQUE password
	Flow       string         `json:"flow,omitempty"`     // Flow control (XTLS)
	Auth       string         `json:"auth,omitempty"`     // Auth password (Hysteria)
	PublicKey  string         `json:"publicKey,omitempty"`  // WireGuard Public Key
	PrivateKey string         `json:"privateKey,omitempty"` // WireGuard Private Key
	AllowedIPs []string       `json:"allowedIPs,omitempty"` // WireGuard Allowed IPs
	Psk            string         `json:"psk,omitempty"`        // WireGuard Preshared Key
	PreSharedKey   string         `json:"preSharedKey,omitempty"` // WireGuard / AmneziaWG Preshared Key
	ForwardedPorts string         `json:"forwardedPorts,omitempty"` // AmneziaWG forwarded ports
	Secret         string         `json:"secret,omitempty"`     // MTProto FakeTLS secret
	AdTag          string         `json:"adTag,omitempty"`      // MTProto AdTag
	KeepAlive      int            `json:"keepAlive,omitempty"`  // WireGuard KeepAlive
	Reverse        *ClientReverse `json:"reverse" omitEmpty:"true"`
	Email          string         `json:"email"`
	LimitIP        int            `json:"limitIp"`
	TotalGB        int64          `json:"totalGB" form:"totalGB"`
	ExpiryTime     int64          `json:"expiryTime" form:"expiryTime"`
	Enable         bool           `json:"enable" form:"enable"`
	TgID           int64          `json:"tgId" form:"tgId"`
	SubID          string         `json:"subId" form:"subId"`
	Comment        string         `json:"comment" form:"comment"`
	Reset          int            `json:"reset" form:"reset"`
}

func (c *Client) KeepAliveSeconds() int {
	if c == nil {
		return 0
	}
	return c.KeepAlive
}

type VLESSSettings struct {
	Clients    []Client `json:"clients"`
	Decryption string   `json:"decryption"`
	Encryption string   `json:"encryption"`
	Fallbacks  []any    `json:"fallbacks"`
}

// NodeClient is the shared, protocol-agnostic client identity.
type NodeClient struct {
	Id             int    `json:"id"             form:"id"             gorm:"primaryKey;autoIncrement"`
	Email          string `json:"email"          form:"email"          gorm:"uniqueIndex"`
	SubID          string `json:"subId"          form:"subId"          gorm:"uniqueIndex"`
	UUID           string `json:"uuid"           form:"uuid"           gorm:"column:uuid"` // for vmess/vless
	Password       string `json:"password"       form:"password"`                          // for trojan
	SSPassword     string `json:"ssPassword"     form:"ssPassword"`                        // for shadowsocks
	MasquePass     string `json:"masquePass"     form:"masquePass"`                        // for masque
	Auth           string `json:"auth"           form:"auth"`                              // for hysteria
	Secret         string `json:"secret"         form:"secret"`                            // for mtproto
	AdTag          string `json:"adTag"          form:"adTag"`                             // for mtproto
	PreSharedKey   string `json:"preSharedKey"   form:"preSharedKey"`                      // for wireguard/amneziawg
	Psk            string `json:"psk,omitempty"  form:"psk"            gorm:"-"`           // alias for PreSharedKey
	PublicKey      string `json:"publicKey"      form:"publicKey"`                         // for wireguard/amneziawg
	PrivateKey     string `json:"privateKey"     form:"privateKey"`                        // for wireguard/amneziawg
	ForwardedPorts string `json:"forwardedPorts" form:"forwardedPorts"`                   // for amneziawg
	Security       string `json:"security"       form:"security"`
	Flow       string `json:"flow"       form:"flow"` // global flow default; per-link override wins
	TotalGB    int64  `json:"totalGB"    form:"totalGB"`
	ExpiryTime int64  `json:"expiryTime" form:"expiryTime"`
	LimitIP    int    `json:"limitIp"    form:"limitIp"`
	TgID       int64  `json:"tgId"       form:"tgId"`
	Enable     bool   `json:"enable"     form:"enable"     gorm:"default:true"`
	Reset      int    `json:"reset"      form:"reset"` // auto-reset interval in days (0 = off)
	Comment    string `json:"comment"    form:"comment"`

	// Device & Subscription metadata captured from subscription requests
	DeviceModel   string `json:"deviceModel"   form:"deviceModel"`
	DeviceHWID    string `json:"deviceHwid"    form:"deviceHwid"`
	LastSubTime   int64  `json:"lastSubTime"   form:"lastSubTime"`
	LastSubIP     string `json:"lastSubIP"     form:"lastSubIP"`
	LastUserAgent string `json:"lastUserAgent" form:"lastUserAgent"`
	LastClientApp string `json:"lastClientApp" form:"lastClientApp"`
	LastOS        string `json:"lastOS"        form:"lastOS"`
}

// NodeClientLink joins a NodeClient to an Inbound, with optional per-link overrides.
type NodeClientLink struct {
	Id           int    `json:"id"           gorm:"primaryKey;autoIncrement"`
	NodeClientId int    `json:"nodeClientId" gorm:"uniqueIndex:idx_nc_inbound"`
	InboundId    int    `json:"inboundId"    gorm:"uniqueIndex:idx_nc_inbound"`
	Flow         string `json:"flow"` // per-link flow override (empty = use NodeClient.Flow)
}

// ClientDevice tracks devices that have accessed a client's subscription.
type ClientDevice struct {
	Id           int    `json:"id"           gorm:"primaryKey;autoIncrement"`
	NodeClientId int    `json:"nodeClientId" gorm:"index"`
	SubID        string `json:"subId"        gorm:"index"`
	ClientEmail  string `json:"clientEmail"  gorm:"index"`
	HWID         string `json:"hwid"         gorm:"index"`
	Model        string `json:"model"`
	OS           string `json:"os"`
	ClientApp    string `json:"clientApp"`
	UserAgent    string `json:"userAgent"`
	IP           string `json:"ip"`
	LastSeen     int64  `json:"lastSeen"`
	CreatedAt    int64  `json:"createdAt"`
}

// GenerateFakeTLSSecret builds an MTProto FakeTLS secret for the given domain:
// the "ee" FakeTLS marker, 16 random bytes, then the domain encoded as hex.
func GenerateFakeTLSSecret(domain string) string {
	if domain == "" {
		domain = "google.com"
	}
	return "ee" + mtprotoRandomMiddle() + hex.EncodeToString([]byte(domain))
}

// IsValidMtprotoSecret reports whether secret is a well-formed FakeTLS MTProto secret.
// FakeTLS secrets begin with "ee" (or "dd") followed by at least 16 hex bytes and domain hex,
// or represent a base64-encoded secret of sufficient length. Trojan/alphanumeric passwords return false.
func IsValidMtprotoSecret(secret string) bool {
	secret = strings.TrimSpace(secret)
	if secret == "" {
		return false
	}
	if strings.HasPrefix(secret, "ee") || strings.HasPrefix(secret, "dd") {
		if len(secret) < 34 {
			return false
		}
		_, err := hex.DecodeString(secret)
		return err == nil
	}
	if len(secret) >= 22 {
		if b, err := base64.StdEncoding.DecodeString(secret); err == nil && len(b) >= 17 {
			return true
		}
		if b, err := base64.RawStdEncoding.DecodeString(secret); err == nil && len(b) >= 17 {
			return true
		}
	}
	return false
}

// EnsureMtprotoSecret guarantees a valid FakeTLS secret is returned. If the provided
// secret is not a valid FakeTLS secret (such as a Trojan password or arbitrary text),
// a fresh valid FakeTLS secret is generated.
func EnsureMtprotoSecret(secret string, domain string) string {
	if IsValidMtprotoSecret(secret) {
		return strings.TrimSpace(secret)
	}
	return GenerateFakeTLSSecret(domain)
}

func mtprotoRandomMiddle() string {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		panic(fmt.Errorf("mtproto: crypto/rand read failed: %w", err))
	}
	return hex.EncodeToString(buf)
}

func mtprotoSecretMiddle(secret string) string {
	s := secret
	if strings.HasPrefix(s, "ee") || strings.HasPrefix(s, "dd") {
		s = s[2:]
	}
	if len(s) >= 32 {
		mid := s[:32]
		if _, err := hex.DecodeString(mid); err == nil {
			return mid
		}
	}
	return mtprotoRandomMiddle()
}

// ValidMtprotoAdTag reports whether a Telegram advertising tag from
// @MTProxybot is well-formed: exactly 16 bytes as 32 hex characters.
func ValidMtprotoAdTag(tag string) bool {
	if len(tag) != 32 {
		return false
	}
	_, err := hex.DecodeString(tag)
	return err == nil
}

// StripMtprotoInboundSecret removes the vestigial inbound-level `secret` from an
// mtproto inbound's settings JSON.
func StripMtprotoInboundSecret(settings string) (string, bool) {
	if settings == "" {
		return settings, false
	}
	var parsed map[string]any
	if err := json.Unmarshal([]byte(settings), &parsed); err != nil {
		return settings, false
	}
	if _, ok := parsed["secret"]; !ok {
		return settings, false
	}
	delete(parsed, "secret")
	out, err := json.MarshalIndent(parsed, "", "  ")
	if err != nil {
		return settings, false
	}
	return string(out), true
}

// StripMtprotoInboundAdTag drops the dead inbound-level `adTag`.
func StripMtprotoInboundAdTag(settings string) (string, bool) {
	if settings == "" {
		return settings, false
	}
	var parsed map[string]any
	if err := json.Unmarshal([]byte(settings), &parsed); err != nil {
		return settings, false
	}
	if _, ok := parsed["adTag"]; !ok {
		return settings, false
	}
	delete(parsed, "adTag")
	out, err := json.MarshalIndent(parsed, "", "  ")
	if err != nil {
		return settings, false
	}
	return string(out), true
}

func mtprotoSecretDomain(secret string) string {
	s := secret
	if strings.HasPrefix(s, "ee") || strings.HasPrefix(s, "dd") {
		s = s[2:]
	}
	if len(s) <= 32 {
		return ""
	}
	decoded, err := hex.DecodeString(s[32:])
	if err != nil || len(decoded) == 0 {
		return ""
	}
	return string(decoded)
}

// HealMtprotoClientSecrets normalises every client's FakeTLS secret in an
// mtproto inbound's settings JSON.
func HealMtprotoClientSecrets(settings string) (string, bool) {
	if settings == "" {
		return settings, false
	}
	var parsed map[string]any
	if err := json.Unmarshal([]byte(settings), &parsed); err != nil {
		return settings, false
	}
	clients, ok := parsed["clients"].([]any)
	if !ok || len(clients) == 0 {
		return settings, false
	}
	defaultDomain, _ := parsed["fakeTlsDomain"].(string)
	defaultDomain = strings.TrimSpace(defaultDomain)
	changed := false
	for _, raw := range clients {
		client, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		secret, _ := client["secret"].(string)
		domain := mtprotoSecretDomain(secret)
		if domain == "" {
			domain = defaultDomain
		}
		if domain == "" {
			continue
		}
		expected := "ee" + mtprotoSecretMiddle(secret) + hex.EncodeToString([]byte(domain))
		if secret != expected {
			client["secret"] = expected
			changed = true
		}
	}
	if !changed {
		return settings, false
	}
	out, err := json.MarshalIndent(parsed, "", "  ")
	if err != nil {
		return settings, false
	}
	return string(out), true
}

