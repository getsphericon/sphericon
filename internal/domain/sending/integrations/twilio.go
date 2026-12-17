package integrations

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/messaging/twilio"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// A Twilio Integration is a Workspace's own Twilio account on the sms Channel (spec #1032,
// "Connecting Twilio"), stored before a sender took a Connection: none is created now. Its config holds
// the send credential and the sender, and no write changes them; the Auth Token Twilio signs its
// callbacks with is the twilio Inbound adapter's Auth Token setting, which is rotated alone. It sends,
// reads its callbacks and is pointed at a new hook key as it is stored.

// twilioTimeout bounds the Twilio calls of one write.
const twilioTimeout = 30 * time.Second

// RedactedTwilio is the read side: the account, the key, the sender and whether its callbacks were
// pointed at the hook. Never the secret.
type RedactedTwilio struct {
	AccountSID   string
	APIKeySID    string
	From         string
	FromKind     messaging.SMSFromKind
	CallbacksSet bool
}

// twilioConfigOf opens a Twilio Integration's stored config.
func (m *Module) twilioConfigOf(row *ent.Integration) (twilio.Config, error) {
	plaintext, err := m.cipher.Decrypt(row.ConfigEncrypted)
	if err != nil {
		return twilio.Config{}, err
	}
	var c twilio.Config
	err = json.Unmarshal(plaintext, &c)
	return c, err
}

func (m *Module) configureTwilioCallback(ctx context.Context, version uint32, credentials, settings map[string]string, key string) (bool, error) {
	if m.smsCallbacks == nil {
		return false, messaging.ErrNoProvider
	}
	ctx, cancel := context.WithTimeout(ctx, twilioTimeout)
	defer cancel()
	reply, err := m.smsCallbacks.ConfigureSMSCallback(ctx, &v1.ConfigureSMSCallbackRequest{
		ProviderId: string(providers.Twilio), SettingsVersion: version, Credentials: credentials,
		Settings: settings, Url: m.hookURL(key),
	})
	if err != nil {
		return false, err
	}
	switch reply.GetIssue() {
	case v1.CheckIssue_CHECK_ISSUE_UNSPECIFIED:
		return reply.GetRegistered(), nil
	case v1.CheckIssue_CHECK_ISSUE_INVALID_CREDENTIALS, v1.CheckIssue_CHECK_ISSUE_PERMISSION_DENIED:
		return false, messaging.ErrSMSUnauthorized
	case v1.CheckIssue_CHECK_ISSUE_SETUP_REQUIRED:
		return false, messaging.ErrSMSSenderNotFound
	default:
		return false, messaging.ErrNoProvider
	}
}

// twilioRefusal turns a Twilio failure into a refusal of the write: credentials Twilio does not
// accept on the secret, a sender the account does not have on from, any other answer of Twilio in
// its own words, and an unreachable Twilio as such.
func twilioRefusal(err error, from string) error {
	switch {
	case errors.Is(err, messaging.ErrSMSUnauthorized):
		return refuse(validation.Nested(fieldname.Config, fieldname.Secret), i18n.ErrorsIntegrationTwilioRefused, nil)
	case errors.Is(err, messaging.ErrSMSSenderNotFound):
		return refuse(validation.Nested(fieldname.Config, fieldname.From), i18n.ErrorsIntegrationTwilioSenderNotFound, map[string]any{"From": from})
	}
	if e, ok := errors.AsType[*messaging.SMSError](err); ok {
		return refuse(fieldname.Config, i18n.ErrorsIntegrationTwilioError, map[string]any{detailKey: e.Message})
	}
	return refuse(fieldname.Config, i18n.ErrorsIntegrationTwilioUnreachable, map[string]any{detailKey: err.Error()})
}

// editTwilio refuses a new config of a Twilio Integration, which no write takes: its credentials stay
// as they are stored.
func (m *Module) editTwilio(_ context.Context, _ *ent.Scoped, _ *ent.Integration, in UpdateInput) (configEdit, error) {
	if _, ok := in.Config.Get(); ok {
		return configEdit{}, refuse(fieldname.Config, i18n.ErrorsIntegrationKindMismatch, nil)
	}
	return configEdit{}, nil
}

// repointTwilio points a stored Twilio Integration's sender at the hook of key, as a new key asks,
// enabled or not, and returns the sealed config to store.
func (m *Module) repointTwilio(ctx context.Context, _ *ent.Scoped, row *ent.Integration, key string) (*string, error) {
	stored, err := m.twilioConfigOf(row)
	if err != nil {
		return nil, err
	}
	stored.CallbacksSet, err = m.configureTwilioCallback(ctx, 1, stored.Credentials(), stored.Settings(), key)
	if err != nil {
		return nil, twilioRefusal(err, stored.From)
	}
	plaintext, err := json.Marshal(stored)
	if err != nil {
		return nil, err
	}
	enc, err := m.cipher.Encrypt(plaintext)
	if err != nil {
		return nil, err
	}
	return &enc, nil
}

// redactTwilio is the read side of a stored Twilio config.
func redactTwilio(plaintext []byte) (RedactedConfig, error) {
	var c twilio.Config
	if err := json.Unmarshal(plaintext, &c); err != nil {
		return RedactedConfig{}, err
	}
	kind, _ := twilio.FromKind(c.From)
	return RedactedConfig{Twilio: &RedactedTwilio{
		AccountSID: c.AccountSID, APIKeySID: c.APIKeySID, From: c.From, FromKind: kind, CallbacksSet: c.CallbacksSet,
	}}, nil
}
