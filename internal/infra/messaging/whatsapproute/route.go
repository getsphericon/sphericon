// Package whatsapproute adapts the shared WhatsApp executor to the app's WhatsApp sender.
package whatsapproute

import (
	"encoding/json"

	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// Descriptor registers sender construction for the generic sender of the WhatsApp Channel, whichever
// Provider's Connection it sends through.
func Descriptor() messaging.ProviderDescriptor {
	return messaging.ProviderDescriptor{
		Channel: channels.WhatsApp,
		Build: func(raw []byte, deps messaging.Deps) (any, error) {
			var cfg messaging.GenericSenderConfig
			if err := json.Unmarshal(raw, &cfg); err != nil {
				return nil, err
			}
			executor, ok := deps.ProviderExecutor.(messaging.WhatsAppExecutor)
			if cfg.Address == "" || deps.AccountAuthorization.Provider == "" || !ok {
				return nil, messaging.ErrUnusableConfig
			}
			return messaging.ExecutorWhatsAppSender{Settings: cfg.Values, Authorization: deps.AccountAuthorization, Executor: executor}, nil
		},
	}
}
