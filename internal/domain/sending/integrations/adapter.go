package integrations

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/inbound"
	"github.com/getsphericon/sphericon/internal/domain/sending/inbound/handler"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/inboundfacts"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/inboundadapter"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// The Inbound adapter side of an Integration (ADR 0254, ADR 0319): the adapter its provider
// callbacks are read with, one of the adapters its Provider's manifest lists, and its settings
// (inbound.Settings: secrets encrypted, rotating in pairs). The Ingest hook finds the settings here
// (InboundSettings); every API reads and writes them through this file.

// InboundView is an Integration's Inbound adapter as its readers see it: the settings without a
// secret, and which secrets are set and rotating.
type InboundView struct {
	// Settings are the adapter's settings as saved, redacted.
	Settings inbound.Settings
	// SecretsSet names the secret fields that have a stored value, which no read shows.
	SecretsSet []string
	// SecretsRetiring names the secret fields that are rotating.
	SecretsRetiring []string
}

// InboundSettings opens the stored settings of the Integration's adapter; the zero value when it
// names none.
func (m *Module) InboundSettings(row *ent.Integration) (inbound.Settings, error) {
	if row.InboundAdapter == nil {
		return inbound.Settings{}, nil
	}
	raw := []byte("{}")
	if row.InboundSettingsEncrypted != "" {
		plaintext, err := m.cipher.Decrypt(row.InboundSettingsEncrypted)
		if err != nil {
			return inbound.Settings{}, err
		}
		raw = plaintext
	}
	return inbound.Decode(*row.InboundAdapter, raw)
}

// HandleInput is a request that came to an Integration's hook, with the Integration's Provider
// (ProviderOf).
type HandleInput struct {
	Provider providers.ID
	Request  inbound.Request
}

// Handle passes a callback to the Integration's Inbound adapter and reads the facts of its answer.
func (m *Module) Handle(ctx context.Context, row *ent.Integration, in HandleInput) (inboundfacts.Result, error) {
	settings, err := m.InboundSettings(row)
	if err != nil {
		return inboundfacts.Result{}, fmt.Errorf("open the inbound settings of integration %d: %w", row.ID, err)
	}
	return m.handler.Handle(ctx, in.Request, handler.Source{ProviderID: string(in.Provider), Channel: row.Channel, Settings: settings})
}

// InboundReporting is what the Integration's configured source reports (ADR 0232): an email
// adapter reports the deliveries and the complaints of what it was sent, the adapter of any other
// Channel reports neither.
func (m *Module) InboundReporting(row *ent.Integration) (inbound.Reporting, error) {
	settings, err := m.InboundSettings(row)
	if err != nil {
		return inbound.Reporting{}, fmt.Errorf("read the inbound settings of integration %d: %w", row.ID, err)
	}
	if settings.IsZero() {
		return inbound.Reporting{}, nil
	}
	switch row.Channel {
	case channels.Email:
		return inbound.Reporting{Deliveries: true, Complaints: true}, nil
	case channels.SMS, channels.Telegram:
		return inbound.Reporting{}, nil
	}
	return inbound.Reporting{}, nil
}

// inboundView reads the adapter side of a row: nil when it names no adapter.
func (m *Module) inboundView(row *ent.Integration) (*InboundView, error) {
	settings, err := m.InboundSettings(row)
	if err != nil || settings.IsZero() {
		return nil, err
	}
	return &InboundView{
		Settings: inbound.Redacted(settings), SecretsSet: settings.SecretsSet(), SecretsRetiring: settings.SecretsRetiring(),
	}, nil
}

// ProviderOf is the Provider an Integration sends through, whose manifest lists the Inbound adapters
// it takes: the Provider of its Connection, the Provider it names itself (a generic sender of a
// Built-in provider) or the app's own.
func (m *Module) ProviderOf(ctx context.Context, s *ent.Scoped, row *ent.Integration) (providers.ID, error) {
	if row.Provider == providers.Generic {
		cfg, err := m.Redact(row)
		if err != nil {
			return "", err
		}
		return cfg.Generic.ProviderID, nil
	}
	return m.providerOf(ctx, s, row.Provider, row.ConnectionID, nil)
}

// providerOf is the Provider of a sender of the app's kind provider, through the Connection when it
// has one.
func (m *Module) providerOf(ctx context.Context, s *ent.Scoped, provider providers.Provider, connectionID *int64, generic *GenericConfig) (providers.ID, error) {
	if generic != nil && connectionID == nil {
		return generic.ProviderID, nil
	}
	if connectionID == nil || *connectionID == 0 {
		return provider.ID(), nil
	}
	account, err := m.accounts.Get(ctx, s, *connectionID)
	if err != nil {
		return "", err
	}
	return account.ProviderID, nil
}

// takes are the Inbound adapters the Provider's manifest lists.
func (m *Module) takes(ctx context.Context, provider providers.ID) ([]providercatalog.InboundAdapter, error) {
	all, err := m.providerCatalog.InboundAdapters(ctx)
	if err != nil {
		return nil, err
	}
	return all[provider], nil
}

// adapterFits refuses an adapter the Provider's manifest does not list, on the adapter field.
func (m *Module) adapterFits(ctx context.Context, provider providers.ID, adapter inboundadapter.Adapter) error {
	takes, err := m.takes(ctx, provider)
	if err != nil {
		return err
	}
	if !slices.ContainsFunc(takes, func(a providercatalog.InboundAdapter) bool { return a.Name == string(adapter) }) {
		return refuse(validation.Nested(fieldname.Inbound, adapterSetting), i18n.ErrorsInboundAdapterNotTaken,
			map[string]any{"Adapter": string(adapter)})
	}
	return nil
}

// adapterSetting is the name of the field that holds the adapter in a refusal.
const adapterSetting = "adapter"

// adapterRule is what the app itself decides of the Inbound adapter of a provider it points at its
// hook (ADR 0254): which adapter the Integration always reads with, and the settings it generates.
// A Provider the app does not point has none: the manifest's list is all there is to its adapters.
type adapterRule struct {
	// fixed is the one adapter every Integration of the provider reads with, set up by the app:
	// "": the caller chooses. A write cannot remove it. generate makes the settings of a new
	// Integration with it.
	fixed    inboundadapter.Adapter
	generate func() inbound.Input
}

// choices are the adapters a caller may choose among: none where the provider's is fixed.
func (r adapterRule) choices(takes []providercatalog.InboundAdapter) []providercatalog.InboundAdapter {
	if r.fixed != "" {
		return []providercatalog.InboundAdapter{}
	}
	return slices.Clone(takes)
}

// fitsWrite refuses a write that removes the rule's fixed adapter, which the app alone may do.
func (r adapterRule) fitsWrite(in patch.Field[inbound.Input]) error {
	if r.fixed != "" && in.IsClear() {
		return refuse(fieldname.Inbound, i18n.ErrorsInboundAdapterFixed, map[string]any{"Adapter": string(r.fixed)})
	}
	return nil
}

// created is the adapter a new Integration reads with, from what the caller named (fitsWrite has
// passed it): the fixed adapter with its generated settings, else what the caller named, which
// sealAdapter then refuses if the provider does not take it. generated is the settings the app made,
// the zero value when it made none.
func (r adapterRule) created(named inbound.Input) (adapter, generated inbound.Input) {
	if r.generate == nil || (named.Adapter != "" && named.Adapter != r.fixed) {
		return named, inbound.Input{}
	}
	generated = r.generate()
	return generated, generated
}

// sealAdapter validates the adapter a write names against the Provider's manifest and its own
// schema, carries the stored secrets over to it (kept, rotated or, when the adapter changed,
// required anew) and returns the sealed settings. stored is the row the write is made on, nil for a
// new Integration.
func (m *Module) sealAdapter(ctx context.Context, provider providers.ID, stored *ent.Integration, in inbound.Input, retire bool) (string, error) {
	takes, err := m.takes(ctx, provider)
	if err != nil {
		return "", err
	}
	i := slices.IndexFunc(takes, func(a providercatalog.InboundAdapter) bool { return a.Name == string(in.Adapter) })
	if i < 0 {
		return "", refuse(validation.Nested(fieldname.Inbound, adapterSetting), i18n.ErrorsInboundAdapterNotTaken,
			map[string]any{"Adapter": string(in.Adapter)})
	}
	schema, err := takes[i].Schema()
	if err != nil {
		return "", err
	}
	var prev inbound.Settings
	if stored != nil {
		if prev, err = m.InboundSettings(stored); err != nil {
			return "", err
		}
	}
	merged := inbound.Over(inbound.Of(in, schema.IsSecret), prev)
	if err := schema.Validate(merged.Fields()); err != nil {
		if form, ok := errors.AsType[*validation.FieldsError](err); ok {
			return "", form.Under(fieldname.Values).Under(fieldname.Inbound)
		}
		return "", err
	}
	if retire {
		merged = inbound.Retired(merged)
	}
	return secrets.SealJSON(m.cipher, merged)
}

// retireAdapter drops the retiring secret of every rotating pair of the stored settings of an
// adapter the write leaves as it is; false when there is nothing to drop.
func (m *Module) retireAdapter(row *ent.Integration) (sealed string, changed bool, err error) {
	settings, err := m.InboundSettings(row)
	if err != nil || settings.IsZero() {
		return "", false, err
	}
	sealed, err = secrets.SealJSON(m.cipher, inbound.Retired(settings))
	return sealed, true, err
}
