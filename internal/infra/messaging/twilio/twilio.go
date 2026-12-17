// Package twilio translates stored Twilio Integration settings for the shared executor.
package twilio

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"

	providerexec "github.com/getsphericon/integrations"
	shared "github.com/getsphericon/integrations/twilio"

	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/smsrender"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

const DefaultAPIURL = shared.DefaultAPIURL

// MaxLength is the longest text Twilio sends, in characters as smsrender.Measure counts them:
// 1,600 in GSM-7 and 700 in UCS-2, the maximum length of a concatenated message
// (https://www.twilio.com/docs/glossary/what-sms-character-limit). Twilio refuses a longer body
// with error 21617 (https://www.twilio.com/docs/api/errors/21617) and documents no cap on segments.
// A GSM-7 extension character counts two and a UCS-2 character beyond the BMP two UTF-16 code
// units, as they are encoded, so a text within the limit always goes.
var MaxLength = smsrender.Limit{GSM7: 1600, UCS2: 700}

// Config is the stored config of a Twilio Integration. Secret is the API key's secret when
// APIKeySID is set, else the account's Auth Token. From is a number in E.164, an alphanumeric
// sender ID or a Messaging Service SID.
type Config struct {
	AccountSID string `json:"account_sid"`
	APIKeySID  string `json:"api_key_sid,omitempty"`
	Secret     string `json:"secret"`
	From       string `json:"from"`
	// CallbacksSet records that connecting pointed the sender's callbacks at the Integration's hook;
	// false when they could not be set and the address is to be given to Twilio by hand.
	CallbacksSet bool `json:"callbacks_set,omitempty"`
}

var (
	accountSIDFormat = regexp.MustCompile(`^AC[0-9a-fA-F]{32}$`)
	apiKeySIDFormat  = regexp.MustCompile(`^SK[0-9a-fA-F]{32}$`)
	// secretFormat is what twilio-go sends as a password: letters and digits only.
	secretFormat = regexp.MustCompile(`^[A-Za-z0-9]+$`)
)

// Field errors of a config, each naming the field it is about.
var (
	ErrAccountSID = errors.New("this is not a Twilio Account SID: it starts with AC and has 34 characters")
	ErrAPIKeySID  = errors.New("this is not a Twilio API key SID: it starts with SK and has 34 characters")
	ErrSecret     = errors.New("the secret is letters and digits, as Twilio shows it")
	ErrFrom       = errors.New("send from a phone number in international format (+15017250604), an alphanumeric sender ID of up to 11 characters or a Messaging Service SID (MG…)")
)

// FieldError is a config refusal on one of its fields: accountSid, apiKeySid, secret or from.
type FieldError struct {
	Field string
	Err   error
}

func (e *FieldError) Error() string { return e.Err.Error() }
func (e *FieldError) Unwrap() error { return e.Err }

// FromKind is what from names, ok false when it names nothing Twilio sends from.
func FromKind(from string) (messaging.SMSFromKind, bool) {
	kind := shared.SenderKind(from)
	if kind == "service" {
		return messaging.SMSFromMessagingService, true
	}
	return messaging.SMSFromKind(kind), kind != ""
}

// Validate checks the shape of a config: the SIDs, the secret and the sender. A blank secret is
// refused: the caller carries a stored one forward before validating.
func Validate(c Config) error {
	if !accountSIDFormat.MatchString(c.AccountSID) {
		return &FieldError{Field: "accountSid", Err: ErrAccountSID}
	}
	if c.APIKeySID != "" && !apiKeySIDFormat.MatchString(c.APIKeySID) {
		return &FieldError{Field: "apiKeySid", Err: ErrAPIKeySID}
	}
	if !secretFormat.MatchString(c.Secret) {
		return &FieldError{Field: "secret", Err: ErrSecret}
	}
	if _, ok := FromKind(c.From); !ok {
		return &FieldError{Field: "from", Err: ErrFrom}
	}
	return nil
}

// Descriptor registers the Twilio provider with the messaging catalog; apiURL is the REST API base
// URL every account of the Instance is reached at.
func Descriptor(executor providerexec.Executor) messaging.ProviderDescriptor {
	return messaging.ProviderDescriptor{
		Provider: providers.Twilio,
		Validate: func(config []byte) error {
			c, err := parse(config)
			if err != nil {
				return err
			}
			return Validate(c)
		},
		Build: func(config []byte, deps messaging.Deps) (any, error) {
			c, err := parse(config)
			if err != nil {
				return nil, err
			}
			if deps.ProviderExecutor != nil {
				return c.Sender(deps.ProviderExecutor), nil
			}
			return c.Sender(executor), nil
		},
	}
}

func parse(config []byte) (Config, error) {
	var c Config
	if err := json.Unmarshal(config, &c); err != nil {
		return Config{}, fmt.Errorf("twilio: read config: %w", err)
	}
	return c, nil
}

// Credentials opens the fields the executor needs for SMS or callback registration.
func (c Config) Credentials() map[string]string {
	out := map[string]string{"accountSid": c.AccountSID}
	if c.APIKeySID == "" {
		out["authToken"] = c.Secret
	} else {
		out["apiKeySid"], out["apiKeySecret"] = c.APIKeySID, c.Secret
	}
	return out
}

func (c Config) Settings() map[string]string {
	return map[string]string{"from": c.From, "senderKind": shared.SenderKind(c.From)}
}

func (c Config) Sender(executor providerexec.Executor) messaging.ExecutorSMSSender {
	return messaging.ExecutorSMSSender{
		Executor: executor, Settings: c.Settings(),
		Authorization: messaging.SMSAuthorization{Provider: shared.ID, SettingsVersion: 1, Credentials: c.Credentials()},
	}
}
