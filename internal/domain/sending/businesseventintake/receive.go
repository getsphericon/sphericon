// Package businesseventintake receives the Business events of a Connection (ADR 0324, ADR 0336): it verifies a
// callback at the Connection's address with the service's adapter, keeps the delivery
// (businesseventdeliveries, which owns it) before it answers, and records its operations one by one, each in the
// transaction that stores its progress. It is a domain module of the sending context without a table (ADR 0112).
package businesseventintake

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"

	providerexec "github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"google.golang.org/protobuf/proto"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/ent/connectiontopicsubscription"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventrecording"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/sending/businesseventdeliveries"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/inbound"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/inboundfacts"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
)

// Module receives the Business events of Connections and records them.
type Module struct {
	client      *ent.Unscoped
	bus         *events.Bus
	deliveries  *businesseventdeliveries.Module
	connections *connections.Module
	recording   *eventrecording.Module
	callbacks   providerexec.CallbackExecutor
}

// New builds the intake over the access across Workspaces a callback is found with, before its Workspace is known.
func New(client *ent.Unscoped, bus *events.Bus, deliveries *businesseventdeliveries.Module, accounts *connections.Module, recording *eventrecording.Module, callbacks providerexec.CallbackExecutor) *Module {
	return &Module{client: client, bus: bus, deliveries: deliveries, connections: accounts, recording: recording, callbacks: callbacks}
}

// connectionAt is the live Connection the key of an address names: its own key, or that of one of its topic
// subscriptions.
func (m *Module) connectionAt(ctx context.Context, key string) (*ent.Connection, error) {
	live := func() *ent.ConnectionQuery {
		return m.client.Connection.Query().Where(connection.DiscardedAtIsNil(), connection.HasWorkspaceWith(workspaces.Live()))
	}
	row, err := live().Where(connection.ReceptionKey(key)).Only(ctx)
	if !ent.IsNotFound(err) {
		return row, err
	}
	return live().Where(connection.HasTopicSubscriptionsWith(connectiontopicsubscription.CallbackKey(key))).Only(ctx)
}

// ReceiveDirect verifies a callback bound to an app-issued address and its saved settings.
func (m *Module) ReceiveDirect(ctx context.Context, in inboundfacts.Callback) (inboundfacts.Answer, error) {
	row, err := m.connectionAt(ctx, in.Key)
	if ent.IsNotFound(err) {
		return inboundfacts.Answer{}, inboundfacts.ErrNoHook
	}
	if err != nil {
		return inboundfacts.Answer{}, err
	}
	// The adapter is given the address and, apart, the whole of what was requested: a service that checks an address
	// sends its challenge in the query.
	address, requested := in.URL, in.URL
	if row.ReceptionKey != in.Key {
		address, err = m.connections.TopicCallbackAddress(ctx, m.client.Scoped(row.WorkspaceID), row, in.Key)
		if err != nil {
			return inboundfacts.Answer{}, inboundfacts.ErrUnavailable
		}
		if address == "" {
			return inboundfacts.Answer{}, inboundfacts.ErrNoHook
		}
		requested = address
		if _, query, found := strings.Cut(in.URL, "?"); found {
			requested += "?" + query
		}
	}
	verification, err := m.connections.ReceptionVerification(ctx, m.client.Scoped(row.WorkspaceID), row, in.Key)
	if errors.Is(err, connections.ErrReceptionNotSaved) {
		return inboundfacts.Answer{}, inboundfacts.ErrUnauthentic
	}
	if err != nil || m.callbacks == nil {
		return inboundfacts.Answer{}, inboundfacts.ErrUnavailable
	}
	oauth, err := m.connections.TopicOAuthCallback(ctx, row, address)
	if err != nil {
		return inboundfacts.Answer{}, inboundfacts.ErrUnavailable
	}
	req := &v1.VerifyCallbackRequest{
		ProviderId: string(row.ProviderID), SettingsVersion: narrow.Uint32(int64(row.SettingsVersion)), Method: in.Method, Url: requested, Body: in.Body,
		Oauth: oauth, Settings: verification.Settings, Headers: inbound.Headers(in.Header, verification.Headers),
	}
	return m.verifyBusinessEvents(ctx, row, req, in.Key)
}

func (m *Module) verifyBusinessEvents(ctx context.Context, row *ent.Connection, req *v1.VerifyCallbackRequest, receivingKey string) (inboundfacts.Answer, error) {
	// The app's account binding grants authority for typed Orders.
	allowOrder := connections.StableAccountID(row) != ""
	reply, err := m.callbacks.VerifyCallback(ctx, req)
	if err != nil {
		return inboundfacts.Answer{}, inboundfacts.ErrUnavailable
	}
	switch reply.GetOutcome() {
	case v1.CallbackOutcome_CALLBACK_OUTCOME_UNAUTHENTIC:
		return inboundfacts.Answer{}, inboundfacts.ErrUnauthentic
	case v1.CallbackOutcome_CALLBACK_OUTCOME_MALFORMED:
		return inboundfacts.Answer{}, inboundfacts.ErrMalformed
	case v1.CallbackOutcome_CALLBACK_OUTCOME_VERIFIED:
		// No service of a Connection signs without the body, and nothing here holds such a signature to one.
		if reply.GetSignedNonce() != "" {
			return inboundfacts.Answer{}, inboundfacts.ErrUnreadable
		}
		if challenge := reply.GetChallenge(); challenge != nil {
			return businessCallbackAnswer(challenge)
		}
		answer, err := businessCallbackAnswer(reply.GetAcknowledgement())
		if err != nil {
			return inboundfacts.Answer{}, err
		}
		delivery := reply.GetBusinessEvents()
		if delivery == nil {
			return inboundfacts.Answer{}, inboundfacts.ErrUnreadable
		}
		return answer, m.accept(ctx, row, delivery, receivingKey, allowOrder)
	case v1.CallbackOutcome_CALLBACK_OUTCOME_UNSUPPORTED:
		return inboundfacts.Answer{}, nil
	default:
		return inboundfacts.Answer{}, inboundfacts.ErrUnavailable
	}
}

// The adapter can request a small data response. Keep active content off the app origin.
func businessCallbackAnswer(reply *v1.CallbackChallenge) (inboundfacts.Answer, error) {
	code := reply.GetStatusCode()
	body := reply.GetBody()
	if (code != 0 && (code < 200 || code > 299)) || len(body) > 4096 ||
		((code == http.StatusNoContent || code == http.StatusResetContent) && len(body) != 0) {
		return inboundfacts.Answer{}, inboundfacts.ErrUnreadable
	}
	contentType := reply.GetContentType()
	switch contentType {
	case "":
		if len(body) > 0 {
			contentType = "text/plain"
		}
	case "text/plain", "application/json":
	default:
		return inboundfacts.Answer{}, inboundfacts.ErrUnreadable
	}
	return inboundfacts.Answer{StatusCode: int(code), ContentType: contentType, Body: body}, nil
}

func (m *Module) accept(ctx context.Context, row *ent.Connection, delivery *v1.BusinessEvents, receivingKey string, allowOrder bool) error {
	arrivals, err := m.arrivals(ctx, row, delivery, receivingKey, allowOrder)
	if err != nil {
		return err
	}
	scope := events.Ingest(m.client.Scoped(row.WorkspaceID))
	return m.bus.WithinWorkspaceLockTx(ctx, scope, func(l *ent.WorkspaceLocked, _ events.Publisher) error {
		ts := l.Scope()
		query := ts.Connection().Query().Where(connection.ID(row.ID), connection.HasWorkspaceWith(workspaces.Live()))
		if row.ReceptionVerificationEncrypted == "" {
			query.Where(connection.ReceptionVerificationEncryptedIsNil())
		} else {
			query.Where(connection.ReceptionVerificationEncryptedEQ(row.ReceptionVerificationEncrypted))
		}
		if row.ExternalAccount != nil {
			query.Where(connection.ExternalAccountEQ(*row.ExternalAccount))
		} else if row.ProviderAccountID != "" {
			query.Where(connection.ProviderAccountIDEQ(row.ProviderAccountID))
		}
		if receivingKey == row.ReceptionKey {
			query.Where(connection.ReceptionKeyEQ(row.ReceptionKey))
		}
		current, err := query.Only(ctx)
		if ent.IsNotFound(err) {
			return inboundfacts.ErrNoHook
		}
		if err != nil {
			return err
		}
		if receivingKey != row.ReceptionKey {
			address, err := m.connections.TopicCallbackAddress(ctx, ts, current, receivingKey)
			if err != nil {
				return err
			}
			if address == "" {
				return inboundfacts.ErrNoHook
			}
		}
		// A paused Connection acknowledges a verified delivery and keeps it waiting. Resuming queues it.
		for _, arrival := range arrivals {
			arrival.Paused = current.Paused
			if err := m.deliveries.KeepIn(ctx, l, arrival); err != nil {
				return err
			}
		}
		return nil
	})
}

// arrivals are the deliveries a verified callback is kept as: one of its operations, or one of each Notification
// reference it names. A callback with anything unreadable is refused whole.
func (m *Module) arrivals(ctx context.Context, row *ent.Connection, delivery *v1.BusinessEvents, receivingKey string, allowOrder bool) ([]businesseventdeliveries.Arrival, error) {
	operations := delivery.GetOperations()
	references := delivery.GetNotificationReferences()
	if len(operations) > providerexec.MaxEventSourceOperations || len(references) > providerexec.MaxNotificationReferences ||
		len(delivery.GetDeliveryId()) > 512 || (len(references) == 0) == (len(operations) == 0) ||
		(len(references) != 0 && delivery.GetDeliveryId() != "") {
		return nil, inboundfacts.ErrUnreadable
	}
	hasOrder := allowOrder && slices.ContainsFunc(operations, func(op *v1.EventSourceResult) bool { return op.GetOrder() != nil })
	parts := []*v1.BusinessEvents{delivery}
	if len(references) != 0 {
		if err := m.checkNotificationReferences(ctx, row, references); err != nil {
			return nil, err
		}
		parts = make([]*v1.BusinessEvents, len(references))
		for i, reference := range references {
			parts[i] = &v1.BusinessEvents{NotificationReferences: []*v1.NotificationReference{reference}}
		}
	} else if strings.TrimSpace(delivery.GetDeliveryId()) == "" && !hasOrder {
		return nil, inboundfacts.ErrUnreadable
	}
	arrivals := make([]businesseventdeliveries.Arrival, len(parts))
	for i, part := range parts {
		body, err := proto.MarshalOptions{Deterministic: true}.Marshal(part)
		if err != nil || len(body) > inboundfacts.MaxBodyBytes {
			return nil, inboundfacts.ErrUnreadable
		}
		// A reference is kept without its facts and whom they are about, which are sealed apart (ADR 0340).
		var private *v1.NotificationReference
		if len(references) != 0 {
			private, part = withoutFacts(references[i])
			if body, err = (proto.MarshalOptions{Deterministic: true}).Marshal(part); err != nil {
				return nil, inboundfacts.ErrUnreadable
			}
		}
		arrivals[i] = businesseventdeliveries.Arrival{
			Reference:    private,
			ConnectionID: row.ID, Key: businesseventdeliveries.Key(receivingKey, part, body, hasOrder, allowOrder), Body: body,
			Named: part.GetOperations(), Operations: businessOperations(part.GetOperations(), allowOrder),
		}
	}
	return arrivals, nil
}

// withoutFacts parts a reference into its facts and whom they are about, nil when it has neither, and the
// delivery kept in clear.
func withoutFacts(reference *v1.NotificationReference) (private *v1.NotificationReference, kept *v1.BusinessEvents) {
	open := proto.CloneOf(reference)
	open.Facts, open.Person = nil, nil
	if len(reference.GetFacts()) != 0 || reference.GetPerson() != nil {
		private = &v1.NotificationReference{Facts: reference.GetFacts(), Person: reference.GetPerson()}
	}
	return private, &v1.BusinessEvents{NotificationReferences: []*v1.NotificationReference{open}}
}

func (m *Module) checkNotificationReferences(ctx context.Context, row *ent.Connection, references []*v1.NotificationReference) error {
	if slices.ContainsFunc(references, func(reference *v1.NotificationReference) bool {
		return !providerexec.ValidNotificationReference(reference)
	}) {
		return inboundfacts.ErrUnreadable
	}
	declared, err := m.connections.ReceivesNotificationReferences(ctx, row.ProviderID)
	if err != nil {
		return inboundfacts.ErrUnavailable
	}
	if !declared {
		return inboundfacts.ErrUnreadable
	}
	return nil
}
