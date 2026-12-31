// Package handler passes an Inbound adapter's callback to its Provider's adapter and reads what
// comes back (ADR 0254, ADR 0319). One path serves every Provider: the request goes to the
// adapter's VerifyCallback with the Integration's settings, and the three facts of ADR 0254 are
// read from the reply by the Channel of the Integration. The app names no Provider and no adapter.
package handler

import (
	"context"
	"maps"
	"net/http"
	"strings"

	providerexec "github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/internal/domain/sending/inbound"
	"github.com/getsphericon/sphericon/internal/domain/sending/inbound/emailcallback"
	"github.com/getsphericon/sphericon/internal/domain/sending/inbound/smscallback"
	"github.com/getsphericon/sphericon/internal/domain/sending/inbound/whatsappcallback"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/inboundfacts"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// settingAdapter is the setting that names the adapter a callback is read with, in the request
// the Provider's adapter verifies.
const settingAdapter = "adapter"

// Handler reads the callbacks of every Provider through the provider executor.
type Handler struct {
	executor providerexec.CallbackExecutor
}

// New builds the Handler over the executor that verifies a callback; nil verifies nothing, and
// every callback is unavailable.
func New(executor providerexec.CallbackExecutor) *Handler { return &Handler{executor: executor} }

// Source is who a callback is read for: the Provider whose adapter verifies it, the Channel of the
// Integration it came to and the Integration's settings of the adapter.
type Source struct {
	ProviderID string
	// Version is the settings version the Provider's manifest writes.
	Version uint32
	// Headers are the request headers the Provider's manifest declares.
	Headers  []string
	Channel  channels.Channel
	Settings inbound.Settings
}

// Handle has the Provider's adapter verify the request and reads its reply into facts. Nothing is
// read from a body before it is verified. A refusal is one of the four errors of inboundfacts; any
// other error is our own failure.
func (h *Handler) Handle(ctx context.Context, in inbound.Request, from Source) (inboundfacts.Result, error) {
	if len(in.Body) > inboundfacts.MaxBodyBytes {
		return inboundfacts.Result{}, inboundfacts.ErrMalformed
	}
	reply, err := inbound.NewVerifier(h.executor).Verify(ctx, request(in, from))
	if err != nil {
		return inboundfacts.Result{}, err
	}
	result, err := read(reply, from.Channel)
	result.SignedNonce = reply.GetSignedNonce()
	return result, err
}

// read turns a verified reply into the facts of the Channel.
func read(reply *v1.VerifyCallbackResponse, channel channels.Channel) (inboundfacts.Result, error) {
	switch channel {
	case channels.Email:
		// A confirmation the adapter asks for is the caller's action to perform.
		if confirm, ok := reply.GetResult().(*v1.VerifyCallbackResponse_ConfirmationUrl); ok && reply.GetAcknowledgement() == nil {
			return inboundfacts.Result{Action: &inboundfacts.Action{Kind: inboundfacts.ActionConfirm, URL: confirm.ConfirmationUrl}}, nil
		}
		// A Provider may check the address with a request that reports nothing, before it saves the webhook.
		if challenge := reply.GetChallenge(); challenge != nil && reply.GetAcknowledgement() == nil {
			answer, err := inbound.AnswerOf(challenge)
			if err != nil {
				return inboundfacts.Result{}, err
			}
			return inboundfacts.Result{Answer: &answer}, nil
		}
		return emailcallback.Notices(reply)
	case channels.Telegram:
		return telegramUpdates(reply)
	case channels.SMS:
		return smscallback.Read(reply)
	case channels.WhatsApp:
		return whatsappcallback.Read(reply)
	}
	return inboundfacts.Result{}, inboundfacts.ErrUnreadable
}

// request is the call to the adapter: the settings the adapter's fields name, its secrets as
// credentials, with the other fields beside them (a retiring value under its name with "previous" before it, capitalized), the full
// URL the callback was posted to and the headers the adapter declares.
func request(in inbound.Request, from Source) *v1.VerifyCallbackRequest {
	credentials := make(map[string]string, 2*len(from.Settings.Secrets))
	req := &v1.VerifyCallbackRequest{
		Account: &v1.Account{ProviderId: from.ProviderID, SettingsVersion: from.Version, Access: providerexec.ByCredentials(credentials)},
		Method:  in.Method, Url: in.URL, Body: in.Body,
		Settings: map[string]string{settingAdapter: string(from.Settings.Adapter)},
	}
	if req.GetMethod() == "" {
		req.Method = http.MethodPost
	}
	maps.Copy(req.GetSettings(), from.Settings.Values)
	// A Provider's adapter reads its non-secret fields beside the secrets too (the user of a
	// basic-auth adapter is a credential to it), so the credentials carry every field.
	maps.Copy(credentials, from.Settings.Values)
	for name, secret := range from.Settings.Secrets {
		credentials[name] = secret.Current
		if secret.Rotating() {
			credentials["previous"+strings.ToUpper(name[:1])+name[1:]] = secret.Retiring
		}
	}
	req.Headers = inbound.Headers(in.Header, from.Headers)
	return req
}
