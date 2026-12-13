package web

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"x-ui/internal/database"
	"x-ui/internal/database/model"
	"x-ui/internal/web/global"
	"x-ui/internal/web/service"

	"github.com/gin-gonic/gin"
	"github.com/robfig/cron/v3"
)

func setupTestServerRouter(t *testing.T, basePath string) *gin.Engine {
	t.Helper()
	t.Setenv("XUI_DB_TYPE", "sqlite")
	dbPath := filepath.Join(t.TempDir(), "test.db")
	if err := database.InitDB(dbPath); err != nil {
		t.Fatalf("InitDB failed: %v", err)
	}
	t.Cleanup(func() {
		_ = database.CloseDB()
	})

	var ss service.SettingService
	if err := ss.SetBasePath(basePath); err != nil {
		t.Fatalf("SetBasePath failed: %v", err)
	}

	srv := NewServer()
	srv.cron = cron.New(cron.WithSeconds())
	global.SetWebServer(srv)
	t.Cleanup(func() {
		srv.cron.Stop()
	})
	engine, err := srv.initRouter()
	if err != nil {
		t.Fatalf("initRouter failed: %v", err)
	}
	return engine
}

func doReq(engine http.Handler, method, target string, cookies []*http.Cookie, headers map[string]string, body []byte) *httptest.ResponseRecorder {
	var req *http.Request
	if body != nil {
		req = httptest.NewRequest(method, target, bytes.NewReader(body))
	} else {
		req = httptest.NewRequest(method, target, nil)
	}
	for _, c := range cookies {
		req.AddCookie(c)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	return rec
}

func loginAsDefaultAdmin(t *testing.T, engine http.Handler, basePath string) []*http.Cookie {
	t.Helper()
	payload, _ := json.Marshal(map[string]string{
		"username": "admin",
		"password": "admin",
	})
	rec := doReq(engine, http.MethodPost, basePath+"login", nil, map[string]string{
		"Content-Type": "application/json",
	}, payload)
	if rec.Code != http.StatusOK {
		t.Fatalf("login status = %d, body = %s", rec.Code, rec.Body.String())
	}
	cookies := rec.Result().Cookies()
	if len(cookies) == 0 {
		t.Fatalf("expected session cookie after login, body = %s", rec.Body.String())
	}
	return cookies
}

func assertNoSecretLeak(t *testing.T, rec *httptest.ResponseRecorder, secretSegment string) {
	t.Helper()
	body := rec.Body.String()
	for _, forbidden := range []string{
		secretSegment,
		"Back to Home",
		"Go Back",
		"Back to Inbounds",
		"window.history.back",
		"location.href",
		"manifest.json",
		"sw.js",
		"assets/",
		"const basePath",
		"tx-ui",
	} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("response unexpectedly contains %q\nbody:\n%s", forbidden, body)
		}
	}
	if loc := rec.Header().Get("Location"); loc != "" {
		t.Fatalf("unexpected Location header %q", loc)
	}
}

func Test404DoesNotLeakBasePathOrBackButton(t *testing.T) {
	engine := setupTestServerRouter(t, "/web/")

	t.Run("unauthenticated root without basePath", func(t *testing.T) {
		rec := doReq(engine, http.MethodGet, "/", nil, map[string]string{"Accept": "text/html"}, nil)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("GET / status = %d, want 404", rec.Code)
		}
		assertNoSecretLeak(t, rec, "/web")
		if !strings.Contains(rec.Body.String(), "404 Not Found") {
			t.Fatalf("expected 404 Not Found text, got: %s", rec.Body.String())
		}
	})

	t.Run("unauthenticated arbitrary and deceptive paths", func(t *testing.T) {
		for _, target := range []string{
			"/nonexistent",
			"/panel/",
			"/login",
			"/xui",
			"/assets/js/util/common.js",
			"/web2/nonexistent",
			"/web/../nonexistent",
			"/favicon.ico",
		} {
			rec := doReq(engine, http.MethodGet, target, nil, map[string]string{"Accept": "text/html"}, nil)
			if rec.Code != http.StatusNotFound {
				t.Fatalf("GET %s status = %d, want 404 (Location=%q)", target, rec.Code, rec.Header().Get("Location"))
			}
			assertNoSecretLeak(t, rec, "/web")
		}

		// Non-GET unmatched request also returns 404 without leaking basePath
		recPost := doReq(engine, http.MethodPost, "/", nil, map[string]string{"Accept": "text/html"}, nil)
		if recPost.Code != http.StatusNotFound {
			t.Fatalf("POST / status = %d, want 404", recPost.Code)
		}
		assertNoSecretLeak(t, recPost, "/web")
	})

	t.Run("unauthenticated unknown path inside basePath", func(t *testing.T) {
		rec := doReq(engine, http.MethodGet, "/web/nonexistent", nil, map[string]string{"Accept": "text/html"}, nil)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("GET /web/nonexistent status = %d, want 404", rec.Code)
		}
		assertNoSecretLeak(t, rec, "/web")
	})

	t.Run("json/ajax 404 does not leak basePath", func(t *testing.T) {
		rec := doReq(engine, http.MethodGet, "/", nil, map[string]string{"Accept": "application/json"}, nil)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("GET / JSON status = %d, want 404", rec.Code)
		}
		assertNoSecretLeak(t, rec, "/web")
	})

	t.Run("panel login route without trailing slash still works", func(t *testing.T) {
		rec := doReq(engine, http.MethodGet, "/web", nil, nil, nil)
		if rec.Code != http.StatusMovedPermanently {
			t.Fatalf("GET /web status = %d, want 301", rec.Code)
		}
		if loc := rec.Header().Get("Location"); loc != "/web/" {
			t.Fatalf("GET /web Location = %q, want /web/", loc)
		}
		rec2 := doReq(engine, http.MethodGet, "/web/", nil, nil, nil)
		if rec2.Code != http.StatusOK {
			t.Fatalf("GET /web/ status = %d, want 200", rec2.Code)
		}
	})

	t.Run("authenticated user", func(t *testing.T) {
		cookies := loginAsDefaultAdmin(t, engine, "/web/")

		// Outside basePath: still must not render panel UI or leak basePath
		recRoot := doReq(engine, http.MethodGet, "/", cookies, map[string]string{"Accept": "text/html"}, nil)
		if recRoot.Code != http.StatusNotFound {
			t.Fatalf("authenticated GET / status = %d, want 404", recRoot.Code)
		}
		assertNoSecretLeak(t, recRoot, "/web")

		recFav := doReq(engine, http.MethodGet, "/favicon.ico", cookies, nil, nil)
		if recFav.Code != http.StatusNotFound {
			t.Fatalf("authenticated GET /favicon.ico status = %d, want 404", recFav.Code)
		}
		assertNoSecretLeak(t, recFav, "/web")

		// Inside basePath: authenticated user gets full panel 404 page
		recPanel404 := doReq(engine, http.MethodGet, "/web/nonexistent", cookies, map[string]string{"Accept": "text/html"}, nil)
		if recPanel404.Code != http.StatusNotFound {
			t.Fatalf("authenticated GET /web/nonexistent status = %d, want 404", recPanel404.Code)
		}
		body := recPanel404.Body.String()
		for _, expected := range []string{
			`href="/web/panel/inbounds"`,
			`href="/web/logout"`,
			`Back to Inbounds`,
		} {
			if !strings.Contains(body, expected) {
				t.Fatalf("authenticated 404 missing %q\nbody:\n%s", expected, body)
			}
		}
	})

	t.Run("deleted user session cookie outside basePath must not emit Set-Cookie with basePath", func(t *testing.T) {
		cookies := loginAsDefaultAdmin(t, engine, "/web/")
		if err := database.GetDB().Where("username = ?", "admin").Delete(&model.User{}).Error; err != nil {
			t.Fatalf("delete admin failed: %v", err)
		}
		rec := doReq(engine, http.MethodGet, "/", cookies, map[string]string{"Accept": "text/html"}, nil)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("GET / status = %d, want 404", rec.Code)
		}
		assertNoSecretLeak(t, rec, "/web")
		for _, sc := range rec.Header().Values("Set-Cookie") {
			if strings.Contains(sc, "/web") {
				t.Fatalf("Set-Cookie leaked basePath: %q", sc)
			}
		}
	})
}

func Test404DefaultRootBasePathAndDebugModeTemplates(t *testing.T) {
	t.Run("default root basePath", func(t *testing.T) {
		engine := setupTestServerRouter(t, "/")

		// Unauthenticated 404 must not show Back to Home / Go Back / assets
		rec := doReq(engine, http.MethodGet, "/nonexistent", nil, map[string]string{"Accept": "text/html"}, nil)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("GET /nonexistent status = %d, want 404", rec.Code)
		}
		assertNoSecretLeak(t, rec, "assets/")

		// Favicon works normally at root when basePath is /
		recFav := doReq(engine, http.MethodGet, "/favicon.ico", nil, nil, nil)
		if recFav.Code != http.StatusOK {
			t.Fatalf("GET /favicon.ico status = %d, want 200", recFav.Code)
		}

		// Authenticated 404 renders panel actions
		cookies := loginAsDefaultAdmin(t, engine, "/")
		recAuth := doReq(engine, http.MethodGet, "/nonexistent", cookies, map[string]string{"Accept": "text/html"}, nil)
		if recAuth.Code != http.StatusNotFound {
			t.Fatalf("authenticated GET /nonexistent status = %d, want 404", recAuth.Code)
		}
		if !strings.Contains(recAuth.Body.String(), `href="/panel/inbounds"`) {
			t.Fatalf("expected authenticated 404 to link to /panel/inbounds")
		}
	})

	t.Run("debug mode LoadHTMLFiles template parsing", func(t *testing.T) {
		t.Chdir("../..")
		t.Setenv("XUI_DEBUG", "true")
		engine := setupTestServerRouter(t, "/secretpanel/")
		rec := doReq(engine, http.MethodGet, "/", nil, map[string]string{"Accept": "text/html"}, nil)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("debug GET / status = %d, want 404", rec.Code)
		}
		assertNoSecretLeak(t, rec, "/secretpanel")
	})
}
