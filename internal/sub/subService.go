package sub

import (
	"crypto/ecdh"
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"x-ui/internal/amneziawg"
	"x-ui/internal/database"
	"x-ui/internal/database/model"
	"x-ui/internal/logger"
	"x-ui/internal/util/common"
	"x-ui/internal/util/random"
	"x-ui/internal/util/wireguard"
	"x-ui/internal/web/service"
	"x-ui/xray"

	"github.com/goccy/go-json"
	"gorm.io/gorm"
)

type SubService struct {
	address           string
	showInfo          bool
	remarkModel       string
	datepicker        string
	inboundService    service.InboundService
	settingService    service.SettingService
	nodeClientService service.NodeClientService
}

func NewSubService(showInfo bool, remarkModel string) *SubService {
	return &SubService{
		showInfo:    showInfo,
		remarkModel: remarkModel,
	}
}

func (s *SubService) cloneWith(remarkModel string, datepicker string) *SubService {
	return &SubService{
		address:     s.address,
		showInfo:    s.showInfo,
		remarkModel: remarkModel,
		datepicker:  datepicker,
	}
}

func (s *SubService) getNodeHostMap() map[int]string {
	nodeHosts := make(map[int]string)
	var nodes []model.Node
	if err := database.GetDB().Select("id, address").Find(&nodes).Error; err == nil {
		for _, n := range nodes {
			if n.Id > 0 && strings.TrimSpace(n.Address) != "" {
				nodeHosts[n.Id] = strings.TrimSpace(n.Address)
			}
		}
	}
	return nodeHosts
}

func (s *SubService) resolveInboundAddress(inbound *model.Inbound, baseHost string, nodeHosts map[int]string) string {
	if inbound != nil && inbound.NodeId > 0 {
		if nodeHosts != nil {
			if addr := strings.TrimSpace(nodeHosts[inbound.NodeId]); addr != "" {
				return addr
			}
		}
		var n model.Node
		if err := database.GetDB().Select("id, address").First(&n, inbound.NodeId).Error; err == nil && strings.TrimSpace(n.Address) != "" {
			return strings.TrimSpace(n.Address)
		}
	}
	return baseHost
}

func (s *SubService) GetSubs(subId string, host string) ([]string, string, []string, error) {
	var result []string
	var header string
	var traffic xray.ClientTraffic
	var clientTraffics []xray.ClientTraffic
	var emails []string

	inbounds, err := s.getInboundsBySubId(subId)
	if err != nil {
		return nil, "", nil, err
	}

	if len(inbounds) == 0 {
		return nil, "", nil, common.NewError("No inbounds found with ", subId)
	}

	remarkModel := s.remarkModel
	if remarkModel == "" {
		remarkModel, _ = s.settingService.GetRemarkModel()
		if remarkModel == "" {
			remarkModel = "-ieo"
		}
	}
	datepicker, err := s.settingService.GetDatepicker()
	if err != nil {
		datepicker = "gregorian"
	}
	nodeHosts := s.getNodeHostMap()

	clientsByInbound := make([][]model.Client, len(inbounds))
	for i, inbound := range inbounds {
		clients, err := s.getClients(inbound)
		if err != nil {
			logger.Error("SubService - GetClients: Unable to get clients from inbound")
		}
		clientsByInbound[i] = clients
	}
	clientTrafficByInboundEmail := s.loadSubscriptionClientTraffics(inbounds, clientsByInbound, subId)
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

	for inboundIndex, inbound := range inbounds {
		clients := clientsByInbound[inboundIndex]
		if len(clients) == 0 {
			continue
		}
		if len(inbound.Listen) > 0 && inbound.Listen[0] == '@' {
			listen, port, streamSettings, err := s.getFallbackMaster(inbound.Listen, inbound.StreamSettings)
			if err == nil {
				inbound.Listen = listen
				inbound.Port = port
				inbound.StreamSettings = streamSettings
			}
		}
		localSvc := s.cloneWith(remarkModel, datepicker)
		localSvc.address = localSvc.resolveInboundAddress(inbound, host, nodeHosts)

		for _, client := range clients {
			if client.SubID == subId {
				link := localSvc.getLink(inbound, client.Email, client)
				if link != "" {
					result = append(result, link)
				}
				clientTraffics = append(clientTraffics, localSvc.getClientTraffics(clientTrafficByInboundEmail, inbound.Id, client.Email))
				emails = append(emails, client.Email)
			}
		}
	}

	// Prepare statistics
	traffic = s.prepareSubscriptionTraffic(subId, clientTraffics)
	header = fmt.Sprintf("upload=%d; download=%d; total=%d; expire=%d", traffic.Up, traffic.Down, traffic.Total, traffic.ExpiryTime/1000)
	return result, header, emails, nil
}

func (s *SubService) prepareSubscriptionTraffic(subId string, clientTraffics []xray.ClientTraffic) xray.ClientTraffic {
	var traffic xray.ClientTraffic
	db := database.GetDB()
	var nodeClients []model.NodeClient
	if db != nil && db.Where("sub_id = ?", subId).Find(&nodeClients).Error == nil && len(nodeClients) > 0 {
		ids := make([]int, 0, len(nodeClients))
		var maxTotal, maxExpiry int64
		for _, nc := range nodeClients {
			ids = append(ids, nc.Id)
			if nc.TotalGB > maxTotal {
				maxTotal = nc.TotalGB
			}
			if nc.ExpiryTime > maxExpiry {
				maxExpiry = nc.ExpiryTime
			}
		}
		var rows []xray.ClientTraffic
		db.Where("node_client_id IN ?", ids).Find(&rows)
		var maxUp, maxDown int64
		for _, r := range rows {
			if r.Up+r.Down > maxUp+maxDown {
				maxUp = r.Up
				maxDown = r.Down
			}
		}
		traffic.Up = maxUp
		traffic.Down = maxDown
		traffic.Total = maxTotal
		traffic.ExpiryTime = maxExpiry
		return traffic
	}

	if len(clientTraffics) == 0 {
		return traffic
	}

	// Check if all clientTraffics have identical non-zero Total (shared quota across inbounds)
	isSameTotal := true
	firstTotal := clientTraffics[0].Total
	for _, ct := range clientTraffics {
		if ct.Total != firstTotal {
			isSameTotal = false
			break
		}
	}

	allSameEmail := true
	firstEmail := clientTraffics[0].Email
	for _, ct := range clientTraffics {
		if ct.Email == "" || ct.Email != firstEmail {
			allSameEmail = false
			break
		}
	}

	for index, clientTraffic := range clientTraffics {
		if index == 0 {
			traffic.Up = clientTraffic.Up
			traffic.Down = clientTraffic.Down
			traffic.Total = clientTraffic.Total
			if clientTraffic.ExpiryTime > 0 {
				traffic.ExpiryTime = clientTraffic.ExpiryTime
			}
		} else {
			if !allSameEmail {
				traffic.Up += clientTraffic.Up
				traffic.Down += clientTraffic.Down
			} else {
				if clientTraffic.Up+clientTraffic.Down > traffic.Up+traffic.Down {
					traffic.Up = clientTraffic.Up
					traffic.Down = clientTraffic.Down
				}
			}

			if !isSameTotal {
				if traffic.Total == 0 || clientTraffic.Total == 0 {
					traffic.Total = 0
				} else {
					traffic.Total += clientTraffic.Total
				}
			}
			if clientTraffic.ExpiryTime != traffic.ExpiryTime {
				traffic.ExpiryTime = 0
			}
		}
	}

	return traffic
}

var subSupportedProtocols = []string{"vmess", "vless", "trojan", "shadowsocks", "hysteria", "wireguard", "masque", "mtproto", "amneziawg"}

func extractSubInboundClients(settingsJSON string) []model.Client {
	if strings.TrimSpace(settingsJSON) == "" {
		return nil
	}
	var settings map[string]json.RawMessage
	if err := json.Unmarshal([]byte(settingsJSON), &settings); err != nil {
		return nil
	}
	var out []model.Client
	for _, key := range []string{"clients", "users", "peers"} {
		raw, ok := settings[key]
		if !ok || len(raw) == 0 || string(raw) == "null" {
			continue
		}
		var list []model.Client
		if err := json.Unmarshal(raw, &list); err == nil && len(list) > 0 {
			out = append(out, list...)
		}
	}
	return out
}

func (s *SubService) findInbounds(matchSub bool, value string, onlyEnabled bool) ([]*model.Inbound, error) {
	db := database.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database is not initialized")
	}

	query := db.Model(&model.Inbound{}).Where("protocol IN ?", subSupportedProtocols)
	if onlyEnabled {
		query = query.Where("enable = ?", true)
	}
	var candidates []*model.Inbound
	if err := query.Find(&candidates).Error; err != nil {
		return nil, err
	}

	linkedIDs := make(map[int]struct{})
	linkQuery := db.Model(&model.NodeClientLink{}).
		Select("DISTINCT node_client_links.inbound_id").
		Joins("JOIN node_clients ON node_clients.id = node_client_links.node_client_id")
	if matchSub {
		linkQuery = linkQuery.Where("node_clients.sub_id = ?", value)
	} else {
		linkQuery = linkQuery.Where("LOWER(node_clients.email) = LOWER(?)", value)
	}
	var ids []int
	if err := linkQuery.Pluck("node_client_links.inbound_id", &ids).Error; err == nil {
		for _, id := range ids {
			linkedIDs[id] = struct{}{}
		}
	}

	var matched []*model.Inbound
	for _, inbound := range candidates {
		if inbound == nil {
			continue
		}
		if _, ok := linkedIDs[inbound.Id]; ok {
			matched = append(matched, inbound)
			continue
		}
		for _, c := range extractSubInboundClients(inbound.Settings) {
			if matchSub {
				if c.SubID == value {
					matched = append(matched, inbound)
					break
				}
			} else if strings.EqualFold(c.Email, value) {
				matched = append(matched, inbound)
				break
			}
		}
	}
	return matched, nil
}

func (s *SubService) getInboundsBySubId(subId string) ([]*model.Inbound, error) {
	return s.findInbounds(true, subId, true)
}

func (s *SubService) getInboundsByEmail(email string) ([]*model.Inbound, error) {
	inbounds, err := s.findInbounds(false, email, true)
	if err != nil {
		return nil, err
	}
	if len(inbounds) == 0 {
		if allMatched, fallbackErr := s.findInbounds(false, email, false); fallbackErr == nil {
			inbounds = allMatched
		}
	}
	s.loadClientTrafficForEmail(inbounds, email)
	return inbounds, nil
}

func (s *SubService) loadClientTrafficForEmail(inbounds []*model.Inbound, email string) {
	if len(inbounds) == 0 {
		return
	}
	db := database.GetDB()
	if db == nil {
		return
	}

	inboundIDs := make([]int, 0, len(inbounds))
	for _, inbound := range inbounds {
		inboundIDs = append(inboundIDs, inbound.Id)
	}
	var rows []xray.ClientTraffic
	if err := db.Model(&xray.ClientTraffic{}).
		Where("inbound_id IN ? AND LOWER(email) = LOWER(?)", inboundIDs, email).
		Find(&rows).Error; err != nil {
		logger.Warningf("SubService - loading traffic for email failed: %v", err)
		return
	}
	trafficByInbound := make(map[int][]xray.ClientTraffic, len(rows))
	for _, row := range rows {
		trafficByInbound[row.InboundId] = append(trafficByInbound[row.InboundId], row)
	}
	for _, inbound := range inbounds {
		inbound.ClientStats = trafficByInbound[inbound.Id]
	}
}

func (s *SubService) GetConfigLinksByEmail(email string) (string, []string, error) {
	email = strings.TrimSpace(email)
	if email == "" {
		return "", nil, errors.New("empty email")
	}

	// 1. Resolve host / address
	subDomain, _ := s.settingService.GetSubDomain()
	if subDomain == "" {
		subDomain, _ = s.settingService.GetWebDomain()
	}
	if subDomain == "" {
		status := (&service.ServerService{}).GetStatus(nil)
		if status != nil && status.PublicIP.IPv4 != "" {
			subDomain = status.PublicIP.IPv4
		} else {
			subDomain, _ = os.Hostname()
		}
	}
	if strings.Contains(subDomain, "://") {
		if u, err := url.Parse(subDomain); err == nil {
			subDomain = u.Hostname()
		}
	} else if host, _, err := net.SplitHostPort(subDomain); err == nil {
		subDomain = host
	}
	baseHost := strings.TrimSpace(subDomain)

	// 2. Set remark model and datepicker
	remarkModel, err := s.settingService.GetRemarkModel()
	if err != nil || remarkModel == "" {
		remarkModel = "-ieo"
	}
	datepicker, _ := s.settingService.GetDatepicker()
	if datepicker == "" {
		datepicker = "gregorian"
	}

	// 3. Find client canonical email and subId (if any)
	canonicalEmail := email
	subId := ""
	_, client, err := s.inboundService.GetClientByEmail(email)
	if err == nil && client != nil {
		canonicalEmail = client.Email
		subId = client.SubID
	} else {
		if nc, err := s.nodeClientService.GetByEmail(email); err == nil && nc != nil {
			canonicalEmail = nc.Email
			subId = nc.SubID
		}
	}

	// 4. Collect inbounds for this client
	var inbounds []*model.Inbound
	inboundMap := make(map[int]*model.Inbound)

	if subId != "" {
		subInbounds, _ := s.getInboundsBySubId(subId)
		for _, ib := range subInbounds {
			inboundMap[ib.Id] = ib
		}
	}
	emailInbounds, _ := s.getInboundsByEmail(canonicalEmail)
	for _, ib := range emailInbounds {
		inboundMap[ib.Id] = ib
	}

	for _, ib := range inboundMap {
		inbounds = append(inbounds, ib)
	}

	var result []string

	// 5. If subscription is enabled and client has subId, include subscription link
	subEnable, _ := s.settingService.GetSubEnable()
	if subEnable && subId != "" {
		subURI := ""
		subPort, _ := s.settingService.GetSubPort()
		subPath, _ := s.settingService.GetSubPath()
		subKeyFile, _ := s.settingService.GetSubKeyFile()
		subCertFile, _ := s.settingService.GetSubCertFile()
		subTLS := subKeyFile != "" && subCertFile != ""
		domain := baseHost
		if subTLS {
			subURI = "https://"
		} else {
			subURI = "http://"
		}
		if (subPort == 443 && subTLS) || (subPort == 80 && !subTLS) {
			subURI += domain
		} else {
			subURI += fmt.Sprintf("%s:%d", domain, subPort)
		}
		if !strings.HasPrefix(subPath, "/") {
			subPath = "/" + subPath
		}
		if !strings.HasSuffix(subPath, "/") {
			subPath = subPath + "/"
		}
		result = append(result, subURI+subPath+subId)
	}

	// 6. Generate direct proxy links for each inbound (resolving remote Node address if NodeId > 0)
	nodeHosts := s.getNodeHostMap()
	for _, inbound := range inbounds {
		clients, err := s.getClients(inbound)
		if err != nil || len(clients) == 0 {
			continue
		}
		if len(inbound.Listen) > 0 && inbound.Listen[0] == '@' {
			listen, port, streamSettings, err := s.getFallbackMaster(inbound.Listen, inbound.StreamSettings)
			if err == nil {
				inbound.Listen = listen
				inbound.Port = port
				inbound.StreamSettings = streamSettings
			}
		}
		localSvc := s.cloneWith(remarkModel, datepicker)
		localSvc.address = localSvc.resolveInboundAddress(inbound, baseHost, nodeHosts)
		for _, c := range clients {
			if strings.EqualFold(c.Email, canonicalEmail) {
				link := localSvc.getLink(inbound, c.Email, c)
				if link != "" {
					result = append(result, link)
				}
			}
		}
	}

	if len(result) == 0 {
		return canonicalEmail, nil, errors.New("no config links found for client")
	}

	return canonicalEmail, result, nil
}

// getClients returns the inbound's own clients merged with clients synthesised
// from node clients linked to this inbound, so subscription links can be
// generated for node clients as well.  Unlike MergeIntoInboundConfig this
// uses MergeAllForSubscription which includes disabled/exhausted/expired
// clients — the subscription page still needs to render for them.
func (s *SubService) getClients(inbound *model.Inbound) ([]model.Client, error) {
	clients, err := s.inboundService.GetClients(inbound)
	if err != nil {
		return nil, err
	}
	merged, err := s.nodeClientService.MergeAllForSubscription(inbound.Id, clients)
	if err != nil {
		logger.Warningf("SubService - getClients: MergeAllForSubscription failed for inbound %d: %v", inbound.Id, err)
		return clients, nil
	}
	return merged, nil
}

type inboundClientTrafficKey struct {
	inboundID int
	email     string
}

func (s *SubService) loadSubscriptionClientTraffics(inbounds []*model.Inbound, clientsByInbound [][]model.Client, subId string) map[inboundClientTrafficKey]xray.ClientTraffic {
	const emailBatchSize = 500

	emailsByInbound := make(map[int][]string)
	seenByInbound := make(map[int]map[string]struct{})
	for i, inbound := range inbounds {
		if i >= len(clientsByInbound) {
			break
		}
		for _, client := range clientsByInbound[i] {
			if client.SubID != subId {
				continue
			}
			if seenByInbound[inbound.Id] == nil {
				seenByInbound[inbound.Id] = make(map[string]struct{})
			}
			if _, seen := seenByInbound[inbound.Id][client.Email]; seen {
				continue
			}
			seenByInbound[inbound.Id][client.Email] = struct{}{}
			emailsByInbound[inbound.Id] = append(emailsByInbound[inbound.Id], client.Email)
		}
	}

	trafficByClient := make(map[inboundClientTrafficKey]xray.ClientTraffic)
	db := database.GetDB()
	if db == nil {
		return trafficByClient
	}
	for inboundID, emails := range emailsByInbound {
		for start := 0; start < len(emails); start += emailBatchSize {
			end := start + emailBatchSize
			if end > len(emails) {
				end = len(emails)
			}
			var rows []xray.ClientTraffic
			if err := db.Model(&xray.ClientTraffic{}).
				Select("inbound_id, email, enable, up, down, total, expiry_time").
				Where("inbound_id = ? AND email IN ?", inboundID, emails[start:end]).
				Find(&rows).Error; err != nil {
				logger.Warningf("SubService - loading subscription traffic for inbound %d failed: %v", inboundID, err)
				continue
			}
			for _, row := range rows {
				key := inboundClientTrafficKey{inboundID: row.InboundId, email: row.Email}
				trafficByClient[key] = row
			}
		}
	}
	return trafficByClient
}

func (s *SubService) getClientTraffics(trafficByClient map[inboundClientTrafficKey]xray.ClientTraffic, inboundID int, email string) xray.ClientTraffic {
	return trafficByClient[inboundClientTrafficKey{inboundID: inboundID, email: email}]
}

func fallbackDestMatches(raw interface{}, dest string) bool {
	if raw == nil {
		return false
	}
	switch v := raw.(type) {
	case string:
		return v == dest
	case float64:
		if v == float64(int64(v)) {
			return strconv.FormatInt(int64(v), 10) == dest
		}
		return strconv.FormatFloat(v, 'f', -1, 64) == dest
	default:
		return fmt.Sprint(raw) == dest
	}
}

func (s *SubService) getFallbackMaster(dest string, streamSettings string) (string, int, string, error) {
	db := database.GetDB()
	if db == nil {
		return "", 0, "", fmt.Errorf("database is not initialized")
	}
	var inbounds []*model.Inbound
	if err := db.Model(&model.Inbound{}).Find(&inbounds).Error; err != nil {
		return "", 0, "", err
	}

	var inbound *model.Inbound
	for _, candidate := range inbounds {
		if candidate == nil || strings.TrimSpace(candidate.Settings) == "" {
			continue
		}
		var settingsMap map[string]interface{}
		if err := json.Unmarshal([]byte(candidate.Settings), &settingsMap); err != nil {
			continue
		}
		fallbacks, ok := settingsMap["fallbacks"].([]interface{})
		if !ok {
			continue
		}
		for _, fb := range fallbacks {
			fbMap, ok := fb.(map[string]interface{})
			if !ok {
				continue
			}
			if fallbackDestMatches(fbMap["dest"], dest) {
				inbound = candidate
				break
			}
		}
		if inbound != nil {
			break
		}
	}
	if inbound == nil {
		return "", 0, "", gorm.ErrRecordNotFound
	}

	var stream map[string]interface{}
	_ = json.Unmarshal([]byte(streamSettings), &stream)
	if stream == nil {
		stream = map[string]interface{}{}
	}
	var masterStream map[string]interface{}
	_ = json.Unmarshal([]byte(inbound.StreamSettings), &masterStream)
	if masterStream != nil {
		stream["security"] = masterStream["security"]
		stream["tlsSettings"] = masterStream["tlsSettings"]
		stream["externalProxy"] = masterStream["externalProxy"]
	}
	modifiedStream, _ := json.MarshalIndent(stream, "", "  ")

	return inbound.Listen, inbound.Port, string(modifiedStream), nil
}

func (s *SubService) getLink(inbound *model.Inbound, email string, client model.Client) string {
	switch inbound.Protocol {
	case "vmess":
		return s.genVmessLink(inbound, email, client)
	case "vless":
		return s.genVlessLink(inbound, email, client)
	case "trojan":
		return s.genTrojanLink(inbound, email, client)
	case "shadowsocks":
		return s.genShadowsocksLink(inbound, email, client)
	case "hysteria":
		return s.genHysteriaLink(inbound, email, client)
	case "wireguard":
		return s.genWireguardLink(inbound, email, client)
	case "masque":
		return s.genMasqueLink(inbound, email, client)
	case "mtproto":
		return s.genMtprotoLink(inbound, email, client)
	case "amneziawg":
		return s.genAmneziaWGLink(inbound, email, client)
	}
	return ""
}

func (s *SubService) genMasqueLink(inbound *model.Inbound, email string, client model.Client) string {
	address := s.address
	if inbound.Listen != "" && inbound.Listen != "0.0.0.0" && inbound.Listen != "::" {
		address = inbound.Listen
	}
	if inbound.Protocol != model.Masque {
		return ""
	}
	var stream map[string]interface{}
	json.Unmarshal([]byte(inbound.StreamSettings), &stream)
	clientPass := client.Password
	if clientPass == "" {
		clientPass = client.Pass
	}
	if clientPass == "" {
		clientPass = client.ID
	}
	if clientPass == "" {
		var settings map[string]interface{}
		json.Unmarshal([]byte(inbound.Settings), &settings)
		if p, ok := settings["pass"].(string); ok && p != "" {
			clientPass = p
		} else if p, ok := settings["password"].(string); ok && p != "" {
			clientPass = p
		}
	}
	if clientPass == "" {
		if masqueStream, ok := stream["masqueSettings"].(map[string]interface{}); ok {
			if p, ok := masqueStream["pass"].(string); ok && p != "" {
				clientPass = p
			}
		}
	}

	port := inbound.Port
	params := make(map[string]string)
	params["type"] = "masque"

	if masqueSettings, ok := stream["masqueSettings"].(map[string]interface{}); ok {
		if host, ok := masqueSettings["host"].(string); ok && host != "" {
			params["host"] = host
		}
		if path, ok := masqueSettings["path"].(string); ok && path != "" {
			params["path"] = path
		}
	}

	params["security"] = "tls"
	tlsSetting, _ := stream["tlsSettings"].(map[string]interface{})
	if alpns, ok := tlsSetting["alpn"].([]interface{}); ok {
		var alpn []string
		for _, a := range alpns {
			if str, ok := a.(string); ok && str != "" {
				alpn = append(alpn, str)
			}
		}
		if len(alpn) > 0 {
			params["alpn"] = strings.Join(alpn, ",")
		}
	} else if alpnStr, ok := tlsSetting["alpn"].(string); ok && alpnStr != "" {
		params["alpn"] = alpnStr
	}
	if sniValue, ok := searchKey(tlsSetting, "serverName"); ok {
		if s, ok := sniValue.(string); ok && s != "" {
			params["sni"] = s
		}
	} else if host, ok := params["host"]; ok && host != "" {
		params["sni"] = host
	}

	tlsSettings, _ := searchKey(tlsSetting, "settings")
	if tlsSetting != nil {
		if fpValue, ok := searchKey(tlsSettings, "fingerprint"); ok {
			if fp, ok := fpValue.(string); ok && fp != "" {
				params["fp"] = fp
			}
		}
		if insecure, ok := searchKey(tlsSettings, "allowInsecure"); ok {
			if isInsecure, ok := insecure.(bool); ok && isInsecure {
				params["insecure"] = "1"
			}
		}
		if echValue, ok := searchKey(tlsSettings, "echConfigList"); ok {
			if ech, ok := echValue.(string); ok && strings.TrimSpace(ech) != "" {
				params["ech"] = strings.TrimSpace(ech)
			}
		}
	}
	if insecure, ok := searchKey(tlsSetting, "allowInsecure"); ok && params["insecure"] == "" {
		if isInsecure, ok := insecure.(bool); ok && isInsecure {
			params["insecure"] = "1"
		}
	}
	if echValue, ok := searchKey(tlsSetting, "echConfigList"); ok && params["ech"] == "" {
		if ech, ok := echValue.(string); ok && strings.TrimSpace(ech) != "" {
			params["ech"] = strings.TrimSpace(ech)
		}
	}

	addFinalMaskParam(params, stream)

	externalProxies, _ := stream["externalProxy"].([]interface{})
	if len(externalProxies) > 0 {
		var links string
		for index, externalProxy := range externalProxies {
			ep, ok := externalProxy.(map[string]interface{})
			if !ok {
				continue
			}
			dest, _ := ep["dest"].(string)
			epPort := port
			if p, ok := ep["port"].(float64); ok {
				epPort = int(p)
			} else if p, ok := ep["port"].(int); ok {
				epPort = p
			}
			link := fmt.Sprintf("masque://%s@%s:%d", url.QueryEscape(clientPass), dest, epPort)
			u, _ := url.Parse(link)
			q := u.Query()
			epParams := make(map[string]string)
			for k, v := range params {
				epParams[k] = v
			}
			applyExternalProxyTlsParams(epParams, ep, "tls")
			for k, v := range epParams {
				q.Add(k, v)
			}
			u.RawQuery = formatRawQuery(q)
			remark, _ := ep["remark"].(string)
			u.Fragment = s.genRemark(inbound, email, remark)
			if index > 0 {
				links += "\n"
			}
			links += u.String()
		}
		return links
	}

	link := fmt.Sprintf("masque://%s@%s:%d", url.QueryEscape(clientPass), address, port)
	u, _ := url.Parse(link)
	q := u.Query()
	for k, v := range params {
		q.Add(k, v)
	}
	u.RawQuery = formatRawQuery(q)
	u.Fragment = s.genRemark(inbound, email, "")
	return u.String()
}

func getWireguardPubKey(privKeyB64 string) string {
	privBytes, err := base64.StdEncoding.DecodeString(privKeyB64)
	if err != nil || len(privBytes) != 32 {
		return ""
	}
	curve := ecdh.X25519()
	key, err := curve.NewPrivateKey(privBytes)
	if err != nil {
		return ""
	}
	return base64.StdEncoding.EncodeToString(key.PublicKey().Bytes())
}

func (s *SubService) genWireguardLink(inbound *model.Inbound, email string, client model.Client) string {
	if inbound.Protocol != model.WireGuard {
		return ""
	}
	targetClient := &client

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
	mtu := 1420
	if m, ok := settings["mtu"].(float64); ok && m > 0 {
		mtu = int(m)
	}

	privKey := strings.TrimSpace(targetClient.PrivateKey)
	if !wireguard.IsValidWireguardKey(privKey) {
		if wireguard.IsValidWireguardKey(targetClient.Password) {
			privKey = strings.TrimSpace(targetClient.Password)
		} else {
			kpPriv, _, err := wireguard.EnsureWireguardKeypair(privKey, targetClient.PublicKey)
			if err == nil {
				privKey = kpPriv
			}
		}
	}
	allowedIp := "10.0.0.2/32"
	if len(targetClient.AllowedIPs) > 0 {
		allowedIp = strings.Join(targetClient.AllowedIPs, ",")
	}

	address := s.address
	if inbound.Listen != "" && inbound.Listen != "0.0.0.0" && inbound.Listen != "::" {
		address = inbound.Listen
	}

	params := url.Values{}
	if serverPubKey != "" {
		params.Set("publickey", serverPubKey)
		params.Set("pubkey", serverPubKey)
		params.Set("peer_public_key", serverPubKey)
		params.Set("peer_pubkey", serverPubKey)
		params.Set("public_key", serverPubKey)
	}
	if privKey != "" {
		params.Set("privatekey", privKey)
		params.Set("private_key", privKey)
	}
	params.Set("address", allowedIp)
	params.Set("ip", allowedIp)
	params.Set("dns", "1.1.1.1,1.0.0.1")
	if mtu > 0 {
		params.Set("mtu", strconv.Itoa(mtu))
	}
	params.Set("allowed_ips", "0.0.0.0/0,::/0")
	params.Set("allowedips", "0.0.0.0/0,::/0")
	psk := strings.TrimSpace(targetClient.Psk)
	if psk == "" {
		psk = strings.TrimSpace(targetClient.PreSharedKey)
	}
	if psk != "" && wireguard.IsValidWireguardKey(psk) {
		params.Set("presharedkey", psk)
		params.Set("psk", psk)
		params.Set("preshared_key", psk)
		params.Set("pre_shared_key", psk)
	}
	if targetClient.KeepAlive > 0 {
		keepAliveStr := strconv.Itoa(targetClient.KeepAlive)
		params.Set("keepalive", keepAliveStr)
		params.Set("persistentkeepalive", keepAliveStr)
		params.Set("persistent_keepalive", keepAliveStr)
	}
	var resList []string
	if reserved, ok := settings["reserved"].([]interface{}); ok && len(reserved) > 0 {
		for _, r := range reserved {
			if rf, ok := r.(float64); ok {
				resList = append(resList, strconv.Itoa(int(rf)))
			} else if rs, ok := r.(string); ok {
				resList = append(resList, strings.TrimSpace(rs))
			}
		}
	} else if reservedStr, ok := settings["reserved"].(string); ok && strings.TrimSpace(reservedStr) != "" {
		for _, r := range strings.Split(reservedStr, ",") {
			if trimmed := strings.TrimSpace(r); trimmed != "" {
				resList = append(resList, trimmed)
			}
		}
	}
	if len(resList) == 0 {
		resList = []string{"0", "0", "0"}
	}
	params.Set("reserved", strings.Join(resList, ","))

	var stream map[string]interface{}
	json.Unmarshal([]byte(inbound.StreamSettings), &stream)
	if externalProxies, ok := stream["externalProxy"].([]interface{}); ok && len(externalProxies) > 0 {
		var links string
		for _, externalProxy := range externalProxies {
			ep, ok := externalProxy.(map[string]interface{})
			if !ok {
				continue
			}
			dest, _ := ep["dest"].(string)
			if dest == "" {
				dest = address
			}
			port := inbound.Port
			if p, ok := ep["port"].(float64); ok && p > 0 {
				port = int(p)
			} else if p, ok := ep["port"].(int); ok && p > 0 {
				port = p
			}
			remark, _ := ep["remark"].(string)
			u := &url.URL{
				Scheme:   "wireguard",
				User:     url.User(privKey),
				Host:     net.JoinHostPort(dest, strconv.Itoa(port)),
				RawQuery: params.Encode(),
				Fragment: s.genRemark(inbound, email, remark),
			}
			if len(links) > 0 {
				links += "\n"
			}
			links += u.String()
		}
		return links
	}

	u := &url.URL{
		Scheme:   "wireguard",
		User:     url.User(privKey),
		Host:     net.JoinHostPort(address, strconv.Itoa(inbound.Port)),
		RawQuery: params.Encode(),
		Fragment: s.genRemark(inbound, email, ""),
	}
	return u.String()
}

func (s *SubService) genMtprotoLink(inbound *model.Inbound, email string, client model.Client) string {
	if inbound.Protocol != model.MTProto {
		return ""
	}
	targetClient := &client

	secret := targetClient.Secret
	if !model.IsValidMtprotoSecret(secret) {
		if model.IsValidMtprotoSecret(targetClient.Password) {
			secret = targetClient.Password
		} else {
			secret = model.GenerateFakeTLSSecret("google.com")
		}
	}

	address := s.address
	if inbound.Listen != "" && inbound.Listen != "0.0.0.0" && inbound.Listen != "::" {
		address = inbound.Listen
	}

	var stream map[string]interface{}
	json.Unmarshal([]byte(inbound.StreamSettings), &stream)
	if externalProxies, ok := stream["externalProxy"].([]interface{}); ok && len(externalProxies) > 0 {
		var links []string
		for _, externalProxy := range externalProxies {
			ep, ok := externalProxy.(map[string]interface{})
			if !ok {
				continue
			}
			dest, _ := ep["dest"].(string)
			if dest == "" {
				dest = address
			}
			port := inbound.Port
			if p, ok := ep["port"].(float64); ok && p > 0 {
				port = int(p)
			} else if p, ok := ep["port"].(int); ok && p > 0 {
				port = p
			}
			epRemark, _ := ep["remark"].(string)
			fullRemark := s.genRemark(inbound, email, epRemark)
			link := fmt.Sprintf("tg://proxy?server=%s&port=%d&secret=%s", dest, port, url.QueryEscape(secret))
			if fullRemark != "" {
				link += "#" + url.QueryEscape(fullRemark)
			}
			links = append(links, link)
		}
		if len(links) > 0 {
			return strings.Join(links, "\n")
		}
	}

	remark := s.genRemark(inbound, email, "")
	link := fmt.Sprintf("tg://proxy?server=%s&port=%d&secret=%s", address, inbound.Port, url.QueryEscape(secret))
	if remark != "" {
		link += "#" + url.QueryEscape(remark)
	}
	return link
}

func (s *SubService) buildAmneziaWGConf(server *amneziawg.ServerSettings, targetClient *model.Client, endpointAddr string, endpointPort int, remark string) string {
	allowedIP := "10.8.1.2/32"
	if len(targetClient.AllowedIPs) > 0 {
		allowedIP = strings.Join(targetClient.AllowedIPs, ", ")
	}

	dns := "1.1.1.1, 1.0.0.1"
	if server.PrimaryDNS != "" {
		dns = server.PrimaryDNS
		if server.SecondaryDNS != "" {
			dns += ", " + server.SecondaryDNS
		}
	}

	mtu := 1420
	if server.MTU > 0 {
		mtu = server.MTU
	}

	privKey := targetClient.PrivateKey
	if !wireguard.IsValidWireguardKey(privKey) {
		if wireguard.IsValidWireguardKey(targetClient.Password) {
			privKey = targetClient.Password
		} else {
			kpPriv, _, err := wireguard.EnsureWireguardKeypair(privKey, targetClient.PublicKey)
			if err == nil {
				privKey = kpPriv
			}
		}
	}

	var b strings.Builder
	b.WriteString("[Interface]\n")
	fmt.Fprintf(&b, "Address = %s\n", allowedIP)
	fmt.Fprintf(&b, "PrivateKey = %s\n", privKey)
	fmt.Fprintf(&b, "DNS = %s\n", dns)
	fmt.Fprintf(&b, "MTU = %d\n", mtu)
	if server.Jc > 0 {
		fmt.Fprintf(&b, "Jc = %d\n", server.Jc)
	}
	if server.Jmin > 0 {
		fmt.Fprintf(&b, "Jmin = %d\n", server.Jmin)
	}
	if server.Jmax > 0 {
		fmt.Fprintf(&b, "Jmax = %d\n", server.Jmax)
	}
	if server.S1 > 0 {
		fmt.Fprintf(&b, "S1 = %d\n", server.S1)
	}
	if server.S2 > 0 {
		fmt.Fprintf(&b, "S2 = %d\n", server.S2)
	}
	if server.S3 > 0 {
		fmt.Fprintf(&b, "S3 = %d\n", server.S3)
	}
	if server.S4 > 0 {
		fmt.Fprintf(&b, "S4 = %d\n", server.S4)
	}
	if server.H1 != "" {
		fmt.Fprintf(&b, "H1 = %s\n", server.H1)
	}
	if server.H2 != "" {
		fmt.Fprintf(&b, "H2 = %s\n", server.H2)
	}
	if server.H3 != "" {
		fmt.Fprintf(&b, "H3 = %s\n", server.H3)
	}
	if server.H4 != "" {
		fmt.Fprintf(&b, "H4 = %s\n", server.H4)
	}
	if server.I1 != "" {
		fmt.Fprintf(&b, "I1 = %s\n", server.I1)
	}
	if server.I2 != "" {
		fmt.Fprintf(&b, "I2 = %s\n", server.I2)
	}
	if server.I3 != "" {
		fmt.Fprintf(&b, "I3 = %s\n", server.I3)
	}
	if server.I4 != "" {
		fmt.Fprintf(&b, "I4 = %s\n", server.I4)
	}
	if server.I5 != "" {
		fmt.Fprintf(&b, "I5 = %s\n", server.I5)
	}
	if server.HeaderProtectionKey != "" {
		fmt.Fprintf(&b, "HeaderProtectionKey = %s\n", server.HeaderProtectionKey)
	}
	if server.ContentPaddingAddition != "" {
		fmt.Fprintf(&b, "ContentPaddingAddition = %s\n", server.ContentPaddingAddition)
	}
	if server.RekeyAfterTime != "" {
		fmt.Fprintf(&b, "RekeyAfterTime = %s\n", server.RekeyAfterTime)
	}
	if server.RekeyTimeout != "" {
		fmt.Fprintf(&b, "RekeyTimeout = %s\n", server.RekeyTimeout)
	}
	if server.RejectAfterTime != "" {
		fmt.Fprintf(&b, "RejectAfterTime = %s\n", server.RejectAfterTime)
	}
	if server.KeepaliveTimeout != "" {
		fmt.Fprintf(&b, "KeepaliveTimeout = %s\n", server.KeepaliveTimeout)
	}
	if server.MaxHandshakeAttempts != "" {
		fmt.Fprintf(&b, "MaxHandshakeAttempts = %s\n", server.MaxHandshakeAttempts)
	}
	if server.RandomTrailers {
		fmt.Fprintf(&b, "RandomTrailers = on\n")
	}
	if server.DisableCookies {
		fmt.Fprintf(&b, "DisableCookies = on\n")
	}

	if remark != "" {
		fmt.Fprintf(&b, "\n# %s\n", remark)
	} else {
		b.WriteString("\n")
	}
	b.WriteString("[Peer]\n")
	fmt.Fprintf(&b, "PublicKey = %s\n", server.PublicKey)
	psk := targetClient.Psk
	if psk == "" {
		psk = targetClient.PreSharedKey
	}
	if psk != "" && wireguard.IsValidWireguardKey(psk) {
		fmt.Fprintf(&b, "PresharedKey = %s\n", psk)
	}
	fmt.Fprintf(&b, "Endpoint = %s:%d\n", endpointAddr, endpointPort)
	b.WriteString("AllowedIPs = 0.0.0.0/0, ::/0\n")
	keepalive := 25
	if targetClient.KeepAlive > 0 {
		keepalive = targetClient.KeepAlive
	}
	fmt.Fprintf(&b, "PersistentKeepalive = %d\n", keepalive)

	return b.String()
}

func (s *SubService) genAmneziaWGLink(inbound *model.Inbound, email string, client model.Client) string {
	if inbound.Protocol != model.AmneziaWG {
		return ""
	}
	targetClient := &client

	var parsed amneziawg.InboundSettings
	if err := json.Unmarshal([]byte(inbound.Settings), &parsed); err != nil || parsed.Server == nil {
		return ""
	}
	server := parsed.Server

	address := s.address
	if inbound.Listen != "" && inbound.Listen != "0.0.0.0" && inbound.Listen != "::" {
		address = inbound.Listen
	}

	var stream map[string]interface{}
	json.Unmarshal([]byte(inbound.StreamSettings), &stream)
	if externalProxies, ok := stream["externalProxy"].([]interface{}); ok && len(externalProxies) > 0 {
		var links []string
		for _, externalProxy := range externalProxies {
			ep, ok := externalProxy.(map[string]interface{})
			if !ok {
				continue
			}
			dest, _ := ep["dest"].(string)
			if dest == "" {
				dest = address
			}
			epPort := inbound.Port
			if p, ok := ep["port"].(float64); ok && p > 0 {
				epPort = int(p)
			} else if p, ok := ep["port"].(int); ok && p > 0 {
				epPort = p
			}
			epRemark, _ := ep["remark"].(string)
			fullRemark := s.genRemark(inbound, email, epRemark)
			conf := s.buildAmneziaWGConf(server, targetClient, dest, epPort, fullRemark)
			link := "vpn://" + base64.RawURLEncoding.EncodeToString([]byte(conf))
			if fullRemark != "" {
				link += "#" + url.QueryEscape(fullRemark)
			}
			links = append(links, link)
		}
		if len(links) > 0 {
			return strings.Join(links, "\n")
		}
	}

	fullRemark := s.genRemark(inbound, email, "")
	conf := s.buildAmneziaWGConf(server, targetClient, address, inbound.Port, fullRemark)
	link := "vpn://" + base64.RawURLEncoding.EncodeToString([]byte(conf))
	if fullRemark != "" {
		link += "#" + url.QueryEscape(fullRemark)
	}
	return link
}

func (s *SubService) genHysteriaLink(inbound *model.Inbound, email string, client model.Client) string {
	address := s.address
	if inbound.Listen != "" && inbound.Listen != "0.0.0.0" && inbound.Listen != "::" {
		address = inbound.Listen
	}
	if inbound.Protocol != model.Hysteria {
		return ""
	}
	var stream map[string]interface{}
	json.Unmarshal([]byte(inbound.StreamSettings), &stream)
	auth := client.Auth
	if auth == "" {
		if hySettings, ok := stream["hysteriaSettings"].(map[string]interface{}); ok {
			if a, ok := hySettings["auth"].(string); ok {
				auth = a
			}
		}
	}
	port := inbound.Port
	params := make(map[string]string)

	params["security"] = "tls"
	tlsSetting, _ := stream["tlsSettings"].(map[string]interface{})
	if alpns, ok := tlsSetting["alpn"].([]interface{}); ok {
		var alpn []string
		for _, a := range alpns {
			if str, ok := a.(string); ok {
				alpn = append(alpn, str)
			}
		}
		if len(alpn) > 0 {
			params["alpn"] = strings.Join(alpn, ",")
		}
	}
	if sniValue, ok := searchKey(tlsSetting, "serverName"); ok {
		params["sni"], _ = sniValue.(string)
	}

	tlsSettings, _ := searchKey(tlsSetting, "settings")
	if tlsSetting != nil {
		if fpValue, ok := searchKey(tlsSettings, "fingerprint"); ok {
			params["fp"], _ = fpValue.(string)
		}
		if insecure, ok := searchKey(tlsSettings, "allowInsecure"); ok {
			if isInsecure, ok := insecure.(bool); ok && isInsecure {
				params["insecure"] = "1"
			}
		}
		if echValue, ok := searchKey(tlsSettings, "echConfigList"); ok {
			if ech, ok := echValue.(string); ok && strings.TrimSpace(ech) != "" {
				params["ech"] = strings.TrimSpace(ech)
			}
		}
	}
	if insecure, ok := searchKey(tlsSetting, "allowInsecure"); ok && params["insecure"] == "" {
		if isInsecure, ok := insecure.(bool); ok && isInsecure {
			params["insecure"] = "1"
		}
	}
	if echValue, ok := searchKey(tlsSetting, "echConfigList"); ok && params["ech"] == "" {
		if ech, ok := echValue.(string); ok && strings.TrimSpace(ech) != "" {
			params["ech"] = strings.TrimSpace(ech)
		}
	}

	// Obfuscation and udpHop from FinalMask UDP masks
	if finalmask, ok := stream["finalmask"].(map[string]interface{}); ok {
		if udpMasks, ok := finalmask["udp"].([]interface{}); ok {
			for _, m := range udpMasks {
				if maskMap, ok := m.(map[string]interface{}); ok {
					maskType, _ := maskMap["type"].(string)
					maskSettings, _ := maskMap["settings"].(map[string]interface{})
					if strings.EqualFold(maskType, "salamander") && maskSettings != nil {
						if pass, ok := maskSettings["password"].(string); ok && pass != "" {
							params["obfs"] = "salamander"
							params["obfs-password"] = pass
						}
					}
					if strings.EqualFold(maskType, "udphop") && maskSettings != nil {
						if ports, ok := maskSettings["ports"].(string); ok && ports != "" {
							params["mport"] = ports
						}
					}
				}
			}
		}
		if params["mport"] == "" {
			if qp, ok := finalmask["quicParams"].(map[string]interface{}); ok {
				if udpHop, ok := qp["udpHop"].(map[string]interface{}); ok {
					if ports, ok := udpHop["ports"].(string); ok && ports != "" {
						params["mport"] = ports
					}
				}
				if params["mport"] == "" {
					if rp, ok := qp["remotePorts"].(string); ok && rp != "" {
						params["mport"] = rp
					}
				}
			}
		}
	}
	if params["mport"] == "" {
		if hySettings, ok := stream["hysteriaSettings"].(map[string]interface{}); ok {
			if udphop, ok := hySettings["udphop"].(map[string]interface{}); ok {
				if p, ok := udphop["port"].(string); ok && p != "" {
					params["mport"] = p
				}
			} else if p, ok := hySettings["udphopPort"].(string); ok && p != "" {
				params["mport"] = p
			}
		}
	}

	addFinalMaskParam(params, stream)

	var settings map[string]interface{}
	json.Unmarshal([]byte(inbound.Settings), &settings)
	version, _ := settings["version"].(float64)
	protocol := "hysteria2"
	if int(version) == 1 {
		protocol = "hysteria"
	}

	externalProxies, _ := stream["externalProxy"].([]interface{})
	if len(externalProxies) > 0 {
		var links string
		for index, externalProxy := range externalProxies {
			ep, ok := externalProxy.(map[string]interface{})
			if !ok {
				continue
			}
			dest, _ := ep["dest"].(string)
			epPort := port
			if p, ok := ep["port"].(float64); ok {
				epPort = int(p)
			} else if p, ok := ep["port"].(int); ok {
				epPort = p
			}
			link := fmt.Sprintf("%s://%s@%s:%d", protocol, auth, dest, epPort)
			u, _ := url.Parse(link)
			q := u.Query()
			epParams := make(map[string]string)
			for k, v := range params {
				epParams[k] = v
			}
			applyExternalProxyTlsParams(epParams, ep, "tls")
			for k, v := range epParams {
				q.Add(k, v)
			}
			u.RawQuery = formatRawQuery(q)
			remark, _ := ep["remark"].(string)
			u.Fragment = s.genRemark(inbound, email, remark)
			if index > 0 {
				links += "\n"
			}
			links += u.String()
		}
		return links
	}

	link := fmt.Sprintf("%s://%s@%s:%d", protocol, auth, address, port)
	url, _ := url.Parse(link)
	q := url.Query()
	for k, v := range params {
		q.Add(k, v)
	}
	url.RawQuery = formatRawQuery(q)
	url.Fragment = s.genRemark(inbound, email, "")
	return url.String()
}

func (s *SubService) genVmessLink(inbound *model.Inbound, email string, client model.Client) string {
	if inbound.Protocol != model.VMESS {
		return ""
	}
	obj := map[string]interface{}{
		"v":    "2",
		"add":  s.address,
		"port": inbound.Port,
		"type": "none",
	}
	var stream map[string]interface{}
	json.Unmarshal([]byte(inbound.StreamSettings), &stream)
	network, _ := stream["network"].(string)
	obj["net"] = network
	switch network {
	case "tcp":
		if tcp, ok := stream["tcpSettings"].(map[string]interface{}); ok {
			if header, ok := tcp["header"].(map[string]interface{}); ok {
				typeStr, _ := header["type"].(string)
				if typeStr == "" {
					typeStr = "none"
				}
				obj["type"] = typeStr
				if typeStr == "http" {
					if request, ok := header["request"].(map[string]interface{}); ok {
						if requestPath, ok := request["path"].([]interface{}); ok && len(requestPath) > 0 {
							if pathStr, ok := requestPath[0].(string); ok {
								obj["path"] = pathStr
							}
						}
						if headers, ok := request["headers"].(map[string]interface{}); ok {
							obj["host"] = searchHost(headers)
						}
					}
				}
			}
		}
	case "kcp":
		if kcp, ok := stream["kcpSettings"].(map[string]interface{}); ok {
			if header, ok := kcp["header"].(map[string]interface{}); ok {
				obj["type"], _ = header["type"].(string)
			}
			obj["path"], _ = kcp["seed"].(string)
		}
	case "ws":
		if ws, ok := stream["wsSettings"].(map[string]interface{}); ok {
			if path, ok := ws["path"].(string); ok {
				obj["path"] = path
			}
			if host, ok := ws["host"].(string); ok && len(host) > 0 {
				obj["host"] = host
			} else if headers, ok := ws["headers"].(map[string]interface{}); ok {
				obj["host"] = searchHost(headers)
			}
		}
	case "grpc":
		if grpc, ok := stream["grpcSettings"].(map[string]interface{}); ok {
			if serviceName, ok := grpc["serviceName"].(string); ok {
				obj["path"] = serviceName
			}
			if authority, ok := grpc["authority"].(string); ok && len(authority) > 0 {
				obj["authority"] = authority
			}
			if multiMode, ok := grpc["multiMode"].(bool); ok && multiMode {
				obj["type"] = "multi"
			}
		}
	case "httpupgrade":
		if httpupgrade, ok := stream["httpupgradeSettings"].(map[string]interface{}); ok {
			if path, ok := httpupgrade["path"].(string); ok {
				obj["path"] = path
			}
			if host, ok := httpupgrade["host"].(string); ok && len(host) > 0 {
				obj["host"] = host
			} else if headers, ok := httpupgrade["headers"].(map[string]interface{}); ok {
				obj["host"] = searchHost(headers)
			}
		}
	case "xhttp", "splithttp":
		xhttp, ok := stream["xhttpSettings"].(map[string]interface{})
		if !ok {
			xhttp, ok = stream["splithttpSettings"].(map[string]interface{})
		}
		if ok && xhttp != nil {
			if path, ok := xhttp["path"].(string); ok {
				obj["path"] = path
			}
			if host, ok := xhttp["host"].(string); ok && len(host) > 0 {
				obj["host"] = host
			} else if headers, ok := xhttp["headers"].(map[string]interface{}); ok {
				obj["host"] = searchHost(headers)
			}
			if mode, ok := xhttp["mode"].(string); ok {
				obj["mode"] = mode
			}
		}
	}
	security, _ := stream["security"].(string)
	obj["tls"] = security
	if security == "tls" {
		tlsSetting, _ := stream["tlsSettings"].(map[string]interface{})
		alpns, _ := tlsSetting["alpn"].([]interface{})
		if len(alpns) > 0 {
			var alpn []string
			for _, a := range alpns {
				alpn = append(alpn, a.(string))
			}
			obj["alpn"] = strings.Join(alpn, ",")
		}
		if sniValue, ok := searchKey(tlsSetting, "serverName"); ok {
			obj["sni"], _ = sniValue.(string)
		}

		tlsSettings, _ := searchKey(tlsSetting, "settings")
		if tlsSetting != nil {
			if fpValue, ok := searchKey(tlsSettings, "fingerprint"); ok {
				obj["fp"], _ = fpValue.(string)
			}
			if echValue, ok := searchKey(tlsSettings, "echConfigList"); ok {
				if ech, ok := echValue.(string); ok && strings.TrimSpace(ech) != "" {
					obj["ech"] = strings.TrimSpace(ech)
				}
			}
		}
		if echValue, ok := searchKey(tlsSetting, "echConfigList"); ok && obj["ech"] == nil {
			if ech, ok := echValue.(string); ok && strings.TrimSpace(ech) != "" {
				obj["ech"] = strings.TrimSpace(ech)
			}
		}
	}

	obj["id"] = client.ID
	obj["scy"] = client.Security

	if fmStr := getClientFinalMaskString(stream); fmStr != "" {
		obj["fm"] = fmStr
	}

	externalProxies, _ := stream["externalProxy"].([]interface{})

	if len(externalProxies) > 0 {
		links := ""
		for index, externalProxy := range externalProxies {
			ep, ok := externalProxy.(map[string]interface{})
			if !ok {
				continue
			}
			newSecurity, _ := ep["forceTls"].(string)
			newObj := map[string]interface{}{}
			for key, value := range obj {
				if !(newSecurity == "none" && (key == "alpn" || key == "sni" || key == "fp" || key == "ech")) {
					newObj[key] = value
				}
			}
			remark, _ := ep["remark"].(string)
			dest, _ := ep["dest"].(string)
			port := 0
			if p, ok := ep["port"].(float64); ok {
				port = int(p)
			} else if p, ok := ep["port"].(int); ok {
				port = p
			}
			newObj["ps"] = s.genRemark(inbound, email, remark)
			newObj["add"] = dest
			newObj["port"] = port

			if newSecurity != "same" {
				newObj["tls"] = newSecurity
			}
			if newSecurity == "none" {
				delete(newObj, "tls")
				delete(newObj, "alpn")
				delete(newObj, "sni")
				delete(newObj, "fp")
				delete(newObj, "ech")
			} else if newSecurity == "tls" || (newSecurity == "same" && obj["tls"] == "tls") {
				newObj["tls"] = "tls"
				if epTls, ok := ep["tlsSettings"].(map[string]interface{}); ok && epTls != nil {
					if sni, ok := searchKey(epTls, "serverName"); ok {
						if s, ok := sni.(string); ok && strings.TrimSpace(s) != "" {
							newObj["sni"] = strings.TrimSpace(s)
						}
					} else if sni, ok := searchKey(epTls, "sni"); ok {
						if s, ok := sni.(string); ok && strings.TrimSpace(s) != "" {
							newObj["sni"] = strings.TrimSpace(s)
						}
					}
					if alpns, ok := epTls["alpn"].([]interface{}); ok && len(alpns) > 0 {
						var alpnList []string
						for _, a := range alpns {
							if str, ok := a.(string); ok && strings.TrimSpace(str) != "" {
								alpnList = append(alpnList, strings.TrimSpace(str))
							}
						}
						if len(alpnList) > 0 {
							newObj["alpn"] = strings.Join(alpnList, ",")
						}
					} else if alpnStr, ok := epTls["alpn"].(string); ok && strings.TrimSpace(alpnStr) != "" {
						newObj["alpn"] = strings.TrimSpace(alpnStr)
					}
					if fp, ok := searchKey(epTls, "fingerprint"); ok {
						if s, ok := fp.(string); ok && strings.TrimSpace(s) != "" {
							newObj["fp"] = strings.TrimSpace(s)
						}
					}
					if ech, ok := searchKey(epTls, "echConfigList"); ok {
						if s, ok := ech.(string); ok && strings.TrimSpace(s) != "" {
							newObj["ech"] = strings.TrimSpace(s)
						}
					} else if ech, ok := searchKey(epTls, "ech"); ok {
						if s, ok := ech.(string); ok && strings.TrimSpace(s) != "" {
							newObj["ech"] = strings.TrimSpace(s)
						}
					}
				}
			}
			if index > 0 {
				links += "\n"
			}
			jsonStr, _ := json.MarshalIndent(newObj, "", "  ")
			links += "vmess://" + base64.StdEncoding.EncodeToString(jsonStr)
		}
		return links
	}

	obj["ps"] = s.genRemark(inbound, email, "")

	jsonStr, _ := json.MarshalIndent(obj, "", "  ")
	return "vmess://" + base64.StdEncoding.EncodeToString(jsonStr)
}

var queryReplacer = strings.NewReplacer(
	"%2C", ",",
	"%2F", "/",
	"%3A", ":",
	"%2B", "+",
)

func formatRawQuery(q url.Values) string {
	return queryReplacer.Replace(q.Encode())
}

func (s *SubService) genVlessLink(inbound *model.Inbound, email string, client model.Client) string {
	address := s.address
	if inbound.Protocol != model.VLESS {
		return ""
	}
	var vlessSettings model.VLESSSettings
	_ = json.Unmarshal([]byte(inbound.Settings), &vlessSettings)

	var stream map[string]interface{}
	json.Unmarshal([]byte(inbound.StreamSettings), &stream)
	uuid := client.ID
	port := inbound.Port
	streamNetwork, _ := stream["network"].(string)
	params := make(map[string]string)
	params["type"] = streamNetwork

	var settings map[string]any
	json.Unmarshal([]byte(inbound.Settings), &settings)
	if encryption, ok := settings["encryption"].(string); ok && encryption != "" && encryption != "none" {
		params["encryption"] = encryption
	} else if decryption, ok := settings["decryption"].(string); ok && decryption != "" && decryption != "none" {
		params["encryption"] = decryption
	} else {
		params["encryption"] = "none"
	}

	switch streamNetwork {
	case "tcp":
		if tcp, ok := stream["tcpSettings"].(map[string]interface{}); ok {
			if header, ok := tcp["header"].(map[string]interface{}); ok {
				typeStr, _ := header["type"].(string)
				if typeStr == "http" {
					if request, ok := header["request"].(map[string]interface{}); ok {
						if requestPath, ok := request["path"].([]interface{}); ok && len(requestPath) > 0 {
							if pathStr, ok := requestPath[0].(string); ok {
								params["path"] = pathStr
							}
						}
						if headers, ok := request["headers"].(map[string]interface{}); ok {
							params["host"] = searchHost(headers)
						}
						params["headerType"] = "http"
					}
				}
			}
		}
	case "kcp":
		if kcp, ok := stream["kcpSettings"].(map[string]interface{}); ok {
			if header, ok := kcp["header"].(map[string]interface{}); ok {
				if hType, ok := header["type"].(string); ok {
					params["headerType"] = hType
				}
			}
			if seed, ok := kcp["seed"].(string); ok {
				params["seed"] = seed
			}
		}
	case "ws":
		if ws, ok := stream["wsSettings"].(map[string]interface{}); ok {
			if path, ok := ws["path"].(string); ok {
				params["path"] = path
			}
			if host, ok := ws["host"].(string); ok && len(host) > 0 {
				params["host"] = host
			} else if headers, ok := ws["headers"].(map[string]interface{}); ok {
				params["host"] = searchHost(headers)
			}
		}
	case "grpc":
		if grpc, ok := stream["grpcSettings"].(map[string]interface{}); ok {
			if serviceName, ok := grpc["serviceName"].(string); ok {
				params["serviceName"] = serviceName
			}
			if authority, ok := grpc["authority"].(string); ok && len(authority) > 0 {
				params["authority"] = authority
			}
			if multiMode, ok := grpc["multiMode"].(bool); ok && multiMode {
				params["mode"] = "multi"
			}
		}
	case "httpupgrade":
		if httpupgrade, ok := stream["httpupgradeSettings"].(map[string]interface{}); ok {
			if path, ok := httpupgrade["path"].(string); ok {
				params["path"] = path
			}
			if host, ok := httpupgrade["host"].(string); ok && len(host) > 0 {
				params["host"] = host
			} else if headers, ok := httpupgrade["headers"].(map[string]interface{}); ok {
				params["host"] = searchHost(headers)
			}
		}
	case "xhttp", "splithttp":
		xhttp, ok := stream["xhttpSettings"].(map[string]interface{})
		if !ok {
			xhttp, ok = stream["splithttpSettings"].(map[string]interface{})
		}
		if ok && xhttp != nil {
			if path, ok := xhttp["path"].(string); ok {
				params["path"] = path
			}
			if host, ok := xhttp["host"].(string); ok && len(host) > 0 {
				params["host"] = host
			} else if headers, ok := xhttp["headers"].(map[string]interface{}); ok {
				params["host"] = searchHost(headers)
			}
			if mode, ok := xhttp["mode"].(string); ok {
				params["mode"] = mode
			}
		}
	}
	addFinalMaskParam(params, stream)
	security, _ := stream["security"].(string)
	if security == "tls" {
		params["security"] = "tls"
		tlsSetting, _ := stream["tlsSettings"].(map[string]interface{})
		alpns, _ := tlsSetting["alpn"].([]interface{})
		var alpn []string
		for _, a := range alpns {
			alpn = append(alpn, a.(string))
		}
		if len(alpn) > 0 {
			params["alpn"] = strings.Join(alpn, ",")
		}
		if sniValue, ok := searchKey(tlsSetting, "serverName"); ok {
			params["sni"], _ = sniValue.(string)
		}

		tlsSettings, _ := searchKey(tlsSetting, "settings")
		if tlsSetting != nil {
			if fpValue, ok := searchKey(tlsSettings, "fingerprint"); ok {
				params["fp"], _ = fpValue.(string)
			}
			if echValue, ok := searchKey(tlsSettings, "echConfigList"); ok {
				if ech, ok := echValue.(string); ok && strings.TrimSpace(ech) != "" {
					params["ech"] = strings.TrimSpace(ech)
				}
			}
		}
		if echValue, ok := searchKey(tlsSetting, "echConfigList"); ok && params["ech"] == "" {
			if ech, ok := echValue.(string); ok && strings.TrimSpace(ech) != "" {
				params["ech"] = strings.TrimSpace(ech)
			}
		}

		if streamNetwork == "tcp" && len(client.Flow) > 0 {
			params["flow"] = client.Flow
		}
	}

	if security == "reality" {
		params["security"] = "reality"
		realitySetting, _ := stream["realitySettings"].(map[string]interface{})
		realitySettings, _ := searchKey(realitySetting, "settings")
		if realitySetting != nil {
			if sniValue, ok := searchKey(realitySetting, "serverNames"); ok {
				if sNames, ok := sniValue.([]interface{}); ok && len(sNames) > 0 {
					idx := random.Num(len(sNames))
					if s, ok := sNames[idx].(string); ok {
						params["sni"] = s
					} else {
						params["sni"] = fmt.Sprint(sNames[idx])
					}
				}
			}
			if pbkValue, ok := searchKey(realitySettings, "publicKey"); ok {
				params["pbk"], _ = pbkValue.(string)
			}
			if sidValue, ok := searchKey(realitySetting, "shortIds"); ok {
				if shortIds, ok := sidValue.([]interface{}); ok && len(shortIds) > 0 {
					idx := random.Num(len(shortIds))
					if s, ok := shortIds[idx].(string); ok {
						params["sid"] = s
					} else {
						params["sid"] = fmt.Sprint(shortIds[idx])
					}
				}
			}
			if fpValue, ok := searchKey(realitySettings, "fingerprint"); ok {
				if fp, ok := fpValue.(string); ok && len(fp) > 0 {
					params["fp"] = fp
				}
			}
			if pqvValue, ok := searchKey(realitySettings, "mldsa65Verify"); ok {
				if pqv, ok := pqvValue.(string); ok && len(pqv) > 0 {
					params["pqv"] = pqv
				}
			}
			if spxValue, ok := searchKey(realitySettings, "spiderX"); ok {
				if spx, ok := spxValue.(string); ok && len(spx) > 0 {
					params["spx"] = spx
				} else {
					params["spx"] = "/" + random.Seq(15)
				}
			} else {
				params["spx"] = "/" + random.Seq(15)
			}
		}

		if streamNetwork == "tcp" && len(client.Flow) > 0 {
			params["flow"] = client.Flow
		}
	}

	if security != "tls" && security != "reality" {
		params["security"] = "none"
	}

	externalProxies, _ := stream["externalProxy"].([]interface{})

	if len(externalProxies) > 0 {
		links := ""
		for index, externalProxy := range externalProxies {
			ep, ok := externalProxy.(map[string]interface{})
			if !ok {
				continue
			}
			dest, _ := ep["dest"].(string)
			port := 0
			if p, ok := ep["port"].(float64); ok {
				port = int(p)
			} else if p, ok := ep["port"].(int); ok {
				port = p
			}
			link := fmt.Sprintf("vless://%s@%s:%d", uuid, dest, port)

			epParams := make(map[string]string)
			for k, v := range params {
				epParams[k] = v
			}
			applyExternalProxyTlsParams(epParams, ep, security)

			url, _ := url.Parse(link)
			q := url.Query()

			for k, v := range epParams {
				q.Add(k, v)
			}

			// Set the new query values on the URL
			url.RawQuery = formatRawQuery(q)

			remark, _ := ep["remark"].(string)
			url.Fragment = s.genRemark(inbound, email, remark)

			if index > 0 {
				links += "\n"
			}
			links += url.String()
		}
		return links
	}

	link := fmt.Sprintf("vless://%s@%s:%d", uuid, address, port)
	url, _ := url.Parse(link)
	q := url.Query()

	for k, v := range params {
		q.Add(k, v)
	}

	// Set the new query values on the URL
	url.RawQuery = formatRawQuery(q)

	url.Fragment = s.genRemark(inbound, email, "")
	return url.String()
}

func (s *SubService) genTrojanLink(inbound *model.Inbound, email string, client model.Client) string {
	address := s.address
	if inbound.Protocol != model.Trojan {
		return ""
	}
	var stream map[string]interface{}
	json.Unmarshal([]byte(inbound.StreamSettings), &stream)
	password := client.Password
	port := inbound.Port
	streamNetwork, _ := stream["network"].(string)
	params := make(map[string]string)
	params["type"] = streamNetwork

	switch streamNetwork {
	case "tcp":
		if tcp, ok := stream["tcpSettings"].(map[string]interface{}); ok {
			if header, ok := tcp["header"].(map[string]interface{}); ok {
				typeStr, _ := header["type"].(string)
				if typeStr == "http" {
					if request, ok := header["request"].(map[string]interface{}); ok {
						if requestPath, ok := request["path"].([]interface{}); ok && len(requestPath) > 0 {
							if pathStr, ok := requestPath[0].(string); ok {
								params["path"] = pathStr
							}
						}
						if headers, ok := request["headers"].(map[string]interface{}); ok {
							params["host"] = searchHost(headers)
						}
						params["headerType"] = "http"
					}
				}
			}
		}
	case "kcp":
		if kcp, ok := stream["kcpSettings"].(map[string]interface{}); ok {
			if header, ok := kcp["header"].(map[string]interface{}); ok {
				if hType, ok := header["type"].(string); ok {
					params["headerType"] = hType
				}
			}
			if seed, ok := kcp["seed"].(string); ok {
				params["seed"] = seed
			}
		}
	case "ws":
		if ws, ok := stream["wsSettings"].(map[string]interface{}); ok {
			if path, ok := ws["path"].(string); ok {
				params["path"] = path
			}
			if host, ok := ws["host"].(string); ok && len(host) > 0 {
				params["host"] = host
			} else if headers, ok := ws["headers"].(map[string]interface{}); ok {
				params["host"] = searchHost(headers)
			}
		}
	case "grpc":
		if grpc, ok := stream["grpcSettings"].(map[string]interface{}); ok {
			if serviceName, ok := grpc["serviceName"].(string); ok {
				params["serviceName"] = serviceName
			}
			if authority, ok := grpc["authority"].(string); ok && len(authority) > 0 {
				params["authority"] = authority
			}
			if multiMode, ok := grpc["multiMode"].(bool); ok && multiMode {
				params["mode"] = "multi"
			}
		}
	case "httpupgrade":
		if httpupgrade, ok := stream["httpupgradeSettings"].(map[string]interface{}); ok {
			if path, ok := httpupgrade["path"].(string); ok {
				params["path"] = path
			}
			if host, ok := httpupgrade["host"].(string); ok && len(host) > 0 {
				params["host"] = host
			} else if headers, ok := httpupgrade["headers"].(map[string]interface{}); ok {
				params["host"] = searchHost(headers)
			}
		}
	case "xhttp", "splithttp":
		xhttp, ok := stream["xhttpSettings"].(map[string]interface{})
		if !ok {
			xhttp, ok = stream["splithttpSettings"].(map[string]interface{})
		}
		if ok && xhttp != nil {
			if path, ok := xhttp["path"].(string); ok {
				params["path"] = path
			}
			if host, ok := xhttp["host"].(string); ok && len(host) > 0 {
				params["host"] = host
			} else if headers, ok := xhttp["headers"].(map[string]interface{}); ok {
				params["host"] = searchHost(headers)
			}
			if mode, ok := xhttp["mode"].(string); ok {
				params["mode"] = mode
			}
		}
	}
	addFinalMaskParam(params, stream)
	security, _ := stream["security"].(string)
	if security == "tls" {
		params["security"] = "tls"
		tlsSetting, _ := stream["tlsSettings"].(map[string]interface{})
		alpns, _ := tlsSetting["alpn"].([]interface{})
		var alpn []string
		for _, a := range alpns {
			alpn = append(alpn, a.(string))
		}
		if len(alpn) > 0 {
			params["alpn"] = strings.Join(alpn, ",")
		}
		if sniValue, ok := searchKey(tlsSetting, "serverName"); ok {
			params["sni"], _ = sniValue.(string)
		}

		tlsSettings, _ := searchKey(tlsSetting, "settings")
		if tlsSetting != nil {
			if fpValue, ok := searchKey(tlsSettings, "fingerprint"); ok {
				params["fp"], _ = fpValue.(string)
			}
			if echValue, ok := searchKey(tlsSettings, "echConfigList"); ok {
				if ech, ok := echValue.(string); ok && strings.TrimSpace(ech) != "" {
					params["ech"] = strings.TrimSpace(ech)
				}
			}
		}
		if echValue, ok := searchKey(tlsSetting, "echConfigList"); ok && params["ech"] == "" {
			if ech, ok := echValue.(string); ok && strings.TrimSpace(ech) != "" {
				params["ech"] = strings.TrimSpace(ech)
			}
		}
	}

	if security == "reality" {
		params["security"] = "reality"
		realitySetting, _ := stream["realitySettings"].(map[string]interface{})
		realitySettings, _ := searchKey(realitySetting, "settings")
		if realitySetting != nil {
			if sniValue, ok := searchKey(realitySetting, "serverNames"); ok {
				if sNames, ok := sniValue.([]interface{}); ok && len(sNames) > 0 {
					idx := random.Num(len(sNames))
					if s, ok := sNames[idx].(string); ok {
						params["sni"] = s
					} else {
						params["sni"] = fmt.Sprint(sNames[idx])
					}
				}
			}
			if pbkValue, ok := searchKey(realitySettings, "publicKey"); ok {
				params["pbk"], _ = pbkValue.(string)
			}
			if sidValue, ok := searchKey(realitySetting, "shortIds"); ok {
				if shortIds, ok := sidValue.([]interface{}); ok && len(shortIds) > 0 {
					idx := random.Num(len(shortIds))
					if s, ok := shortIds[idx].(string); ok {
						params["sid"] = s
					} else {
						params["sid"] = fmt.Sprint(shortIds[idx])
					}
				}
			}
			if fpValue, ok := searchKey(realitySettings, "fingerprint"); ok {
				if fp, ok := fpValue.(string); ok && len(fp) > 0 {
					params["fp"] = fp
				}
			}
			if pqvValue, ok := searchKey(realitySettings, "mldsa65Verify"); ok {
				if pqv, ok := pqvValue.(string); ok && len(pqv) > 0 {
					params["pqv"] = pqv
				}
			}
			if spxValue, ok := searchKey(realitySettings, "spiderX"); ok {
				if spx, ok := spxValue.(string); ok && len(spx) > 0 {
					params["spx"] = spx
				} else {
					params["spx"] = "/" + random.Seq(15)
				}
			} else {
				params["spx"] = "/" + random.Seq(15)
			}
		}

		if streamNetwork == "tcp" && len(client.Flow) > 0 {
			params["flow"] = client.Flow
		}
	}

	if security != "tls" && security != "reality" {
		params["security"] = "none"
	}

	externalProxies, _ := stream["externalProxy"].([]interface{})

	if len(externalProxies) > 0 {
		links := ""
		for index, externalProxy := range externalProxies {
			ep, ok := externalProxy.(map[string]interface{})
			if !ok {
				continue
			}
			dest, _ := ep["dest"].(string)
			port := 0
			if p, ok := ep["port"].(float64); ok {
				port = int(p)
			} else if p, ok := ep["port"].(int); ok {
				port = p
			}
			link := fmt.Sprintf("trojan://%s@%s:%d", password, dest, port)

			epParams := make(map[string]string)
			for k, v := range params {
				epParams[k] = v
			}
			applyExternalProxyTlsParams(epParams, ep, security)

			url, _ := url.Parse(link)
			q := url.Query()

			for k, v := range epParams {
				q.Add(k, v)
			}

			// Set the new query values on the URL
			url.RawQuery = formatRawQuery(q)

			remark, _ := ep["remark"].(string)
			url.Fragment = s.genRemark(inbound, email, remark)

			if index > 0 {
				links += "\n"
			}
			links += url.String()
		}
		return links
	}

	link := fmt.Sprintf("trojan://%s@%s:%d", password, address, port)

	url, _ := url.Parse(link)
	q := url.Query()

	for k, v := range params {
		q.Add(k, v)
	}

	// Set the new query values on the URL
	url.RawQuery = formatRawQuery(q)

	url.Fragment = s.genRemark(inbound, email, "")
	return url.String()
}

func (s *SubService) genShadowsocksLink(inbound *model.Inbound, email string, client model.Client) string {
	address := s.address
	if inbound.Protocol != model.Shadowsocks {
		return ""
	}
	var stream map[string]interface{}
	json.Unmarshal([]byte(inbound.StreamSettings), &stream)

	var settings map[string]interface{}
	json.Unmarshal([]byte(inbound.Settings), &settings)
	inboundPassword, _ := settings["password"].(string)
	method, _ := settings["method"].(string)
	streamNetwork, _ := stream["network"].(string)
	params := make(map[string]string)
	params["type"] = streamNetwork

	switch streamNetwork {
	case "tcp":
		if tcp, ok := stream["tcpSettings"].(map[string]interface{}); ok {
			if header, ok := tcp["header"].(map[string]interface{}); ok {
				typeStr, _ := header["type"].(string)
				if typeStr == "http" {
					if request, ok := header["request"].(map[string]interface{}); ok {
						if requestPath, ok := request["path"].([]interface{}); ok && len(requestPath) > 0 {
							if pathStr, ok := requestPath[0].(string); ok {
								params["path"] = pathStr
							}
						}
						if headers, ok := request["headers"].(map[string]interface{}); ok {
							params["host"] = searchHost(headers)
						}
						params["headerType"] = "http"
					}
				}
			}
		}
	case "kcp":
		if kcp, ok := stream["kcpSettings"].(map[string]interface{}); ok {
			if header, ok := kcp["header"].(map[string]interface{}); ok {
				if hType, ok := header["type"].(string); ok {
					params["headerType"] = hType
				}
			}
			if seed, ok := kcp["seed"].(string); ok {
				params["seed"] = seed
			}
		}
	case "ws":
		if ws, ok := stream["wsSettings"].(map[string]interface{}); ok {
			if path, ok := ws["path"].(string); ok {
				params["path"] = path
			}
			if host, ok := ws["host"].(string); ok && len(host) > 0 {
				params["host"] = host
			} else if headers, ok := ws["headers"].(map[string]interface{}); ok {
				params["host"] = searchHost(headers)
			}
		}
	case "grpc":
		if grpc, ok := stream["grpcSettings"].(map[string]interface{}); ok {
			if serviceName, ok := grpc["serviceName"].(string); ok {
				params["serviceName"] = serviceName
			}
			if authority, ok := grpc["authority"].(string); ok && len(authority) > 0 {
				params["authority"] = authority
			}
			if multiMode, ok := grpc["multiMode"].(bool); ok && multiMode {
				params["mode"] = "multi"
			}
		}
	case "httpupgrade":
		if httpupgrade, ok := stream["httpupgradeSettings"].(map[string]interface{}); ok {
			if path, ok := httpupgrade["path"].(string); ok {
				params["path"] = path
			}
			if host, ok := httpupgrade["host"].(string); ok && len(host) > 0 {
				params["host"] = host
			} else if headers, ok := httpupgrade["headers"].(map[string]interface{}); ok {
				params["host"] = searchHost(headers)
			}
		}
	case "xhttp", "splithttp":
		xhttp, ok := stream["xhttpSettings"].(map[string]interface{})
		if !ok {
			xhttp, ok = stream["splithttpSettings"].(map[string]interface{})
		}
		if ok && xhttp != nil {
			if path, ok := xhttp["path"].(string); ok {
				params["path"] = path
			}
			if host, ok := xhttp["host"].(string); ok && len(host) > 0 {
				params["host"] = host
			} else if headers, ok := xhttp["headers"].(map[string]interface{}); ok {
				params["host"] = searchHost(headers)
			}
			if mode, ok := xhttp["mode"].(string); ok {
				params["mode"] = mode
			}
		}
	}

	addFinalMaskParam(params, stream)

	security, _ := stream["security"].(string)
	if security == "tls" {
		params["security"] = "tls"
		tlsSetting, _ := stream["tlsSettings"].(map[string]interface{})
		alpns, _ := tlsSetting["alpn"].([]interface{})
		var alpn []string
		for _, a := range alpns {
			alpn = append(alpn, a.(string))
		}
		if len(alpn) > 0 {
			params["alpn"] = strings.Join(alpn, ",")
		}
		if sniValue, ok := searchKey(tlsSetting, "serverName"); ok {
			params["sni"], _ = sniValue.(string)
		}

		tlsSettings, _ := searchKey(tlsSetting, "settings")
		if tlsSetting != nil {
			if fpValue, ok := searchKey(tlsSettings, "fingerprint"); ok {
				params["fp"], _ = fpValue.(string)
			}
			if echValue, ok := searchKey(tlsSettings, "echConfigList"); ok {
				if ech, ok := echValue.(string); ok && strings.TrimSpace(ech) != "" {
					params["ech"] = strings.TrimSpace(ech)
				}
			}
		}
		if echValue, ok := searchKey(tlsSetting, "echConfigList"); ok && params["ech"] == "" {
			if ech, ok := echValue.(string); ok && strings.TrimSpace(ech) != "" {
				params["ech"] = strings.TrimSpace(ech)
			}
		}
	}

	var encPart string
	clientPwd := client.Password
	if client.SSPassword != "" {
		clientPwd = client.SSPassword
	}
	encPart = fmt.Sprintf("%s:%s", method, clientPwd)
	if len(method) > 0 && method[0] == '2' {
		if inboundPassword != "" {
			encPart = fmt.Sprintf("%s:%s:%s", method, inboundPassword, clientPwd)
		}
	}

	externalProxies, _ := stream["externalProxy"].([]interface{})

	if len(externalProxies) > 0 {
		links := ""
		for index, externalProxy := range externalProxies {
			ep, ok := externalProxy.(map[string]interface{})
			if !ok {
				continue
			}
			dest, _ := ep["dest"].(string)
			port := 0
			if p, ok := ep["port"].(float64); ok {
				port = int(p)
			} else if p, ok := ep["port"].(int); ok {
				port = p
			}
			link := fmt.Sprintf("ss://%s@%s:%d", base64.StdEncoding.EncodeToString([]byte(encPart)), dest, port)

			epParams := make(map[string]string)
			for k, v := range params {
				epParams[k] = v
			}
			applyExternalProxyTlsParams(epParams, ep, security)

			url, _ := url.Parse(link)
			q := url.Query()

			for k, v := range epParams {
				q.Add(k, v)
			}

			// Set the new query values on the URL
			url.RawQuery = formatRawQuery(q)

			remark, _ := ep["remark"].(string)
			url.Fragment = s.genRemark(inbound, email, remark)

			if index > 0 {
				links += "\n"
			}
			links += url.String()
		}
		return links
	}

	link := fmt.Sprintf("ss://%s@%s:%d", base64.StdEncoding.EncodeToString([]byte(encPart)), address, inbound.Port)
	url, _ := url.Parse(link)
	q := url.Query()

	for k, v := range params {
		q.Add(k, v)
	}

	// Set the new query values on the URL
	url.RawQuery = formatRawQuery(q)

	url.Fragment = s.genRemark(inbound, email, "")
	return url.String()
}

func (s *SubService) genRemark(inbound *model.Inbound, email string, extra string) string {
	remarkModel := "-ieo"
	if s != nil && s.remarkModel != "" {
		remarkModel = s.remarkModel
	} else if s != nil {
		s.remarkModel = "-ieo"
	}
	separationChar := string(remarkModel[0])
	orderChars := remarkModel[1:]
	orders := map[byte]string{
		'i': "",
		'e': "",
		'o': "",
	}
	if len(email) > 0 {
		orders['e'] = email
	}
	if len(inbound.Remark) > 0 {
		orders['i'] = inbound.Remark
	}
	if len(extra) > 0 {
		orders['o'] = extra
	}

	var remark []string
	for i := 0; i < len(orderChars); i++ {
		char := orderChars[i]
		order, exists := orders[char]
		if exists && order != "" {
			remark = append(remark, order)
		}
	}

	if s.showInfo {
		statsExist := false
		var stats xray.ClientTraffic
		for _, clientStat := range inbound.ClientStats {
			if clientStat.Email == email {
				stats = clientStat
				statsExist = true
				break
			}
		}

		// Get remained days
		if statsExist {
			if !stats.Enable {
				return fmt.Sprintf("⛔️N/A%s%s", separationChar, strings.Join(remark, separationChar))
			}
			if vol := stats.Total - (stats.Up + stats.Down); vol > 0 {
				remark = append(remark, fmt.Sprintf("%s%s", common.FormatTraffic(vol), "📊"))
			}
			now := time.Now().Unix()
			switch exp := stats.ExpiryTime / 1000; {
			case exp > 0:
				remainingSeconds := exp - now
				days := remainingSeconds / 86400
				hours := (remainingSeconds % 86400) / 3600
				minutes := (remainingSeconds % 3600) / 60
				if days > 0 {
					if hours > 0 {
						remark = append(remark, fmt.Sprintf("%dD,%dH⏳", days, hours))
					} else {
						remark = append(remark, fmt.Sprintf("%dD⏳", days))
					}
				} else if hours > 0 {
					remark = append(remark, fmt.Sprintf("%dH⏳", hours))
				} else {
					remark = append(remark, fmt.Sprintf("%dM⏳", minutes))
				}
			case exp < 0:
				days := exp / -86400
				hours := (exp % -86400) / 3600
				minutes := (exp % -3600) / 60
				if days > 0 {
					if hours > 0 {
						remark = append(remark, fmt.Sprintf("%dD,%dH⏳", days, hours))
					} else {
						remark = append(remark, fmt.Sprintf("%dD⏳", days))
					}
				} else if hours > 0 {
					remark = append(remark, fmt.Sprintf("%dH⏳", hours))
				} else {
					remark = append(remark, fmt.Sprintf("%dM⏳", minutes))
				}
			}
		}
	}
	return strings.Join(remark, separationChar)
}

func searchKey(data interface{}, key string) (interface{}, bool) {
	switch val := data.(type) {
	case map[string]interface{}:
		for k, v := range val {
			if k == key {
				return v, true
			}
			if result, ok := searchKey(v, key); ok {
				return result, true
			}
		}
	case []interface{}:
		for _, v := range val {
			if result, ok := searchKey(v, key); ok {
				return result, true
			}
		}
	}
	return nil, false
}

func searchHost(headers interface{}) string {
	data, ok := headers.(map[string]interface{})
	if !ok {
		return ""
	}
	for k, v := range data {
		if strings.EqualFold(k, "host") {
			switch val := v.(type) {
			case string:
				return val
			case []string:
				if len(val) > 0 {
					return val[0]
				}
			case []interface{}:
				if len(val) > 0 {
					if s, ok := val[0].(string); ok {
						return s
					}
					return fmt.Sprint(val[0])
				}
			}
		}
	}

	return ""
}

// getClientFinalMaskString returns the serialized client-ready finalmask object in JSON.
// Port hopping, kept in the inbound as quicParams.udpHop for share links, reaches
// the client as the udphop mask the core expects, and filter masks are stripped.
func getClientFinalMaskString(stream map[string]interface{}) string {
	if stream == nil {
		return ""
	}
	finalmask, ok := stream["finalmask"].(map[string]interface{})
	if !ok || len(finalmask) == 0 {
		return ""
	}
	raw, err := json.Marshal(finalmask)
	if err != nil {
		return ""
	}
	clientStream := map[string]any{}
	if json.Unmarshal([]byte(`{"finalmask":`+string(raw)+`}`), &clientStream) != nil {
		return ""
	}
	xray.MoveUDPHopToMask(clientStream)
	xray.StripFilterMasks(clientStream)
	fm, _ := clientStream["finalmask"].(map[string]any)
	if len(fm) == 0 {
		return ""
	}
	if fmJSON, err := json.Marshal(fm); err == nil {
		return string(fmJSON)
	}
	return ""
}

// addFinalMaskParam shares the inbound's finalmask as "fm", which Xray's share
// link standard defines as the whole object in JSON.
func addFinalMaskParam(params map[string]string, stream map[string]interface{}) {
	if fmStr := getClientFinalMaskString(stream); fmStr != "" {
		params["fm"] = fmStr
	}
}

func applyExternalProxyTlsParams(params map[string]string, ep map[string]interface{}, defaultSecurity string) {
	forceTls, _ := ep["forceTls"].(string)
	if forceTls == "none" {
		params["security"] = "none"
		delete(params, "sni")
		delete(params, "alpn")
		delete(params, "fp")
		delete(params, "ech")
		delete(params, "insecure")
		return
	}

	isTls := forceTls == "tls" || (forceTls == "same" && defaultSecurity == "tls")
	if !isTls {
		if forceTls != "" && forceTls != "same" {
			params["security"] = forceTls
		}
		return
	}

	params["security"] = "tls"
	epTls, _ := ep["tlsSettings"].(map[string]interface{})
	if epTls == nil {
		return
	}

	if sni, ok := searchKey(epTls, "serverName"); ok {
		if s, ok := sni.(string); ok && strings.TrimSpace(s) != "" {
			params["sni"] = strings.TrimSpace(s)
		}
	} else if sni, ok := searchKey(epTls, "sni"); ok {
		if s, ok := sni.(string); ok && strings.TrimSpace(s) != "" {
			params["sni"] = strings.TrimSpace(s)
		}
	}

	if alpns, ok := epTls["alpn"].([]interface{}); ok && len(alpns) > 0 {
		var alpnList []string
		for _, a := range alpns {
			if str, ok := a.(string); ok && strings.TrimSpace(str) != "" {
				alpnList = append(alpnList, strings.TrimSpace(str))
			}
		}
		if len(alpnList) > 0 {
			params["alpn"] = strings.Join(alpnList, ",")
		}
	} else if alpnStr, ok := epTls["alpn"].(string); ok && strings.TrimSpace(alpnStr) != "" {
		params["alpn"] = strings.TrimSpace(alpnStr)
	}

	if fp, ok := searchKey(epTls, "fingerprint"); ok {
		if s, ok := fp.(string); ok && strings.TrimSpace(s) != "" {
			params["fp"] = strings.TrimSpace(s)
		}
	}

	if ech, ok := searchKey(epTls, "echConfigList"); ok {
		if s, ok := ech.(string); ok && strings.TrimSpace(s) != "" {
			params["ech"] = strings.TrimSpace(s)
		}
	} else if ech, ok := searchKey(epTls, "ech"); ok {
		if s, ok := ech.(string); ok && strings.TrimSpace(s) != "" {
			params["ech"] = strings.TrimSpace(s)
		}
	}

	if insecure, ok := searchKey(epTls, "allowInsecure"); ok {
		if isInsecure, ok := insecure.(bool); ok {
			if isInsecure {
				params["insecure"] = "1"
			} else {
				delete(params, "insecure")
			}
		}
	}
}
