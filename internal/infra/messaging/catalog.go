package messaging

import (
	"context"
	"fmt"

	providerexec "github.com/getsphericon/integrations"

	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// ProviderDescriptor is the extensibility seam: it teaches the catalog how to
// validate and build one provider. Build returns a sender of the provider's Channel
// (providers.ID.Channel) as `any`; callers type-assert to the channel interface
// (e.g. EmailSender).
type ProviderDescriptor struct {
	Provider providers.ID

	// Channel is the Channel a provider's descriptor builds senders of when the provider names none
	// of its own (providers.ID.Channel): a Built-in provider's sender, and a Generic
	// provider's, which sends on its row's Channel (ADR 0319), so each Channel has a descriptor of it.
	Channel channels.Channel

	// Validate runs semantic checks on a decrypted, structurally-valid config
	// blob (the typed API union already enforces shape and required fields).
	Validate func(config []byte) error

	// Build constructs the live sender from a decrypted config blob and the
	// dependencies bound to the Workspace it sends for. A provider uses what it needs
	// and ignores the rest.
	Build func(config []byte, deps Deps) (any, error)
}

// Deps is what the catalog hands every provider builder, bound to one Workspace's
// scoped handle (zero fields when a sender is built outside a send, e.g. for a quota
// lookup).
type Deps struct {
	// Channel is the Channel of a generic sender (ProviderDescriptor.Channel).
	Channel channels.Channel
	// Echo is what the sender Inbound adapter needs its messages to carry (EmailMessage.Echo).
	Echo EchoHeaders
	// Capturer keeps the messages of a provider that delivers nowhere outside (the
	// Test inbox); may be nil, and a provider that delivers outside ignores it.
	Capturer Capturer
	// AccountAuthorization is the authorized account for this Connection-backed sender.
	AccountAuthorization AccountAuthorization
	ProviderExecutor     providerexec.Executor
}

// AccountAuthorization holds the credentials of the account a sender of any Channel sends through.
type AccountAuthorization struct {
	Provider        providers.ID
	SettingsVersion uint32
	Credentials     map[string]string
	DeliveryReports bool
}

// Capturer keeps a message a provider accepted instead of sending it out. It is bound to
// one Workspace and one Integration.
type Capturer interface {
	Capture(ctx context.Context, c Captured) error
}

// Captured is a message as a provider that delivers nowhere outside keeps it: the message,
// the Message-ID it gave it, the header lines it would carry on the wire in order, and the
// URLs of the links of its HTML part.
type Captured struct {
	Message   EmailMessage
	MessageID string
	Headers   []Header
	Links     []string
}

// Header is one header line of a message.
type Header struct {
	Name  string
	Value string
}

// Catalog holds the registered provider descriptors keyed by provider.
type Catalog struct {
	descriptors map[providers.ID]ProviderDescriptor
	generic     map[channels.Channel]ProviderDescriptor
}

// NewCatalog builds a catalog from the given descriptors.
func NewCatalog(descriptors ...ProviderDescriptor) *Catalog {
	c := &Catalog{
		descriptors: make(map[providers.ID]ProviderDescriptor, len(descriptors)),
		generic:     map[channels.Channel]ProviderDescriptor{},
	}
	for _, d := range descriptors {
		if d.Provider == "" {
			c.generic[d.Channel] = d
			continue
		}
		c.descriptors[d.Provider] = d
	}
	return c
}

// Descriptor looks up a registered provider; ok is false for an unknown one.
func (c *Catalog) Descriptor(provider providers.ID) (ProviderDescriptor, bool) {
	d, ok := c.descriptors[provider]
	return d, ok
}

// GenericDescriptor looks up the descriptor of a generic sender of the Channel; ok is false for a
// Channel none is registered for.
func (c *Catalog) GenericDescriptor(channel channels.Channel) (ProviderDescriptor, bool) {
	d, ok := c.generic[channel]
	return d, ok
}

// Validate runs the provider's semantic validation, or reports an unknown provider.
func (c *Catalog) Validate(provider providers.ID, config []byte) error {
	d, ok := c.Descriptor(provider)
	if !ok {
		return fmt.Errorf("unknown provider %q", provider)
	}
	if d.Validate == nil {
		return nil
	}
	return d.Validate(config)
}

// Build builds the sender of a provider from deps: a value of its Channel's own send
// interface (EmailSender on email), decorated as every sender of the Channel is. Adding a Channel
// adds its descriptors and its entry in instruments.
func (c *Catalog) Build(provider providers.ID, config []byte, deps Deps) (any, error) {
	d, ok := c.Descriptor(provider)
	if provider == "" {
		d, ok = c.GenericDescriptor(deps.Channel)
	}
	channel := d.Channel
	if !ok {
		return nil, fmt.Errorf("unknown provider %q", provider)
	}
	instrument, ok := instruments[channel]
	if !ok {
		return nil, fmt.Errorf("no sender of channel %q is built", channel)
	}
	built, err := d.Build(config, deps)
	if err != nil {
		return nil, err
	}
	if provider == "" {
		// A generic sender is counted under the Provider of its account.
		provider = deps.AccountAuthorization.Provider
	}
	return instrument(provider, built)
}

// instruments checks that a freshly built sender of each Channel is of the Channel's send
// interface and decorates it: with the metrics decorator on email.
var instruments = map[channels.Channel]func(providers.ID, any) (any, error){
	channels.Email: func(provider providers.ID, built any) (any, error) {
		sender, err := as[EmailSender](built, "provider %q did not build an EmailSender", provider)
		if err != nil {
			return nil, err
		}
		return instrumentedSender{EmailSender: sender, provider: provider}, nil
	},
	channels.Telegram: checked[TelegramBot]("a TelegramBot"),
	channels.SMS:      checked[SMSSender]("an SMSSender"),
}

// checked is the entry of instruments for a Channel whose sender needs no decorator: it only
// checks that the sender is a T, which what names.
func checked[T any](what string) func(providers.ID, any) (any, error) {
	return func(provider providers.ID, built any) (any, error) {
		sender, err := as[T](built, "provider %q did not build %s", provider, what)
		if err != nil {
			return nil, err
		}
		return sender, nil
	}
}

// as is built typed as T, or the error format and args describe when it is not one.
func as[T any](built any, format string, args ...any) (T, error) {
	typed, ok := built.(T)
	if !ok {
		return typed, fmt.Errorf(format, args...)
	}
	return typed, nil
}

// BuildEmail builds an EmailSender for an email-channel provider from deps: Build, typed.
func (c *Catalog) BuildEmail(provider providers.ID, config []byte, deps Deps) (EmailSender, error) {
	built, err := c.Build(provider, config, deps)
	if err != nil {
		return nil, err
	}
	return as[EmailSender](built, "provider %q did not build an EmailSender", provider)
}

// BuildTelegram builds the TelegramBot of the generic sender of the Telegram Channel: Build, typed.
func (c *Catalog) BuildTelegram(deps Deps) (TelegramBot, error) {
	deps.Channel = channels.Telegram
	built, err := c.Build("", nil, deps)
	if err != nil {
		return nil, err
	}
	return as[TelegramBot](built, "the Telegram descriptor did not build a TelegramBot")
}
