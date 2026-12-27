// Package whatsappcallback sends a WhatsApp number's callback to the provider executor and reads
// the statuses and the messages it carries into facts. What they mean is the Callback
// interpretation's.
package whatsappcallback

import (
	"context"
	"log/slog"
	"slices"
	"strings"

	providerexec "github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/internal/domain/sending/inbound"
	"github.com/getsphericon/sphericon/internal/domain/sending/inbound/smscallback"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/deliverynotice"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/inboundfacts"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
)

// Handler reads the callbacks of WhatsApp numbers through the provider executor.
type Handler struct {
	executor providerexec.CallbackExecutor
}

// New builds the Handler over the executor that verifies a callback.
func New(executor providerexec.CallbackExecutor) *Handler { return &Handler{executor: executor} }

// Handle has the executor verify the request and reads its reply. An item about another number than
// the sender's is dropped: the app's callback address can be pasted as one number's, which then gets
// the others' too.
func (h *Handler) Handle(ctx context.Context, p smscallback.Provider, in inbound.Request) (inboundfacts.Result, error) {
	req := &v1.VerifyCallbackRequest{
		ProviderId: p.ID, SettingsVersion: p.Version, Credentials: p.Credentials, Settings: p.Settings, Method: in.Method, Url: in.URL, Body: in.Body,
		Use: v1.Capability_CAPABILITY_WHATSAPP_SEND,
	}
	req.Headers = inbound.Headers(in.Header, p.Headers)
	reply, err := inbound.NewVerifier(h.executor).Verify(ctx, req)
	if err != nil {
		return inboundfacts.Result{}, err
	}
	if events := reply.GetWhatsapp(); events != nil && p.Address != "" {
		other := func(number string) bool {
			if number == "" || number == p.Address {
				return false
			}
			slog.WarnContext(ctx, "ingest: an item about another WhatsApp number than the Integration's is dropped", "number", number)
			return true
		}
		events.Notices = slices.DeleteFunc(events.GetNotices(), func(n *v1.DeliveryNotice) bool { return other(n.GetWhatsapp().GetBusinessPhoneNumberId()) })
		events.Updates = slices.DeleteFunc(events.GetUpdates(), func(u *v1.WhatsAppUpdate) bool { return other(u.GetBusinessPhoneNumberId()) })
	}
	result, err := Read(reply)
	result.SignedNonce = reply.GetSignedNonce()
	return result, err
}

// Read turns a verified reply into facts and the answer to the Provider.
func Read(reply *v1.VerifyCallbackResponse) (inboundfacts.Result, error) {
	var result inboundfacts.Result
	switch r := reply.GetResult().(type) {
	case nil:
	case *v1.VerifyCallbackResponse_Challenge:
		answer, err := inbound.AnswerOf(r.Challenge)
		if err != nil {
			return inboundfacts.Result{}, err
		}
		return inboundfacts.Result{Answer: &answer}, nil
	case *v1.VerifyCallbackResponse_Whatsapp:
		if len(r.Whatsapp.GetNotices())+len(r.Whatsapp.GetUpdates()) > inboundfacts.MaxFacts {
			return inboundfacts.Result{}, inboundfacts.ErrUnreadable
		}
		var err error
		if result.Notices, err = notices(r.Whatsapp.GetNotices()); err != nil {
			return inboundfacts.Result{}, err
		}
		if result.InboundMessages, err = messages(r.Whatsapp.GetUpdates()); err != nil {
			return inboundfacts.Result{}, err
		}
	default:
		return inboundfacts.Result{}, inboundfacts.ErrUnreadable
	}
	result.Incomplete = reply.GetIncomplete()
	return result, nil
}

func notices(in []*v1.DeliveryNotice) ([]inboundfacts.DeliveryNotice, error) {
	var out []inboundfacts.DeliveryNotice
	for _, notice := range in {
		id, messageID := notice.GetEventId(), notice.GetMessageId()
		if !validID(id) || !validID(messageID) || len(notice.GetDestination()) > maxNumber {
			return nil, inboundfacts.ErrUnreadable
		}
		var kind inboundfacts.Kind
		switch notice.GetStatus() {
		case v1.DeliveryStatus_DELIVERY_STATUS_DELIVERED:
			kind = inboundfacts.Delivery
		case v1.DeliveryStatus_DELIVERY_STATUS_READ:
			kind = inboundfacts.Read
		case v1.DeliveryStatus_DELIVERY_STATUS_UNDELIVERED:
			kind = inboundfacts.Undelivered
		default:
			return nil, inboundfacts.ErrUnreadable
		}
		out = append(out, inboundfacts.DeliveryNotice{
			ID: id, MessageID: messageID, Kind: kind, Channel: inboundfacts.WhatsAppChannel,
			Destination: notice.GetDestination(), ErrorCode: deliverynotice.SafeCode(notice.GetCode()),
			WhatsAppRefusal: refusalOf(notice),
		})
	}
	return out, nil
}

// refusalOf reads whom an undelivered notice concerns, from the diagnostic the adapter gives it.
func refusalOf(notice *v1.DeliveryNotice) string {
	if notice.GetStatus() != v1.DeliveryStatus_DELIVERY_STATUS_UNDELIVERED {
		return ""
	}
	// The code is not kept in the refusal: the notice carries it beside.
	return string(messaging.WhatsAppStatusRefusal(notice.GetWhatsapp().GetDiagnostic(), notice.GetFailureKind(), 0))
}

// messages reads the updates that are what a person sent. A change of the marketing preference and
// a change of identifiers are not read.
func messages(in []*v1.WhatsAppUpdate) ([]inboundfacts.InboundMessage, error) {
	var builder inboundfacts.Builder
	for _, update := range in {
		message := inboundfacts.InboundMessage{
			ID: update.GetEventId(), MessageID: update.GetEventId(), Channel: inboundfacts.WhatsAppChannel,
			Destination: update.GetPhone(),
		}
		if at := update.GetOccurredAt(); at != nil {
			message.OccurredAt = at.AsTime()
		}
		switch kind := update.GetKind().(type) {
		case *v1.WhatsAppUpdate_Text:
			message.Text = kind.Text
		case *v1.WhatsAppUpdate_Button:
			message.Text, message.Payload = kind.Button.GetText(), kind.Button.GetPayload()
		default:
			continue
		}
		// WhatsApp can withhold the number (ADR 0155): there is nobody the app knows to read it for.
		if message.Destination == "" {
			continue
		}
		if !validID(message.ID) || len(message.Destination) > maxNumber {
			return nil, inboundfacts.ErrUnreadable
		}
		if err := builder.Message(message); err != nil {
			return nil, err
		}
	}
	return builder.Result().InboundMessages, nil
}

const (
	// maxNumber is the longest phone number read.
	maxNumber = 64
	// maxID is the longest id read: Meta's message ids are base64 of a few dozen bytes.
	maxID = 256
)

func validID(id string) bool {
	return id != "" && len(id) <= maxID && !strings.ContainsFunc(id, func(r rune) bool { return r <= ' ' || r >= 127 })
}
