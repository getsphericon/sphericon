package integrations

import (
	"context"
	"errors"
	"time"

	providerexec "github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/messaging/smsroute"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// providerKey is the display name in a refusal of the Provider.
const providerKey = "Provider"

// callbackTimeout bounds the Provider call of one Callback setup write.
const callbackTimeout = 30 * time.Second

// errCallbackNotMoved is a registered sender the Provider would no longer let the app move.
var errCallbackNotMoved = errors.New("the Provider did not move the sender's callbacks")

// errCallbackUnavailable is a Provider that answered it cannot be asked now.
var errCallbackUnavailable = errors.New("the Provider is temporarily unavailable")

// errCallbackRefused is any other issue the Provider answered: the adapter reports an issue, not words.
var errCallbackRefused = errors.New("the Provider did not accept the callback setup")

// callbackRefusedError is errCallbackRefused with the Provider's own numeric error code.
type callbackRefusedError int32

func (c callbackRefusedError) Error() string { return errCallbackRefused.Error() }

func (callbackRefusedError) Is(target error) bool { return target == errCallbackRefused }

// smsCallbackCall asks the adapter that declares Callback setup, bounded by callbackTimeout; a
// deployment without such an executor has no Provider to ask.
func smsCallbackCall[R any](ctx context.Context, m *Module, call func(context.Context, providerexec.SMSCallbackConfigurer) (R, error)) (R, error) {
	if m.smsCallbacks == nil {
		var none R
		return none, messaging.ErrNoProvider
	}
	ctx, cancel := context.WithTimeout(ctx, callbackTimeout)
	defer cancel()
	return call(ctx, m.smsCallbacks)
}

// configureSMSCallback points the sender's callbacks at the hook of key, for the adapter that
// declares Callback setup (ADR 0308), and answers the sender's state. An adapter that does not is
// never asked: its sender is manual. A write the Provider forbids is manual too, and `UNSUPPORTED`
// is a sender with no callback.
func (m *Module) configureSMSCallback(ctx context.Context, account connections.SMSAccount, cfg smsroute.Config, key string) (smsroute.CallbackSetup, error) {
	if !account.Setup.CallbackSetup {
		return smsroute.CallbacksManual, nil
	}
	reply, err := smsCallbackCall(ctx, m, func(ctx context.Context, c providerexec.SMSCallbackConfigurer) (*v1.ConfigureSMSCallbackResponse, error) {
		return c.ConfigureSMSCallback(ctx, &v1.ConfigureSMSCallbackRequest{
			ProviderId: string(account.Provider), SettingsVersion: account.Version, Credentials: account.SendCredentials(),
			Settings: cfg.Settings, Url: m.hookURL(key),
		})
	})
	if err != nil {
		return "", err
	}
	switch reply.GetIssue() {
	case v1.CheckIssue_CHECK_ISSUE_UNSPECIFIED:
		if reply.GetRegistered() {
			return smsroute.CallbacksRegistered, nil
		}
		return smsroute.CallbacksManual, nil
	case v1.CheckIssue_CHECK_ISSUE_UNSUPPORTED:
		return smsroute.CallbacksNone, nil
	case v1.CheckIssue_CHECK_ISSUE_INVALID_CREDENTIALS, v1.CheckIssue_CHECK_ISSUE_PERMISSION_DENIED:
		return "", messaging.ErrSMSUnauthorized
	case v1.CheckIssue_CHECK_ISSUE_SETUP_REQUIRED:
		return "", messaging.ErrSMSSenderNotFound
	case v1.CheckIssue_CHECK_ISSUE_TEMPORARILY_UNAVAILABLE:
		return "", errCallbackUnavailable
	default:
		if code := reply.GetErrorCode(); code != 0 {
			return "", callbackRefusedError(code)
		}
		return "", errCallbackRefused
	}
}

// smsCallbackRefusal turns a Provider failure into a refusal of the write, naming the Provider by
// its display name: credentials it does not accept at the Connection, a sender the account does
// not have at the sender field, any other answer at the config with the Provider's error code when
// it gave one, and an unreachable Provider as such. The adapter reports an issue and no words of
// its own, so the refusal says what the app knows. What one Provider's field means is its
// documentation's to say.
func smsCallbackRefusal(err error, account connections.SMSAccount, from string) error {
	provider := map[string]any{providerKey: account.Setup.DisplayName}
	switch {
	case errors.Is(err, messaging.ErrSMSUnauthorized):
		return refuse(validation.Nested(fieldname.Config, fieldname.ConnectionID), i18n.ErrorsIntegrationSmsCredentialsRefused, provider)
	case errors.Is(err, messaging.ErrSMSSenderNotFound):
		return refuse(validation.Nested(fieldname.Config, validation.Nested(fieldname.Settings, fieldname.From)), i18n.ErrorsIntegrationSmsSenderNotFound, map[string]any{providerKey: account.Setup.DisplayName, "From": from})
	case errors.Is(err, errCallbackRefused), errors.Is(err, errCallbackNotMoved):
		if code, ok := errors.AsType[callbackRefusedError](err); ok {
			return refuse(fieldname.Config, i18n.ErrorsIntegrationSmsErrorCode, map[string]any{providerKey: account.Setup.DisplayName, "Code": int32(code)})
		}
		return refuse(fieldname.Config, i18n.ErrorsIntegrationSmsError, provider)
	}
	// An unavailable Provider, a failed call and a deployment with no executor are the Provider not reached.
	return refuse(fieldname.Config, i18n.ErrorsIntegrationSmsUnreachable, provider)
}

// prepareSMSCallback registers the sender's callbacks while the sender's claim is held and
// answers its state. A lost reply of a setup attempt is recovered or left unconfirmed.
func (m *Module) prepareSMSCallback(ctx context.Context, s *ent.Scoped, account connections.SMSAccount, cfg smsroute.Config, key *string, setup *senderSetup) (smsroute.CallbackSetup, error) {
	target := smsClaimKey(account.Provider, cfg.From())
	if setup != nil {
		state, apply, err := m.checkCallbackSetup(ctx, s, account, cfg, key, setup, target)
		if err != nil || !apply {
			return state, err
		}
	} else if err := m.beginSenderRemote(ctx, s, nil, target, *key); err != nil {
		return "", err
	}
	state, err := m.configureSMSCallback(ctx, account, cfg, *key)
	if err == nil {
		return state, nil
	}
	if setup != nil && setup.marked {
		setup.remoteRefused = errors.Is(err, messaging.ErrSMSUnauthorized) || errors.Is(err, messaging.ErrSMSSenderNotFound)
		if !setup.remoteRefused {
			// A lost reply can follow a successful remote update. Read while the sender
			// claim is still held and commit the sender if the intended assignment holds.
			if m.readSMSCallback(ctx, account, cfg, *key) == verdictOurs {
				return smsroute.CallbacksRegistered, nil
			}
			return "", errSenderUnconfirmed
		}
	}
	return "", smsCallbackRefusal(err, account, cfg.From())
}

// repointSMSCallback moves a registered sender to the hook of the new key before the key changes;
// a refusal keeps the old key. A sender the app did not register is not touched: its hook URL is
// shown to paste again.
func (m *Module) repointSMSCallback(ctx context.Context, s *ent.Scoped, row *ent.Integration, key string) (*string, error) {
	if row.ConnectionID == nil {
		return nil, nil
	}
	cfg, err := m.smsConnectionConfig(row)
	if err != nil || cfg.CallbackSetup != smsroute.CallbacksRegistered {
		return nil, err
	}
	account, err := m.accounts.AuthorizeSMS(ctx, s, *row.ConnectionID, false)
	if err != nil {
		return nil, err
	}
	state, err := m.configureSMSCallback(ctx, account, cfg, key)
	if err == nil && state != smsroute.CallbacksRegistered {
		err = errCallbackNotMoved
	}
	if err != nil {
		return nil, smsCallbackRefusal(err, account, cfg.From())
	}
	sealed, err := secrets.SealJSON(m.cipher, cfg)
	return &sealed, err
}
