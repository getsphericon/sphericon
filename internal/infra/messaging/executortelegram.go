package messaging

import (
	"context"
	"errors"
	"fmt"

	providerexec "github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"google.golang.org/protobuf/types/known/durationpb"
)

var errTelegramUnconfirmed = errors.New("telegram: provider operation unconfirmed")

// ExecutorTelegramBot is the bot of a Telegram account, reached through the provider executor.
type ExecutorTelegramBot struct {
	Authorization AccountAuthorization
	Executor      providerexec.TelegramExecutor
}

func telegramOutcome(outcome v1.SendOutcome, diagnostic v1.Diagnostic, code int32, asked *durationpb.Duration) error {
	switch outcome {
	case v1.SendOutcome_SEND_OUTCOME_ACCEPTED:
		return nil
	case v1.SendOutcome_SEND_OUTCOME_REFUSED:
		if diagnostic == v1.Diagnostic_DIAGNOSTIC_EXECUTOR_SATURATED {
			return ErrExecutorBusy
		}
		return &TelegramError{
			Code: int(code), Diagnostic: diagnostic,
			RetryAfter: asked.AsDuration(),
		}
	default:
		return errTelegramUnconfirmed
	}
}

func (b ExecutorTelegramBot) SendMessage(ctx context.Context, msg TelegramMessage) (TelegramSent, error) {
	request := &v1.SendTelegramRequest{
		ProviderId: string(b.Authorization.Provider), SettingsVersion: b.Authorization.SettingsVersion, Credentials: b.Authorization.Credentials,
		ChatId: msg.ChatID, Text: msg.Text, ImageUrl: msg.ImageURL,
		NoLinkPreview: msg.NoLinkPreview, UnsubscribeButton: msg.UnsubscribeButton,
	}
	for _, button := range msg.Buttons {
		request.Buttons = append(request.Buttons, &v1.TelegramButton{Label: button.Label, Url: button.URL})
	}
	out, err := b.Executor.SendTelegram(ctx, request)
	if err != nil {
		return TelegramSent{}, CallError(err)
	}
	if err := telegramOutcome(out.GetOutcome(), out.GetDiagnostic(), out.GetErrorCode(), out.GetRetryAfter()); err != nil {
		if refused, ok := errors.AsType[*TelegramError](err); ok {
			if refused.Diagnostic == v1.Diagnostic_DIAGNOSTIC_NOT_CONNECTED {
				return TelegramSent{}, errors.New("telegram: provider connection failed")
			}
			return TelegramSent{}, err
		}
		return TelegramSent{}, fmt.Errorf("%w: %w", ErrAmbiguous, err)
	}
	if out.GetMessageId() <= 0 {
		return TelegramSent{}, fmt.Errorf("%w: %w", ErrAmbiguous, errTelegramUnconfirmed)
	}
	return TelegramSent{MessageID: out.GetMessageId()}, nil
}

func (b ExecutorTelegramBot) AnswerCallbackQuery(ctx context.Context, callbackID string) error {
	out, err := b.Executor.AcknowledgeTelegram(ctx, &v1.AcknowledgeTelegramRequest{
		ProviderId: string(b.Authorization.Provider), SettingsVersion: b.Authorization.SettingsVersion, Credentials: b.Authorization.Credentials,
		CallbackId: callbackID,
	})
	if err != nil {
		return err
	}
	return telegramOutcome(out.GetOutcome(), out.GetDiagnostic(), out.GetErrorCode(), out.GetRetryAfter())
}
