package controller

import (
	"fmt"
	"net/http"
	"strconv"

	"x-ui/internal/database/model"
	"x-ui/internal/web/service"
	"x-ui/internal/web/session"

	"github.com/gin-gonic/gin"
)

type NodeController struct {
	nodeService service.NodeService
}

func NewNodeController(g *gin.RouterGroup) *NodeController {
	a := &NodeController{}
	a.initRouter(g)
	return a
}

func (a *NodeController) initRouter(g *gin.RouterGroup) {
	// Summary list is safe for non-admin staff/viewers who resolve remote node names/addresses on Inbounds & Clients pages.
	g.GET("/summaries", a.getSummaries)

	// Administrative node management endpoints.
	admin := g.Group("")
	admin.Use(a.requireAdmin)
	admin.GET("/list", a.getNodes)
	admin.GET("/get/:id", a.getNode)
	admin.GET("/defaultTemplate", a.getDefaultTemplate)
	admin.POST("/add", a.addNode)
	admin.POST("/update/:id", a.updateNode)
	admin.POST("/del/:id", a.deleteNode)
	admin.POST("/:id/test", a.testNode)
	admin.POST("/:id/sync", a.syncNode)
	admin.POST("/syncAll", a.syncAllNodes)
	admin.POST("/:id/stop", a.stopNode)
	admin.POST("/:id/regenerateCert", a.regenerateCert)
	admin.POST("/:id/resetTraffic", a.resetTraffic)
	admin.GET("/:id/install", a.getInstall)
	admin.GET("/:id/logs", a.getLogs)
}

func (a *NodeController) requireAdmin(c *gin.Context) {
	user := session.GetLoginUser(c)
	if user == nil || !user.IsAdmin() {
		pureJsonMsg(c, http.StatusForbidden, false, "Permission denied: admin role required")
		c.Abort()
		return
	}
	c.Next()
}

func (a *NodeController) getSummaries(c *gin.Context) {
	summaries, err := a.nodeService.GetNodeSummaries()
	if err != nil {
		jsonMsg(c, "Failed to load nodes", err)
		return
	}
	jsonObj(c, summaries, nil)
}

func (a *NodeController) getNodes(c *gin.Context) {
	nodes, err := a.nodeService.GetAllNodes()
	if err != nil {
		jsonMsg(c, "Failed to load nodes", err)
		return
	}
	jsonObj(c, nodes, nil)
}

func (a *NodeController) getNode(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		jsonMsg(c, "Invalid node ID", err)
		return
	}
	n, err := a.nodeService.GetNode(id)
	if err != nil {
		jsonMsg(c, "Node not found", err)
		return
	}
	jsonObj(c, n, nil)
}

func (a *NodeController) getDefaultTemplate(c *gin.Context) {
	jsonObj(c, a.nodeService.GetDefaultNodeTemplate(), nil)
}

func (a *NodeController) addNode(c *gin.Context) {
	var n model.Node
	if err := c.ShouldBind(&n); err != nil {
		jsonMsg(c, "Invalid node parameters", err)
		return
	}
	created, err := a.nodeService.CreateNode(&n)
	if err != nil {
		jsonMsg(c, "Failed to create node", err)
		return
	}
	jsonMsgObj(c, "Node created successfully", created, nil)
}

func (a *NodeController) updateNode(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		jsonMsg(c, "Invalid node ID", err)
		return
	}
	var patch model.Node
	if err := c.ShouldBind(&patch); err != nil {
		jsonMsg(c, "Invalid node parameters", err)
		return
	}
	updated, err := a.nodeService.UpdateNode(id, &patch)
	if err != nil {
		jsonMsg(c, "Failed to update node", err)
		return
	}
	jsonMsgObj(c, "Node updated successfully", updated, nil)
}

func (a *NodeController) deleteNode(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		jsonMsg(c, "Invalid node ID", err)
		return
	}
	force := c.Query("force") == "true"
	if err := a.nodeService.DeleteNode(id, force); err != nil {
		jsonMsg(c, err.Error(), err)
		return
	}
	jsonMsg(c, "Node deleted successfully", nil)
}

func (a *NodeController) testNode(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		jsonMsg(c, "Invalid node ID", err)
		return
	}
	health, pingMs, err := service.TestNode(id)
	if err != nil {
		jsonMsg(c, fmt.Sprintf("Connection failed: %v", err), err)
		return
	}
	jsonObj(c, gin.H{
		"health": health,
		"pingMs": pingMs,
	}, nil)
}

func (a *NodeController) syncNode(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		jsonMsg(c, "Invalid node ID", err)
		return
	}
	force := c.Query("force") == "true"
	if err := service.SyncNode(id, force); err != nil {
		jsonMsg(c, fmt.Sprintf("Failed to sync node: %v", err), err)
		return
	}
	jsonMsg(c, "Node Xray synchronized and started successfully", nil)
}

func (a *NodeController) syncAllNodes(c *gin.Context) {
	force := c.Query("force") == "true"
	service.SyncAllEnabledNodes(force)
	jsonMsg(c, "All enabled nodes synchronized", nil)
}

func (a *NodeController) stopNode(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		jsonMsg(c, "Invalid node ID", err)
		return
	}
	if err := service.StopNode(id); err != nil {
		jsonMsg(c, fmt.Sprintf("Failed to stop node Xray: %v", err), err)
		return
	}
	jsonMsg(c, "Node Xray stopped", nil)
}

func (a *NodeController) regenerateCert(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		jsonMsg(c, "Invalid node ID", err)
		return
	}
	n, err := a.nodeService.RegenerateCredentials(id)
	if err != nil {
		jsonMsg(c, "Failed to regenerate credentials", err)
		return
	}
	jsonMsgObj(c, "Credentials regenerated successfully", n, nil)
}

func (a *NodeController) resetTraffic(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		jsonMsg(c, "Invalid node ID", err)
		return
	}
	if err := a.nodeService.ResetTraffic(id); err != nil {
		jsonMsg(c, "Failed to reset node traffic", err)
		return
	}
	jsonMsg(c, "Node traffic reset successfully", nil)
}

func (a *NodeController) getInstall(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		jsonMsg(c, "Invalid node ID", err)
		return
	}
	details, err := a.nodeService.GetInstallDetails(id)
	if err != nil {
		jsonMsg(c, "Failed to generate install script", err)
		return
	}
	jsonObj(c, details, nil)
}

func (a *NodeController) getLogs(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		jsonMsg(c, "Invalid node ID", err)
		return
	}
	limit := 200
	if rawLim := c.Query("limit"); rawLim != "" {
		if v, convErr := strconv.Atoi(rawLim); convErr == nil && v > 0 {
			limit = v
		}
	}
	logsResp, err := service.GetRemoteNodeLogs(id, limit)
	if err != nil {
		jsonMsg(c, fmt.Sprintf("Failed to fetch node logs: %v", err), err)
		return
	}
	jsonObj(c, logsResp, nil)
}
