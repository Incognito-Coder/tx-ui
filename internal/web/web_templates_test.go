package web

import (
	"bytes"
	"html/template"
	"strings"
	"testing"

	"x-ui/internal/web/locale"
)

type stubSettingService struct{}

func (s stubSettingService) GetTgLang() (string, error) {
	return "en-US", nil
}

func TestTranslationsAndHtmlTemplates(t *testing.T) {
	if err := locale.InitLocalizer(i18nFS, stubSettingService{}); err != nil {
		t.Fatalf("InitLocalizer failed (check TOML files): %v", err)
	}

	requiredKeys := []string{
		"menu.nodes",
		"pages.nodes.title",
		"pages.nodes.node",
		"pages.nodes.localNode",
		"pages.nodes.localShort",
		"pages.nodes.allNodes",
		"pages.nodes.localOnlyProtocolWarning",
		"pages.nodes.totalNodes",
		"pages.nodes.addNode",
		"pages.nodes.editNode",
		"pages.nodes.deleteNode",
		"pages.nodes.forceDeleteTitle",
		"pages.nodes.name",
		"pages.nodes.address",
		"pages.nodes.port",
		"pages.nodes.coefficient",
		"pages.nodes.coefficientDesc",
		"pages.nodes.usePanelTemplate",
		"pages.nodes.usePanelTemplateDesc",
		"pages.nodes.customTemplate",
		"pages.nodes.loadDefaultTemplate",
		"pages.nodes.resources",
		"pages.nodes.installScript",
		"pages.nodes.installTitle",
		"pages.nodes.installHint",
		"pages.nodes.oneClickScript",
		"pages.nodes.manualSetup",
		"pages.nodes.testConnection",
		"pages.nodes.syncNode",
		"pages.nodes.syncAll",
		"pages.nodes.syncAllDone",
		"pages.nodes.forceSync",
		"pages.nodes.stopXray",
		"pages.nodes.logs",
		"pages.nodes.regenerateCert",
		"pages.nodes.regenerateCertConfirm",
		"pages.nodes.statusConnected",
		"pages.nodes.statusOffline",
		"pages.nodes.statusXrayStopped",
		"pages.nodes.nameAndAddressRequired",
	}

	locale.LocalizerWeb = locale.LocalizerBot
	for _, k := range requiredKeys {
		if got := locale.I18n(locale.Web, k); got == "" {
			t.Fatalf("missing or empty i18n translation for key %q", k)
		}
	}

	s := &Server{}
	funcMap := template.FuncMap{
		"i18n": func(key string, params ...string) string {
			return locale.I18n(locale.Web, key, params...)
		},
	}
	tmpl, err := s.getHtmlTemplate(funcMap)
	if err != nil {
		t.Fatalf("getHtmlTemplate failed: %v", err)
	}

	for _, name := range []string{
		"nodes.html",
		"inbounds.html",
		"clients.html",
		"common_sider.html",
		"inbound_modal.html",
		"inbound_info_modal.html",
		"inbound.html",
	} {
		if tmpl.Lookup(name) == nil {
			t.Fatalf("expected embedded HTML template %q to be loaded", name)
		}
	}

	var rendered bytes.Buffer
	ctx := map[string]interface{}{
		"title":       "pages.nodes.title",
		"cur_ver":     "test",
		"request_uri": "/panel/nodes",
		"base_path":   "/",
		"host":        "127.0.0.1",
		"user":        nil,
	}
	if err := tmpl.ExecuteTemplate(&rendered, "nodes.html", ctx); err != nil {
		t.Fatalf("ExecuteTemplate(nodes.html) failed: %v", err)
	}
	out := rendered.String()
	appOpen := strings.Index(out, `id="app"`)
	jsScriptIdx := strings.Index(out, `<script>`)
	modalIdx := strings.Index(out, `v-model="formModal.visible"`)
	if appOpen < 0 || modalIdx < 0 || modalIdx < appOpen {
		t.Fatalf("expected formModal to be mounted inside #app (appOpen=%d, modalIdx=%d)", appOpen, modalIdx)
	}
	// Find outer layout closing tag right before {{ template "js" }} (src="/assets/vue/vue.min.js")
	vueScriptIdx := strings.Index(out, `assets/vue/vue.min.js`)
	if vueScriptIdx < 0 || modalIdx > vueScriptIdx {
		t.Fatalf("expected all modals to appear inside #app before Vue JS scripts (modalIdx=%d, vueScriptIdx=%d)", modalIdx, vueScriptIdx)
	}
	_ = jsScriptIdx
}
