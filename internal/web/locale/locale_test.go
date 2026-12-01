package locale

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/pelletier/go-toml/v2"
)

func flattenTOMLMap(prefix string, m map[string]interface{}, out map[string]string) {
	for k, v := range m {
		key := k
		if prefix != "" {
			key = prefix + "." + k
		}
		switch val := v.(type) {
		case map[string]interface{}:
			flattenTOMLMap(key, val, out)
		default:
			out[key] = fmt.Sprint(val)
		}
	}
}

func TestAllTranslationsCompleteAndValidTOML(t *testing.T) {
	transDir := filepath.Join("..", "translation")
	files, err := filepath.Glob(filepath.Join(transDir, "translate.*.toml"))
	if err != nil {
		t.Fatalf("glob translation files: %v", err)
	}
	if len(files) < 13 {
		t.Fatalf("expected at least 13 translation files, got %d", len(files))
	}
	sort.Strings(files)

	parsed := make(map[string]map[string]string, len(files))
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("read %s: %v", f, err)
		}
		var doc map[string]interface{}
		if err := toml.Unmarshal(raw, &doc); err != nil {
			t.Fatalf("invalid TOML in %s: %v", filepath.Base(f), err)
		}
		flat := make(map[string]string)
		flattenTOMLMap("", doc, flat)
		parsed[filepath.Base(f)] = flat
	}

	en, ok := parsed["translate.en_US.toml"]
	if !ok {
		t.Fatalf("missing translate.en_US.toml")
	}

	for name, loc := range parsed {
		if name == "translate.en_US.toml" {
			continue
		}
		for k := range en {
			v, exists := loc[k]
			if !exists {
				t.Errorf("%s missing key %q", name, k)
			} else if strings.TrimSpace(v) == "" {
				t.Errorf("%s has empty value for key %q", name, k)
			}
		}
	}

	// Ensure every static {{ i18n "..." }} key used in web HTML templates exists in en_US.
	reTpl := regexp.MustCompile(`\{\{\s*i18n\s+"([A-Za-z0-9_.-]+)"`)
	htmlDir := filepath.Join("..", "html")
	err = filepath.WalkDir(htmlDir, func(p string, d os.DirEntry, walkErr error) error {
		if walkErr != nil || d.IsDir() || filepath.Ext(p) != ".html" {
			return walkErr
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		for _, m := range reTpl.FindAllStringSubmatch(string(b), -1) {
			if _, exists := en[m[1]]; !exists {
				t.Errorf("%s references missing i18n key %q", filepath.Base(p), m[1])
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk html templates: %v", err)
	}
}
