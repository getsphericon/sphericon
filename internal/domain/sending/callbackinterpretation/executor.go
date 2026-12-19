package callbackinterpretation

import (
	"context"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/deliverynotice"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/inboundfacts"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/vocabulary/inboundadapter"
)

func (m *Module) receiveDeliveryCallback(ctx context.Context, row *ent.Integration, in Callback, receivedAt time.Time) (Answer, error) {
	// The secret hook key has already established the Workspace and the Sending integration.
	var adapter inboundadapter.Adapter
	if row.InboundAdapter != nil {
		adapter = *row.InboundAdapter
	}
	s := events.Ingest(m.client.Scoped(row.WorkspaceID))
	setup, err := m.integ.SMSCallbackVerification(ctx, s, row)
	if err != nil {
		return Answer{}, m.refused(ctx, row, adapter, err)
	}
	if setup.Credentials == nil {
		return Answer{}, ErrNoHook
	}
	if m.callbacks == nil {
		return Answer{}, m.refused(ctx, row, adapter, inboundfacts.ErrUnavailable)
	}
	req := &integrationv1.VerifyCallbackRequest{
		ProviderId: string(setup.Provider), Credentials: setup.Credentials, Settings: setup.Settings, Method: in.Method,
		Url: in.URL, Body: in.Body,
	}
	// Forward the headers the adapter can read and keep browser and proxy credentials local.
	for _, name := range append(slices.Clone(setup.Headers), "Content-Type") {
		if !allowedCallbackHeader(name) {
			continue
		}
		if values := in.Header.Values(name); len(values) != 0 {
			header := &integrationv1.CallbackHeader{Name: name}
			for _, value := range values {
				header.Values = append(header.Values, []byte(value))
			}
			req.Headers = append(req.Headers, header)
		}
	}
	reply, err := m.callbacks.VerifyCallback(ctx, req)
	if err != nil {
		return Answer{}, m.refused(ctx, row, adapter, inboundfacts.ErrUnavailable)
	}
	answer, result, err := deliveryCallbackResult(reply)
	if err != nil {
		return Answer{}, m.refused(ctx, row, adapter, err)
	}
	return answer, m.interpret(ctx, s, row, adapter, result, receivedAt, 0)
}

func deliveryCallbackResult(reply *integrationv1.VerifyCallbackResponse) (Answer, inboundfacts.Result, error) {
	if err := callbackOutcome(reply.GetOutcome()); err != nil {
		return Answer{}, inboundfacts.Result{}, err
	}
	var result inboundfacts.Result
	var err error
	switch r := reply.GetResult().(type) {
	case nil:
	case *integrationv1.VerifyCallbackResponse_Challenge:
		if reply.GetAcknowledgement() != nil {
			return Answer{}, inboundfacts.Result{}, inboundfacts.ErrUnreadable
		}
		return challengeAnswer(r.Challenge)
	case *integrationv1.VerifyCallbackResponse_Notices:
		result, err = smsNotices(r.Notices.GetNotices())
	case *integrationv1.VerifyCallbackResponse_SmsUpdates:
		result, err = smsMessages(r.SmsUpdates.GetUpdates())
	default:
		return Answer{}, inboundfacts.Result{}, inboundfacts.ErrUnreadable
	}
	if err != nil {
		return Answer{}, inboundfacts.Result{}, err
	}
	answer, err := acknowledgementAnswer(reply.GetAcknowledgement())
	if err != nil {
		return Answer{}, inboundfacts.Result{}, err
	}
	return answer, result, nil
}

func callbackOutcome(outcome integrationv1.CallbackOutcome) error {
	switch outcome {
	case integrationv1.CallbackOutcome_CALLBACK_OUTCOME_UNAUTHENTIC:
		return inboundfacts.ErrUnauthentic
	case integrationv1.CallbackOutcome_CALLBACK_OUTCOME_MALFORMED:
		return inboundfacts.ErrMalformed
	case integrationv1.CallbackOutcome_CALLBACK_OUTCOME_UNSPECIFIED, integrationv1.CallbackOutcome_CALLBACK_OUTCOME_UNSUPPORTED:
		return inboundfacts.ErrUnavailable
	case integrationv1.CallbackOutcome_CALLBACK_OUTCOME_VERIFIED:
		return nil
	default:
		return inboundfacts.ErrUnreadable
	}
}

// maxAnswerBytes caps the body of what the app answers a provider's callback with.
const maxAnswerBytes = 4 << 10

func challengeAnswer(challenge *integrationv1.CallbackChallenge) (Answer, inboundfacts.Result, error) {
	answer, err := boundedAnswer(challenge.GetBody(), challenge.GetContentType(), "text/plain", "application/json", "application/octet-stream")
	return answer, inboundfacts.Result{}, err
}

// boundedAnswer is the Answer of a body within maxAnswerBytes and of one of the allowed content types.
func boundedAnswer(body []byte, contentType string, allowedTypes ...string) (Answer, error) {
	if len(body) > maxAnswerBytes || !slices.Contains(allowedTypes, contentType) {
		return Answer{}, inboundfacts.ErrUnreadable
	}
	return Answer{Body: body, ContentType: contentType}, nil
}

func smsNotices(notices []*integrationv1.DeliveryNotice) (inboundfacts.Result, error) {
	if len(notices) > inboundfacts.MaxFacts {
		return inboundfacts.Result{}, inboundfacts.ErrUnreadable
	}
	result := inboundfacts.Result{}
	for _, notice := range notices {
		id, messageID := notice.GetEventId(), notice.GetMessageId()
		if !validCallbackID(id) || !validCallbackID(messageID) {
			return inboundfacts.Result{}, inboundfacts.ErrUnreadable
		}
		var kind inboundfacts.Kind
		switch notice.GetStatus() {
		case integrationv1.DeliveryStatus_DELIVERY_STATUS_DELIVERED:
			kind = inboundfacts.Delivery
		case integrationv1.DeliveryStatus_DELIVERY_STATUS_UNDELIVERED:
			kind = inboundfacts.Undelivered
		case integrationv1.DeliveryStatus_DELIVERY_STATUS_UNSPECIFIED:
			return inboundfacts.Result{}, inboundfacts.ErrUnreadable
		default:
			return inboundfacts.Result{}, inboundfacts.ErrUnreadable
		}
		result.Notices = append(result.Notices, inboundfacts.DeliveryNotice{
			ID: id, MessageID: messageID, Kind: kind, Channel: inboundfacts.SMSChannel,
			Destination: notice.GetDestination(), ErrorCode: deliverynotice.SafeCode(notice.GetCode()), SMSRefusal: deliverynotice.Refusal(notice.GetFailureKind()),
		})
	}
	return result, nil
}

func smsMessages(messages []*integrationv1.SMSUpdate) (inboundfacts.Result, error) {
	if len(messages) > inboundfacts.MaxFacts {
		return inboundfacts.Result{}, inboundfacts.ErrUnreadable
	}
	result := inboundfacts.Result{}
	for _, message := range messages {
		if !validCallbackID(message.GetEventId()) || !validCallbackID(message.GetMessageId()) || len(message.GetDestination()) > 64 {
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

// acknowledgementAnswer is the provider's reply to facts it handed over; none answers nothing.
func acknowledgementAnswer(acknowledgement *integrationv1.CallbackChallenge) (Answer, error) {
	if acknowledgement == nil {
		return Answer{}, nil
	}
	if !utf8.Valid(acknowledgement.GetBody()) {
		return Answer{}, inboundfacts.ErrUnreadable
	}
	return boundedAnswer(acknowledgement.GetBody(), acknowledgement.GetContentType(), "text/plain", "text/xml", "application/json")
}

func validCallbackID(id string) bool {
	return id != "" && len(id) <= 128 && !strings.ContainsFunc(id, func(r rune) bool { return r <= ' ' || r >= 127 })
}

// Only signature headers and the media type cross the executor boundary.
func allowedCallbackHeader(name string) bool {
	name = strings.ToLower(name)
	return name == "authorization" || name == "content-type" ||
		(strings.HasPrefix(name, "x-") && (strings.Contains(name, "signature") || strings.HasSuffix(name, "-nonce")))
}
