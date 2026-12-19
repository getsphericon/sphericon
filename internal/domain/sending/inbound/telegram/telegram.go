// Package telegram maps verified Telegram callback facts to the app's inbound model.
package telegram

import (
	"context"
	"time"

	providerexec "github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	provider "github.com/getsphericon/integrations/providers/telegram"

	"github.com/getsphericon/sphericon/internal/domain/sending/inbound"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/inboundfacts"
)

type Adapter struct {
	executor providerexec.CallbackExecutor
}

func New(executor providerexec.CallbackExecutor) *Adapter { return &Adapter{executor: executor} }

func (*Adapter) Reporting(inbound.TelegramSettings) inbound.Reporting { return inbound.Reporting{} }

func (a *Adapter) Handle(ctx context.Context, in inbound.Input, s inbound.TelegramSettings) (inboundfacts.Result, error) {
	if a.executor == nil {
		return inboundfacts.Result{}, inboundfacts.ErrUnavailable
	}
	req := &v1.VerifyCallbackRequest{
		ProviderId: provider.ID, Method: in.Request.Method, Url: in.Request.URL, Body: in.Request.Body,
		Credentials: map[string]string{"current_secret": s.Secret.Current, "previous_secret": s.Secret.Retiring},
	}
	if req.GetMethod() == "" {
		req.Method = "POST"
	}
	if values := in.Request.Header.Values(provider.SecretHeader); len(values) > 0 {
		header := &v1.CallbackHeader{Name: provider.SecretHeader}
		for _, value := range values {
			header.Values = append(header.Values, []byte(value))
		}
		req.Headers = []*v1.CallbackHeader{header}
	}
	out, err := a.executor.VerifyCallback(ctx, req)
	if err != nil {
		return inboundfacts.Result{}, inboundfacts.ErrUnavailable
	}
	switch out.GetOutcome() {
	case v1.CallbackOutcome_CALLBACK_OUTCOME_UNAUTHENTIC:
		return inboundfacts.Result{}, inboundfacts.ErrUnauthentic
	case v1.CallbackOutcome_CALLBACK_OUTCOME_MALFORMED:
		return inboundfacts.Result{}, inboundfacts.ErrMalformed
	case v1.CallbackOutcome_CALLBACK_OUTCOME_VERIFIED:
	default:
		return inboundfacts.Result{}, inboundfacts.ErrUnavailable
	}
	// A Telegram webhook is acknowledged by its status code alone.
	if out.GetAcknowledgement() != nil {
		return inboundfacts.Result{}, inboundfacts.ErrUnreadable
	}
	var updates []*v1.TelegramUpdate
	switch result := out.GetResult().(type) {
	case nil:
	case *v1.VerifyCallbackResponse_TelegramUpdates:
		updates = result.TelegramUpdates.GetUpdates()
	default:
		return inboundfacts.Result{}, inboundfacts.ErrUnreadable
	}
	if len(updates) > inboundfacts.MaxFacts {
		return inboundfacts.Result{}, inboundfacts.ErrUnreadable
	}
	var b inboundfacts.Builder
	for _, update := range updates {
		var at time.Time
		if update != nil && update.UnixSeconds != nil {
			at = time.Unix(update.GetUnixSeconds(), 0).UTC()
		}
		if update != nil && update.Reachable != nil {
			fact := inboundfacts.ReachabilityChange{
				ID: update.GetEventId(), Destination: update.GetDestination(), OccurredAt: at,
				Reachable: update.GetReachable(),
			}
			if !fact.Reachable {
				fact.Reason = inboundfacts.Blocked
			}
			err = b.Reachability(fact)
		} else {
			err = b.Message(inboundfacts.InboundMessage{
				ID: update.GetEventId(), Destination: update.GetDestination(), OccurredAt: at,
				Channel: inboundfacts.TelegramChannel, ChatID: update.GetChatId(), MessageID: update.GetMessageId(),
				Text: update.GetText(), Payload: update.GetPayload(), CallbackID: update.GetCallbackId(),
			})
		}
		if err != nil {
			return inboundfacts.Result{}, err
		}
	}
	return b.Result(), nil
}
