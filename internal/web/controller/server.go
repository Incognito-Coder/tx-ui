package controller

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"time"

	"x-ui/internal/database/model"
	"x-ui/internal/logger"
	"x-ui/internal/sub"
	"x-ui/internal/web/global"
	"x-ui/internal/web/service"
	"x-ui/internal/web/session"

	"github.com/gin-gonic/gin"
	"github.com/robfig/cron/v3"
)

var filenameRegex = regexp.MustCompile(`^[a-zA-Z0-9_\-.]+$`)

type ServerController struct {
	BaseController

	serverService  service.ServerService
	settingService service.SettingService

	statusMu          sync.RWMutex
	statusRefreshMu   sync.Mutex
	lastStatus        *service.Status
	lastGetStatusTime time.Time

	lastVersions        []string
	lastGetVersionsTime time.Time
	versionsMu          sync.RWMutex

	lastPanelVersions        []string
	lastGetPanelVersionsTime time.Time
}

func NewServerController(g *gin.RouterGroup) *ServerController {
	a := &ServerController{
		lastGetStatusTime: time.Now(),
	}
	a.initRouter(g)
	a.startTask()
	go a.refreshStatus()
	return a
}

func (a *ServerController) initRouter(g *gin.RouterGroup) {
	g.GET("/status", a.status)
	g.GET("/getXrayMetrics", a.getXrayMetrics)
	g.GET("/getXrayVersion", a.getXrayVersion)
	g.GET("/getConfigJson", a.getConfigJson)
	g.GET("/getDb", a.getDb)
	g.GET("/getNewUUID", a.getNewUUID)
	g.GET("/getNewX25519Cert", a.getNewX25519Cert)
	g.GET("/getNewCert", a.getNewCert)
	g.GET("/getNewmldsa65", a.getNewmldsa65)
	g.GET("/getNewmlkem768", a.getNewmlkem768)
	g.GET("/getNewVlessEnc", a.getNewVlessEnc)

	g.POST("/stopXrayService", a.stopXrayService)
	g.POST("/restartXrayService", a.restartXrayService)
	g.POST("/rollbackXrayConfig", a.rollbackXrayConfig)
	g.GET("/getRollbackStatus", a.getRollbackStatus)
	g.POST("/installPanel", a.installPanel)
	g.POST("/installPanel/:version", a.installPanel)
	g.GET("/getPanelVersions", a.getPanelVersions)
	g.POST("/installXray/:version", a.installXray)
	g.GET("/getGeoVersions", a.getGeoVersions)
	g.POST("/updateGeoFiles", a.updateGeoFiles)
	g.POST("/updateGeoFiles/:version", a.updateGeoFiles)
	g.POST("/logs/:count", a.getLogs)
	g.POST("/xraylogs/:count", a.getXrayLogs)
	g.POST("/importDB", a.importDB)
	g.POST("/getNewEchCert", a.getNewEchCert)
	g.POST("/setTunnel/:ip/:port/:user/:password", a.setTunnel)
	g.GET("/getSubTemplates", a.getSubTemplates)
	g.POST("/applySubTemplate", a.applySubTemplate)
	g.POST("/resetSubTemplate", a.resetSubTemplate)
	g.GET("/getSubTemplateContent", a.getSubTemplateContent)
	g.POST("/saveSubTemplateContent", a.saveSubTemplateContent)
	g.POST("/previewSubTemplate", a.previewSubTemplate)
	g.POST("/getMinecraftProfile", a.getMinecraftProfile)
}

func (a *ServerController) refreshStatus() {
	if !a.statusRefreshMu.TryLock() {
		return
	}
	defer a.statusRefreshMu.Unlock()

	a.statusMu.RLock()
	lastStatus := a.lastStatus
	a.statusMu.RUnlock()

	status := a.serverService.GetStatus(lastStatus)
	a.statusMu.Lock()
	a.lastStatus = status
	a.statusMu.Unlock()
}

func (a *ServerController) getNewCert(c *gin.Context) {
	if requireLoginUser(c) == nil {
		return
	}
	cert, err := a.serverService.GetNewCert()
	if err != nil {
		jsonMsg(c, "Error generating self-signed certificate", err)
		return
	}
	jsonObj(c, cert, nil)
}

func (a *ServerController) getNewmldsa65(c *gin.Context) {
	if requireLoginUser(c) == nil {
		return
	}
	cert, err := a.serverService.GetNewmldsa65()
	if err != nil {
		jsonMsg(c, I18nWeb(c, "pages.inbounds.toasts.getNewmldsa65Error"), err)
		return
	}
	jsonObj(c, cert, nil)
}

func (a *ServerController) startTask() {
	webServer := global.GetWebServer()
	c := webServer.GetCron()
	statusJob := cron.SkipIfStillRunning(cron.DefaultLogger)(cron.FuncJob(func() {
		a.statusMu.RLock()
		lastGetStatusTime := a.lastGetStatusTime
		a.statusMu.RUnlock()
		now := time.Now()
		if now.Sub(lastGetStatusTime) > 15*time.Second {
			return
		}
		a.refreshStatus()
	}))
	_, _ = c.AddJob("@every 5s", statusJob)
}

func (a *ServerController) status(c *gin.Context) {
	if requireLoginUser(c) == nil {
		return
	}
	a.statusMu.RLock()
	status := a.lastStatus
	a.statusMu.RUnlock()

	// Ensure first dashboard load or return from another page after >15s idle gets live data immediately.
	if status == nil || time.Since(status.T) > 10*time.Second {
		a.refreshStatus()
	}

	a.statusMu.Lock()
	a.lastGetStatusTime = time.Now()
	status = a.lastStatus
	a.statusMu.Unlock()
	jsonObj(c, status, nil)
}

func (a *ServerController) getXrayMetrics(c *gin.Context) {
	if requireLoginUser(c) == nil {
		return
	}
	metrics, err := a.serverService.GetXrayMetrics()
	if err != nil {
		jsonMsg(c, I18nWeb(c, "pages.xray.metrics.fetchError"), err)
		return
	}
	jsonObj(c, metrics, nil)
}

func (a *ServerController) getXrayVersion(c *gin.Context) {
	if requireLoginUser(c) == nil {
		return
	}
	now := time.Now()
	a.versionsMu.RLock()
	cachedVersions := a.lastVersions
	cachedTime := a.lastGetVersionsTime
	a.versionsMu.RUnlock()
	if now.Sub(cachedTime) <= time.Minute && cachedVersions != nil {
		jsonObj(c, cachedVersions, nil)
		return
	}

	versions, err := a.serverService.GetXrayVersions()
	if err != nil {
		jsonMsg(c, I18nWeb(c, "getVersion"), err)
		return
	}

	a.versionsMu.Lock()
	a.lastVersions = versions
	a.lastGetVersionsTime = time.Now()
	a.versionsMu.Unlock()

	jsonObj(c, versions, nil)
}

func (a *ServerController) installXray(c *gin.Context) {
	loginUser := session.GetLoginUser(c)
	if loginUser == nil || !loginUser.CanXray() {
		pureJsonMsg(c, http.StatusForbidden, false, I18nWeb(c, "pages.forbidden.xrayOpsDenied"))
		return
	}
	version := c.Param("version")
	err := a.serverService.UpdateXray(version)
	jsonMsg(c, I18nWeb(c, "install")+" xray", err)
}

func (a *ServerController) getGeoVersions(c *gin.Context) {
	if requireLoginUser(c) == nil {
		return
	}
	versions, err := a.serverService.GetGeoVersions()
	if err != nil {
		jsonMsg(c, I18nWeb(c, "getVersion"), err)
		return
	}
	jsonObj(c, versions, nil)
}

func (a *ServerController) updateGeoFiles(c *gin.Context) {
	loginUser := session.GetLoginUser(c)
	if loginUser == nil || !loginUser.CanGeo() {
		pureJsonMsg(c, http.StatusForbidden, false, I18nWeb(c, "pages.forbidden.geoOpsDenied"))
		return
	}
	version := c.Param("version")
	if version == "" {
		version = c.Query("version")
	}
	err := a.serverService.UpdateGeoFiles(version)
	jsonMsg(c, "update geo files", err)
}

func (a *ServerController) stopXrayService(c *gin.Context) {
	loginUser := session.GetLoginUser(c)
	if loginUser == nil || !loginUser.CanXray() {
		pureJsonMsg(c, http.StatusForbidden, false, I18nWeb(c, "pages.forbidden.xrayOpsDenied"))
		return
	}
	a.statusMu.Lock()
	a.lastGetStatusTime = time.Now()
	a.statusMu.Unlock()
	err := a.serverService.StopXrayService()
	if err != nil {
		jsonMsg(c, "", err)
		return
	}
	jsonMsg(c, "Xray stopped", err)
}

func (a *ServerController) restartXrayService(c *gin.Context) {
	loginUser := session.GetLoginUser(c)
	if loginUser == nil || !loginUser.CanXray() {
		pureJsonMsg(c, http.StatusForbidden, false, I18nWeb(c, "pages.forbidden.xrayOpsDenied"))
		return
	}
	err := a.serverService.RestartXrayService()
	if err != nil {
		jsonMsg(c, "", err)
		return
	}
	jsonMsg(c, "Xray restarted", err)
}

func (a *ServerController) rollbackXrayConfig(c *gin.Context) {
	loginUser := session.GetLoginUser(c)
	if loginUser == nil || !loginUser.CanXray() {
		pureJsonMsg(c, http.StatusForbidden, false, I18nWeb(c, "pages.forbidden.xrayOpsDenied"))
		return
	}
	err := a.serverService.RollbackXrayConfig()
	if err != nil {
		jsonMsg(c, I18nWeb(c, "pages.server.rollbackFailed"), err)
		return
	}
	jsonMsg(c, I18nWeb(c, "pages.server.rollbackSuccess"), nil)
}

func (a *ServerController) getRollbackStatus(c *gin.Context) {
	if requireLoginUser(c) == nil {
		return
	}
	jsonObj(c, a.serverService.GetXrayRollbackStatus(), nil)
}

func (a *ServerController) getPanelVersions(c *gin.Context) {
	if requireLoginUser(c) == nil {
		return
	}
	now := time.Now()
	a.versionsMu.RLock()
	cachedVersions := a.lastPanelVersions
	cachedTime := a.lastGetPanelVersionsTime
	a.versionsMu.RUnlock()
	if now.Sub(cachedTime) <= time.Minute && cachedVersions != nil {
		jsonObj(c, cachedVersions, nil)
		return
	}

	versions, err := a.serverService.GetPanelVersions()
	if err != nil {
		jsonMsg(c, I18nWeb(c, "getVersion"), err)
		return
	}

	a.versionsMu.Lock()
	a.lastPanelVersions = versions
	a.lastGetPanelVersionsTime = time.Now()
	a.versionsMu.Unlock()

	jsonObj(c, versions, nil)
}

func (a *ServerController) installPanel(c *gin.Context) {
	loginUser := session.GetLoginUser(c)
	if loginUser == nil || !loginUser.IsAdmin() {
		pureJsonMsg(c, http.StatusForbidden, false, I18nWeb(c, "pages.forbidden.adminRequired"))
		return
	}
	version := c.Param("version")
	if version == "" {
		version = c.Query("version")
	}
	if version == "" {
		var req struct {
			Version string `json:"version"`
		}
		_ = c.ShouldBindJSON(&req)
		version = req.Version
	}

	err := a.serverService.UpdatePanel(version)
	if err != nil {
		jsonMsg(c, I18nWeb(c, "pages.index.installingPanel"), err)
		return
	}

	jsonMsg(c, I18nWeb(c, "pages.index.installingPanel"), nil)

	go func() {
		time.Sleep(1500 * time.Millisecond)
		if runtime.GOOS == "linux" {
			if _, err := exec.LookPath("systemctl"); err == nil {
				if err := exec.Command("systemctl", "restart", "x-ui").Run(); err == nil {
					return
				} else {
					logger.Warning("systemctl restart failed, trying fallback:", err)
				}
			}
			if _, err := os.Stat("/etc/init.d/x-ui"); err == nil {
				if err := exec.Command("/etc/init.d/x-ui", "restart").Run(); err == nil {
					return
				} else {
					logger.Warning("/etc/init.d/x-ui restart failed, triggering internal restart:", err)
				}
			}
			if _, err := exec.LookPath("rc-service"); err == nil {
				if err := exec.Command("rc-service", "x-ui", "restart").Run(); err == nil {
					return
				}
			}
		}
		global.TriggerRestart()
	}()
}

func (a *ServerController) setTunnel(c *gin.Context) {
	loginUser := session.GetLoginUser(c)
	if loginUser == nil || !loginUser.IsAdmin() {
		pureJsonMsg(c, http.StatusForbidden, false, I18nWeb(c, "pages.forbidden.adminRequired"))
		return
	}
	err := a.serverService.ApplyTunnel(c.Param("ip"), c.Param("port"), c.Param("user"), c.Param("password"))
	jsonMsg(c, I18nWeb(c, "pages.xray.tunnel.applied"), err)
}

func (a *ServerController) getLogs(c *gin.Context) {
	if requireUserPermission(c, func(u *model.User) bool { return u.HasPermission("logs:read") }, "Permission denied: log read permission required") == nil {
		return
	}
	count := c.Param("count")
	level := c.PostForm("level")
	syslog := c.PostForm("syslog")
	logs := a.serverService.GetLogs(count, level, syslog)
	jsonObj(c, logs, nil)
}

func (a *ServerController) getXrayLogs(c *gin.Context) {
	if requireUserPermission(c, func(u *model.User) bool { return u.HasPermission("logs:read") }, "Permission denied: Xray log read permission required") == nil {
		return
	}
	count := c.Param("count")
	filter := c.PostForm("filter")
	showDirect := c.PostForm("showDirect")
	showBlocked := c.PostForm("showBlocked")
	showProxy := c.PostForm("showProxy")

	var freedoms []string
	var blackholes []string

	//getting tags for freedom and blackhole outbounds
	config, err := a.settingService.GetDefaultXrayConfig()
	if err == nil && config != nil {
		if cfgMap, ok := config.(map[string]interface{}); ok {
			if outbounds, ok := cfgMap["outbounds"].([]interface{}); ok {
				for _, outbound := range outbounds {
					if obMap, ok := outbound.(map[string]interface{}); ok {
						switch obMap["protocol"] {
						case "freedom":
							if tag, ok := obMap["tag"].(string); ok {
								freedoms = append(freedoms, tag)
							}
						case "blackhole":
							if tag, ok := obMap["tag"].(string); ok {
								blackholes = append(blackholes, tag)
							}
						}
					}
				}
			}
		}
	}

	if len(freedoms) == 0 {
		freedoms = []string{"direct"}
	}
	if len(blackholes) == 0 {
		blackholes = []string{"blocked"}
	}

	logs := a.serverService.GetXrayLogs(count, filter, showDirect, showBlocked, showProxy, freedoms, blackholes)
	jsonObj(c, logs, nil)
}

func (a *ServerController) getConfigJson(c *gin.Context) {
	if requireAdminUser(c) == nil {
		return
	}
	configJson, err := a.serverService.GetConfigJson()
	if err != nil {
		jsonMsg(c, "get config.json", err)
		return
	}
	jsonObj(c, configJson, nil)
}

func (a *ServerController) getDb(c *gin.Context) {
	loginUser := session.GetLoginUser(c)
	if loginUser == nil || !loginUser.CanBackup() {
		pureJsonMsg(c, http.StatusForbidden, false, I18nWeb(c, "pages.forbidden.databaseDenied"))
		return
	}
	db, err := a.serverService.GetDb()
	if err != nil {
		jsonMsg(c, "get Database", err)
		return
	}

	filename := "x-ui.db"

	if !isValidFilename(filename) {
		c.AbortWithError(http.StatusBadRequest, fmt.Errorf("invalid filename"))
		return
	}

	// Set the headers for the response
	c.Header("Content-Type", "application/octet-stream")
	c.Header("Content-Disposition", "attachment; filename="+filename)

	// Write the file contents to the response
	c.Writer.Write(db)
}

func isValidFilename(filename string) bool {
	// Validate that the filename only contains allowed characters
	return filenameRegex.MatchString(filename)
}

func (a *ServerController) importDB(c *gin.Context) {
	loginUser := session.GetLoginUser(c)
	if loginUser == nil || !loginUser.CanRestore() {
		pureJsonMsg(c, http.StatusForbidden, false, I18nWeb(c, "pages.forbidden.databaseDenied"))
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 256<<20)
	// Get the file from the request body
	file, _, err := c.Request.FormFile("db")
	if err != nil {
		jsonMsg(c, "Error reading db file", err)
		return
	}
	defer file.Close()
	defer func() {
		a.statusMu.Lock()
		a.lastGetStatusTime = time.Now()
		a.statusMu.Unlock()
	}()
	// Import it
	err = a.serverService.ImportDB(file)
	if err != nil {
		jsonMsg(c, "", err)
		return
	}
	basePath, err := a.settingService.GetBasePath()
	if err != nil {
		jsonMsg(c, "get restored panel path", err)
		return
	}
	jsonObj(c, gin.H{"basePath": basePath}, nil)
}

func (a *ServerController) getNewX25519Cert(c *gin.Context) {
	if requireLoginUser(c) == nil {
		return
	}
	cert, err := a.serverService.GetNewX25519Cert()
	if err != nil {
		jsonMsg(c, "get x25519 certificate", err)
		return
	}
	jsonObj(c, cert, nil)
}
func (a *ServerController) getNewEchCert(c *gin.Context) {
	if requireLoginUser(c) == nil {
		return
	}
	var body struct {
		SNI string `json:"sni" form:"sni"`
	}
	_ = c.ShouldBind(&body)
	sni := strings.TrimSpace(body.SNI)
	if sni == "" {
		sni = strings.TrimSpace(c.PostForm("sni"))
	}
	if sni == "" {
		sni = strings.TrimSpace(c.Query("sni"))
	}
	if sni == "" {
		jsonMsg(c, I18nWeb(c, "pages.inbounds.toasts.sniRequiredForEch"), errors.New("sni cannot be empty"))
		return
	}
	cert, err := a.serverService.GetNewEchCert(sni)
	if err != nil {
		jsonMsg(c, "get ech certificate", err)
		return
	}
	jsonObj(c, cert, nil)
}

func (a *ServerController) getNewVlessEnc(c *gin.Context) {
	if requireLoginUser(c) == nil {
		return
	}
	out, err := a.serverService.GetNewVlessEnc()
	if err != nil {
		jsonMsg(c, I18nWeb(c, "pages.inbounds.toasts.getNewVlessEncError"), err)
		return
	}
	jsonObj(c, out, nil)
}

func (a *ServerController) getNewUUID(c *gin.Context) {
	if requireLoginUser(c) == nil {
		return
	}
	uuidResp, err := a.serverService.GetNewUUID()
	if err != nil {
		jsonMsg(c, "Failed to generate UUID", err)
		return
	}

	jsonObj(c, uuidResp, nil)
}

func (a *ServerController) getNewmlkem768(c *gin.Context) {
	if requireLoginUser(c) == nil {
		return
	}
	out, err := a.serverService.GetNewmlkem768()
	if err != nil {
		jsonMsg(c, "Failed to generate mlkem768 keys", err)
		return
	}
	jsonObj(c, out, nil)
}

func (a *ServerController) getSubTemplates(c *gin.Context) {
	if requireLoginUser(c) == nil {
		return
	}
	res, err := a.serverService.GetSubTemplates()
	if err != nil {
		jsonMsg(c, I18nWeb(c, "pages.server.loadError"), err)
		return
	}
	jsonObj(c, res, nil)
}

func (a *ServerController) applySubTemplate(c *gin.Context) {
	loginUser := session.GetLoginUser(c)
	if loginUser == nil || !loginUser.IsAdmin() {
		pureJsonMsg(c, http.StatusForbidden, false, I18nWeb(c, "pages.forbidden.templateDenied"))
		return
	}
	type form struct {
		URL string `json:"url" form:"url"`
	}
	var f form
	if err := c.ShouldBind(&f); err != nil {
		jsonMsg(c, I18nWeb(c, "pages.server.loadError"), err)
		return
	}
	if !isAllowedSubTemplateURL(f.URL) {
		jsonMsg(c, I18nWeb(c, "pages.server.loadError"), fmt.Errorf("%s", I18nWeb(c, "pages.settings.subTemplateModalAllowedUrlsOnly")))
		return
	}
	err := a.serverService.ApplySubTemplateFromGithub(f.URL)
	if err != nil {
		pureJsonMsg(c, http.StatusOK, false, err.Error())
		return
	}
	jsonMsg(c, I18nWeb(c, "pages.settings.subTemplateModalDownloadSuccess"), nil)
}

// isAllowedSubTemplateURL restricts sub-template downloads to GitHub hosts only,
// preventing SSRF via arbitrary or redirect-controlled destinations.
func isAllowedSubTemplateURL(rawURL string) bool {
	u, err := url.Parse(rawURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return false
	}
	host := strings.ToLower(u.Hostname())
	return host == "github.com" || host == "raw.githubusercontent.com"
}

func (a *ServerController) resetSubTemplate(c *gin.Context) {
	loginUser := session.GetLoginUser(c)
	if loginUser == nil || !loginUser.IsAdmin() {
		pureJsonMsg(c, http.StatusForbidden, false, I18nWeb(c, "pages.forbidden.templateDenied"))
		return
	}
	err := a.serverService.ResetSubTemplate()
	if err != nil {
		pureJsonMsg(c, http.StatusOK, false, err.Error())
		return
	}
	jsonMsg(c, I18nWeb(c, "pages.settings.subTemplateModalResetSuccessMsg"), nil)
}

type SubTemplateContentForm struct {
	Content string `json:"content" form:"content"`
}

func (a *ServerController) getSubTemplateContent(c *gin.Context) {
	if requireAdminUser(c) == nil {
		return
	}
	result, err := sub.GetSubTemplateContent()
	if err != nil {
		jsonMsg(c, err.Error(), err)
		return
	}
	jsonObj(c, result, nil)
}

func (a *ServerController) saveSubTemplateContent(c *gin.Context) {
	loginUser := session.GetLoginUser(c)
	if loginUser == nil || !loginUser.IsAdmin() {
		pureJsonMsg(c, http.StatusForbidden, false, I18nWeb(c, "pages.forbidden.templateDenied"))
		return
	}
	f := &SubTemplateContentForm{}
	err := c.ShouldBind(f)
	if err != nil {
		jsonMsg(c, "Invalid request", err)
		return
	}
	err = sub.SaveSubTemplateContent(f.Content)
	if err != nil {
		jsonMsg(c, err.Error(), err)
		return
	}
	_ = a.settingService.SetSubCustomUI(true)
	jsonMsg(c, "Template saved and applied successfully", nil)
}

func (a *ServerController) previewSubTemplate(c *gin.Context) {
	if requireAdminUser(c) == nil {
		return
	}
	f := &SubTemplateContentForm{}
	if err := c.ShouldBind(f); err != nil && !errors.Is(err, io.EOF) {
		pureJsonMsg(c, http.StatusBadRequest, false, err.Error())
		return
	}
	htmlOutput, err := sub.PreviewSubTemplate(f.Content)
	if err != nil {
		jsonMsg(c, err.Error(), err)
		return
	}
	jsonObj(c, htmlOutput, nil)
}

func (a *ServerController) getMinecraftProfile(c *gin.Context) {
	if requireLoginUser(c) == nil {
		return
	}
	profile, err := a.serverService.GetMinecraftProfile(c.PostForm("username"))
	if err != nil {
		jsonMsg(c, "get Minecraft profile", err)
		return
	}
	jsonObj(c, profile, nil)
}
