package service

import (
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"x-ui/internal/database"
	"x-ui/internal/database/model"
	"x-ui/internal/logger"
	"x-ui/internal/util/random"
	"x-ui/internal/util/wireguard"
	"x-ui/xray"

	"gorm.io/gorm"
)

// NodeClientService handles CRUD operations for NodeClient records.
// It works exclusively against the SQLite DB via GORM; no direct xray API calls
// are made from this service layer — only the xray restart flag is set.
type NodeClientService struct{}

// ---------------------------------------------------------------------------
// Read helpers
// ---------------------------------------------------------------------------

// ClientDetail bundles a NodeClient with its active links, aggregated traffic, and connected devices.
type ClientDetail struct {
	model.NodeClient
	Links   []model.NodeClientLink `json:"links"`
	Traffic *xray.ClientTraffic    `json:"traffic"`
	Devices []model.ClientDevice   `json:"devices"`
}

// GetAll returns all NodeClient records.
func (s *NodeClientService) GetAll() ([]*model.NodeClient, error) {
	db := database.GetDB()
	var clients []*model.NodeClient
	err := db.Model(model.NodeClient{}).Find(&clients).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, err
	}
	return clients, nil
}

// GetAllWithDetails returns all NodeClient records with their links, traffic, and devices populated.
func (s *NodeClientService) GetAllWithDetails() ([]*ClientDetail, error) {
	db := database.GetDB()
	var clients []*model.NodeClient
	err := db.Model(model.NodeClient{}).Order("id asc").Find(&clients).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, err
	}

	var allLinks []model.NodeClientLink
	_ = db.Table("node_client_links").
		Joins("JOIN inbounds ON inbounds.id = node_client_links.inbound_id").
		Select("node_client_links.*").
		Find(&allLinks).Error

	linksByClient := make(map[int][]model.NodeClientLink, len(allLinks))
	for _, l := range allLinks {
		linksByClient[l.NodeClientId] = append(linksByClient[l.NodeClientId], l)
	}

	var allTraffics []xray.ClientTraffic
	_ = db.Find(&allTraffics).Error

	trafficsByNodeClientId := make(map[int][]xray.ClientTraffic)
	trafficsByEmail := make(map[string][]xray.ClientTraffic)
	for _, t := range allTraffics {
		if t.NodeClientId != nil && *t.NodeClientId > 0 {
			trafficsByNodeClientId[*t.NodeClientId] = append(trafficsByNodeClientId[*t.NodeClientId], t)
		}
		if t.Email != "" {
			le := strings.ToLower(t.Email)
			trafficsByEmail[le] = append(trafficsByEmail[le], t)
		}
	}

	var allDevices []model.ClientDevice
	_ = db.Order("last_seen desc").Find(&allDevices).Error

	devicesByClientId := make(map[int][]model.ClientDevice)
	devicesBySubId := make(map[string][]model.ClientDevice)
	for _, d := range allDevices {
		if d.NodeClientId > 0 {
			devicesByClientId[d.NodeClientId] = append(devicesByClientId[d.NodeClientId], d)
		}
		if d.SubID != "" {
			devicesBySubId[d.SubID] = append(devicesBySubId[d.SubID], d)
		}
	}

	results := make([]*ClientDetail, 0, len(clients))
	for _, nc := range clients {
		links := linksByClient[nc.Id]
		if links == nil {
			links = []model.NodeClientLink{}
		}

		var rows []xray.ClientTraffic
		seenTrafficIds := make(map[int]bool)
		if ncRows, ok := trafficsByNodeClientId[nc.Id]; ok {
			for _, r := range ncRows {
				if !seenTrafficIds[r.Id] {
					seenTrafficIds[r.Id] = true
					rows = append(rows, r)
				}
			}
		}
		if nc.Email != "" {
			if emailRows, ok := trafficsByEmail[strings.ToLower(nc.Email)]; ok {
				for _, r := range emailRows {
					if !seenTrafficIds[r.Id] {
						seenTrafficIds[r.Id] = true
						rows = append(rows, r)
					}
				}
			}
		}

		traffic := aggregateTrafficRows(rows, nc.TotalGB, nc.ExpiryTime, nc.Id)
		if traffic.Email == "" {
			traffic.Email = nc.Email
		}

		var clientDevs []model.ClientDevice
		if devs, ok := devicesByClientId[nc.Id]; ok {
			clientDevs = append(clientDevs, devs...)
		}
		if nc.SubID != "" {
			if devs, ok := devicesBySubId[nc.SubID]; ok {
				clientDevs = append(clientDevs, devs...)
			}
		}
		devices := DeduplicateDevices(clientDevs)

		results = append(results, &ClientDetail{
			NodeClient: *nc,
			Links:      links,
			Traffic:    traffic,
			Devices:    devices,
		})
	}
	return results, nil
}

// GetByID returns a single NodeClient by primary key.
func (s *NodeClientService) GetByID(id int) (*model.NodeClient, error) {
	db := database.GetDB()
	nc := &model.NodeClient{}
	err := db.Model(model.NodeClient{}).First(nc, id).Error
	if err != nil {
		return nil, err
	}
	return nc, nil
}

// GetDevices returns all recorded devices for a NodeClient.
func (s *NodeClientService) GetDevices(id int) ([]model.ClientDevice, error) {
	db := database.GetDB()
	var nc model.NodeClient
	if err := db.First(&nc, id).Error; err != nil {
		return nil, err
	}
	var devices []model.ClientDevice
	err := db.Where("node_client_id = ? OR (sub_id != '' AND sub_id = ?)", nc.Id, nc.SubID).
		Order("last_seen desc").
		Find(&devices).Error
	if err != nil {
		return nil, err
	}
	return DeduplicateDevices(devices), nil
}

func getBaseApp(clientApp string) string {
	clientApp = strings.TrimSpace(clientApp)
	if idx := strings.Index(clientApp, " "); idx != -1 {
		return clientApp[:idx]
	}
	return clientApp
}

func isGenericModel(model string) bool {
	m := strings.ToLower(strings.TrimSpace(model))
	return m == "" || m == "device" || m == "iphone" || m == "ipad" || m == "windows pc" || m == "mac" || m == "linux pc"
}

func isSameDevice(a, b model.ClientDevice) bool {
	if a.Id > 0 && b.Id > 0 && a.Id == b.Id {
		return true
	}
	if a.HWID != "" && b.HWID != "" {
		return strings.EqualFold(a.HWID, b.HWID)
	}

	if a.Model != "" && b.Model != "" && !isGenericModel(a.Model) && !isGenericModel(b.Model) {
		if strings.EqualFold(a.Model, b.Model) {
			return true
		}
	}

	baseAppA := strings.ToLower(getBaseApp(a.ClientApp))
	baseAppB := strings.ToLower(getBaseApp(b.ClientApp))
	if baseAppA != "" && baseAppB != "" && baseAppA == baseAppB {
		if a.Model == "" || b.Model == "" || isGenericModel(a.Model) || isGenericModel(b.Model) || strings.EqualFold(a.Model, b.Model) {
			return true
		}
	}

	if a.Model != "" && b.Model != "" && strings.EqualFold(a.Model, b.Model) {
		if a.OS != "" && b.OS != "" && strings.EqualFold(a.OS, b.OS) {
			return true
		}
	}

	if a.UserAgent != "" && b.UserAgent != "" && a.UserAgent == b.UserAgent {
		return true
	}

	if (a.Model == "" || isGenericModel(a.Model)) && (b.Model == "" || isGenericModel(b.Model)) && a.ClientApp == "" && b.ClientApp == "" {
		if a.IP != "" && b.IP != "" && a.IP == b.IP {
			return true
		}
	}

	return false
}

// DeduplicateDevices removes duplicate device records, retaining the most recently seen entry.
func DeduplicateDevices(devices []model.ClientDevice) []model.ClientDevice {
	if len(devices) <= 1 {
		if devices == nil {
			return []model.ClientDevice{}
		}
		return devices
	}

	result := make([]model.ClientDevice, 0, len(devices))
	for _, d := range devices {
		duplicate := false
		for _, existing := range result {
			if isSameDevice(d, existing) {
				duplicate = true
				break
			}
		}
		if !duplicate {
			result = append(result, d)
		}
	}
	return result
}

// ClearDevices removes all device records for a NodeClient and resets its device fields.
func (s *NodeClientService) ClearDevices(id int) error {
	db := database.GetDB()
	var nc model.NodeClient
	if err := db.First(&nc, id).Error; err != nil {
		return err
	}
	if err := db.Where("node_client_id = ? OR (sub_id != '' AND sub_id = ?)", nc.Id, nc.SubID).
		Delete(&model.ClientDevice{}).Error; err != nil {
		return err
	}
	return db.Model(&nc).Updates(map[string]any{
		"device_model":    "",
		"device_hwid":     "",
		"last_user_agent": "",
		"last_client_app": "",
		"last_os":         "",
	}).Error
}

// GetByEmail returns a single NodeClient looked up by email.
func (s *NodeClientService) GetByEmail(email string) (*model.NodeClient, error) {
	db := database.GetDB()
	nc := &model.NodeClient{}
	err := db.Model(model.NodeClient{}).Where("email = ?", email).First(nc).Error
	if err != nil {
		return nil, err
	}
	return nc, nil
}

// GetBySubID returns a single NodeClient looked up by SubID.
func (s *NodeClientService) GetBySubID(subId string) (*model.NodeClient, error) {
	db := database.GetDB()
	nc := &model.NodeClient{}
	err := db.Model(model.NodeClient{}).Where("sub_id = ?", subId).First(nc).Error
	if err != nil {
		return nil, err
	}
	return nc, nil
}

// ---------------------------------------------------------------------------
// Uniqueness helpers
// ---------------------------------------------------------------------------

func containsIgnoreCase(slice []string, s string) bool {
	lower := strings.ToLower(s)
	for _, v := range slice {
		if strings.ToLower(v) == lower {
			return true
		}
	}
	return false
}

// checkEmailUnique verifies that the given email does not already exist in the
// node_clients table (excluding ignoreID > 0).
func (s *NodeClientService) checkEmailUnique(email string, ignoreID int) error {
	if email == "" {
		return nil
	}
	db := database.GetDB()

	query := db.Model(model.NodeClient{}).Where("LOWER(email) = LOWER(?)", email)
	if ignoreID > 0 {
		query = query.Where("id != ?", ignoreID)
	}
	var count int64
	if err := query.Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return fmt.Errorf("email already exists: %s", email)
	}
	return nil
}

// checkSubIDUnique verifies that the given SubID does not already exist in the
// node_clients table (excluding ignoreID > 0).
func (s *NodeClientService) checkSubIDUnique(subId string, ignoreID int) error {
	if subId == "" {
		return nil
	}
	db := database.GetDB()

	query := db.Model(model.NodeClient{}).Where("sub_id = ?", subId)
	if ignoreID > 0 {
		query = query.Where("id != ?", ignoreID)
	}
	var count int64
	if err := query.Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return fmt.Errorf("subId already exists: %s", subId)
	}
	return nil
}

// ---------------------------------------------------------------------------
// CRUD — Create
// ---------------------------------------------------------------------------

// Create validates uniqueness and persists a new NodeClient record.
// Requirements: 1.2, 1.3, 1.4, 1.5
func (s *NodeClientService) Create(nc *model.NodeClient) error {
	if err := s.checkEmailUnique(nc.Email, 0); err != nil {
		return err
	}
	if err := s.checkSubIDUnique(nc.SubID, 0); err != nil {
		return err
	}
	nc.Secret = model.EnsureMtprotoSecret(nc.Secret, "")

	priv, pub, err := wireguard.EnsureWireguardKeypair(nc.PrivateKey, nc.PublicKey)
	if err == nil {
		nc.PrivateKey = priv
		nc.PublicKey = pub
	}
	if nc.PreSharedKey == "" && nc.Psk != "" {
		nc.PreSharedKey = nc.Psk
	}
	if !wireguard.IsValidWireguardKey(nc.PreSharedKey) {
		if psk, err := wireguard.GenerateWireguardPSK(); err == nil {
			nc.PreSharedKey = psk
		}
	}
	nc.Psk = nc.PreSharedKey

	db := database.GetDB()
	return db.Create(nc).Error
}

// ---------------------------------------------------------------------------
// CRUD — Update
// ---------------------------------------------------------------------------

// Update validates uniqueness (excluding the current record) and persists
// changes. If credentials or enable status changed, it hot-syncs with running Xray
// without restarting Xray unless WireGuard or API error.
// Requirements: 8.1, 8.2
func (s *NodeClientService) Update(nc *model.NodeClient) (bool, error) {
	if err := s.checkEmailUnique(nc.Email, nc.Id); err != nil {
		return false, err
	}
	if err := s.checkSubIDUnique(nc.SubID, nc.Id); err != nil {
		return false, err
	}
	nc.Secret = model.EnsureMtprotoSecret(nc.Secret, "")

	priv, pub, err := wireguard.EnsureWireguardKeypair(nc.PrivateKey, nc.PublicKey)
	if err == nil {
		nc.PrivateKey = priv
		nc.PublicKey = pub
	}
	if nc.PreSharedKey == "" && nc.Psk != "" {
		nc.PreSharedKey = nc.Psk
	}
	if !wireguard.IsValidWireguardKey(nc.PreSharedKey) {
		if psk, err := wireguard.GenerateWireguardPSK(); err == nil {
			nc.PreSharedKey = psk
		}
	}
	nc.Psk = nc.PreSharedKey

	db := database.GetDB()

	// Capture previous state to check if credentials or enable status changed
	oldNC := &model.NodeClient{}
	hasOld := false
	if err := db.First(oldNC, nc.Id).Error; err == nil {
		hasOld = true
	}

	tx := db.Begin()
	if tx.Error != nil {
		return false, tx.Error
	}
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			panic(r)
		}
	}()

	if err := tx.Save(nc).Error; err != nil {
		tx.Rollback()
		return false, err
	}

	// Keep each linked traffic row's node-client metadata in sync while
	// preserving its accumulated upload and download counters.
	trafficUpdates := map[string]interface{}{
		"email":       nc.Email,
		"total":       nc.TotalGB,
		"expiry_time": nc.ExpiryTime,
		"reset":       nc.Reset,
	}
	trafficEnable := false
	now := time.Now().Unix() * 1000
	if !nc.Enable {
		trafficUpdates["enable"] = false
	} else {
		isExhausted := false
		if nc.ExpiryTime > 0 && nc.ExpiryTime <= now {
			isExhausted = true
		}
		if !isExhausted && nc.TotalGB > 0 {
			aggregated, _ := s.GetAggregatedTraffic(nc.Id, tx)
			if aggregated != nil && (aggregated.Up+aggregated.Down) >= nc.TotalGB {
				isExhausted = true
			}
		}
		trafficEnable = !isExhausted
		trafficUpdates["enable"] = trafficEnable
	}

	var disabledCount int64
	tx.Model(&xray.ClientTraffic{}).
		Where("(node_client_id = ? OR LOWER(email) = LOWER(?)) AND enable = ?", nc.Id, oldNC.Email, false).
		Count(&disabledCount)
	wasTrafficDisabled := disabledCount > 0

	trafficUpdates["node_client_id"] = nc.Id
	trafficWhere := "node_client_id = ?"
	trafficArgs := []interface{}{nc.Id}
	if oldNC.Email != "" {
		trafficWhere += " OR LOWER(email) = LOWER(?)"
		trafficArgs = append(trafficArgs, oldNC.Email)
	}
	if nc.Email != "" && !strings.EqualFold(nc.Email, oldNC.Email) {
		trafficWhere += " OR LOWER(email) = LOWER(?)"
		trafficArgs = append(trafficArgs, nc.Email)
	}

	if err := tx.Model(&xray.ClientTraffic{}).
		Where(trafficWhere, trafficArgs...).
		Updates(trafficUpdates).Error; err != nil {
		tx.Rollback()
		return false, err
	}

	// Keep settings JSON in sync for linked inbounds if credentials, enable, metadata (expiry, quota, etc.), or exhaustion state changed
	credsChanged := hasOld && (oldNC.Email != nc.Email || oldNC.UUID != nc.UUID || oldNC.Password != nc.Password || oldNC.SSPassword != nc.SSPassword || oldNC.MasquePass != nc.MasquePass || oldNC.Auth != nc.Auth || oldNC.Flow != nc.Flow || oldNC.PublicKey != nc.PublicKey || oldNC.PrivateKey != nc.PrivateKey || oldNC.PreSharedKey != nc.PreSharedKey)
	enableChanged := hasOld && (oldNC.Enable != nc.Enable)
	metaChanged := hasOld && (oldNC.ExpiryTime != nc.ExpiryTime || oldNC.TotalGB != nc.TotalGB || oldNC.Reset != nc.Reset || oldNC.SubID != nc.SubID || oldNC.LimitIP != nc.LimitIP || oldNC.TgID != nc.TgID || oldNC.Comment != nc.Comment)
	reEnabled := hasOld && trafficEnable && wasTrafficDisabled
	reDisabled := hasOld && !trafficEnable && !wasTrafficDisabled
	shouldHotSync := hasOld && (credsChanged || enableChanged || reEnabled || reDisabled || (metaChanged && trafficEnable))

	links, _ := s.GetLinks(nc.Id)
	if credsChanged || enableChanged || metaChanged || reEnabled || reDisabled || !hasOld {
		for _, l := range links {
			var inbound model.Inbound
			if err := tx.First(&inbound, l.InboundId).Error; err == nil {
				flow := l.Flow
				if flow == "" {
					flow = nc.Flow
				}
				removeClientFromInboundSettings(&inbound, oldNC.Email, oldNC.UUID, oldNC.Password, oldNC.Auth)
				if nc.Enable {
					addClientToInboundSettings(&inbound, nc, flow)
				}
				_ = tx.Model(&model.Inbound{}).Where("id = ?", inbound.Id).Update("settings", inbound.Settings).Error
			}
		}
	}

	if err := tx.Commit().Error; err != nil {
		return false, err
	}

	// If credentials, enable state, or quota exhaustion state changed, hot-sync with running Xray without dropping other users' connections.
	needRestart := false
	if shouldHotSync && len(links) > 0 {
		hs := NewHotSyncSession()
		for _, l := range links {
			var inbound model.Inbound
			if err := db.First(&inbound, l.InboundId).Error; err == nil {
				if !trafficEnable || credsChanged || reDisabled {
					if inbound.NodeId > 0 && (!nc.Enable || !trafficEnable || reDisabled) {
						hs.ForceSyncNode(inbound.NodeId)
					} else {
						hs.RemoveUser(&inbound, oldNC.Email)
					}
				}
				if nc.Enable && trafficEnable {
					flow := l.Flow
					if flow == "" {
						flow = nc.Flow
					}
					hs.AddNodeClient(&inbound, nc, flow)
				}
			}
		}
		needRestart = hs.Flush()
	}
	return needRestart, nil
}

// ---------------------------------------------------------------------------
// CRUD — Delete (single)
// ---------------------------------------------------------------------------

// Delete removes a NodeClient, all its NodeClientLink records, and NULL-outs
// the node_client_id column on associated ClientTraffic rows — all in a single
// transaction. Hot-removes users from running Xray if active.
// Requirements: 8.3, 3.4
func (s *NodeClientService) Delete(id int) (bool, error) {
	db := database.GetDB()

	// 1. Find all links before deletion so we can hot-remove from Xray
	var links []model.NodeClientLink
	_ = db.Where("node_client_id = ?", id).Find(&links).Error

	nc := &model.NodeClient{}
	_ = db.First(nc, id).Error

	err := database.ExecWithRetry(5, func() error {
		tx := db.Begin()
		defer func() {
			if r := recover(); r != nil {
				tx.Rollback()
			}
		}()

		if err := s.deleteInTx(tx, id); err != nil {
			tx.Rollback()
			return err
		}

		return tx.Commit().Error
	})
	if err != nil {
		return false, err
	}

	needRestart := false
	if nc.Email != "" && len(links) > 0 {
		hs := NewHotSyncSession()
		for _, l := range links {
			var inbound model.Inbound
			if err := db.First(&inbound, l.InboundId).Error; err == nil {
				hs.RemoveUser(&inbound, nc.Email)
			}
		}
		needRestart = hs.Flush()
	}
	return needRestart, nil
}

// removeClientFromInboundSettings removes any matching client from an inbound's settings JSON ("clients" and "peers").
// Returns true if any client was removed.
func removeClientFromInboundSettings(inbound *model.Inbound, email, uuid, password, auth string) bool {
	if inbound.Settings == "" {
		return false
	}
	var settings map[string]interface{}
	if err := json.Unmarshal([]byte(inbound.Settings), &settings); err != nil {
		return false
	}
	modified := false
	for _, key := range []string{"clients", "peers"} {
		raw, ok := settings[key]
		if !ok || raw == nil {
			continue
		}
		list, ok := raw.([]interface{})
		if !ok || len(list) == 0 {
			continue
		}
		newList := make([]interface{}, 0, len(list))
		for _, item := range list {
			c, ok := item.(map[string]interface{})
			if !ok {
				newList = append(newList, item)
				continue
			}
			cEmail, _ := c["email"].(string)
			cId, _ := c["id"].(string)
			cPass, _ := c["password"].(string)
			cMasquePass, _ := c["pass"].(string)
			cAuth, _ := c["auth"].(string)
			cKey, _ := c["publicKey"].(string)

			isMatch := false
			if email != "" && cEmail != "" && strings.EqualFold(strings.TrimSpace(cEmail), strings.TrimSpace(email)) {
				isMatch = true
			} else if uuid != "" && cId != "" && strings.EqualFold(strings.TrimSpace(cId), strings.TrimSpace(uuid)) {
				isMatch = true
			} else if password != "" && cPass != "" && cPass == password {
				isMatch = true
			} else if password != "" && cMasquePass != "" && cMasquePass == password {
				isMatch = true
			} else if auth != "" && cAuth != "" && cAuth == auth {
				isMatch = true
			} else if uuid != "" && cKey != "" && strings.EqualFold(strings.TrimSpace(cKey), strings.TrimSpace(uuid)) {
				isMatch = true
			}

			if isMatch {
				modified = true
			} else {
				newList = append(newList, item)
			}
		}
		settings[key] = newList
	}

	if modified {
		newSettings, err := json.MarshalIndent(settings, "", "  ")
		if err == nil {
			inbound.Settings = string(newSettings)
			return true
		}
	}
	return false
}

// addClientToInboundSettings adds a client to an inbound's settings JSON ("clients" or "peers") if not present.
// Returns true if modified.
func addClientToInboundSettings(inbound *model.Inbound, nc *model.NodeClient, flow string) bool {
	if inbound == nil || !inbound.CanAddClient() || inbound.Settings == "" {
		return false
	}
	var settings map[string]interface{}
	if err := json.Unmarshal([]byte(inbound.Settings), &settings); err != nil {
		return false
	}

	key := "clients"
	if inbound.Protocol == model.WireGuard {
		key = "peers"
	}

	var list []interface{}
	if raw, ok := settings[key]; ok && raw != nil {
		if l, ok := raw.([]interface{}); ok {
			list = l
		}
	}

	// Check if already present
	for _, item := range list {
		c, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		cEmail, _ := c["email"].(string)
		cId, _ := c["id"].(string)
		if (nc.Email != "" && cEmail != "" && strings.EqualFold(strings.TrimSpace(cEmail), strings.TrimSpace(nc.Email))) ||
			(nc.UUID != "" && cId != "" && strings.EqualFold(strings.TrimSpace(cId), strings.TrimSpace(nc.UUID))) {
			return false
		}
	}

	clientFlow := flow
	if clientFlow == "" {
		clientFlow = nc.Flow
	}

	newClientMap := map[string]interface{}{
		"email":      nc.Email,
		"enable":     nc.Enable,
		"expiryTime": nc.ExpiryTime,
		"limitIp":    nc.LimitIP,
		"reset":      nc.Reset,
		"subId":      nc.SubID,
		"tgId":       nc.TgID,
		"totalGB":    nc.TotalGB,
		"comment":    nc.Comment,
	}

	switch inbound.Protocol {
	case "trojan":
		newClientMap["password"] = nc.Password
	case "shadowsocks":
		password := nc.SSPassword
		if password == "" {
			password = nc.Password
		}
		if m, ok := settings["method"].(string); ok {
			newClientMap["method"] = m
			if length := xray.Shadowsocks2022KeyLength(m); length > 0 {
				if !xray.ValidShadowsocks2022Key(password, length) {
					password = xray.NewShadowsocks2022Key(length)
				}
			}
		}
		newClientMap["password"] = password
	case "hysteria":
		auth := nc.Auth
		if auth == "" {
			if nc.Password != "" {
				auth = nc.Password
			} else {
				auth = random.Seq(10)
			}
		}
		newClientMap["auth"] = auth
	case "wireguard":
		privKey, pubKey, err := wireguard.EnsureWireguardKeypair(nc.PrivateKey, nc.PublicKey)
		if err == nil {
			if nc.PrivateKey != privKey || nc.PublicKey != pubKey {
				nc.PrivateKey = privKey
				nc.PublicKey = pubKey
				_ = database.GetDB().Model(nc).Updates(map[string]interface{}{
					"private_key": privKey,
					"public_key":  pubKey,
				}).Error
			}
		}
		psk := nc.PreSharedKey
		if !wireguard.IsValidWireguardKey(psk) {
			if newPsk, err := wireguard.GenerateWireguardPSK(); err == nil {
				psk = newPsk
				nc.PreSharedKey = psk
				_ = database.GetDB().Model(nc).Update("pre_shared_key", psk).Error
			}
		}
		newClientMap["publicKey"] = pubKey
		newClientMap["id"] = pubKey
		newClientMap["privateKey"] = privKey
		if psk != "" {
			newClientMap["preSharedKey"] = psk
			newClientMap["psk"] = psk
		}
		var existingIPs []string
		for _, item := range list {
			if cm, ok := item.(map[string]interface{}); ok {
				if a, ok := cm["allowedIPs"]; ok && a != nil {
					switch ips := a.(type) {
					case []string:
						existingIPs = append(existingIPs, ips...)
					case []interface{}:
						for _, it := range ips {
							if s, ok := it.(string); ok && s != "" {
								existingIPs = append(existingIPs, s)
							}
						}
					case string:
						if ips != "" {
							existingIPs = append(existingIPs, ips)
						}
					}
				}
			}
		}
		base := explicitWireguardSubnetBase(inbound.Settings)
		if base == "" {
			base = wireguardAllocationBase(existingIPs, defaultWireguardBase)
		}
		addr, aErr := allocateWireguardAddress(existingIPs, base, true)
		if aErr == nil {
			newClientMap["allowedIPs"] = []string{addr}
		} else {
			newClientMap["allowedIPs"] = []string{fmt.Sprintf("10.0.0.%d/32", len(list)+2)}
		}
	case "amneziawg":
		privKey, pubKey, err := wireguard.EnsureWireguardKeypair(nc.PrivateKey, nc.PublicKey)
		if err == nil {
			if nc.PrivateKey != privKey || nc.PublicKey != pubKey {
				nc.PrivateKey = privKey
				nc.PublicKey = pubKey
				_ = database.GetDB().Model(nc).Updates(map[string]interface{}{
					"private_key": privKey,
					"public_key":  pubKey,
				}).Error
			}
		}
		psk := nc.PreSharedKey
		if !wireguard.IsValidWireguardKey(psk) {
			if newPsk, err := wireguard.GenerateWireguardPSK(); err == nil {
				psk = newPsk
				nc.PreSharedKey = psk
				_ = database.GetDB().Model(nc).Update("pre_shared_key", psk).Error
			}
		}
		newClientMap["id"] = pubKey
		newClientMap["publicKey"] = pubKey
		newClientMap["privateKey"] = privKey
		if psk != "" {
			newClientMap["preSharedKey"] = psk
			newClientMap["psk"] = psk
		}
		if nc.ForwardedPorts != "" {
			newClientMap["forwardedPorts"] = nc.ForwardedPorts
		}
	case "mtproto":
		secret := model.EnsureMtprotoSecret(nc.Secret, "")
		if nc.Secret != secret {
			nc.Secret = secret
			_ = database.GetDB().Model(nc).Update("secret", secret).Error
		}
		newClientMap["id"] = secret
		newClientMap["secret"] = secret
		newClientMap["password"] = secret
		if nc.AdTag != "" {
			newClientMap["adTag"] = nc.AdTag
		}
	case "masque":
		pass := nc.MasquePass
		if pass == "" {
			pass = nc.Password
		}
		if pass == "" {
			pass = nc.UUID
		}
		newClientMap["pass"] = pass
		newClientMap["password"] = pass
	default:
		newClientMap["id"] = nc.UUID
		newClientMap["flow"] = clientFlow
	}

	list = append(list, newClientMap)
	settings[key] = list

	newSettings, err := json.MarshalIndent(settings, "", "  ")
	if err == nil {
		inbound.Settings = string(newSettings)
		return true
	}
	return false
}

// updateClientFlowInInboundSettings updates client flow in an inbound's settings JSON.
func updateClientFlowInInboundSettings(inbound *model.Inbound, email, uuid, newFlow string) bool {
	if inbound.Settings == "" {
		return false
	}
	var settings map[string]interface{}
	if err := json.Unmarshal([]byte(inbound.Settings), &settings); err != nil {
		return false
	}
	raw, ok := settings["clients"]
	if !ok || raw == nil {
		return false
	}
	list, ok := raw.([]interface{})
	if !ok || len(list) == 0 {
		return false
	}
	modified := false
	for _, item := range list {
		c, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		cEmail, _ := c["email"].(string)
		cId, _ := c["id"].(string)
		if (email != "" && cEmail != "" && strings.EqualFold(strings.TrimSpace(cEmail), strings.TrimSpace(email))) ||
			(uuid != "" && cId != "" && strings.EqualFold(strings.TrimSpace(cId), strings.TrimSpace(uuid))) {
			c["flow"] = newFlow
			modified = true
		}
	}
	if modified {
		newSettings, err := json.MarshalIndent(settings, "", "  ")
		if err == nil {
			inbound.Settings = string(newSettings)
			return true
		}
	}
	return false
}

// isNodeClientEligible checks whether a NodeClient is enabled and within its expiry and quota limits.
func isNodeClientEligible(db *gorm.DB, nc *model.NodeClient) bool {
	if nc == nil || !nc.Enable {
		return false
	}
	now := time.Now().Unix() * 1000
	if nc.ExpiryTime > 0 && nc.ExpiryTime <= now {
		return false
	}
	if nc.TotalGB > 0 && db != nil {
		var totalTraffic struct {
			Up   int64
			Down int64
		}
		q := db.Table("client_traffics").Select("COALESCE(MAX(up), 0) as up, COALESCE(MAX(down), 0) as down")
		if nc.Email != "" {
			q = q.Where("node_client_id = ? OR LOWER(email) = LOWER(?)", nc.Id, nc.Email)
		} else {
			q = q.Where("node_client_id = ?", nc.Id)
		}
		_ = q.Scan(&totalTraffic).Error
		if (totalTraffic.Up + totalTraffic.Down) >= nc.TotalGB {
			return false
		}
	}
	return true
}

// upsertLinkedClientTrafficTx ensures a ClientTraffic row exists for (nc.Email, inboundId)
// with up/down synced to the client's accumulated usage and enable reflecting nc's active state.
func (s *NodeClientService) upsertLinkedClientTrafficTx(tx *gorm.DB, nc *model.NodeClient, inboundId int) error {
	if tx == nil || nc == nil {
		return nil
	}
	var existingTraffics []xray.ClientTraffic
	q := tx.Where("node_client_id = ?", nc.Id)
	if nc.Email != "" {
		q = tx.Where("node_client_id = ? OR LOWER(email) = LOWER(?)", nc.Id, nc.Email)
	}
	_ = q.Find(&existingTraffics).Error
	var maxUp, maxDown int64
	for _, et := range existingTraffics {
		if et.Up > maxUp {
			maxUp = et.Up
		}
		if et.Down > maxDown {
			maxDown = et.Down
		}
	}

	now := time.Now().Unix() * 1000
	shouldEnable := nc.Enable &&
		!(nc.ExpiryTime > 0 && nc.ExpiryTime <= now) &&
		!(nc.TotalGB > 0 && (maxUp+maxDown) >= nc.TotalGB)

	ct := &xray.ClientTraffic{}
	var res *gorm.DB
	if nc.Email != "" {
		res = tx.Where("LOWER(email) = LOWER(?) AND inbound_id = ?", nc.Email, inboundId).First(ct)
	} else {
		res = tx.Where("node_client_id = ? AND inbound_id = ?", nc.Id, inboundId).First(ct)
	}
	if res.Error != nil && res.Error != gorm.ErrRecordNotFound {
		return fmt.Errorf("querying client traffic for email %s and inbound %d: %w", nc.Email, inboundId, res.Error)
	}

	if res.Error == gorm.ErrRecordNotFound {
		nodeClientId := nc.Id
		ct = &xray.ClientTraffic{
			InboundId:    inboundId,
			Email:        nc.Email,
			Enable:       shouldEnable,
			Up:           maxUp,
			Down:         maxDown,
			Total:        nc.TotalGB,
			ExpiryTime:   nc.ExpiryTime,
			Reset:        nc.Reset,
			NodeClientId: &nodeClientId,
		}
		if err := tx.Create(ct).Error; err != nil {
			return fmt.Errorf("creating client traffic for email %s and inbound %d: %w", nc.Email, inboundId, err)
		}
		return nil
	}

	newUp := ct.Up
	if maxUp > newUp {
		newUp = maxUp
	}
	newDown := ct.Down
	if maxDown > newDown {
		newDown = maxDown
	}
	updates := map[string]interface{}{
		"node_client_id": nc.Id,
		"total":          nc.TotalGB,
		"expiry_time":    nc.ExpiryTime,
		"reset":          nc.Reset,
		"up":             newUp,
		"down":           newDown,
		"enable":         shouldEnable,
	}
	if nc.Email != "" {
		updates["email"] = nc.Email
	}
	if err := tx.Model(ct).Updates(updates).Error; err != nil {
		return fmt.Errorf("updating client traffic for email %s and inbound %d: %w", nc.Email, inboundId, err)
	}
	return nil
}

// hotAddUserToInbound dynamically adds a client to a running inbound using Xray's HandlerService API.
// Returns true if Xray needs to be restarted (e.g. API error or non-API protocol).
func (s *NodeClientService) hotAddUserToInbound(xrayApi *xray.XrayAPI, inbound *model.Inbound, nc *model.NodeClient, flow string) bool {
	if inbound.Protocol == model.MTProto || inbound.Protocol == model.AmneziaWG || inbound.Protocol == "mtproto" || inbound.Protocol == "amneziawg" {
		return true
	}
	if !inbound.Enable || !isNodeClientEligible(database.GetDB(), nc) {
		return false
	}

	cipher := ""
	password := nc.Password
	var allowedIPs []string
	if inbound.Protocol == "shadowsocks" {
		if nc.SSPassword != "" {
			password = nc.SSPassword
		}
		var settings map[string]interface{}
		_ = json.Unmarshal([]byte(inbound.Settings), &settings)
		if m, ok := settings["method"].(string); ok {
			if xray.IsShadowsocks2022SingleUserOnly(m) {
				// 2022-blake3-chacha20-poly1305 is strictly single-user, cannot hot-add clients
				return true
			}
			cipher = m
			if length := xray.Shadowsocks2022KeyLength(m); length > 0 {
				if !xray.ValidShadowsocks2022Key(password, length) {
					password = xray.NewShadowsocks2022Key(length)
				}
			}
		}
	} else if inbound.Protocol == "masque" {
		if nc.MasquePass != "" {
			password = nc.MasquePass
		}
	} else if inbound.Protocol == model.WireGuard || inbound.Protocol == "wireguard" {
		var settings map[string]interface{}
		_ = json.Unmarshal([]byte(inbound.Settings), &settings)
		var cList []interface{}
		if raw, ok := settings["clients"].([]interface{}); ok {
			cList = raw
		} else if rawPeers, ok := settings["peers"].([]interface{}); ok {
			cList = rawPeers
		}
		for _, item := range cList {
			if cm, ok := item.(map[string]interface{}); ok {
				if e, ok := cm["email"].(string); ok && strings.EqualFold(e, nc.Email) {
					if ips, ok := cm["allowedIPs"]; ok && ips != nil {
						switch a := ips.(type) {
						case []string:
							allowedIPs = a
						case []interface{}:
							for _, it := range a {
								if s, ok := it.(string); ok {
									allowedIPs = append(allowedIPs, s)
								}
							}
						case string:
							allowedIPs = []string{a}
						}
					}
					break
				}
			}
		}
	}

	clientFlow := flow
	if clientFlow == "" {
		clientFlow = nc.Flow
	}

	err := xrayApi.AddUser(string(inbound.Protocol), inbound.Tag, map[string]interface{}{
		"email":        nc.Email,
		"id":           nc.UUID,
		"publicKey":    nc.PublicKey,
		"privateKey":   nc.PrivateKey,
		"allowedIPs":   allowedIPs,
		"preSharedKey": nc.PreSharedKey,
		"psk":          nc.PreSharedKey,
		"auth":         nc.Auth,
		"security":     nc.Security,
		"flow":         clientFlow,
		"password":     password,
		"cipher":       cipher,
	})
	if err != nil {
		if strings.Contains(err.Error(), "already exists") {
			return false
		}
		if strings.Contains(err.Error(), "not a UserManager") {
			// Inbound is currently running in single-user mode in Xray core; restart will reload config.json into multi-user mode
			logger.Infof("hotAddUserToInbound: inbound %s is currently running in single-user mode; reloading core into multi-user", inbound.Tag)
			return true
		}
		logger.Warningf("hotAddUserToInbound: failed to add %s to %s: %v", nc.Email, inbound.Tag, err)
		return true
	}
	return false
}

// hotRemoveUserFromInbound dynamically removes a client from a running inbound using Xray's HandlerService API.
// Returns true if Xray needs to be restarted (e.g. API error or non-API protocol).
func (s *NodeClientService) hotRemoveUserFromInbound(xrayApi *xray.XrayAPI, inbound *model.Inbound, email string) bool {
	if inbound.Protocol == model.MTProto || inbound.Protocol == model.AmneziaWG || inbound.Protocol == "mtproto" || inbound.Protocol == "amneziawg" {
		return true
	}
	err := xrayApi.RemoveUser(inbound.Tag, email)
	if err != nil {
		if strings.Contains(err.Error(), fmt.Sprintf("User %s not found.", email)) ||
			strings.Contains(err.Error(), "not found") {
			return false
		}
		if strings.Contains(err.Error(), "not a UserManager") {
			return true
		}
		logger.Warningf("hotRemoveUserFromInbound: failed to remove %s from %s: %v", email, inbound.Tag, err)
		return true
	}
	return false
}

// deleteInTx performs the deletion within a provided transaction.
// It removes the client from inbounds settings JSON, deletes links,
// cleans client traffic records, and deletes the NodeClient record.
// It is reused by both Delete and BulkDelete.
func (s *NodeClientService) deleteInTx(tx *gorm.DB, id int) error {
	// 1. Verify the NodeClient exists.
	nc := &model.NodeClient{}
	if err := tx.First(nc, id).Error; err != nil {
		return err
	}

	// 2. Remove this client from all inbounds' settings JSON so MigrateLegacyClients doesn't resurrect it on startup.
	var inbounds []*model.Inbound
	if err := tx.Find(&inbounds).Error; err == nil {
		for _, inbound := range inbounds {
			if removeClientFromInboundSettings(inbound, nc.Email, nc.UUID, nc.Password, nc.Auth) {
				if err := tx.Model(&model.Inbound{}).Where("id = ?", inbound.Id).Update("settings", inbound.Settings).Error; err != nil {
					logger.Warningf("deleteInTx: failed to update inbound %d settings: %v", inbound.Id, err)
				}
			}
		}
	}

	// 3. Delete all NodeClientLink rows for this NodeClient.
	if err := tx.Where("node_client_id = ?", id).Delete(&model.NodeClientLink{}).Error; err != nil {
		return fmt.Errorf("deleting node client links for id %d: %w", id, err)
	}

	// 4. Delete associated ClientTraffic rows.
	if err := tx.Where("node_client_id = ? OR (email != '' AND LOWER(email) = LOWER(?))", id, nc.Email).
		Delete(&xray.ClientTraffic{}).Error; err != nil {
		return fmt.Errorf("deleting client_traffics for id %d: %w", id, err)
	}

	// 5. Delete the NodeClient record itself.
	if err := tx.Delete(&model.NodeClient{}, id).Error; err != nil {
		return fmt.Errorf("deleting node client id %d: %w", id, err)
	}

	logger.Debugf("NodeClient %d deleted (inbounds, links, and traffic cleaned up)", id)
	return nil
}

// ---------------------------------------------------------------------------
// CRUD — BulkDelete
// ---------------------------------------------------------------------------

// BulkDelete wraps individual delete logic in a single transaction. If any
// deletion fails, the entire operation is rolled back. Hot-removes users from
// running inbounds via Xray API if active.
// Requirements: 8.4
func (s *NodeClientService) BulkDelete(ids []int) (bool, error) {
	if len(ids) == 0 {
		return false, nil
	}

	nodeClientOpMutex.Lock()
	defer nodeClientOpMutex.Unlock()

	return s.bulkDeleteUnlocked(ids)
}

func (s *NodeClientService) bulkDeleteUnlocked(ids []int) (bool, error) {
	if len(ids) == 0 {
		return false, nil
	}

	db := database.GetDB()

	type linkInfo struct {
		inboundId int
		email     string
	}
	var toRemove []linkInfo
	for _, id := range ids {
		var nc model.NodeClient
		if err := db.First(&nc, id).Error; err == nil && nc.Email != "" {
			var links []model.NodeClientLink
			if err := db.Where("node_client_id = ?", id).Find(&links).Error; err == nil {
				for _, l := range links {
					toRemove = append(toRemove, linkInfo{inboundId: l.InboundId, email: nc.Email})
				}
			}
		}
	}

	err := database.ExecWithRetry(5, func() error {
		tx := db.Begin()
		defer func() {
			if r := recover(); r != nil {
				tx.Rollback()
			}
		}()

		for _, id := range ids {
			if err := s.deleteInTx(tx, id); err != nil {
				tx.Rollback()
				return fmt.Errorf("bulk delete failed at id %d: %w", id, err)
			}
		}

		return tx.Commit().Error
	})
	if err != nil {
		return false, err
	}

	needRestart := false
	if len(toRemove) > 0 {
		hs := NewHotSyncSession()
		for _, item := range toRemove {
			var inbound model.Inbound
			if err := db.First(&inbound, item.inboundId).Error; err == nil {
				hs.RemoveUser(&inbound, item.email)
			}
		}
		needRestart = hs.Flush()
	}
	return needRestart, nil
}

// ---------------------------------------------------------------------------
// Link management
// ---------------------------------------------------------------------------

// AddLink creates a NodeClientLink between the given node client and inbound.
// It also ensures a ClientTraffic row exists for the (email, inboundId) pair
// with NodeClientId set, and syncs settings JSON.
// Dynamically adds user to running Xray via API without restarting Xray.
// Requirements: 2.1, 2.2, 2.3, 4.1
func (s *NodeClientService) AddLink(nodeClientId, inboundId int, flow string) (bool, error) {
	db := database.GetDB()

	// 1. Fetch the NodeClient — error if not found.
	nc := &model.NodeClient{}
	if err := db.First(nc, nodeClientId).Error; err != nil {
		return false, fmt.Errorf("node client not found (id=%d): %w", nodeClientId, err)
	}

	// 2. Fetch the Inbound — error if not found.
	var inbound model.Inbound
	if err := db.First(&inbound, inboundId).Error; err != nil {
		return false, fmt.Errorf("inbound not found (id=%d): %w", inboundId, err)
	}
	if !inbound.CanAddClient() {
		return false, fmt.Errorf("inbound protocol %s does not support adding clients", inbound.Protocol)
	}

	// 3. Check for duplicate (nodeClientId, inboundId) pair.
	var linkCount int64
	if err := db.Model(&model.NodeClientLink{}).
		Where("node_client_id = ? AND inbound_id = ?", nodeClientId, inboundId).
		Count(&linkCount).Error; err != nil {
		return false, err
	}
	if linkCount > 0 {
		return false, fmt.Errorf("link already exists for node client %d and inbound %d", nodeClientId, inboundId)
	}

	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 4. Create the NodeClientLink record.
	link := &model.NodeClientLink{
		NodeClientId: nodeClientId,
		InboundId:    inboundId,
		Flow:         flow,
	}
	if err := tx.Create(link).Error; err != nil {
		tx.Rollback()
		return false, fmt.Errorf("creating node client link: %w", err)
	}

	// 5. Add to inbound.Settings if not already present.
	if addClientToInboundSettings(&inbound, nc, flow) {
		_ = tx.Model(&model.Inbound{}).Where("id = ?", inbound.Id).Update("settings", inbound.Settings).Error
	}

	// 6. Upsert the ClientTraffic row with synchronized usage and active state.
	if err := s.upsertLinkedClientTrafficTx(tx, nc, inboundId); err != nil {
		tx.Rollback()
		return false, err
	}

	if err := tx.Commit().Error; err != nil {
		return false, err
	}

	// 7. Hot-add user via Xray API or remote node agent without restarting local Xray unnecessarily.
	hs := NewHotSyncSession()
	hs.AddNodeClient(&inbound, nc, flow)
	return hs.Flush(), nil
}

// RemoveLink deletes the NodeClientLink for the given (nodeClientId, inboundId)
// pair and NULL-outs node_client_id on the corresponding ClientTraffic row
// (preserving the row for historical data), and strips from inbound.Settings.
// Dynamically removes user from running Xray via API without restarting Xray.
// Requirements: 2.5, 4.4
func (s *NodeClientService) RemoveLink(nodeClientId, inboundId int) (bool, error) {
	db := database.GetDB()

	// 1. Find the NodeClientLink.
	link := &model.NodeClientLink{}
	if err := db.Where("node_client_id = ? AND inbound_id = ?", nodeClientId, inboundId).
		First(link).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return false, fmt.Errorf("link not found for node client %d and inbound %d", nodeClientId, inboundId)
		}
		return false, err
	}

	// 2. Fetch the NodeClient to get its email.
	nc := &model.NodeClient{}
	if err := db.First(nc, nodeClientId).Error; err != nil {
		return false, fmt.Errorf("node client not found (id=%d): %w", nodeClientId, err)
	}

	// 3. Fetch the Inbound.
	var inbound model.Inbound
	if err := db.First(&inbound, inboundId).Error; err != nil {
		return false, fmt.Errorf("inbound not found (id=%d): %w", inboundId, err)
	}

	err := database.ExecWithRetry(5, func() error {
		tx := db.Begin()
		defer func() {
			if r := recover(); r != nil {
				tx.Rollback()
			}
		}()

		// 4. Delete the NodeClientLink record.
		if err := tx.Delete(link).Error; err != nil {
			tx.Rollback()
			return fmt.Errorf("deleting node client link: %w", err)
		}

		// 5. Remove from inbound.Settings for this specific inbound so MigrateLegacyClients won't resurrect the link.
		if removeClientFromInboundSettings(&inbound, nc.Email, nc.UUID, nc.Password, nc.Auth) {
			_ = tx.Model(&model.Inbound{}).Where("id = ?", inbound.Id).Update("settings", inbound.Settings).Error
		}

		// 6. Preserve traffic on remaining links if this inbound had higher usage, then NULL-out node_client_id for this inbound only.
		var thisTraffic xray.ClientTraffic
		if err := tx.Where("email = ? AND inbound_id = ?", nc.Email, inboundId).First(&thisTraffic).Error; err == nil {
			if thisTraffic.Up > 0 || thisTraffic.Down > 0 {
				var otherTraffics []xray.ClientTraffic
				if err := tx.Where("(node_client_id = ? OR LOWER(email) = LOWER(?)) AND inbound_id != ?", nodeClientId, nc.Email, inboundId).Find(&otherTraffics).Error; err == nil {
					for _, other := range otherTraffics {
						updates := make(map[string]interface{})
						if thisTraffic.Up > other.Up {
							updates["up"] = thisTraffic.Up
						}
						if thisTraffic.Down > other.Down {
							updates["down"] = thisTraffic.Down
						}
						if len(updates) > 0 {
							_ = tx.Model(&xray.ClientTraffic{}).Where("id = ?", other.Id).Updates(updates).Error
						}
					}
				}
			}
		}

		if err := tx.Model(&xray.ClientTraffic{}).
			Where("email = ? AND node_client_id = ? AND inbound_id = ?", nc.Email, nodeClientId, inboundId).
			Update("node_client_id", nil).Error; err != nil {
			tx.Rollback()
			return fmt.Errorf("nulling node_client_id on client traffic for email %s and inbound %d: %w", nc.Email, inboundId, err)
		}

		return tx.Commit().Error
	})
	if err != nil {
		return false, err
	}

	// 7. Hot-remove user via Xray API or remote node agent without restarting local Xray unnecessarily.
	hs := NewHotSyncSession()
	hs.RemoveUser(&inbound, nc.Email)
	return hs.Flush(), nil
}

// ---------------------------------------------------------------------------
// Traffic aggregation
// ---------------------------------------------------------------------------

func aggregateTrafficRows(rows []xray.ClientTraffic, totalGB int64, expiryTime int64, nodeClientId int) *xray.ClientTraffic {
	var maxUp, maxDown int64
	var email string
	for _, row := range rows {
		if row.Email != "" && email == "" {
			email = row.Email
		}
		if row.Up > maxUp {
			maxUp = row.Up
		}
		if row.Down > maxDown {
			maxDown = row.Down
		}
	}

	now := time.Now().Unix() * 1000
	isActive := true
	if expiryTime > 0 && expiryTime <= now {
		isActive = false
	}
	if totalGB > 0 && (maxUp+maxDown) >= totalGB {
		isActive = false
	}

	return &xray.ClientTraffic{
		Email:        email,
		Up:           maxUp,
		Down:         maxDown,
		Total:        totalGB,
		ExpiryTime:   expiryTime,
		Enable:       isActive,
		NodeClientId: &nodeClientId,
	}
}

// GetAggregatedTraffic queries all ClientTraffic rows with the given node_client_id or email,
// dedupes rows, and returns a single aggregated *xray.ClientTraffic.
func (s *NodeClientService) GetAggregatedTraffic(nodeClientId int, txs ...*gorm.DB) (*xray.ClientTraffic, error) {
	db := database.GetDB()
	if len(txs) > 0 && txs[0] != nil {
		db = txs[0]
	}

	// Fetch the NodeClient to get its ExpiryTime and TotalGB
	nc := &model.NodeClient{}
	if err := db.First(nc, nodeClientId).Error; err != nil {
		return nil, err
	}

	var rows []xray.ClientTraffic
	if err := db.Where("node_client_id = ? OR LOWER(email) = LOWER(?)", nodeClientId, nc.Email).Find(&rows).Error; err != nil {
		return nil, err
	}

	traffic := aggregateTrafficRows(rows, nc.TotalGB, nc.ExpiryTime, nodeClientId)
	if traffic.Email == "" {
		traffic.Email = nc.Email
	}
	return traffic, nil
}

// ResetTraffic zeros out Up and Down on all ClientTraffic rows for the given node client
// inside a single transaction. Hot-adds the user to running Xray via API if re-enabled.
// Requirements: 4.5, 6.3
func (s *NodeClientService) ResetTraffic(nodeClientId int) (bool, error) {
	nodeClientOpMutex.Lock()
	defer nodeClientOpMutex.Unlock()

	return s.resetTrafficUnlocked(nodeClientId)
}

func (s *NodeClientService) resetTrafficUnlocked(nodeClientId int) (bool, error) {
	db := database.GetDB()

	var nc model.NodeClient
	var reEnabled bool
	var siblingNCs []model.NodeClient
	var syncClients bool

	err := database.ExecWithRetry(5, func() error {
		tx := db.Begin()
		defer func() {
			if r := recover(); r != nil {
				tx.Rollback()
			}
		}()

		if err := tx.First(&nc, nodeClientId).Error; err != nil {
			tx.Rollback()
			return err
		}

		updates := map[string]interface{}{
			"up":             0,
			"down":           0,
			"node_client_id": nodeClientId,
		}

		now := time.Now().Unix() * 1000
		reEnabled = false
		if nc.ExpiryTime <= 0 || nc.ExpiryTime > now {
			updates["enable"] = true
			reEnabled = true
			if !nc.Enable {
				_ = tx.Model(&model.NodeClient{}).Where("id = ?", nodeClientId).Update("enable", true).Error
				nc.Enable = true
			}
		}

		whereClause := "node_client_id = ?"
		whereArgs := []interface{}{nodeClientId}
		if nc.Email != "" {
			whereClause += " OR LOWER(email) = LOWER(?)"
			whereArgs = append(whereArgs, nc.Email)
		}

		if err := tx.Model(&xray.ClientTraffic{}).
			Where(whereClause, whereArgs...).
			Updates(updates).Error; err != nil {
			tx.Rollback()
			return err
		}

		// If client sync is enabled and client has subId, sync reset across all clients with same subId
		settingService := &SettingService{}
		var serr error
		syncClients, serr = settingService.GetSyncClients()
		if serr == nil && syncClients && nc.SubID != "" {
			siblingNCs = nil
			_ = tx.Where("sub_id = ? AND id != ?", nc.SubID, nodeClientId).Find(&siblingNCs).Error
			var siblingEmails []string
			var siblingIds []int
			for _, snc := range siblingNCs {
				siblingIds = append(siblingIds, snc.Id)
				if snc.Email != "" {
					siblingEmails = append(siblingEmails, snc.Email)
				}
			}
			if len(siblingIds) > 0 && reEnabled {
				_ = tx.Model(&model.NodeClient{}).Where("id IN ?", siblingIds).Update("enable", true).Error
			}
			if len(siblingEmails) > 0 || len(siblingIds) > 0 {
				sWhere := "node_client_id IN ?"
				sArgs := []interface{}{siblingIds}
				if len(siblingEmails) > 0 {
					sWhere += " OR LOWER(email) IN ?"
					sArgs = append(sArgs, siblingEmails)
				}
				sUpdates := map[string]interface{}{"up": 0, "down": 0}
				if reEnabled {
					sUpdates["enable"] = true
				}
				_ = tx.Model(&xray.ClientTraffic{}).Where(sWhere, sArgs...).Updates(sUpdates).Error
			}
		}

		return tx.Commit().Error
	})
	if err != nil {
		return false, err
	}

	needRestart := false
	if reEnabled {
		links, _ := s.GetLinks(nodeClientId)
		for _, l := range links {
			var inbound model.Inbound
			if err := db.First(&inbound, l.InboundId).Error; err == nil {
				flow := l.Flow
				if flow == "" {
					flow = nc.Flow
				}
				if nc.Enable {
					if addClientToInboundSettings(&inbound, &nc, flow) {
						_ = db.Model(&model.Inbound{}).Where("id = ?", inbound.Id).Update("settings", inbound.Settings).Error
					}
				}
			}
		}
		if syncClients && len(siblingNCs) > 0 {
			for _, snc := range siblingNCs {
				slinks, _ := s.GetLinks(snc.Id)
				for _, sl := range slinks {
					var inbound model.Inbound
					if err := db.First(&inbound, sl.InboundId).Error; err == nil {
						flow := sl.Flow
						if flow == "" {
							flow = snc.Flow
						}
						if snc.Enable {
							if addClientToInboundSettings(&inbound, &snc, flow) {
								_ = db.Model(&model.Inbound{}).Where("id = ?", inbound.Id).Update("settings", inbound.Settings).Error
							}
						}
					}
				}
			}
		}

		hs := NewHotSyncSession()
		for _, l := range links {
			var inbound model.Inbound
			if err := db.First(&inbound, l.InboundId).Error; err == nil {
				flow := l.Flow
				if flow == "" {
					flow = nc.Flow
				}
				hs.AddNodeClient(&inbound, &nc, flow)
			}
		}
		if syncClients && len(siblingNCs) > 0 {
			for _, snc := range siblingNCs {
				slinks, _ := s.GetLinks(snc.Id)
				for _, sl := range slinks {
					var inbound model.Inbound
					if err := db.First(&inbound, sl.InboundId).Error; err == nil {
						flow := sl.Flow
						if flow == "" {
							flow = snc.Flow
						}
						hs.AddNodeClient(&inbound, &snc, flow)
					}
				}
			}
		}
		needRestart = hs.Flush()
	}

	return needRestart, nil
}

// IsNodeClientEmail queries the node_clients table to determine whether the given
// email belongs to a node client. Returns (true, nil) if a matching record exists.
// Requirements: 6.3
func (s *NodeClientService) IsNodeClientEmail(email string) (bool, error) {
	db := database.GetDB()
	var count int64
	if err := db.Model(&model.NodeClient{}).Where("email = ?", email).Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

// ---------------------------------------------------------------------------
// Link queries
// ---------------------------------------------------------------------------

// GetLinks returns all NodeClientLink records for the given node client.
// Requirements: 2.2
func (s *NodeClientService) GetLinks(nodeClientId int) ([]*model.NodeClientLink, error) {
	db := database.GetDB()
	var links []*model.NodeClientLink
	err := db.Table("node_client_links").
		Joins("JOIN inbounds ON inbounds.id = node_client_links.inbound_id").
		Where("node_client_links.node_client_id = ?", nodeClientId).
		Select("node_client_links.*").
		Find(&links).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, err
	}
	return links, nil
}

// GetLinkedInbounds returns all Inbound records linked to the given node client,
// joining through the node_client_links table.
// Requirements: 2.7
func (s *NodeClientService) GetLinkedInbounds(nodeClientId int) ([]*model.Inbound, error) {
	db := database.GetDB()
	var inbounds []*model.Inbound
	err := db.Model(&model.Inbound{}).
		Joins("JOIN node_client_links ON node_client_links.inbound_id = inbounds.id").
		Where("node_client_links.node_client_id = ?", nodeClientId).
		Find(&inbounds).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, err
	}
	return inbounds, nil
}

// ---------------------------------------------------------------------------
// Lifecycle hooks (called by InboundService jobs)
// ---------------------------------------------------------------------------

// DisableExhausted evaluates all enabled NodeClients and disables those whose
// aggregated traffic exceeds their TotalGB quota or whose ExpiryTime has passed.
// Returns (changed=true, nil) if any node client was updated.
// Requirements: 7.1
func (s *NodeClientService) DisableExhausted(txs ...*gorm.DB) (bool, error) {
	db := database.GetDB()
	if len(txs) > 0 && txs[0] != nil {
		db = txs[0]
	}
	return s.disableExhaustedWithSession(db, nil)
}

func (s *NodeClientService) disableExhaustedWithSession(db *gorm.DB, callerHS *HotSyncSession, preDisabled ...map[int]bool) (bool, error) {
	if db == nil {
		db = database.GetDB()
	}
	var preDisabledNCIds map[int]bool
	if len(preDisabled) > 0 {
		preDisabledNCIds = preDisabled[0]
	}

	// Get all enabled NodeClients
	var nodeClients []*model.NodeClient
	if err := db.Where("enable = ?", true).Find(&nodeClients).Error; err != nil {
		return false, err
	}

	if len(nodeClients) == 0 && len(preDisabledNCIds) == 0 {
		return false, nil
	}

	now := time.Now().Unix() * 1000
	var clientsToDisable []*model.NodeClient
	ncByID := make(map[int]*model.NodeClient, len(nodeClients))
	quotaCandidates := make([]*model.NodeClient, 0, len(nodeClients))
	quotaNodeClientIDs := make([]int, 0, len(nodeClients))
	quotaEmails := make([]string, 0, len(nodeClients))

	for _, nc := range nodeClients {
		ncByID[nc.Id] = nc
		shouldDisable := preDisabledNCIds[nc.Id]

		// Check expiry
		if !shouldDisable && nc.ExpiryTime > 0 && nc.ExpiryTime <= now {
			shouldDisable = true
		}

		if shouldDisable {
			clientsToDisable = append(clientsToDisable, nc)
		} else if nc.TotalGB > 0 {
			quotaCandidates = append(quotaCandidates, nc)
			quotaNodeClientIDs = append(quotaNodeClientIDs, nc.Id)
			quotaEmails = append(quotaEmails, strings.ToLower(nc.Email))
		}
	}

	// Aggregate all quota candidates in one read instead of issuing a NodeClient
	// lookup plus a traffic lookup for every client while this write transaction
	// is open. Preserve GetAggregatedTraffic's max-per-direction and email-match
	// semantics by tracking both node_client_id and case-folded email.
	if len(quotaCandidates) > 0 {
		var trafficRows []xray.ClientTraffic
		err := db.Model(&xray.ClientTraffic{}).
			Select("node_client_id, email, up, down").
			Where("node_client_id IN ? OR LOWER(email) IN ?", quotaNodeClientIDs, quotaEmails).
			Find(&trafficRows).Error
		if err != nil {
			logger.Warningf("Failed to aggregate NodeClient traffic for quota checks: %v", err)
		} else {
			type trafficUsage struct {
				up   int64
				down int64
			}
			maxUsage := func(current trafficUsage, row xray.ClientTraffic) trafficUsage {
				if row.Up > current.up {
					current.up = row.Up
				}
				if row.Down > current.down {
					current.down = row.Down
				}
				return current
			}
			usageByNodeClient := make(map[int]trafficUsage, len(quotaCandidates))
			usageByEmail := make(map[string]trafficUsage, len(quotaCandidates))
			for _, row := range trafficRows {
				if row.NodeClientId != nil {
					id := *row.NodeClientId
					usageByNodeClient[id] = maxUsage(usageByNodeClient[id], row)
				}
				email := strings.ToLower(row.Email)
				usageByEmail[email] = maxUsage(usageByEmail[email], row)
			}
			for _, nc := range quotaCandidates {
				usage := usageByNodeClient[nc.Id]
				if emailUsage := usageByEmail[strings.ToLower(nc.Email)]; emailUsage.up > usage.up {
					usage.up = emailUsage.up
				}
				if emailUsage := usageByEmail[strings.ToLower(nc.Email)]; emailUsage.down > usage.down {
					usage.down = emailUsage.down
				}
				if usage.up+usage.down >= nc.TotalGB {
					clientsToDisable = append(clientsToDisable, nc)
				}
			}
		}
	}

	for ncId := range preDisabledNCIds {
		if _, seen := ncByID[ncId]; !seen {
			var extraNC model.NodeClient
			if err := db.First(&extraNC, ncId).Error; err == nil {
				ncByID[extraNC.Id] = &extraNC
				clientsToDisable = append(clientsToDisable, &extraNC)
			}
		}
	}

	if len(clientsToDisable) == 0 {
		return false, nil
	}

	// Only disable linked client_traffics rows so every inbound reflects the exhaustion in Xray.
	// We do NOT update node_clients.enable to false, because the switch represents manual deactivation;
	// exhausted/expired clients are disconnected at the network/core level while keeping the switch on.
	//
	// Track which node clients actually had rows newly disabled (or pre-disabled in this transaction)
	// so restarts/reloads only fire once per transition.
	newlyDisabledIDs := make(map[int]bool)
	for _, nc := range clientsToDisable {
		q := db.Model(&xray.ClientTraffic{})
		if nc.Email != "" {
			q = q.Where("(node_client_id = ? OR LOWER(email) = LOWER(?)) AND enable = ?", nc.Id, nc.Email, true)
		} else {
			q = q.Where("node_client_id = ? AND enable = ?", nc.Id, true)
		}
		res := q.Update("enable", false)
		if res.Error != nil {
			return false, res.Error
		}
		if res.RowsAffected > 0 || preDisabledNCIds[nc.Id] {
			newlyDisabledIDs[nc.Id] = true
		}
	}

	// Disconnect exhausted/expired users from running inbounds (local restart/hot-reload or remote forced sync).
	hasLocalChange := false
	if len(newlyDisabledIDs) > 0 {
		hs := callerHS
		ownHS := false
		if hs == nil {
			hs = NewHotSyncSession()
			ownHS = true
		}
		inboundService := InboundService{}
		for _, nc := range clientsToDisable {
			if !newlyDisabledIDs[nc.Id] {
				continue
			}
			if nc.ExpiryTime > 0 && nc.ExpiryTime <= now {
				logger.Debugf("NodeClient %d (%s) expired, removing from active inbounds", nc.Id, nc.Email)
			} else {
				logger.Debugf("NodeClient %d (%s) traffic exhausted, removing from active inbounds", nc.Id, nc.Email)
			}
			var links []*model.NodeClientLink
			_ = db.Where("node_client_id = ?", nc.Id).Find(&links).Error
			for _, l := range links {
				var inbound model.Inbound
				if err := db.First(&inbound, l.InboundId).Error; err == nil {
					if inbound.NodeId == 0 {
						hasLocalChange = true
						hs.RemoveUser(&inbound, nc.Email)
						if ownHS {
							_ = inboundService.HotReloadInboundByTag(inbound.Tag, db)
						}
					} else {
						hs.ForceSyncNode(inbound.NodeId)
					}
				}
			}
		}
		if ownHS {
			if hs.Flush() && hasLocalChange {
				isNeedXrayRestart.Store(true)
			}
		}
	}

	return hasLocalChange, nil
}

// AutoRenew processes all enabled NodeClients with Reset > 0. For each client whose
// reset interval has elapsed (ExpiryTime <= now), it advances the ExpiryTime by the
// reset interval and zeros out Up/Down on all linked ClientTraffic rows.
// Mirrors the logic from InboundService.autoRenewClients.
// Requirements: 7.2, 7.3
func (s *NodeClientService) AutoRenew(txs ...*gorm.DB) error {
	db := database.GetDB()
	if len(txs) > 0 && txs[0] != nil {
		db = txs[0]
	}
	return s.autoRenewWithSession(db, nil)
}

func (s *NodeClientService) autoRenewWithSession(db *gorm.DB, callerHS *HotSyncSession) error {
	if db == nil {
		db = database.GetDB()
	}
	now := time.Now().Unix() * 1000

	// Find all enabled NodeClients with Reset > 0 and ExpiryTime <= now
	var nodeClients []*model.NodeClient
	err := db.Where("enable = ? AND reset > 0 AND expiry_time > 0 AND expiry_time <= ?", true, now).Find(&nodeClients).Error
	if err != nil {
		return err
	}

	if len(nodeClients) == 0 {
		return nil
	}

	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	type renewedEntry struct {
		inbound model.Inbound
		nc      model.NodeClient
		flow    string
	}
	var renewed []renewedEntry

	for _, nc := range nodeClients {
		// Advance ExpiryTime by the reset interval until it's in the future
		newExpiryTime := nc.ExpiryTime
		resetInterval := int64(nc.Reset) * 86400000 // days to milliseconds
		for newExpiryTime < now {
			newExpiryTime += resetInterval
		}

		// Update NodeClient ExpiryTime
		if err := tx.Model(&model.NodeClient{}).Where("id = ?", nc.Id).Update("expiry_time", newExpiryTime).Error; err != nil {
			tx.Rollback()
			return fmt.Errorf("updating expiry_time for NodeClient %d: %w", nc.Id, err)
		}

		// Zero out Up/Down on all linked ClientTraffic rows and re-enable
		if err := tx.Model(&xray.ClientTraffic{}).
			Where("node_client_id = ?", nc.Id).
			Updates(map[string]interface{}{"up": 0, "down": 0, "expiry_time": newExpiryTime, "enable": true}).Error; err != nil {
			tx.Rollback()
			return fmt.Errorf("resetting traffic for NodeClient %d: %w", nc.Id, err)
		}

		// Also update settings JSON for linked inbounds so the new expiry is reflected everywhere
		var links []*model.NodeClientLink
		_ = tx.Where("node_client_id = ?", nc.Id).Find(&links).Error
		for _, l := range links {
			var inbound model.Inbound
			if err := tx.First(&inbound, l.InboundId).Error; err == nil {
				flow := l.Flow
				if flow == "" {
					flow = nc.Flow
				}
				removeClientFromInboundSettings(&inbound, nc.Email, nc.UUID, nc.Password, nc.Auth)
				ncWithNewExpiry := *nc
				ncWithNewExpiry.ExpiryTime = newExpiryTime
				ncWithNewExpiry.Enable = true
				addClientToInboundSettings(&inbound, &ncWithNewExpiry, flow)
				_ = tx.Model(&model.Inbound{}).Where("id = ?", inbound.Id).Update("settings", inbound.Settings).Error
				renewed = append(renewed, renewedEntry{
					inbound: inbound,
					nc:      ncWithNewExpiry,
					flow:    flow,
				})
			}
		}

		logger.Debugf("AutoRenewed NodeClient %d (%s): new expiry=%d", nc.Id, nc.Email, newExpiryTime)
	}

	if err := tx.Commit().Error; err != nil {
		return err
	}

	if len(renewed) > 0 {
		hs := callerHS
		ownHS := false
		if hs == nil {
			hs = NewHotSyncSession()
			ownHS = true
		}
		for i := range renewed {
			hs.AddNodeClient(&renewed[i].inbound, &renewed[i].nc, renewed[i].flow, database.GetDB())
		}
		if ownHS {
			_ = hs.Flush()
		}
	}

	logger.Debugf("AutoRenewed %d node clients", len(nodeClients))
	return nil
}

// ---------------------------------------------------------------------------
// Xray config synthesis
// ---------------------------------------------------------------------------

// synthesiseClient maps a NodeClient + NodeClientLink into a model.Client that
// can be embedded in an inbound's settings.clients array.
//
// Field mapping:
//   - Email      → nc.Email
//   - ID         → nc.UUID        (used for vmess/vless)
//   - Password   → nc.Password    (used for trojan/shadowsocks)
//   - Auth       → nc.Auth        (used for hysteria)
//   - Security   → nc.Security
//   - Flow       → link.Flow if non-empty, else nc.Flow
//   - TotalGB    → nc.TotalGB
//   - ExpiryTime → nc.ExpiryTime
//   - LimitIP    → nc.LimitIP
//   - TgID       → nc.TgID
//   - Enable     → nc.Enable
//   - Reset      → nc.Reset
//   - Comment    → nc.Comment
//   - SubID      → nc.SubID
//
// Requirements: 3.2, 8.5 (Property 5)
func (s *NodeClientService) synthesiseClient(nc *model.NodeClient, link *model.NodeClientLink) model.Client {
	flow := link.Flow
	if flow == "" {
		flow = nc.Flow
	}

	auth := nc.Auth
	if auth == "" && nc.Password != "" {
		auth = nc.Password
	}

	pass := nc.MasquePass
	if pass == "" {
		pass = nc.Password
	}

	secret := nc.Secret
	if secret != "" && !model.IsValidMtprotoSecret(secret) {
		secret = ""
	}

	privKey, pubKey, _ := wireguard.EnsureWireguardKeypair(nc.PrivateKey, nc.PublicKey)
	psk := nc.PreSharedKey
	if psk == "" {
		psk = nc.Psk
	}
	if !wireguard.IsValidWireguardKey(psk) {
		psk = ""
	}

	return model.Client{
		ID:             nc.UUID,
		Password:       nc.Password,
		SSPassword:     nc.SSPassword,
		MasquePass:     pass,
		Pass:           pass,
		Auth:           auth,
		Secret:         secret,
		AdTag:          nc.AdTag,
		PublicKey:      pubKey,
		PrivateKey:     privKey,
		PreSharedKey:   psk,
		Psk:            psk,
		ForwardedPorts: nc.ForwardedPorts,
		Security:       nc.Security,
		Flow:           flow,
		Email:          nc.Email,
		TotalGB:        nc.TotalGB,
		ExpiryTime:     nc.ExpiryTime,
		LimitIP:        nc.LimitIP,
		TgID:           nc.TgID,
		Enable:         nc.Enable,
		Reset:          nc.Reset,
		Comment:        nc.Comment,
		SubID:          nc.SubID,
	}
}

// MergeIntoInboundConfig fetches all enabled NodeClientLinks for the given
// inboundId, synthesises a Client entry for each, detects email collisions
// (logs a warning and skips the offending link), and returns the merged slice.
//
// An "email collision" occurs when a synthesised client's email already appears
// in existingClients OR has already been produced by a previous synthesised
// client in this same call (duplicate node-client emails on the same inbound).
//
// The returned slice is existingClients extended with the synthesised entries;
// the original existingClients slice is never mutated.
//
// Requirements: 3.1, 3.2, 3.3, 3.5 (Properties 3, 5, 6)
func (s *NodeClientService) MergeIntoInboundConfig(inboundId int, existingClients []model.Client) ([]model.Client, error) {
	db := database.GetDB()

	// Fetch all NodeClientLinks for this inbound that belong to an enabled NodeClient.
	// We join node_clients to filter on enable = true in one query.
	type linkWithNC struct {
		LinkFlow       string `gorm:"column:link_flow"`
		ClientID       int    `gorm:"column:client_id"`
		Email          string
		SubID          string
		UUID           string
		Password       string
		SSPassword     string `gorm:"column:ss_password"`
		MasquePass     string `gorm:"column:masque_pass"`
		Auth           string
		Security       string
		ClientFlow     string `gorm:"column:client_flow"`
		Secret         string `gorm:"column:secret"`
		AdTag          string `gorm:"column:ad_tag"`
		PreSharedKey   string `gorm:"column:pre_shared_key"`
		ForwardedPorts string `gorm:"column:forwarded_ports"`
		PublicKey      string `gorm:"column:public_key"`
		PrivateKey     string `gorm:"column:private_key"`
		TotalGB        int64
		ExpiryTime     int64
		LimitIP        int
		TgID           int64
		Enable         bool
		CTEnable       *bool `gorm:"column:ct_enable"`
		Reset          int
		Comment        string
	}
	if db == nil {
		return existingClients, nil
	}
	// Fetch ALL links for inboundId regardless of enable/exhausted state so blocked NodeClients
	// are still registered in seenEmails/seenIDs and never resurrected from existingClients (Loop 2).
	var rows []linkWithNC
	err := db.Table("node_client_links").
		Select(`
			node_client_links.flow AS link_flow,
			node_clients.id AS client_id,
			node_clients.email,
			node_clients.sub_id,
			node_clients.uuid,
			node_clients.password,
			node_clients.ss_password,
			node_clients.masque_pass,
			node_clients.auth,
			node_clients.security,
			node_clients.flow AS client_flow,
			node_clients.secret,
			node_clients.ad_tag,
			node_clients.pre_shared_key,
			node_clients.forwarded_ports,
			node_clients.public_key,
			node_clients.private_key,
			node_clients.total_gb,
			node_clients.expiry_time,
			node_clients.limit_ip,
			node_clients.tg_id,
			node_clients.enable,
			client_traffics.enable AS ct_enable,
			node_clients.reset,
			node_clients.comment`).
		Joins("JOIN node_clients ON node_clients.id = node_client_links.node_client_id").
		Joins("LEFT JOIN client_traffics ON client_traffics.node_client_id = node_clients.id AND client_traffics.inbound_id = node_client_links.inbound_id").
		Where("node_client_links.inbound_id = ?", inboundId).
		Order("node_clients.id ASC").
		Scan(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("fetching node client links for inbound %d: %w", inboundId, err)
	}

	existingByEmail := make(map[string]model.Client, len(existingClients))
	for _, c := range existingClients {
		if c.Email != "" {
			existingByEmail[strings.ToLower(strings.TrimSpace(c.Email))] = c
		}
	}

	merged := make([]model.Client, 0, len(existingClients)+len(rows))
	seenEmails := make(map[string]struct{}, len(existingClients)+len(rows))
	seenIDs := make(map[string]struct{}, len(existingClients)+len(rows))

	now := time.Now().Unix() * 1000
	// 1. Evaluate all linked node clients first (NodeClient is primary source of truth).
	// Register seen keys BEFORE filtering so disabled/expired/exhausted linked clients are not
	// re-added from inbound settings in step 2.
	for _, row := range rows {
		rowEmailKey := strings.ToLower(strings.TrimSpace(row.Email))
		rowIDKey := strings.ToLower(strings.TrimSpace(row.UUID))
		rowPubKey := strings.ToLower(strings.TrimSpace(row.PublicKey))
		if rowEmailKey != "" {
			seenEmails[rowEmailKey] = struct{}{}
		}
		if rowIDKey != "" {
			seenIDs[rowIDKey] = struct{}{}
		}
		if rowPubKey != "" {
			seenIDs[rowPubKey] = struct{}{}
		}

		if !row.Enable || (row.CTEnable != nil && !*row.CTEnable) {
			continue
		}

		// Skip expired node clients
		if row.ExpiryTime > 0 && row.ExpiryTime <= now {
			continue
		}

		// Skip traffic-exhausted node clients across all linked/matching traffic rows
		if row.TotalGB > 0 {
			var totalTraffic struct {
				Up   int64
				Down int64
			}
			err := db.Table("client_traffics").
				Select("COALESCE(MAX(up), 0) as up, COALESCE(MAX(down), 0) as down").
				Where("node_client_id = ? OR LOWER(email) = LOWER(?)", row.ClientID, row.Email).
				Scan(&totalTraffic).Error
			if err == nil && (totalTraffic.Up+totalTraffic.Down) >= row.TotalGB {
				continue
			}
		}

		nc := model.NodeClient{
			Id:             row.ClientID,
			Email:          row.Email,
			SubID:          row.SubID,
			UUID:           row.UUID,
			Password:       row.Password,
			SSPassword:     row.SSPassword,
			MasquePass:     row.MasquePass,
			Auth:           row.Auth,
			Security:       row.Security,
			Flow:           row.ClientFlow,
			Secret:         row.Secret,
			AdTag:          row.AdTag,
			PreSharedKey:   row.PreSharedKey,
			ForwardedPorts: row.ForwardedPorts,
			PublicKey:      row.PublicKey,
			PrivateKey:     row.PrivateKey,
			TotalGB:        row.TotalGB,
			ExpiryTime:     row.ExpiryTime,
			LimitIP:        row.LimitIP,
			TgID:           row.TgID,
			Enable:         row.Enable,
			Reset:          row.Reset,
			Comment:        row.Comment,
		}
		link := model.NodeClientLink{Flow: row.LinkFlow}
		client := s.synthesiseClient(&nc, &link)
		if ec, found := existingByEmail[rowEmailKey]; found {
			if len(client.AllowedIPs) == 0 && len(ec.AllowedIPs) > 0 {
				client.AllowedIPs = ec.AllowedIPs
			}
			if client.PublicKey == "" && ec.PublicKey != "" {
				client.PublicKey = ec.PublicKey
			}
			if client.PrivateKey == "" && ec.PrivateKey != "" {
				client.PrivateKey = ec.PrivateKey
			}
			if (client.Psk == "" || client.PreSharedKey == "") && (ec.Psk != "" || ec.PreSharedKey != "") {
				psk := ec.Psk
				if psk == "" {
					psk = ec.PreSharedKey
				}
				client.Psk = psk
				client.PreSharedKey = psk
			}
		}

		merged = append(merged, client)
	}

	// Batch check remaining existingClients against node_clients so unlinked/stale settings entries
	// for a disabled/expired/exhausted NodeClient are also excluded cleanly.
	var remainingEmails []string
	for _, c := range existingClients {
		if emailKey := strings.ToLower(strings.TrimSpace(c.Email)); emailKey != "" {
			if _, ok := seenEmails[emailKey]; !ok {
				remainingEmails = append(remainingEmails, emailKey)
			}
		}
	}
	blockedNodeClientEmails := make(map[string]bool)
	if len(remainingEmails) > 0 {
		var matchedNCs []model.NodeClient
		if db.Where("LOWER(email) IN ?", remainingEmails).Find(&matchedNCs).Error == nil {
			for i := range matchedNCs {
				if !isNodeClientEligible(db, &matchedNCs[i]) {
					blockedNodeClientEmails[strings.ToLower(strings.TrimSpace(matchedNCs[i].Email))] = true
				}
			}
		}
	}

	// 2. Add existingClients from settings JSON that are not already covered by node clients
	for _, c := range existingClients {
		emailKey := strings.ToLower(strings.TrimSpace(c.Email))
		idKey := strings.ToLower(strings.TrimSpace(c.ID))
		if emailKey != "" {
			if _, ok := seenEmails[emailKey]; ok {
				continue
			}
			if blockedNodeClientEmails[emailKey] {
				continue
			}
		}
		if idKey != "" {
			if _, ok := seenIDs[idKey]; ok {
				continue
			}
		}
		if emailKey != "" {
			seenEmails[emailKey] = struct{}{}
		}
		if idKey != "" {
			seenIDs[idKey] = struct{}{}
		}
		merged = append(merged, c)
	}

	return merged, nil
}

// MergeAllForSubscription is like MergeIntoInboundConfig but includes ALL
// linked node clients regardless of enable, exhaustion or expiry state.
// Use this for subscription link generation where the client list must be
// complete so the subscription page can still render (showing "inactive" etc).
func (s *NodeClientService) MergeAllForSubscription(inboundId int, existingClients []model.Client) ([]model.Client, error) {
	db := database.GetDB()

	type linkWithNC struct {
		LinkFlow       string `gorm:"column:link_flow"`
		ClientID       int    `gorm:"column:client_id"`
		Email          string
		SubID          string
		UUID           string
		Password       string
		SSPassword     string `gorm:"column:ss_password"`
		MasquePass     string `gorm:"column:masque_pass"`
		Auth           string
		Security       string
		ClientFlow     string `gorm:"column:client_flow"`
		Secret         string `gorm:"column:secret"`
		AdTag          string `gorm:"column:ad_tag"`
		PreSharedKey   string `gorm:"column:pre_shared_key"`
		ForwardedPorts string `gorm:"column:forwarded_ports"`
		PublicKey      string `gorm:"column:public_key"`
		PrivateKey     string `gorm:"column:private_key"`
		TotalGB        int64
		ExpiryTime     int64
		LimitIP        int
		TgID           int64
		Enable         bool
		Reset          int
		Comment        string
	}
	if db == nil {
		return existingClients, nil
	}
	var rows []linkWithNC
	err := db.Table("node_client_links").
		Select(`
			node_client_links.flow AS link_flow,
			node_clients.id AS client_id,
			node_clients.email,
			node_clients.sub_id,
			node_clients.uuid,
			node_clients.password,
			node_clients.ss_password,
			node_clients.masque_pass,
			node_clients.auth,
			node_clients.security,
			node_clients.flow AS client_flow,
			node_clients.secret,
			node_clients.ad_tag,
			node_clients.pre_shared_key,
			node_clients.forwarded_ports,
			node_clients.public_key,
			node_clients.private_key,
			node_clients.total_gb,
			node_clients.expiry_time,
			node_clients.limit_ip,
			node_clients.tg_id,
			node_clients.enable,
			node_clients.reset,
			node_clients.comment`).
		Joins("JOIN node_clients ON node_clients.id = node_client_links.node_client_id").
		Where("node_client_links.inbound_id = ?", inboundId).
		Order("node_clients.id ASC").
		Scan(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("fetching node client links for inbound %d: %w", inboundId, err)
	}

	existingByEmail := make(map[string]model.Client, len(existingClients))
	for _, c := range existingClients {
		if c.Email != "" {
			existingByEmail[strings.ToLower(strings.TrimSpace(c.Email))] = c
		}
	}

	merged := make([]model.Client, 0, len(existingClients)+len(rows))
	seenEmails := make(map[string]struct{}, len(existingClients)+len(rows))
	seenIDs := make(map[string]struct{}, len(existingClients)+len(rows))

	// Include ALL linked node clients (no filtering on enable/expiry/quota).
	for _, row := range rows {
		rowEmailKey := strings.ToLower(strings.TrimSpace(row.Email))
		rowIDKey := strings.ToLower(strings.TrimSpace(row.UUID))
		rowPubKey := strings.ToLower(strings.TrimSpace(row.PublicKey))
		if rowEmailKey != "" {
			seenEmails[rowEmailKey] = struct{}{}
		}
		if rowIDKey != "" {
			seenIDs[rowIDKey] = struct{}{}
		}
		if rowPubKey != "" {
			seenIDs[rowPubKey] = struct{}{}
		}

		nc := model.NodeClient{
			Id:             row.ClientID,
			Email:          row.Email,
			SubID:          row.SubID,
			UUID:           row.UUID,
			Password:       row.Password,
			SSPassword:     row.SSPassword,
			MasquePass:     row.MasquePass,
			Auth:           row.Auth,
			Security:       row.Security,
			Flow:           row.ClientFlow,
			Secret:         row.Secret,
			AdTag:          row.AdTag,
			PreSharedKey:   row.PreSharedKey,
			ForwardedPorts: row.ForwardedPorts,
			PublicKey:      row.PublicKey,
			PrivateKey:     row.PrivateKey,
			TotalGB:        row.TotalGB,
			ExpiryTime:     row.ExpiryTime,
			LimitIP:        row.LimitIP,
			TgID:           row.TgID,
			Enable:         row.Enable,
			Reset:          row.Reset,
			Comment:        row.Comment,
		}
		link := model.NodeClientLink{Flow: row.LinkFlow}
		client := s.synthesiseClient(&nc, &link)
		if ec, found := existingByEmail[rowEmailKey]; found {
			if len(client.AllowedIPs) == 0 && len(ec.AllowedIPs) > 0 {
				client.AllowedIPs = ec.AllowedIPs
			}
			if client.PublicKey == "" && ec.PublicKey != "" {
				client.PublicKey = ec.PublicKey
			}
			if client.PrivateKey == "" && ec.PrivateKey != "" {
				client.PrivateKey = ec.PrivateKey
			}
			if (client.Psk == "" || client.PreSharedKey == "") && (ec.Psk != "" || ec.PreSharedKey != "") {
				psk := ec.Psk
				if psk == "" {
					psk = ec.PreSharedKey
				}
				client.Psk = psk
				client.PreSharedKey = psk
			}
		}

		merged = append(merged, client)
	}

	// Add existingClients from settings JSON that are not already covered by node clients
	for _, c := range existingClients {
		emailKey := strings.ToLower(strings.TrimSpace(c.Email))
		idKey := strings.ToLower(strings.TrimSpace(c.ID))
		if emailKey != "" {
			if _, ok := seenEmails[emailKey]; ok {
				continue
			}
		}
		if idKey != "" {
			if _, ok := seenIDs[idKey]; ok {
				continue
			}
		}
		if emailKey != "" {
			seenEmails[emailKey] = struct{}{}
		}
		if idKey != "" {
			seenIDs[idKey] = struct{}{}
		}
		merged = append(merged, c)
	}

	return merged, nil
}

// ---------------------------------------------------------------------------
// Extended Client Operations
// ---------------------------------------------------------------------------

type NodeClientLinkInput struct {
	InboundId int    `json:"inboundId" form:"inboundId"`
	Flow      string `json:"flow"      form:"flow"`
}

var nodeClientOpMutex sync.Mutex

// SetLinks replaces all links for a client with the provided list.
// Dynamically adds and removes users from running Xray via API without restarting Xray.
func (s *NodeClientService) SetLinks(nodeClientId int, links []NodeClientLinkInput) (bool, error) {
	nodeClientOpMutex.Lock()
	defer nodeClientOpMutex.Unlock()

	db := database.GetDB()
	nc := &model.NodeClient{}
	if err := db.First(nc, nodeClientId).Error; err != nil {
		return false, fmt.Errorf("client not found (id=%d): %w", nodeClientId, err)
	}

	var allInbounds []model.Inbound
	if err := db.Find(&allInbounds).Error; err != nil {
		return false, err
	}
	inboundMap := make(map[int]*model.Inbound, len(allInbounds))
	for i := range allInbounds {
		inboundMap[allInbounds[i].Id] = &allInbounds[i]
	}
	modifiedInbounds := make(map[int]bool)

	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	var currentLinks []model.NodeClientLink
	if err := tx.Where("node_client_id = ?", nodeClientId).Find(&currentLinks).Error; err != nil {
		tx.Rollback()
		return false, err
	}

	newInboundMap := make(map[int]string, len(links))
	for _, l := range links {
		newInboundMap[l.InboundId] = l.Flow
	}

	var removedInboundIds []int
	var addedLinks []NodeClientLinkInput
	var updatedFlowLinks []NodeClientLinkInput

	// Remove links not in new set
	for _, cl := range currentLinks {
		if _, keep := newInboundMap[cl.InboundId]; !keep {
			removedInboundIds = append(removedInboundIds, cl.InboundId)
			if err := tx.Delete(&cl).Error; err != nil {
				tx.Rollback()
				return false, err
			}
			_ = tx.Model(&xray.ClientTraffic{}).
				Where("LOWER(email) = LOWER(?) AND node_client_id = ? AND inbound_id = ?", nc.Email, nodeClientId, cl.InboundId).
				Update("node_client_id", nil).Error

			if ib, ok := inboundMap[cl.InboundId]; ok {
				if removeClientFromInboundSettings(ib, nc.Email, nc.UUID, nc.Password, nc.Auth) {
					modifiedInbounds[ib.Id] = true
				}
			}
		}
	}

	// Add or update links
	for _, l := range links {
		if ib, ok := inboundMap[l.InboundId]; !ok || !ib.CanAddClient() {
			continue
		}
		var existing model.NodeClientLink
		err := tx.Where("node_client_id = ? AND inbound_id = ?", nodeClientId, l.InboundId).First(&existing).Error
		if err == gorm.ErrRecordNotFound {
			addedLinks = append(addedLinks, l)
			newLink := model.NodeClientLink{
				NodeClientId: nodeClientId,
				InboundId:    l.InboundId,
				Flow:         l.Flow,
			}
			if err := tx.Create(&newLink).Error; err != nil {
				tx.Rollback()
				return false, err
			}

			if ib, ok := inboundMap[l.InboundId]; ok {
				if addClientToInboundSettings(ib, nc, l.Flow) {
					modifiedInbounds[ib.Id] = true
				}
			}

			if err := s.upsertLinkedClientTrafficTx(tx, nc, l.InboundId); err != nil {
				tx.Rollback()
				return false, err
			}
		} else if err == nil {
			if existing.Flow != l.Flow {
				existing.Flow = l.Flow
				_ = tx.Save(&existing).Error
				updatedFlowLinks = append(updatedFlowLinks, l)

				if ib, ok := inboundMap[l.InboundId]; ok {
					if updateClientFlowInInboundSettings(ib, nc.Email, nc.UUID, l.Flow) {
						modifiedInbounds[ib.Id] = true
					}
				}
			}
		}
	}

	// Flush modified inbound settings once per inbound
	for inId := range modifiedInbounds {
		if ib, ok := inboundMap[inId]; ok {
			if err := tx.Model(&model.Inbound{}).Where("id = ?", ib.Id).Update("settings", ib.Settings).Error; err != nil {
				tx.Rollback()
				return false, err
			}
		}
	}

	if err := tx.Commit().Error; err != nil {
		return false, err
	}

	// Hot-sync changes with running Xray
	needRestart := false
	if len(removedInboundIds) > 0 || len(updatedFlowLinks) > 0 || len(addedLinks) > 0 {
		hs := NewHotSyncSession()

		// 1. Remove users from unlinked inbounds
		for _, inId := range removedInboundIds {
			if ib, ok := inboundMap[inId]; ok {
				hs.RemoveUser(ib, nc.Email)
			}
		}

		// 2. For updated flow links: remove and re-add with new flow
		for _, l := range updatedFlowLinks {
			if ib, ok := inboundMap[l.InboundId]; ok {
				hs.RemoveUser(ib, nc.Email)
				hs.AddNodeClient(ib, nc, l.Flow)
			}
		}

		// 3. For newly added links: add user
		for _, l := range addedLinks {
			if ib, ok := inboundMap[l.InboundId]; ok {
				hs.AddNodeClient(ib, nc, l.Flow)
			}
		}

		needRestart = hs.Flush()
	}
	return needRestart, nil
}

// BulkSetLinks updates links for multiple clients according to the specified action.
// Supported actions:
//   - "set" / "replace": replaces all links of each client with inboundIds
//   - "add": preserves existing links and adds inboundIds (optionally updating flow)
//   - "remove": removes inboundIds from each client's existing links
func (s *NodeClientService) BulkSetLinks(clientIds []int, inboundIds []int, action string, flow string) (bool, error) {
	if len(clientIds) == 0 {
		return false, nil
	}

	nodeClientOpMutex.Lock()
	defer nodeClientOpMutex.Unlock()

	db := database.GetDB()

	// 1. Fetch all requested clients
	var clients []model.NodeClient
	if err := db.Where("id IN ?", clientIds).Find(&clients).Error; err != nil {
		return false, err
	}
	if len(clients) == 0 {
		return false, nil
	}

	// 2. Fetch all current links for these clients
	var allCurrentLinks []model.NodeClientLink
	if err := db.Where("node_client_id IN ?", clientIds).Find(&allCurrentLinks).Error; err != nil {
		return false, err
	}
	currentLinksByClient := make(map[int][]model.NodeClientLink, len(clients))
	for _, l := range allCurrentLinks {
		currentLinksByClient[l.NodeClientId] = append(currentLinksByClient[l.NodeClientId], l)
	}

	// 3. Cache all inbounds that could be affected
	var inbounds []model.Inbound
	if err := db.Find(&inbounds).Error; err != nil {
		return false, err
	}
	inboundMap := make(map[int]*model.Inbound, len(inbounds))
	for i := range inbounds {
		inboundMap[inbounds[i].Id] = &inbounds[i]
	}

	type hotSyncAction struct {
		inboundId int
		email     string
		nc        *model.NodeClient
		flow      string
		isRemove  bool
	}
	var hotSyncItems []hotSyncAction
	modifiedInbounds := make(map[int]bool)

	// 4. Perform all database changes inside a SINGLE atomic transaction
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	for i := range clients {
		nc := &clients[i]
		curLinks := currentLinksByClient[nc.Id]

		// Determine target links for this client
		var targetLinks []NodeClientLinkInput
		switch action {
		case "add":
			linkMap := make(map[int]string, len(curLinks)+len(inboundIds))
			for _, l := range curLinks {
				linkMap[l.InboundId] = l.Flow
			}
			for _, inId := range inboundIds {
				if ib, ok := inboundMap[inId]; !ok || !ib.CanAddClient() {
					continue
				}
				if flow != "" {
					linkMap[inId] = flow
				} else if _, ok := linkMap[inId]; !ok {
					linkMap[inId] = ""
				}
			}
			targetLinks = make([]NodeClientLinkInput, 0, len(linkMap))
			for inId, fl := range linkMap {
				targetLinks = append(targetLinks, NodeClientLinkInput{
					InboundId: inId,
					Flow:      fl,
				})
			}

		case "remove":
			removeSet := make(map[int]bool, len(inboundIds))
			for _, inId := range inboundIds {
				removeSet[inId] = true
			}
			targetLinks = make([]NodeClientLinkInput, 0, len(curLinks))
			for _, l := range curLinks {
				if !removeSet[l.InboundId] {
					targetLinks = append(targetLinks, NodeClientLinkInput{
						InboundId: l.InboundId,
						Flow:      l.Flow,
					})
				}
			}

		default: // "set" or "replace"
			targetLinks = make([]NodeClientLinkInput, 0, len(inboundIds))
			for _, inId := range inboundIds {
				if ib, ok := inboundMap[inId]; !ok || !ib.CanAddClient() {
					continue
				}
				targetLinks = append(targetLinks, NodeClientLinkInput{
					InboundId: inId,
					Flow:      flow,
				})
			}
		}

		newInboundMap := make(map[int]string, len(targetLinks))
		for _, l := range targetLinks {
			newInboundMap[l.InboundId] = l.Flow
		}

		// Remove links not in target set
		for _, cl := range curLinks {
			if _, keep := newInboundMap[cl.InboundId]; !keep {
				if err := tx.Delete(&cl).Error; err != nil {
					tx.Rollback()
					return false, err
				}
				_ = tx.Model(&xray.ClientTraffic{}).
					Where("LOWER(email) = LOWER(?) AND node_client_id = ? AND inbound_id = ?", nc.Email, nc.Id, cl.InboundId).
					Update("node_client_id", nil).Error

				if ib, ok := inboundMap[cl.InboundId]; ok {
					if removeClientFromInboundSettings(ib, nc.Email, nc.UUID, nc.Password, nc.Auth) {
						modifiedInbounds[ib.Id] = true
					}
				}
				hotSyncItems = append(hotSyncItems, hotSyncAction{
					inboundId: cl.InboundId,
					email:     nc.Email,
					isRemove:  true,
				})
			}
		}

		// Add or update links
		curMap := make(map[int]model.NodeClientLink, len(curLinks))
		for _, cl := range curLinks {
			curMap[cl.InboundId] = cl
		}

		for _, l := range targetLinks {
			if existing, exists := curMap[l.InboundId]; !exists {
				newLink := model.NodeClientLink{
					NodeClientId: nc.Id,
					InboundId:    l.InboundId,
					Flow:         l.Flow,
				}
				if err := tx.Create(&newLink).Error; err != nil {
					tx.Rollback()
					return false, err
				}

				if ib, ok := inboundMap[l.InboundId]; ok {
					if addClientToInboundSettings(ib, nc, l.Flow) {
						modifiedInbounds[ib.Id] = true
					}
				}

				if err := s.upsertLinkedClientTrafficTx(tx, nc, l.InboundId); err != nil {
					tx.Rollback()
					return false, err
				}

				hotSyncItems = append(hotSyncItems, hotSyncAction{
					inboundId: l.InboundId,
					email:     nc.Email,
					nc:        nc,
					flow:      l.Flow,
					isRemove:  false,
				})
			} else {
				if existing.Flow != l.Flow {
					existing.Flow = l.Flow
					_ = tx.Save(&existing).Error

					if ib, ok := inboundMap[l.InboundId]; ok {
						if updateClientFlowInInboundSettings(ib, nc.Email, nc.UUID, l.Flow) {
							modifiedInbounds[ib.Id] = true
						}
					}
					hotSyncItems = append(hotSyncItems, hotSyncAction{
						inboundId: l.InboundId,
						email:     nc.Email,
						isRemove:  true,
					})
					hotSyncItems = append(hotSyncItems, hotSyncAction{
						inboundId: l.InboundId,
						email:     nc.Email,
						nc:        nc,
						flow:      l.Flow,
						isRemove:  false,
					})
				}
			}
		}
	}

	// Flush modified inbound settings once per inbound
	for inId := range modifiedInbounds {
		if ib, ok := inboundMap[inId]; ok {
			if err := tx.Model(&model.Inbound{}).Where("id = ?", ib.Id).Update("settings", ib.Settings).Error; err != nil {
				tx.Rollback()
				return false, err
			}
		}
	}

	if err := tx.Commit().Error; err != nil {
		return false, err
	}

	// 5. Hot-sync changes with running Xray (local or remote) outside of the DB transaction
	needRestart := false
	if len(hotSyncItems) > 0 {
		hs := NewHotSyncSession()
		for _, item := range hotSyncItems {
			if ib, ok := inboundMap[item.inboundId]; ok {
				if item.isRemove {
					hs.RemoveUser(ib, item.email)
				} else {
					hs.AddNodeClient(ib, item.nc, item.flow)
				}
			}
		}
		needRestart = hs.Flush()
	}
	return needRestart, nil
}

// BulkCreate creates multiple clients and links each to the specified inbounds.
// Hot-adds users to running Xray via API without restarting Xray.
func (s *NodeClientService) BulkCreate(clients []model.NodeClient, inboundIds []int) (bool, error) {
	nodeClientOpMutex.Lock()
	defer nodeClientOpMutex.Unlock()

	db := database.GetDB()

	// Pre-fetch inbounds
	var inbounds []model.Inbound
	if len(inboundIds) > 0 {
		if err := db.Where("id IN ?", inboundIds).Find(&inbounds).Error; err != nil {
			return false, err
		}
	}
	inboundMap := make(map[int]*model.Inbound, len(inbounds))
	for i := range inbounds {
		inboundMap[inbounds[i].Id] = &inbounds[i]
	}
	modifiedInbounds := make(map[int]bool)

	// Validate emails and subIDs before opening write transaction
	for i := range clients {
		nc := &clients[i]
		if err := s.checkEmailUnique(nc.Email, 0); err != nil {
			return false, err
		}
		if err := s.checkSubIDUnique(nc.SubID, 0); err != nil {
			return false, err
		}
	}

	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	for i := range clients {
		nc := &clients[i]
		nc.Secret = model.EnsureMtprotoSecret(nc.Secret, "")
		priv, pub, err := wireguard.EnsureWireguardKeypair(nc.PrivateKey, nc.PublicKey)
		if err == nil {
			nc.PrivateKey = priv
			nc.PublicKey = pub
		}
		if nc.PreSharedKey == "" && nc.Psk != "" {
			nc.PreSharedKey = nc.Psk
		}
		if !wireguard.IsValidWireguardKey(nc.PreSharedKey) {
			if psk, err := wireguard.GenerateWireguardPSK(); err == nil {
				nc.PreSharedKey = psk
			}
		}
		nc.Psk = nc.PreSharedKey
		if err := tx.Create(nc).Error; err != nil {
			tx.Rollback()
			return false, err
		}

		for _, inId := range inboundIds {
			ib, ok := inboundMap[inId]
			if !ok || !ib.CanAddClient() {
				continue
			}
			link := model.NodeClientLink{
				NodeClientId: nc.Id,
				InboundId:    inId,
				Flow:         nc.Flow,
			}
			if err := tx.Create(&link).Error; err != nil {
				tx.Rollback()
				return false, err
			}

			if ib, ok := inboundMap[inId]; ok {
				if addClientToInboundSettings(ib, nc, nc.Flow) {
					modifiedInbounds[ib.Id] = true
				}
			}

			ct := xray.ClientTraffic{
				InboundId:    inId,
				Email:        nc.Email,
				Enable:       true,
				Up:           0,
				Down:         0,
				Total:        nc.TotalGB,
				ExpiryTime:   nc.ExpiryTime,
				Reset:        nc.Reset,
				NodeClientId: &nc.Id,
			}
			if err := tx.Create(&ct).Error; err != nil {
				tx.Rollback()
				return false, err
			}
		}
	}

	// Flush modified inbound settings once per inbound
	for inId := range modifiedInbounds {
		if ib, ok := inboundMap[inId]; ok {
			if err := tx.Model(&model.Inbound{}).Where("id = ?", ib.Id).Update("settings", ib.Settings).Error; err != nil {
				tx.Rollback()
				return false, err
			}
		}
	}

	if err := tx.Commit().Error; err != nil {
		return false, err
	}

	needRestart := false
	if len(inboundIds) > 0 {
		hs := NewHotSyncSession()
		for _, inId := range inboundIds {
			if ib, ok := inboundMap[inId]; ok {
				for i := range clients {
					hs.AddNodeClient(ib, &clients[i], clients[i].Flow)
				}
			}
		}
		needRestart = hs.Flush()
	}
	return needRestart, nil
}

// Toggle toggles the enable flag of a NodeClient and hot-adds/removes it from Xray.
func (s *NodeClientService) Toggle(id int) (bool, error) {
	nc, err := s.GetByID(id)
	if err != nil {
		return false, err
	}
	nc.Enable = !nc.Enable
	return s.Update(nc)
}

// ResetAllTraffics resets upload and download counters on all clients.
func (s *NodeClientService) ResetAllTraffics() error {
	nodeClientOpMutex.Lock()
	defer nodeClientOpMutex.Unlock()

	db := database.GetDB()
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	if err := tx.Model(&xray.ClientTraffic{}).
		Where("node_client_id IS NOT NULL").
		Updates(map[string]interface{}{"up": 0, "down": 0}).Error; err != nil {
		tx.Rollback()
		return err
	}
	now := time.Now().Unix() * 1000
	var enabledClientIds []int
	tx.Model(&model.NodeClient{}).
		Where("enable = ? AND (expiry_time <= 0 OR expiry_time > ?)", true, now).
		Pluck("id", &enabledClientIds)
	if len(enabledClientIds) > 0 {
		if err := tx.Model(&xray.ClientTraffic{}).
			Where("node_client_id IN ?", enabledClientIds).
			Update("enable", true).Error; err != nil {
			tx.Rollback()
			return err
		}
	}

	if err := tx.Commit().Error; err != nil {
		return err
	}

	var localCount int64
	_ = db.Model(&model.Inbound{}).Where("node_id = 0 AND enable = ?", true).Count(&localCount).Error
	if localCount > 0 {
		isNeedXrayRestart.Store(true)
	}
	go SyncAllEnabledNodes(false)
	return nil
}

// DeleteDepleted deletes all clients whose quota is exhausted or expiry time has passed.
func (s *NodeClientService) DeleteDepleted() (bool, error) {
	nodeClientOpMutex.Lock()
	defer nodeClientOpMutex.Unlock()

	return s.deleteDepletedUnlocked()
}

func (s *NodeClientService) deleteDepletedUnlocked() (bool, error) {
	db := database.GetDB()
	var clients []*model.NodeClient
	if err := db.Find(&clients).Error; err != nil {
		return false, err
	}
	now := time.Now().Unix() * 1000

	type trafficSum struct {
		NodeClientId int   `gorm:"column:node_client_id"`
		TotalUp      int64 `gorm:"column:total_up"`
		TotalDown    int64 `gorm:"column:total_down"`
	}
	var sums []trafficSum
	_ = db.Model(&xray.ClientTraffic{}).
		Where("node_client_id IS NOT NULL").
		Select("node_client_id, SUM(up) as total_up, SUM(down) as total_down").
		Group("node_client_id").
		Scan(&sums).Error

	trafficByNc := make(map[int]int64, len(sums))
	for _, sum := range sums {
		trafficByNc[sum.NodeClientId] = sum.TotalUp + sum.TotalDown
	}

	var idsToDelete []int
	for _, nc := range clients {
		if nc.ExpiryTime > 0 && nc.ExpiryTime <= now {
			idsToDelete = append(idsToDelete, nc.Id)
			continue
		}
		used := trafficByNc[nc.Id]
		if nc.TotalGB > 0 && used >= nc.TotalGB {
			idsToDelete = append(idsToDelete, nc.Id)
			continue
		}
		if !nc.Enable && nc.TotalGB > 0 && used >= nc.TotalGB {
			idsToDelete = append(idsToDelete, nc.Id)
		}
	}
	if len(idsToDelete) > 0 {
		return s.bulkDeleteUnlocked(idsToDelete)
	}
	return false, nil
}

// GetLinkedInboundsCounts returns a map of inboundId -> linked clients count.
func (s *NodeClientService) GetLinkedInboundsCounts() (map[int]int, error) {
	db := database.GetDB()
	type countRow struct {
		InboundId int `gorm:"column:inbound_id"`
		Count     int `gorm:"column:count"`
	}
	var rows []countRow
	err := db.Table("node_client_links").
		Select("inbound_id, count(*) as count").
		Group("inbound_id").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	res := make(map[int]int, len(rows))
	for _, r := range rows {
		res[r.InboundId] = r.Count
	}
	return res, nil
}

// MigrateLegacyClients scans all inbounds for clients embedded in settings JSON.
// Any client that does not yet exist in node_clients is imported into node_clients,
// linked to its inbound in node_client_links, and its client_traffics row is associated.
func (s *NodeClientService) MigrateLegacyClients() error {
	db := database.GetDB()
	if db == nil {
		return nil
	}

	var inbounds []*model.Inbound
	if err := db.Find(&inbounds).Error; err != nil {
		return err
	}

	for _, inbound := range inbounds {
		if inbound.Settings == "" {
			continue
		}
		var raw map[string]interface{}
		if err := json.Unmarshal([]byte(inbound.Settings), &raw); err != nil {
			continue
		}
		clientsRaw, ok := raw["clients"]
		if !ok || clientsRaw == nil {
			continue
		}
		clientsList, ok := clientsRaw.([]interface{})
		if !ok || len(clientsList) == 0 {
			continue
		}

		for _, item := range clientsList {
			cMap, ok := item.(map[string]interface{})
			if !ok {
				continue
			}
			email, _ := cMap["email"].(string)
			if email == "" {
				continue
			}

			// Check if NodeClient with this email already exists
			var existingNC model.NodeClient
			err := db.Where("LOWER(email) = LOWER(?)", email).First(&existingNC).Error
			if err == gorm.ErrRecordNotFound {
				subId, _ := cMap["subId"].(string)
				id, _ := cMap["id"].(string)
				password, _ := cMap["password"].(string)
				auth, _ := cMap["auth"].(string)
				security, _ := cMap["security"].(string)
				flow, _ := cMap["flow"].(string)
				comment, _ := cMap["comment"].(string)

				var totalGB int64
				if v, ok := cMap["totalGB"].(float64); ok {
					totalGB = int64(v)
				}
				var expiryTime int64
				if v, ok := cMap["expiryTime"].(float64); ok {
					expiryTime = int64(v)
				}
				var limitIp int
				if v, ok := cMap["limitIp"].(float64); ok {
					limitIp = int(v)
				}
				var tgId int64
				if v, ok := cMap["tgId"].(float64); ok {
					tgId = int64(v)
				}
				var reset int
				if v, ok := cMap["reset"].(float64); ok {
					reset = int(v)
				}
				enable := true
				if v, ok := cMap["enable"].(bool); ok {
					enable = v
				}

				newNC := model.NodeClient{
					Email:      email,
					SubID:      subId,
					UUID:       id,
					Password:   password,
					Auth:       auth,
					Security:   security,
					Flow:       flow,
					TotalGB:    totalGB,
					ExpiryTime: expiryTime,
					LimitIP:    limitIp,
					TgID:       tgId,
					Enable:     enable,
					Reset:      reset,
					Comment:    comment,
				}
				if err := db.Create(&newNC).Error; err != nil {
					logger.Warningf("MigrateLegacyClients: failed to create client %s: %v", email, err)
					continue
				}
				existingNC = newNC
			} else if err != nil {
				continue
			}

			// Ensure link exists
			var linkCount int64
			db.Model(&model.NodeClientLink{}).
				Where("node_client_id = ? AND inbound_id = ?", existingNC.Id, inbound.Id).
				Count(&linkCount)
			if linkCount == 0 {
				flow, _ := cMap["flow"].(string)
				link := model.NodeClientLink{
					NodeClientId: existingNC.Id,
					InboundId:    inbound.Id,
					Flow:         flow,
				}
				_ = db.Create(&link).Error
			}

			// Associate existing ClientTraffic row with node_client_id
			_ = db.Model(&xray.ClientTraffic{}).
				Where("email = ? AND inbound_id = ? AND (node_client_id IS NULL OR node_client_id = 0)", email, inbound.Id).
				Update("node_client_id", existingNC.Id).Error
		}
	}
	return nil
}
