package integrations

import (
	"context"
	"encoding/json"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/inbound"
	"github.com/getsphericon/sphericon/internal/infra/messaging/ses"
	"github.com/getsphericon/sphericon/internal/vocabulary/inboundadapter"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// providerKind is what the life of an Integration does differently per provider: the Inbound
// adapters it reads its callbacks with, the provider's own send rate, how an edited config keeps its secret and
// how a stored one is shown, what an SES config is checked for, and how a provider that posts to
// the Integration's hook is pointed at it and let go of. Create, Update, RegenerateKey, the
// deletion and the reads take it from kindOf, never from a branch of their own on the provider.
type providerKind struct {
	// adapters are the Inbound adapters an Integration of the provider takes (ADR 0254).
	adapters adapterRule
	// perSecond is the provider's own send rate, stored as its side of the Provider limit (ADR
	// 0023) when the Integration is created and whenever its hook connects it again; nil: the
	// provider reports none this way.
	perSecond *int
	// merge carries the stored secret over to an edited config that leaves it blank (mergeSMTP);
	// nil: the config has no secret to carry. A provider with a hook edits through it instead.
	merge func(next, prev []byte) ([]byte, error)
	// redact is the read side of a stored config.
	redact func(plaintext []byte) (RedactedConfig, error)
	// limitRequired reports whether a config leaves its Provider limit to the caller, the provider
	// having no call that reports it (requireProviderLimit); nil: never.
	limitRequired func(plaintext []byte) (bool, error)
	// checkConfig records on a config about to be sealed what the provider says of it, best
	// effort, before the save's transaction opens; nil: nothing to ask.
	checkConfig func(m *Module, ctx context.Context, plaintext []byte) ([]byte, error)
	// hook points the provider at the Integration's hook, for a provider the app points itself;
	// nil for one that is pointed by the customer or posts nothing.
	hook *hookLink
	// held lets go of what an Integration holds of its provider when it is deleted; nil: it holds
	// nothing a deletion releases.
	held *heldHook
}

// hookLink points the provider at the hook of an Integration, before the save that needs it
// commits: a provider's refusal refuses the save.
type hookLink struct {
	// connect points the provider of a new Integration at the hook, and returns the config to
	// store and what undoes the connection when the save then fails (nil: nothing).
	connect func(m *Module, ctx context.Context, c connection) (plaintext []byte, undo func(), err error)
	// edit validates an Update's config and connects the provider as the edit asks.
	edit func(m *Module, ctx context.Context, row *ent.Integration, in UpdateInput) (configEdit, error)
	// repoint points a stored Integration's provider at the hook of a new key, and returns the
	// sealed config to store, nil when it is unchanged.
	repoint func(m *Module, ctx context.Context, row *ent.Integration, key string) (*string, error)
}

// heldHook is what an Integration holds of its provider while it lives: holds reports whether a
// deletion of it must let go (HoldsWebhook), and release lets go once the deletion committed
// (ReleaseWebhook).
type heldHook struct {
	holds   func(row *ent.Integration) bool
	release func(m *Module, ctx context.Context, client *ent.Unscoped, row *ent.Integration) error
}

// connection is what a new Integration's provider is connected with: the config encode made, the
// hook's key, the settings the app generated for the Integration's adapter and whether it is
// created enabled.
type connection struct {
	plaintext []byte
	key       string
	settings  inbound.Settings
	enabled   bool
}

// configEdit is what an Update leaves to do with the config: the sealed config to store (nil:
// unchanged), whether the provider was connected again (its own rate is stored anew), and what to
// do once the save commits (nil: nothing).
type configEdit struct {
	sealed      *string
	connected   bool
	afterCommit func(ctx context.Context, saved *ent.Integration)
}

// kindOf is the provider's kind; a value that names no provider is errUnknownProvider.
func kindOf(p providers.Provider) (providerKind, error) {
	switch p {
	case providers.SMTP:
		return providerKind{
			// An SMTP relay may be any of the providers that echo a Test send's origin back, or the one
			// extension point.
			adapters: adapterRule{takes: []inboundadapter.Adapter{
				inboundadapter.SES, inboundadapter.Postmark, inboundadapter.Mailgun, inboundadapter.Generic,
			}},
			merge: mergeSMTP, redact: redactSMTP,
		}, nil
	case providers.SES:
		return providerKind{
			// An SES Integration reads no callbacks until the member chooses an adapter (ADR 0232).
			adapters: adapterRule{takes: []inboundadapter.Adapter{inboundadapter.SES}},
			merge:    mergeSES, redact: redactSES,
			limitRequired: sesLimitRequired, checkConfig: (*Module).checkConfigurationSet,
		}, nil
	case providers.Inbox:
		return providerKind{redact: redactInbox}, nil
	case providers.Telegram:
		return providerKind{
			// A Telegram Integration always reads its bot's updates with the `telegram` adapter, its
			// webhook secret generated here (ADR 0254). No other Integration takes the `telegram` one.
			adapters: adapterRule{
				takes: []inboundadapter.Adapter{inboundadapter.Telegram}, fixed: inboundadapter.Telegram, generate: telegramSettings,
			},
			perSecond: new(telegramPerSecond),
			redact:    redactTelegram,
			hook: &hookLink{
				connect: (*Module).connectTelegram, edit: (*Module).editTelegram, repoint: (*Module).repointTelegram,
			},
			held: &heldHook{holds: holdsTelegramWebhook, release: (*Module).releaseDeletedTelegram},
		}, nil
	case providers.SMSHTTP:
		return providerKind{
			adapters: adapterRule{takes: []inboundadapter.Adapter{inboundadapter.Generic}},
			merge:    mergeSMSHTTP, redact: redactSMSHTTP,
		}, nil
	case providers.Twilio:
		return providerKind{
			// A Twilio Integration always reads its callbacks with the `twilio` adapter, its Auth Token
			// the caller's setting (an account that sends with it signs with it too). No other
			// Integration takes the `twilio` one.
			adapters: adapterRule{takes: []inboundadapter.Adapter{inboundadapter.Twilio}, fixed: inboundadapter.Twilio},
			redact:   redactTwilio,
			hook: &hookLink{
				connect: (*Module).connectNewTwilio, edit: (*Module).editTwilio, repoint: (*Module).repointTwilio,
			},
		}, nil
	}
	return providerKind{}, errUnknownProvider
}

// heldOf is what an Integration of the provider holds of it while it lives: nil when nothing, or
// for a value that names no provider.
func heldOf(p providers.Provider) *heldHook {
	kind, err := kindOf(p)
	if err != nil {
		return nil
	}
	return kind.held
}

// requireLimit refuses a config that leaves its Provider limit to the caller when the write leaves
// either value out.
func (k providerKind) requireLimit(plaintext []byte, perSecond, perDay *int) error {
	if k.limitRequired == nil {
		return nil
	}
	required, err := k.limitRequired(plaintext)
	if err != nil || !required {
		return err
	}
	return requireProviderLimit(perSecond, perDay)
}

// sesLimitRequired reports whether an SES config names its own endpoint (ADR 0067): an
// SES-compatible service has no quota call, so the customer gives what their provider account
// allows. AWS SES (no endpoint) reports its own.
func sesLimitRequired(plaintext []byte) (bool, error) {
	var c ses.Config
	if err := json.Unmarshal(plaintext, &c); err != nil {
		return false, err
	}
	return sesKind(c.Endpoint) == KindSESCompatible, nil
}

// ConfigKind names what a stored config is, finer than its provider: an SES config is Amazon SES or
// an SES-compatible service, a Twilio config sends with an API key or with the Auth Token (ADR 0234).
type ConfigKind string

// The kinds a config reads as, named as the contract names them.
const (
	KindSMTP            ConfigKind = "smtp"
	KindSES             ConfigKind = "ses"
	KindSESCompatible   ConfigKind = "sesCompatible"
	KindInbox           ConfigKind = "inbox"
	KindTelegram        ConfigKind = "telegram"
	KindTwilioAPIKey    ConfigKind = "twilioApiKey"
	KindTwilioAuthToken ConfigKind = "twilioAuthToken"
	KindSMSHTTP         ConfigKind = "smsHttp"
)

// Kind is the kind of the config a read returns; empty when it holds none.
func (c RedactedConfig) Kind() ConfigKind {
	switch {
	case c.SMTP != nil:
		return KindSMTP
	case c.SES != nil:
		return sesKind(c.SES.Endpoint)
	case c.Inbox != nil:
		return KindInbox
	case c.Telegram != nil:
		return KindTelegram
	case c.SMSHTTP != nil:
		return KindSMSHTTP
	case c.Twilio != nil:
		return twilioKind(c.Twilio.APIKeySID)
	}
	return ""
}

// sesKind is the kind of an SES config with this endpoint: an SES-compatible service names one,
// Amazon SES none.
func sesKind(endpoint string) ConfigKind {
	if endpoint != "" {
		return KindSESCompatible
	}
	return KindSES
}

// twilioKind is the kind of a Twilio config with this API key SID: one with a key sends with it,
// one without sends with the Auth Token.
func twilioKind(apiKeySID string) ConfigKind {
	if apiKeySID != "" {
		return KindTwilioAPIKey
	}
	return KindTwilioAuthToken
}
