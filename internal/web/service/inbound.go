package service

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"x-ui/internal/amneziawgnet"
	"x-ui/internal/database"
	"x-ui/internal/database/model"
	"x-ui/internal/logger"
	"x-ui/internal/mtproto"
	"x-ui/internal/util/common"
	"x-ui/internal/util/random"
	"x-ui/internal/util/wireguard"
	"x-ui/xray"

	"gorm.io/gorm"
)

type InboundService struct {
	xrayApi           xray.XrayAPI
	nodeClientService NodeClientService
}

func (s *InboundService) GetInbounds(userId int) ([]*model.Inbound, error) {
	db := database.GetDB()
	var inbounds []*model.Inbound
	// Order by sort (nullable) then id to provide stable ordering. Use COALESCE to handle NULLs.
	query := db.Model(model.Inbound{}).Preload("ClientStats")
	if userId > 0 {
		query = query.Where("user_id = ? OR user_id = 0", userId)
	}
	err := query.Order("COALESCE(sort, id) ASC, id ASC").Find(&inbounds).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, err
	}
	return inbounds, nil
}

func (s *InboundService) GetAllInbounds() ([]*model.Inbound, error) {
	db := database.GetDB()
	var inbounds []*model.Inbound
	err := db.Model(model.Inbound{}).Preload("ClientStats").Order("COALESCE(sort, id) ASC, id ASC").Find(&inbounds).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, err
	}
	return inbounds, nil
}

// ReorderInbounds updates sort values for a list of inbound IDs in the order provided.
// ids: slice of inbound IDs in desired order (first element gets sort = 0).
func (s *InboundService) ReorderInbounds(ids []int) error {
	if len(ids) == 0 {
		return nil
	}
	db := database.GetDB()
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	for idx, id := range ids {
		res := tx.Model(&model.Inbound{}).Where("id = ?", id).Update("sort", idx)
		if res.Error != nil {
			tx.Rollback()
			return res.Error
		}
		if res.RowsAffected == 0 {
			tx.Rollback()
			return fmt.Errorf("inbound id %d not found", id)
		}
	}

	if err := tx.Commit().Error; err != nil {
		return err
	}
	return nil
}

func (s *InboundService) checkPortExist(inbound *model.Inbound, ignoreId int) (bool, error) {
	ports, err := inboundPorts(inbound)
	if err != nil {
		return false, err
	}
	db := database.GetDB().Model(model.Inbound{}).Where("node_id = ?", inbound.NodeId)
	if inbound.Listen != "" && inbound.Listen != "0.0.0.0" && inbound.Listen != "::" && inbound.Listen != "::0" {
		db = db.Where("(listen = ? OR listen IN ?)", inbound.Listen, []string{"", "0.0.0.0", "::", "::0"})
	}
	if ignoreId > 0 {
		db = db.Where("id != ?", ignoreId)
	}
	var others []*model.Inbound
	if err := db.Find(&others).Error; err != nil {
		return false, err
	}
	for _, other := range others {
		taken, err := inboundPorts(other)
		if err != nil {
			continue
		}
		for _, wanted := range ports {
			for _, occupied := range taken {
				if wanted[0] <= occupied[1] && occupied[0] <= wanted[1] {
					return true, nil
				}
			}
		}
	}
	return false, nil
}

func inboundPorts(inbound *model.Inbound) ([][2]int, error) {
	if inbound == nil || inbound.Port < 1 || inbound.Port > 65535 {
		return nil, common.NewError("invalid inbound port")
	}
	ranges := [][2]int{{inbound.Port, inbound.Port}}
	for _, part := range strings.Split(inbound.ExtraPorts, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		from, to, found := strings.Cut(part, "-")
		start, err1 := strconv.Atoi(strings.TrimSpace(from))
		end := start
		var err2 error
		if found {
			end, err2 = strconv.Atoi(strings.TrimSpace(to))
		}
		if err1 != nil || err2 != nil || start < 1 || end > 65535 || start > end {
			return nil, common.NewErrorf("invalid extra ports %q", part)
		}
		ranges = append(ranges, [2]int{start, end})
	}
	return ranges, nil
}

func (s *InboundService) ensureUniqueInboundTag(db *gorm.DB, inbound *model.Inbound) {
	if inbound == nil {
		return
	}
	if inbound.Tag == "" {
		if inbound.Listen == "" || inbound.Listen == "0.0.0.0" || inbound.Listen == "::" || inbound.Listen == "::0" {
			inbound.Tag = fmt.Sprintf("inbound-%v", inbound.Port)
		} else {
			inbound.Tag = fmt.Sprintf("inbound-%v:%v", inbound.Listen, inbound.Port)
		}
	}
	if inbound.NodeId > 0 && !strings.HasPrefix(inbound.Tag, fmt.Sprintf("inbound-n%d-", inbound.NodeId)) {
		base := strings.TrimPrefix(inbound.Tag, "inbound-")
		inbound.Tag = fmt.Sprintf("inbound-n%d-%s", inbound.NodeId, base)
	}
	candidate := inbound.Tag
	for i := 1; i <= 50; i++ {
		var count int64
		q := db.Model(&model.Inbound{}).Where("tag = ?", candidate)
		if inbound.Id > 0 {
			q = q.Where("id != ?", inbound.Id)
		}
		if err := q.Count(&count).Error; err != nil || count == 0 {
			inbound.Tag = candidate
			return
		}
		candidate = fmt.Sprintf("%s-%d", inbound.Tag, i)
	}
}

func extractInboundSettingMaps(settingsJSON string) []map[string]interface{} {
	if strings.TrimSpace(settingsJSON) == "" {
		return nil
	}
	var settings map[string]interface{}
	if err := json.Unmarshal([]byte(settingsJSON), &settings); err != nil || settings == nil {
		return nil
	}
	var result []map[string]interface{}
	for _, key := range []string{"clients", "peers", "users"} {
		items, ok := settings[key].([]interface{})
		if !ok {
			continue
		}
		for _, raw := range items {
			if m, ok := raw.(map[string]interface{}); ok {
				result = append(result, m)
			}
		}
	}
	return result
}

func extractInboundEmails(settingsJSON string) []string {
	var emails []string
	for _, m := range extractInboundSettingMaps(settingsJSON) {
		if email, ok := m["email"].(string); ok && email != "" {
			emails = append(emails, email)
		}
	}
	return emails
}

func (s *InboundService) GetClientReverseTags() (string, error) {
	db := database.GetDB()
	var inbounds []model.Inbound
	err := db.Model(&model.Inbound{}).Select("settings").Where("protocol = ?", "vless").Find(&inbounds).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return "[]", err
	}
	seen := make(map[string]struct{})
	rawTags := make([]string, 0)
	for _, ib := range inbounds {
		for _, c := range extractInboundSettingMaps(ib.Settings) {
			rev, ok := c["reverse"].(map[string]interface{})
			if !ok {
				continue
			}
			tag, ok := rev["tag"].(string)
			if !ok || tag == "" {
				continue
			}
			if _, exists := seen[tag]; !exists {
				seen[tag] = struct{}{}
				rawTags = append(rawTags, tag)
			}
		}
	}
	result, _ := json.Marshal(rawTags)
	return string(result), nil
}

func (s *InboundService) GetClients(inbound *model.Inbound) ([]model.Client, error) {
	settings := map[string]interface{}{}
	json.Unmarshal([]byte(inbound.Settings), &settings)
	if settings == nil {
		return nil, fmt.Errorf("setting is null")
	}

	if rawClients, ok := settings["clients"]; ok && rawClients != nil {
		var clients []model.Client
		clientsBytes, _ := json.Marshal(rawClients)
		json.Unmarshal(clientsBytes, &clients)
		if len(clients) > 0 || inbound.Protocol != model.WireGuard {
			return clients, nil
		}
	}

	if inbound.Protocol == model.WireGuard {
		if rawPeers, ok := settings["peers"]; ok && rawPeers != nil {
			var clients []model.Client
			peersBytes, _ := json.Marshal(rawPeers)
			json.Unmarshal(peersBytes, &clients)
			return clients, nil
		}
	}

	if rawUsers, ok := settings["users"]; ok && rawUsers != nil {
		var clients []model.Client
		usersBytes, _ := json.Marshal(rawUsers)
		json.Unmarshal(usersBytes, &clients)
		return clients, nil
	}

	return nil, nil
}

func trafficDisabledEmails(db *gorm.DB, emails []string) (map[string]struct{}, error) {
	disabled := make(map[string]struct{})
	if len(emails) == 0 {
		return disabled, nil
	}
	var rows []xray.ClientTraffic
	if err := db.Model(&xray.ClientTraffic{}).Where("enable = ? AND email IN ?", false, emails).Find(&rows).Error; err != nil {
		return nil, err
	}
	for _, r := range rows {
		disabled[r.Email] = struct{}{}
	}
	return disabled, nil
}

func (s *InboundService) getAllEmails() ([]string, error) {
	db := database.GetDB()
	var inbounds []model.Inbound
	if err := db.Model(&model.Inbound{}).Select("settings").Find(&inbounds).Error; err != nil {
		return nil, err
	}
	seen := make(map[string]struct{})
	var emails []string
	for _, ib := range inbounds {
		for _, email := range extractInboundEmails(ib.Settings) {
			if _, exists := seen[email]; !exists {
				seen[email] = struct{}{}
				emails = append(emails, email)
			}
		}
	}
	return emails, nil
}

func (s *InboundService) contains(slice []string, str string) bool {
	lowerStr := strings.ToLower(str)
	for _, s := range slice {
		if strings.ToLower(s) == lowerStr {
			return true
		}
	}
	return false
}

func (s *InboundService) checkEmailsExistForClients(clients []model.Client) (string, error) {
	allEmails, err := s.getAllEmails()
	if err != nil {
		return "", err
	}
	var emails []string
	for _, client := range clients {
		if client.Email != "" {
			if s.contains(emails, client.Email) {
				return client.Email, nil
			}
			if s.contains(allEmails, client.Email) {
				return client.Email, nil
			}
			emails = append(emails, client.Email)
		}
	}
	return "", nil
}

func (s *InboundService) checkEmailExistForInbound(inbound *model.Inbound) (string, error) {
	clients, err := s.GetClients(inbound)
	if err != nil {
		return "", err
	}
	allEmails, err := s.getAllEmails()
	if err != nil {
		return "", err
	}
	var emails []string
	for _, client := range clients {
		if client.Email != "" {
			if s.contains(emails, client.Email) {
				return client.Email, nil
			}
			if s.contains(allEmails, client.Email) {
				return client.Email, nil
			}
			emails = append(emails, client.Email)
		}
	}
	return "", nil
}

func (s *InboundService) AddInbound(inbound *model.Inbound) (*model.Inbound, bool, error) {
	exist, err := s.checkPortExist(inbound, 0)
	if err != nil {
		return inbound, false, err
	}
	if exist {
		return inbound, false, common.NewError("Port already exists:", inbound.Port)
	}

	existEmail, err := s.checkEmailExistForInbound(inbound)
	if err != nil {
		return inbound, false, err
	}
	if existEmail != "" {
		return inbound, false, common.NewError("Duplicate email:", existEmail)
	}

	if err = xray.CheckShadowsocks2022Keys(string(inbound.Protocol), inbound.Settings); err != nil {
		return inbound, false, err
	}

	if inbound.Protocol == model.AmneziaWG || inbound.Protocol == "amneziawg" {
		if err = s.normalizeAmneziaWGSettings(inbound, ""); err != nil {
			return inbound, false, err
		}
	}
	if err = normalizeInboundStreamSettings(inbound); err != nil {
		return inbound, false, err
	}
	if err = checkInboundForCore(inbound); err != nil {
		return inbound, false, err
	}

	clients, err := s.GetClients(inbound)
	if err != nil {
		return inbound, false, err
	}

	// Secure client ID
	for i := range clients {
		client := &clients[i]
		if inbound.Protocol == "trojan" {
			if client.Password == "" {
				return inbound, false, common.NewError("empty client ID")
			}
		} else if inbound.Protocol == "shadowsocks" {
			if client.Email == "" || client.Password == "" {
				return inbound, false, common.NewError("empty client ID")
			}
		} else if inbound.Protocol == "hysteria" {
			if client.Auth == "" {
				return inbound, false, common.NewError("empty client ID")
			}
		} else if inbound.Protocol == "wireguard" {
			priv, pub, err := wireguard.EnsureWireguardKeypair(client.PrivateKey, client.PublicKey)
			if err == nil {
				client.PrivateKey = priv
				client.PublicKey = pub
			}
			if client.PublicKey == "" || client.Email == "" {
				return inbound, false, common.NewError("empty client ID")
			}
		} else if inbound.Protocol == model.AmneziaWG || inbound.Protocol == "amneziawg" {
			priv, pub, err := wireguard.EnsureWireguardKeypair(client.PrivateKey, client.PublicKey)
			if err == nil {
				client.PrivateKey = priv
				client.PublicKey = pub
			}
			if client.PublicKey == "" && client.ID != "" {
				client.PublicKey = client.ID
			}
			if client.ID == "" && client.PublicKey != "" {
				client.ID = client.PublicKey
			}
			if client.PublicKey == "" || client.Email == "" {
				return inbound, false, common.NewError("empty client ID")
			}
		} else if inbound.Protocol == model.MTProto || inbound.Protocol == "mtproto" {
			client.Secret = model.EnsureMtprotoSecret(client.Secret, "")
			client.ID = client.Secret
			client.Password = client.Secret
			if client.Email == "" {
				client.Email = random.Seq(8)
			}
		} else if inbound.Protocol == "masque" {
			if client.Password == "" && client.Pass == "" && client.ID == "" {
				return inbound, false, common.NewError("empty client ID")
			}
		} else {
			if client.ID == "" {
				return inbound, false, common.NewError("empty client ID")
			}
		}
	}

	if inbound.Protocol == "shadowsocks" && len(clients) == 0 {
		var sSettings map[string]interface{}
		if json.Unmarshal([]byte(inbound.Settings), &sSettings) == nil {
			if pwd, _ := sSettings["password"].(string); strings.TrimSpace(pwd) == "" {
				return inbound, false, common.NewError("empty password")
			}
		}
	}

	db := database.GetDB()
	// If sort is not explicitly set (0), append to the end for the user
	if inbound.Sort == 0 {
		var maxSort sql.NullInt64
		err := db.Model(model.Inbound{}).Where("user_id = ?", inbound.UserId).Select("MAX(COALESCE(sort, 0))").Scan(&maxSort).Error
		if err == nil {
			if maxSort.Valid {
				inbound.Sort = int(maxSort.Int64) + 1
			} else {
				inbound.Sort = 0
			}
		}
	}

	tx := db.Begin()
	defer func() {
		if err == nil {
			tx.Commit()
		} else {
			tx.Rollback()
		}
	}()

	if inbound.Protocol == model.AmneziaWG || inbound.Protocol == "amneziawg" {
		if err = s.checkAmneziaWGForwardedPorts(tx, inbound.Settings); err != nil {
			return inbound, false, err
		}
	}

	s.ensureUniqueInboundTag(db, inbound)
	err = tx.Save(inbound).Error
	if err == nil {
		if len(inbound.ClientStats) == 0 {
			for _, client := range clients {
				s.AddClientStat(tx, inbound.Id, &client)
			}
		}
	} else {
		return inbound, false, err
	}

	needRestart := false
	if inbound.Enable {
		if inbound.NodeId > 0 {
			MarkNodeDirty(inbound.NodeId)
			go func(nodeId int) {
				_ = SyncNode(nodeId, false)
			}(inbound.NodeId)
		} else if inbound.Protocol == model.MTProto || inbound.Protocol == "mtproto" {
			s.applyLocalMtproto(inbound.Id)
		} else if inbound.Protocol == model.AmneziaWG || inbound.Protocol == "amneziawg" {
			s.applyLocalAmneziaWG(inbound.Id)
		} else if p != nil && p.IsRunning() {
			s.xrayApi.Init(p.GetAPIPort())
			inboundJson, err1 := json.MarshalIndent(inbound.GenXrayInboundConfig(), "", "  ")
			if err1 != nil {
				logger.Debug("Unable to marshal inbound config:", err1)
			}

			err1 = s.xrayApi.AddInbound(inboundJson)
			if err1 == nil {
				logger.Debug("New inbound added by api:", inbound.Tag)
			} else {
				logger.Debug("Unable to add inbound by api:", err1)
				needRestart = true
			}
			s.xrayApi.Close()
		} else {
			needRestart = true
		}
	}

	return inbound, needRestart, err
}

func (s *InboundService) AddClient(inboundId int, client *model.Client) (bool, error) {
	inbound, err := s.GetInbound(inboundId)
	if err != nil {
		return false, err
	}
	if !inbound.CanAddClient() {
		return false, fmt.Errorf("inbound %s (protocol: %s) does not support adding clients", inbound.Tag, inbound.Protocol)
	}
	clients, err := s.GetClients(inbound)
	if err != nil {
		return false, err
	}

	switch inbound.Protocol {
	case model.WireGuard:
		if client.PrivateKey == "" || client.PublicKey == "" || len(client.AllowedIPs) == 0 {
			newClients := []model.Client{*client}
			if err := defaultWireguardClients(inbound.Settings, clients, newClients, nil, nil); err == nil {
				*client = newClients[0]
			}
		}
		if client.ID == "" {
			client.ID = client.PublicKey
		}
	case model.AmneziaWG:
		if client.PrivateKey == "" || client.PublicKey == "" || len(client.AllowedIPs) == 0 {
			newClients := []model.Client{*client}
			if err := defaultAmneziaWGClients(inbound.Settings, clients, newClients, nil, nil); err == nil {
				*client = newClients[0]
			}
		}
		if client.ID == "" {
			client.ID = client.PublicKey
		}
	case model.MTProto:
		if client.Secret == "" {
			client.Secret = model.EnsureMtprotoSecret("", "")
		}
		client.Password = client.Secret
		client.ID = client.Secret
	}

	clients = append(clients, *client)
	settings := make(map[string]interface{})
	err = json.Unmarshal([]byte(inbound.Settings), &settings)
	if err != nil {
		return false, err
	}
	settings["clients"] = clients
	delete(settings, "peers")
	newSettings, err := json.Marshal(settings)
	if err != nil {
		return false, err
	}
	inbound.Settings = string(newSettings)
	_, needRestart, err := s.UpdateInbound(inbound)
	return needRestart, err
}

func (s *InboundService) DelInbound(id int) (bool, error) {
	db := database.GetDB()

	inbound, err := s.GetInbound(id)
	if err != nil {
		return false, err
	}

	// Flush any in-flight traffic from local Xray before deletion so db is up to date
	if inbound.NodeId == 0 && p != nil && p.IsRunning() {
		var xrayApi xray.XrayAPI
		if err := xrayApi.Init(p.GetAPIPort()); err == nil {
			if traffics, clientTraffics, err := xrayApi.GetTraffic(true); err == nil {
				_, _ = s.AddTraffic(traffics, clientTraffics)
			}
			xrayApi.Close()
		}
	}

	clients, err := s.GetClients(inbound)
	if err != nil {
		return false, err
	}

	needRestart := false
	if inbound.Enable {
		if inbound.NodeId > 0 {
			MarkNodeDirty(inbound.NodeId)
			go func(nodeId int) {
				_ = SyncNode(nodeId, false)
			}(inbound.NodeId)
		} else if inbound.Protocol == model.MTProto || inbound.Protocol == "mtproto" {
			mtproto.GetManager().Remove(id)
		} else if inbound.Protocol == model.AmneziaWG || inbound.Protocol == "amneziawg" {
			amneziawgnet.GetManager().Remove(id)
		} else if p != nil && p.IsRunning() {
			s.xrayApi.Init(p.GetAPIPort())
			err1 := s.xrayApi.DelInbound(inbound.Tag)
			if err1 == nil {
				logger.Debug("Inbound deleted by api:", inbound.Tag)
			} else {
				logger.Debug("Unable to delete inbound by api:", err1)
				needRestart = true
			}
			s.xrayApi.Close()
		} else {
			needRestart = true
		}
	}

	// Fetch all client traffic rows of this inbound before deleting
	var inboundClientTraffics []xray.ClientTraffic
	_ = db.Where("inbound_id = ?", id).Find(&inboundClientTraffics).Error

	// Preserve / sync client traffics to remaining inbounds where clients exist
	s.preserveClientTrafficsOnInboundDelete(db, id, inboundClientTraffics, clients)

	// Delete client traffics of this inbound
	err = db.Where("inbound_id = ?", id).Delete(xray.ClientTraffic{}).Error
	if err != nil {
		return false, err
	}

	for _, client := range clients {
		err := s.DelClientIPs(db, client.Email)
		if err != nil {
			return false, err
		}
		s.removeNodeClientForInbound(db, client.Email, id)
	}

	// Remove all remaining NodeClientLink rows associated with this inbound
	db.Where("inbound_id = ?", id).Delete(&model.NodeClientLink{})

	return needRestart, db.Delete(model.Inbound{}, id).Error
}

func (s *InboundService) GetInbound(id int) (*model.Inbound, error) {
	db := database.GetDB()
	inbound := &model.Inbound{}
	err := db.Model(model.Inbound{}).Preload("ClientStats").First(inbound, id).Error
	if err != nil {
		return nil, err
	}
	return inbound, nil
}

func (s *InboundService) UpdateInbound(inbound *model.Inbound) (*model.Inbound, bool, error) {
	exist, err := s.checkPortExist(inbound, inbound.Id)
	if err != nil {
		return inbound, false, err
	}
	if exist {
		return inbound, false, common.NewError("Port already exists:", inbound.Port)
	}

	if err = xray.CheckShadowsocks2022Keys(string(inbound.Protocol), inbound.Settings); err != nil {
		return inbound, false, err
	}

	oldInbound, err := s.GetInbound(inbound.Id)
	if err != nil {
		return inbound, false, err
	}

	if inbound.Protocol == model.AmneziaWG || inbound.Protocol == "amneziawg" {
		if err = s.normalizeAmneziaWGSettings(inbound, oldInbound.Settings); err != nil {
			return inbound, false, err
		}
	}
	if err = normalizeInboundStreamSettings(inbound); err != nil {
		return inbound, false, err
	}
	if err = checkInboundForCore(inbound); err != nil {
		return inbound, false, err
	}

	tag := oldInbound.Tag
	oldNodeId := oldInbound.NodeId

	db := database.GetDB()
	tx := db.Begin()

	defer func() {
		if err != nil {
			tx.Rollback()
		} else {
			tx.Commit()
		}
	}()

	if inbound.Protocol == model.AmneziaWG || inbound.Protocol == "amneziawg" {
		if err = s.checkAmneziaWGForwardedPorts(tx, inbound.Settings); err != nil {
			return inbound, false, err
		}
	}

	err = s.updateClientTraffics(tx, oldInbound, inbound)
	if err != nil {
		return inbound, false, err
	}

	oldInbound.Up = inbound.Up
	oldInbound.Down = inbound.Down
	oldInbound.Total = inbound.Total
	oldInbound.Remark = inbound.Remark
	oldInbound.Enable = inbound.Enable
	oldInbound.ExpiryTime = inbound.ExpiryTime
	oldInbound.Listen = inbound.Listen
	oldInbound.Port = inbound.Port
	oldInbound.ExtraPorts = inbound.ExtraPorts
	oldInbound.Protocol = inbound.Protocol
	oldInbound.Settings = inbound.Settings
	oldInbound.StreamSettings = inbound.StreamSettings
	oldInbound.Sniffing = inbound.Sniffing
	oldInbound.NodeId = inbound.NodeId
	if inbound.Listen == "" || inbound.Listen == "0.0.0.0" || inbound.Listen == "::" || inbound.Listen == "::0" {
		oldInbound.Tag = fmt.Sprintf("inbound-%v", inbound.Port)
	} else {
		oldInbound.Tag = fmt.Sprintf("inbound-%v:%v", inbound.Listen, inbound.Port)
	}
	if oldInbound.NodeId > 0 {
		oldInbound.Tag = fmt.Sprintf("inbound-n%d-%s", oldInbound.NodeId, strings.TrimPrefix(oldInbound.Tag, "inbound-"))
	}
	s.ensureUniqueInboundTag(db, oldInbound)

	needRestart := false
	if oldNodeId != oldInbound.NodeId {
		// Inbound moved between local panel and/or remote nodes
		if oldNodeId == 0 {
			if oldInbound.Protocol == model.MTProto || oldInbound.Protocol == "mtproto" {
				mtproto.GetManager().Remove(oldInbound.Id)
			} else if oldInbound.Protocol == model.AmneziaWG || oldInbound.Protocol == "amneziawg" {
				amneziawgnet.GetManager().Remove(oldInbound.Id)
			} else if p != nil && p.IsRunning() {
				s.xrayApi.Init(p.GetAPIPort())
				_ = s.xrayApi.DelInbound(tag)
				s.xrayApi.Close()
			} else {
				needRestart = true
			}
		} else {
			MarkNodeDirty(oldNodeId)
		}
		if oldInbound.NodeId == 0 && inbound.Enable {
			needRestart = true
		} else if oldInbound.NodeId > 0 {
			MarkNodeDirty(oldInbound.NodeId)
		}
	} else if oldInbound.NodeId > 0 {
		MarkNodeDirty(oldInbound.NodeId)
	} else if oldInbound.Protocol == model.MTProto || oldInbound.Protocol == "mtproto" {
		if inbound.Enable {
			s.applyLocalMtproto(oldInbound.Id)
		} else {
			mtproto.GetManager().Remove(oldInbound.Id)
		}
	} else if oldInbound.Protocol == model.AmneziaWG || oldInbound.Protocol == "amneziawg" {
		if inbound.Enable {
			s.applyLocalAmneziaWG(oldInbound.Id)
		} else {
			amneziawgnet.GetManager().Remove(oldInbound.Id)
		}
	} else if p != nil && p.IsRunning() {
		s.xrayApi.Init(p.GetAPIPort())
		if s.xrayApi.DelInbound(tag) == nil {
			logger.Debug("Old inbound deleted by api:", tag)
		}
		if inbound.Enable {
			inboundJson, err2 := json.MarshalIndent(oldInbound.GenXrayInboundConfig(), "", "  ")
			if err2 != nil {
				logger.Debug("Unable to marshal updated inbound config:", err2)
				needRestart = true
			} else {
				err2 = s.xrayApi.AddInbound(inboundJson)
				if err2 == nil {
					logger.Debug("Updated inbound added by api:", oldInbound.Tag)
				} else {
					logger.Debug("Unable to update inbound by api:", err2)
					needRestart = true
				}
			}
		}
		s.xrayApi.Close()
	} else {
		needRestart = true
	}

	err = tx.Save(oldInbound).Error
	if err == nil {
		if oldInbound.NodeId == 0 && inbound.Enable {
			if oldInbound.Protocol == model.MTProto || oldInbound.Protocol == "mtproto" {
				s.applyLocalMtproto(oldInbound.Id)
			} else if oldInbound.Protocol == model.AmneziaWG || oldInbound.Protocol == "amneziawg" {
				s.applyLocalAmneziaWG(oldInbound.Id)
			}
		}
		if oldNodeId != oldInbound.NodeId && oldNodeId > 0 {
			go func(id int) { _ = SyncNode(id, false) }(oldNodeId)
		}
		if oldInbound.NodeId > 0 {
			go func(id int) { _ = SyncNode(id, false) }(oldInbound.NodeId)
		}
	}
	return oldInbound, needRestart, err
}

func (s *InboundService) updateClientTraffics(tx *gorm.DB, oldInbound *model.Inbound, newInbound *model.Inbound) error {
	oldClients, err := s.GetClients(oldInbound)
	if err != nil {
		return err
	}
	newClients, err := s.GetClients(newInbound)
	if err != nil {
		return err
	}

	var emailExists bool

	for _, oldClient := range oldClients {
		oldEmail := strings.TrimSpace(oldClient.Email)
		if oldEmail == "" {
			continue
		}
		emailExists = false
		for _, newClient := range newClients {
			if oldEmail == strings.TrimSpace(newClient.Email) {
				emailExists = true
				break
			}
		}
		if !emailExists {
			err = s.DelClientStat(tx, oldEmail, oldInbound.Id)
			if err != nil {
				return err
			}
			_ = s.DelClientIPs(tx, oldEmail)
			s.removeNodeClientForInbound(tx, oldEmail, oldInbound.Id)
		}
	}

	processedEmails := make(map[string]struct{})
	for _, newClient := range newClients {
		email := strings.TrimSpace(newClient.Email)
		if email == "" {
			continue
		}
		if _, alreadyProcessed := processedEmails[email]; alreadyProcessed {
			continue
		}
		processedEmails[email] = struct{}{}

		emailExists = false
		for _, oldClient := range oldClients {
			if email == strings.TrimSpace(oldClient.Email) {
				emailExists = true
				break
			}
		}
		if !emailExists {
			err = s.AddClientStat(tx, oldInbound.Id, &newClient)
			if err != nil {
				return err
			}
			_ = s.ensureNodeClientLinked(tx, &newClient, oldInbound.Id)
		} else {
			_ = s.UpdateClientStat(tx, email, &newClient)
		}
	}
	return nil
}

func (s *InboundService) AddInboundClient(data *model.Inbound) (bool, error) {
	clients, err := s.GetClients(data)
	if err != nil {
		return false, err
	}

	var settings map[string]interface{}
	err = json.Unmarshal([]byte(data.Settings), &settings)
	if err != nil {
		return false, err
	}

	var interfaceClients []interface{}
	if raw, ok := settings["clients"].([]interface{}); ok && len(raw) > 0 {
		interfaceClients = raw
	} else if rawPeers, ok := settings["peers"].([]interface{}); ok {
		interfaceClients = rawPeers
	}

	existEmail, err := s.checkEmailsExistForClients(clients)
	if err != nil {
		return false, err
	}
	if existEmail != "" {
		return false, common.NewError("Duplicate email:", existEmail)
	}

	oldInbound, err := s.GetInbound(data.Id)
	if err != nil {
		return false, err
	}
	if !oldInbound.CanAddClient() {
		return false, fmt.Errorf("inbound %s (protocol: %s) does not support adding clients", oldInbound.Tag, oldInbound.Protocol)
	}

	// Secure client ID
	for i := range clients {
		client := &clients[i]
		if oldInbound.Protocol == "trojan" {
			if client.Password == "" {
				return false, common.NewError("empty client ID")
			}
		} else if oldInbound.Protocol == "shadowsocks" {
			if client.Email == "" || client.Password == "" {
				return false, common.NewError("empty client ID")
			}
		} else if oldInbound.Protocol == "hysteria" {
			if client.Auth == "" {
				return false, common.NewError("empty client ID")
			}
		} else if oldInbound.Protocol == "wireguard" {
			existingClients, _ := s.GetClients(oldInbound)
			if err := defaultWireguardClients(oldInbound.Settings, existingClients, clients, interfaceClients, nil); err != nil {
				return false, err
			}
			for i := range clients {
				if clients[i].ID == "" {
					clients[i].ID = clients[i].PublicKey
				}
			}
		} else if oldInbound.Protocol == model.AmneziaWG || oldInbound.Protocol == "amneziawg" {
			priv, pub, err := wireguard.EnsureWireguardKeypair(client.PrivateKey, client.PublicKey)
			if err == nil {
				client.PrivateKey = priv
				client.PublicKey = pub
			}
			if client.PublicKey == "" && client.ID != "" {
				client.PublicKey = client.ID
			}
			if client.ID == "" && client.PublicKey != "" {
				client.ID = client.PublicKey
			}
			if client.PublicKey == "" || client.Email == "" {
				return false, common.NewError("empty client ID")
			}
		} else if oldInbound.Protocol == model.MTProto || oldInbound.Protocol == "mtproto" {
			client.Secret = model.EnsureMtprotoSecret(client.Secret, "")
			client.ID = client.Secret
			client.Password = client.Secret
			if client.Email == "" {
				client.Email = random.Seq(8)
			}
		} else if oldInbound.Protocol == "masque" {
			if client.Password == "" && client.Pass == "" && client.ID == "" {
				return false, common.NewError("empty client ID")
			}
		} else {
			if client.ID == "" {
				return false, common.NewError("empty client ID")
			}
		}
	}

	var oldSettings map[string]interface{}
	err = json.Unmarshal([]byte(oldInbound.Settings), &oldSettings)
	if err != nil {
		return false, err
	}

	var oldClients []interface{}
	if raw, ok := oldSettings["clients"].([]interface{}); ok && len(raw) > 0 {
		oldClients = raw
	} else if rawPeers, ok := oldSettings["peers"].([]interface{}); ok {
		oldClients = rawPeers
	}
	oldClients = append(oldClients, interfaceClients...)

	oldSettings["clients"] = oldClients
	if oldInbound.Protocol == "wireguard" {
		oldSettings["peers"] = oldClients
	} else {
		delete(oldSettings, "peers")
	}

	newSettings, err := json.MarshalIndent(oldSettings, "", "  ")
	if err != nil {
		return false, err
	}

	oldInbound.Settings = string(newSettings)
	if err = xray.CheckShadowsocks2022Keys(string(oldInbound.Protocol), oldInbound.Settings); err != nil {
		return false, err
	}

	db := database.GetDB()
	tx := db.Begin()
	committed := false

	defer func() {
		if !committed {
			tx.Rollback()
		}
	}()

	hs := NewHotSyncSession()
	for _, client := range clients {
		if len(client.Email) > 0 {
			s.AddClientStat(tx, data.Id, &client)
			if client.Enable {
				userMap, ok := BuildClientUserMap(oldInbound, &client)
				if !ok {
					if oldInbound.NodeId > 0 {
						hs.MarkNodeDirty(oldInbound.NodeId)
					} else {
						hs.MarkLocalRestart()
					}
				} else {
					hs.AddRawUser(oldInbound, userMap, client.Email)
				}
			}
		} else if !isNonXraySidecarProtocol(oldInbound.Protocol) {
			if oldInbound.NodeId > 0 {
				hs.MarkNodeDirty(oldInbound.NodeId)
			} else {
				hs.MarkLocalRestart()
			}
		}
	}

	// Ensure every client added here is also present in node_clients + node_client_links
	// so that GetXrayConfig (which builds the Xray user list from node_clients) picks them up.
	for i := range clients {
		if err2 := s.ensureNodeClientLinked(tx, &clients[i], data.Id); err2 != nil {
			logger.Warningf("AddInboundClient: failed to upsert NodeClient for %s: %v", clients[i].Email, err2)
		}
	}

	saveErr := tx.Save(oldInbound).Error
	if saveErr != nil {
		return false, saveErr
	}
	if err = tx.Commit().Error; err != nil {
		return false, err
	}
	committed = true

	needRestart := hs.Flush()
	if oldInbound.Protocol == model.MTProto || oldInbound.Protocol == "mtproto" {
		s.applyLocalMtproto(data.Id)
	} else if oldInbound.Protocol == model.AmneziaWG || oldInbound.Protocol == "amneziawg" {
		s.applyLocalAmneziaWG(data.Id)
	}
	return needRestart, nil
}


// ensureNodeClientLinked creates or finds a NodeClient for the given client and
// ensures a NodeClientLink exists for the given inbound. This keeps the node_clients
// table in sync with clients added through the legacy /addClient API endpoint,
// so GetXrayConfig (which now reads exclusively from node_clients) sees them.
func (s *InboundService) ensureNodeClientLinked(tx *gorm.DB, client *model.Client, inboundId int) error {
	if client.Email == "" {
		return nil
	}

	secret := client.Secret
	if secret != "" || client.Password != "" {
		if model.IsValidMtprotoSecret(secret) {
			secret = strings.TrimSpace(secret)
		} else if model.IsValidMtprotoSecret(client.Password) {
			secret = strings.TrimSpace(client.Password)
		} else if strings.HasPrefix(secret, "ee") || strings.HasPrefix(client.Password, "ee") {
			secret = model.EnsureMtprotoSecret(secret, "")
		}
	}
	psk := client.PreSharedKey
	if psk == "" {
		psk = client.Psk
	}
	uuidVal := client.ID
	if uuidVal == "" && client.PublicKey != "" {
		uuidVal = client.PublicKey
	}

	privKey := client.PrivateKey
	pubKey := client.PublicKey
	if wireguard.IsValidWireguardKey(privKey) || wireguard.IsValidWireguardKey(pubKey) {
		priv, pub, err := wireguard.EnsureWireguardKeypair(privKey, pubKey)
		if err == nil {
			privKey = priv
			pubKey = pub
		}
	}

	var nc model.NodeClient
	err := tx.Where("LOWER(email) = LOWER(?)", client.Email).First(&nc).Error
	if err == gorm.ErrRecordNotFound {
		// No NodeClient yet — create one from the client data.
		nc = model.NodeClient{
			Email:          client.Email,
			SubID:          client.SubID,
			UUID:           uuidVal,
			Password:       client.Password,
			PublicKey:      pubKey,
			PrivateKey:     privKey,
			Auth:           client.Auth,
			Secret:         secret,
			AdTag:          client.AdTag,
			PreSharedKey:   psk,
			ForwardedPorts: client.ForwardedPorts,
			Security:       client.Security,
			Flow:           client.Flow,
			TotalGB:        client.TotalGB,
			ExpiryTime:     client.ExpiryTime,
			LimitIP:        client.LimitIP,
			TgID:           client.TgID,
			Enable:         client.Enable,
			Reset:          client.Reset,
			Comment:        client.Comment,
		}
		if err2 := tx.Create(&nc).Error; err2 != nil {
			return fmt.Errorf("creating NodeClient: %w", err2)
		}
	} else if err != nil {
		return fmt.Errorf("querying NodeClient: %w", err)
	} else {
		updated := false
		if nc.Secret == "" && secret != "" {
			nc.Secret = secret
			updated = true
		}
		if client.AdTag != "" && nc.AdTag != client.AdTag {
			nc.AdTag = client.AdTag
			updated = true
		}
		if nc.PreSharedKey == "" && psk != "" {
			nc.PreSharedKey = psk
			updated = true
		}
		if nc.ForwardedPorts == "" && client.ForwardedPorts != "" {
			nc.ForwardedPorts = client.ForwardedPorts
			updated = true
		}
		if nc.UUID == "" && uuidVal != "" {
			nc.UUID = uuidVal
			updated = true
		}
		if pubKey != "" && wireguard.IsValidWireguardKey(pubKey) && (nc.PublicKey == "" || !wireguard.IsValidWireguardKey(nc.PublicKey)) {
			nc.PublicKey = pubKey
			updated = true
		}
		if privKey != "" && wireguard.IsValidWireguardKey(privKey) && (nc.PrivateKey == "" || !wireguard.IsValidWireguardKey(nc.PrivateKey)) {
			nc.PrivateKey = privKey
			updated = true
		}
		if updated {
			_ = tx.Save(&nc).Error
		}
	}

	// Ensure a link between this NodeClient and the inbound exists.
	var linkCount int64
	tx.Model(&model.NodeClientLink{}).
		Where("node_client_id = ? AND inbound_id = ?", nc.Id, inboundId).
		Count(&linkCount)
	if linkCount == 0 {
		link := model.NodeClientLink{
			NodeClientId: nc.Id,
			InboundId:    inboundId,
			Flow:         client.Flow,
		}
		if err2 := tx.Create(&link).Error; err2 != nil {
			return fmt.Errorf("creating NodeClientLink: %w", err2)
		}
	}

	// Associate the client_traffics row (if any) with this NodeClient.
	tx.Model(&xray.ClientTraffic{}).
		Where("email = ? AND inbound_id = ? AND (node_client_id IS NULL OR node_client_id = 0)", client.Email, inboundId).
		Update("node_client_id", nc.Id)

	return nil
}

func (s *InboundService) isEmailInOtherInbounds(db *gorm.DB, email string, excludeInboundId int) (bool, error) {
	if email == "" {
		return false, nil
	}
	var inbounds []model.Inbound
	if err := db.Model(&model.Inbound{}).Select("id, settings").Where("id != ?", excludeInboundId).Find(&inbounds).Error; err != nil {
		return false, err
	}
	for _, ib := range inbounds {
		for _, candidate := range extractInboundEmails(ib.Settings) {
			if strings.EqualFold(candidate, email) {
				return true, nil
			}
		}
	}
	return false, nil
}

func (s *InboundService) preserveClientTrafficsOnInboundDelete(db *gorm.DB, inboundId int, deletedTraffics []xray.ClientTraffic, clients []model.Client) {
	if len(deletedTraffics) == 0 {
		return
	}

	emailToSubId := make(map[string]string)
	for _, c := range clients {
		if c.Email != "" && c.SubID != "" {
			emailToSubId[strings.ToLower(c.Email)] = c.SubID
		}
	}

	for _, dt := range deletedTraffics {
		if dt.Email == "" || (dt.Up == 0 && dt.Down == 0) {
			continue
		}

		lowerEmail := strings.ToLower(dt.Email)

		// 1. Sync to other rows by node_client_id if linked
		var ncId int
		if dt.NodeClientId != nil && *dt.NodeClientId > 0 {
			ncId = *dt.NodeClientId
		} else {
			var nc model.NodeClient
			if err := db.Where("LOWER(email) = ?", lowerEmail).First(&nc).Error; err == nil {
				ncId = nc.Id
			}
		}

		if ncId > 0 {
			var otherNcRows []xray.ClientTraffic
			if err := db.Where("(node_client_id = ? OR LOWER(email) = ?) AND inbound_id != ?", ncId, lowerEmail, inboundId).Find(&otherNcRows).Error; err == nil {
				for _, other := range otherNcRows {
					updates := make(map[string]interface{})
					if dt.Up > other.Up {
						updates["up"] = dt.Up
					}
					if dt.Down > other.Down {
						updates["down"] = dt.Down
					}
					if dt.ExpiryTime > other.ExpiryTime {
						updates["expiry_time"] = dt.ExpiryTime
					}
					if len(updates) > 0 {
						_ = db.Model(&xray.ClientTraffic{}).Where("id = ?", other.Id).Updates(updates).Error
					}
				}
			}

			// Also ensure that if the NodeClient is linked to other inbounds, any missing ClientTraffic row is created with preserved traffic
			var otherLinks []model.NodeClientLink
			if err := db.Where("node_client_id = ? AND inbound_id != ?", ncId, inboundId).Find(&otherLinks).Error; err == nil {
				for _, link := range otherLinks {
					var count int64
					db.Model(&xray.ClientTraffic{}).Where("LOWER(email) = ? AND inbound_id = ?", lowerEmail, link.InboundId).Count(&count)
					if count == 0 {
						var nc model.NodeClient
						if err := db.First(&nc, ncId).Error; err == nil {
							newRow := xray.ClientTraffic{
								InboundId:    link.InboundId,
								Email:        nc.Email,
								Enable:       true,
								Up:           dt.Up,
								Down:         dt.Down,
								Total:        nc.TotalGB,
								ExpiryTime:   dt.ExpiryTime,
								Reset:        nc.Reset,
								NodeClientId: &ncId,
							}
							_ = db.Create(&newRow).Error
						}
					}
				}
			}
		}

		// 2. Sync to any other rows with the same email across other inbounds
		var otherEmailRows []xray.ClientTraffic
		if err := db.Where("LOWER(email) = ? AND inbound_id != ?", lowerEmail, inboundId).Find(&otherEmailRows).Error; err == nil {
			for _, other := range otherEmailRows {
				updates := make(map[string]interface{})
				if dt.Up > other.Up {
					updates["up"] = dt.Up
				}
				if dt.Down > other.Down {
					updates["down"] = dt.Down
				}
				if dt.ExpiryTime > other.ExpiryTime {
					updates["expiry_time"] = dt.ExpiryTime
				}
				if len(updates) > 0 {
					_ = db.Model(&xray.ClientTraffic{}).Where("id = ?", other.Id).Updates(updates).Error
				}
			}
		}

		// 3. Sync to any other clients sharing the same SubID across other inbounds
		if subId, ok := emailToSubId[lowerEmail]; ok && subId != "" {
			allInbounds, err := s.GetAllInbounds()
			if err == nil {
				for _, ib := range allInbounds {
					if ib.Id == inboundId {
						continue
					}
					ibClients, err := s.GetClients(ib)
					if err != nil {
						continue
					}
					for _, ibc := range ibClients {
						if ibc.SubID == subId && ibc.Email != "" && !strings.EqualFold(ibc.Email, dt.Email) {
							var subRows []xray.ClientTraffic
							if err := db.Where("LOWER(email) = ? AND inbound_id = ?", strings.ToLower(ibc.Email), ib.Id).Find(&subRows).Error; err == nil {
								for _, other := range subRows {
									updates := make(map[string]interface{})
									if dt.Up > other.Up {
										updates["up"] = dt.Up
									}
									if dt.Down > other.Down {
										updates["down"] = dt.Down
									}
									if dt.ExpiryTime > other.ExpiryTime {
										updates["expiry_time"] = dt.ExpiryTime
									}
									if len(updates) > 0 {
										_ = db.Model(&xray.ClientTraffic{}).Where("id = ?", other.Id).Updates(updates).Error
									}
								}
							}
						}
					}
				}
			}
		}
	}
}

// removeNodeClientForInbound is the delete-side counterpart of ensureNodeClientLinked.
// It removes the NodeClientLink between the given email and inbound.
// If the NodeClient has no remaining links and does not exist in any other inbound it is fully deleted.
func (s *InboundService) removeNodeClientForInbound(db *gorm.DB, email string, inboundId int) {
	if email == "" {
		return
	}

	var nc model.NodeClient
	if err := db.Where("LOWER(email) = LOWER(?)", email).First(&nc).Error; err != nil {
		// Not in node_clients at all — nothing to do.
		return
	}

	// Check if this NodeClient is actually linked to this inbound
	var linkToThisInbound int64
	db.Model(&model.NodeClientLink{}).Where("node_client_id = ? AND inbound_id = ?", nc.Id, inboundId).Count(&linkToThisInbound)
	if linkToThisInbound == 0 {
		return
	}

	// Count remaining links to other inbounds
	var otherLinksCount int64
	db.Model(&model.NodeClientLink{}).Where("node_client_id = ? AND inbound_id != ?", nc.Id, inboundId).Count(&otherLinksCount)

	if otherLinksCount > 0 {
		// Still linked to other inbounds — only remove this specific link.
		if _, err := s.nodeClientService.RemoveLink(nc.Id, inboundId); err != nil {
			logger.Warningf("removeNodeClientForInbound: failed to remove link for NodeClient %d, inbound %d: %v", nc.Id, inboundId, err)
		}
		return
	}

	// Check if this email exists in any other inbound settings JSON
	otherInboundsExist, _ := s.isEmailInOtherInbounds(db, email, inboundId)
	if otherInboundsExist {
		// Still present in other inbounds — only remove this specific link
		if _, err := s.nodeClientService.RemoveLink(nc.Id, inboundId); err != nil {
			logger.Warningf("removeNodeClientForInbound: failed to remove link for NodeClient %d, inbound %d: %v", nc.Id, inboundId, err)
		}
		return
	}

	// Only this inbound linked and not in any other inbound — delete the NodeClient
	if _, err := s.nodeClientService.Delete(nc.Id); err != nil {
		logger.Warningf("removeNodeClientForInbound: failed to delete NodeClient %d: %v", nc.Id, err)
	}
}

// syncNodeClientOnUpdate keeps the node_clients table, linked client_traffics rows,
// and other linked inbounds' settings in sync when a client is updated via UpdateInboundClient.
func (s *InboundService) syncNodeClientOnUpdate(tx *gorm.DB, oldEmail string, client *model.Client, currentInboundId int, sessions ...*HotSyncSession) error {
	lookupEmail := oldEmail
	if lookupEmail == "" {
		lookupEmail = client.Email
	}
	if lookupEmail == "" {
		return nil
	}

	var nc model.NodeClient
	err := tx.Where("LOWER(email) = LOWER(?)", lookupEmail).First(&nc).Error
	if err == gorm.ErrRecordNotFound {
		if client.Email != "" && !strings.EqualFold(client.Email, lookupEmail) {
			err = tx.Where("LOWER(email) = LOWER(?)", client.Email).First(&nc).Error
		}
		if err == gorm.ErrRecordNotFound && client.ID != "" {
			err = tx.Where("uuid = ?", client.ID).First(&nc).Error
		}
		if err == gorm.ErrRecordNotFound && client.Password != "" {
			err = tx.Where("password = ?", client.Password).First(&nc).Error
		}
	}

	if err == gorm.ErrRecordNotFound {
		return s.ensureNodeClientLinked(tx, client, currentInboundId)
	} else if err != nil {
		return fmt.Errorf("querying NodeClient: %w", err)
	}

	ncUpdates := map[string]interface{}{
		"total_gb":    client.TotalGB,
		"expiry_time": client.ExpiryTime,
		"enable":      client.Enable,
		"reset":       client.Reset,
	}
	if client.Email != "" {
		ncUpdates["email"] = client.Email
	}
	if client.SubID != "" {
		ncUpdates["sub_id"] = client.SubID
	}
	if client.LimitIP >= 0 {
		ncUpdates["limit_ip"] = client.LimitIP
	}
	if client.TgID != 0 {
		ncUpdates["tg_id"] = client.TgID
	}
	if client.Comment != "" {
		ncUpdates["comment"] = client.Comment
	}
	if client.Flow != "" {
		ncUpdates["flow"] = client.Flow
	}
	if client.Security != "" {
		ncUpdates["security"] = client.Security
	}
	if client.ID != "" {
		ncUpdates["uuid"] = client.ID
	}
	var inboundProtocol model.Protocol
	if currentInboundId > 0 {
		var ib model.Inbound
		if tx.Select("protocol").First(&ib, currentInboundId).Error == nil {
			inboundProtocol = ib.Protocol
		}
	}
	if inboundProtocol == model.Shadowsocks {
		if client.Password != "" {
			ncUpdates["ss_password"] = client.Password
		}
		if client.SSPassword != "" {
			ncUpdates["ss_password"] = client.SSPassword
		}
	} else if inboundProtocol == model.Masque {
		mPass := client.MasquePass
		if mPass == "" {
			mPass = client.Pass
		}
		if mPass == "" {
			mPass = client.Password
		}
		if mPass != "" {
			ncUpdates["masque_pass"] = mPass
		}
	} else if inboundProtocol == model.Trojan {
		if client.Password != "" {
			ncUpdates["password"] = client.Password
		}
	} else if inboundProtocol == model.MTProto || inboundProtocol == "mtproto" {
		if client.Secret != "" && model.IsValidMtprotoSecret(client.Secret) {
			ncUpdates["secret"] = client.Secret
		}
	} else {
		if client.Password != "" {
			ncUpdates["password"] = client.Password
		}
		if client.SSPassword != "" {
			ncUpdates["ss_password"] = client.SSPassword
		}
		if client.MasquePass != "" {
			ncUpdates["masque_pass"] = client.MasquePass
		}
	}
	if client.Auth != "" {
		ncUpdates["auth"] = client.Auth
	}
	if client.Secret != "" {
		ncUpdates["secret"] = client.Secret
	}
	if client.AdTag != "" {
		ncUpdates["ad_tag"] = client.AdTag
	}
	if client.PublicKey != "" && wireguard.IsValidWireguardKey(client.PublicKey) {
		ncUpdates["public_key"] = client.PublicKey
	}
	if client.PrivateKey != "" && wireguard.IsValidWireguardKey(client.PrivateKey) {
		ncUpdates["private_key"] = client.PrivateKey
	}
	if client.PreSharedKey != "" {
		ncUpdates["pre_shared_key"] = client.PreSharedKey
	} else if client.Psk != "" {
		ncUpdates["pre_shared_key"] = client.Psk
	}
	if client.ForwardedPorts != "" {
		ncUpdates["forwarded_ports"] = client.ForwardedPorts
	}

	if err := tx.Model(&model.NodeClient{}).Where("id = ?", nc.Id).Updates(ncUpdates).Error; err != nil {
		return fmt.Errorf("updating NodeClient %d: %w", nc.Id, err)
	}

	effectiveNC := nc
	effectiveNC.Enable = client.Enable
	effectiveNC.ExpiryTime = client.ExpiryTime
	effectiveNC.TotalGB = client.TotalGB
	if client.Email != "" {
		effectiveNC.Email = client.Email
	}
	effectiveEnable := isNodeClientEligible(tx, &effectiveNC)

	trafficUpdates := map[string]interface{}{
		"total":       client.TotalGB,
		"expiry_time": client.ExpiryTime,
		"reset":       client.Reset,
		"enable":      effectiveEnable,
	}
	if client.Email != "" {
		trafficUpdates["email"] = client.Email
	}

	if err := tx.Model(&xray.ClientTraffic{}).
		Where("node_client_id = ? OR LOWER(email) = LOWER(?) OR LOWER(email) = LOWER(?)", nc.Id, lookupEmail, client.Email).
		Updates(trafficUpdates).Error; err != nil {
		return fmt.Errorf("updating linked traffic rows for NodeClient %d: %w", nc.Id, err)
	}

	var linkCount int64
	tx.Model(&model.NodeClientLink{}).
		Where("node_client_id = ? AND inbound_id = ?", nc.Id, currentInboundId).
		Count(&linkCount)
	if linkCount == 0 {
		flow := client.Flow
		if flow == "" {
			flow = nc.Flow
		}
		link := model.NodeClientLink{
			NodeClientId: nc.Id,
			InboundId:    currentInboundId,
			Flow:         flow,
		}
		_ = tx.Create(&link).Error
	}

	var links []model.NodeClientLink
	_ = tx.Where("node_client_id = ?", nc.Id).Find(&links).Error
	for _, l := range links {
		if l.InboundId == currentInboundId {
			continue
		}
		var otherInbound model.Inbound
		if err := tx.First(&otherInbound, l.InboundId).Error; err == nil {
			if s.updateClientInInboundSettings(&otherInbound, lookupEmail, client) {
				_ = tx.Model(&model.Inbound{}).Where("id = ?", otherInbound.Id).Update("settings", otherInbound.Settings).Error
			}
			var hs *HotSyncSession
			ownSession := false
			if len(sessions) > 0 && sessions[0] != nil {
				hs = sessions[0]
			} else {
				hs = NewHotSyncSession()
				ownSession = true
			}
			if !effectiveEnable {
				if otherInbound.NodeId > 0 {
					hs.ForceSyncNode(otherInbound.NodeId)
				} else {
					hs.RemoveUser(&otherInbound, lookupEmail)
					if nc.Email != "" && !strings.EqualFold(nc.Email, lookupEmail) {
						hs.RemoveUser(&otherInbound, nc.Email)
					}
				}
			} else {
				if lookupEmail != "" && nc.Email != "" && !strings.EqualFold(lookupEmail, nc.Email) {
					hs.RemoveUser(&otherInbound, lookupEmail)
				}
				flow := l.Flow
				if flow == "" {
					flow = client.Flow
				}
				hs.AddNodeClient(&otherInbound, &effectiveNC, flow, tx)
			}
			if ownSession {
				_ = hs.Flush()
			}
		}
	}

	return nil
}

// updateClientInInboundSettings updates client fields (expiryTime, totalGB, email, enable, reset, etc.)
// inside an inbound's settings JSON string. Returns true if modified.
func (s *InboundService) updateClientInInboundSettings(inbound *model.Inbound, matchEmail string, client *model.Client) bool {
	if inbound.Settings == "" {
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
	raw, ok := settings[key].([]interface{})
	if !ok || len(raw) == 0 {
		return false
	}

	modified := false
	for i, item := range raw {
		c, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		cEmail, _ := c["email"].(string)
		cId, _ := c["id"].(string)
		cPass, _ := c["password"].(string)

		matches := false
		if matchEmail != "" && strings.EqualFold(cEmail, matchEmail) {
			matches = true
		} else if client.Email != "" && strings.EqualFold(cEmail, client.Email) {
			matches = true
		} else if client.ID != "" && cId == client.ID {
			matches = true
		} else if client.Password != "" && cPass == client.Password {
			matches = true
		}

		if matches {
			c["expiryTime"] = client.ExpiryTime
			c["totalGB"] = client.TotalGB
			c["enable"] = client.Enable
			c["reset"] = client.Reset
			if client.Email != "" {
				c["email"] = client.Email
			}
			if client.SubID != "" {
				c["subId"] = client.SubID
			}
			if client.LimitIP >= 0 {
				c["limitIp"] = client.LimitIP
			}
			if client.TgID != 0 {
				c["tgId"] = client.TgID
			}
			if client.Comment != "" {
				c["comment"] = client.Comment
			}
			raw[i] = c
			modified = true
			break
		}
	}

	if modified {
		settings[key] = raw
		if b, err := json.MarshalIndent(settings, "", "  "); err == nil {
			inbound.Settings = string(b)
			return true
		}
	}
	return false
}


func (s *InboundService) DelInboundClient(inboundId int, clientId string) (bool, error) {
	nodeClientOpMutex.Lock()
	defer nodeClientOpMutex.Unlock()

	oldInbound, err := s.GetInbound(inboundId)
	if err != nil {
		logger.Error("Load Old Data Error")
		return false, err
	}
	var settings map[string]interface{}
	err = json.Unmarshal([]byte(oldInbound.Settings), &settings)
	if err != nil {
		return false, err
	}

	email := ""
	client_key := "id"
	switch oldInbound.Protocol {
	case "trojan":
		client_key = "password"
	case "shadowsocks", "wireguard", model.AmneziaWG, model.MTProto:
		client_key = "email"
	case "hysteria":
		client_key = "auth"
	}
	clientSliceKey := "clients"
	var interfaceClients []interface{}
	if raw, ok := settings["clients"].([]interface{}); ok {
		interfaceClients = raw
	} else if rawPeers, ok := settings["peers"].([]interface{}); ok {
		interfaceClients = rawPeers
		clientSliceKey = "peers"
	} else if rawUsers, ok := settings["users"].([]interface{}); ok {
		interfaceClients = rawUsers
		clientSliceKey = "users"
	}
	var newClients []interface{}
	needApiDel := false
	for _, client := range interfaceClients {
		c, ok := client.(map[string]interface{})
		if !ok {
			continue
		}
		c_id := ""
		if v, ok := c[client_key].(string); ok {
			c_id = v
		} else if v, ok := c["publicKey"].(string); ok {
			c_id = v
		} else if v, ok := c["secret"].(string); ok {
			c_id = v
		} else if v, ok := c["id"].(string); ok {
			c_id = v
		}
		cEmail, _ := c["email"].(string)
		if c_id == clientId || (cEmail != "" && cEmail == clientId) {
			email = cEmail
			needApiDel, _ = c["enable"].(bool)
		} else {
			newClients = append(newClients, client)
		}
	}

	if len(newClients) == 0 {
		return false, common.NewError("no client remained in Inbound")
	}

	settings[clientSliceKey] = newClients
	if oldInbound.Protocol == "wireguard" {
		settings["peers"] = newClients
	}
	newSettings, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return false, err
	}

	oldInbound.Settings = string(newSettings)

	db := database.GetDB()

	err = database.ExecWithRetry(5, func() error {
		if err := s.DelClientIPs(db, email); err != nil {
			return err
		}
		if len(email) > 0 {
			if err := s.DelClientStat(db, email, inboundId); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		logger.Error("Error in delete client IPs/stats:", err)
		return false, err
	}
	needRestart := false

	if len(email) > 0 {
		notDepleted := true
		err = db.Model(xray.ClientTraffic{}).Select("enable").Where("email = ?", email).First(&notDepleted).Error
		if err != nil && err != gorm.ErrRecordNotFound {
			logger.Error("Get stats error")
			return false, err
		}
		if needApiDel && notDepleted {
			hs := NewHotSyncSession()
			hs.RemoveUser(oldInbound, email)
			needRestart = hs.Flush()
		}

		// Remove NodeClient / NodeClientLink so the client disappears from the panel.
		s.removeNodeClientForInbound(db, email, inboundId)
	}

	err = database.ExecWithRetry(5, func() error {
		return db.Save(oldInbound).Error
	})
	if err == nil {
		if oldInbound.Protocol == model.MTProto || oldInbound.Protocol == "mtproto" {
			s.applyLocalMtproto(inboundId)
		} else if oldInbound.Protocol == model.AmneziaWG || oldInbound.Protocol == "amneziawg" {
			s.applyLocalAmneziaWG(inboundId)
		}
	}
	return needRestart, err
}

func (s *InboundService) UpdateInboundClient(data *model.Inbound, clientId string) (bool, error) {
	clients, err := s.GetClients(data)
	if err != nil {
		return false, err
	}

	var settings map[string]interface{}
	err = json.Unmarshal([]byte(data.Settings), &settings)
	if err != nil {
		return false, err
	}

	var interfaceClients []interface{}
	if raw, ok := settings["clients"].([]interface{}); ok {
		interfaceClients = raw
	} else if rawPeers, ok := settings["peers"].([]interface{}); ok {
		interfaceClients = rawPeers
	}

	if len(clients) == 0 || len(interfaceClients) == 0 {
		return false, common.NewError("no clients in update data")
	}

	oldInbound, err := s.GetInbound(data.Id)
	if err != nil {
		return false, err
	}
	if !oldInbound.CanAddClient() {
		return false, fmt.Errorf("inbound %s (protocol: %s) does not support clients", oldInbound.Tag, oldInbound.Protocol)
	}

	oldClients, err := s.GetClients(oldInbound)
	if err != nil {
		return false, err
	}

	oldEmail := ""
	newClientId := ""
	clientIndex := -1
	for index, oldClient := range oldClients {
		oldClientId := ""
		if oldInbound.Protocol == "trojan" {
			oldClientId = oldClient.Password
			newClientId = clients[0].Password
		} else if oldInbound.Protocol == "shadowsocks" {
			oldClientId = oldClient.Email
			newClientId = clients[0].Email
		} else if oldInbound.Protocol == "hysteria" {
			oldClientId = oldClient.Auth
			newClientId = clients[0].Auth
		} else if oldInbound.Protocol == "wireguard" {
			oldClientId = oldClient.Email
			if oldClientId == "" {
				oldClientId = oldClient.PublicKey
			}
			if oldClientId == "" {
				oldClientId = oldClient.ID
			}
			newClientId = clients[0].Email
			if newClientId == "" {
				newClientId = clients[0].PublicKey
			}
			if newClientId == "" {
				newClientId = clients[0].ID
			}
		} else if oldInbound.Protocol == "amneziawg" || oldInbound.Protocol == model.AmneziaWG {
			oldClientId = oldClient.Email
			if oldClientId == "" {
				oldClientId = oldClient.PublicKey
			}
			if oldClientId == "" {
				oldClientId = oldClient.ID
			}
			newClientId = clients[0].Email
			if newClientId == "" {
				newClientId = clients[0].PublicKey
			}
			if newClientId == "" {
				newClientId = clients[0].ID
			}
		} else if oldInbound.Protocol == "mtproto" || oldInbound.Protocol == model.MTProto {
			oldClientId = oldClient.Email
			if oldClientId == "" {
				oldClientId = oldClient.Secret
			}
			if oldClientId == "" {
				oldClientId = oldClient.Password
			}
			if oldClientId == "" {
				oldClientId = oldClient.ID
			}
			newClientId = clients[0].Email
			if newClientId == "" {
				newClientId = clients[0].Secret
			}
			if newClientId == "" {
				newClientId = clients[0].Password
			}
			if newClientId == "" {
				newClientId = clients[0].ID
			}
		} else if oldInbound.Protocol == "masque" {
			oldClientId = oldClient.Password
			if oldClientId == "" {
				oldClientId = oldClient.Pass
			}
			if oldClientId == "" {
				oldClientId = oldClient.ID
			}
			newClientId = clients[0].Password
			if newClientId == "" {
				newClientId = clients[0].Pass
			}
			if newClientId == "" {
				newClientId = clients[0].ID
			}
		} else {
			oldClientId = oldClient.ID
			newClientId = clients[0].ID
		}
		if clientId == oldClientId || (oldClient.Email != "" && clientId == oldClient.Email) {
			oldEmail = oldClient.Email
			clientIndex = index
			break
		}
	}

	// Validate new client ID
	if newClientId == "" || clientIndex == -1 {
		return false, common.NewError("empty client ID")
	}

	if len(clients[0].Email) > 0 && clients[0].Email != oldEmail {
		existEmail, err := s.checkEmailsExistForClients(clients)
		if err != nil {
			return false, err
		}
		if existEmail != "" {
			return false, common.NewError("Duplicate email:", existEmail)
		}
	}

	var oldSettings map[string]interface{}
	err = json.Unmarshal([]byte(oldInbound.Settings), &oldSettings)
	if err != nil {
		return false, err
	}

	var settingsClients []interface{}
	if raw, ok := oldSettings["clients"].([]interface{}); ok {
		settingsClients = raw
	} else if rawPeers, ok := oldSettings["peers"].([]interface{}); ok {
		settingsClients = rawPeers
	}
	if clientIndex >= 0 && clientIndex < len(settingsClients) {
		settingsClients[clientIndex] = interfaceClients[0]
	}
	oldSettings["clients"] = settingsClients
	delete(oldSettings, "peers")

	newSettings, err := json.MarshalIndent(oldSettings, "", "  ")
	if err != nil {
		return false, err
	}

	oldInbound.Settings = string(newSettings)
	if err = xray.CheckShadowsocks2022Keys(string(oldInbound.Protocol), oldInbound.Settings); err != nil {
		return false, err
	}
	db := database.GetDB()
	tx := db.Begin()
	committed := false

	defer func() {
		if !committed {
			tx.Rollback()
		}
	}()

	hs := NewHotSyncSession()
	if len(clients[0].Email) > 0 {
		if len(oldEmail) > 0 {
			err = s.UpdateClientStat(tx, oldEmail, &clients[0])
			if err != nil {
				return false, err
			}

			if err := s.syncNodeClientOnUpdate(tx, oldEmail, &clients[0], data.Id, hs); err != nil {
				logger.Warningf("UpdateInboundClient: syncNodeClientOnUpdate failed for %s: %v", clients[0].Email, err)
			}

			// Sync expiry time for clients with same subId
			settingService := &SettingService{}
			syncClients, err := settingService.GetSyncClients()
			if err == nil && syncClients {
				if clients[0].SubID != "" {
					inbounds, err := s.GetAllInbounds()
					if err == nil {
						var emailsToSync []string
						for _, inbound := range inbounds {
							if inbound.Id == oldInbound.Id {
								continue
							}

							needsUpdate := false
							clientsSettings := make(map[string]interface{})
							err = json.Unmarshal([]byte(inbound.Settings), &clientsSettings)
							if err != nil {
								continue
							}

							subClients, ok := clientsSettings["clients"].([]interface{})
							if !ok && inbound.Protocol == model.WireGuard {
								subClients, ok = clientsSettings["peers"].([]interface{})
							}
							if !ok {
								continue
							}

							for i, subClient := range subClients {
								clientMap, ok := subClient.(map[string]interface{})
								if !ok {
									continue
								}
								if cSubId, ok := clientMap["subId"].(string); ok && cSubId == clients[0].SubID {
									clientMap["expiryTime"] = float64(clients[0].ExpiryTime)
									subClients[i] = clientMap
									needsUpdate = true
									if email, ok := clientMap["email"].(string); ok {
										emailsToSync = append(emailsToSync, email)
									}
								}
							}

							if needsUpdate {
								clientsSettings["clients"] = subClients
								delete(clientsSettings, "peers")
								newSettings, err := json.Marshal(clientsSettings)
								if err != nil {
									continue
								}
								inbound.Settings = string(newSettings)
								err = tx.Save(inbound).Error
								if err != nil {
									logger.Warningf("failed to save inbound settings for subId %s: %v", clients[0].SubID, err)
								}
							}
						}

						if len(emailsToSync) > 0 {
							err = tx.Model(&xray.ClientTraffic{}).
								Where("email IN (?)", emailsToSync).
								Update("expiry_time", clients[0].ExpiryTime).Error
							if err != nil {
								logger.Warningf("failed to sync expiry time for clients with subId %s: %v", clients[0].SubID, err)
							}
						}
						_ = tx.Model(&model.NodeClient{}).
							Where("sub_id = ?", clients[0].SubID).
							Update("expiry_time", clients[0].ExpiryTime).Error
					}
				}
			}

			err = s.UpdateClientIPs(tx, oldEmail, clients[0].Email)
			if err != nil {
				return false, err
			}
		} else {
			s.AddClientStat(tx, data.Id, &clients[0])
			if err := s.syncNodeClientOnUpdate(tx, "", &clients[0], data.Id, hs); err != nil {
				logger.Warningf("UpdateInboundClient: syncNodeClientOnUpdate failed for %s: %v", clients[0].Email, err)
			}
		}
	} else {
		err = s.DelClientStat(tx, oldEmail, data.Id)
		if err != nil {
			return false, err
		}
		err = s.DelClientIPs(tx, oldEmail)
		if err != nil {
			return false, err
		}
	}
	if len(oldEmail) > 0 {
		if oldClients[clientIndex].Enable {
			hs.RemoveUser(oldInbound, oldEmail)
		}
		clientActive := clients[0].Enable
		if clientActive && clients[0].Email != "" {
			var ctEnable bool
			if err := tx.Model(&xray.ClientTraffic{}).Select("enable").Where("LOWER(email) = LOWER(?) AND inbound_id = ?", clients[0].Email, data.Id).First(&ctEnable).Error; err == nil {
				clientActive = ctEnable
			}
		}
		if clientActive {
			userMap, ok := BuildClientUserMap(oldInbound, &clients[0])
			if !ok {
				if oldInbound.NodeId > 0 {
					hs.MarkNodeDirty(oldInbound.NodeId)
				} else {
					hs.MarkLocalRestart()
				}
			} else {
				hs.AddRawUser(oldInbound, userMap, clients[0].Email)
			}
		} else if oldInbound.NodeId > 0 && oldClients[clientIndex].Enable {
			hs.ForceSyncNode(oldInbound.NodeId)
		} else if isNonXraySidecarProtocol(oldInbound.Protocol) {
			if oldInbound.NodeId > 0 {
				hs.MarkNodeDirty(oldInbound.NodeId)
			} else {
				hs.MarkLocalRestart()
			}
		}
	} else {
		logger.Debug("Client old email not found")
		if oldInbound.NodeId > 0 {
			hs.MarkNodeDirty(oldInbound.NodeId)
		} else {
			hs.MarkLocalRestart()
		}
	}

	saveErr := tx.Save(oldInbound).Error
	if saveErr != nil {
		return false, saveErr
	}
	if err = tx.Commit().Error; err != nil {
		return false, err
	}
	committed = true

	needRestart := hs.Flush()
	if oldInbound.Protocol == model.MTProto || oldInbound.Protocol == "mtproto" {
		s.applyLocalMtproto(data.Id)
	} else if oldInbound.Protocol == model.AmneziaWG || oldInbound.Protocol == "amneziawg" {
		s.applyLocalAmneziaWG(data.Id)
	}
	return needRestart, nil
}

func (s *InboundService) AddTraffic(inboundTraffics []*xray.Traffic, clientTraffics []*xray.ClientTraffic) (error, bool) {
	return s.AddTrafficFromSource(inboundTraffics, clientTraffics, true)
}

func (s *InboundService) AddTrafficFromSource(inboundTraffics []*xray.Traffic, clientTraffics []*xray.ClientTraffic, updateLocalOnline bool) (error, bool) {
	db := database.GetDB()
	var needRestart0, needRestart1, needRestart2 bool
	var hs *HotSyncSession

	err := database.ExecWithRetry(3, func() error {
		hs = NewHotSyncSession()
		tx := db.Begin()
		defer func() {
			if r := recover(); r != nil {
				tx.Rollback()
			}
		}()

		if err := s.addInboundTraffic(tx, inboundTraffics); err != nil {
			tx.Rollback()
			return err
		}
		if err := s.addClientTraffic(tx, clientTraffics, updateLocalOnline); err != nil {
			tx.Rollback()
			return err
		}

		var err error
		var count int64
		needRestart0, count, err = s.autoRenewClients(tx, hs)
		if err != nil {
			logger.Warning("Error in renew clients:", err)
		} else if count > 0 {
			logger.Debugf("%v clients renewed", count)
		}

		needRestart1, count, err = s.disableInvalidClients(tx, hs)
		if err != nil {
			logger.Warning("Error in disabling invalid clients:", err)
		} else if count > 0 {
			logger.Debugf("%v clients disabled", count)
		}

		needRestart2, count, err = s.disableInvalidInbounds(tx, hs)
		if err != nil {
			logger.Warning("Error in disabling invalid inbounds:", err)
		} else if count > 0 {
			logger.Debugf("%v inbounds disabled", count)
		}

		return tx.Commit().Error
	})

	if err == nil && hs != nil && hs.Flush() {
		needRestart0 = true
	}

	return err, (needRestart0 || needRestart1 || needRestart2)
}

func (s *InboundService) addInboundTraffic(tx *gorm.DB, traffics []*xray.Traffic) error {
	if len(traffics) == 0 {
		return nil
	}

	var err error

	for _, traffic := range traffics {
		if traffic.IsInbound {
			err = tx.Model(&model.Inbound{}).Where("tag = ?", traffic.Tag).
				Updates(map[string]interface{}{
					"up":   gorm.Expr("up + ?", traffic.Up),
					"down": gorm.Expr("down + ?", traffic.Down),
				}).Error
			if err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *InboundService) addClientTraffic(tx *gorm.DB, traffics []*xray.ClientTraffic, updateLocalOnline bool) (err error) {
	activeEmails := make([]string, 0, len(traffics))
	for _, traffic := range traffics {
		if traffic.Email != "" && traffic.Up+traffic.Down > 0 {
			activeEmails = append(activeEmails, traffic.Email)
		}
	}
	if len(traffics) == 0 {
		if updateLocalOnline && p != nil {
			p.SetOnlineClients(retainRecentlyActiveClients(nil, time.Now()))
		}
		return nil
	}

	emailsSet := make(map[string]struct{}, len(traffics))
	for _, traffic := range traffics {
		if traffic.Email != "" {
			emailsSet[traffic.Email] = struct{}{}
		}
	}
	emails := make([]string, 0, len(emailsSet))
	for email := range emailsSet {
		emails = append(emails, email)
	}
	if err := s.ensureClientTrafficRowsForNodeClients(tx, emails); err != nil {
		return err
	}
	dbClientTraffics := make([]*xray.ClientTraffic, 0, len(traffics))
	err = tx.Model(xray.ClientTraffic{}).Where("email IN (?)", emails).Find(&dbClientTraffics).Error
	if err != nil {
		return err
	}

	// Avoid empty slice error
	if len(dbClientTraffics) == 0 {
		if updateLocalOnline && p != nil {
			p.SetOnlineClients(retainRecentlyActiveClients(activeEmails, time.Now()))
		}
		return nil
	}

	dbClientTraffics, err = s.adjustTraffics(tx, dbClientTraffics)
	if err != nil {
		return err
	}

	emailToIndices := make(map[string][]int, len(dbClientTraffics))
	for index, dbTraffic := range dbClientTraffics {
		if dbTraffic.Email == "" {
			continue
		}
		emailToIndices[dbTraffic.Email] = append(emailToIndices[dbTraffic.Email], index)
	}

	for _, traffic := range traffics {
		if traffic.Email == "" {
			continue
		}
		indices, ok := emailToIndices[traffic.Email]
		if !ok {
			continue
		}
		for _, index := range indices {
			dbClientTraffics[index].Up += traffic.Up
			dbClientTraffics[index].Down += traffic.Down
		}

	}

	// Compute max Up and Down for each node client so counters stay synchronized and accurate
	maxTrafficPerNC := make(map[int]struct{ up, down int64 })
	for _, dbTraffic := range dbClientTraffics {
		if dbTraffic.NodeClientId != nil && *dbTraffic.NodeClientId > 0 {
			ncId := *dbTraffic.NodeClientId
			curr := maxTrafficPerNC[ncId]
			if dbTraffic.Up > curr.up {
				curr.up = dbTraffic.Up
			}
			if dbTraffic.Down > curr.down {
				curr.down = dbTraffic.Down
			}
			maxTrafficPerNC[ncId] = curr
		}
	}

	// Update all in-memory dbClientTraffics of that node client to the max values
	for _, dbTraffic := range dbClientTraffics {
		if dbTraffic.NodeClientId != nil && *dbTraffic.NodeClientId > 0 {
			if maxTr, ok := maxTrafficPerNC[*dbTraffic.NodeClientId]; ok {
				dbTraffic.Up = maxTr.up
				dbTraffic.Down = maxTr.down
			}
		}
	}

	// Persist updated Up/Down values for matched ClientTraffic rows
	if err := tx.Save(dbClientTraffics).Error; err != nil {
		logger.Warning("AddClientTraffic update data ", err)
	}

	// For node clients, ensure all linked client_traffics rows in the DB are synced
	for ncId, maxTr := range maxTrafficPerNC {
		if err := tx.Model(&xray.ClientTraffic{}).
			Where("node_client_id = ?", ncId).
			Updates(map[string]interface{}{
				"up":   maxTr.up,
				"down": maxTr.down,
			}).Error; err != nil {
			logger.Warningf("AddClientTraffic sync node client %d traffic: %v", ncId, err)
		}
	}

	// Publish online clients for local Xray only when sourced locally
	if updateLocalOnline && p != nil {
		p.SetOnlineClients(retainRecentlyActiveClients(activeEmails, time.Now()))
	}

	// Sync traffic for clients with same subId
	settingService := &SettingService{}
	syncClients, err := settingService.GetSyncClients()
	if err == nil && syncClients {
		subIdMap := make(map[string][]string) // subId -> emails

		inbounds, err := s.GetAllInbounds()
		if err != nil {
			logger.Warningf("failed to get inbounds: %v", err)
		} else {
			for _, inbound := range inbounds {
				clients, err := s.GetClients(inbound)
				if err == nil {
					for _, client := range clients {
						if client.SubID != "" {
							subIdMap[client.SubID] = append(subIdMap[client.SubID], client.Email)
						}
					}
				}
			}
		}

		for subId, emailsInGroup := range subIdMap {
			if len(emailsInGroup) <= 1 {
				continue
			}

			var groupTraffics []*xray.ClientTraffic
			err := tx.Model(&xray.ClientTraffic{}).Where("email IN (?)", emailsInGroup).Find(&groupTraffics).Error
			if err != nil {
				logger.Warningf("failed to get traffic for clients with subId %s: %v", subId, err)
				continue
			}

			if len(groupTraffics) == 0 {
				continue
			}

			maxTrafficClient := groupTraffics[0]
			maxTotal := maxTrafficClient.Up + maxTrafficClient.Down

			for _, traffic := range groupTraffics[1:] {
				total := traffic.Up + traffic.Down
				if total > maxTotal {
					maxTotal = total
					maxTrafficClient = traffic
				}
			}

			// Ensure we use the latest non-zero expiry time among clients in the group to avoid rolling back renewals
			maxExpiryTime := maxTrafficClient.ExpiryTime
			for _, traffic := range groupTraffics {
				if traffic.ExpiryTime > maxExpiryTime {
					maxExpiryTime = traffic.ExpiryTime
				}
			}

			// Sync traffic to all clients in the group
			err = tx.Model(&xray.ClientTraffic{}).
				Where("email IN (?)", emailsInGroup).
				Updates(map[string]interface{}{
					"up":          maxTrafficClient.Up,
					"down":        maxTrafficClient.Down,
					"expiry_time": maxExpiryTime,
				}).Error
			if err != nil {
				logger.Warningf("failed to sync traffic for clients with subId %s: %v", subId, err)
			}

			_ = tx.Model(&model.NodeClient{}).
				Where("sub_id = ?", subId).
				Update("expiry_time", maxExpiryTime).Error

			// Update inbounds settings (expiryTime)
			for _, inbound := range inbounds {
				needsUpdate := false
				clientsSettings := make(map[string]interface{})
				err = json.Unmarshal([]byte(inbound.Settings), &clientsSettings)
				if err != nil {
					continue
				}

				clientsInInbound, ok := clientsSettings["clients"].([]interface{})
				if !ok && inbound.Protocol == model.WireGuard {
					clientsInInbound, ok = clientsSettings["peers"].([]interface{})
				}
				if !ok {
					continue
				}

				for i, c := range clientsInInbound {
					clientMap, ok := c.(map[string]interface{})
					if !ok {
						continue
					}
					if cSubId, ok := clientMap["subId"].(string); ok && cSubId == subId {
						clientMap["expiryTime"] = float64(maxExpiryTime)
						clientsInInbound[i] = clientMap
						needsUpdate = true
					}
				}

				if needsUpdate {
					clientsSettings["clients"] = clientsInInbound
					delete(clientsSettings, "peers")
					newSettings, err := json.Marshal(clientsSettings)
					if err != nil {
						continue
					}
					inbound.Settings = string(newSettings)
					err = tx.Save(inbound).Error
					if err != nil {
						logger.Warningf("failed to save inbound settings for subId %s: %v", subId, err)
					}
				}
			}
		}
	}

	return nil
}

func (s *InboundService) adjustTraffics(tx *gorm.DB, dbClientTraffics []*xray.ClientTraffic) ([]*xray.ClientTraffic, error) {
	inboundIds := make([]int, 0, len(dbClientTraffics))
	nodeClientIds := make(map[int]struct{})
	for _, dbClientTraffic := range dbClientTraffics {
		if dbClientTraffic.ExpiryTime >= 0 {
			continue
		}
		if dbClientTraffic.NodeClientId != nil {
			nodeClientIds[*dbClientTraffic.NodeClientId] = struct{}{}
		} else {
			inboundIds = append(inboundIds, dbClientTraffic.InboundId)
		}
	}

	// Node clients are synthesized into each linked inbound, so their delayed
	// expiry must be activated on the node-client record and all linked traffic
	// rows instead of in an inbound's settings JSON.
	if len(nodeClientIds) > 0 {
		ids := make([]int, 0, len(nodeClientIds))
		for id := range nodeClientIds {
			ids = append(ids, id)
		}

		var nodeClients []*model.NodeClient
		if err := tx.Where("id IN (?) AND expiry_time < 0", ids).Find(&nodeClients).Error; err != nil {
			return nil, err
		}

		nowMillis := time.Now().Unix() * 1000
		for _, nodeClient := range nodeClients {
			newExpiryTime := nowMillis - nodeClient.ExpiryTime
			if err := tx.Model(nodeClient).Update("expiry_time", newExpiryTime).Error; err != nil {
				return nil, err
			}
			if err := tx.Model(&xray.ClientTraffic{}).
				Where("node_client_id = ?", nodeClient.Id).
				Update("expiry_time", newExpiryTime).Error; err != nil {
				return nil, err
			}

			for _, traffic := range dbClientTraffics {
				if traffic.NodeClientId != nil && *traffic.NodeClientId == nodeClient.Id {
					traffic.ExpiryTime = newExpiryTime
				}
			}
		}
	}

	if len(inboundIds) > 0 {
		var inbounds []*model.Inbound
		err := tx.Model(model.Inbound{}).Where("id IN (?)", inboundIds).Find(&inbounds).Error
		if err != nil {
			return nil, err
		}
		for inbound_index := range inbounds {
			settings := map[string]interface{}{}
			json.Unmarshal([]byte(inbounds[inbound_index].Settings), &settings)
			clients, ok := settings["clients"].([]interface{})
			if ok {
				var newClients []interface{}
				for client_index := range clients {
					c := clients[client_index].(map[string]interface{})
					for traffic_index := range dbClientTraffics {
						if dbClientTraffics[traffic_index].ExpiryTime < 0 && dbClientTraffics[traffic_index].NodeClientId == nil && c["email"] == dbClientTraffics[traffic_index].Email {
							oldExpiryTime := c["expiryTime"].(float64)
							newExpiryTime := (time.Now().Unix() * 1000) - int64(oldExpiryTime)
							c["expiryTime"] = newExpiryTime
							dbClientTraffics[traffic_index].ExpiryTime = newExpiryTime
							break
						}
					}
					newClients = append(newClients, interface{}(c))
				}
				settings["clients"] = newClients
				modifiedSettings, err := json.MarshalIndent(settings, "", "  ")
				if err != nil {
					return nil, err
				}

				inbounds[inbound_index].Settings = string(modifiedSettings)
			}
		}
		err = tx.Save(inbounds).Error
		if err != nil {
			logger.Warning("AddClientTraffic update inbounds ", err)
			logger.Error(inbounds)
		}
	}

	return dbClientTraffics, nil
}

func (s *InboundService) ensureClientTrafficRowsForNodeClients(tx *gorm.DB, emails []string) error {
	type nodeClientLinkInfo struct {
		Id         int
		Email      string
		Enable     bool
		TotalGB    int64
		ExpiryTime int64
		Reset      int
		InboundId  int
	}

	if len(emails) == 0 {
		return nil
	}

	lowerEmails := make([]string, 0, len(emails))
	for _, e := range emails {
		if trimmed := strings.ToLower(strings.TrimSpace(e)); trimmed != "" {
			lowerEmails = append(lowerEmails, trimmed)
		}
	}
	if len(lowerEmails) == 0 {
		return nil
	}

	var linkInfos []nodeClientLinkInfo
	err := tx.Table("node_clients").
		Select("node_clients.id, node_clients.email, node_clients.enable, node_clients.total_gb, node_clients.expiry_time, node_clients.reset, node_client_links.inbound_id").
		Joins("JOIN node_client_links ON node_client_links.node_client_id = node_clients.id").
		Where("LOWER(node_clients.email) IN (?)", lowerEmails).
		Scan(&linkInfos).Error
	if err != nil {
		return err
	}

	now := time.Now().Unix() * 1000
	for _, info := range linkInfos {
		if info.Email == "" {
			continue
		}

		ct := &xray.ClientTraffic{}
		result := tx.Where("LOWER(email) = LOWER(?) AND inbound_id = ?", info.Email, info.InboundId).First(ct)
		if result.Error != nil && result.Error != gorm.ErrRecordNotFound {
			return result.Error
		}

		if result.RowsAffected == 0 {
			var existingTraffics []xray.ClientTraffic
			_ = tx.Where("node_client_id = ? OR LOWER(email) = LOWER(?)", info.Id, info.Email).Find(&existingTraffics).Error
			var maxUp, maxDown int64
			for _, et := range existingTraffics {
				if et.Up > maxUp {
					maxUp = et.Up
				}
				if et.Down > maxDown {
					maxDown = et.Down
				}
			}

			shouldEnable := info.Enable &&
				!(info.ExpiryTime > 0 && info.ExpiryTime <= now) &&
				!(info.TotalGB > 0 && (maxUp+maxDown) >= info.TotalGB)

			nodeClientId := info.Id
			ct = &xray.ClientTraffic{
				InboundId:    info.InboundId,
				Email:        info.Email,
				Enable:       shouldEnable,
				Up:           maxUp,
				Down:         maxDown,
				Total:        info.TotalGB,
				ExpiryTime:   info.ExpiryTime,
				Reset:        info.Reset,
				NodeClientId: &nodeClientId,
			}
			if err := tx.Create(ct).Error; err != nil {
				return err
			}
		} else if ct.NodeClientId == nil {
			nodeClientId := info.Id
			if err := tx.Model(ct).Update("node_client_id", nodeClientId).Error; err != nil {
				return err
			}
		}
	}

	return nil
}

func (s *InboundService) autoRenewClients(tx *gorm.DB, hs *HotSyncSession) (bool, int64, error) {
	// check for time expired
	var traffics []*xray.ClientTraffic
	now := time.Now().Unix() * 1000
	var err error

	err = tx.Model(xray.ClientTraffic{}).Where("reset > 0 and expiry_time > 0 and expiry_time <= ?", now).Find(&traffics).Error
	if err != nil {
		return false, 0, err
	}
	// return if there is no client to renew
	if len(traffics) == 0 {
		return false, 0, nil
	}

	var inbound_ids []int
	var inbounds []*model.Inbound
	var clientsToAdd []struct {
		inbound *model.Inbound
		email   string
		client  map[string]interface{}
	}

	for _, traffic := range traffics {
		inbound_ids = append(inbound_ids, traffic.InboundId)
	}
	err = tx.Model(model.Inbound{}).Where("id IN ?", inbound_ids).Find(&inbounds).Error
	if err != nil {
		return false, 0, err
	}
	for inbound_index := range inbounds {
		settings := map[string]interface{}{}
		json.Unmarshal([]byte(inbounds[inbound_index].Settings), &settings)
		rawClients, ok := settings["clients"].([]interface{})
		if !ok {
			rawClients, ok = settings["peers"].([]interface{})
			if !ok {
				continue
			}
		}
		for client_index := range rawClients {
			c, ok := rawClients[client_index].(map[string]interface{})
			if !ok {
				continue
			}
			for traffic_index, traffic := range traffics {
				cEmail, _ := c["email"].(string)
				if cEmail != "" && traffic.Email == cEmail {
					newExpiryTime := traffic.ExpiryTime
					for newExpiryTime < now {
						newExpiryTime += (int64(traffic.Reset) * 86400000)
					}
					c["expiryTime"] = newExpiryTime
					traffics[traffic_index].ExpiryTime = newExpiryTime
					traffics[traffic_index].Down = 0
					traffics[traffic_index].Up = 0
					if traffic.NodeClientId != nil && *traffic.NodeClientId > 0 {
						_ = tx.Model(&model.NodeClient{}).Where("id = ?", *traffic.NodeClientId).
							Updates(map[string]interface{}{"expiry_time": newExpiryTime, "enable": true}).Error
					} else if traffic.Email != "" {
						_ = tx.Model(&model.NodeClient{}).Where("LOWER(email) = LOWER(?)", traffic.Email).
							Updates(map[string]interface{}{"expiry_time": newExpiryTime, "enable": true}).Error
					}
					if !traffic.Enable {
						traffics[traffic_index].Enable = true
						storedClient := clientOf(c)
						userCopy, ok := BuildClientUserMap(inbounds[inbound_index], storedClient)
						if !ok {
							continue
						}
						clientsToAdd = append(clientsToAdd,
							struct {
								inbound *model.Inbound
								email   string
								client  map[string]interface{}
							}{
								inbound: inbounds[inbound_index],
								email:   cEmail,
								client:  userCopy,
							})
					}
					rawClients[client_index] = interface{}(c)
					break
				}
			}
		}
		if _, isClients := settings["clients"]; isClients {
			settings["clients"] = rawClients
		} else {
			settings["peers"] = rawClients
		}
		newSettings, err := json.MarshalIndent(settings, "", "  ")
		if err != nil {
			return false, 0, err
		}
		inbounds[inbound_index].Settings = string(newSettings)
	}
	err = tx.Save(inbounds).Error
	if err != nil {
		return false, 0, err
	}
	err = tx.Save(traffics).Error
	if err != nil {
		return false, 0, err
	}
	for _, clientToAdd := range clientsToAdd {
		hs.AddRawUser(clientToAdd.inbound, clientToAdd.client, clientToAdd.email)
	}

	// Auto-renew NodeClients whose reset interval has elapsed
	if err := s.nodeClientService.autoRenewWithSession(tx, hs); err != nil {
		logger.Warning("Error in auto-renewing node clients:", err)
	}

	return false, int64(len(traffics)), nil
}

func clientOf(raw map[string]interface{}) *model.Client {
	client := &model.Client{}
	if data, err := json.Marshal(raw); err == nil {
		_ = json.Unmarshal(data, client)
	}
	return client
}

func (s *InboundService) disableInvalidInbounds(tx *gorm.DB, hs *HotSyncSession) (bool, int64, error) {
	now := time.Now().Unix() * 1000
	needRestart := false

	var targets []struct {
		Tag    string
		NodeId int
	}
	err := tx.Table("inbounds").
		Select("inbounds.tag, inbounds.node_id").
		Where("((total > 0 and up + down >= total) or (expiry_time > 0 and expiry_time <= ?)) and enable = ?", now, true).
		Scan(&targets).Error
	if err != nil {
		return false, 0, err
	}

	var localTags []string
	for _, target := range targets {
		if target.NodeId > 0 {
			if hs != nil {
				hs.ForceSyncNode(target.NodeId)
			} else {
				MarkNodeForceSync(target.NodeId)
				go func(id int) {
					_ = SyncNode(id, false)
				}(target.NodeId)
			}
		} else {
			localTags = append(localTags, target.Tag)
		}
	}

	if len(localTags) > 0 && p != nil && p.IsRunning() {
		s.xrayApi.Init(p.GetAPIPort())
		for _, tag := range localTags {
			err1 := s.xrayApi.DelInbound(tag)
			if err1 == nil {
				logger.Debug("Inbound disabled by api:", tag)
			} else {
				logger.Debug("Error in disabling inbound by api:", err1)
				needRestart = true
			}
		}
		s.xrayApi.Close()
	}

	result := tx.Model(model.Inbound{}).
		Where("((total > 0 and up + down >= total) or (expiry_time > 0 and expiry_time <= ?)) and enable = ?", now, true).
		Update("enable", false)
	err = result.Error
	count := result.RowsAffected
	return needRestart, count, err
}

func (s *InboundService) disableInvalidClients(tx *gorm.DB, hs *HotSyncSession) (bool, int64, error) {
	now := time.Now().Unix() * 1000
	needRestart := false

	var results []struct {
		Tag          string
		NodeId       int
		Email        string
		NodeClientId *int
	}

	err := tx.Table("inbounds").
		Select("inbounds.tag, inbounds.node_id, client_traffics.email, client_traffics.node_client_id").
		Joins("JOIN client_traffics ON inbounds.id = client_traffics.inbound_id").
		Where("((client_traffics.total > 0 AND client_traffics.up + client_traffics.down >= client_traffics.total) OR (client_traffics.expiry_time > 0 AND client_traffics.expiry_time <= ?)) AND client_traffics.enable = ?", now, true).
		Scan(&results).Error
	if err != nil {
		return false, 0, err
	}

	hasLocalClient := false
	preDisabledNCIds := make(map[int]bool)
	for _, result := range results {
		if result.NodeClientId != nil && *result.NodeClientId > 0 {
			preDisabledNCIds[*result.NodeClientId] = true
		}
		if result.NodeId == 0 {
			hasLocalClient = true
			if hs != nil {
				hs.RemoveUser(&model.Inbound{Tag: result.Tag, NodeId: result.NodeId}, result.Email)
			}
		} else {
			if hs != nil {
				hs.ForceSyncNode(result.NodeId)
			} else {
				MarkNodeForceSync(result.NodeId)
				go func(id int) {
					_ = SyncNode(id, false)
				}(result.NodeId)
			}
		}
	}

	result := tx.Model(xray.ClientTraffic{}).
		Where("((total > 0 and up + down >= total) or (expiry_time > 0 and expiry_time <= ?)) and enable = ?", now, true).
		Update("enable", false)
	err = result.Error
	count := result.RowsAffected
	if count > 0 && hasLocalClient {
		// Removing credentials prevents new authentication, but Xray does not
		// expose an API for closing this user's existing connections. Restart the
		// local core immediately so an exhausted client cannot keep transferring data.
		needRestart = true
	}

	// Disable exhausted/expired NodeClients across all linked inbounds cleanly in the same tx.
	ncChanged, ncErr := s.nodeClientService.disableExhaustedWithSession(tx, hs, preDisabledNCIds)
	if ncErr != nil {
		logger.Warning("Error in disabling exhausted node clients:", ncErr)
	}
	if ncChanged {
		needRestart = true
	}

	return needRestart, count, err
}

func (s *InboundService) HotReloadInboundByTag(tag string, txs ...*gorm.DB) error {
	db := database.GetDB()
	if len(txs) > 0 && txs[0] != nil {
		db = txs[0]
	}
	var inbound model.Inbound
	if err := db.Where("tag = ?", tag).First(&inbound).Error; err != nil {
		return err
	}
	if inbound.NodeId > 0 {
		return SyncNode(inbound.NodeId, false)
	}
	if p == nil || !p.IsRunning() {
		return nil
	}

	s.xrayApi.Init(p.GetAPIPort())
	defer s.xrayApi.Close()

	if !inbound.Enable {
		return s.xrayApi.DelInbound(tag)
	}

	inboundConfig, err := s.BuildInboundConfig(&inbound, txs...)
	if err != nil {
		return err
	}
	if inboundConfig == nil {
		return s.xrayApi.DelInbound(tag)
	}
	inboundJson, err := json.MarshalIndent(inboundConfig, "", "  ")
	if err != nil {
		return err
	}

	// DelInbound closes the inbound handler and severs all active connections on this inbound
	s.xrayApi.DelInbound(tag)

	// AddInbound starts a fresh inbound handler with only active clients
	err = s.xrayApi.AddInbound(inboundJson)
	if err != nil {
		logger.Warningf("Failed to re-add inbound %s after hot reload: %v", tag, err)
		return err
	}
	logger.Debugf("Hot-reloaded inbound %s to sever exhausted client connections", tag)
	return nil
}

func (s *InboundService) BuildInboundConfig(inbound *model.Inbound, txs ...*gorm.DB) (*xray.InboundConfig, error) {
	if inbound == nil {
		return nil, common.NewError("nil inbound")
	}
	inboundCopy := *inbound
	inbound = &inboundCopy

	db := database.GetDB()
	if len(txs) > 0 && txs[0] != nil {
		db = txs[0]
	}
	if db != nil {
		var clientStats []xray.ClientTraffic
		if err := db.Model(&xray.ClientTraffic{}).Where("inbound_id = ?", inbound.Id).Find(&clientStats).Error; err == nil {
			inbound.ClientStats = clientStats
		}
	}

	settings := map[string]interface{}{}
	json.Unmarshal([]byte(inbound.Settings), &settings)
	clients, ok := settings["clients"].([]interface{})
	if (!ok || len(clients) == 0) && inbound.Protocol == model.WireGuard {
		if rawPeers, okPeers := settings["peers"].([]interface{}); okPeers && len(rawPeers) > 0 {
			clients = rawPeers
			ok = true
		}
	}
	if ok {
		now := time.Now().Unix() * 1000
		disabledEmails := make(map[string]bool)
		for _, clientTraffic := range inbound.ClientStats {
			emailKey := strings.ToLower(strings.TrimSpace(clientTraffic.Email))
			if emailKey == "" {
				continue
			}
			exhausted := clientTraffic.Total > 0 && (clientTraffic.Up+clientTraffic.Down) >= clientTraffic.Total
			expired := clientTraffic.ExpiryTime > 0 && clientTraffic.ExpiryTime <= now
			if !clientTraffic.Enable || exhausted || expired {
				disabledEmails[emailKey] = true
			}
		}

		activeClients := make([]interface{}, 0, len(clients))
		for _, client := range clients {
			c, isMap := client.(map[string]interface{})
			if !isMap {
				continue
			}
			if cEnable, hasEnable := c["enable"].(bool); hasEnable && !cEnable {
				continue
			}
			email, _ := c["email"].(string)
			emailKey := strings.ToLower(strings.TrimSpace(email))
			if emailKey != "" && disabledEmails[emailKey] {
				logger.Infof("Remove Inbound User %s due to expiration or traffic limit", email)
				continue
			}
			activeClients = append(activeClients, c)
		}
		clients = activeClients

		existingModelClients := make([]model.Client, 0, len(clients))
		for _, client := range clients {
			c, isMap := client.(map[string]interface{})
			if !isMap {
				continue
			}
			if inbound.Protocol == "vmess" {
				normalizeLegacyVMessUser(c)
			}
			mc := model.Client{}
			if b, mErr := json.Marshal(c); mErr == nil {
				_ = json.Unmarshal(b, &mc)
			}
			if mc.PublicKey == "" {
				if v, ok := c["id"].(string); ok && v != "" {
					mc.PublicKey = v
				}
			}
			if mc.PrivateKey == "" {
				if v, ok := c["password"].(string); ok && v != "" {
					mc.PrivateKey = v
				}
			}
			if mc.Psk == "" {
				if v, ok := c["preSharedKey"].(string); ok && v != "" {
					mc.Psk = v
				}
			}
			if mc.PreSharedKey == "" {
				mc.PreSharedKey = mc.Psk
			}
			existingModelClients = append(existingModelClients, mc)
		}
		mergedClients, err := s.nodeClientService.MergeIntoInboundConfig(inbound.Id, existingModelClients)
		if err != nil {
			logger.Warningf("BuildInboundConfig: MergeIntoInboundConfig failed for inbound %d: %v", inbound.Id, err)
			mergedClients = existingModelClients
		}
		clients = make([]interface{}, 0, len(mergedClients))
		for _, nc := range mergedClients {
			pwd := nc.Password
			if inbound.Protocol == model.Shadowsocks && nc.SSPassword != "" {
				pwd = nc.SSPassword
			}
			pass := nc.Pass
			if inbound.Protocol == model.Masque {
				if nc.MasquePass != "" {
					pass = nc.MasquePass
					pwd = nc.MasquePass
				} else if pass != "" {
					pwd = pass
				}
			}
			entry := map[string]interface{}{
				"email":        nc.Email,
				"id":           nc.ID,
				"publicKey":    nc.PublicKey,
				"privateKey":   nc.PrivateKey,
				"allowedIPs":   nc.AllowedIPs,
				"psk":          nc.Psk,
				"preSharedKey": nc.PreSharedKey,
				"security":     nc.Security,
				"password":     pwd,
				"pass":         pass,
				"auth":         nc.Auth,
				"flow":         nc.Flow,
				"enable":       nc.Enable,
			}
			if inbound.Protocol == "vmess" {
				normalizeLegacyVMessUser(entry)
			}
			clients = append(clients, entry)
		}

		if inbound.Protocol == model.WireGuard {
			if addr, ok := settings["address"]; ok && addr != nil {
				switch a := addr.(type) {
				case []string:
					settings["address"] = a
				case []interface{}:
					arr := make([]string, 0, len(a))
					for _, item := range a {
						if s, ok := item.(string); ok && s != "" {
							arr = append(arr, s)
						}
					}
					if len(arr) > 0 {
						settings["address"] = arr
					} else {
						settings["address"] = []string{"10.0.0.1/24"}
					}
				case string:
					if a != "" {
						settings["address"] = []string{a}
					} else {
						settings["address"] = []string{"10.0.0.1/24"}
					}
				default:
					settings["address"] = []string{"10.0.0.1/24"}
				}
			} else {
				settings["address"] = []string{"10.0.0.1/24"}
			}

			var final_peers []interface{}
			seenPeerPubKeys := make(map[string]bool)
			for _, client := range clients {
				c, isMap := client.(map[string]interface{})
				if !isMap {
					continue
				}
				if c["enable"] != nil {
					if enable, ok := c["enable"].(bool); ok && !enable {
						continue
					}
				}
				peer := map[string]interface{}{}
				pubKey := ""
				if v, ok := c["publicKey"].(string); ok && v != "" {
					pubKey = v
				} else if v, ok := c["id"].(string); ok && v != "" {
					pubKey = v
				}
				if pubKey == "" || seenPeerPubKeys[pubKey] {
					continue
				}
				seenPeerPubKeys[pubKey] = true
				peer["publicKey"] = pubKey
				if v, ok := c["psk"].(string); ok && v != "" {
					peer["preSharedKey"] = v
				} else if v, ok := c["preSharedKey"].(string); ok && v != "" {
					peer["preSharedKey"] = v
				}
				var rawIPs []string
				if v, ok := c["allowedIPs"]; ok && v != nil {
					switch a := v.(type) {
					case []string:
						rawIPs = a
					case []interface{}:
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
					peer["allowedIPs"] = []string{fmt.Sprintf("10.0.0.%d/32", len(final_peers)+2)}
				}
				if v, ok := c["email"].(string); ok && v != "" {
					peer["email"] = v
				}
				final_peers = append(final_peers, peer)
			}
			if sec, ok := settings["privateKey"].(string); ok && sec != "" {
				settings["secretKey"] = sec
			}
			settings["peers"] = final_peers
			delete(settings, "clients")
		} else if inbound.Protocol == model.Masque {
			if addr, ok := settings["address"]; ok && addr != nil {
				switch a := addr.(type) {
				case []string:
					settings["address"] = a
				case []interface{}:
					arr := make([]string, 0, len(a))
					for _, item := range a {
						if s, ok := item.(string); ok && s != "" {
							arr = append(arr, s)
						}
					}
					if len(arr) > 0 {
						settings["address"] = arr
					} else {
						settings["address"] = []string{"10.13.0.1/24"}
					}
				case string:
					if a != "" {
						settings["address"] = []string{a}
					} else {
						settings["address"] = []string{"10.13.0.1/24"}
					}
				default:
					settings["address"] = []string{"10.13.0.1/24"}
				}
			} else {
				settings["address"] = []string{"10.13.0.1/24"}
			}

			var final_clients []interface{}
			seenFinalEmails := make(map[string]bool)
			for _, client := range clients {
				c, isMap := client.(map[string]interface{})
				if !isMap {
					continue
				}
				if c["enable"] != nil {
					if enable, ok := c["enable"].(bool); ok && !enable {
						continue
					}
				}
				email, _ := c["email"].(string)
				emailKey := strings.ToLower(strings.TrimSpace(email))
				if emailKey == "" || seenFinalEmails[emailKey] {
					continue
				}
				seenFinalEmails[emailKey] = true
				pass := ""
				if p, ok := c["pass"].(string); ok && p != "" {
					pass = p
				} else if p, ok := c["password"].(string); ok && p != "" {
					pass = p
				} else if p, ok := c["id"].(string); ok && p != "" {
					pass = p
				}
				mc := map[string]interface{}{
					"email": email,
					"pass":  pass,
				}
				if level, ok := c["level"]; ok {
					mc["level"] = level
				}
				final_clients = append(final_clients, mc)
			}
			settings["clients"] = final_clients
			delete(settings, "users")
			if mtu, ok := settings["mtu"].(float64); !ok || mtu == 0 {
				settings["mtu"] = 1500
			}
		} else {
			var final_clients []interface{}
			seenFinalEmails := make(map[string]bool)
			seenFinalIDs := make(map[string]bool)
			for _, client := range clients {
				c, isMap := client.(map[string]interface{})
				if !isMap {
					continue
				}
				if c["enable"] != nil {
					if enable, ok := c["enable"].(bool); ok && !enable {
						continue
					}
				}
				email, _ := c["email"].(string)
				id, _ := c["id"].(string)
				emailKey := strings.ToLower(strings.TrimSpace(email))
				idKey := strings.ToLower(strings.TrimSpace(id))
				if emailKey != "" && seenFinalEmails[emailKey] {
					continue
				}
				if idKey != "" && seenFinalIDs[idKey] {
					continue
				}
				if emailKey != "" {
					seenFinalEmails[emailKey] = true
				}
				if idKey != "" {
					seenFinalIDs[idKey] = true
				}
				for key := range c {
					if key != "email" && key != "id" && key != "password" && key != "flow" && key != "method" && key != "auth" && key != "reverse" {
						delete(c, key)
					}
					if flow, ok := c["flow"].(string); ok && flow == "xtls-rprx-vision-udp443" {
						c["flow"] = "xtls-rprx-vision"
					}
				}
				final_clients = append(final_clients, interface{}(c))
			}
			settings["clients"] = final_clients
		}

		if inbound.Protocol == model.Shadowsocks {
			if m, ok := settings["method"].(string); ok {
				mTrimmed := strings.TrimSpace(m)
				// 1. Single-user ChaCha20-Poly1305 check:
				// In SS 2022 spec, 2022-blake3-chacha20-poly1305 only supports single-user.
				// Strip any clients array to prevent core crash: "only blake3-aes-*-gcm methods are supported"
				if xray.IsShadowsocks2022SingleUserOnly(mTrimmed) {
					delete(settings, "clients")
					length := 32
					if srvPwd, ok := settings["password"].(string); !ok || !xray.ValidShadowsocks2022Key(srvPwd, length) {
						settings["password"] = xray.NewShadowsocks2022Key(length)
						logger.Warningf("BuildInboundConfig: repaired invalid Shadowsocks 2022 server key for inbound %d", inbound.Id)
					}
				} else if length := xray.Shadowsocks2022KeyLength(mTrimmed); length > 0 {
					// 2. Shadowsocks 2022 multi-user (2022-blake3-aes-128-gcm / 2022-blake3-aes-256-gcm)
					if srvPwd, ok := settings["password"].(string); ok {
						if !xray.ValidShadowsocks2022Key(srvPwd, length) {
							settings["password"] = xray.NewShadowsocks2022Key(length)
							logger.Warningf("BuildInboundConfig: repaired invalid Shadowsocks 2022 server key for inbound %d", inbound.Id)
						}
					}
					if clientsList, ok := settings["clients"].([]interface{}); ok {
						for _, item := range clientsList {
							if cMap, ok := item.(map[string]interface{}); ok {
								cPwd, _ := cMap["password"].(string)
								if !xray.ValidShadowsocks2022Key(cPwd, length) {
									cMap["password"] = xray.NewShadowsocks2022Key(length)
									logger.Warningf("BuildInboundConfig: repaired invalid Shadowsocks 2022 client key for inbound %d (%v)", inbound.Id, cMap["email"])
								}
								// Shadowsocks 2022 core requires each user to have an empty method
								delete(cMap, "method")
							}
						}
					}
					if clients, ok := settings["clients"].([]interface{}); !ok || len(clients) == 0 {
						logger.Infof("inbound %s left out: no enabled Shadowsocks 2022 users", inbound.Tag)
						return nil, nil
					}
				} else {
					// 3. Traditional Shadowsocks (aes-128-gcm, aes-256-gcm, chacha20-ietf-poly1305, etc.)
					// Xray core requires each user to have method set to the cipher method
					if clientsList, ok := settings["clients"].([]interface{}); ok {
						for _, item := range clientsList {
							if cMap, ok := item.(map[string]interface{}); ok {
								cMap["method"] = mTrimmed
								cPwd, _ := cMap["password"].(string)
								if strings.TrimSpace(cPwd) == "" {
									cMap["password"] = random.Seq(16)
								}
							}
						}
					}
				}
			}
		}

		modifiedSettings, err := json.MarshalIndent(settings, "", "  ")
		if err != nil {
			return nil, err
		}
		inbound.Settings = string(modifiedSettings)
	}

	if len(inbound.StreamSettings) > 0 {
		var stream map[string]interface{}
		json.Unmarshal([]byte(inbound.StreamSettings), &stream)
		NormalizeStreamSettings(stream)
		if tlsSettings, ok := stream["tlsSettings"].(map[string]interface{}); ok {
			if echServerKeys, ok := tlsSettings["echServerKeys"].(string); ok {
				trimmed := strings.TrimSpace(echServerKeys)
				if trimmed != "" {
					tlsSettings["echServerKeys"] = trimmed
				} else {
					delete(tlsSettings, "echServerKeys")
				}
			}
			if certs, ok := tlsSettings["certificates"].([]interface{}); ok {
				var validCerts []interface{}
				for _, c := range certs {
					if cMap, ok := c.(map[string]interface{}); ok {
						certFile, _ := cMap["certificateFile"].(string)
						keyFile, _ := cMap["keyFile"].(string)
						certBytes, _ := cMap["certificate"].([]interface{})
						keyBytes, _ := cMap["key"].([]interface{})
						if strings.TrimSpace(certFile) != "" || strings.TrimSpace(keyFile) != "" || len(certBytes) > 0 || len(keyBytes) > 0 {
							validCerts = append(validCerts, c)
						}
					}
				}
				if len(validCerts) > 0 {
					tlsSettings["certificates"] = validCerts
				} else {
					delete(tlsSettings, "certificates")
				}
			}
			delete(tlsSettings, "settings")
			delete(tlsSettings, "echConfigList")
			delete(tlsSettings, "echForceQuery")
		}
		if realitySettings, ok := stream["realitySettings"].(map[string]interface{}); ok {
			delete(realitySettings, "settings")
			if target, ok := realitySettings["target"].(string); ok && target != "" {
				if _, hasDest := realitySettings["dest"]; !hasDest {
					realitySettings["dest"] = target
				}
			} else if dest, ok := realitySettings["dest"].(string); ok && dest != "" {
				if _, hasTarget := realitySettings["target"]; !hasTarget {
					realitySettings["target"] = dest
				}
			}
		}
		delete(stream, "externalProxy")
		xray.TakeUDPHop(stream)
		newStream, err := json.MarshalIndent(stream, "", "  ")
		if err != nil {
			return nil, err
		}
		inbound.StreamSettings = string(newStream)
	}

	return inbound.GenXrayInboundConfig(), nil
}

func normalizeInboundStreamSettings(inbound *model.Inbound) error {
	if inbound == nil || strings.TrimSpace(inbound.StreamSettings) == "" {
		return nil
	}
	var stream map[string]interface{}
	if err := json.Unmarshal([]byte(inbound.StreamSettings), &stream); err != nil {
		return err
	}
	NormalizeStreamSettings(stream)
	normalized, err := json.Marshal(stream)
	if err != nil {
		return err
	}
	inbound.StreamSettings = string(normalized)
	return nil
}

func checkInboundForCore(inbound *model.Inbound) error {
	if inbound == nil {
		return common.NewError("nil inbound")
	}
	if inbound.Protocol == model.MTProto || inbound.Protocol == model.AmneziaWG {
		return nil
	}
	return xray.CheckInboundForCore(inbound.GenXrayInboundConfig())
}

func (s *InboundService) GetInboundTags() (string, error) {
	db := database.GetDB()
	var inboundTags []string
	err := db.Model(model.Inbound{}).Select("tag").Find(&inboundTags).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return "", err
	}
	tags, _ := json.Marshal(inboundTags)
	return string(tags), nil
}

func (s *InboundService) MigrationRemoveOrphanedTraffics() {
	db := database.GetDB()
	emails, err := s.getAllEmails()
	if err != nil {
		return
	}
	active := make(map[string]struct{}, len(emails))
	for _, email := range emails {
		active[email] = struct{}{}
	}
	var nodeClientIDs []int
	_ = db.Model(&model.NodeClient{}).Pluck("id", &nodeClientIDs).Error
	activeNodeClients := make(map[int]struct{}, len(nodeClientIDs))
	for _, id := range nodeClientIDs {
		activeNodeClients[id] = struct{}{}
	}

	var traffics []xray.ClientTraffic
	if err := db.Select("id, email, node_client_id").Find(&traffics).Error; err != nil {
		return
	}
	var orphanIDs []int
	for _, t := range traffics {
		if _, ok := active[t.Email]; ok {
			continue
		}
		if t.NodeClientId != nil && *t.NodeClientId > 0 {
			if _, ok := activeNodeClients[*t.NodeClientId]; ok {
				continue
			}
		}
		orphanIDs = append(orphanIDs, t.Id)
	}
	for i := 0; i < len(orphanIDs); i += 500 {
		end := i + 500
		if end > len(orphanIDs) {
			end = len(orphanIDs)
		}
		db.Where("id IN ?", orphanIDs[i:end]).Delete(&xray.ClientTraffic{})
	}
}

func (s *InboundService) AddClientStat(tx *gorm.DB, inboundId int, client *model.Client) error {
	if client == nil || strings.TrimSpace(client.Email) == "" {
		return nil
	}
	email := strings.TrimSpace(client.Email)

	var existing xray.ClientTraffic
	err := tx.Where("inbound_id = ? AND email = ?", inboundId, email).First(&existing).Error
	if err == nil {
		// Existing record found: update limits and configuration without resetting traffic usage (Up/Down)
		return tx.Model(&existing).Updates(map[string]interface{}{
			"total":       client.TotalGB,
			"expiry_time": client.ExpiryTime,
			"enable":      client.Enable,
			"reset":       client.Reset,
		}).Error
	} else if err == gorm.ErrRecordNotFound {
		clientTraffic := xray.ClientTraffic{
			InboundId:  inboundId,
			Email:      email,
			Total:      client.TotalGB,
			ExpiryTime: client.ExpiryTime,
			Enable:     client.Enable,
			Up:         0,
			Down:       0,
			Reset:      client.Reset,
		}
		createErr := tx.Create(&clientTraffic).Error
		if createErr != nil {
			if strings.Contains(strings.ToLower(createErr.Error()), "unique constraint") {
				return tx.Model(&xray.ClientTraffic{}).
					Where("inbound_id = ? AND email = ?", inboundId, email).
					Updates(map[string]interface{}{
						"total":       client.TotalGB,
						"expiry_time": client.ExpiryTime,
						"enable":      client.Enable,
						"reset":       client.Reset,
					}).Error
			}
			return createErr
		}
		return nil
	}
	return err
}

func (s *InboundService) UpdateClientStat(tx *gorm.DB, email string, client *model.Client) error {
	result := tx.Model(xray.ClientTraffic{}).
		Where("LOWER(email) = LOWER(?)", email).
		Updates(map[string]interface{}{
			"enable":      client.Enable,
			"email":       client.Email,
			"total":       client.TotalGB,
			"expiry_time": client.ExpiryTime,
			"reset":       client.Reset,
		})
	err := result.Error
	return err
}

func (s *InboundService) UpdateClientIPs(tx *gorm.DB, oldEmail string, newEmail string) error {
	return tx.Model(model.InboundClientIps{}).Where("client_email = ?", oldEmail).Update("client_email", newEmail).Error
}

func (s *InboundService) DelClientStat(tx *gorm.DB, email string, inboundId ...int) error {
	q := tx.Where("email = ?", email)
	if len(inboundId) > 0 && inboundId[0] > 0 {
		q = q.Where("inbound_id = ?", inboundId[0])
	}
	return q.Delete(xray.ClientTraffic{}).Error
}

func (s *InboundService) DelClientIPs(tx *gorm.DB, email string) error {
	return tx.Where("client_email = ?", email).Delete(model.InboundClientIps{}).Error
}

func (s *InboundService) GetClientInboundByTrafficID(trafficId int) (traffic *xray.ClientTraffic, inbound *model.Inbound, err error) {
	db := database.GetDB()
	var traffics []*xray.ClientTraffic
	err = db.Model(xray.ClientTraffic{}).Where("id = ?", trafficId).Find(&traffics).Error
	if err != nil {
		logger.Warningf("Error retrieving ClientTraffic with trafficId %d: %v", trafficId, err)
		return nil, nil, err
	}
	if len(traffics) > 0 {
		inbound, err = s.GetInbound(traffics[0].InboundId)
		return traffics[0], inbound, err
	}
	return nil, nil, nil
}

func (s *InboundService) GetClientInboundByEmail(email string) (traffic *xray.ClientTraffic, inbound *model.Inbound, err error) {
	db := database.GetDB()
	var traffics []*xray.ClientTraffic
	err = db.Model(xray.ClientTraffic{}).Where("LOWER(email) = LOWER(?)", email).Find(&traffics).Error
	if err != nil {
		logger.Warningf("Error retrieving ClientTraffic with email %s: %v", email, err)
		return nil, nil, err
	}
	if len(traffics) > 0 {
		inbound, err = s.GetInbound(traffics[0].InboundId)
		return traffics[0], inbound, err
	}
	return nil, nil, nil
}

func (s *InboundService) GetClientByEmail(clientEmail string) (*xray.ClientTraffic, *model.Client, error) {
	traffic, inbound, err := s.GetClientInboundByEmail(clientEmail)
	if err != nil {
		return nil, nil, err
	}
	if inbound == nil {
		return nil, nil, common.NewError("Inbound Not Found For Email:", clientEmail)
	}

	clients, err := s.GetClients(inbound)
	if err != nil {
		return nil, nil, err
	}

	for _, client := range clients {
		if strings.EqualFold(client.Email, clientEmail) {
			return traffic, &client, nil
		}
	}

	return nil, nil, common.NewError("Client Not Found In Inbound For Email:", clientEmail)
}

func (s *InboundService) SetClientTelegramUserID(trafficId int, tgId int64) (bool, error) {
	traffic, inbound, err := s.GetClientInboundByTrafficID(trafficId)
	if err != nil {
		return false, err
	}
	if inbound == nil {
		return false, common.NewError("Inbound Not Found For Traffic ID:", trafficId)
	}

	clientEmail := traffic.Email

	oldClients, err := s.GetClients(inbound)
	if err != nil {
		return false, err
	}

	clientId := ""

	for _, oldClient := range oldClients {
		if strings.EqualFold(oldClient.Email, clientEmail) {
			switch inbound.Protocol {
			case model.Trojan:
				clientId = oldClient.Password
			case model.Shadowsocks:
				clientId = oldClient.Email
			case model.Hysteria:
				clientId = oldClient.Auth
			case model.WireGuard, model.AmneziaWG:
				clientId = oldClient.Email
				if clientId == "" {
					clientId = oldClient.PublicKey
				}
				if clientId == "" {
					clientId = oldClient.ID
				}
			case model.MTProto:
				clientId = oldClient.Email
				if clientId == "" {
					clientId = oldClient.Secret
				}
				if clientId == "" {
					clientId = oldClient.Password
				}
				if clientId == "" {
					clientId = oldClient.ID
				}
			case model.Masque:
				clientId = oldClient.Password
				if clientId == "" {
					clientId = oldClient.Pass
				}
				if clientId == "" {
					clientId = oldClient.ID
				}
			default:
				clientId = oldClient.ID
			}
			break
		}
	}

	if len(clientId) == 0 {
		return false, common.NewError("Client Not Found For Email:", clientEmail)
	}

	var settings map[string]interface{}
	err = json.Unmarshal([]byte(inbound.Settings), &settings)
	if err != nil {
		return false, err
	}
	clients, ok := settings["clients"].([]interface{})
	if !ok {
		clients, ok = settings["peers"].([]interface{})
		if !ok {
			return false, common.NewError("no clients in inbound settings")
		}
	}
	var newClients []interface{}
	for client_index := range clients {
		c, ok := clients[client_index].(map[string]interface{})
		if !ok {
			continue
		}
		if c["email"] == clientEmail {
			c["tgId"] = tgId
			newClients = append(newClients, interface{}(c))
		} else {
			newClients = append(newClients, clients[client_index])
		}
	}
	settings["clients"] = newClients
	delete(settings, "peers")
	modifiedSettings, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return false, err
	}
	inbound.Settings = string(modifiedSettings)
	needRestart, err := s.UpdateInboundClient(inbound, clientId)
	if err == nil {
		if nc, ncErr := s.nodeClientService.GetByEmail(clientEmail); ncErr == nil && nc != nil {
			nc.TgID = tgId
			_, _ = s.nodeClientService.Update(nc)
		}
	}
	return needRestart, err
}

func (s *InboundService) checkIsEnabledByEmail(clientEmail string) (bool, error) {
	_, inbound, err := s.GetClientInboundByEmail(clientEmail)
	if err != nil {
		return false, err
	}
	if inbound == nil {
		return false, common.NewError("Inbound Not Found For Email:", clientEmail)
	}

	clients, err := s.GetClients(inbound)
	if err != nil {
		return false, err
	}

	isEnable := false

	for _, client := range clients {
		if client.Email == clientEmail {
			isEnable = client.Enable
			break
		}
	}

	return isEnable, err
}

func (s *InboundService) ToggleClientEnableByEmail(clientEmail string) (bool, bool, error) {
	_, inbound, err := s.GetClientInboundByEmail(clientEmail)
	if err != nil {
		return false, false, err
	}
	if inbound == nil {
		return false, false, common.NewError("Inbound Not Found For Email:", clientEmail)
	}

	oldClients, err := s.GetClients(inbound)
	if err != nil {
		return false, false, err
	}

	clientId := ""
	clientOldEnabled := false

	for _, oldClient := range oldClients {
		if oldClient.Email == clientEmail {
			if inbound.Protocol == "trojan" {
				clientId = oldClient.Password
			} else if inbound.Protocol == "shadowsocks" {
				clientId = oldClient.Email
			} else if inbound.Protocol == "masque" {
				clientId = oldClient.Password
				if clientId == "" {
					clientId = oldClient.Pass
				}
				if clientId == "" {
					clientId = oldClient.ID
				}
			} else {
				clientId = oldClient.ID
			}
			clientOldEnabled = oldClient.Enable
			break
		}
	}

	if len(clientId) == 0 {
		return false, false, common.NewError("Client Not Found For Email:", clientEmail)
	}

	var settings map[string]interface{}
	err = json.Unmarshal([]byte(inbound.Settings), &settings)
	if err != nil {
		return false, false, err
	}
	clients, ok := settings["clients"].([]interface{})
	if !ok {
		clients, ok = settings["peers"].([]interface{})
		if !ok {
			return false, false, common.NewError("no clients in inbound settings")
		}
	}
	var newClients []interface{}
	for client_index := range clients {
		c, ok := clients[client_index].(map[string]interface{})
		if !ok {
			continue
		}
		if c["email"] == clientEmail {
			c["enable"] = !clientOldEnabled
			newClients = append(newClients, interface{}(c))
		} else {
			newClients = append(newClients, clients[client_index])
		}
	}
	settings["clients"] = newClients
	delete(settings, "peers")
	modifiedSettings, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return false, false, err
	}
	inbound.Settings = string(modifiedSettings)

	needRestart, err := s.UpdateInboundClient(inbound, clientId)
	if err != nil {
		return false, needRestart, err
	}

	return !clientOldEnabled, needRestart, nil
}

func (s *InboundService) ResetClientIpLimitByEmail(clientEmail string, count int) (bool, error) {
	_, inbound, err := s.GetClientInboundByEmail(clientEmail)
	if err != nil {
		return false, err
	}
	if inbound == nil {
		return false, common.NewError("Inbound Not Found For Email:", clientEmail)
	}

	oldClients, err := s.GetClients(inbound)
	if err != nil {
		return false, err
	}

	clientId := ""

	for _, oldClient := range oldClients {
		if oldClient.Email == clientEmail {
			if inbound.Protocol == "trojan" {
				clientId = oldClient.Password
			} else if inbound.Protocol == "shadowsocks" {
				clientId = oldClient.Email
			} else if inbound.Protocol == "masque" {
				clientId = oldClient.Password
				if clientId == "" {
					clientId = oldClient.Pass
				}
				if clientId == "" {
					clientId = oldClient.ID
				}
			} else {
				clientId = oldClient.ID
			}
			break
		}
	}

	if len(clientId) == 0 {
		return false, common.NewError("Client Not Found For Email:", clientEmail)
	}

	var settings map[string]interface{}
	err = json.Unmarshal([]byte(inbound.Settings), &settings)
	if err != nil {
		return false, err
	}
	clients, ok := settings["clients"].([]interface{})
	if !ok {
		clients, ok = settings["peers"].([]interface{})
		if !ok {
			return false, common.NewError("no clients in inbound settings")
		}
	}
	var newClients []interface{}
	for client_index := range clients {
		c, ok := clients[client_index].(map[string]interface{})
		if !ok {
			continue
		}
		if c["email"] == clientEmail {
			c["limitIp"] = count
			newClients = append(newClients, interface{}(c))
		} else {
			newClients = append(newClients, clients[client_index])
		}
	}
	settings["clients"] = newClients
	delete(settings, "peers")
	modifiedSettings, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return false, err
	}
	inbound.Settings = string(modifiedSettings)
	needRestart, err := s.UpdateInboundClient(inbound, clientId)
	return needRestart, err
}

func (s *InboundService) ResetClientExpiryTimeByEmail(clientEmail string, expiry_time int64) (bool, error) {
	_, inbound, err := s.GetClientInboundByEmail(clientEmail)
	if err != nil {
		return false, err
	}
	if inbound == nil {
		return false, common.NewError("Inbound Not Found For Email:", clientEmail)
	}

	oldClients, err := s.GetClients(inbound)
	if err != nil {
		return false, err
	}

	clientId := ""

	for _, oldClient := range oldClients {
		if oldClient.Email == clientEmail {
			if inbound.Protocol == "trojan" {
				clientId = oldClient.Password
			} else if inbound.Protocol == "shadowsocks" {
				clientId = oldClient.Email
			} else if inbound.Protocol == "masque" {
				clientId = oldClient.Password
				if clientId == "" {
					clientId = oldClient.Pass
				}
				if clientId == "" {
					clientId = oldClient.ID
				}
			} else {
				clientId = oldClient.ID
			}
			break
		}
	}

	if len(clientId) == 0 {
		return false, common.NewError("Client Not Found For Email:", clientEmail)
	}

	var settings map[string]interface{}
	err = json.Unmarshal([]byte(inbound.Settings), &settings)
	if err != nil {
		return false, err
	}
	clients, ok := settings["clients"].([]interface{})
	if !ok {
		clients, ok = settings["peers"].([]interface{})
		if !ok {
			return false, common.NewError("no clients in inbound settings")
		}
	}
	var newClients []interface{}
	for client_index := range clients {
		c, ok := clients[client_index].(map[string]interface{})
		if !ok {
			continue
		}
		if c["email"] == clientEmail {
			c["expiryTime"] = expiry_time
			newClients = append(newClients, interface{}(c))
		} else {
			newClients = append(newClients, clients[client_index])
		}
	}
	settings["clients"] = newClients
	delete(settings, "peers")
	modifiedSettings, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return false, err
	}
	inbound.Settings = string(modifiedSettings)
	needRestart, err := s.UpdateInboundClient(inbound, clientId)
	return needRestart, err
}

func (s *InboundService) ResetClientTrafficLimitByEmail(clientEmail string, totalGB int) (bool, error) {
	if totalGB < 0 {
		return false, common.NewError("totalGB must be >= 0")
	}
	_, inbound, err := s.GetClientInboundByEmail(clientEmail)
	if err != nil {
		return false, err
	}
	if inbound == nil {
		return false, common.NewError("Inbound Not Found For Email:", clientEmail)
	}

	oldClients, err := s.GetClients(inbound)
	if err != nil {
		return false, err
	}

	clientId := ""

	for _, oldClient := range oldClients {
		if oldClient.Email == clientEmail {
			if inbound.Protocol == "trojan" {
				clientId = oldClient.Password
			} else if inbound.Protocol == "shadowsocks" {
				clientId = oldClient.Email
			} else if inbound.Protocol == "masque" {
				clientId = oldClient.Password
				if clientId == "" {
					clientId = oldClient.Pass
				}
				if clientId == "" {
					clientId = oldClient.ID
				}
			} else {
				clientId = oldClient.ID
			}
			break
		}
	}

	if len(clientId) == 0 {
		return false, common.NewError("Client Not Found For Email:", clientEmail)
	}

	var settings map[string]interface{}
	err = json.Unmarshal([]byte(inbound.Settings), &settings)
	if err != nil {
		return false, err
	}
	clients, ok := settings["clients"].([]interface{})
	if !ok {
		clients, ok = settings["peers"].([]interface{})
		if !ok {
			return false, common.NewError("no clients in inbound settings")
		}
	}
	var newClients []interface{}
	for client_index := range clients {
		c, ok := clients[client_index].(map[string]interface{})
		if !ok {
			continue
		}
		if c["email"] == clientEmail {
			c["totalGB"] = int64(totalGB) * 1024 * 1024 * 1024
			newClients = append(newClients, interface{}(c))
		} else {
			newClients = append(newClients, clients[client_index])
		}
	}
	settings["clients"] = newClients
	delete(settings, "peers")
	modifiedSettings, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return false, err
	}
	inbound.Settings = string(modifiedSettings)
	needRestart, err := s.UpdateInboundClient(inbound, clientId)
	return needRestart, err
}

func (s *InboundService) ResetClientTrafficByEmail(clientEmail string) error {
	needRestart, err := s.ResetClientTraffic(0, clientEmail)
	if needRestart {
		isNeedXrayRestart.Store(true)
	}
	return err
}

func (s *InboundService) ResetClientTraffic(id int, clientEmail string) (bool, error) {
	nodeClientOpMutex.Lock()
	defer nodeClientOpMutex.Unlock()

	db := database.GetDB()
	needRestart := false

	// First check if email belongs to a NodeClient
	var nc model.NodeClient
	if err := db.Where("LOWER(email) = LOWER(?)", clientEmail).First(&nc).Error; err == nil && nc.Id > 0 {
		return s.nodeClientService.resetTrafficUnlocked(nc.Id)
	}

	traffic, err := s.GetClientTrafficByEmail(clientEmail)
	if err != nil {
		return false, err
	}
	if traffic == nil {
		return false, fmt.Errorf("client traffic record not found for email %s", clientEmail)
	}

	if traffic.NodeClientId != nil && *traffic.NodeClientId > 0 {
		return s.nodeClientService.resetTrafficUnlocked(*traffic.NodeClientId)
	}

	inboundId := id
	if inboundId <= 0 && traffic.InboundId > 0 {
		inboundId = traffic.InboundId
	}

	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	traffic.Up = 0
	traffic.Down = 0
	traffic.Enable = true
	if err := tx.Save(traffic).Error; err != nil {
		tx.Rollback()
		return false, err
	}

	if err := tx.Commit().Error; err != nil {
		return false, err
	}

	if inboundId > 0 {
		inbound, err := s.GetInbound(inboundId)
		if err == nil {
			hs := NewHotSyncSession()
			if isNonXraySidecarProtocol(inbound.Protocol) {
				if inbound.NodeId > 0 {
					hs.MarkNodeDirty(inbound.NodeId)
				} else {
					hs.MarkLocalRestart()
				}
			} else {
				clients, err := s.GetClients(inbound)
				if err == nil {
					for _, client := range clients {
						if strings.EqualFold(client.Email, clientEmail) {
							userMap, ok := BuildClientUserMap(inbound, &client)
							if !ok {
								if inbound.NodeId > 0 {
									hs.MarkNodeDirty(inbound.NodeId)
								} else {
									hs.MarkLocalRestart()
								}
							} else {
								hs.AddRawUser(inbound, userMap, client.Email)
							}
							break
						}
					}
				}
			}
			needRestart = hs.Flush()
		}
	}

	return needRestart, nil
}

func (s *InboundService) ResetAllClientTraffics(id int) error {
	nodeClientOpMutex.Lock()
	defer nodeClientOpMutex.Unlock()

	db := database.GetDB()
	whereText := "inbound_id "
	if id == -1 {
		whereText += " > ?"
	} else {
		whereText += " = ?"
	}

	err := database.ExecWithRetry(5, func() error {
		tx := db.Begin()
		defer func() {
			if r := recover(); r != nil {
				tx.Rollback()
			}
		}()

		if err := tx.Model(xray.ClientTraffic{}).
			Where(whereText, id).
			Updates(map[string]interface{}{"enable": true, "up": 0, "down": 0}).Error; err != nil {
			tx.Rollback()
			return err
		}

		if id == -1 {
			_ = tx.Model(&model.NodeClient{}).Where("1=1").Update("enable", true).Error
		} else {
			var ncIds []int
			tx.Table("node_client_links").Where("inbound_id = ?", id).Pluck("node_client_id", &ncIds)
			if len(ncIds) > 0 {
				_ = tx.Model(&model.NodeClient{}).Where("id IN ?", ncIds).Update("enable", true).Error
			}
		}

		return tx.Commit().Error
	})
	if err == nil {
		if id == -1 {
			go SyncAllEnabledNodes(false)
		} else if id > 0 {
			if inbound, ibErr := s.GetInbound(id); ibErr == nil && inbound != nil && inbound.NodeId > 0 {
				go func(nid int) {
					_ = SyncNode(nid, false)
				}(inbound.NodeId)
			}
		}
	}
	return err
}

func (s *InboundService) ResetAllTraffics() error {
	nodeClientOpMutex.Lock()
	defer nodeClientOpMutex.Unlock()

	db := database.GetDB()
	return database.ExecWithRetry(5, func() error {
		return db.Model(model.Inbound{}).
			Where("user_id >= ?", 0).
			Updates(map[string]interface{}{"up": 0, "down": 0}).Error
	})
}

func (s *InboundService) DelDepletedClients(id int) (err error) {
	nodeClientOpMutex.Lock()
	defer nodeClientOpMutex.Unlock()

	db := database.GetDB()

	// If deleting all depleted clients, also clean node clients
	if id < 0 {
		_, _ = s.nodeClientService.deleteDepletedUnlocked()
	}

	whereText := "reset = 0 and inbound_id "
	if id < 0 {
		whereText += "> ?"
	} else {
		whereText += "= ?"
	}

	now := time.Now().Unix() * 1000
	var depletedTraffics []xray.ClientTraffic
	err = db.Model(xray.ClientTraffic{}).
		Where(whereText+" and ((expiry_time > 0 and expiry_time <= ?) OR (total > 0 and (up + down) >= total))", id, now).
		Find(&depletedTraffics).Error
	if err != nil {
		return err
	}

	inboundEmails := make(map[int][]string)
	for _, ct := range depletedTraffics {
		inboundEmails[ct.InboundId] = append(inboundEmails[ct.InboundId], ct.Email)
	}

	hs := NewHotSyncSession()
	for inboundId, emails := range inboundEmails {
		oldInbound, err := s.GetInbound(inboundId)
		if err != nil || oldInbound == nil {
			continue
		}
		var oldSettings map[string]interface{}
		if err = json.Unmarshal([]byte(oldInbound.Settings), &oldSettings); err != nil {
			continue
		}

		rawClients, ok := oldSettings["clients"].([]interface{})
		if !ok {
			rawClients, _ = oldSettings["peers"].([]interface{})
		}
		var newClients []interface{}
		emailSet := make(map[string]bool, len(emails))
		for _, e := range emails {
			emailSet[strings.ToLower(e)] = true
		}

		for _, client := range rawClients {
			c, isMap := client.(map[string]interface{})
			if isMap {
				cEmail, _ := c["email"].(string)
				if emailSet[strings.ToLower(cEmail)] {
					continue
				}
			}
			newClients = append(newClients, client)
		}

		if _, ok := oldSettings["clients"]; ok {
			oldSettings["clients"] = newClients
		} else {
			oldSettings["peers"] = newClients
		}

		if newSettings, err := json.MarshalIndent(oldSettings, "", "  "); err == nil {
			oldInbound.Settings = string(newSettings)
			_ = db.Save(oldInbound).Error
		}

		for _, email := range emails {
			_ = s.DelClientIPs(db, email)
			s.removeNodeClientForInbound(db, email, inboundId)
			if oldInbound.NodeId > 0 {
				hs.RemoveUser(oldInbound, email)
			}
		}
	}

	_ = db.Where(whereText+" and ((expiry_time > 0 and expiry_time <= ?) OR (total > 0 and (up + down) >= total))", id, now).
		Delete(xray.ClientTraffic{}).Error

	_ = hs.Flush()
	return nil
}

func (s *InboundService) GetDepletedClients() ([]string, error) {
	db := database.GetDB()
	tx := db.Begin()
	defer func() {
		if err := recover(); err != nil {
			tx.Rollback()
		} else {
			tx.Commit()
		}
	}()

	now := time.Now().Unix() * 1000
	var depletedClients []xray.ClientTraffic
	err := db.Model(xray.ClientTraffic{}).
		Where("reset = 0 and ((expiry_time > 0 and expiry_time <= ?) or (total > 0 and (up + down) >= total))", now).
		Select("inbound_id, GROUP_CONCAT(email) as email").
		Group("inbound_id").
		Find(&depletedClients).Error
	if err != nil {
		return nil, err
	}

	var emails []string
	for _, depletedClient := range depletedClients {
		emails = append(emails, strings.Split(depletedClient.Email, ",")...)
	}

	return emails, nil
}

func (s *InboundService) GetDisabledClients() ([]string, error) {
	db := database.GetDB()
	var inbounds []*model.Inbound
	err := db.Model(model.Inbound{}).Find(&inbounds).Error
	if err != nil {
		return nil, err
	}

	var emails []string
	for _, inbound := range inbounds {
		clients, err := s.GetClients(inbound)
		if err != nil {
			continue
		}
		for _, client := range clients {
			if !client.Enable && client.Email != "" {
				emails = append(emails, client.Email)
			}
		}
	}
	return emails, nil
}

func (s *InboundService) GetClientTrafficTgBot(tgId int64) ([]*xray.ClientTraffic, error) {
	db := database.GetDB()
	var inbounds []*model.Inbound

	// Retrieve inbounds where settings contain the given tgId (with or without space)
	err := db.Model(model.Inbound{}).Where("settings LIKE ? OR settings LIKE ?", fmt.Sprintf(`%%"tgId": %d%%`, tgId), fmt.Sprintf(`%%"tgId":%d%%`, tgId)).Find(&inbounds).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		logger.Errorf("Error retrieving inbounds with tgId %d: %v", tgId, err)
		return nil, err
	}

	emailMap := make(map[string]struct{})
	for _, inbound := range inbounds {
		clients, err := s.GetClients(inbound)
		if err != nil {
			logger.Errorf("Error retrieving clients for inbound %d: %v", inbound.Id, err)
			continue
		}
		for _, client := range clients {
			if client.TgID == tgId && client.Email != "" {
				emailMap[client.Email] = struct{}{}
			}
		}
	}

	var ncEmails []string
	if err := db.Model(&model.NodeClient{}).Where("tg_id = ?", tgId).Pluck("email", &ncEmails).Error; err == nil {
		for _, e := range ncEmails {
			if e != "" {
				emailMap[e] = struct{}{}
			}
		}
	}

	var emails []string
	for e := range emailMap {
		emails = append(emails, e)
	}

	if len(emails) == 0 {
		return nil, nil
	}

	var traffics []*xray.ClientTraffic
	err = db.Model(xray.ClientTraffic{}).Where("email IN ?", emails).Find(&traffics).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			logger.Warning("No ClientTraffic records found for emails:", emails)
			return nil, nil
		}
		logger.Errorf("Error retrieving ClientTraffic for emails %v: %v", emails, err)
		return nil, err
	}

	return traffics, nil
}

func (s *InboundService) GetClientTrafficByEmail(email string) (traffic *xray.ClientTraffic, err error) {
	db := database.GetDB()
	var traffics []*xray.ClientTraffic

	err = db.Model(xray.ClientTraffic{}).Where("LOWER(email) = LOWER(?)", email).Find(&traffics).Error
	if err != nil {
		logger.Warningf("Error retrieving ClientTraffic with email %s: %v", email, err)
		return nil, err
	}
	if len(traffics) > 0 {
		return traffics[0], nil
	}

	return nil, nil
}

func (s *InboundService) UpdateClientTrafficByEmail(email string, upload int64, download int64) error {
	nodeClientOpMutex.Lock()
	defer nodeClientOpMutex.Unlock()

	db := database.GetDB()

	var ct xray.ClientTraffic
	if err := db.Where("LOWER(email) = LOWER(?)", email).First(&ct).Error; err != nil {
		return err
	}

	now := time.Now().Unix() * 1000
	totalUsed := upload + download
	newEnable := ct.Enable
	isExpired := ct.ExpiryTime > 0 && ct.ExpiryTime <= now
	isDepleted := ct.Total > 0 && totalUsed >= ct.Total

	if isExpired || isDepleted {
		newEnable = false
	} else if !ct.Enable && !isExpired && !isDepleted {
		newEnable = true
	}

	updates := map[string]any{
		"up":     upload,
		"down":   download,
		"enable": newEnable,
	}

	if ct.NodeClientId != nil && *ct.NodeClientId > 0 {
		var nc model.NodeClient
		if db.First(&nc, *ct.NodeClientId).Error == nil {
			isExpired = nc.ExpiryTime > 0 && nc.ExpiryTime <= now
			isDepleted = nc.TotalGB > 0 && totalUsed >= nc.TotalGB
			if !nc.Enable || isExpired || isDepleted {
				newEnable = false
			} else {
				newEnable = true
			}
			updates["enable"] = newEnable
		}

		err := db.Model(&xray.ClientTraffic{}).
			Where("node_client_id = ? OR LOWER(email) = LOWER(?)", *ct.NodeClientId, email).
			Updates(updates).Error
		if err != nil {
			return err
		}

		if ct.Enable != newEnable && nc.Id > 0 {
			hs := NewHotSyncSession()
			links, _ := s.nodeClientService.GetLinks(*ct.NodeClientId)
			for _, l := range links {
				var inbound model.Inbound
				if db.First(&inbound, l.InboundId).Error == nil {
					if newEnable {
						flow := l.Flow
						if flow == "" {
							flow = nc.Flow
						}
						hs.AddNodeClient(&inbound, &nc, flow)
					} else {
						hs.RemoveUser(&inbound, nc.Email)
					}
				}
			}
			_ = hs.Flush()
		}
		return nil
	}

	result := db.Model(xray.ClientTraffic{}).
		Where("LOWER(email) = LOWER(?)", email).
		Updates(updates)

	err := result.Error
	if err != nil {
		logger.Warningf("Error updating ClientTraffic with email %s: %v", email, err)
		return err
	}

	if ct.Enable != newEnable && ct.InboundId > 0 {
		inbound, err := s.GetInbound(ct.InboundId)
		if err == nil {
			hs := NewHotSyncSession()
			if newEnable {
				clients, err := s.GetClients(inbound)
				if err == nil {
					for _, client := range clients {
						if strings.EqualFold(client.Email, email) && client.Enable {
							userMap, ok := BuildClientUserMap(inbound, &client)
							if !ok {
								if inbound.NodeId > 0 {
									hs.MarkNodeDirty(inbound.NodeId)
								} else {
									hs.MarkLocalRestart()
								}
							} else {
								hs.AddRawUser(inbound, userMap, client.Email)
							}
							break
						}
					}
				}
			} else {
				hs.RemoveUser(inbound, email)
			}
			_ = hs.Flush()
		}
	}

	return nil
}

func (s *InboundService) GetClientTrafficByID(id string) ([]xray.ClientTraffic, error) {
	db := database.GetDB()
	var inbounds []model.Inbound
	if err := db.Model(&model.Inbound{}).Select("settings").Find(&inbounds).Error; err != nil {
		logger.Debug(err)
		return nil, err
	}
	var emails []string
	seen := make(map[string]struct{})
	for _, ib := range inbounds {
		for _, c := range extractInboundSettingMaps(ib.Settings) {
			cid, _ := c["id"].(string)
			email, _ := c["email"].(string)
			if cid == id && email != "" {
				if _, exists := seen[email]; !exists {
					seen[email] = struct{}{}
					emails = append(emails, email)
				}
			}
		}
	}
	if len(emails) == 0 {
		return []xray.ClientTraffic{}, nil
	}
	var traffics []xray.ClientTraffic
	err := db.Model(xray.ClientTraffic{}).Where("email IN ?", emails).Find(&traffics).Error
	if err != nil {
		logger.Debug(err)
		return nil, err
	}
	return traffics, nil
}

func (s *InboundService) SearchClientTraffic(query string) (traffic *xray.ClientTraffic, err error) {
	db := database.GetDB()
	inbound := &model.Inbound{}
	traffic = &xray.ClientTraffic{}

	// Search for inbound settings that contain the query
	err = db.Model(model.Inbound{}).Where("settings LIKE ?", "%\""+query+"\"%").First(inbound).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			logger.Warningf("Inbound settings containing query %s not found: %v", query, err)
			return nil, err
		}
		logger.Errorf("Error searching for inbound settings with query %s: %v", query, err)
		return nil, err
	}

	traffic.InboundId = inbound.Id

	// Unmarshal settings to get clients
	settings := map[string][]model.Client{}
	if err := json.Unmarshal([]byte(inbound.Settings), &settings); err != nil {
		logger.Errorf("Error unmarshalling inbound settings for inbound ID %d: %v", inbound.Id, err)
		return nil, err
	}

	clients := settings["clients"]
	for _, client := range clients {
		if (client.ID == query || client.Password == query) && client.Email != "" {
			traffic.Email = client.Email
			break
		}
	}

	if traffic.Email == "" {
		logger.Warningf("No client found with query %s in inbound ID %d", query, inbound.Id)
		return nil, gorm.ErrRecordNotFound
	}

	// Retrieve ClientTraffic based on the found email
	err = db.Model(xray.ClientTraffic{}).Where("email = ?", traffic.Email).First(traffic).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			logger.Warningf("ClientTraffic for email %s not found: %v", traffic.Email, err)
			return nil, err
		}
		logger.Errorf("Error retrieving ClientTraffic for email %s: %v", traffic.Email, err)
		return nil, err
	}

	return traffic, nil
}

func (s *InboundService) GetInboundClientIps(clientEmail string) (string, error) {
	db := database.GetDB()
	InboundClientIps := &model.InboundClientIps{}
	err := db.Model(model.InboundClientIps{}).Where("client_email = ?", clientEmail).First(InboundClientIps).Error
	if err != nil {
		return "", err
	}
	return InboundClientIps.Ips, nil
}

func (s *InboundService) ClearClientIps(clientEmail string) error {
	db := database.GetDB()

	result := db.Model(model.InboundClientIps{}).
		Where("client_email = ?", clientEmail).
		Update("ips", "")
	err := result.Error
	if err != nil {
		return err
	}
	return nil
}

func (s *InboundService) SearchInbounds(query string) ([]*model.Inbound, error) {
	db := database.GetDB()
	var inbounds []*model.Inbound
	err := db.Model(model.Inbound{}).Preload("ClientStats").Where("remark like ?", "%"+query+"%").Find(&inbounds).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, err
	}
	return inbounds, nil
}

func (s *InboundService) MigrationRequirements() {
	db := database.GetDB()
	tx := db.Begin()
	var err error
	defer func() {
		if err == nil {
			tx.Commit()
			if !database.IsPostgres() {
				if dbErr := db.Exec(`VACUUM "main"`).Error; dbErr != nil {
					logger.Warningf("VACUUM failed: %v", dbErr)
				}
			}
		} else {
			tx.Rollback()
		}
	}()

	// Fix inbounds based problems
	var inbounds []*model.Inbound
	err = tx.Model(model.Inbound{}).Where("protocol IN (?)", []string{"vmess", "vless", "trojan"}).Find(&inbounds).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return
	}
	for inbound_index := range inbounds {
		settings := map[string]interface{}{}
		json.Unmarshal([]byte(inbounds[inbound_index].Settings), &settings)
		clients, ok := settings["clients"].([]interface{})
		if ok {
			// Fix Client configuration problems
			var newClients []interface{}
			for client_index := range clients {
				c := clients[client_index].(map[string]interface{})

				// Add email='' if it is not exists
				if _, ok := c["email"]; !ok {
					c["email"] = ""
				}

				// Convert string tgId to int64
				if _, ok := c["tgId"]; ok {
					var tgId interface{} = c["tgId"]
					if tgIdStr, ok2 := tgId.(string); ok2 {
						tgIdInt64, err := strconv.ParseInt(strings.ReplaceAll(tgIdStr, " ", ""), 10, 64)
						if err == nil {
							c["tgId"] = tgIdInt64
						}
					}
				}

				// Remove "flow": "xtls-rprx-direct"
				if _, ok := c["flow"]; ok {
					if c["flow"] == "xtls-rprx-direct" {
						c["flow"] = ""
					}
				}
				newClients = append(newClients, interface{}(c))
			}
			settings["clients"] = newClients
			modifiedSettings, err := json.MarshalIndent(settings, "", "  ")
			if err != nil {
				return
			}

			inbounds[inbound_index].Settings = string(modifiedSettings)
		}

		// Add client traffic row for all clients which has email
		modelClients, err := s.GetClients(inbounds[inbound_index])
		if err != nil {
			return
		}
		for _, modelClient := range modelClients {
			if len(modelClient.Email) > 0 {
				var count int64
				tx.Model(xray.ClientTraffic{}).Where("email = ?", modelClient.Email).Count(&count)
				if count == 0 {
					s.AddClientStat(tx, inbounds[inbound_index].Id, &modelClient)
				}
			}
		}
	}
	tx.Save(inbounds)

	// Remove orphaned traffics
	tx.Where("inbound_id = 0").Delete(xray.ClientTraffic{})

	// Migrate legacy WireGuard inbounds with "peers" under "clients"
	var wgInbounds []*model.Inbound
	err = tx.Model(model.Inbound{}).Where("protocol = ?", string(model.WireGuard)).Find(&wgInbounds).Error
	if err == nil {
		allEmails, _ := s.getAllEmails()
		for _, inbound := range wgInbounds {
			settings := map[string]interface{}{}
			if json.Unmarshal([]byte(inbound.Settings), &settings) != nil {
				continue
			}
			if _, done := settings["clients"]; done {
				continue
			}
			peers, ok := settings["peers"].([]interface{})
			if !ok {
				continue
			}

			for index, peer := range peers {
				p, ok := peer.(map[string]interface{})
				if !ok {
					continue
				}
				email, _ := p["email"].(string)
				if email == "" {
					baseEmail := fmt.Sprintf("%s-peer%d", inbound.Tag, index+1)
					candidate := baseEmail
					for suffix := 2; s.contains(allEmails, candidate); suffix++ {
						candidate = fmt.Sprintf("%s-%d", baseEmail, suffix)
					}
					email = candidate
					p["email"] = email
					allEmails = append(allEmails, email)
				}
				if _, ok := p["enable"]; !ok { p["enable"] = true }
				if _, ok := p["totalGB"]; !ok { p["totalGB"] = 0 }
				if _, ok := p["expiryTime"]; !ok { p["expiryTime"] = 0 }
				if _, ok := p["limitIp"]; !ok { p["limitIp"] = 0 }
				if _, ok := p["reset"]; !ok { p["reset"] = 0 }
			}

			settings["clients"] = peers
			delete(settings, "peers")

			if modified, err := json.MarshalIndent(settings, "", "  "); err == nil {
				inbound.Settings = string(modified)
				tx.Model(model.Inbound{}).Where("id = ?", inbound.Id).Update("settings", inbound.Settings)
				if modelClients, err := s.GetClients(inbound); err == nil {
					for _, mc := range modelClients {
						if len(mc.Email) > 0 {
							var count int64
							tx.Model(xray.ClientTraffic{}).Where("email = ?", mc.Email).Count(&count)
							if count == 0 {
								s.AddClientStat(tx, inbound.Id, &mc)
							}
						}
					}
				}
			}
		}
	}

	// Migrate old MultiDomain to External Proxy
	var streamInbounds []model.Inbound
	err = tx.Model(&model.Inbound{}).
		Select("id, port, stream_settings").
		Where("protocol IN ?", []string{"vmess", "vless", "trojan"}).
		Find(&streamInbounds).Error
	if err != nil {
		return
	}

	for _, ep := range streamInbounds {
		if strings.TrimSpace(ep.StreamSettings) == "" {
			continue
		}
		var stream map[string]interface{}
		if err := json.Unmarshal([]byte(ep.StreamSettings), &stream); err != nil || stream == nil {
			continue
		}
		sec, _ := stream["security"].(string)
		if sec != "tls" {
			continue
		}
		tlsSettings, ok := stream["tlsSettings"].(map[string]interface{})
		if !ok {
			continue
		}
		settings, ok := tlsSettings["settings"].(map[string]interface{})
		if !ok || settings["domains"] == nil {
			continue
		}
		if domains, ok := settings["domains"].([]interface{}); ok {
			for _, domain := range domains {
				if domainMap, ok := domain.(map[string]interface{}); ok {
					domainMap["forceTls"] = "same"
					domainMap["port"] = ep.Port
					if domStr, ok := domainMap["domain"].(string); ok {
						domainMap["dest"] = domStr
					} else {
						domainMap["dest"] = fmt.Sprint(domainMap["domain"])
					}
					delete(domainMap, "domain")
				}
			}
		}
		reverses := settings["domains"]
		delete(settings, "domains")
		stream["externalProxy"] = reverses
		newStream, _ := json.MarshalIndent(stream, " ", "  ")
		tx.Model(model.Inbound{}).Where("id = ?", ep.Id).Update("stream_settings", string(newStream))
	}

	err = tx.Exec("UPDATE inbounds SET tag = REPLACE(tag, ?, ?) WHERE tag LIKE ?", "0.0.0.0:", "", "%0.0.0.0:%").Error
	if err != nil {
		return
	}
}

func (s *InboundService) MigrateDB() {
	s.MigrationRequirements()
	s.MigrationRemoveOrphanedTraffics()
}

func (s *InboundService) GetOnlineClients() []string {
	var local []string
	if p != nil {
		local = p.GetOnlineClients()
	}
	remote := GetRemoteOnlineClients()
	if len(remote) == 0 {
		return local
	}
	if len(local) == 0 {
		return remote
	}
	seen := make(map[string]struct{}, len(local)+len(remote))
	merged := make([]string, 0, len(local)+len(remote))
	for _, email := range local {
		if email == "" {
			continue
		}
		if _, ok := seen[email]; !ok {
			seen[email] = struct{}{}
			merged = append(merged, email)
		}
	}
	for _, email := range remote {
		if email == "" {
			continue
		}
		if _, ok := seen[email]; !ok {
			seen[email] = struct{}{}
			merged = append(merged, email)
		}
	}
	return merged
}

func (s *InboundService) DelInboundClientByEmail(inboundId int, email string) (bool, error) {
	nodeClientOpMutex.Lock()
	defer nodeClientOpMutex.Unlock()

	oldInbound, err := s.GetInbound(inboundId)
	if err != nil {
		logger.Error("Load Old Data Error")
		return false, err
	}

	var settings map[string]any
	if err := json.Unmarshal([]byte(oldInbound.Settings), &settings); err != nil {
		return false, err
	}

	interfaceClients, ok := settings["clients"].([]any)
	if !ok {
		return false, common.NewError("invalid clients format in inbound settings")
	}

	var newClients []any
	needApiDel := false
	found := false

	for _, client := range interfaceClients {
		c, ok := client.(map[string]any)
		if !ok {
			continue
		}
		if cEmail, ok := c["email"].(string); ok && cEmail == email {
			// matched client, drop it
			found = true
			needApiDel, _ = c["enable"].(bool)
		} else {
			newClients = append(newClients, client)
		}
	}

	if !found {
		return false, common.NewError(fmt.Sprintf("client with email %s not found", email))
	}
	if len(newClients) == 0 {
		return false, common.NewError("no client remained in Inbound")
	}

	settings["clients"] = newClients
	newSettings, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return false, err
	}

	oldInbound.Settings = string(newSettings)

	db := database.GetDB()

	// remove IP bindings & stats
	err = database.ExecWithRetry(5, func() error {
		if err := s.DelClientIPs(db, email); err != nil {
			return err
		}
		if len(email) > 0 {
			if err := s.DelClientStat(db, email, inboundId); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		logger.Error("Error in delete client IPs/stats:", err)
		return false, err
	}

	needRestart := false

	// remove stats too
	if len(email) > 0 {
		if needApiDel {
			hs := NewHotSyncSession()
			hs.RemoveUser(oldInbound, email)
			needRestart = hs.Flush()
		}

		// Remove NodeClient / NodeClientLink so the client disappears from the panel.
		s.removeNodeClientForInbound(db, email, inboundId)
	}

	err = database.ExecWithRetry(5, func() error {
		return db.Save(oldInbound).Error
	})
	return needRestart, err
}
