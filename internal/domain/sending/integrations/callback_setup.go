package integrations

import (
	"context"
	"errors"
	"time"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/hookownership"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// providerKey is the display name in a refusal of the Provider.
const providerKey = "Provider"

// callbackTimeout bounds the Provider call of one Callback setup write.
const callbackTimeout = 30 * time.Second

// errSMSUnauthorized means the provider does not accept the credentials: wrong, revoked, or of a
// closed account.
var errSMSUnauthorized = errors.New("sms: the provider does not accept the credentials")

// errSMSSenderNotFound means the account has no such sender.
var errSMSSenderNotFound = errors.New("sms: the account has no such sender")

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

// configureSMSCallback points the sender's callbacks at the hook of key, for the adapter that
// declares Callback setup (ADR 0308), through the one ConfigureHook operation every Provider that
// registers a hook URL is asked (ADR 0319), and answers the sender's state. An adapter that does not
// declare it is never asked: its sender is manual. A registration the Provider forbids or refuses is
// manual too, and `UNSUPPORTED` is a sender with no callback.
func (m *Module) configureSMSCallback(ctx context.Context, account connections.SMSAccount, values map[string]string, key, previousKey string) (messaging.CallbackSetup, error) {
	if !account.Setup.HookSetup {
		return messaging.CallbacksManual, nil
	}
	ctx, cancel := context.WithTimeout(ctx, callbackTimeout)
	defer cancel()
	req := &v1.ConfigureHookRequest{
		ProviderId: string(account.Provider), SettingsVersion: account.Version, Credentials: account.SendCredentials(),
		Settings: values, Capability: v1.Capability_CAPABILITY_SMS_SEND, Action: v1.HookAction_HOOK_ACTION_REGISTER, Url: m.hookURL(key),
	}
	if previousKey != "" {
		req.PreviousUrl = m.hookURL(previousKey)
	}
	reply, err := m.hooks.ConfigureHook(ctx, req)
	if err != nil || reply == nil || providerexecutor.Busy(reply.GetIssue()) {
		if m.inspectHook(ctx, req) == hookownership.HookOwned {
			return messaging.CallbacksRegistered, nil
		}
		if previousKey == "" {
			return messaging.CallbacksManual, nil
		}
		return "", errCallbackUnavailable
	}
	switch issue := reply.GetIssue(); issue.GetKind() {
	case v1.IssueKind_ISSUE_KIND_UNSPECIFIED:
		if reply.GetRegistered() {
			return messaging.CallbacksRegistered, nil
		}
		return messaging.CallbacksManual, nil
	case v1.IssueKind_ISSUE_KIND_UNSUPPORTED:
		return messaging.CallbacksNone, nil
	case v1.IssueKind_ISSUE_KIND_INVALID_CREDENTIALS, v1.IssueKind_ISSUE_KIND_PERMISSION_DENIED:
		return "", errSMSUnauthorized
	case v1.IssueKind_ISSUE_KIND_SETUP_REQUIRED:
		return "", errSMSSenderNotFound
	default:
		if issue.GetKind() == v1.IssueKind_ISSUE_KIND_REQUEST_REFUSED && previousKey == "" {
			return messaging.CallbacksManual, nil
		}
		if code := issue.GetErrorCode(); code != 0 {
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
func smsCallbackRefusal(err error, account connections.SMSAccount, values map[string]string) error {
	provider := map[string]any{providerKey: account.Setup.DisplayName}
	switch {
	case errors.Is(err, errSMSUnauthorized):
		return refuse(validation.Nested(fieldname.Config, fieldname.ConnectionID), i18n.ErrorsIntegrationSmsCredentialsRefused, provider)
	case errors.Is(err, errSMSSenderNotFound):
		identity := account.Setup.SMS.AddressField(values)
		return refuse(validation.Nested(fieldname.Config, validation.Nested(fieldname.Values, identity)), i18n.ErrorsIntegrationSmsSenderNotFound, map[string]any{providerKey: account.Setup.DisplayName, "From": values[identity]})
	case errors.Is(err, errCallbackRefused), errors.Is(err, errCallbackNotMoved):
		if code, ok := errors.AsType[callbackRefusedError](err); ok {
			return refuse(fieldname.Config, i18n.ErrorsIntegrationSmsErrorCode, map[string]any{providerKey: account.Setup.DisplayName, "Code": int32(code)})
		}
		return refuse(fieldname.Config, i18n.ErrorsIntegrationSmsError, provider)
	}
	// An unavailable Provider, a failed call and a deployment with no executor are the Provider not reached.
	return refuse(fieldname.Config, i18n.ErrorsIntegrationSmsUnreachable, provider)
}

// smsRegistration is what takes back the callbacks set for the sender stored on the account.
func (m *Module) smsRegistration(account connections.SMSAccount, stored messaging.GenericSenderConfig, key, previousKey string) *hookRegistration {
	sender := hooked{
		provider: account.Provider, channel: channels.SMS, capability: v1.Capability_CAPABILITY_SMS_SEND,
		use: providercatalog.SenderUse{DisplayName: account.Setup.DisplayName},
	}
	return &hookRegistration{
		call: hookCall{
			module: m, sender: sender, version: account.Version, credentials: account.SendCredentials(), values: stored.Values,
			key: key, previousKey: previousKey,
		},
		connectionID: account.ID, number: stored.Address,
	}
}

// repointSMSCallback moves a registered sender to the hook of the new key before the key changes;
// a refusal keeps the old key. A sender the app did not register is not touched: its hook URL is
// shown to paste again.
func (m *Module) repointSMSCallback(ctx context.Context, s *ent.Scoped, row *ent.Integration, key string) (*string, *hookRegistration, error) {
	if row.ConnectionID == nil {
		return nil, nil, nil
	}
	cfg, err := storedGeneric(m.cipher, row)
	if err != nil || cfg.CallbackSetup != messaging.CallbacksRegistered {
		return nil, nil, err
	}
	account, err := m.connections.AuthorizeSMS(ctx, s, *row.ConnectionID, false)
	if err != nil {
		return nil, nil, err
	}
	sealed, err := secrets.SealJSON(m.cipher, cfg)
	if err != nil {
		return nil, nil, err
	}
	state, err := m.configureSMSCallback(ctx, account, cfg.Values, key, row.IngestKey)
	if err == nil && state != messaging.CallbacksRegistered {
		err = errCallbackNotMoved
	}
	if err != nil {
		return nil, nil, smsCallbackRefusal(err, account, cfg.Values)
	}
	return &sealed, m.smsRegistration(account, cfg, key, row.IngestKey), nil
}

// repointGeneric moves the callbacks of a generic sender to the hook of the new key before the key
// changes, when it is an SMS sender, whose Provider takes an address without asking it. A WhatsApp
// number moves once the key is saved (moveNumberCallback), and any other generic sender is not
// pointed by the app.
func (m *Module) repointGeneric(ctx context.Context, s *ent.Scoped, row *ent.Integration, key string) (*string, *hookRegistration, error) {
	switch row.Channel {
	case channels.SMS:
		return m.repointSMSCallback(ctx, s, row, key)
	case channels.Email, channels.Telegram, channels.WhatsApp:
	}
	return nil, nil, nil
}
