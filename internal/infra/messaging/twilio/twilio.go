// Package twilio translates stored Twilio Integration settings for the shared executor.
package twilio

import (
	"encoding/json"
	"fmt"

	providerexec "github.com/getsphericon/integrations"
	shared "github.com/getsphericon/integrations/providers/twilio"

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

// FromKind is what from names, ok false when it names nothing Twilio sends from.
func FromKind(from string) (messaging.SMSFromKind, bool) {
	switch shared.SenderKind(from) {
	case shared.SenderNumber:
		return messaging.SMSFromNumber, true
	case shared.SenderAlphanumeric:
		return messaging.SMSFromAlphanumeric, true
	case shared.SenderService:
		return messaging.SMSFromMessagingService, true
	default:
		return "", false
	}
}

// Descriptor registers the Twilio provider with the messaging catalog; apiURL is the REST API base
// URL every account of the Instance is reached at. It has no Validate: no write takes a Twilio config.
func Descriptor(executor providerexec.Executor) messaging.ProviderDescriptor {
	return messaging.ProviderDescriptor{
		Provider: providers.Twilio,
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
	return map[string]string{"from": c.From, "senderKind": string(shared.SenderKind(c.From))}
}

func (c Config) Sender(executor providerexec.Executor) messaging.ExecutorSMSSender {
	return messaging.ExecutorSMSSender{
		Executor: executor, Settings: c.Settings(),
		Authorization: messaging.SMSAuthorization{Provider: shared.ID, SettingsVersion: 1, Credentials: c.Credentials()},
	}
}
