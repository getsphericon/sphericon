package integrations

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/messaging/ses"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// AuthorizeEmail resolves the live credentials of a Connection-backed email Integration.
func (m *Module) AuthorizeEmail(ctx context.Context, s *ent.Scoped, row *ent.Integration, raw []byte) ([]byte, error) {
	if row.ConnectionID != nil && row.Provider == providers.SMTP {
		return m.authorizeSMTP(ctx, s, *row.ConnectionID, raw)
	}
	if row.Provider != providers.SES || row.ConnectionID == nil {
		return raw, nil
	}
	values, err := m.accounts.AuthorizeSES(ctx, s, *row.ConnectionID, true)
	if errors.Is(err, connections.ErrNotFound) {
		return nil, messaging.ErrNoProvider
	}
	if err != nil {
		return nil, err
	}
	var config ses.Config
	if err := json.Unmarshal(raw, &config); err != nil {
		return nil, err
	}
	config.Region, config.Endpoint = values["region"], values["endpoint"]
	config.AccessKeyID, config.SecretAccessKey = values["accessKeyId"], values["secretAccessKey"]
	return json.Marshal(config)
}

func (m *Module) withSESAccount(ctx context.Context, s *ent.Scoped, input ConfigInput) (ConfigInput, error) {
	if input.SES == nil || input.SES.ConnectionID == 0 {
		return input, nil
	}
	values, err := m.accounts.AuthorizeSES(ctx, s, input.SES.ConnectionID, false)
	if err != nil {
		return input, err
	}
	cfg := *input.SES
	cfg.Region, cfg.Endpoint = values["region"], values["endpoint"]
	cfg.AccessKeyID, cfg.SecretAccessKey = values["accessKeyId"], values["secretAccessKey"]
	input.SES = &cfg
	return input, nil
}

func withoutSESCredentials(raw []byte) ([]byte, error) {
	var config ses.Config
	if err := json.Unmarshal(raw, &config); err != nil {
		return nil, err
	}
	config.AccessKeyID, config.SecretAccessKey = "", ""
	return json.Marshal(config)
}
