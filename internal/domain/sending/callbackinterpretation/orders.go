package callbackinterpretation

import (
	"context"
	"net/http"
	"strconv"
	"time"

	providerexec "github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventrecording"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/inboundfacts"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
)

// OrderHooks receives verified Business events for Connections.
type OrderHooks struct {
	client      *ent.Unscoped
	bus         *events.Bus
	connections *connections.Module
	recording   *eventrecording.Module
	callbacks   providerexec.CallbackExecutor
	now         func() time.Time
}

func NewOrderHooks(client *ent.Unscoped, bus *events.Bus, accounts *connections.Module, recording *eventrecording.Module, callbacks providerexec.CallbackExecutor, now func() time.Time) *OrderHooks {
	return &OrderHooks{client: client, bus: bus, connections: accounts, recording: recording, callbacks: callbacks, now: now}
}

// ReceiveDirect verifies a callback bound to an app-issued address and its saved settings.
func (m *OrderHooks) ReceiveDirect(ctx context.Context, rawID string, in Callback) (Answer, error) {
	id, err := strconv.ParseInt(rawID, 10, 64)
	if err != nil || id < 1 || in.Key == "" {
		return Answer{}, ErrNoHook
	}
	row, err := m.client.Connection.Query().Where(connection.ID(id),
		connection.DiscardedAtIsNil(), connection.HasWorkspaceWith(workspaces.Live())).Only(ctx)
	if ent.IsNotFound(err) {
		return Answer{}, ErrNoHook
	}
	if err != nil {
		return Answer{}, err
	}
	address := in.URL
	if row.ReceptionKey != in.Key {
		address, err = m.connections.TopicCallbackAddress(ctx, m.client.Scoped(row.WorkspaceID), row, in.Key)
		if err != nil {
			return Answer{}, inboundfacts.ErrUnavailable
		}
		if address == "" {
			return Answer{}, ErrNoHook
		}
	}
	verification, err := m.connections.ReceptionVerification(ctx, row)
	if err != nil || m.callbacks == nil {
		return Answer{}, inboundfacts.ErrUnavailable
	}
	oauth, err := m.connections.TopicOAuthCallback(ctx, row, address)
	if err != nil {
		return Answer{}, inboundfacts.ErrUnavailable
	}
	req := &v1.VerifyCallbackRequest{
		ProviderId: string(row.ProviderID), SettingsVersion: narrow.Uint32(int64(row.SettingsVersion)), Method: in.Method, Url: in.URL, Body: in.Body,
		Oauth: oauth, Settings: verification.Settings, Headers: callbackHeaders(in.Header, verification.Headers),
	}
	return m.verifyBusinessEvents(ctx, row, req, in.Key)
}

func callbackHeaders(original http.Header, names []string) []*v1.CallbackHeader {
	result := make([]*v1.CallbackHeader, 0, len(names))
	for _, name := range names {
		header := &v1.CallbackHeader{Name: name}
		for _, value := range original.Values(name) {
			header.Values = append(header.Values, []byte(value))
		}
		result = append(result, header)
	}
	return result
}

func (m *OrderHooks) verifyBusinessEvents(ctx context.Context, row *ent.Connection, req *v1.VerifyCallbackRequest, receivingKey string) (Answer, error) {
	// The app's account binding grants authority for typed Orders.
	allowOrder := connections.StableAccountID(row) != ""
	reply, err := m.callbacks.VerifyCallback(ctx, req)
	if err != nil {
		return Answer{}, inboundfacts.ErrUnavailable
	}
	switch reply.GetOutcome() {
	case v1.CallbackOutcome_CALLBACK_OUTCOME_UNAUTHENTIC:
		return Answer{}, inboundfacts.ErrUnauthentic
	case v1.CallbackOutcome_CALLBACK_OUTCOME_MALFORMED:
		return Answer{}, inboundfacts.ErrMalformed
	case v1.CallbackOutcome_CALLBACK_OUTCOME_VERIFIED:
		if challenge := reply.GetChallenge(); challenge != nil {
			return businessCallbackAnswer(challenge)
		}
		answer, err := businessCallbackAnswer(reply.GetAcknowledgement())
		if err != nil {
			return Answer{}, err
		}
		delivery := reply.GetBusinessEvents()
		if delivery == nil {
			return Answer{}, inboundfacts.ErrUnreadable
		}
		return answer, m.accept(ctx, row, delivery, receivingKey, allowOrder)
	case v1.CallbackOutcome_CALLBACK_OUTCOME_UNSUPPORTED:
		return Answer{}, nil
	default:
		return Answer{}, inboundfacts.ErrUnavailable
	}
}

// The adapter can request a small data response. Keep active content off the app origin.
func businessCallbackAnswer(reply *v1.CallbackChallenge) (Answer, error) {
	code := reply.GetStatusCode()
	body := reply.GetBody()
	if (code != 0 && (code < 200 || code > 299)) || len(body) > 4096 ||
		((code == http.StatusNoContent || code == http.StatusResetContent) && len(body) != 0) {
		return Answer{}, inboundfacts.ErrUnreadable
	}
	contentType := reply.GetContentType()
	switch contentType {
	case "":
		if len(body) > 0 {
			contentType = "text/plain"
		}
	case "text/plain", "application/json":
	default:
		return Answer{}, inboundfacts.ErrUnreadable
	}
	return Answer{StatusCode: int(code), ContentType: contentType, Body: body}, nil
}
