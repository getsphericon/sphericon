package integrations

import (
	"context"
	"errors"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// identifyTimeout bounds the Provider call that says which bot an account is.
const identifyTimeout = 30 * time.Second

// identifySender fills the fields of a sender's use schema that the Provider reports and a person
// never types (`readOnly`). A bot's address is its username, which Telegram says for the account's
// token: a username typed by hand could name another bot than the one the token opens, so the
// adapter is asked, whatever the sender's write carries. A sender of any other Channel has none.
func (m *Module) identifySender(ctx context.Context, s *ent.Scoped, in GenericConfig, use providercatalog.SenderUse, values map[string]string) error {
	switch in.Channel {
	case channels.Email, channels.SMS:
		return nil
	case channels.Telegram:
	}
	if !hasReadOnlyField(use.Schema) {
		return nil
	}
	account, err := m.senderAccount(ctx, s, in)
	if err != nil {
		return err
	}
	bot, err := m.catalog.BuildTelegram(messaging.Deps{AccountAuthorization: AuthorizationOf(account)})
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, identifyTimeout)
	defer cancel()
	info, err := bot.GetMe(ctx)
	if err != nil {
		return identifyRefusal(err, use)
	}
	for name, field := range use.Schema.Properties {
		if field.ReadOnly {
			values[name] = info.Username
		}
	}
	return nil
}

// hasReadOnlyField reports whether the use schema has a field only the Provider fills: a schema with
// none asks nothing of the bot, so the adapter is not called.
func hasReadOnlyField(schema *providercatalog.Schema) bool {
	for _, field := range schema.Properties {
		if field.ReadOnly {
			return true
		}
	}
	return false
}

// senderAccount is the account a sender is written for: the one its own transaction inserts, or the
// Connection it names.
func (m *Module) senderAccount(ctx context.Context, s *ent.Scoped, in GenericConfig) (connections.SMSAccount, error) {
	if in.pending != nil {
		return in.pending.SMSAccount(), nil
	}
	return m.accounts.Authorize(ctx, s, *in.ConnectionID, false)
}

// identifyRefusal words the Provider's failure to say which bot the account is: credentials it does
// not accept are refused at the Connection, any other failure is a Provider not reached.
func identifyRefusal(err error, use providercatalog.SenderUse) error {
	provider := map[string]any{providerKey: use.DisplayName}
	if refused, ok := errors.AsType[*messaging.TelegramError](err); ok && (refused.Code == 401 || refused.Code == 403) {
		return refuse(validation.Nested(fieldname.Config, fieldname.ConnectionID), i18n.ErrorsIntegrationHookCredentialsRefused, provider)
	}
	return refuse(fieldname.Config, i18n.ErrorsIntegrationIdentifyUnreachable, provider)
}
