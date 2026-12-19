package integrations

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/getsphericon/sphericon/ent"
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
	DisplayName string `json:"displayName,omitempty"`
}

func redactGeneric(plaintext []byte) (RedactedConfig, error) {
	var stored genericStored
	if err := json.Unmarshal(plaintext, &stored); err != nil {
		return RedactedConfig{}, err
	}
	return RedactedConfig{Generic: &RedactedGeneric{
		ProviderID: stored.ProviderID, Channel: stored.Channel, Values: stored.Values, Address: stored.Address, DisplayName: stored.DisplayName,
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
	plaintext, err := json.Marshal(genericStored{
		ProviderID: in.ProviderID, Channel: in.Channel, Values: values, Address: use.Schema.Address(values), DisplayName: use.DisplayName,
	})
	return providers.Generic, in.Channel, plaintext, err
}

// refuseGenericChange refuses an edit that moves a generic sender to another Provider or Channel:
// both are set once, when it is created.
func (m *Module) refuseGenericChange(row *ent.Integration, in GenericConfig) error {
	plaintext, err := m.cipher.Decrypt(row.ConfigEncrypted)
	if err != nil {
		return err
	}
	var stored genericStored
	if err := json.Unmarshal(plaintext, &stored); err != nil {
		return err
	}
	if stored.ProviderID != in.ProviderID || row.Channel != in.Channel {
		return refuse(fieldname.Config, i18n.ErrorsIntegrationKindMismatch, nil)
	}
	return nil
}
