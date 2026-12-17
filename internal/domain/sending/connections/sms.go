package connections

import (
	"context"
	"encoding/json"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
)

// SMSAccount provides the selected executor and settings for a Connection-backed sender.
type SMSAccount struct {
	Provider      string
	Version       uint32
	Setup         providercatalog.Setup
	Authorization map[string]string
}

func (m *Module) AuthorizeSMS(ctx context.Context, s *ent.Scoped, id int64, forSend bool) (SMSAccount, error) {
	query := s.Connection().Query().Where(connection.ID(id))
	if forSend {
		query.Where(connection.Paused(false))
	}
	row, err := query.Select(connection.FieldProviderID, connection.FieldSettingsVersion, connection.FieldAuthorizationEncrypted).Only(ctx)
	if ent.IsNotFound(err) {
		return SMSAccount{}, ErrNotFound
	}
	if err != nil {
		return SMSAccount{}, err
	}
	setup, err := m.catalog.SMSSetup(ctx, row.ProviderID)
	if err != nil {
		return SMSAccount{}, err
	}
	if row.SettingsVersion <= 0 || narrow.Uint32(int64(row.SettingsVersion)) != setup.Version {
		return SMSAccount{}, ErrNotFound
	}
	raw, err := m.cipher.Decrypt(row.AuthorizationEncrypted)
	if err != nil {
		return SMSAccount{}, err
	}
	account := SMSAccount{Provider: row.ProviderID, Version: setup.Version, Setup: setup}
	if err := json.Unmarshal(raw, &account.Authorization); err != nil {
		return SMSAccount{}, err
	}
	return account, nil
}

func (account SMSAccount) SendCredentials() map[string]string {
	values := make(map[string]string)
	for name, value := range account.Authorization {
		if field, ok := account.Setup.Account.Properties[name]; ok && !field.CallbackOnly {
			values[name] = value
		}
	}
	return values
}

func (account SMSAccount) CallbackCredentials() map[string]string {
	if !account.Setup.DeliveryCallbacks {
		return nil
	}
	values := make(map[string]string)
	for name, value := range account.Authorization {
		if account.Setup.Account.Properties[name].Callback && value != "" {
			values[name] = value
		}
	}
	if account.Provider == vonageProviderID {
		if account.Authorization["signatureSecret"] == "" {
			return nil
		}
		values["api_key"] = account.Authorization["apiKey"]
		values["signature_secret"] = account.Authorization["signatureSecret"]
	}
	return values
}
