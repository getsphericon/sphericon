// Package i18n localizes sphericon's own system-generated text: the platform
// (transactional) emails, the refusals and the words a recipient reads. It is NOT for
// recipient-facing campaign content, which is authored per workspace.
//
// A caller names the language (ADR 0381). The interface, its refusals and the mail to Users are in
// the Instance's (SPHERICON_APP_LOCALE, fixed at start: T); what a person opens in a browser is in
// the browser's (TIn, with Preferred); what answers a program and what the app puts into a message
// are in English (WithEnglish, TIn with English). en.json, ru.json and es.json each hold every
// message.
package i18n

import (
	"cmp"
	"context"
	"embed"
	"encoding/json"
	"slices"
	"sync/atomic"

	goi18n "github.com/nicksnyder/go-i18n/v2/i18n"
	"golang.org/x/text/language"
)

//go:embed locales/*.json
var localesFS embed.FS

// Language is one a catalog of the binary is written in.
type Language string

const (
	// English is the default language and the last fallback of every other.
	English Language = "en"
	Russian Language = "ru"
	Spanish Language = "es"
)

// catalogs are the languages shipped with the binary, the ones a browser's preference picks among.
// Kept in lockstep with the frontend's (src/i18n.ts) and the On-site forms'
// (packages/analytics/src/formPhrases.ts).
var catalogs = []Language{English, Russian, Spanish}

var (
	localizers = newLocalizers()
	// configured is the Instance's language Configure set, nil until it runs: English. This keeps
	// tests (which never set SPHERICON_APP_LOCALE) asserting the English strings, and makes T safe
	// before boot.
	configured atomic.Pointer[Language]
)

// newLocalizers loads every catalog. English is always the final fallback, so a message a catalog
// lacks comes through in English.
func newLocalizers() map[Language]*goi18n.Localizer {
	bundle := goi18n.NewBundle(language.English)
	bundle.RegisterUnmarshalFunc("json", json.Unmarshal)
	for _, l := range catalogs {
		// A missing or broken embedded file is a build-time bug, not a runtime one.
		if _, err := bundle.LoadMessageFileFS(localesFS, "locales/"+string(l)+".json"); err != nil {
			panic("i18n: load catalog " + string(l) + ": " + err.Error())
		}
	}
	out := make(map[Language]*goi18n.Localizer, len(catalogs))
	for _, l := range catalogs {
		out[l] = goi18n.NewLocalizer(bundle, string(l), string(English))
	}
	return out
}

// Normalize coerces an arbitrary locale string to one the Instance can be in, falling back
// to "en" for anything unknown. Used by config and the SPA locale injection so
// there is a single definition of "which locales are valid". The Instance can be in any language
// a catalog is written in; the frontend (src/i18n.ts) and the Vite dev plugin list the same.
func Normalize(locale string) string {
	if slices.Contains(catalogs, Language(locale)) {
		return locale
	}
	return string(English)
}

// Configure sets the Instance's language for the process. Call once at startup with
// cfg.Locale (app.New). Unknown locales fall back to English.
func Configure(locale string) { configured.Store(new(Language(Normalize(locale)))) }

// Instance is the Instance's language, the one Configure set (English before it runs).
func Instance() Language { return *cmp.Or(configured.Load(), new(English)) }

// Preferred is the language of a browser that sends acceptLanguage (the Accept-Language header):
// the first of the languages it prefers that a catalog is written in, by language alone ("ru-RU" is
// Russian), and English when none is. No related language stands in for another, as the matching of
// golang.org/x/text/language would have it (Russian for Ukrainian).
func Preferred(acceptLanguage string) Language {
	// A header that does not parse names no language.
	tags, _, err := language.ParseAcceptLanguage(acceptLanguage)
	if err != nil {
		return English
	}
	for _, tag := range tags {
		base, _ := tag.Base()
		if l := Language(base.String()); slices.Contains(catalogs, l) {
			return l
		}
	}
	return English
}

type languageKey struct{}

type answered struct {
	language  Language
	recipient bool
}

// WithRequested marks ctx as a request of a page or a form a recipient opens, answered in l.
func WithRequested(ctx context.Context, l Language) context.Context {
	return context.WithValue(ctx, languageKey{}, answered{language: l, recipient: true})
}

// WithEnglish marks ctx as a request whose reader is a program or an agent, the external API's and
// MCP's among them, answered in English on every Instance (ADR 0381).
func WithEnglish(ctx context.Context) context.Context {
	return context.WithValue(ctx, languageKey{}, answered{language: English})
}

// Requested is the language WithRequested marked ctx with, and false for any request but a
// recipient's.
func Requested(ctx context.Context) (Language, bool) {
	a, ok := ctx.Value(languageKey{}).(answered)
	return a.language, ok && a.recipient
}

// Of is the language ctx is answered in: the recipient's browser's, English for a program, and
// otherwise the Instance's.
func Of(ctx context.Context) Language {
	if a, ok := ctx.Value(languageKey{}).(answered); ok {
		return a.language
	}
	return Instance()
}

// ID names a message of the catalog. Only the generated ids (ids_gen.go, from locales/en.json)
// make one, so a call can only name a message the catalog has; a message chosen at runtime is
// picked from a map of ids, never built from a key.
type ID struct{ key string }

// Key is the id's key in the catalog (EmailPasswordResetSubject).
func (id ID) Key() string { return id.key }

// T is TIn in the Instance's language.
func T(id ID, data map[string]any) string { return TIn(Instance(), id, data) }

// TIn localizes a message into l, interpolating data (Go text/template syntax, e.g. {{.Name}}) when
// provided. A message with plural forms takes the one data's Count calls for. A message the catalog of l lacks, or of a language there is no catalog of, comes
// through in English.
func TIn(l Language, id ID, data map[string]any) string {
	localizer, ok := localizers[l]
	if !ok {
		localizer = localizers[English]
	}
	// Localize returns the English text together with an error when l lacks the message.
	config := &goi18n.LocalizeConfig{MessageID: id.key, TemplateData: data}
	if count, ok := data["Count"]; ok {
		config.PluralCount = count
	}
	msg, err := localizer.Localize(config)
	if msg == "" && err != nil {
		return id.key
	}
	return msg
}
