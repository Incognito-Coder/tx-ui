package locale

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/nicksnyder/go-i18n/v2/i18n"
	"github.com/pelletier/go-toml/v2"
	"golang.org/x/text/language"
)

func TestCreateTemplateDataAndNilLocalizerSafe(t *testing.T) {
	data := createTemplateData([]string{"malformed", "Key==Value", "Equals==a==b"})
	if _, exists := data["malformed"]; exists {
		t.Fatalf("expected malformed param without separator to be skipped")
	}
	if data["Key"] != "Value" || data["Equals"] != "a==b" {
		t.Fatalf("unexpected template data map: %+v", data)
	}

	localizerMu.Lock()
	prevWeb, prevBot := LocalizerWeb, LocalizerBot
	LocalizerWeb = nil
	LocalizerBot = nil
	localizerMu.Unlock()
	t.Cleanup(func() {
		localizerMu.Lock()
		LocalizerWeb = prevWeb
		LocalizerBot = prevBot
		localizerMu.Unlock()
	})

	if got := I18n(Web, "pages.xray.title"); got != "" {
		t.Fatalf("expected empty string on nil Web localizer, got %q", got)
	}
	if got := I18n(Bot, "pages.xray.title"); got != "" {
		t.Fatalf("expected empty string on nil Bot localizer, got %q", got)
	}
}

func TestLocalizerMiddlewareConcurrentIsolation(t *testing.T) {
	bundle := i18n.NewBundle(language.MustParse("en-US"))
	bundle.RegisterUnmarshalFunc("toml", toml.Unmarshal)
	for _, fname := range []string{"translate.en_US.toml", "translate.fa_IR.toml"} {
		raw, err := os.ReadFile(filepath.Join("..", "translation", fname))
		if err != nil {
			t.Fatalf("read %s: %v", fname, err)
		}
		if _, err := bundle.ParseMessageFileBytes(raw, fname); err != nil {
			t.Fatalf("parse %s: %v", fname, err)
		}
	}

	prevBundle := i18nBundle
	i18nBundle = bundle
	t.Cleanup(func() {
		i18nBundle = prevBundle
	})

	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(LocalizerMiddleware())
	r.GET("/msg", func(c *gin.Context) {
		fnAny, ok := c.Get("I18n")
		if !ok {
			c.String(http.StatusInternalServerError, "missing i18n")
			return
		}
		fn := fnAny.(func(I18nType, string, ...string) string)
		c.String(http.StatusOK, fn(Web, "pages.xray.infoDesc"))
	})

	var wg sync.WaitGroup
	errs := make(chan string, 40)
	for i := 0; i < 20; i++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			req := httptest.NewRequest(http.MethodGet, "/msg", nil)
			req.AddCookie(&http.Cookie{Name: "lang", Value: "en-US"})
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, req)
			if got := rec.Body.String(); got != "Every change made here needs to be saved. Please restart Xray to apply changes." {
				errs <- "en-US mismatch: " + got
			}
		}()
		go func() {
			defer wg.Done()
			req := httptest.NewRequest(http.MethodGet, "/msg", nil)
			req.AddCookie(&http.Cookie{Name: "lang", Value: "fa-IR"})
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, req)
			if got := rec.Body.String(); got != "برای اعمال تغییرات در این بخش باید پس از ذخیره کردن، Xray را ریستارت کنید." {
				errs <- "fa-IR mismatch: " + got
			}
		}()
	}
	wg.Wait()
	close(errs)
	for e := range errs {
		t.Fatal(e)
	}
}
