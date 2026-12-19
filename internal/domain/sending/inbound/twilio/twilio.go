// Package twilio reads Twilio's callbacks (delivery reports and replies) through the provider
// executor.
package twilio

import (
	"context"

	providerexec "github.com/getsphericon/integrations"
	provider "github.com/getsphericon/integrations/providers/twilio"

	"github.com/getsphericon/sphericon/internal/domain/sending/inbound"
	"github.com/getsphericon/sphericon/internal/domain/sending/inbound/smscallback"
)

type Adapter struct {
	executor providerexec.CallbackExecutor
}

func New(executor providerexec.CallbackExecutor) *Adapter { return &Adapter{executor: executor} }

// Reporting: Twilio reports the deliveries of texts, and no complaints.
func (*Adapter) Reporting(inbound.TwilioSettings) inbound.Reporting {
	return inbound.Reporting{}
}

// Handle has the executor verify the request with the Auth Token (the retiring one too) and the
// Integration's account, and reads what it found.
func (a *Adapter) Handle(ctx context.Context, in inbound.Input, s inbound.TwilioSettings) (inbound.Result, error) {
	tokens := s.AuthToken.Accepted()
	if len(tokens) == 0 {
		return inbound.Result{}, inbound.ErrUnauthentic
	}
	credentials := map[string]string{"authToken": tokens[0]}
	for name, value := range in.Account.Credentials {
		credentials[name] = value
	}
	if len(tokens) > 1 {
		credentials["previousAuthToken"] = tokens[1]
	}
	return smscallback.New(a.executor).Handle(ctx, smscallback.Provider{
		ID: provider.ID, Credentials: credentials, Settings: in.Account.Settings, Headers: []string{"X-Twilio-Signature"},
	}, in.Request)
}
