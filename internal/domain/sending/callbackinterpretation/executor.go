package callbackinterpretation

import (
	"context"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/inbound"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/vocabulary/inboundadapter"
)

func (m *Module) receiveDeliveryCallback(ctx context.Context, row *ent.Integration, in Callback, receivedAt time.Time) (Answer, error) {
	// The secret hook key has already established the Workspace and the Sending integration.
	var adapter inboundadapter.Adapter
	if row.InboundAdapter != nil {
		adapter = *row.InboundAdapter
	}
	s := events.Ingest(m.client.Scoped(row.WorkspaceID))
	setup, err := m.integ.SMSCallbackSetup(ctx, s, row)
	if err != nil {
		return Answer{}, m.refused(ctx, row, adapter, err)
	}
	if setup.Credentials == nil {
		return Answer{}, ErrNoHook
	}
	if m.callbacks == nil {
		return Answer{}, m.refused(ctx, row, adapter, inbound.ErrUnavailable)
	}
	req := &integrationv1.VerifyCallbackRequest{
		ProviderId: setup.Provider, Credentials: setup.Credentials, Settings: setup.Settings, Method: in.Method,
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
		return Answer{}, m.refused(ctx, row, adapter, inbound.ErrUnavailable)
	}
	answer, result, err := deliveryCallbackResult(reply)
	if err != nil {
		return Answer{}, m.refused(ctx, row, adapter, err)
	}
	return answer, m.interpret(ctx, s, row, adapter, result, receivedAt, 0)
}

func deliveryCallbackResult(reply *integrationv1.VerifyCallbackResponse) (Answer, inbound.Result, error) {
	switch reply.GetOutcome() {
	case integrationv1.CallbackOutcome_CALLBACK_OUTCOME_UNAUTHENTIC:
		return Answer{}, inbound.Result{}, inbound.ErrUnauthentic
	case integrationv1.CallbackOutcome_CALLBACK_OUTCOME_MALFORMED:
		return Answer{}, inbound.Result{}, inbound.ErrMalformed
	case integrationv1.CallbackOutcome_CALLBACK_OUTCOME_UNSPECIFIED, integrationv1.CallbackOutcome_CALLBACK_OUTCOME_UNSUPPORTED:
		return Answer{}, inbound.Result{}, inbound.ErrUnavailable
	case integrationv1.CallbackOutcome_CALLBACK_OUTCOME_VERIFIED:
	default:
		return Answer{}, inbound.Result{}, inbound.ErrUnreadable
	}
	var notices []*integrationv1.DeliveryNotice
	var messages []*integrationv1.SMSUpdate
	switch result := reply.GetResult().(type) {
	case nil:
	case *integrationv1.VerifyCallbackResponse_Challenge:
		const maxChallengeBytes = 4 << 10
		allowedTypes := []string{"text/plain", "application/json", "application/octet-stream"}
		challenge := result.Challenge
		if reply.GetAcknowledgement() != nil || len(challenge.GetBody()) > maxChallengeBytes || !slices.Contains(allowedTypes, challenge.GetContentType()) {
			return Answer{}, inbound.Result{}, inbound.ErrUnreadable
		}
		return Answer{Body: challenge.GetBody(), ContentType: challenge.GetContentType()}, inbound.Result{}, nil
	case *integrationv1.VerifyCallbackResponse_Notices:
		notices = result.Notices.GetNotices()
	case *integrationv1.VerifyCallbackResponse_SmsUpdates:
		messages = result.SmsUpdates.GetUpdates()
	default:
		return Answer{}, inbound.Result{}, inbound.ErrUnreadable
	}
	if len(notices)+len(messages) > inbound.MaxFacts {
		return Answer{}, inbound.Result{}, inbound.ErrUnreadable
	}
	result := inbound.Result{}
	for _, notice := range notices {
		id, messageID := notice.GetEventId(), notice.GetMessageId()
		if !validCallbackID(id) || !validCallbackID(messageID) {
			return Answer{}, inbound.Result{}, inbound.ErrUnreadable
		}
		var kind inbound.Kind
		switch notice.GetStatus() {
		case integrationv1.DeliveryStatus_DELIVERY_STATUS_DELIVERED:
			kind = inbound.Delivery
		case integrationv1.DeliveryStatus_DELIVERY_STATUS_UNDELIVERED:
			kind = inbound.Undelivered
		case integrationv1.DeliveryStatus_DELIVERY_STATUS_UNSPECIFIED:
			return Answer{}, inbound.Result{}, inbound.ErrUnreadable
		default:
			return Answer{}, inbound.Result{}, inbound.ErrUnreadable
		}
		result.Notices = append(result.Notices, inbound.DeliveryNotice{
			ID: id, MessageID: messageID, Kind: kind, Channel: inbound.SMSChannel,
			Destination: notice.GetDestination(), ErrorCode: safeDeliveryCode(notice.GetCode()), SMSRefusal: reportRefusal(notice.GetFailureKind()),
		})
	}
	for _, message := range messages {
		if !validCallbackID(message.GetEventId()) || !validCallbackID(message.GetMessageId()) || len(message.GetDestination()) > 64 {
			return Answer{}, inbound.Result{}, inbound.ErrUnreadable
		}
		var builder inbound.Builder
		if err := builder.Message(inbound.InboundMessage{
			ID: message.GetEventId(), MessageID: message.GetMessageId(), Channel: inbound.SMSChannel,
			Destination: message.GetDestination(), Country: message.GetCountry(), Text: message.GetText(),
		}); err != nil {
			return Answer{}, inbound.Result{}, err
		}
		result.InboundMessages = append(result.InboundMessages, builder.Result().InboundMessages...)
	}
	var answer Answer
	if acknowledgement := reply.GetAcknowledgement(); acknowledgement != nil {
		if len(acknowledgement.GetBody()) > 4<<10 || !utf8.Valid(acknowledgement.GetBody()) ||
			!slices.Contains([]string{"text/plain", "text/xml", "application/json"}, acknowledgement.GetContentType()) {
			return Answer{}, inbound.Result{}, inbound.ErrUnreadable
		}
		answer = Answer{Body: acknowledgement.GetBody(), ContentType: acknowledgement.GetContentType()}
	}
	return answer, result, nil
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

func safeDeliveryCode(code string) string {
	if len(code) <= 32 && !strings.ContainsFunc(code, func(r rune) bool { return r < '0' || r > '9' }) {
		return code
	}
	return ""
}

func reportRefusal(kind integrationv1.FailureKind) messaging.SMSRefusal {
	switch kind {
	case integrationv1.FailureKind_FAILURE_KIND_DEAD_NUMBER:
		return messaging.SMSRefusalDeadNumber
	case integrationv1.FailureKind_FAILURE_KIND_CONTENT:
		return messaging.SMSRefusalContent
	default:
		return ""
	}
}
