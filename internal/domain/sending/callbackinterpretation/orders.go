package callbackinterpretation

import (
	"context"
	"net/http"
	"strconv"
	"time"

	providerexec "github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/providers/shopify"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventrecording"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/inboundfacts"
	"github.com/getsphericon/sphericon/internal/infra/events"
)

// OrderHooks receives paid order callbacks for Connections with a registered subscription.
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

// Receive verifies the original request and accepts a paid order before acknowledging its delivery.
func (m *OrderHooks) Receive(ctx context.Context, rawID string, in Callback) (Answer, error) {
	id, err := strconv.ParseInt(rawID, 10, 64)
	if err != nil || id < 1 {
		return Answer{}, ErrNoHook
	}
	if in.Method != http.MethodPost {
		return Answer{}, ErrMethod
	}
	row, err := m.client.Connection.Query().Where(connection.ID(id), connection.ProviderID(shopify.ID),
		connection.OrderSubscriptionURLEQ(in.URL), connection.DiscardedAtIsNil(), connection.HasWorkspaceWith(workspaces.Live())).Only(ctx)
	if ent.IsNotFound(err) {
		return Answer{}, ErrNoHook
	}
	if err != nil {
		return Answer{}, err
	}
	if row.ExternalAccount == nil || row.AuthorizationEncrypted == "" {
		return Answer{}, ErrNoHook
	}
	if m.callbacks == nil {
		return Answer{}, inboundfacts.ErrUnavailable
	}
	app, err := m.connections.ShopifyCallbackSetup(ctx, row)
	if err != nil {
		return Answer{}, inboundfacts.ErrUnavailable
	}
	req := &v1.VerifyCallbackRequest{
		ProviderId: string(row.ProviderID), Method: in.Method, Url: in.URL, Body: in.Body,
		Settings:    map[string]string{"shop": *row.ExternalAccount, "url": *row.OrderSubscriptionURL},
		Credentials: map[string]string{"clientSecret": app.ClientSecret},
	}
	for _, name := range []string{"X-Shopify-Hmac-Sha256", "X-Shopify-Shop-Domain", "X-Shopify-Topic"} {
		header := &v1.CallbackHeader{Name: name}
		for _, value := range in.Header.Values(name) {
			header.Values = append(header.Values, []byte(value))
		}
		req.Headers = append(req.Headers, header)
	}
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
		orders, ok := reply.GetResult().(*v1.VerifyCallbackResponse_Orders)
		if !ok || len(orders.Orders.GetOrders()) != 1 {
			return Answer{}, inboundfacts.ErrUnreadable
		}
		return Answer{}, m.accept(ctx, row, in.Header.Get("X-Shopify-Event-Id"), orders.Orders.GetOrders()[0])
	case v1.CallbackOutcome_CALLBACK_OUTCOME_UNSUPPORTED:
		return Answer{}, nil
	default:
		return Answer{}, inboundfacts.ErrUnavailable
	}
}
