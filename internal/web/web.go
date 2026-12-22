package web

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/tls"
	"embed"
	"errors"
	"fmt"
	"html/template"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"x-ui/config"
	"x-ui/internal/amneziawgnet"
	"x-ui/internal/logger"
	"x-ui/internal/mtproto"
	"x-ui/internal/util/common"
	"x-ui/internal/web/controller"
	"x-ui/internal/web/job"
	"x-ui/internal/web/locale"
	"x-ui/internal/web/middleware"
	"x-ui/internal/web/network"
	"x-ui/internal/web/service"

	"github.com/gin-contrib/gzip"
	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
	"github.com/robfig/cron/v3"
)

//go:embed assets
var assetsFS embed.FS

//go:embed html/*
var htmlFS embed.FS

//go:embed translation/*
var i18nFS embed.FS

var startTime = time.Now()

type wrapAssetsFS struct {
	embed.FS
}

func (f *wrapAssetsFS) Open(name string) (fs.File, error) {
	assetPath := "assets/" + name
	file, err := f.FS.Open(assetPath)
	if err != nil {
		return nil, err
	}
	content, err := fs.ReadFile(f.FS, assetPath)
	if err != nil {
		info, statErr := file.Stat()
		if statErr != nil || !info.IsDir() {
			_ = file.Close()
			if statErr != nil {
				return nil, statErr
			}
			return nil, err
		}
		return &wrapAssetsFile{File: file}, nil
	}
	return &wrapAssetsFile{
		File:   file,
		reader: bytes.NewReader(content),
	}, nil
}

type wrapAssetsFile struct {
	fs.File
	reader *bytes.Reader
}

func (f *wrapAssetsFile) Read(p []byte) (int, error) {
	if f.reader != nil {
		return f.reader.Read(p)
	}
	return f.File.Read(p)
}

func (f *wrapAssetsFile) Seek(offset int64, whence int) (int64, error) {
	if f.reader == nil {
		return 0, fmt.Errorf("cannot seek directory")
	}
	return f.reader.Seek(offset, whence)
}

func (f *wrapAssetsFile) ReadDir(n int) ([]fs.DirEntry, error) {
	dir, ok := f.File.(fs.ReadDirFile)
	if !ok {
		return nil, fmt.Errorf("not a directory")
	}
	return dir.ReadDir(n)
}

func (f *wrapAssetsFile) Stat() (fs.FileInfo, error) {
	info, err := f.File.Stat()
	if err != nil {
		return nil, err
	}
	return &wrapAssetsFileInfo{
		FileInfo: info,
	}, nil
}

type wrapAssetsFileInfo struct {
	fs.FileInfo
}

func (f *wrapAssetsFileInfo) ModTime() time.Time {
	return startTime
}

type Server struct {
	httpServer *http.Server
	listener   net.Listener
	tlsConfig  *tls.Config
	tlsEnabled bool

	index *controller.IndexController
	panel *controller.XUIController
	api   *controller.APIController

	xrayService    service.XrayService
	settingService service.SettingService
	tgbotService   service.Tgbot

	cron *cron.Cron

	ctx    context.Context
	cancel context.CancelFunc
}

func NewServer() *Server {
	ctx, cancel := context.WithCancel(context.Background())
	return &Server{
		ctx:    ctx,
		cancel: cancel,
	}
}

func (s *Server) getHtmlFiles() ([]string, error) {
	files := make([]string, 0)
	dir, _ := os.Getwd()
	err := fs.WalkDir(os.DirFS(dir), "internal/web/html", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		files = append(files, path)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return files, nil
}

func (s *Server) getHtmlTemplate(funcMap template.FuncMap) (*template.Template, error) {
	t := template.New("").Funcs(funcMap)
	err := fs.WalkDir(htmlFS, "html", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.IsDir() {
			newT, err := t.ParseFS(htmlFS, path+"/*.html")
			if err != nil {
				if !strings.Contains(err.Error(), "pattern matches no files") {
					logger.Warning("failed to parse templates in ", path, ": ", err)
				}
				return nil
			}
			t = newT
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return t, nil
}

func (s *Server) initRouter() (*gin.Engine, error) {
	if config.IsDebug() {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.DefaultWriter = io.Discard
		gin.DefaultErrorWriter = io.Discard
		gin.SetMode(gin.ReleaseMode)
	}

	engine := gin.Default()

	webDomain, err := s.settingService.GetWebDomain()
	if err != nil {
		return nil, err
	}

	if webDomain != "" {
		engine.Use(middleware.DomainValidatorMiddleware(webDomain))
	}

	secret, err := s.settingService.GetSecret()
	if err != nil {
		return nil, err
	}

	basePath, err := s.settingService.GetBasePath()
	if err != nil {
		return nil, err
	}
	engine.Use(gzip.Gzip(gzip.DefaultCompression))
	assetsBasePath := basePath + "assets/"

	certFile, _ := s.settingService.GetCertFile()
	keyFile, _ := s.settingService.GetKeyFile()
	s.tlsConfig = nil
	s.tlsEnabled = false
	if certFile != "" || keyFile != "" {
		if cert, certErr := tls.LoadX509KeyPair(certFile, keyFile); certErr == nil {
			s.tlsConfig = &tls.Config{
				Certificates: []tls.Certificate{cert},
			}
			s.tlsEnabled = true
		} else {
			logger.Error("Error loading certificates:", certErr)
		}
	}

	authKey := sha256.Sum256(append([]byte("tx-ui-cookie-auth:"), secret...))
	encKey := sha256.Sum256(append([]byte("tx-ui-cookie-enc:"), secret...))
	store := cookie.NewStore(authKey[:], encKey[:])
	// Configure default session cookie options, including expiration (MaxAge)
	if sessionMaxAge, err := s.settingService.GetSessionMaxAge(); err == nil {
		store.Options(sessions.Options{
			Path:     "/",
			MaxAge:   sessionMaxAge * 60, // minutes -> seconds
			HttpOnly: true,
			Secure:   s.tlsEnabled,
			SameSite: http.SameSiteLaxMode,
		})
	}
	engine.Use(sessions.Sessions("tx-ui", store))
	engine.Use(func(c *gin.Context) {
		c.Set("base_path", basePath)
		c.Set("tls_enabled", s.tlsEnabled)
	})
	engine.Use(func(c *gin.Context) {
		uri := c.Request.RequestURI
		if strings.HasPrefix(uri, assetsBasePath) {
			c.Header("Cache-Control", "max-age=31536000")
		}
	})

	// init i18n
	err = locale.InitLocalizer(i18nFS, &s.settingService)
	if err != nil {
		return nil, err
	}

	// Apply locale middleware for i18n
	i18nWebFunc := func(key string, params ...string) string {
		return locale.I18n(locale.Web, key, params...)
	}
	// Register template functions before loading templates
	funcMap := template.FuncMap{
		"i18n": i18nWebFunc,
	}
	engine.SetFuncMap(funcMap)
	engine.Use(locale.LocalizerMiddleware())

	// set static files and template
	if config.IsDebug() {
		// for development
		files, err := s.getHtmlFiles()
		if err != nil {
			return nil, err
		}
		engine.LoadHTMLFiles(files...)
		engine.StaticFS(basePath+"assets", http.FS(os.DirFS("internal/web/assets")))
	} else {
		// for production
		baseTmpl, err := s.getHtmlTemplate(funcMap)
		if err != nil {
			return nil, err
		}
		engine.SetHTMLTemplate(baseTmpl)

		localeTemplates := make(map[string]*template.Template)
		for _, tag := range locale.LoadedLocaleTags() {
			loc := locale.NewLocalizerForTag(tag)
			tMap := template.FuncMap{
				"i18n": func(key string, params ...string) string {
					return locale.I18nWithLocalizer(loc, key, params...)
				},
			}
			if tmpl, parseErr := s.getHtmlTemplate(tMap); parseErr == nil {
				localeTemplates[tag] = tmpl
			}
		}
		engine.Use(func(c *gin.Context) {
			tag := c.GetString("locale_tag")
			if tmpl, ok := localeTemplates[tag]; ok {
				c.Set("html_renderer", func(ctx *gin.Context, status int, name string, data any) error {
					var buf bytes.Buffer
					if err := tmpl.ExecuteTemplate(&buf, name, data); err != nil {
						return err
					}
					ctx.Data(status, "text/html; charset=utf-8", buf.Bytes())
					return nil
				})
			}
			c.Next()
		})

		engine.StaticFS(basePath+"assets", http.FS(&wrapAssetsFS{FS: assetsFS}))
	}

	// Apply the redirect middleware (`/xui` to `/panel`)
	engine.Use(middleware.RedirectMiddleware(basePath))

	g := engine.Group(basePath)

	// PWA routes: manifest.json, sw.js, and favicon.ico
	g.GET("/manifest.json", func(c *gin.Context) {
		var content []byte
		var err error
		if config.IsDebug() {
			content, err = os.ReadFile("internal/web/assets/pwa/manifest.json")
		} else {
			content, err = assetsFS.ReadFile("assets/pwa/manifest.json")
		}
		if err != nil {
			c.Status(http.StatusNotFound)
			return
		}
		c.Header("Content-Type", "application/manifest+json; charset=utf-8")
		c.Header("Cache-Control", "no-cache")
		c.Data(http.StatusOK, "application/manifest+json; charset=utf-8", content)
	})

	g.GET("/sw.js", func(c *gin.Context) {
		var content []byte
		var err error
		if config.IsDebug() {
			content, err = os.ReadFile("internal/web/assets/pwa/sw.js")
		} else {
			content, err = assetsFS.ReadFile("assets/pwa/sw.js")
		}
		if err != nil {
			c.Status(http.StatusNotFound)
			return
		}
		c.Header("Content-Type", "application/javascript; charset=utf-8")
		c.Header("Service-Worker-Allowed", basePath)
		c.Header("Cache-Control", "no-cache, no-store, must-revalidate")
		c.Data(http.StatusOK, "application/javascript; charset=utf-8", content)
	})

	g.GET("/favicon.ico", func(c *gin.Context) {
		var content []byte
		var err error
		if config.IsDebug() {
			content, err = os.ReadFile("internal/web/assets/img/icons/favicon.ico")
		} else {
			content, err = assetsFS.ReadFile("assets/img/icons/favicon.ico")
		}
		if err != nil {
			c.Status(http.StatusNotFound)
			return
		}
		c.Header("Content-Type", "image/x-icon")
		c.Header("Cache-Control", "public, max-age=86400")
		c.Data(http.StatusOK, "image/x-icon", content)
	})

	s.index = controller.NewIndexController(g)
	s.panel = controller.NewXUIController(g)
	s.api = controller.NewAPIController(g)

	engine.NoRoute(func(c *gin.Context) {
		controller.Render404(c)
	})

	return engine, nil
}

func (s *Server) startTask() {
	var nodeClientService service.NodeClientService
	if err := nodeClientService.MigrateLegacyClients(); err != nil {
		logger.Warning("migrate legacy clients failed:", err)
	}

	err := s.xrayService.RestartXray(true)
	if err != nil {
		logger.Warning("start xray failed:", err)
	}
	// Check whether xray is running every second
	s.cron.AddJob("@every 1s", job.NewCheckXrayRunningJob())

	// Check if xray needs to be restarted every 30 seconds
	s.cron.AddFunc("@every 30s", func() {
		if s.xrayService.IsNeedRestartAndSetFalse() {
			err := s.xrayService.RestartXray(false)
			if err != nil {
				logger.Error("restart xray failed:", err)
			}
		}
	})

	// Xray counters accumulate until reset, so a 5s collection interval preserves
	// exact totals while reducing per-run database work and API connection churn.
	trafficJob := cron.SkipIfStillRunning(cron.DefaultLogger)(job.NewXrayTrafficJob())
	if _, err := s.cron.AddJob("@every 5s", trafficJob); err != nil {
		logger.Warning("Failed to schedule Xray traffic job:", err)
	}

	// Poll remote nodes concurrently (health, auto config sync, and traffic deltas) every 10s.
	// Remote counters are cumulative between polls; a slower cadence avoids competing
	// with the local per-second traffic writer for SQLite's single write lock.
	nodeMonitorJob := cron.SkipIfStillRunning(cron.DefaultLogger)(job.NewNodeMonitorJob())
	if _, err := s.cron.AddJob("@every 10s", nodeMonitorJob); err != nil {
		logger.Warning("Failed to schedule Node monitor job:", err)
	} else {
		go job.NewNodeMonitorJob().Run()
	}

	// check and restart core as user defined hour
	xRayCronJob, err := s.settingService.GetXrayRebootTime()
	if err == nil && xRayCronJob != 0 {
		s.cron.AddJob(fmt.Sprintf("@every %dh", xRayCronJob), job.NewXrayRebootJob())
	} else {
		logger.Debug("Automatic xray restart disabled")
	}

	// check client ips from log file every 10 sec
	s.cron.AddJob("@every 10s", cron.SkipIfStillRunning(cron.DefaultLogger)(job.NewCheckClientIpJob()))

	// check client ips from log file every day
	s.cron.AddJob("@daily", job.NewClearLogsJob())

	// auto delete depleted clients
	s.cron.AddJob("@every 1h", job.NewAutoDeleteDepletedClientsJob())

	// check for panel new version every 8h and once shortly after startup
	s.cron.AddJob("@every 8h", job.NewUpdateCheckerJob())
	time.AfterFunc(5*time.Second, func() {
		job.NewUpdateCheckerJob().Run()
	})

	// Reconcile and collect traffic for MTProto sidecars every 10s
	mtprotoJob := cron.SkipIfStillRunning(cron.DefaultLogger)(job.NewMtprotoJob())
	if _, err := s.cron.AddJob("@every 10s", mtprotoJob); err != nil {
		logger.Warning("Failed to schedule MTProto job:", err)
	} else {
		go job.NewMtprotoJob().Run()
	}

	// Reconcile AmneziaWG userspace interfaces every 10s
	amneziaJob := cron.SkipIfStillRunning(cron.DefaultLogger)(job.NewAmneziaWGJob())
	if _, err := s.cron.AddJob("@every 10s", amneziaJob); err != nil {
		logger.Warning("Failed to schedule AmneziaWG job:", err)
	} else {
		go job.NewAmneziaWGJob().Run()
	}

	// Make a traffic condition every day, 8:30
	var entry cron.EntryID
	isTgbotenabled, err := s.settingService.GetTgbotEnabled()
	if (err == nil) && (isTgbotenabled) {
		runtime, err := s.settingService.GetTgbotRuntime()
		if err != nil || runtime == "" {
			logger.Errorf("Add NewStatsNotifyJob error[%s], Runtime[%s] invalid, will run default", err, runtime)
			runtime = "@daily"
		}
		logger.Infof("Tg notify enabled,run at %s", runtime)
		_, err = s.cron.AddJob(runtime, job.NewStatsNotifyJob())
		if err != nil {
			logger.Warning("Add NewStatsNotifyJob error", err)
			return
		}

		// check for Telegram bot callback query hash storage reset
		s.cron.AddJob("@every 2m", job.NewCheckHashStorageJob())

		// Check CPU load and alarm to TgBot if threshold passes (CheckCpuJob evaluates tgBotCpuNotify and threshold dynamically)
		s.cron.AddJob("@every 10s", cron.SkipIfStillRunning(cron.DefaultLogger)(job.NewCheckCpuJob()))
	} else {
		s.cron.Remove(entry)
	}
}

func (s *Server) Start() (err error) {
	// This is an anonymous function, no function name
	defer func() {
		if err != nil {
			s.Stop()
		}
	}()

	loc, err := s.settingService.GetTimeLocation()
	if err != nil {
		return err
	}
	s.cron = cron.New(cron.WithLocation(loc), cron.WithSeconds())
	s.cron.Start()

	engine, err := s.initRouter()
	if err != nil {
		return err
	}

	listen, err := s.settingService.GetListen()
	if err != nil {
		return err
	}
	port, err := s.settingService.GetPort()
	if err != nil {
		return err
	}
	webDomain, _ := s.settingService.GetWebDomain()
	listenAddr := net.JoinHostPort(listen, strconv.Itoa(port))
	listener, err := net.Listen("tcp", listenAddr)
	if err != nil {
		return err
	}
	if s.tlsEnabled && s.tlsConfig != nil {
		listener = network.NewAutoHttpsListener(listener, webDomain)
		listener = tls.NewListener(listener, s.tlsConfig)
		logger.Info("Web server running HTTPS on", listener.Addr())
	} else {
		logger.Info("Web server running HTTP on", listener.Addr())
	}
	s.listener = listener

	s.httpServer = &http.Server{
		Handler:           engine,
		ReadHeaderTimeout: 15 * time.Second,
	}

	go func() {
		s.httpServer.Serve(listener)
	}()

	s.startTask()

	isTgbotenabled, err := s.settingService.GetTgbotEnabled()
	if (err == nil) && (isTgbotenabled) {
		tgBot := s.tgbotService.NewTgbot()
		tgBot.Start(i18nFS)
	}

	return nil
}

func (s *Server) Stop() error {
	s.xrayService.StopXray()
	mtproto.GetManager().StopAll()
	amneziawgnet.GetManager().StopAll()
	amneziawgnet.GetOutboundManager().StopAll()
	if s.cron != nil {
		s.cron.Stop()
	}
	if s.tgbotService.IsRunning() {
		s.tgbotService.Stop()
	}
	var err1 error
	var err2 error
	if s.httpServer != nil {
		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
		err1 = s.httpServer.Shutdown(shutdownCtx)
		shutdownCancel()
	}
	s.cancel()
	if s.listener != nil {
		err2 = s.listener.Close()
		if err2 != nil && (errors.Is(err2, net.ErrClosed) || strings.Contains(err2.Error(), "use of closed network connection")) {
			err2 = nil
		}
	}
	return common.Combine(err1, err2)
}

func (s *Server) GetCtx() context.Context {
	return s.ctx
}

func (s *Server) GetCron() *cron.Cron {
	return s.cron
}
