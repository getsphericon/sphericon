package providercatalog

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// SenderCapability is the Capability whose use schema describes the fields of a sender on the
// Channel (ADR 0319); false for a Channel that has none.
func SenderCapability(channel channels.Channel) (Capability, bool) {
	switch channel {
	case channels.Email:
		return CapabilityEmailSend, true
	case channels.SMS:
		return CapabilitySMSSend, true
	case channels.Telegram:
		return CapabilityTelegramBot, true
	case channels.WhatsApp:
		return CapabilityWhatsAppSend, true
	}
	return "", false
}

// ContractSenderCapability is SenderCapability as the provider contract names it; unspecified for a
// Channel that has none.
func ContractSenderCapability(channel channels.Channel) v1.Capability {
	name, _ := SenderCapability(channel)
	capability, _ := lo.FindKey(capabilityNames, name)
	return capability
}

// SenderUse is what a Provider says of the senders it takes on one Channel: the use schema their
// values are checked by.
type SenderUse struct {
	Schema *Schema
	// BuiltIn is the Provider's own flag: a sender of a Built-in provider has no Connection.
	BuiltIn bool
	// DisplayName is the Provider's name, which names a sender that has no address to be shown by.
	DisplayName string
	// Setup is the Provider's account setup: its settings version and what its adapter can do.
	Setup Setup
	// SendPerSecond is the Provider's own send rate for one sender; nil when it names none.
	SendPerSecond *int
}

// SenderUse reads the use schema the Provider's manifest gives for the Channel. A Provider that
// is not installed, cannot be set up or has no use schema for the Channel is a setup the app does
// not support.
func (m *Module) SenderUse(ctx context.Context, provider providers.ID, channel channels.Channel) (SenderUse, error) {
	entry, err := m.entryOf(ctx, provider)
	if err != nil {
		return SenderUse{}, err
	}
	return senderUse(entry, provider, channel)
}

// ProviderSenders are the Channels SenderUse takes a sender of a Provider on now, and how many senders
// one of its accounts takes. There is no Channel, and no count, for a Provider that is not available:
// one that is not installed, cannot be set up or sends on no Channel.
type ProviderSenders struct {
	Channels   []channels.Channel
	PerAccount SendersPerAccount
}

// SenderChannels is the ProviderSenders of the Provider.
func (m *Module) SenderChannels(ctx context.Context, provider providers.ID) (ProviderSenders, error) {
	out := ProviderSenders{Channels: []channels.Channel{}}
	entry, err := m.entryOf(ctx, provider)
	if errors.Is(err, ErrSetupUnsupported) {
		return out, nil
	}
	if err != nil {
		return ProviderSenders{}, err
	}
	for _, channel := range channels.All() {
		use, err := senderUse(entry, provider, channel)
		switch {
		case errors.Is(err, ErrSetupUnsupported), errors.Is(err, errCatalogUnavailable):
		case err != nil:
			return ProviderSenders{}, err
		default:
			out.Channels, out.PerAccount = append(out.Channels, channel), use.Setup.SendersPerAccount
		}
	}
	return out, nil
}

// senderUse is SenderUse of the Provider's catalog entry.
func senderUse(entry Entry, provider providers.ID, channel channels.Channel) (SenderUse, error) {
	capability, ok := SenderCapability(channel)
	if !ok {
		return SenderUse{}, ErrSetupUnsupported
	}
	if entry.Setup == SetupExecutorUnavailable {
		return SenderUse{}, errCatalogUnavailable
	}
	raw := entry.UseSchemas[capability]
	if raw == "" {
		return SenderUse{}, ErrSetupUnsupported
	}
	schema, err := parseSenderSchema(raw)
	if err != nil {
		return SenderUse{}, fmt.Errorf("read the %s use schema of provider %s: %w", capability, provider, err)
	}
	return SenderUse{
		Schema: schema, BuiltIn: entry.BuiltIn, DisplayName: entry.DisplayName, Setup: *entry.settings,
		SendPerSecond: entry.SendPerSecond,
	}, nil
}

// ManifestSenderSchema reads the schema and capability of a Channel from a candidate manifest.
func ManifestSenderSchema(manifest *v1.ProviderManifest, channel channels.Channel) (*Schema, v1.Capability) {
	name, ok := SenderCapability(channel)
	if ok {
		for _, capability := range manifest.GetCapabilities() {
			if capabilityNames[capability] == name {
				schema, err := parseSenderSchema(manifest.GetUseSchemasJson()[capability.String()])
				if err != nil {
					return nil, capability
				}
				return schema, capability
			}
		}
	}
	return nil, v1.Capability_CAPABILITY_UNSPECIFIED
}

// SecretNames are the names of the values the schema marks `writeOnly`, in order.
func (s *Schema) SecretNames(values map[string]string) []string {
	return slices.DeleteFunc(slices.Sorted(maps.Keys(values)), func(name string) bool { return !s.IsSecret(name) })
}

// Visible are the values a read shows: those Known keeps, without the secrets.
func (s *Schema) Visible(values map[string]string) map[string]string {
	visible := s.Known(values)
	maps.DeleteFunc(visible, func(name, _ string) bool { return s.IsSecret(name) })
	return visible
}

// Address is the address a sender with these values is shown by: the value of the field the
// schema annotates `x-identity`, the first of them that holds one, blank when none does.
func (s *Schema) Address(values map[string]string) string {
	return strings.TrimSpace(values[s.AddressField(values)])
}

// AddressField names the identity property holding this sender's address.
func (s *Schema) AddressField(values map[string]string) string {
	for _, name := range s.Identity {
		if strings.TrimSpace(values[name]) != "" {
			return name
		}
	}
	return ""
}

// CheckedSettings are the values of the properties the schema names as checked against the account
// (x-checked) that the sender sets, none when it sets none.
func (s *Schema) CheckedSettings(values map[string]string) map[string]string {
	var checked map[string]string
	for _, name := range s.Checked {
		if value := strings.TrimSpace(values[name]); value != "" {
			if checked == nil {
				checked = map[string]string{}
			}
			checked[name] = value
		}
	}
	return checked
}

// IdentityValue is what names the account these settings are of: the values of the fields the schema
// annotates `x-identity`, each cut before its `x-identity-until` marker, in the schema's order. It
// stays the same when the account's secret does (ADR 0292); blank when the schema names no identity.
func (s *Schema) IdentityValue(values map[string]string) string {
	parts := make([]string, 0, len(s.Identity))
	for _, name := range s.Identity {
		parts = append(parts, s.IdentityOf(name, values[name]))
	}
	return strings.Join(parts, "\x00")
}

// IdentityOf is what the value of the identity field name names: the part before the field's
// `x-identity-until` marker, or the value itself.
func (s *Schema) IdentityOf(name, value string) string {
	if until := s.Properties[name].IdentityUntil; until != "" {
		value, _, _ = strings.Cut(value, until)
	}
	return strings.TrimSpace(value)
}

// SameIdentity is whether after names the account before does: it left alone every identity field
// that before names.
func (s *Schema) SameIdentity(before, after map[string]string) bool {
	for _, field := range s.Identity {
		if value, present := before[field]; present && s.IdentityOf(field, value) != s.IdentityOf(field, after[field]) {
			return false
		}
	}
	return true
}

// SendingName is the display name of the Provider when it sends: its manifest gives a use schema for
// a sending Capability. A Provider that is not installed, or sends nothing (a store, an event
// source), has no name: it is blank.
func (m *Module) SendingName(ctx context.Context, provider providers.ID) (string, error) {
	entries, err := m.entries(ctx, false)
	if err != nil {
		return "", err
	}
	for i := range entries {
		if entries[i].ProviderID == provider && len(entries[i].SendingChannels) > 0 {
			return entries[i].DisplayName, nil
		}
	}
	return "", nil
}

// SenderFacts is what a Provider's manifest says of the senders a read shows.
type SenderFacts struct {
	// InboundAdapters are the Inbound adapters the manifest lists (ADR 0319), nil when it lists none.
	InboundAdapters []InboundAdapter
	// HookSetup says the Provider's adapter registers a sender's hook URL.
	HookSetup bool
	// BuiltIn is the Provider's own flag: a sender of a Built-in provider has no Connection.
	BuiltIn bool
}

// SenderFacts reads them of every installed Provider, in one read of the catalog.
func (m *Module) SenderFacts(ctx context.Context) (map[providers.ID]SenderFacts, error) {
	entries, err := m.entries(ctx, false)
	if err != nil {
		return nil, err
	}
	facts := make(map[providers.ID]SenderFacts, len(entries))
	for i := range entries {
		entry := &entries[i]
		fact := SenderFacts{HookSetup: entry.settings.HookSetup, BuiltIn: entry.BuiltIn}
		if len(entry.InboundAdapters) > 0 {
			fact.InboundAdapters = entry.InboundAdapters
		}
		facts[entry.ProviderID] = fact
	}
	return facts, nil
}

// InboundAdapters are the Inbound adapters each Provider's manifest lists, by Provider (ADR 0319);
// a Provider that is not installed, or lists none, has no entry.
func (m *Module) InboundAdapters(ctx context.Context) (map[providers.ID][]InboundAdapter, error) {
	entries, err := m.entries(ctx, false)
	if err != nil {
		return nil, err
	}
	adapters := make(map[providers.ID][]InboundAdapter, len(entries))
	for i := range entries {
		if len(entries[i].InboundAdapters) > 0 {
			adapters[entries[i].ProviderID] = entries[i].InboundAdapters
		}
	}
	return adapters, nil
}

// Schema is the schema of the adapter's fields, compiled. An adapter whose schema the app cannot
// take is a setup the app does not support.
func (a InboundAdapter) Schema() (*Schema, error) {
	schema, err := parseSchema(a.SecretSchema)
	if err != nil {
		return nil, fmt.Errorf("read the schema of inbound adapter %s: %w", a.Name, err)
	}
	if schema == nil {
		return nil, fmt.Errorf("inbound adapter %s has no schema: %w", a.Name, ErrSetupUnsupported)
	}
	return schema, nil
}

// IsSecret reports whether the schema marks the field `writeOnly`: a secret the app never shows.
func (s *Schema) IsSecret(name string) bool { return s.Properties[name].WriteOnly }
