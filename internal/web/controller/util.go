package controller

import (
	"net"
	"net/http"
	stdpath "path"
	"strings"

	"x-ui/config"
	"x-ui/internal/database/model"
	"x-ui/internal/logger"
	"x-ui/internal/web/entity"
	"x-ui/internal/web/session"

	"github.com/gin-gonic/gin"
)

func getRemoteIp(c *gin.Context) string {
	if value := strings.TrimSpace(c.GetHeader("X-Real-IP")); value != "" {
		if ip := net.ParseIP(value); ip != nil {
			return ip.String()
		}
	}
	if value := c.GetHeader("X-Forwarded-For"); value != "" {
		for _, part := range strings.Split(value, ",") {
			trimmed := strings.TrimSpace(part)
			if ip := net.ParseIP(trimmed); ip != nil {
				return ip.String()
			}
		}
	}
	addr := c.Request.RemoteAddr
	if ip, _, err := net.SplitHostPort(addr); err == nil {
		return ip
	}
	return strings.Trim(addr, "[]")
}

func jsonMsg(c *gin.Context, msg string, err error) {
	jsonMsgObj(c, msg, nil, err)
}

func jsonObj(c *gin.Context, obj interface{}, err error) {
	jsonMsgObj(c, "", obj, err)
}

func jsonMsgObj(c *gin.Context, msg string, obj interface{}, err error) {
	m := entity.Msg{
		Obj: obj,
	}
	if err == nil {
		m.Success = true
		if msg != "" {
			m.Msg = msg + " " + I18nWeb(c, "success")
		}
	} else {
		m.Success = false
		m.Msg = msg + " " + I18nWeb(c, "fail") + ": " + err.Error()
		logger.Warning(msg+" "+I18nWeb(c, "fail")+": ", err)
	}
	c.JSON(http.StatusOK, m)
}

func pureJsonMsg(c *gin.Context, statusCode int, success bool, msg string) {
	c.JSON(statusCode, entity.Msg{
		Success: success,
		Msg:     msg,
	})
}

func requireLoginUser(c *gin.Context) *model.User {
	user := session.GetLoginUser(c)
	if user == nil {
		pureJsonMsg(c, http.StatusUnauthorized, false, I18nWeb(c, "pages.login.loginAgain"))
		c.Abort()
		return nil
	}
	return user
}

func requireAdminUser(c *gin.Context) *model.User {
	user := requireLoginUser(c)
	if user == nil {
		return nil
	}
	if !user.IsAdmin() {
		pureJsonMsg(c, http.StatusForbidden, false, I18nWeb(c, "pages.forbidden.adminRequired"))
		c.Abort()
		return nil
	}
	return user
}

func requireUserPermission(c *gin.Context, allowed func(*model.User) bool, deniedMsg string) *model.User {
	user := requireLoginUser(c)
	if user == nil {
		return nil
	}
	if allowed != nil && !allowed(user) {
		if deniedMsg == "" {
			deniedMsg = "Permission denied"
		}
		pureJsonMsg(c, http.StatusForbidden, false, deniedMsg)
		c.Abort()
		return nil
	}
	return user
}

// requireStaffWrite enforces authenticated non-viewer write permission and optional inbound scope.
func requireStaffWrite(c *gin.Context, perm string, inboundId int, deniedMsg string) *model.User {
	return requireUserPermission(c, func(u *model.User) bool {
		if u.IsAdmin() {
			return true
		}
		if u.Role == "viewer" {
			return false
		}
		if perm != "" && !u.HasPermission(perm) {
			return false
		}
		if inboundId > 0 && !u.CanAccessInbound(inboundId) {
			return false
		}
		return true
	}, deniedMsg)
}

func html(c *gin.Context, name string, title string, data gin.H) {
	htmlStatus(c, http.StatusOK, name, title, data)
}

func requireBackupUser(c *gin.Context) *model.User {
	return requireUserPermission(c, func(u *model.User) bool {
		return u.CanBackup()
	}, I18nWeb(c, "pages.forbidden.databaseDenied"))
}

func sanitizeHostHeader(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if idx := strings.IndexByte(raw, ','); idx >= 0 {
		raw = strings.TrimSpace(raw[:idx])
	}
	if strings.ContainsAny(raw, " \t\r\n/\\@?#'\"<>") {
		return ""
	}
	if host, _, err := net.SplitHostPort(raw); err == nil {
		raw = host
	} else if strings.HasPrefix(raw, "[") && strings.HasSuffix(raw, "]") {
		raw = strings.Trim(raw, "[]")
	} else if strings.Count(raw, ":") == 1 {
		hostPart, _, _ := strings.Cut(raw, ":")
		raw = hostPart
	}
	return raw
}

func htmlStatus(c *gin.Context, status int, name string, title string, data gin.H) {
	if data == nil {
		data = gin.H{}
	}
	data["title"] = title
	if _, exists := data["user"]; !exists {
		data["user"] = session.GetLoginUser(c)
	}
	host := sanitizeHostHeader(c.GetHeader("X-Forwarded-Host"))
	if host == "" {
		if realIP := net.ParseIP(strings.TrimSpace(c.GetHeader("X-Real-IP"))); realIP != nil {
			host = realIP.String()
		}
	}
	if host == "" {
		host = sanitizeHostHeader(c.Request.Host)
	}
	data["host"] = host
	data["request_uri"] = c.Request.URL.Path
	if _, exists := data["base_path"]; !exists {
		data["base_path"] = c.GetString("base_path")
	}
	renderedData := getContext(data)
	if rawRenderer, exists := c.Get("html_renderer"); exists {
		if renderer, ok := rawRenderer.(func(*gin.Context, int, string, any) error); ok && renderer != nil {
			if err := renderer(c, status, name, renderedData); err == nil {
				return
			}
		}
	}
	c.HTML(status, name, renderedData)
}

func render403(c *gin.Context, reasonKey string) {
	reason := ""
	if reasonKey != "" {
		reason = I18nWeb(c, reasonKey)
		if reason == "" {
			reason = reasonKey
		}
	} else {
		reason = I18nWeb(c, "pages.forbidden.adminRequired")
	}
	htmlStatus(c, http.StatusForbidden, "403.html", "pages.forbidden.title", gin.H{
		"reason": reason,
	})
	c.Abort()
}

func isPathWithinBasePath(reqPath string, basePath string) bool {
	if basePath == "" || basePath == "/" {
		return true
	}
	if !strings.HasSuffix(basePath, "/") {
		basePath += "/"
	}
	cleaned := stdpath.Clean(reqPath)
	if !strings.HasSuffix(cleaned, "/") {
		cleaned += "/"
	}
	return strings.HasPrefix(cleaned, basePath)
}

func Render404(c *gin.Context) {
	basePath := c.GetString("base_path")
	reqPath := c.Request.URL.Path
	if isAjax(c) || strings.Contains(c.GetHeader("Accept"), "application/json") ||
		(basePath != "" && (strings.HasPrefix(reqPath, basePath+"api/") || strings.HasPrefix(reqPath, basePath+"server/"))) ||
		strings.HasPrefix(reqPath, "/api/") || strings.HasPrefix(reqPath, "/server/") {
		pureJsonMsg(c, http.StatusNotFound, false, I18nWeb(c, "pages.notFound.title"))
		c.Abort()
		return
	}
	data := gin.H{}
	if !isPathWithinBasePath(reqPath, basePath) || session.GetLoginUser(c) == nil {
		// Omit user session and base_path so unauthenticated or out-of-basePath
		// 404 responses never reveal the panel address or render navigation links.
		data["user"] = (*model.User)(nil)
		data["base_path"] = ""
	}
	htmlStatus(c, http.StatusNotFound, "404.html", "pages.notFound.title", data)
	c.Abort()
}

func render404(c *gin.Context) {
	Render404(c)
}

func getContext(h gin.H) gin.H {
	a := gin.H{
		"cur_ver": config.GetVersion(),
	}
	for key, value := range h {
		a[key] = value
	}
	return a
}

func isAjax(c *gin.Context) bool {
	return c.GetHeader("X-Requested-With") == "XMLHttpRequest"
}
