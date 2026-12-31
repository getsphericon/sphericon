package messaging

import (
	"context"
	"fmt"

	providerexec "github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
)

var errTelegramUnconfirmed = fmt.Errorf("%w: telegram: provider operation unconfirmed", ErrAmbiguous)

// ExecutorTelegramBot is the bot of a Telegram account, reached through the provider executor.
type ExecutorTelegramBot struct {
	Authorization AccountAuthorization
	Executor      providerexec.TelegramExecutor
}

func telegramOutcome(result *v1.SendResult) error {
	switch result.GetOutcome() {
	case v1.SendOutcome_SEND_OUTCOME_ACCEPTED:
		return nil
	case v1.SendOutcome_SEND_OUTCOME_REFUSED:
		if err := executorRefusal(result); err != nil {
			return err
		}
		return &TelegramError{Code: int(result.GetErrorCode()), Diagnostic: result.GetDiagnostic(), Kind: result.GetFailureKind()}
	default:
		return errTelegramUnconfirmed
	}
}

func (b ExecutorTelegramBot) SendMessage(ctx context.Context, msg TelegramMessage) (TelegramSent, error) {
	request := &v1.SendTelegramRequest{
		Account: b.Authorization.Account,
		ChatId:  msg.ChatID, Text: msg.Text, ImageUrl: msg.ImageURL,
		NoLinkPreview: msg.NoLinkPreview, UnsubscribeButton: msg.UnsubscribeButton,
	}
	for _, button := range msg.Buttons {
		request.Buttons = append(request.Buttons, &v1.TelegramButton{Label: button.Label, Url: button.URL})
	}
	out, err := b.Executor.SendTelegram(ctx, request)
	if err != nil {
		return TelegramSent{}, CallError(err)
	}
	if err := telegramOutcome(out.GetResult()); err != nil {
		return TelegramSent{}, err
	}
	return TelegramSent{MessageID: out.GetMessageId()}, nil
}

func (b ExecutorTelegramBot) AnswerCallbackQuery(ctx context.Context, callbackID string) error {
	out, err := b.Executor.AcknowledgeTelegram(ctx, &v1.AcknowledgeTelegramRequest{
		Account:    b.Authorization.Account,
		CallbackId: callbackID,
	})
	if err != nil {
		return err
	}
	return telegramOutcome(out.GetResult())
}
