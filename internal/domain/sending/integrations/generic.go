package integrations

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/integration"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// GenericConfig is a sender of any Provider as a write names it (ADR 0319): its Channel, its
// Connection (nil for a Built-in provider) and the values of the Provider's use schema for the
// Channel's Capability. The app names no Provider for it.
type GenericConfig struct {
	ProviderID   providers.ID
	ConnectionID *int64
	Channel      channels.Channel
	Values       map[string]string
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
	// DisplayName is the Provider's name, which names a sender with no address.
	DisplayName string
}

// genericStored is the sealed config of a generic sender. The address is kept beside the values
// because a read opens the row with no call to the Provider's catalog: it is the identity field the
// manifest named when the sender was saved.
type genericStored struct {
	ProviderID providers.ID      `json:"providerId"`
	Channel    channels.Channel  `json:"channel"`
	Values     map[string]string `json:"values"`
	Address    string            `json:"address"`
	// DisplayName is the Provider's name when the sender was saved, for the same reason as Address.
	DisplayName string          `json:"displayName,omitempty"`
	Warnings    []storedWarning `json:"warnings,omitempty"`
}

// storedWarning is a warning of the save, as it is kept.
type storedWarning struct {
	Code     connections.WarningCode `json:"code"`
	Property string                  `json:"property"`
}

func redactGeneric(plaintext []byte) (RedactedConfig, error) {
	var stored genericStored
	if err := json.Unmarshal(plaintext, &stored); err != nil {
		return RedactedConfig{}, err
	}
	warnings := make([]connections.CheckWarning, len(stored.Warnings))
	for i, w := range stored.Warnings {
		warnings[i] = connections.CheckWarning{Code: w.Code, Property: w.Property}
	}
	return RedactedConfig{Generic: &RedactedGeneric{
		ProviderID: stored.ProviderID, Channel: stored.Channel, Values: stored.Values, Address: stored.Address, DisplayName: stored.DisplayName,
		Warnings: warnings,
	}}, nil
}

// marshalGeneric checks a generic sender against its Provider's use schema and returns the
// cleartext JSON to seal. A value the schema refuses is refused at `config.values.<property>`.
func (m *Module) marshalGeneric(ctx context.Context, s *ent.Scoped, in GenericConfig) (providers.Provider, channels.Channel, []byte, error) {
	use, err := m.providerCatalog.SenderUse(ctx, in.ProviderID, in.Channel)
	if err != nil {
		return "", "", nil, err
	}
	if in.ConnectionID == nil {
		if !use.BuiltIn {
			return "", "", nil, refuse(validation.Nested(fieldname.Config, fieldname.ConnectionID), i18n.ErrorsIntegrationFieldRequired, nil)
		}
	} else {
		account, err := m.accounts.Get(ctx, s, *in.ConnectionID)
		if err != nil {
			return "", "", nil, err
		}
		if account.ProviderID != in.ProviderID {
			return "", "", nil, refuse(validation.Nested(fieldname.Config, fieldname.ConnectionID), i18n.ErrorsIntegrationKindMismatch, nil)
		}
	}
	values := make(map[string]string, len(in.Values))
	for name, value := range in.Values {
		values[name] = strings.TrimSpace(value)
	}
	if err := use.Schema.Validate(values); err != nil {
		if form, ok := errors.AsType[*validation.FieldsError](err); ok {
			return "", "", nil, form.Under(fieldname.Values).Under(fieldname.Config)
		}
		return "", "", nil, err
	}
	switch in.Channel {
	case channels.Email:
		if from := values[providers.SMSSenderSetting]; from != "" {
			// The From of an email sender is an address, in its Email case with its domain in ASCII (ADR 0244).
			address, err := validation.ParseEmail(validation.Nested(fieldname.Config, validation.Nested(fieldname.Values, fieldname.From)), from)
			if err != nil {
				return "", "", nil, err
			}
			values[providers.SMSSenderSetting] = address.String()
		}
	case channels.SMS, channels.Telegram:
	}
	stored := genericStored{
		ProviderID: in.ProviderID, Channel: in.Channel, Values: values, Address: use.Schema.Address(values), DisplayName: use.DisplayName,
	}
	if in.ConnectionID != nil {
		stored.Warnings = m.settingWarnings(ctx, s, *in.ConnectionID, use.Schema, values)
	}
	plaintext, err := json.Marshal(stored)
	return providers.Generic, in.Channel, plaintext, err
}

// settingWarnings asks the account's Provider about the settings of the sender its use schema names
// as checked, best effort like the quota lookup: an answer it cannot give is logged and records
// nothing, and a warning never refuses the save. A sender that sets none of them asks nothing.
func (m *Module) settingWarnings(ctx context.Context, s *ent.Scoped, connectionID int64, schema *providercatalog.Schema, values map[string]string) []storedWarning {
	use := schema.CheckedSettings(values)
	if use == nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, quotaTimeout)
	defer cancel()
	found, err := m.accounts.SenderWarnings(ctx, s, connectionID, use)
	if err != nil {
		slog.WarnContext(ctx, "sender settings unchecked", "connection_id", connectionID, "err", err)
		return nil
	}
	warnings := make([]storedWarning, len(found))
	for i, w := range found {
		warnings[i] = storedWarning{Code: w.Code, Property: w.Property}
	}
	return warnings
}

// storedGeneric opens the stored config of a generic sender.
func (m *Module) storedGeneric(row *ent.Integration) (genericStored, error) {
	plaintext, err := m.cipher.Decrypt(row.ConfigEncrypted)
	if err != nil {
		return genericStored{}, err
	}
	var stored genericStored
	if err := json.Unmarshal(plaintext, &stored); err != nil {
		return genericStored{}, err
	}
	return stored, nil
}

// refuseGenericChange refuses an edit that moves a generic sender to another Provider or Channel:
// both are set once, when it is created.
func (m *Module) refuseGenericChange(row *ent.Integration, in GenericConfig) error {
	stored, err := m.storedGeneric(row)
	if err != nil {
		return err
	}
	if stored.ProviderID != in.ProviderID || row.Channel != in.Channel {
		return refuse(fieldname.Config, i18n.ErrorsIntegrationKindMismatch, nil)
	}
	return nil
}

// refuseSecondSender refuses a sender for an account whose Provider takes one sender per account
// when the account has one already: an account of such a Provider is the sender itself.
func (m *Module) refuseSecondSender(ctx context.Context, s *ent.Scoped, in GenericConfig) error {
	if in.ConnectionID == nil {
		return nil
	}
	use, err := m.providerCatalog.SenderUse(ctx, in.ProviderID, in.Channel)
	if err != nil || use.Setup.SendersPerAccount != providercatalog.SendersOne {
		return err
	}
	taken, err := s.Integration().Query().Where(integration.ConnectionIDEQ(*in.ConnectionID)).Exist(ctx)
	if err != nil || !taken {
		return err
	}
	return refuse(validation.Nested(fieldname.Config, fieldname.ConnectionID), i18n.ErrorsIntegrationOneSenderPerAccount, nil)
}
