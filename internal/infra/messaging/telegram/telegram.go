// Package telegram maps app messaging operations to the provider executor.
package telegram

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	providerexec "github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	provider "github.com/getsphericon/integrations/providers/telegram"

	"github.com/getsphericon/sphericon/internal/infra/httptelemetry"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

const DefaultAPIURL = provider.DefaultAPIURL

var errUnconfirmed = errors.New("telegram: provider operation unconfirmed")

// Descriptor is the generic sender of the Telegram Channel: a bot reached through the adapter of the
// Provider of its Connection, with that account's credentials.
func Descriptor(executor providerexec.TelegramExecutor) messaging.ProviderDescriptor {
	return messaging.ProviderDescriptor{
		Channel: channels.Telegram,
		Build: func(_ []byte, deps messaging.Deps) (any, error) {
			if deps.AccountAuthorization.Provider == "" || executor == nil {
				return nil, messaging.ErrUnusableConfig
			}
			return &Bot{executor: executor, provider: string(deps.AccountAuthorization.Provider), credentials: deps.AccountAuthorization.Credentials}, nil
		},
	}
}

type Bot struct {
	executor    providerexec.TelegramExecutor
	provider    string
	credentials map[string]string
}

// Embedded supplies an HTTP client with destination attributes disabled because
// the Bot API includes credentials in its URL path.
func Embedded(apiURL string, transport http.RoundTripper) *provider.Adapter {
	client := httptelemetry.New(httptelemetry.WithTransport(transport), httptelemetry.WithoutDestination())
	return provider.New(client, apiURL)
}

type Option func(*http.Client)

func WithTransport(rt http.RoundTripper) Option {
	return func(c *http.Client) { c.Transport = rt }
}

// New is a bot of the Provider whose adapter is the embedded Bot API one at apiURL, for the account
// the credentials open.
func New(apiURL, providerID string, credentials map[string]string, opts ...Option) *Bot {
	plain := &http.Client{}
	for _, opt := range opts {
		opt(plain)
	}
	return &Bot{executor: Embedded(apiURL, plain.Transport), provider: providerID, credentials: credentials}
}

func (b *Bot) execute(ctx context.Context, req *v1.TelegramRequest) (*v1.TelegramResponse, error) {
	req.ProviderId, req.Credentials = b.provider, b.credentials
	if b.executor == nil {
		return nil, errUnconfirmed
	}
	out, err := b.executor.Telegram(ctx, req)
	if err != nil {
		return nil, err
	}
	switch out.GetOutcome() {
	case v1.SendOutcome_SEND_OUTCOME_ACCEPTED:
		return out, nil
	case v1.SendOutcome_SEND_OUTCOME_REFUSED:
		if out.GetDiagnostic() == v1.Diagnostic_DIAGNOSTIC_EXECUTOR_SATURATED {
			return nil, messaging.ErrExecutorBusy
		}
		return nil, &messaging.TelegramError{
			Code: int(out.GetErrorCode()), Diagnostic: out.GetDiagnostic(),
			RetryAfter: time.Duration(out.GetRetryAfterSeconds()) * time.Second,
		}
	default:
		return nil, errUnconfirmed
	}
}

func (b *Bot) GetMe(ctx context.Context) (messaging.TelegramBotInfo, error) {
	out, err := b.execute(ctx, &v1.TelegramRequest{Operation: &v1.TelegramRequest_Identify{Identify: &v1.TelegramIdentify{}}})
	if err == nil && (out.GetBotId() <= 0 || out.GetUsername() == "") {
		err = errUnconfirmed
	}
	return messaging.TelegramBotInfo{ID: out.GetBotId(), Username: out.GetUsername()}, err
}

func (b *Bot) SetWebhook(ctx context.Context, hook messaging.TelegramWebhook) error {
	_, err := b.execute(ctx, &v1.TelegramRequest{Operation: &v1.TelegramRequest_Register{Register: &v1.TelegramWebhook{
		Url: hook.URL, SecretToken: hook.SecretToken, DropPendingUpdates: hook.DropPendingUpdates,
	}}})
	return err
}

func (b *Bot) DeleteWebhook(ctx context.Context, expectedURL string) error {
	_, err := b.execute(ctx, &v1.TelegramRequest{Operation: &v1.TelegramRequest_Release{Release: &v1.TelegramRelease{ExpectedUrl: expectedURL}}})
	return err
}

func (b *Bot) SendMessage(ctx context.Context, msg messaging.TelegramMessage) (messaging.TelegramSent, error) {
	request := &v1.TelegramMessage{
		ChatId: msg.ChatID, Text: msg.Text, ImageUrl: msg.ImageURL,
		NoLinkPreview: msg.NoLinkPreview, UnsubscribeButton: msg.UnsubscribeButton,
	}
	for _, button := range msg.Buttons {
		request.Buttons = append(request.Buttons, &v1.TelegramButton{Label: button.Label, Url: button.URL})
	}
	out, err := b.execute(ctx, &v1.TelegramRequest{Operation: &v1.TelegramRequest_Send{Send: request}})
	if err != nil {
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

func (b *Bot) AnswerCallbackQuery(ctx context.Context, callbackID string) error {
	_, err := b.execute(ctx, &v1.TelegramRequest{Operation: &v1.TelegramRequest_Acknowledge{
		Acknowledge: &v1.TelegramAcknowledgement{CallbackId: callbackID},
	}})
	return err
}
