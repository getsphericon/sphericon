// Package smsroute adapts the shared SMS executor to the app's SMS sender.
package smsroute

import (
	"encoding/json"

	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

type sender struct {
	messaging.ExecutorSMSSender

	// callbackSetup says whether the app set the sender's callbacks at the Integration's hook,
	// so a STOP reply is read.
	callbackSetup messaging.CallbackSetup
}

// A connected sender whose callbacks the app did not register may have no working reply webhook.
// Marketing messages must offer an opt-out that still works when the recipient cannot reply.
func (s sender) RequiresUnsubscribeLink() bool {
	return s.callbackSetup != messaging.CallbacksRegistered
}

// Descriptor registers sender construction for the generic sender of the SMS Channel, whichever
// Provider's Connection it sends through.
func Descriptor() messaging.ProviderDescriptor {
	return messaging.ProviderDescriptor{
		Channel: channels.SMS,
		Build: func(raw []byte, deps messaging.Deps) (any, error) {
			var cfg messaging.GenericSenderConfig
			if err := json.Unmarshal(raw, &cfg); err != nil {
				return nil, err
			}
			if cfg.Address == "" || deps.AccountAuthorization.Provider == "" || deps.ProviderExecutor == nil {
				return nil, messaging.ErrUnusableConfig
			}
			sms := messaging.ExecutorSMSSender{Settings: cfg.Values, Authorization: deps.AccountAuthorization, Executor: deps.ProviderExecutor, NoDeliveryReports: !deps.AccountAuthorization.DeliveryReports}
			return sender{ExecutorSMSSender: sms, callbackSetup: cfg.CallbackSetup}, nil
		},
	}
}
