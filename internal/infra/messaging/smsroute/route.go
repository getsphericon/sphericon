// Package smsroute adapts the shared SMS executor to the app's SMS sender.
package smsroute

import (
	"encoding/json"
	"maps"

	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// Config holds the sender settings. The Connection holds the credentials.
type Config struct {
	CallbacksSet  bool              `json:"callbacksSet,omitempty"`
	ClaimProvider string            `json:"claimProvider,omitempty"`
	From          string            `json:"from"`
	Dependencies  map[string]string `json:"dependencies,omitempty"`
}

func (cfg Config) Settings() map[string]string {
	settings := make(map[string]string, len(cfg.Dependencies)+1)
	maps.Copy(settings, cfg.Dependencies)
	settings["from"] = cfg.From
	return settings
}

type sender struct{ messaging.ExecutorSMSSender }

// A connected sender may have no working reply webhook. Marketing messages
// must offer an opt-out that still works when the recipient cannot reply.
func (sender) RequiresUnsubscribeLink() bool { return true }

// Descriptor registers sender validation and construction for an SMS route of any Connection.
func Descriptor() messaging.ProviderDescriptor {
	return messaging.ProviderDescriptor{
		Provider: providers.SMS,
		Build: func(raw []byte, deps messaging.Deps) (any, error) {
			var cfg Config
			if err := json.Unmarshal(raw, &cfg); err != nil {
				return nil, err
			}
			if cfg.From == "" || deps.SMSAuthorization.Provider == "" || deps.ProviderExecutor == nil {
				return nil, messaging.ErrUnusableConfig
			}
			sms := messaging.ExecutorSMSSender{Settings: cfg.Settings(), Authorization: deps.SMSAuthorization, Executor: deps.ProviderExecutor, NoDeliveryReports: !deps.SMSAuthorization.DeliveryReports}
			return sender{sms}, nil
		},
	}
}
