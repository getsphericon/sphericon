// Package smscallback sends an SMS provider's callback to the provider executor and validates what
// comes back before it becomes facts and the answer the provider gets.
package smscallback

import (
	"context"
	"slices"
	"strings"
	"unicode/utf8"

	providerexec "github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/internal/domain/sending/inbound"
	"github.com/getsphericon/sphericon/internal/domain/sending/inbound/emailcallback"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
)

// Provider is what the executor verifies a callback with: the provider, its account's credentials and
// settings, and the names of the headers that carry its signature.
type Provider struct {
	ID                    string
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
func (h *Handler) Handle(ctx context.Context, p Provider, in inbound.Request) (inbound.Result, error) {
	req := &v1.VerifyCallbackRequest{
		ProviderId: p.ID, Credentials: p.Credentials, Settings: p.Settings, Method: in.Method, Url: in.URL, Body: in.Body,
	}
	// Forward the headers the adapter can read and keep browser and proxy credentials local.
	for _, name := range append(slices.Clone(p.Headers), "Content-Type") {
		if !allowedHeader(name) {
			continue
		}
		if values := in.Header.Values(name); len(values) != 0 {
			header := &v1.CallbackHeader{Name: name}
			for _, value := range values {
				header.Values = append(header.Values, []byte(value))
			}
			req.Headers = append(req.Headers, header)
		}
	}
	reply, err := emailcallback.New(h.executor).Verify(ctx, req)
	if err != nil {
		return inbound.Result{}, err
	}
	return Read(reply)
}

// Read turns a verified reply into facts and the answer to the provider.
func Read(reply *v1.VerifyCallbackResponse) (inbound.Result, error) {
	var result inbound.Result
	var err error
	switch r := reply.GetResult().(type) {
	case nil:
	case *v1.VerifyCallbackResponse_Challenge:
		if reply.GetAcknowledgement() != nil {
			return inbound.Result{}, inbound.ErrUnreadable
		}
		answer, err := boundedAnswer(r.Challenge.GetBody(), r.Challenge.GetContentType(), "text/plain", "application/json", "application/octet-stream")
		if err != nil {
			return inbound.Result{}, err
		}
		return inbound.Result{Answer: &answer}, nil
	case *v1.VerifyCallbackResponse_Notices:
		result, err = notices(r.Notices.GetNotices())
	case *v1.VerifyCallbackResponse_SmsUpdates:
		result, err = messages(r.SmsUpdates.GetUpdates())
	default:
		return inbound.Result{}, inbound.ErrUnreadable
	}
	if err != nil {
		return inbound.Result{}, err
	}
	// The acknowledgement is the provider's reply to facts it handed over; none answers nothing.
	if ack := reply.GetAcknowledgement(); ack != nil {
		if !utf8.Valid(ack.GetBody()) {
			return inbound.Result{}, inbound.ErrUnreadable
		}
		answer, err := boundedAnswer(ack.GetBody(), ack.GetContentType(), "text/plain", "text/xml", "application/json")
		if err != nil {
			return inbound.Result{}, err
		}
		result.Answer = &answer
	}
	return result, nil
}

// maxAnswerBytes caps the body of what the app answers a provider's callback with.
const maxAnswerBytes = 4 << 10

// boundedAnswer is the answer of a body within maxAnswerBytes and of one of the allowed content types.
func boundedAnswer(body []byte, contentType string, allowedTypes ...string) (inbound.Answer, error) {
	if len(body) > maxAnswerBytes || !slices.Contains(allowedTypes, contentType) {
		return inbound.Answer{}, inbound.ErrUnreadable
	}
	return inbound.Answer{Body: body, ContentType: contentType}, nil
}

func notices(in []*v1.DeliveryNotice) (inbound.Result, error) {
	if len(in) > inbound.MaxFacts {
		return inbound.Result{}, inbound.ErrUnreadable
	}
	result := inbound.Result{}
	for _, notice := range in {
		id, messageID := notice.GetEventId(), notice.GetMessageId()
		if !validID(id) || !validID(messageID) {
			return inbound.Result{}, inbound.ErrUnreadable
		}
		var kind inbound.Kind
		switch notice.GetStatus() {
		case v1.DeliveryStatus_DELIVERY_STATUS_DELIVERED:
			kind = inbound.Delivery
		case v1.DeliveryStatus_DELIVERY_STATUS_UNDELIVERED:
			kind = inbound.Undelivered
		case v1.DeliveryStatus_DELIVERY_STATUS_UNSPECIFIED:
			return inbound.Result{}, inbound.ErrUnreadable
		default:
			return inbound.Result{}, inbound.ErrUnreadable
		}
		result.Notices = append(result.Notices, inbound.DeliveryNotice{
			ID: id, MessageID: messageID, Kind: kind, Channel: inbound.SMSChannel,
			Destination: notice.GetDestination(), ErrorCode: safeCode(notice.GetCode()), SMSRefusal: refusal(notice.GetFailureKind()),
		})
	}
	return result, nil
}

func messages(in []*v1.SMSUpdate) (inbound.Result, error) {
	if len(in) > inbound.MaxFacts {
		return inbound.Result{}, inbound.ErrUnreadable
	}
	result := inbound.Result{}
	for _, message := range in {
		if !validID(message.GetEventId()) || !validID(message.GetMessageId()) || len(message.GetDestination()) > 64 {
			return inbound.Result{}, inbound.ErrUnreadable
		}
		var builder inbound.Builder
		if err := builder.Message(inbound.InboundMessage{
			ID: message.GetEventId(), MessageID: message.GetMessageId(), Channel: inbound.SMSChannel,
			Destination: message.GetDestination(), Country: message.GetCountry(), Text: message.GetText(),
		}); err != nil {
			return inbound.Result{}, err
		}
		result.InboundMessages = append(result.InboundMessages, builder.Result().InboundMessages...)
	}
	return result, nil
}

func validID(id string) bool {
	return id != "" && len(id) <= 128 && !strings.ContainsFunc(id, func(r rune) bool { return r <= ' ' || r >= 127 })
}

// Only signature headers and the media type cross the executor boundary.
func allowedHeader(name string) bool {
	name = strings.ToLower(name)
	return name == "authorization" || name == "content-type" ||
		(strings.HasPrefix(name, "x-") && (strings.Contains(name, "signature") || strings.HasSuffix(name, "-nonce")))
}

func safeCode(code string) string {
	if len(code) <= 32 && !strings.ContainsFunc(code, func(r rune) bool { return r < '0' || r > '9' }) {
		return code
	}
	return ""
}

func refusal(kind v1.FailureKind) messaging.SMSRefusal {
	switch kind {
	case v1.FailureKind_FAILURE_KIND_DEAD_NUMBER:
		return messaging.SMSRefusalDeadNumber
	case v1.FailureKind_FAILURE_KIND_CONTENT:
		return messaging.SMSRefusalContent
	default:
		return ""
	}
}
