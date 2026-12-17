package integrations

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/messaging/smtp"
	"github.com/getsphericon/sphericon/internal/vocabulary/inboundadapter"
)

func (m *Module) authorizeSMTP(ctx context.Context, s *ent.Scoped, id int64, raw []byte) ([]byte, error) {
	account, err := m.accounts.AuthorizeSMTP(ctx, s, id, true)
	if errors.Is(err, connections.ErrNotFound) {
		return nil, messaging.ErrNoProvider
	}
	if err != nil {
		return nil, err
	}
	var config smtp.Config
	if err := json.Unmarshal(raw, &config); err != nil {
		return nil, err
	}
	config.ExecutorProvider = account.Provider
	config.Host, config.Port = account.Host, account.Port
	config.Username, config.Password = account.Username, account.Password
	config.Account = account.Settings
	return json.Marshal(config)
}

func (m *Module) withEmailAccount(ctx context.Context, s *ent.Scoped, input ConfigInput) (ConfigInput, error) {
	if input.SMTP == nil || input.SMTP.ConnectionID == 0 {
		return m.withSESAccount(ctx, s, input)
	}
	account, err := m.accounts.AuthorizeSMTP(ctx, s, input.SMTP.ConnectionID, false)
	if err != nil {
		return input, err
	}
	cfg := *input.SMTP
	cfg.ExecutorProvider = account.Provider
	cfg.Host, cfg.Port = account.Host, account.Port
	cfg.Username, cfg.Password = account.Username, account.Password
	input.SMTP = &cfg
	return input, nil
}

func withoutSMTPCredentials(raw []byte) ([]byte, error) {
	var config smtp.Config
	if err := json.Unmarshal(raw, &config); err != nil {
		return nil, err
	}
	config.Host, config.Username, config.Password, config.Port = "", "", "", 0
	return json.Marshal(config)
}

func (m *Module) validateSMTPConnection(ctx context.Context, s *ent.Scoped, id int64, adapter *inboundadapter.Adapter) error {
	account, err := m.accounts.AuthorizeSMTP(ctx, s, id, false)
	if err != nil {
		return err
	}
	if adapter != nil {
		return (adapterRule{takes: []inboundadapter.Adapter{inboundadapter.Adapter(account.Provider)}}).fits(*adapter)
	}
	return nil
}
