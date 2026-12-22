package locale

import (
	"embed"
	"errors"
	"io/fs"
	"strings"
	"sync"

	"x-ui/internal/logger"

	"github.com/gin-gonic/gin"
	"github.com/nicksnyder/go-i18n/v2/i18n"
	"github.com/pelletier/go-toml/v2"
	"golang.org/x/text/language"
)

var (
	i18nBundle   *i18n.Bundle
	bundleTags   []language.Tag
	langMatcher  language.Matcher
	LocalizerWeb *i18n.Localizer
	LocalizerBot *i18n.Localizer
	localizerMu  sync.RWMutex
	bundleOnce   sync.Once
	bundleErr    error
)

type I18nType string

const (
	Bot I18nType = "bot"
	Web I18nType = "web"
)

type SettingService interface {
	GetTgLang() (string, error)
}

func InitLocalizer(i18nFS embed.FS, settingService SettingService) error {
	bundleOnce.Do(func() {
		bundle := i18n.NewBundle(language.MustParse("en-US"))
		bundle.RegisterUnmarshalFunc("toml", toml.Unmarshal)

		if err := parseTranslationFiles(i18nFS, bundle); err != nil {
			bundleErr = err
			return
		}
		tags := bundle.LanguageTags()
		if len(tags) == 0 {
			tags = []language.Tag{language.MustParse("en-US")}
		}
		localizerMu.Lock()
		i18nBundle = bundle
		bundleTags = tags
		langMatcher = language.NewMatcher(tags)
		localizerMu.Unlock()
	})
	if bundleErr != nil {
		return bundleErr
	}

	// setup bot locale
	return RefreshBotLocalizer(settingService)
}

func RefreshBotLocalizer(settingService SettingService) error {
	return initTGBotLocalizer(settingService)
}

func createTemplateData(params []string, seperator ...string) map[string]interface{} {
	var sep string = "=="
	if len(seperator) > 0 {
		sep = seperator[0]
	}

	templateData := make(map[string]interface{})
	for _, param := range params {
		parts := strings.SplitN(param, sep, 2)
		if len(parts) != 2 {
			continue
		}
		templateData[parts[0]] = parts[1]
	}

	return templateData
}

func localizeWith(localizer *i18n.Localizer, key string, params ...string) string {
	if localizer == nil {
		logger.Errorf("Localizer is not initialized for key: %s", key)
		return ""
	}
	templateData := createTemplateData(params)

	msg, err := localizer.Localize(&i18n.LocalizeConfig{
		MessageID:    key,
		TemplateData: templateData,
	})
	if err != nil {
		var notFound *i18n.MessageNotFoundErr
		if msg != "" && errors.As(err, &notFound) {
			logger.Warningf("Missing translation fallback used for key %s: %v", key, err)
			return msg
		}
		logger.Errorf("Failed to localize message: %v", err)
		return ""
	}

	return msg
}

func I18nWithLocalizer(localizer *i18n.Localizer, key string, params ...string) string {
	return localizeWith(localizer, key, params...)
}

func LoadedLocaleTags() []string {
	localizerMu.RLock()
	tags := make([]string, len(bundleTags))
	for i, t := range bundleTags {
		tags[i] = t.String()
	}
	localizerMu.RUnlock()
	return tags
}

func NewLocalizerForTag(tag string) *i18n.Localizer {
	localizerMu.RLock()
	bundle := i18nBundle
	localizerMu.RUnlock()
	if bundle == nil {
		return nil
	}
	return i18n.NewLocalizer(bundle, tag)
}

func MatchRequestLocaleTag(c *gin.Context) string {
	localizerMu.RLock()
	matcher := langMatcher
	tags := bundleTags
	localizerMu.RUnlock()
	if matcher == nil || len(tags) == 0 {
		return "en-US"
	}
	var preferred []language.Tag
	if cookie, err := c.Request.Cookie("lang"); err == nil {
		if val := strings.TrimSpace(cookie.Value); val != "" {
			if t, pErr := language.Parse(val); pErr == nil {
				preferred = append(preferred, t)
			}
		}
	}
	if accept := c.GetHeader("Accept-Language"); accept != "" {
		if parsed, _, err := language.ParseAcceptLanguage(accept); err == nil {
			preferred = append(preferred, parsed...)
		}
	}
	if len(preferred) == 0 {
		return tags[0].String()
	}
	_, idx, _ := matcher.Match(preferred...)
	if idx >= 0 && idx < len(tags) {
		return tags[idx].String()
	}
	return tags[0].String()
}

func I18n(i18nType I18nType, key string, params ...string) string {
	var localizer *i18n.Localizer

	localizerMu.RLock()
	switch i18nType {
	case Bot:
		localizer = LocalizerBot
	case Web:
		localizer = LocalizerWeb
	default:
		localizerMu.RUnlock()
		logger.Errorf("Invalid type for I18n: %s", i18nType)
		return ""
	}
	localizerMu.RUnlock()

	return localizeWith(localizer, key, params...)
}

func initTGBotLocalizer(settingService SettingService) error {
	botLang, err := settingService.GetTgLang()
	if err != nil {
		return err
	}

	localizerMu.RLock()
	bundle := i18nBundle
	localizerMu.RUnlock()
	if bundle == nil {
		return errors.New("i18n bundle not initialized")
	}

	localizer := i18n.NewLocalizer(bundle, botLang)
	localizerMu.Lock()
	LocalizerBot = localizer
	localizerMu.Unlock()
	return nil
}

func LocalizerMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		cookieLang := ""
		if cookie, err := c.Request.Cookie("lang"); err == nil {
			cookieLang = strings.TrimSpace(cookie.Value)
		}
		acceptLang := c.GetHeader("Accept-Language")

		localizerMu.RLock()
		bundle := i18nBundle
		localizerMu.RUnlock()

		var reqLocalizer *i18n.Localizer
		if bundle != nil {
			if cookieLang != "" {
				reqLocalizer = i18n.NewLocalizer(bundle, cookieLang, acceptLang)
			} else {
				reqLocalizer = i18n.NewLocalizer(bundle, acceptLang)
			}
		}

		i18nFunc := func(i18nType I18nType, key string, params ...string) string {
			if i18nType == Web {
				return localizeWith(reqLocalizer, key, params...)
			}
			return I18n(i18nType, key, params...)
		}

		c.Set("localizer", reqLocalizer)
		c.Set("locale_tag", MatchRequestLocaleTag(c))
		c.Set("I18n", i18nFunc)
		c.Next()
	}
}

func parseTranslationFiles(i18nFS embed.FS, i18nBundle *i18n.Bundle) error {
	err := fs.WalkDir(i18nFS, "translation",
		func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}

			if d.IsDir() {
				return nil
			}

			data, err := i18nFS.ReadFile(path)
			if err != nil {
				return err
			}

			_, err = i18nBundle.ParseMessageFileBytes(data, path)
			return err
		})
	if err != nil {
		return err
	}

	return nil
}
