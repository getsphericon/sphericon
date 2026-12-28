// Package telegram maps app messaging operations to the provider executor.
package telegram

import (
	"context"
	"errors"
	"fmt"

	providerexec "github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"google.golang.org/protobuf/types/known/durationpb"

	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

var errUnconfirmed = errors.New("telegram: provider operation unconfirmed")

// Descriptor builds a Telegram sender through the adapter selected for its Connection.
func Descriptor(executor providerexec.TelegramExecutor) messaging.ProviderDescriptor {
	return messaging.ProviderDescriptor{
		Channel: channels.Telegram,
		Build: func(_ []byte, deps messaging.Deps) (any, error) {
			if deps.AccountAuthorization.Provider == "" || executor == nil {
				return nil, messaging.ErrUnusableConfig
			}
			return &bot{executor: executor, account: deps.AccountAuthorization}, nil
		},
	}
}

type bot struct {
	executor providerexec.TelegramExecutor
	account  messaging.AccountAuthorization
}

func telegramOutcome(outcome v1.SendOutcome, diagnostic v1.Diagnostic, code int32, asked *durationpb.Duration) error {
	switch outcome {
	case v1.SendOutcome_SEND_OUTCOME_ACCEPTED:
		return nil
	case v1.SendOutcome_SEND_OUTCOME_REFUSED:
		if diagnostic == v1.Diagnostic_DIAGNOSTIC_EXECUTOR_SATURATED {
			return messaging.ErrExecutorBusy
		}
		return &messaging.TelegramError{
			Code: int(code), Diagnostic: diagnostic,
			RetryAfter: asked.AsDuration(),
		}
	default:
		return errUnconfirmed
	}
}

func (b *bot) SendMessage(ctx context.Context, msg messaging.TelegramMessage) (messaging.TelegramSent, error) {
	request := &v1.SendTelegramRequest{
		ProviderId: string(b.account.Provider), SettingsVersion: b.account.SettingsVersion, Credentials: b.account.Credentials,
		ChatId: msg.ChatID, Text: msg.Text, ImageUrl: msg.ImageURL,
		NoLinkPreview: msg.NoLinkPreview, UnsubscribeButton: msg.UnsubscribeButton,
	}
	for _, button := range msg.Buttons {
		request.Buttons = append(request.Buttons, &v1.TelegramButton{Label: button.Label, Url: button.URL})
	}
	out, err := b.executor.SendTelegram(ctx, request)
	if err != nil {
		return messaging.TelegramSent{}, messaging.CallError(err)
	}
	if err := telegramOutcome(out.GetOutcome(), out.GetDiagnostic(), out.GetErrorCode(), out.GetRetryAfter()); err != nil {
		if refused, ok := errors.AsType[*messaging.TelegramError](err); ok {
			if refused.Diagnostic == v1.Diagnostic_DIAGNOSTIC_NOT_CONNECTED {
				return messaging.TelegramSent{}, errors.New("telegram: provider connection failed")
			}
			return messaging.TelegramSent{}, err
		}
		return messaging.TelegramSent{}, fmt.Errorf("%w: %w", messaging.ErrAmbiguous, err)
	}
	if out.GetMessageId() <= 0 {
		return messaging.TelegramSent{}, fmt.Errorf("%w: %w", messaging.ErrAmbiguous, errUnconfirmed)
	}
	return messaging.TelegramSent{MessageID: out.GetMessageId()}, nil
}

func (b *bot) AnswerCallbackQuery(ctx context.Context, callbackID string) error {
	out, err := b.executor.AcknowledgeTelegram(ctx, &v1.AcknowledgeTelegramRequest{
		ProviderId: string(b.account.Provider), SettingsVersion: b.account.SettingsVersion, Credentials: b.account.Credentials,
		CallbackId: callbackID,
	})
	if err != nil {
		return err
	}
	return telegramOutcome(out.GetOutcome(), out.GetDiagnostic(), out.GetErrorCode(), out.GetRetryAfter())
}
