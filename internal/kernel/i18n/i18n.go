// Package i18n localizes sphericon's own system-generated text — the platform
// (transactional) emails and the API validation messages. It is NOT for
// recipient-facing campaign content, which is authored per workspace.
//
// Locale is a property of the deployment (a SaaS instance runs per country),
// fixed at process start via SPHERICON_APP_LOCALE — there is no per-request or per-user
// locale. So the translator is a process-global, configured once at boot
// (Configure) and read-only thereafter. English is the only catalog.
package i18n

import (
	"cmp"
	"embed"
	"encoding/json"
	"slices"
	"sync/atomic"

	goi18n "github.com/nicksnyder/go-i18n/v2/i18n"
	"golang.org/x/text/language"
)

//go:embed locales/*.json
var localesFS embed.FS

// supported lists the locales shipped with the binary: English only. Kept in lockstep with the
// frontend's SUPPORTED_LOCALES (src/i18n.ts) and the Vite dev plugin.
var supported = []string{english}

// english is the default locale and the last fallback of every other.
const english = "en"

var (
	bundle = newBundle()
	// unconfigured is the localization until Configure runs: English. This keeps tests (which
	// never set SPHERICON_APP_LOCALE) asserting the English strings, and makes T safe before boot.
	unconfigured = newLocalization(english)
	// configured is the localization Configure set, nil until it runs.
	configured atomic.Pointer[localization]
)

// localization is a supported locale with the localizer of its catalog.
type localization struct {
	locale    string
	localizer *goi18n.Localizer
}

// newLocalization always lists English as the final fallback, so a partially translated catalog still
// renders: missing keys come through in English.
func newLocalization(locale string) *localization {
	return &localization{locale: locale, localizer: goi18n.NewLocalizer(bundle, locale, english)}
}

// active is the localization of the process now.
func active() *localization { return cmp.Or(configured.Load(), unconfigured) }

func newBundle() *goi18n.Bundle {
	b := goi18n.NewBundle(language.English)
	b.RegisterUnmarshalFunc("json", json.Unmarshal)
	for _, l := range supported {
		// en is both the default and the fallback, so every catalog must load;
		// a missing/broken embedded file is a build-time bug, not a runtime one.
		if _, err := b.LoadMessageFileFS(localesFS, "locales/"+l+".json"); err != nil {
			panic("i18n: load catalog " + l + ": " + err.Error())
		}
	}
	return b
}

// Normalize coerces an arbitrary locale string to a supported one, falling back
// to "en" for anything unknown. Used by config and the SPA locale injection so
// there is a single definition of "which locales are valid".
func Normalize(locale string) string {
	if slices.Contains(supported, locale) {
		return locale
	}
	return english
}

// Configure sets the active locale for the process. Call once at startup with
// cfg.Locale (app.New). Unknown locales fall back to English.
func Configure(locale string) { configured.Store(newLocalization(Normalize(locale))) }

// Locale is the Instance's language, the one Configure set ("en" before it runs).
func Locale() string { return active().locale }

// ID names a message of the catalog. Only the generated ids (ids_gen.go, from locales/en.json)
// make one, so a call can only name a message the catalog has; a message chosen at runtime is
// picked from a map of ids, never built from a key.
type ID struct{ key string }

// Key is the id's key in the catalog (EmailPasswordResetSubject).
func (id ID) Key() string { return id.key }

// T localizes a message, interpolating data (Go text/template syntax, e.g. {{.Name}}) when
// provided. A message the active locale lacks comes through in English.
func T(id ID, data map[string]any) string {
	msg, err := active().localizer.Localize(&goi18n.LocalizeConfig{MessageID: id.key, TemplateData: data})
	if err != nil {
		return id.key
	}
	return msg
}
