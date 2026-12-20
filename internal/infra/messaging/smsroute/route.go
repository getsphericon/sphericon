// Package smsroute adapts the shared SMS executor to the app's SMS sender.
package smsroute

import (
	"encoding/json"

	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// CallbackSetup is how a sender's callbacks reach the Integration's hook (ADR 0308).
type CallbackSetup string

const (
	// CallbacksRegistered: the app set the address at the Provider.
	CallbacksRegistered CallbackSetup = "registered"
	// CallbacksManual: the adapter cannot set the address, or the Provider would not let it, so the
	// hook URL is shown to paste.
	CallbacksManual CallbackSetup = "manual"
	// CallbacksNone: the sender has no callback, as an alphanumeric sender ID has none.
	CallbacksNone CallbackSetup = "none"
)

// Config is what a generic SMS sender (ADR 0319) stores that a send reads: the values of the
// Provider's SMS use schema, and its Callback setup. The Connection holds the credentials.
type Config struct {
	CallbackSetup CallbackSetup `json:"callbackSetup,omitempty"`
	// Values is the object the Provider's SMS use schema describes: the sender (`from`) and the
	// fields it depends on. The executor receives it as it is.
	Values map[string]string `json:"values"`
}

// From is the sender the values name.
func (cfg Config) From() string { return cfg.Values[providers.SMSSenderSetting] }

type sender struct {
	messaging.ExecutorSMSSender

	// callbackSetup says whether the app set the sender's callbacks at the Integration's hook,
	// so a STOP reply is read.
	callbackSetup CallbackSetup
}

// A connected sender whose callbacks the app did not register may have no working reply webhook.
// Marketing messages must offer an opt-out that still works when the recipient cannot reply.
func (s sender) RequiresUnsubscribeLink() bool { return s.callbackSetup != CallbacksRegistered }

// Descriptor registers sender construction for the generic sender of the SMS Channel, whichever
// Provider's Connection it sends through.
func Descriptor() messaging.ProviderDescriptor {
	return messaging.ProviderDescriptor{
		Provider: providers.Generic,
		Channel:  channels.SMS,
		Build: func(raw []byte, deps messaging.Deps) (any, error) {
			var cfg Config
			if err := json.Unmarshal(raw, &cfg); err != nil {
				return nil, err
			}
			if cfg.From() == "" || deps.SMSAuthorization.Provider == "" || deps.ProviderExecutor == nil {
				return nil, messaging.ErrUnusableConfig
			}
			sms := messaging.ExecutorSMSSender{Settings: cfg.Values, Authorization: deps.SMSAuthorization, Executor: deps.ProviderExecutor, NoDeliveryReports: !deps.SMSAuthorization.DeliveryReports}
			return sender{ExecutorSMSSender: sms, callbackSetup: cfg.CallbackSetup}, nil
		},
	}
}
