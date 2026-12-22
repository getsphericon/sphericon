// Package smscallback sends an SMS provider's callback to the provider executor and validates what
// comes back before it becomes facts and the answer the provider gets.
package smscallback

import (
	"context"
	"maps"
	"net/http"
	"slices"
	"strings"
	"unicode/utf8"

	providerexec "github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/internal/domain/sending/inbound"
	"github.com/getsphericon/sphericon/internal/domain/sending/inbound/emailcallback"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/deliverynotice"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/inboundfacts"
)

// Provider is what the executor verifies a callback with: the provider, its account's credentials and
// settings, and the names of the headers that carry its signature.
type Provider struct {
	ID string
	// Version is the settings version of Credentials.
	Version               uint32
	Credentials, Settings map[string]string
	Headers               []string
}

// Handler reads the callbacks of SMS providers through the provider executor.
type Handler struct {
	executor providerexec.CallbackExecutor
}

// New builds the Handler over the executor that verifies a callback.
func New(executor providerexec.CallbackExecutor) *Handler { return &Handler{executor: executor} }

// Handle has the executor verify the request and reads its reply.
func (h *Handler) Handle(ctx context.Context, p Provider, in inbound.Request) (inboundfacts.Result, error) {
	req := &v1.VerifyCallbackRequest{
		ProviderId: p.ID, SettingsVersion: p.Version, Credentials: p.Credentials, Settings: p.Settings, Method: in.Method, Url: in.URL, Body: in.Body,
	}
	req.Headers = Headers(in.Header, p.Headers)
	reply, err := emailcallback.New(h.executor).Verify(ctx, req)
	if err != nil {
		return inboundfacts.Result{}, err
	}
	return Read(reply)
}

// Headers are the headers of a callback the adapter can read: the named ones and the media type,
// but only of those that carry a signature or a secret token, never a browser's or a proxy's credentials.
func Headers(from http.Header, names []string) []*v1.CallbackHeader {
	var headers []*v1.CallbackHeader
	for _, name := range append(slices.Clone(names), "Content-Type") {
		if !allowedHeader(name) {
			continue
		}
		if values := from.Values(name); len(values) != 0 {
			header := &v1.CallbackHeader{Name: name}
			for _, value := range values {
				header.Values = append(header.Values, []byte(value))
			}
			headers = append(headers, header)
		}
	}
	return headers
}

// SignedHeaders are every header of a callback that carries a signature, a secret token or the
// sender's authorization, and the media type: what an adapter that names no headers can read.
func SignedHeaders(from http.Header) []*v1.CallbackHeader {
	names := slices.DeleteFunc(slices.Sorted(maps.Keys(from)), func(name string) bool { return strings.EqualFold(name, "Content-Type") })
	return Headers(from, names)
}

// Read turns a verified reply into facts and the answer to the provider.
func Read(reply *v1.VerifyCallbackResponse) (inboundfacts.Result, error) {
	var result inboundfacts.Result
	var err error
	switch r := reply.GetResult().(type) {
	case nil:
	case *v1.VerifyCallbackResponse_Challenge:
		if reply.GetAcknowledgement() != nil {
			return inboundfacts.Result{}, inboundfacts.ErrUnreadable
		}
		answer, err := boundedAnswer(r.Challenge.GetBody(), r.Challenge.GetContentType(), "text/plain", "application/json", "application/octet-stream")
		if err != nil {
			return inboundfacts.Result{}, err
		}
		return inboundfacts.Result{Answer: &answer}, nil
	case *v1.VerifyCallbackResponse_Notices:
		result, err = notices(r.Notices.GetNotices())
	case *v1.VerifyCallbackResponse_SmsUpdates:
		result, err = messages(r.SmsUpdates.GetUpdates())
	default:
		return inboundfacts.Result{}, inboundfacts.ErrUnreadable
	}
	if err != nil {
		return inboundfacts.Result{}, err
	}
	// The acknowledgement is the provider's reply to facts it handed over; none answers nothing.
	if ack := reply.GetAcknowledgement(); ack != nil {
		if !utf8.Valid(ack.GetBody()) {
			return inboundfacts.Result{}, inboundfacts.ErrUnreadable
		}
		answer, err := boundedAnswer(ack.GetBody(), ack.GetContentType(), "text/plain", "text/xml", "application/json")
		if err != nil {
			return inboundfacts.Result{}, err
		}
		result.Answer = &answer
	}
	return result, nil
}

// maxAnswerBytes caps the body of what the app answers a provider's callback with.
const maxAnswerBytes = 4 << 10

// boundedAnswer is the answer of a body within maxAnswerBytes and of one of the allowed content types.
func boundedAnswer(body []byte, contentType string, allowedTypes ...string) (inboundfacts.Answer, error) {
	if len(body) > maxAnswerBytes || !slices.Contains(allowedTypes, contentType) {
		return inboundfacts.Answer{}, inboundfacts.ErrUnreadable
	}
	return inboundfacts.Answer{Body: body, ContentType: contentType}, nil
}

func notices(in []*v1.DeliveryNotice) (inboundfacts.Result, error) {
	if len(in) > inboundfacts.MaxFacts {
		return inboundfacts.Result{}, inboundfacts.ErrUnreadable
	}
	result := inboundfacts.Result{}
	for _, notice := range in {
		id, messageID := notice.GetEventId(), notice.GetMessageId()
		if !validID(id) || !validID(messageID) {
			return inboundfacts.Result{}, inboundfacts.ErrUnreadable
		}
		var kind inboundfacts.Kind
		switch notice.GetStatus() {
		case v1.DeliveryStatus_DELIVERY_STATUS_DELIVERED:
			kind = inboundfacts.Delivery
		case v1.DeliveryStatus_DELIVERY_STATUS_UNDELIVERED:
			kind = inboundfacts.Undelivered
		case v1.DeliveryStatus_DELIVERY_STATUS_UNSPECIFIED:
			return inboundfacts.Result{}, inboundfacts.ErrUnreadable
		default:
			return inboundfacts.Result{}, inboundfacts.ErrUnreadable
		}
		result.Notices = append(result.Notices, inboundfacts.DeliveryNotice{
			ID: id, MessageID: messageID, Kind: kind, Channel: inboundfacts.SMSChannel,
			Destination: notice.GetDestination(), ErrorCode: deliverynotice.SafeCode(notice.GetCode()), SMSRefusal: deliverynotice.Refusal(failureKindOf(notice.GetFailureKind())),
		})
	}
	return result, nil
}

func messages(in []*v1.SMSUpdate) (inboundfacts.Result, error) {
	if len(in) > inboundfacts.MaxFacts {
		return inboundfacts.Result{}, inboundfacts.ErrUnreadable
	}
	result := inboundfacts.Result{}
	for _, message := range in {
		if !validID(message.GetEventId()) || !validID(message.GetMessageId()) || len(message.GetDestination()) > 64 {
			return inboundfacts.Result{}, inboundfacts.ErrUnreadable
		}
		var builder inboundfacts.Builder
		if err := builder.Message(inboundfacts.InboundMessage{
			ID: message.GetEventId(), MessageID: message.GetMessageId(), Channel: inboundfacts.SMSChannel,
			Destination: message.GetDestination(), Country: message.GetCountry(), Text: message.GetText(),
		}); err != nil {
			return inboundfacts.Result{}, err
		}
		result.InboundMessages = append(result.InboundMessages, builder.Result().InboundMessages...)
	}
	return result, nil
}

func validID(id string) bool {
	return id != "" && len(id) <= 128 && !strings.ContainsFunc(id, func(r rune) bool { return r <= ' ' || r >= 127 })
}

// Only signature headers, a secret token and the media type cross the executor boundary.
func allowedHeader(name string) bool {
	name = strings.ToLower(name)
	return name == "authorization" || name == "content-type" ||
		(strings.HasPrefix(name, "x-") && (strings.Contains(name, "signature") || strings.HasSuffix(name, "-nonce") || strings.HasSuffix(name, "-secret-token")))
}

// failureKindOf maps the provider's failure kind to the one the Delivery notice policy reads.
func failureKindOf(kind v1.FailureKind) deliverynotice.FailureKind {
	switch kind {
	case v1.FailureKind_FAILURE_KIND_DEAD_NUMBER:
		return deliverynotice.FailureDeadNumber
	case v1.FailureKind_FAILURE_KIND_CONTENT:
		return deliverynotice.FailureContent
	default:
		return deliverynotice.FailureOther
	}
}
