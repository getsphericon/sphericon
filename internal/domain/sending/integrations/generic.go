package integrations

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"maps"
	"strings"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// GenericConfig is a sender of any Provider as a write names it (ADR 0319): its Channel, its
// Connection (nil for a Built-in provider) and the fields of the Provider's use schema for the
// Channel's Capability, its secrets apart. The app names no Provider for it.
type GenericConfig struct {
	ProviderID   providers.ID
	ConnectionID *int64
	Channel      channels.Channel
	Values       map[string]string
	Secrets      map[string]string
	// pending is the account the sender is written with, which the same transaction inserts: it has
	// no Connection to look up yet (CreateAccount, ProvisionManaged).
	pending *connections.PreparedAccount
}

// RedactedGeneric is a generic sender as a read shows it. Address is the value of the use schema's
// field annotated `x-identity`.
type RedactedGeneric struct {
	ProviderID   providers.ID
	ConnectionID *int64
	Channel      channels.Channel
	Values       map[string]string
	Address      string
	// Warnings are what the Provider said, when the sender was saved, about its settings.
	Warnings []connections.CheckWarning
	// SettingsVersion is the settings version of Values, 0 where the sender has no account.
	SettingsVersion uint32
	// DisplayName is the Provider's name, which names a sender with no address.
	DisplayName string
	// CallbackSetup is how an SMS sender's callbacks reach the hook; empty for a sender of another Channel.
	CallbackSetup messaging.CallbackSetup
	// VerifyToken is what to paste beside the hook URL where the app could not set a number's
	// callback; empty otherwise.
	VerifyToken string
	// AccountCallback is the Callback setup of the account's own address, nil where the Provider has
	// none (ADR 0309).
	AccountCallback *AccountCallback
}

func redactGeneric(plaintext []byte) (RedactedConfig, error) {
	var stored messaging.GenericSenderConfig
	if err := json.Unmarshal(plaintext, &stored); err != nil {
		return RedactedConfig{}, err
	}
	warnings := make([]connections.CheckWarning, len(stored.Warnings))
	for i, w := range stored.Warnings {
		warnings[i] = connections.CheckWarning{Code: connections.WarningCode(w.Code), Property: w.Property}
	}
	values := maps.Clone(stored.Values)
	for _, name := range stored.Secrets {
		delete(values, name)
	}
	var verifyToken string
	if stored.CallbackSetup == messaging.CallbacksManual {
		verifyToken = stored.VerifyToken
	}
	return RedactedConfig{Generic: &RedactedGeneric{
		ProviderID: stored.ProviderID, Channel: stored.Channel, Values: values, Address: stored.Address, DisplayName: stored.DisplayName,
		CallbackSetup: stored.CallbackSetup, VerifyToken: verifyToken, SettingsVersion: stored.SettingsVersion,
		Warnings: warnings,
	}}, nil
}

// marshalGeneric checks a generic sender against its Provider's use schema and returns the
// cleartext JSON to seal. A field the schema refuses is refused where the request gives it
// (providercatalog.Schema.Place), under `config`.
func (m *Module) marshalGeneric(ctx context.Context, s *scoped.Scoped, in GenericConfig) (channels.Channel, []byte, error) {
	use, err := m.providerCatalog.SenderUse(ctx, in.ProviderID, in.Channel)
	if err != nil {
		return "", nil, err
	}
	account := validation.Nested(fieldname.Config, fieldname.ConnectionID)
	switch {
	case in.pending != nil:
		// The account is inserted with the sender, so there is no Connection to look up yet.
		if in.pending.Provider() != in.ProviderID {
			return "", nil, refuse(account, i18n.ErrorsIntegrationKindMismatch, nil)
		}
	case in.ConnectionID == nil:
		if holdreason.HeldForNoConnection(false, use.BuiltIn) {
			return "", nil, refuse(account, i18n.ErrorsIntegrationFieldRequired, nil)
		}
	default:
		row, err := m.connections.Get(ctx, s, *in.ConnectionID)
		if err != nil {
			return "", nil, err
		}
		if row.ProviderID != in.ProviderID {
			return "", nil, refuse(account, i18n.ErrorsIntegrationKindMismatch, nil)
		}
	}
	values, refusal := use.Schema.Join(providercatalog.Fields{Values: in.Values, Secrets: in.Secrets})
	if refusal != nil {
		return "", nil, refusal.Under(fieldname.Config)
	}
	for name, value := range values {
		values[name] = strings.TrimSpace(value)
	}
	if err := m.identifySender(ctx, s, in, use, values); err != nil {
		return "", nil, err
	}
	if err := m.validateValues(ctx, s, in, use, values); err != nil {
		return "", nil, err
	}
	var fromName string
	switch in.Channel {
	case channels.SMS, channels.WhatsApp, channels.Telegram:
		// These senders retain the identity declared by their schema.
	case channels.Email:
		if use.BuiltIn {
			break
		}
		if field := use.Schema.AddressField(values); field != "" {
			// The declared From is stored in Email case, with the domain in ASCII (ADR 0244).
			path := validation.Nested(fieldname.Config, use.Schema.At(field))
			address, err := validation.ParseEmail(path, values[field])
			if err != nil {
				return "", nil, err
			}
			values[field] = address.String()
		}
		fromName = values[use.Schema.SenderName]
	}
	stored := messaging.GenericSenderConfig{
		ProviderID: in.ProviderID,
		Channel:    in.Channel, Values: values, Secrets: use.Schema.SecretNames(values), Address: use.Schema.Address(values), DisplayName: use.DisplayName, FromName: fromName,
	}
	if in.pending != nil || in.ConnectionID != nil {
		stored.SettingsVersion = use.Setup.Version
		stored.Warnings = m.settingWarnings(ctx, s, in, use.Schema, values)
	}
	plaintext, err := json.Marshal(stored)
	return in.Channel, plaintext, err
}

// settingWarnings asks the account's Provider about the settings of the sender its use schema names
// as checked, best effort like the quota lookup: an answer it cannot give is logged and records
// nothing, and a warning never refuses the save. A sender that sets none of them asks nothing.
func (m *Module) settingWarnings(ctx context.Context, s *scoped.Scoped, in GenericConfig, schema *providercatalog.Schema, values map[string]string) []messaging.StoredSettingWarning {
	use := schema.CheckedSettings(values)
	if use == nil {
		return nil
	}
	account, err := m.senderAccount(ctx, s, in)
	if err != nil {
		slog.WarnContext(ctx, "sender settings unchecked", "provider_id", in.ProviderID, "err", err)
		return nil
	}
	found := m.connections.SenderWarnings(ctx, account, use)
	warnings := make([]messaging.StoredSettingWarning, len(found))
	for i, w := range found {
		warnings[i] = messaging.StoredSettingWarning{Code: string(w.Code), Property: w.Property}
	}
	return warnings
}

// keepSecrets gives an edit of the sender the saved value of each secret it leaves blank: no read
// shows one, so the form sends it blank, as the form of an account does.
func (m *Module) keepSecrets(ctx context.Context, row *ent.Integration, in GenericConfig) (GenericConfig, error) {
	saved, err := storedGeneric(m.cipher, row)
	if err != nil {
		return in, err
	}
	// An edit that moves the sender is refused (refuseGenericChange): it takes no secret along.
	if saved.ProviderID != in.ProviderID || row.Channel != in.Channel {
		return in, nil
	}
	use, err := m.providerCatalog.SenderUse(ctx, in.ProviderID, in.Channel)
	if err != nil {
		return in, err
	}
	kept := use.Schema.Split(saved.Values).Secrets
	for name, value := range in.Secrets {
		// A blank field that is no secret stays, for marshalGeneric to refuse.
		if strings.TrimSpace(value) != "" || !use.Schema.IsSecret(name) {
			kept[name] = value
		}
	}
	in.Secrets = kept
	return in, nil
}

// keepUnknown carries into an edit of the sender the saved values this release's schema does not
// name: a release of the same settings version saved them (ADR 0349).
func (m *Module) keepUnknown(ctx context.Context, row *ent.Integration, in GenericConfig, plaintext []byte) ([]byte, error) {
	use, err := m.providerCatalog.SenderUse(ctx, in.ProviderID, in.Channel)
	if err != nil {
		return nil, err
	}
	saved, err := storedGeneric(m.cipher, row)
	if err != nil {
		return nil, err
	}
	var edited messaging.GenericSenderConfig
	if err := json.Unmarshal(plaintext, &edited); err != nil {
		return nil, err
	}
	kept := use.Schema.Unknown(saved.Values)
	// Values of another version are no optional fields of this one: its names may differ.
	if len(kept) == 0 || saved.SettingsVersion != 0 && saved.SettingsVersion != edited.SettingsVersion {
		return plaintext, nil
	}
	if edited.Values == nil {
		edited.Values = map[string]string{}
	}
	maps.Copy(edited.Values, kept)
	for _, name := range saved.Secrets {
		if _, ok := kept[name]; ok {
			edited.Secrets = append(edited.Secrets, name)
		}
	}
	return json.Marshal(edited)
}

// storedGeneric opens the stored config of a generic sender.
func storedGeneric(cipher *secrets.Cipher, row *ent.Integration) (messaging.GenericSenderConfig, error) {
	return secrets.OpenJSON[messaging.GenericSenderConfig](cipher, row.ConfigEncrypted)
}

// requireAccountVersion refuses, on the transaction that saves a sender, values encoded for a
// version its account has left (connections.Module.RequireSettingsVersion).
func (m *Module) requireAccountVersion(ctx context.Context, s *scoped.Scoped, connectionID *int64, plaintext []byte) error {
	var stored messaging.GenericSenderConfig
	if err := json.Unmarshal(plaintext, &stored); err != nil {
		return err
	}
	if connectionID == nil || stored.SettingsVersion == 0 {
		return nil
	}
	return m.connections.RequireSettingsVersion(ctx, s, *connectionID, stored.SettingsVersion)
}

// refuseGenericChange refuses an edit that moves a generic sender to another Provider or Channel:
// both are set once, when it is created.
func (m *Module) refuseGenericChange(row *ent.Integration, in GenericConfig) error {
	stored, err := storedGeneric(m.cipher, row)
	if err != nil {
		return err
	}
	if stored.ProviderID != in.ProviderID || row.Channel != in.Channel {
		return refuse(fieldname.Config, i18n.ErrorsIntegrationKindMismatch, nil)
	}
	return nil
}

// validateValues checks both schema rules and the account's current access to any selected options.
func (m *Module) validateValues(ctx context.Context, s *scoped.Scoped, in GenericConfig, use providercatalog.SenderUse, values map[string]string) error {
	if err := use.Schema.Validate(values); err != nil {
		if form, ok := errors.AsType[*validation.FieldsError](err); ok {
			return use.Schema.Place(form).Under(fieldname.Config)
		}
		return err
	}
	if len(use.Schema.SelectedOptions(values)) == 0 {
		return nil
	}
	if in.pending == nil && in.ConnectionID == nil {
		return refuse(validation.Nested(fieldname.Config, fieldname.ConnectionID), i18n.ErrorsIntegrationFieldRequired, nil)
	}
	account, err := m.senderAccount(ctx, s, in)
	if err != nil {
		return err
	}
	return m.connections.ValidateSelections(ctx, account, connections.ValidateSelectionsInput{Schema: use.Schema, Values: values})
}
