package controller

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"

	"x-ui/internal/database"
	"x-ui/internal/database/model"
	"x-ui/internal/web/service"
)

func newTestGinEngine(loginUser *model.User) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	store := cookie.NewStore([]byte("test-secret-key"))
	r.Use(sessions.Sessions("tx-ui-test", store))
	r.Use(func(c *gin.Context) {
		if loginUser != nil {
			c.Set("CURRENT_LOGIN_USER", loginUser)
		}
		c.Next()
	})
	return r
}

func performRequest(r *gin.Engine, method, path string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, nil)
	req.Header.Set("X-Requested-With", "XMLHttpRequest")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}

func TestRBACFailClosedHelpers(t *testing.T) {
	// 1. Unauthenticated (nil session) must fail closed with 401
	t.Run("nil user fails closed", func(t *testing.T) {
		r := newTestGinEngine(nil)
		r.GET("/admin", func(c *gin.Context) {
			if requireAdminUser(c) == nil {
				return
			}
			c.Status(http.StatusOK)
		})
		r.GET("/staff", func(c *gin.Context) {
			if requireStaffWrite(c, "inbounds:edit", 1, "denied") == nil {
				return
			}
			c.Status(http.StatusOK)
		})

		if rec := performRequest(r, http.MethodGet, "/admin"); rec.Code != http.StatusUnauthorized {
			t.Fatalf("GET /admin unauthenticated code = %d, want 401", rec.Code)
		}
		if rec := performRequest(r, http.MethodGet, "/staff"); rec.Code != http.StatusUnauthorized {
			t.Fatalf("GET /staff unauthenticated code = %d, want 401", rec.Code)
		}
	})

	// 2. Admin passes all guards
	t.Run("admin allowed", func(t *testing.T) {
		admin := &model.User{Id: 1, Username: "admin", Role: "admin", Permissions: "*", AllowedInbounds: "*", Status: "active"}
		r := newTestGinEngine(admin)
		r.GET("/admin", func(c *gin.Context) {
			if requireAdminUser(c) == nil {
				return
			}
			c.Status(http.StatusOK)
		})
		r.GET("/logs", func(c *gin.Context) {
			if requireUserPermission(c, func(u *model.User) bool { return u.HasPermission("logs:read") }, "denied") == nil {
				return
			}
			c.Status(http.StatusOK)
		})

		if rec := performRequest(r, http.MethodGet, "/admin"); rec.Code != http.StatusOK {
			t.Fatalf("GET /admin as admin = %d, want 200", rec.Code)
		}
		if rec := performRequest(r, http.MethodGet, "/logs"); rec.Code != http.StatusOK {
			t.Fatalf("GET /logs as admin = %d, want 200", rec.Code)
		}
	})

	// 3. Viewer denied admin & staff write endpoints
	t.Run("viewer denied admin and write", func(t *testing.T) {
		viewer := &model.User{Id: 3, Username: "viewer", Role: "viewer", Permissions: "*", AllowedInbounds: "*", Status: "active"}
		r := newTestGinEngine(viewer)
		r.GET("/admin", func(c *gin.Context) {
			if requireAdminUser(c) == nil {
				return
			}
			c.Status(http.StatusOK)
		})
		r.POST("/edit", func(c *gin.Context) {
			if requireStaffWrite(c, "inbounds:edit", 1, "denied") == nil {
				return
			}
			c.Status(http.StatusOK)
		})

		if rec := performRequest(r, http.MethodGet, "/admin"); rec.Code != http.StatusForbidden {
			t.Fatalf("GET /admin as viewer = %d, want 403", rec.Code)
		}
		if rec := performRequest(r, http.MethodPost, "/edit"); rec.Code != http.StatusForbidden {
			t.Fatalf("POST /edit as viewer = %d, want 403", rec.Code)
		}
	})

	// 4. Staff permission and AllowedInbounds scoping enforced cleanly
	t.Run("staff permissions and inbound scope", func(t *testing.T) {
		staff := &model.User{
			Id:              2,
			Username:        "staff1",
			Role:            "staff",
			Permissions:     `["inbounds:*","logs:read"]`,
			AllowedInbounds: "[1]",
			Status:          "active",
		}
		r := newTestGinEngine(staff)
		r.GET("/admin", func(c *gin.Context) {
			if requireAdminUser(c) == nil {
				return
			}
			c.Status(http.StatusOK)
		})
		r.POST("/inbound/1", func(c *gin.Context) {
			if requireStaffWrite(c, "inbounds:edit", 1, "denied") == nil {
				return
			}
			c.Status(http.StatusOK)
		})
		r.POST("/inbound/2", func(c *gin.Context) {
			if requireStaffWrite(c, "inbounds:edit", 2, "denied") == nil {
				return
			}
			c.Status(http.StatusOK)
		})
		r.POST("/client/add", func(c *gin.Context) {
			if requireStaffWrite(c, "clients:create", 1, "denied") == nil {
				return
			}
			c.Status(http.StatusOK)
		})
		r.GET("/logs", func(c *gin.Context) {
			if requireUserPermission(c, func(u *model.User) bool { return u.HasPermission("logs:read") }, "denied") == nil {
				return
			}
			c.Status(http.StatusOK)
		})

		if rec := performRequest(r, http.MethodGet, "/admin"); rec.Code != http.StatusForbidden {
			t.Fatalf("GET /admin as staff = %d, want 403", rec.Code)
		}
		if rec := performRequest(r, http.MethodPost, "/inbound/1"); rec.Code != http.StatusOK {
			t.Fatalf("POST /inbound/1 in scope = %d, want 200", rec.Code)
		}
		if rec := performRequest(r, http.MethodPost, "/inbound/2"); rec.Code != http.StatusForbidden {
			t.Fatalf("POST /inbound/2 out of scope = %d, want 403", rec.Code)
		}
		if rec := performRequest(r, http.MethodPost, "/client/add"); rec.Code != http.StatusForbidden {
			t.Fatalf("POST /client/add without clients:create = %d, want 403", rec.Code)
		}
		if rec := performRequest(r, http.MethodGet, "/logs"); rec.Code != http.StatusOK {
			t.Fatalf("GET /logs with logs:read = %d, want 200", rec.Code)
		}
	})
}

func TestLastAdminProtectionInUpdateStaffUser(t *testing.T) {
	dbDir := t.TempDir()
	t.Setenv("XUI_DB_FOLDER", dbDir)

	if err := database.InitDB(filepath.Join(dbDir, "x-ui.db")); err != nil {
		t.Fatalf("InitDB failed: %v", err)
	}
	t.Cleanup(func() {
		_ = database.CloseDB()
	})

	us := &service.UserService{}
	first, err := us.GetFirstUser()
	if err != nil || first == nil {
		t.Fatalf("GetFirstUser failed: %v", err)
	}

	// Sole active admin cannot be demoted to staff
	if err := us.UpdateStaffUser(first.Id, first.Username, "", "staff", `["inbounds:read"]`, "*", false, false, false, false, false, false, "active"); err == nil {
		t.Fatalf("expected error demoting sole active admin")
	}

	// Sole active admin cannot be disabled
	if err := us.UpdateStaffUser(first.Id, first.Username, "", "admin", "*", "*", true, true, true, true, true, true, "disabled"); err == nil {
		t.Fatalf("expected error disabling sole active admin")
	}

	// Creating a second active admin succeeds, and then demoting the second leaves first intact
	second, err := us.CreateStaffUser("admin2", "S3curePass!", "admin", "*", "*", true, true, true, true, true, true)
	if err != nil {
		t.Fatalf("CreateStaffUser second admin failed: %v", err)
	}
	if err := us.UpdateStaffUser(second.Id, second.Username, "", "staff", `["inbounds:read"]`, "*", false, false, false, false, false, false, "active"); err != nil {
		t.Fatalf("expected demoting second admin when first remains active to succeed, got: %v", err)
	}
}
