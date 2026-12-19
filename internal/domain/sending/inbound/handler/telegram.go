package handler

import (
	"time"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/inboundfacts"
)

// telegramUpdates reads the updates of a verified reply on the Telegram Channel into facts.
func telegramUpdates(reply *v1.VerifyCallbackResponse) (inboundfacts.Result, error) {
	// A Telegram webhook is acknowledged by its status code alone.
	if reply.GetAcknowledgement() != nil {
		return inboundfacts.Result{}, inboundfacts.ErrUnreadable
	}
	var updates []*v1.TelegramUpdate
	switch result := reply.GetResult().(type) {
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
		var err error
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
