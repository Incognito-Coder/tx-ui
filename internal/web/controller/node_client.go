package controller

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"x-ui/internal/database/model"
	"x-ui/internal/web/service"

	"github.com/gin-gonic/gin"
)

type NodeClientController struct {
	nodeClientService service.NodeClientService
	xrayService       service.XrayService
}

func NewNodeClientController(g *gin.RouterGroup) *NodeClientController {
	a := &NodeClientController{}
	a.initRouter(g)
	return a
}

func (a *NodeClientController) initRouter(g *gin.RouterGroup) {
	g.GET("/list", a.list)
	g.GET("/get/:id", a.getOne)
	g.POST("/create", a.create)
	g.POST("/bulkCreate", a.bulkCreate)
	g.POST("/update/:id", a.update)
	g.POST("/del/:id", a.del)
	g.POST("/bulkDel", a.bulkDel)
	g.GET("/:id/links", a.getLinks)
	g.POST("/:id/addLink", a.addLink)
	g.POST("/:id/setLinks", a.setLinks)
	g.POST("/bulkSetLinks", a.bulkSetLinks)
	g.POST("/:id/removeLink/:inboundId", a.removeLink)
	g.GET("/:id/traffic", a.getTraffic)
	g.POST("/:id/resetTraffic", a.resetTraffic)
	g.POST("/resetAllTraffics", a.resetAllTraffics)
	g.POST("/delDepleted", a.delDepleted)
	g.GET("/inboundLinkCounts", a.inboundLinkCounts)
	g.POST("/:id/toggle", a.toggle)
	g.GET("/:id/devices", a.getDevices)
	g.POST("/:id/clearDevices", a.clearDevices)
}

func (a *NodeClientController) ensureClientScope(c *gin.Context, user *model.User, clientId int, deniedMsg string) bool {
	if user == nil {
		pureJsonMsg(c, http.StatusUnauthorized, false, I18nWeb(c, "pages.login.loginAgain"))
		return false
	}
	if user.IsAdmin() || user.AllowedInbounds == "*" || user.AllowedInbounds == "" {
		return true
	}
	links, _ := a.nodeClientService.GetLinks(clientId)
	for _, l := range links {
		if user.CanAccessInbound(l.InboundId) {
			return true
		}
	}
	if deniedMsg == "" {
		deniedMsg = "Access denied to this client"
	}
	pureJsonMsg(c, http.StatusForbidden, false, deniedMsg)
	return false
}

func (a *NodeClientController) ensureClientWriteScope(c *gin.Context, user *model.User, clientId int, deniedMsg string) bool {
	if user == nil {
		pureJsonMsg(c, http.StatusUnauthorized, false, I18nWeb(c, "pages.login.loginAgain"))
		return false
	}
	if user.IsAdmin() || user.AllowedInbounds == "*" || user.AllowedInbounds == "" {
		return true
	}
	if deniedMsg == "" {
		deniedMsg = "Access denied to this client"
	}
	links, err := a.nodeClientService.GetLinks(clientId)
	if err != nil || len(links) == 0 {
		pureJsonMsg(c, http.StatusForbidden, false, deniedMsg)
		return false
	}
	for _, l := range links {
		if !user.CanAccessInbound(l.InboundId) {
			pureJsonMsg(c, http.StatusForbidden, false, deniedMsg)
			return false
		}
	}
	return true
}

func isJSONPayload(c *gin.Context, trimmed []byte) bool {
	return strings.Contains(strings.ToLower(c.GetHeader("Content-Type")), "application/json") ||
		bytes.HasPrefix(trimmed, []byte("{")) ||
		bytes.HasPrefix(trimmed, []byte("["))
}

func decodeClientPayload(c *gin.Context, dst interface{}) error {
	raw, err := c.GetRawData()
	if err != nil {
		return err
	}
	trimmed := bytes.TrimSpace(raw)
	if isJSONPayload(c, trimmed) {
		if len(trimmed) == 0 {
			return nil
		}
		return json.Unmarshal(trimmed, dst)
	}
	c.Request.Body = io.NopCloser(bytes.NewBuffer(raw))
	if err := c.ShouldBind(dst); err != nil && !errors.Is(err, io.EOF) {
		return err
	}
	return nil
}

func (a *NodeClientController) list(c *gin.Context) {
	user := requireLoginUser(c)
	if user == nil {
		return
	}
	clients, err := a.nodeClientService.GetAllWithDetails()
	if err != nil {
		jsonMsg(c, "Failed to get clients", err)
		return
	}
	if !user.IsAdmin() && user.AllowedInbounds != "*" && user.AllowedInbounds != "" {
		filtered := make([]*service.ClientDetail, 0)
		for _, cd := range clients {
			allowedLinks := make([]model.NodeClientLink, 0)
			for _, link := range cd.Links {
				if user.CanAccessInbound(link.InboundId) {
					allowedLinks = append(allowedLinks, link)
				}
			}
			if len(allowedLinks) > 0 {
				cd.Links = allowedLinks
				filtered = append(filtered, cd)
			}
		}
		clients = filtered
	}
	jsonObj(c, clients, nil)
}

func (a *NodeClientController) getOne(c *gin.Context) {
	user := requireLoginUser(c)
	if user == nil {
		return
	}
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		jsonMsg(c, "Invalid client ID", err)
		return
	}

	nc, err := a.nodeClientService.GetByID(id)
	if err != nil {
		pureJsonMsg(c, http.StatusNotFound, false, "Client not found")
		return
	}
	if !a.ensureClientScope(c, user, nc.Id, "Access denied to this client") {
		return
	}
	jsonObj(c, nc, nil)
}

func (a *NodeClientController) create(c *gin.Context) {
	user := requireStaffWrite(c, "clients:create", 0, "Permission denied to create client")
	if user == nil {
		return
	}

	var req struct {
		model.NodeClient
		InboundIds []int `json:"inboundIds" form:"inboundIds"`
	}

	if err := decodeClientPayload(c, &req); err != nil {
		pureJsonMsg(c, http.StatusBadRequest, false, "Invalid request payload: "+err.Error())
		return
	}
	if len(req.InboundIds) == 0 {
		formIds := c.PostFormArray("inboundIds")
		if len(formIds) == 0 {
			formIds = c.PostFormArray("inboundIds[]")
		}
		for _, fid := range formIds {
			if n, perr := strconv.Atoi(fid); perr == nil {
				req.InboundIds = append(req.InboundIds, n)
			}
		}
	}

	if !user.IsAdmin() {
		for _, inboundId := range req.InboundIds {
			if !user.CanAccessInbound(inboundId) {
				pureJsonMsg(c, http.StatusForbidden, false, fmt.Sprintf("Permission denied: inbound %d is outside your allowed scope", inboundId))
				return
			}
		}
		if user.AllowedInbounds != "*" && user.AllowedInbounds != "" && len(req.InboundIds) == 0 {
			pureJsonMsg(c, http.StatusForbidden, false, "Permission denied: scoped staff must assign client to at least one allowed inbound")
			return
		}
	}

	nc := &req.NodeClient
	err := a.nodeClientService.Create(nc)
	if err != nil {
		jsonMsg(c, "Failed to create client: "+err.Error(), err)
		return
	}

	needRestart := false
	if len(req.InboundIds) > 0 {
		links := make([]service.NodeClientLinkInput, len(req.InboundIds))
		for i, inboundId := range req.InboundIds {
			links[i] = service.NodeClientLinkInput{
				InboundId: inboundId,
				Flow:      nc.Flow,
			}
		}
		needRestart, err = a.nodeClientService.SetLinks(nc.Id, links)
		if err != nil {
			_, _ = a.nodeClientService.Delete(nc.Id)
			jsonMsg(c, "Failed to set client links: "+err.Error(), err)
			return
		}
	}

	if needRestart {
		a.xrayService.SetToNeedRestart()
		go func() {
			_ = a.xrayService.RestartXray(true)
		}()
	}
	jsonMsg(c, "Client created", nil)
}

func (a *NodeClientController) bulkCreate(c *gin.Context) {
	user := requireStaffWrite(c, "clients:create", 0, "Permission denied to bulk create clients")
	if user == nil {
		return
	}

	var req struct {
		Clients    []model.NodeClient `json:"clients" form:"clients"`
		InboundIds []int              `json:"inboundIds" form:"inboundIds"`
	}

	if err := decodeClientPayload(c, &req); err != nil {
		pureJsonMsg(c, http.StatusBadRequest, false, "Invalid request payload: "+err.Error())
		return
	}
	if len(req.Clients) == 0 {
		pureJsonMsg(c, http.StatusBadRequest, false, "No clients provided")
		return
	}
	if len(req.InboundIds) == 0 {
		formIds := c.PostFormArray("inboundIds")
		if len(formIds) == 0 {
			formIds = c.PostFormArray("inboundIds[]")
		}
		for _, fid := range formIds {
			if n, perr := strconv.Atoi(fid); perr == nil {
				req.InboundIds = append(req.InboundIds, n)
			}
		}
	}

	if !user.IsAdmin() {
		for _, inboundId := range req.InboundIds {
			if !user.CanAccessInbound(inboundId) {
				pureJsonMsg(c, http.StatusForbidden, false, fmt.Sprintf("Permission denied: inbound %d is outside your allowed scope", inboundId))
				return
			}
		}
		if user.AllowedInbounds != "*" && user.AllowedInbounds != "" && len(req.InboundIds) == 0 {
			pureJsonMsg(c, http.StatusForbidden, false, "Permission denied: scoped staff must assign client to at least one allowed inbound")
			return
		}
	}

	needRestart, err := a.nodeClientService.BulkCreate(req.Clients, req.InboundIds)
	if err != nil {
		jsonMsg(c, "Bulk create failed: "+err.Error(), err)
		return
	}

	if needRestart {
		a.xrayService.SetToNeedRestart()
		go func() {
			_ = a.xrayService.RestartXray(true)
		}()
	}
	jsonMsg(c, fmt.Sprintf("Successfully created %d clients", len(req.Clients)), nil)
}

func (a *NodeClientController) setLinks(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		jsonMsg(c, "Invalid client ID", err)
		return
	}
	user := requireStaffWrite(c, "clients:edit", 0, "Permission denied to modify client links")
	if user == nil {
		return
	}
	if !a.ensureClientWriteScope(c, user, id, "Access denied to modify links for this client") {
		return
	}

	var req struct {
		Links []service.NodeClientLinkInput `json:"links" form:"links"`
	}

	raw, err := c.GetRawData()
	if err != nil {
		pureJsonMsg(c, http.StatusBadRequest, false, "Failed to read request body")
		return
	}
	trimmed := bytes.TrimSpace(raw)
	if isJSONPayload(c, trimmed) {
		if len(trimmed) > 0 {
			if err := json.Unmarshal(trimmed, &req); err != nil {
				pureJsonMsg(c, http.StatusBadRequest, false, "Invalid JSON payload: "+err.Error())
				return
			}
		}
	} else {
		c.Request.Body = io.NopCloser(bytes.NewBuffer(raw))
		if linksStr := c.PostForm("links"); linksStr != "" {
			if err := json.Unmarshal([]byte(linksStr), &req.Links); err != nil {
				pureJsonMsg(c, http.StatusBadRequest, false, "Invalid links payload: "+err.Error())
				return
			}
		} else if err := c.ShouldBind(&req); err != nil && !errors.Is(err, io.EOF) {
			pureJsonMsg(c, http.StatusBadRequest, false, "Invalid form payload: "+err.Error())
			return
		}
	}

	if user != nil && !user.IsAdmin() {
		for _, link := range req.Links {
			if !user.CanAccessInbound(link.InboundId) {
				pureJsonMsg(c, http.StatusForbidden, false, fmt.Sprintf("Permission denied: inbound %d is outside your allowed scope", link.InboundId))
				return
			}
		}
	}

	needRestart, err := a.nodeClientService.SetLinks(id, req.Links)
	if err != nil {
		jsonMsg(c, "Failed to set links: "+err.Error(), err)
		return
	}

	if needRestart {
		a.xrayService.SetToNeedRestart()
		go func() {
			_ = a.xrayService.RestartXray(true)
		}()
	}
	jsonMsg(c, "Links updated", nil)
}

func (a *NodeClientController) bulkSetLinks(c *gin.Context) {
	user := requireStaffWrite(c, "clients:edit", 0, "Permission denied to modify client links")
	if user == nil {
		return
	}

	var req struct {
		ClientIds  []int  `json:"clientIds" form:"clientIds"`
		InboundIds []int  `json:"inboundIds" form:"inboundIds"`
		Action     string `json:"action" form:"action"`
		Flow       string `json:"flow" form:"flow"`
	}

	if err := decodeClientPayload(c, &req); err != nil {
		pureJsonMsg(c, http.StatusBadRequest, false, "Invalid request payload: "+err.Error())
		return
	}
	if len(req.ClientIds) == 0 {
		formIds := c.PostFormArray("clientIds")
		if len(formIds) == 0 {
			formIds = c.PostFormArray("clientIds[]")
		}
		for _, fid := range formIds {
			if n, perr := strconv.Atoi(fid); perr == nil {
				req.ClientIds = append(req.ClientIds, n)
			}
		}
	}
	if len(req.ClientIds) == 0 {
		pureJsonMsg(c, http.StatusBadRequest, false, "No clients selected")
		return
	}
	if len(req.InboundIds) == 0 && req.Action != "set" && req.Action != "replace" {
		formIds := c.PostFormArray("inboundIds")
		if len(formIds) == 0 {
			formIds = c.PostFormArray("inboundIds[]")
		}
		for _, fid := range formIds {
			if n, perr := strconv.Atoi(fid); perr == nil {
				req.InboundIds = append(req.InboundIds, n)
			}
		}
	}

	if !user.IsAdmin() {
		for _, inboundId := range req.InboundIds {
			if !user.CanAccessInbound(inboundId) {
				pureJsonMsg(c, http.StatusForbidden, false, fmt.Sprintf("Permission denied: inbound %d is outside your allowed scope", inboundId))
				return
			}
		}
		if user.AllowedInbounds != "*" && user.AllowedInbounds != "" {
			for _, cId := range req.ClientIds {
				if !a.ensureClientWriteScope(c, user, cId, fmt.Sprintf("Permission denied: client %d is outside your allowed inbound scope", cId)) {
					return
				}
			}
		}
	}

	needRestart, err := a.nodeClientService.BulkSetLinks(req.ClientIds, req.InboundIds, req.Action, req.Flow)
	if err != nil {
		jsonMsg(c, "Bulk update links failed: "+err.Error(), err)
		return
	}

	if needRestart {
		a.xrayService.SetToNeedRestart()
		go func() {
			_ = a.xrayService.RestartXray(true)
		}()
	}
	jsonMsg(c, fmt.Sprintf("Successfully updated links for %d clients", len(req.ClientIds)), nil)
}

func (a *NodeClientController) resetAllTraffics(c *gin.Context) {
	if requireAdminUser(c) == nil {
		return
	}
	err := a.nodeClientService.ResetAllTraffics()
	if err != nil {
		jsonMsg(c, "Failed to reset traffic", err)
		return
	}
	a.xrayService.SetToNeedRestart()
	go func() {
		_ = a.xrayService.RestartXray(true)
	}()
	jsonMsg(c, "All client traffic reset", nil)
}

func (a *NodeClientController) delDepleted(c *gin.Context) {
	user := requireStaffWrite(c, "clients:delete", 0, "Permission denied: cannot delete depleted clients")
	if user == nil {
		return
	}
	if !user.IsAdmin() && user.AllowedInbounds != "*" && user.AllowedInbounds != "" {
		pureJsonMsg(c, http.StatusForbidden, false, "Permission denied: scoped staff cannot globally delete depleted clients")
		return
	}
	needRestart, err := a.nodeClientService.DeleteDepleted()
	if err != nil {
		jsonMsg(c, "Failed to delete depleted clients", err)
		return
	}
	if needRestart {
		a.xrayService.SetToNeedRestart()
		go func() {
			_ = a.xrayService.RestartXray(true)
		}()
	}
	jsonMsg(c, "Depleted clients deleted", nil)
}

func (a *NodeClientController) inboundLinkCounts(c *gin.Context) {
	user := requireLoginUser(c)
	if user == nil {
		return
	}
	counts, err := a.nodeClientService.GetLinkedInboundsCounts()
	if err != nil {
		jsonMsg(c, "Failed to get linked counts", err)
		return
	}
	if !user.IsAdmin() && user.AllowedInbounds != "*" && user.AllowedInbounds != "" {
		for inboundId := range counts {
			if !user.CanAccessInbound(inboundId) {
				delete(counts, inboundId)
			}
		}
	}
	jsonObj(c, counts, nil)
}

func (a *NodeClientController) update(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		jsonMsg(c, "Invalid node client ID", err)
		return
	}
	user := requireStaffWrite(c, "clients:edit", 0, "Permission denied to update client")
	if user == nil {
		return
	}
	if !a.ensureClientWriteScope(c, user, id, "Permission denied: client is outside your allowed scope") {
		return
	}

	existing, err := a.nodeClientService.GetByID(id)
	if err != nil || existing == nil {
		pureJsonMsg(c, http.StatusNotFound, false, "Client not found")
		return
	}

	var req struct {
		model.NodeClient
		InboundIds *[]int `json:"inboundIds" form:"inboundIds"`
	}

	raw, err := c.GetRawData()
	if err != nil {
		pureJsonMsg(c, http.StatusBadRequest, false, "Failed to read request body")
		return
	}
	trimmed := bytes.TrimSpace(raw)
	var rawMap map[string]interface{}
	if isJSONPayload(c, trimmed) {
		if len(trimmed) > 0 {
			if err := json.Unmarshal(trimmed, &rawMap); err != nil {
				pureJsonMsg(c, http.StatusBadRequest, false, "Invalid JSON payload: "+err.Error())
				return
			}
			if err := json.Unmarshal(trimmed, &req); err != nil {
				pureJsonMsg(c, http.StatusBadRequest, false, "Invalid JSON payload: "+err.Error())
				return
			}
		}
	} else {
		c.Request.Body = io.NopCloser(bytes.NewBuffer(raw))
		if err := c.ShouldBind(&req); err != nil && !errors.Is(err, io.EOF) {
			pureJsonMsg(c, http.StatusBadRequest, false, "Invalid form payload: "+err.Error())
			return
		}
	}

	firstMapVal := func(keys ...string) (interface{}, bool) {
		for _, k := range keys {
			if val, ok := rawMap[k]; ok {
				return val, true
			}
		}
		return nil, false
	}
	firstFormVal := func(keys ...string) (string, bool) {
		for _, k := range keys {
			if v, ok := c.GetPostForm(k); ok && v != "" {
				return v, true
			}
		}
		return "", false
	}

	mergedNC := *existing
	if rawMap != nil {
		if val, ok := firstMapVal("expiryTime", "expiry_time"); ok {
			mergedNC.ExpiryTime = toInt64(val)
		}
		if val, ok := firstMapVal("totalGB", "total_gb"); ok {
			mergedNC.TotalGB = toInt64(val)
		}
		if val, ok := rawMap["email"]; ok && val != nil {
			if s, ok := val.(string); ok && strings.TrimSpace(s) != "" {
				mergedNC.Email = strings.TrimSpace(s)
			}
		}
		if val, ok := rawMap["enable"]; ok && val != nil {
			if b, ok := val.(bool); ok {
				mergedNC.Enable = b
			}
		}
		if val, ok := rawMap["reset"]; ok {
			mergedNC.Reset = toInt(val)
		}
		if val, ok := firstMapVal("subId", "sub_id"); ok && val != nil {
			mergedNC.SubID = fmt.Sprintf("%v", val)
		}
		if val, ok := firstMapVal("limitIp", "limit_ip"); ok {
			mergedNC.LimitIP = toInt(val)
		}
		if val, ok := firstMapVal("tgId", "tg_id"); ok {
			mergedNC.TgID = toInt64(val)
		}
		if val, ok := rawMap["comment"]; ok && val != nil {
			mergedNC.Comment = fmt.Sprintf("%v", val)
		}
		if val, ok := rawMap["flow"]; ok && val != nil {
			mergedNC.Flow = fmt.Sprintf("%v", val)
		}
		if val, ok := rawMap["uuid"]; ok && val != nil {
			mergedNC.UUID = fmt.Sprintf("%v", val)
		}
		if val, ok := rawMap["password"]; ok && val != nil {
			mergedNC.Password = fmt.Sprintf("%v", val)
		}
		if val, ok := firstMapVal("ssPassword", "ss_password"); ok && val != nil {
			mergedNC.SSPassword = fmt.Sprintf("%v", val)
		}
		if val, ok := firstMapVal("masquePass", "masque_pass"); ok && val != nil {
			mergedNC.MasquePass = fmt.Sprintf("%v", val)
		}
		if val, ok := rawMap["auth"]; ok && val != nil {
			mergedNC.Auth = fmt.Sprintf("%v", val)
		}
		if val, ok := rawMap["security"]; ok && val != nil {
			mergedNC.Security = fmt.Sprintf("%v", val)
		}
		if val, ok := rawMap["secret"]; ok && val != nil {
			mergedNC.Secret = fmt.Sprintf("%v", val)
		}
		if val, ok := firstMapVal("adTag", "ad_tag"); ok && val != nil {
			mergedNC.AdTag = fmt.Sprintf("%v", val)
		}
		if val, ok := firstMapVal("preSharedKey", "pre_shared_key", "psk"); ok && val != nil {
			mergedNC.PreSharedKey = fmt.Sprintf("%v", val)
		}
		if val, ok := firstMapVal("publicKey", "public_key"); ok && val != nil {
			mergedNC.PublicKey = fmt.Sprintf("%v", val)
		}
		if val, ok := firstMapVal("privateKey", "private_key"); ok && val != nil {
			mergedNC.PrivateKey = fmt.Sprintf("%v", val)
		}
		if val, ok := firstMapVal("forwardedPorts", "forwarded_ports"); ok && val != nil {
			mergedNC.ForwardedPorts = fmt.Sprintf("%v", val)
		}
	} else {
		if v, ok := firstFormVal("expiryTime", "expiry_time"); ok {
			if n, perr := strconv.ParseInt(v, 10, 64); perr == nil {
				mergedNC.ExpiryTime = n
			}
		}
		if v, ok := firstFormVal("totalGB", "total_gb"); ok {
			if n, perr := strconv.ParseInt(v, 10, 64); perr == nil {
				mergedNC.TotalGB = n
			}
		}
		if req.NodeClient.Email != "" {
			mergedNC.Email = req.NodeClient.Email
		}
		if c.PostForm("enable") != "" {
			mergedNC.Enable = c.PostForm("enable") == "true"
		}
		if c.PostForm("reset") != "" {
			if n, perr := strconv.Atoi(c.PostForm("reset")); perr == nil {
				mergedNC.Reset = n
			}
		}
		if req.NodeClient.SubID != "" {
			mergedNC.SubID = req.NodeClient.SubID
		} else if v, ok := firstFormVal("subId", "sub_id"); ok {
			mergedNC.SubID = v
		}
		if v, ok := firstFormVal("limitIp", "limit_ip"); ok {
			if n, perr := strconv.Atoi(v); perr == nil {
				mergedNC.LimitIP = n
			}
		}
		if v, ok := firstFormVal("tgId", "tg_id"); ok {
			if n, perr := strconv.ParseInt(v, 10, 64); perr == nil {
				mergedNC.TgID = n
			}
		}
		if req.NodeClient.Comment != "" {
			mergedNC.Comment = req.NodeClient.Comment
		}
		if req.NodeClient.Flow != "" {
			mergedNC.Flow = req.NodeClient.Flow
		}
		if req.NodeClient.UUID != "" {
			mergedNC.UUID = req.NodeClient.UUID
		}
		if req.NodeClient.Password != "" {
			mergedNC.Password = req.NodeClient.Password
		}
		if req.NodeClient.SSPassword != "" {
			mergedNC.SSPassword = req.NodeClient.SSPassword
		} else if v, ok := firstFormVal("ssPassword", "ss_password"); ok {
			mergedNC.SSPassword = v
		}
		if req.NodeClient.MasquePass != "" {
			mergedNC.MasquePass = req.NodeClient.MasquePass
		} else if v, ok := firstFormVal("masquePass", "masque_pass"); ok {
			mergedNC.MasquePass = v
		}
		if req.NodeClient.Auth != "" {
			mergedNC.Auth = req.NodeClient.Auth
		} else if v, ok := firstFormVal("auth"); ok {
			mergedNC.Auth = v
		}
		if req.NodeClient.Security != "" {
			mergedNC.Security = req.NodeClient.Security
		} else if v, ok := firstFormVal("security"); ok {
			mergedNC.Security = v
		}
		if req.NodeClient.Secret != "" {
			mergedNC.Secret = req.NodeClient.Secret
		} else if v, ok := firstFormVal("secret"); ok {
			mergedNC.Secret = v
		}
		if req.NodeClient.AdTag != "" {
			mergedNC.AdTag = req.NodeClient.AdTag
		} else if v, ok := firstFormVal("adTag", "ad_tag"); ok {
			mergedNC.AdTag = v
		}
		if req.NodeClient.PreSharedKey != "" {
			mergedNC.PreSharedKey = req.NodeClient.PreSharedKey
		} else if v, ok := firstFormVal("preSharedKey", "pre_shared_key", "psk"); ok {
			mergedNC.PreSharedKey = v
		}
		if req.NodeClient.PublicKey != "" {
			mergedNC.PublicKey = req.NodeClient.PublicKey
		} else if v, ok := firstFormVal("publicKey", "public_key"); ok {
			mergedNC.PublicKey = v
		}
		if req.NodeClient.PrivateKey != "" {
			mergedNC.PrivateKey = req.NodeClient.PrivateKey
		} else if v, ok := firstFormVal("privateKey", "private_key"); ok {
			mergedNC.PrivateKey = v
		}
		if req.NodeClient.ForwardedPorts != "" {
			mergedNC.ForwardedPorts = req.NodeClient.ForwardedPorts
		} else if v, ok := firstFormVal("forwardedPorts", "forwarded_ports"); ok {
			mergedNC.ForwardedPorts = v
		}
	}
	mergedNC.Id = id

	if req.InboundIds == nil {
		formIds := c.PostFormArray("inboundIds")
		if len(formIds) == 0 {
			formIds = c.PostFormArray("inboundIds[]")
		}
		if len(formIds) > 0 {
			var ids []int
			for _, fid := range formIds {
				if n, perr := strconv.Atoi(fid); perr == nil {
					ids = append(ids, n)
				}
			}
			req.InboundIds = &ids
		}
	}

	if user != nil && !user.IsAdmin() && req.InboundIds != nil {
		for _, inId := range *req.InboundIds {
			if !user.CanAccessInbound(inId) {
				pureJsonMsg(c, http.StatusForbidden, false, fmt.Sprintf("Permission denied: inbound %d is outside your allowed scope", inId))
				return
			}
		}
	}

	needRestart, err := a.nodeClientService.Update(&mergedNC)
	if err != nil {
		jsonMsg(c, "Failed to update node client: "+err.Error(), err)
		return
	}

	if req.InboundIds != nil {
		links := make([]service.NodeClientLinkInput, len(*req.InboundIds))
		for i, inId := range *req.InboundIds {
			links[i] = service.NodeClientLinkInput{
				InboundId: inId,
				Flow:      mergedNC.Flow,
			}
		}
		linkRestart, errLink := a.nodeClientService.SetLinks(id, links)
		if errLink != nil {
			jsonMsg(c, "Failed to update links for client: "+errLink.Error(), errLink)
			return
		}
		if linkRestart {
			needRestart = true
		}
	}

	if needRestart {
		a.xrayService.SetToNeedRestart()
		go func() {
			_ = a.xrayService.RestartXray(true)
		}()
	}
	jsonMsg(c, "Node client updated", nil)
}

func (a *NodeClientController) del(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		jsonMsg(c, "Invalid node client ID", err)
		return
	}
	user := requireStaffWrite(c, "clients:delete", 0, "Permission denied to delete client")
	if user == nil {
		return
	}
	if !a.ensureClientWriteScope(c, user, id, "Permission denied: client is outside your allowed scope") {
		return
	}

	needRestart, err := a.nodeClientService.Delete(id)
	if err != nil {
		jsonMsg(c, "Failed to delete node client", err)
		return
	}

	if needRestart {
		a.xrayService.SetToNeedRestart()
		go func() {
			_ = a.xrayService.RestartXray(true)
		}()
	}
	jsonMsg(c, "Node client deleted", nil)
}

func (a *NodeClientController) bulkDel(c *gin.Context) {
	user := requireStaffWrite(c, "clients:delete", 0, "Permission denied to delete clients")
	if user == nil {
		return
	}

	var req struct {
		Ids []int `json:"ids" form:"ids"`
	}

	if err := decodeClientPayload(c, &req); err != nil {
		pureJsonMsg(c, http.StatusBadRequest, false, "Invalid request payload: "+err.Error())
		return
	}
	if len(req.Ids) == 0 {
		formIds := c.PostFormArray("ids")
		if len(formIds) == 0 {
			formIds = c.PostFormArray("ids[]")
		}
		for _, fid := range formIds {
			if n, perr := strconv.Atoi(fid); perr == nil {
				req.Ids = append(req.Ids, n)
			}
		}
	}

	if len(req.Ids) == 0 {
		pureJsonMsg(c, http.StatusBadRequest, false, "No clients selected")
		return
	}
	if !user.IsAdmin() && user.AllowedInbounds != "*" && user.AllowedInbounds != "" {
		for _, cId := range req.Ids {
			if !a.ensureClientWriteScope(c, user, cId, fmt.Sprintf("Permission denied: client %d is outside your allowed inbound scope", cId)) {
				return
			}
		}
	}

	needRestart, err := a.nodeClientService.BulkDelete(req.Ids)
	if err != nil {
		jsonMsg(c, "Bulk delete failed: "+err.Error(), err)
		return
	}

	if needRestart {
		a.xrayService.SetToNeedRestart()
		go func() {
			_ = a.xrayService.RestartXray(true)
		}()
	}
	jsonMsg(c, "Node clients deleted", nil)
}

func (a *NodeClientController) getLinks(c *gin.Context) {
	user := requireLoginUser(c)
	if user == nil {
		return
	}
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		jsonMsg(c, "Invalid node client ID", err)
		return
	}
	if !a.ensureClientScope(c, user, id, "Access denied to this client's links") {
		return
	}

	links, err := a.nodeClientService.GetLinks(id)
	if err != nil {
		jsonMsg(c, "Failed to get links", err)
		return
	}
	if !user.IsAdmin() && user.AllowedInbounds != "*" && user.AllowedInbounds != "" {
		filtered := make([]*model.NodeClientLink, 0, len(links))
		for _, l := range links {
			if user.CanAccessInbound(l.InboundId) {
				filtered = append(filtered, l)
			}
		}
		links = filtered
	}
	jsonObj(c, links, nil)
}

func (a *NodeClientController) addLink(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		jsonMsg(c, "Invalid node client ID", err)
		return
	}

	user := requireStaffWrite(c, "clients:edit", 0, "Permission denied to link to this inbound")
	if user == nil {
		return
	}
	if !a.ensureClientWriteScope(c, user, id, "Permission denied: client is outside your allowed scope") {
		return
	}

	var req struct {
		InboundId int    `json:"inboundId" form:"inboundId"`
		Flow      string `json:"flow"      form:"flow"`
	}

	err = c.ShouldBind(&req)
	if err != nil {
		pureJsonMsg(c, http.StatusBadRequest, false, "Invalid request: "+err.Error())
		return
	}
	if req.InboundId <= 0 {
		pureJsonMsg(c, http.StatusBadRequest, false, "Invalid inbound ID")
		return
	}
	if !user.CanAccessInbound(req.InboundId) {
		pureJsonMsg(c, http.StatusForbidden, false, "Permission denied to link to this inbound")
		return
	}

	needRestart, err := a.nodeClientService.AddLink(id, req.InboundId, req.Flow)
	if err != nil {
		jsonMsg(c, "Failed to add link", err)
		return
	}

	if needRestart {
		a.xrayService.SetToNeedRestart()
	}
	jsonMsg(c, "Link added", nil)
}

func (a *NodeClientController) removeLink(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		jsonMsg(c, "Invalid node client ID", err)
		return
	}

	inboundId, err := strconv.Atoi(c.Param("inboundId"))
	if err != nil || inboundId <= 0 {
		pureJsonMsg(c, http.StatusBadRequest, false, "Invalid inbound ID")
		return
	}

	user := requireStaffWrite(c, "clients:edit", inboundId, "Permission denied to remove link from this inbound")
	if user == nil {
		return
	}
	if !a.ensureClientScope(c, user, id, "Access denied to modify links for this client") || !user.CanAccessInbound(inboundId) {
		return
	}

	needRestart, err := a.nodeClientService.RemoveLink(id, inboundId)
	if err != nil {
		jsonMsg(c, "Failed to remove link", err)
		return
	}

	if needRestart {
		a.xrayService.SetToNeedRestart()
	}
	jsonMsg(c, "Link removed", nil)
}

func (a *NodeClientController) getTraffic(c *gin.Context) {
	user := requireLoginUser(c)
	if user == nil {
		return
	}
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		jsonMsg(c, "Invalid node client ID", err)
		return
	}
	if !a.ensureClientScope(c, user, id, "Access denied to this client's traffic") {
		return
	}

	traffic, err := a.nodeClientService.GetAggregatedTraffic(id)
	if err != nil {
		jsonMsg(c, "Failed to get traffic", err)
		return
	}
	jsonObj(c, traffic, nil)
}

func (a *NodeClientController) resetTraffic(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		jsonMsg(c, "Invalid node client ID", err)
		return
	}
	user := requireUserPermission(c, func(u *model.User) bool {
		return u.IsAdmin() || (u.Role != "viewer" && u.CanResetTraffic)
	}, "Permission denied: traffic reset not allowed")
	if user == nil {
		return
	}
	if !a.ensureClientWriteScope(c, user, id, "Permission denied: client is outside your allowed scope") {
		return
	}

	needsRestart, err := a.nodeClientService.ResetTraffic(id)
	if err != nil {
		jsonMsg(c, "Failed to reset traffic", err)
		return
	}

	if needsRestart {
		a.xrayService.SetToNeedRestart()
		go func() {
			_ = a.xrayService.RestartXray(true)
		}()
	}
	jsonMsg(c, "Traffic reset", nil)
}

func (a *NodeClientController) toggle(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		jsonMsg(c, "Invalid node client ID", err)
		return
	}
	user := requireStaffWrite(c, "clients:edit", 0, "Permission denied to toggle client status")
	if user == nil {
		return
	}
	if !a.ensureClientWriteScope(c, user, id, "Permission denied: client is outside your allowed scope") {
		return
	}

	needRestart, err := a.nodeClientService.Toggle(id)
	if err != nil {
		jsonMsg(c, "Failed to toggle node client", err)
		return
	}

	if needRestart {
		a.xrayService.SetToNeedRestart()
		go func() {
			_ = a.xrayService.RestartXray(true)
		}()
	}
	jsonMsg(c, "Node client toggled", nil)
}

func toInt64(val interface{}) int64 {
	switch v := val.(type) {
	case int64:
		return v
	case int:
		return int64(v)
	case int32:
		return int64(v)
	case float64:
		return int64(v)
	case float32:
		return int64(v)
	case json.Number:
		if n, err := v.Int64(); err == nil {
			return n
		}
	case string:
		if n, err := strconv.ParseInt(strings.TrimSpace(v), 10, 64); err == nil {
			return n
		}
	}
	return 0
}

func toInt(val interface{}) int {
	switch v := val.(type) {
	case int:
		return v
	case int64:
		return int(v)
	case int32:
		return int(v)
	case float64:
		return int(v)
	case float32:
		return int(v)
	case json.Number:
		if n, err := v.Int64(); err == nil {
			return int(n)
		}
	case string:
		if n, err := strconv.Atoi(strings.TrimSpace(v)); err == nil {
			return n
		}
	}
	return 0
}

func (a *NodeClientController) getDevices(c *gin.Context) {
	user := requireLoginUser(c)
	if user == nil {
		return
	}
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		jsonMsg(c, "Invalid client ID", err)
		return
	}
	if !a.ensureClientScope(c, user, id, "Access denied to client devices") {
		return
	}
	devices, err := a.nodeClientService.GetDevices(id)
	if err != nil {
		jsonMsg(c, "Failed to get client devices", err)
		return
	}
	jsonObj(c, devices, nil)
}

func (a *NodeClientController) clearDevices(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		jsonMsg(c, "Invalid client ID", err)
		return
	}
	user := requireStaffWrite(c, "clients:edit", 0, "Permission denied to clear client devices")
	if user == nil {
		return
	}
	if !a.ensureClientWriteScope(c, user, id, "Permission denied: client is outside your allowed scope") {
		return
	}
	if err := a.nodeClientService.ClearDevices(id); err != nil {
		jsonMsg(c, "Failed to clear client devices", err)
		return
	}
	jsonMsg(c, "Client devices cleared", nil)
}

