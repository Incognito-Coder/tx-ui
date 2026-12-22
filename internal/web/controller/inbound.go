package controller

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"x-ui/internal/database"
	"x-ui/internal/database/model"
	"x-ui/internal/web/service"
	"x-ui/internal/web/session"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type InboundController struct {
	inboundService service.InboundService
	xrayService    service.XrayService
}

func NewInboundController(g *gin.RouterGroup) *InboundController {
	a := &InboundController{}
	a.initRouter(g)
	return a
}

func (a *InboundController) initRouter(g *gin.RouterGroup) {
	g.GET("/list", a.getInbounds)
	g.GET("/get/:id", a.getInbound)
	g.GET("/getClientTraffics/:email", a.getClientTraffics)
	g.GET("/getClientTrafficsById/:id", a.getClientTrafficsById)
	g.POST("/updateClientTraffic/:email", a.updateClientTraffic)
	g.POST("/add", a.addInbound)
	g.POST("/del/:id", a.delInbound)
	g.POST("/update/:id", a.updateInbound)
	g.POST("/clientIps/:email", a.getClientIps)
	g.POST("/clearClientIps/:email", a.clearClientIps)
	g.POST("/addClient", a.addInboundClient)
	g.POST("/:id/delClient/:clientId", a.delInboundClient)
	g.POST("/updateClient/:clientId", a.updateInboundClient)
	g.POST("/:id/resetClientTraffic/:email", a.resetClientTraffic)
	g.POST("/resetAllTraffics", a.resetAllTraffics)
	g.POST("/resetAllClientTraffics/:id", a.resetAllClientTraffics)
	g.POST("/delDepletedClients/:id", a.delDepletedClients)
	g.POST("/:id/delClientByEmail/:email", a.delInboundClientByEmail)
	g.POST("/import", a.importInbound)
	g.POST("/onlines", a.onlines)
	g.POST("/depleted", a.depleted)
	g.POST("/disabled", a.disabled)
	g.POST("/reorder", a.reorderInbounds)
}

func (a *InboundController) grantInboundAccess(c *gin.Context, user *model.User, inboundId int) {
	if user == nil || user.IsAdmin() || user.AllowedInbounds == "*" || user.AllowedInbounds == "" {
		return
	}
	var ids []int
	if jsonErr := json.Unmarshal([]byte(user.AllowedInbounds), &ids); jsonErr == nil {
		ids = append(ids, inboundId)
		b, _ := json.Marshal(ids)
		user.AllowedInbounds = string(b)
	} else {
		user.AllowedInbounds = fmt.Sprintf("%s, %d", user.AllowedInbounds, inboundId)
	}
	database.GetDB().Model(&model.User{}).Where("id = ?", user.Id).Update("allowed_inbounds", user.AllowedInbounds)
	session.SetLoginUser(c, user)
	_ = session.Save(c)
}

func (a *InboundController) canAccessEmail(user *model.User, email string) bool {
	if user == nil {
		return false
	}
	if user.IsAdmin() || user.AllowedInbounds == "*" || user.AllowedInbounds == "" {
		return true
	}
	if ct, err := a.inboundService.GetClientTrafficByEmail(email); err == nil && ct != nil && ct.InboundId > 0 {
		return user.CanAccessInbound(ct.InboundId)
	}
	var inboundIds []int
	if db := database.GetDB(); db != nil {
		_ = db.Table("node_client_links").
			Joins("JOIN node_clients ON node_clients.id = node_client_links.node_client_id").
			Where("node_clients.email = ?", email).
			Pluck("node_client_links.inbound_id", &inboundIds).Error
	}
	for _, ibId := range inboundIds {
		if user.CanAccessInbound(ibId) {
			return true
		}
	}
	return false
}

func (a *InboundController) getInbounds(c *gin.Context) {
	user := requireLoginUser(c)
	if user == nil {
		return
	}
	var inbounds []*model.Inbound
	var err error

	if user.IsAdmin() || user.AllowedInbounds == "*" || user.AllowedInbounds == "" {
		inbounds, err = a.inboundService.GetAllInbounds()
	} else {
		all, e := a.inboundService.GetAllInbounds()
		if e != nil {
			err = e
		} else {
			for _, inb := range all {
				if user.CanAccessInbound(inb.Id) {
					inbounds = append(inbounds, inb)
				}
			}
		}
	}
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			jsonObj(c, []*model.Inbound{}, nil)
			return
		}
		jsonMsg(c, I18nWeb(c, "pages.inbounds.toasts.obtain"), err)
		return
	}
	if inbounds == nil {
		inbounds = []*model.Inbound{}
	}
	jsonObj(c, inbounds, nil)
}

func (a *InboundController) getInbound(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		jsonMsg(c, I18nWeb(c, "get"), err)
		return
	}
	user := requireLoginUser(c)
	if user == nil {
		return
	}
	if !user.IsAdmin() && !user.CanAccessInbound(id) {
		pureJsonMsg(c, http.StatusForbidden, false, "Access denied to this inbound")
		return
	}
	inbound, err := a.inboundService.GetInbound(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			jsonObj(c, nil, nil)
			return
		}
		jsonMsg(c, I18nWeb(c, "pages.inbounds.toasts.obtain"), err)
		return
	}
	jsonObj(c, inbound, nil)
}

func (a *InboundController) getClientTraffics(c *gin.Context) {
	user := requireLoginUser(c)
	if user == nil {
		return
	}
	email := c.Param("email")
	if !a.canAccessEmail(user, email) {
		pureJsonMsg(c, http.StatusForbidden, false, "Access denied to this client")
		return
	}
	clientTraffics, err := a.inboundService.GetClientTrafficByEmail(email)
	if err != nil {
		jsonMsg(c, "Error getting traffics", err)
		return
	}
	jsonObj(c, clientTraffics, nil)
}

func (a *InboundController) getClientTrafficsById(c *gin.Context) {
	user := requireLoginUser(c)
	if user == nil {
		return
	}
	id := c.Param("id")
	clientTraffics, err := a.inboundService.GetClientTrafficByID(id)
	if err != nil {
		jsonMsg(c, "Error getting traffics", err)
		return
	}
	if !user.IsAdmin() && user.AllowedInbounds != "*" && user.AllowedInbounds != "" {
		filtered := clientTraffics[:0]
		for _, ct := range clientTraffics {
			if user.CanAccessInbound(ct.InboundId) {
				filtered = append(filtered, ct)
			}
		}
		clientTraffics = filtered
	}
	jsonObj(c, clientTraffics, nil)
}

func (a *InboundController) addInbound(c *gin.Context) {
	user := requireStaffWrite(c, "inbounds:create", 0, "Permission denied: cannot create inbounds")
	if user == nil {
		return
	}
	inbound := &model.Inbound{}
	err := c.ShouldBind(inbound)
	if err != nil {
		jsonMsg(c, I18nWeb(c, "pages.inbounds.create"), err)
		return
	}
	inbound.Id = 0
	inbound.UserId = user.Id
	if inbound.Listen == "" || inbound.Listen == "0.0.0.0" || inbound.Listen == "::" || inbound.Listen == "::0" {
		inbound.Tag = fmt.Sprintf("inbound-%v", inbound.Port)
	} else {
		inbound.Tag = fmt.Sprintf("inbound-%v:%v", inbound.Listen, inbound.Port)
	}
	if inbound.NodeId > 0 {
		inbound.Tag = fmt.Sprintf("inbound-n%d-%s", inbound.NodeId, strings.TrimPrefix(inbound.Tag, "inbound-"))
	}

	needRestart := false
	inbound, needRestart, err = a.inboundService.AddInbound(inbound)
	jsonMsgObj(c, I18nWeb(c, "pages.inbounds.create"), inbound, err)
	if err == nil {
		a.grantInboundAccess(c, user, inbound.Id)
		if needRestart {
			a.xrayService.SetToNeedRestart()
		}
	}
}

func (a *InboundController) delInbound(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		jsonMsg(c, I18nWeb(c, "delete"), err)
		return
	}
	if requireStaffWrite(c, "inbounds:delete", id, "Permission denied to delete inbound") == nil {
		return
	}
	needRestart := true
	needRestart, err = a.inboundService.DelInbound(id)
	jsonMsgObj(c, I18nWeb(c, "delete"), id, err)
	if err == nil && needRestart {
		a.xrayService.SetToNeedRestart()
	}
}

func (a *InboundController) updateInbound(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		jsonMsg(c, I18nWeb(c, "pages.inbounds.update"), err)
		return
	}
	if requireStaffWrite(c, "inbounds:edit", id, "Permission denied to update inbound") == nil {
		return
	}
	inbound := &model.Inbound{
		Id: id,
	}
	err = c.ShouldBind(inbound)
	if err != nil {
		jsonMsg(c, I18nWeb(c, "pages.inbounds.update"), err)
		return
	}
	inbound.Id = id
	needRestart := true
	inbound, needRestart, err = a.inboundService.UpdateInbound(inbound)
	jsonMsgObj(c, I18nWeb(c, "pages.inbounds.update"), inbound, err)
	if err == nil && needRestart {
		a.xrayService.SetToNeedRestart()
	}
}

func (a *InboundController) getClientIps(c *gin.Context) {
	user := requireLoginUser(c)
	if user == nil {
		return
	}
	email := c.Param("email")
	if !a.canAccessEmail(user, email) {
		pureJsonMsg(c, http.StatusForbidden, false, "Access denied to this client")
		return
	}

	ips, err := a.inboundService.GetInboundClientIps(email)
	if err != nil || ips == "" {
		jsonObj(c, "No IP Record", nil)
		return
	}

	jsonObj(c, ips, nil)
}

func (a *InboundController) clearClientIps(c *gin.Context) {
	email := c.Param("email")
	user := requireStaffWrite(c, "clients:edit", 0, "Permission denied to clear client IP logs")
	if user == nil {
		return
	}
	if !a.canAccessEmail(user, email) {
		pureJsonMsg(c, http.StatusForbidden, false, "Access denied to this client")
		return
	}

	err := a.inboundService.ClearClientIps(email)
	if err != nil {
		jsonMsg(c, "Update", err)
		return
	}
	jsonMsg(c, "Log Cleared", nil)
}

func (a *InboundController) addInboundClient(c *gin.Context) {
	data := &model.Inbound{}
	err := c.ShouldBind(data)
	if err != nil {
		jsonMsg(c, I18nWeb(c, "pages.inbounds.update"), err)
		return
	}
	if requireStaffWrite(c, "clients:create", data.Id, "Permission denied to add client to this inbound") == nil {
		return
	}

	needRestart := true

	needRestart, err = a.inboundService.AddInboundClient(data)
	if err != nil {
		jsonMsg(c, "Something went wrong!", err)
		return
	}
	jsonMsg(c, "Client(s) added", nil)
	if needRestart {
		a.xrayService.SetToNeedRestart()
		go func() {
			_ = a.xrayService.RestartXray(true)
		}()
	}
}

func (a *InboundController) delInboundClient(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		jsonMsg(c, I18nWeb(c, "pages.inbounds.update"), err)
		return
	}
	if requireStaffWrite(c, "clients:delete", id, "Permission denied to delete client from this inbound") == nil {
		return
	}
	clientId := c.Param("clientId")

	needRestart := true

	needRestart, err = a.inboundService.DelInboundClient(id, clientId)
	if err != nil {
		jsonMsg(c, "Something went wrong!", err)
		return
	}
	jsonMsg(c, "Client deleted", nil)
	if needRestart {
		a.xrayService.SetToNeedRestart()
		go func() {
			_ = a.xrayService.RestartXray(true)
		}()
	}
}

func (a *InboundController) updateInboundClient(c *gin.Context) {
	clientId := c.Param("clientId")

	inbound := &model.Inbound{}
	err := c.ShouldBind(inbound)
	if err != nil {
		jsonMsg(c, I18nWeb(c, "pages.inbounds.update"), err)
		return
	}
	user := requireStaffWrite(c, "clients:edit", 0, "Permission denied to update client")
	if user == nil {
		return
	}
	if !user.IsAdmin() && !user.CanAccessInbound(inbound.Id) {
		pureJsonMsg(c, http.StatusForbidden, false, "Permission denied: inbound is outside your allowed scope")
		return
	}

	needRestart := true

	needRestart, err = a.inboundService.UpdateInboundClient(inbound, clientId)
	if err != nil {
		jsonMsg(c, "Something went wrong!", err)
		return
	}
	jsonMsg(c, "Client updated", nil)
	if needRestart {
		a.xrayService.SetToNeedRestart()
		go func() {
			_ = a.xrayService.RestartXray(true)
		}()
	}
}

func (a *InboundController) resetClientTraffic(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		jsonMsg(c, I18nWeb(c, "pages.inbounds.update"), err)
		return
	}
	user := requireUserPermission(c, func(u *model.User) bool {
		if u.IsAdmin() {
			return true
		}
		if u.Role == "viewer" || !u.CanResetTraffic {
			return false
		}
		return id <= 0 || u.CanAccessInbound(id)
	}, "Permission denied: traffic reset not allowed")
	if user == nil {
		return
	}
	email := c.Param("email")
	scopedStaff := !user.IsAdmin() && user.AllowedInbounds != "*" && user.AllowedInbounds != ""

	db := database.GetDB()
	var nc model.NodeClient
	if err := db.Where("LOWER(email) = LOWER(?)", email).First(&nc).Error; err == nil && nc.Id > 0 {
		var linkedIds []int
		_ = db.Table("node_client_links").Where("node_client_id = ?", nc.Id).Pluck("inbound_id", &linkedIds).Error
		if id > 0 {
			belongs := false
			for _, ibId := range linkedIds {
				if ibId == id {
					belongs = true
					break
				}
			}
			if !belongs {
				pureJsonMsg(c, http.StatusNotFound, false, "Client does not belong to this inbound")
				return
			}
		}
		if scopedStaff {
			if len(linkedIds) == 0 {
				pureJsonMsg(c, http.StatusForbidden, false, "Access denied to this client")
				return
			}
			for _, ibId := range linkedIds {
				if !user.CanAccessInbound(ibId) {
					pureJsonMsg(c, http.StatusForbidden, false, "Access denied to this client")
					return
				}
			}
		}
	} else if id > 0 {
		var matchCount int64
		_ = db.Table("client_traffics").
			Where("inbound_id = ? AND LOWER(email) = LOWER(?)", id, email).
			Count(&matchCount).Error
		if matchCount == 0 {
			pureJsonMsg(c, http.StatusNotFound, false, "Client does not belong to this inbound")
			return
		}
	} else if scopedStaff && !a.canAccessEmail(user, email) {
		pureJsonMsg(c, http.StatusForbidden, false, "Access denied to this client")
		return
	}

	needRestart, err := a.inboundService.ResetClientTraffic(id, email)
	if err != nil {
		jsonMsg(c, "Something went wrong!", err)
		return
	}
	jsonMsg(c, "Traffic has been reset", nil)
	if needRestart {
		a.xrayService.SetToNeedRestart()
		go func() {
			_ = a.xrayService.RestartXray(true)
		}()
	}
}

func (a *InboundController) resetAllTraffics(c *gin.Context) {
	if requireAdminUser(c) == nil {
		return
	}
	err := a.inboundService.ResetAllTraffics()
	if err != nil {
		jsonMsg(c, "Something went wrong!", err)
		return
	} else {
		a.xrayService.SetToNeedRestart()
	}
	jsonMsg(c, "all traffic has been reset", nil)
}

func (a *InboundController) resetAllClientTraffics(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		jsonMsg(c, I18nWeb(c, "pages.inbounds.update"), err)
		return
	}
	if requireUserPermission(c, func(u *model.User) bool {
		return u.IsAdmin() || (u.Role != "viewer" && u.CanResetTraffic && u.CanAccessInbound(id))
	}, "Permission denied: traffic reset not allowed") == nil {
		return
	}

	err = a.inboundService.ResetAllClientTraffics(id)
	if err != nil {
		jsonMsg(c, "Something went wrong!", err)
		return
	} else {
		needLocalRestart := true
		if id > 0 {
			if ib, err2 := a.inboundService.GetInbound(id); err2 == nil && ib != nil && ib.NodeId > 0 {
				needLocalRestart = false
			}
		}
		if needLocalRestart {
			a.xrayService.SetToNeedRestart()
		}
	}
	jsonMsg(c, "All traffic from the client has been reset.", nil)
}

func (a *InboundController) importInbound(c *gin.Context) {
	user := requireStaffWrite(c, "inbounds:create", 0, "Permission denied to import inbounds")
	if user == nil {
		return
	}
	inbound := &model.Inbound{}
	err := json.Unmarshal([]byte(c.PostForm("data")), inbound)
	if err != nil {
		jsonMsg(c, "Something went wrong!", err)
		return
	}
	inbound.Id = 0
	inbound.UserId = user.Id
	if inbound.Listen == "" || inbound.Listen == "0.0.0.0" || inbound.Listen == "::" || inbound.Listen == "::0" {
		inbound.Tag = fmt.Sprintf("inbound-%v", inbound.Port)
	} else {
		inbound.Tag = fmt.Sprintf("inbound-%v:%v", inbound.Listen, inbound.Port)
	}
	if inbound.NodeId > 0 {
		inbound.Tag = fmt.Sprintf("inbound-n%d-%s", inbound.NodeId, strings.TrimPrefix(inbound.Tag, "inbound-"))
	}

	for index := range inbound.ClientStats {
		inbound.ClientStats[index].Id = 0
		inbound.ClientStats[index].Enable = true
	}

	needRestart := false
	inbound, needRestart, err = a.inboundService.AddInbound(inbound)
	jsonMsgObj(c, I18nWeb(c, "pages.inbounds.create"), inbound, err)
	if err == nil {
		a.grantInboundAccess(c, user, inbound.Id)
		if needRestart {
			a.xrayService.SetToNeedRestart()
		}
	}
}

func (a *InboundController) delDepletedClients(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		jsonMsg(c, I18nWeb(c, "pages.inbounds.update"), err)
		return
	}
	user := requireStaffWrite(c, "clients:delete", id, "Permission denied to delete depleted clients")
	if user == nil {
		return
	}
	if id <= 0 && !user.IsAdmin() {
		pureJsonMsg(c, http.StatusForbidden, false, "Permission denied to delete depleted clients across all inbounds")
		return
	}
	err = a.inboundService.DelDepletedClients(id)
	if err != nil {
		jsonMsg(c, "Something went wrong!", err)
		return
	}
	jsonMsg(c, "All depleted clients are deleted", nil)
}

func (a *InboundController) onlines(c *gin.Context) {
	user := requireLoginUser(c)
	if user == nil {
		return
	}
	all := a.inboundService.GetOnlineClients()
	if !user.IsAdmin() && user.AllowedInbounds != "*" && user.AllowedInbounds != "" {
		filtered := make([]string, 0, len(all))
		for _, email := range all {
			if a.canAccessEmail(user, email) {
				filtered = append(filtered, email)
			}
		}
		all = filtered
	}
	jsonObj(c, all, nil)
}

func (a *InboundController) depleted(c *gin.Context) {
	user := requireLoginUser(c)
	if user == nil {
		return
	}
	depletedClients, err := a.inboundService.GetDepletedClients()
	if err != nil {
		jsonMsg(c, "Error getting depleted clients", err)
		return
	}
	if !user.IsAdmin() && user.AllowedInbounds != "*" && user.AllowedInbounds != "" {
		filtered := make([]string, 0, len(depletedClients))
		for _, email := range depletedClients {
			if a.canAccessEmail(user, email) {
				filtered = append(filtered, email)
			}
		}
		depletedClients = filtered
	}
	jsonObj(c, depletedClients, nil)
}

func (a *InboundController) disabled(c *gin.Context) {
	user := requireLoginUser(c)
	if user == nil {
		return
	}
	disabledClients, err := a.inboundService.GetDisabledClients()
	if err != nil {
		jsonMsg(c, "Error getting disabled clients", err)
		return
	}
	if !user.IsAdmin() && user.AllowedInbounds != "*" && user.AllowedInbounds != "" {
		filtered := make([]string, 0, len(disabledClients))
		for _, email := range disabledClients {
			if a.canAccessEmail(user, email) {
				filtered = append(filtered, email)
			}
		}
		disabledClients = filtered
	}
	jsonObj(c, disabledClients, nil)
}

func (a *InboundController) updateClientTraffic(c *gin.Context) {
	email := c.Param("email")
	user := requireUserPermission(c, func(u *model.User) bool {
		return u.IsAdmin() || (u.Role != "viewer" && u.CanResetTraffic)
	}, "Permission denied to modify client traffic")
	if user == nil {
		return
	}
	if !a.canAccessEmail(user, email) {
		pureJsonMsg(c, http.StatusForbidden, false, "Access denied to modify this client traffic")
		return
	}

	// Define the request structure for traffic update
	type TrafficUpdateRequest struct {
		Upload   int64 `json:"upload"`
		Download int64 `json:"download"`
	}

	var request TrafficUpdateRequest
	err := c.ShouldBindJSON(&request)
	if err != nil {
		jsonMsg(c, I18nWeb(c, "pages.inbounds.update"), err)
		return
	}

	err = a.inboundService.UpdateClientTrafficByEmail(email, request.Upload, request.Download)
	if err != nil {
		jsonMsg(c, I18nWeb(c, "somethingWentWrong"), err)
		return
	}

	jsonMsg(c, I18nWeb(c, "pages.inbounds.update"), nil)
}

func (a *InboundController) delInboundClientByEmail(c *gin.Context) {
	inboundId, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		jsonMsg(c, "Invalid inbound ID", err)
		return
	}
	if requireStaffWrite(c, "clients:delete", inboundId, "Permission denied to delete client by email") == nil {
		return
	}

	email := c.Param("email")
	needRestart, err := a.inboundService.DelInboundClientByEmail(inboundId, email)
	if err != nil {
		jsonMsg(c, "Failed to delete client by email", err)
		return
	}

	jsonMsg(c, "Client deleted successfully", nil)
	if needRestart {
		a.xrayService.SetToNeedRestart()
		go func() {
			_ = a.xrayService.RestartXray(true)
		}()
	}
}

func (a *InboundController) reorderInbounds(c *gin.Context) {
	var body struct {
		Ids []int `json:"ids"`
	}

	raw, err := c.GetRawData()
	if err == nil {
		rawStr := strings.TrimSpace(string(raw))
		if rawStr != "" {
			if jsonErr := json.Unmarshal(raw, &body); jsonErr != nil && strings.Contains(rawStr, "=") {
				if vals, parseErr := url.ParseQuery(rawStr); parseErr == nil {
					var ids []int
					if arr, ok := vals["ids"]; ok && len(arr) > 0 {
						for _, entry := range arr {
							for _, p := range strings.Split(entry, ",") {
								p = strings.TrimSpace(p)
								if p == "" {
									continue
								}
								if n, perr := strconv.Atoi(p); perr == nil {
									ids = append(ids, n)
								}
							}
						}
					} else if s := vals.Get("ids"); s != "" {
						for _, p := range strings.Split(s, ",") {
							p = strings.TrimSpace(p)
							if p == "" {
								continue
							}
							if n, perr := strconv.Atoi(p); perr == nil {
								ids = append(ids, n)
							}
						}
					}
					body.Ids = ids
				}
			}
		}
	}
	// If body still empty, error
	if len(body.Ids) == 0 {
		jsonMsg(c, "Reorder Inbounds", fmt.Errorf("ids cannot be empty or invalid: %v", body.Ids))
		return
	}

	user := requireStaffWrite(c, "inbounds:edit", 0, "Permission denied: cannot reorder inbounds")
	if user == nil {
		return
	}
	if !user.IsAdmin() {
		for _, id := range body.Ids {
			if !user.CanAccessInbound(id) {
				pureJsonMsg(c, http.StatusForbidden, false, fmt.Sprintf("Permission denied: inbound %d is not in your allowed scope", id))
				return
			}
		}
	}

	inbounds, err := a.inboundService.GetAllInbounds()
	if err != nil {
		jsonMsg(c, "Reorder Inbounds", err)
		return
	}
	validIds := make(map[int]bool, len(inbounds))
	for _, ib := range inbounds {
		validIds[ib.Id] = true
	}
	for _, id := range body.Ids {
		if !validIds[id] {
			jsonMsg(c, "Reorder Inbounds", fmt.Errorf("inbound id %d not found", id))
			return
		}
	}

	err = a.inboundService.ReorderInbounds(body.Ids)
	if err != nil {
		jsonMsg(c, "Reorder Inbounds", err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "msg": I18nWeb(c, "pages.inbounds.reordered")})
}
