package integrations

import (
	"encoding/json"
	"fmt"
	"slices"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/inbound"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/inboundadapter"
)

// The Inbound adapter side of an Integration (ADR 0254): the adapter its provider callbacks are
// read with and its typed settings (inbound.Settings: secrets encrypted, rotating in pairs). The
// Ingest hook finds the adapters in the registry (Adapters) and the settings here (InboundSettings);
// every API reads and writes them through this file.

// InboundView is an Integration's Inbound adapter as its readers see it: the settings without a
// secret, and which secrets are set and rotating.
type InboundView struct {
	// Settings are the adapter's settings as saved, redacted.
	Settings inbound.Settings
	// SecretsSet names the secret settings that have a stored value, which no read shows.
	SecretsSet []inbound.SecretName
	// SecretsRetiring names the secret settings that are rotating.
	SecretsRetiring []inbound.SecretName
}

// Adapters is the registry of Inbound adapters the Instance has built in.
func (m *Module) Adapters() *inbound.Registry { return m.adapters }

// InboundSettings opens the stored settings of the Integration's adapter, nil when it names none.
func (m *Module) InboundSettings(row *ent.Integration) (inbound.Settings, error) {
	if row.InboundAdapter == nil {
		return nil, nil
	}
	raw := []byte("{}")
	if row.InboundSettingsEncrypted != "" {
		plaintext, err := m.cipher.Decrypt(row.InboundSettingsEncrypted)
		if err != nil {
			return nil, err
		}
		raw = plaintext
	}
	return inbound.Decode(*row.InboundAdapter, row.InboundForm, raw)
}

// InboundReporting is what the Integration's configured source reports (ADR 0232).
func (m *Module) InboundReporting(row *ent.Integration) (inbound.Reporting, error) {
	settings, err := m.InboundSettings(row)
	if err != nil {
		return inbound.Reporting{}, fmt.Errorf("read the inbound settings of integration %d: %w", row.ID, err)
	}
	if settings == nil {
		return inbound.Reporting{}, nil
	}
	if settings.Adapter() == inboundadapter.Twilio {
		return inbound.Reporting{}, nil // Twilio reports SMS delivery only.
	}
	return m.adapters.Reporting(settings)
}

// inboundView reads the adapter side of a row: nil when it names no adapter.
func (m *Module) inboundView(row *ent.Integration) (*InboundView, error) {
	settings, err := m.InboundSettings(row)
	if err != nil || settings == nil {
		return nil, err
	}
	view := &InboundView{Settings: inbound.Redacted(settings), SecretsSet: []inbound.SecretName{}, SecretsRetiring: []inbound.SecretName{}}
	for _, named := range inbound.SecretsOf(settings) {
		if named.Secret.Set() {
			view.SecretsSet = append(view.SecretsSet, named.Name)
		}
		if named.Secret.Rotating() {
			view.SecretsRetiring = append(view.SecretsRetiring, named.Name)
		}
	}
	return view, nil
}

// adapterSetting is the name of the field that holds the adapter in a refusal.
const adapterSetting = "adapter"

// adapterRule is which Inbound adapters an Integration of a provider takes (ADR 0254). A provider
// the Test inbox takes none; Telegram's and Twilio's adapters are fixed.
type adapterRule struct {
	takes []inboundadapter.Adapter
	// fixed is the one adapter every Integration of the provider reads with, set up by the app:
	// "": the caller chooses. A write cannot remove it. With generate the app makes the settings of a
	// new Integration; without, the caller gives them (Twilio's Auth Token).
	fixed    inboundadapter.Adapter
	generate func() inbound.Settings
}

// choices are the adapters a caller may choose among: none where the provider's is fixed.
func (r adapterRule) choices() []inboundadapter.Adapter {
	if r.fixed != "" {
		return []inboundadapter.Adapter{}
	}
	return slices.Clone(r.takes)
}

// fits refuses an adapter the provider does not take, on the adapter field.
func (r adapterRule) fits(name inboundadapter.Adapter) error {
	if !slices.Contains(r.takes, name) {
		return refuse(validation.Nested(fieldname.Inbound, adapterSetting), i18n.ErrorsInboundAdapterNotTaken,
			map[string]any{"Adapter": string(name)})
	}
	return nil
}

// fitsWrite refuses a write that removes the rule's fixed adapter, which the app alone may do.
func (r adapterRule) fitsWrite(in patch.Field[inbound.Settings]) error {
	if r.fixed != "" && in.IsClear() {
		return refuse(fieldname.Inbound, i18n.ErrorsInboundAdapterFixed, map[string]any{"Adapter": string(r.fixed)})
	}
	return nil
}

// created is the adapter a new Integration reads with, from what the caller named (fitsWrite has
// passed it): the fixed adapter with its generated settings, else what the caller named, which
// sealAdapter then refuses if the provider does not take it. generated is the settings the app made,
// nil when it made none.
func (r adapterRule) created(named inbound.Settings) (adapter, generated inbound.Settings) {
	if r.fixed == "" || r.generate == nil || (named != nil && named.Adapter() != r.fixed) {
		return named, nil
	}
	generated = r.generate()
	return generated, generated
}

// defaulted is the adapter a new Integration of a provider whose fixed adapter takes the caller's
// settings is created with, from what the write names (nil: none) and its config: for a Twilio
// account that sends with its Auth Token, signed with that token.
func (r adapterRule) defaulted(named inbound.Settings, c ConfigInput) inbound.Settings {
	if r.fixed == "" || r.generate != nil {
		return named
	}
	if named == nil {
		named = inbound.TwilioSettings{}
	}
	return signedWithAuthToken(c, named)
}

// sealAdapter validates the adapter a write names against the provider and its own settings, carries
// the stored secrets over to it (kept, rotated or, when the adapter changed, required anew) and
// returns the sealed settings. stored is the row the write is made on, nil for a new Integration.
func (m *Module) sealAdapter(rule adapterRule, stored *ent.Integration, in inbound.Settings, retire bool) (string, error) {
	if err := rule.fits(in.Adapter()); err != nil {
		return "", err
	}
	var prev inbound.Settings
	if stored != nil {
		var err error
		if prev, err = m.InboundSettings(stored); err != nil {
			return "", err
		}
	}
	merged := inbound.Over(in, prev)
	if err := settingsRefusal(merged.Issues()); err != nil {
		return "", err
	}
	if retire {
		merged = inbound.Retired(merged)
	}
	return m.sealSettings(merged)
}

// retireAdapter drops the retiring secret of every rotating pair of the stored settings of an
// adapter the write leaves as it is; false when there is nothing to drop.
func (m *Module) retireAdapter(row *ent.Integration) (sealed string, changed bool, err error) {
	settings, err := m.InboundSettings(row)
	if err != nil || settings == nil {
		return "", false, err
	}
	sealed, err = m.sealSettings(inbound.Retired(settings))
	return sealed, true, err
}

func (m *Module) sealSettings(s inbound.Settings) (string, error) {
	raw, err := json.Marshal(s)
	if err != nil {
		return "", err
	}
	return m.cipher.Encrypt(raw)
}

// settingsRefusal is each issue of the adapter's settings as a refusal on the setting's own field
// (inbound.<name>), in the order the settings list them.
func settingsRefusal(issues []inbound.Issue) error {
	if len(issues) == 0 {
		return nil
	}
	refusals := make([]error, 0, len(issues))
	for _, is := range issues {
		field := validation.Nested(fieldname.Inbound, is.Field)
		switch is.Kind {
		case inbound.IssueRequired:
			refusals = append(refusals, refuse(field, i18n.ErrorsInboundSettingRequired, nil))
		case inbound.IssueInvalid:
			refusals = append(refusals, refuse(field, i18n.ErrorsInboundSettingInvalid, map[string]any{detailKey: is.Detail}))
		}
	}
	return validation.Fields(refusals...)
}
