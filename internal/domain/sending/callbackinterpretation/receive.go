package callbackinterpretation

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/samber/lo"

	providerexec "github.com/getsphericon/integrations"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/inbound"
	"github.com/getsphericon/sphericon/internal/domain/sending/inbound/smscallback"
	"github.com/getsphericon/sphericon/internal/domain/sending/inbound/whatsappcallback"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/inboundfacts"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/vocabulary/inboundadapter"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// ErrUnconfirmed means the subscription the provider asked to confirm could not be confirmed.
// The provider asks again.
var ErrUnconfirmed = errors.New("callbackinterpretation: subscription confirmation failed")

// Answer carries an optional HTTP challenge response.
type Answer = inboundfacts.Answer

// Receiver authenticates and reads Ingest hooks before handing their facts to interpretation.
type Receiver struct {
	client         *scoped.Unscoped
	integ          *integrations.Ingest
	interpretation *Module
	now            func() time.Time
	sms            *smscallback.Handler
	whatsapp       *whatsappcallback.Handler
}

func NewReceiver(client *scoped.Unscoped, integ *integrations.Ingest, interpretation *Module, now func() time.Time, executor providerexec.CallbackExecutor) *Receiver {
	return &Receiver{client: client, integ: integ, interpretation: interpretation, now: now, sms: smscallback.New(executor), whatsapp: whatsappcallback.New(executor)}
}

// Receive reads one callback. The Integration's Inbound adapter verifies the request and turns
// its payload into facts. Receive confirms a subscription the adapter asks to confirm and
// interprets the facts in the Integration's Workspace as the ingest actor (Interpret).
//
// The refusals come back as the Inbound adapters' own (inboundfacts.ErrUnauthentic, ErrUnavailable,
// ErrMalformed, ErrUnreadable, ErrNoHook), beside ErrUnconfirmed; any other error is our own
// failure, and the provider retries. A valid request that carries nothing to record is no error.
func (m *Receiver) Receive(ctx context.Context, in inboundfacts.Callback) (Answer, error) {
	receivedAt := m.now()
	row, err := m.integ.ByIngestKey(ctx, m.client, in.Key)
	if errors.Is(err, integrations.ErrNotFound) {
		return Answer{}, inboundfacts.ErrNoHook
	}
	if err != nil {
		return Answer{}, fmt.Errorf("integration lookup: %w", err)
	}
	// An Integration with no adapter reads no callbacks.
	if in.Method == "" {
		in.Method = http.MethodPost
	}
	if in.URL == "" {
		in.URL = m.integ.HookURL(row)
	}
	if row.Channel.KeepsCallbackSetup() {
		return m.receiveDeliveryCallback(ctx, row, in, receivedAt)
	}
	if row.InboundAdapter == nil {
		return Answer{}, inboundfacts.ErrNoHook
	}
	// The Workspace comes from the ingest key, a secret of the Integration's (list item 6 of
	// docs/architecture/workspace-scoping.md, Workspace scoping).
	s := events.Ingest(m.client.Scoped(row.WorkspaceID))
	adapter, provider, res, err := m.readByAdapter(ctx, s, row, in)
	if err != nil {
		return Answer{}, err
	}
	answer := lo.FromPtr(res.Answer)

	// The action is the adapter's request to its caller: confirm a subscription at a URL.
	if res.Action != nil && res.Action.Kind == inboundfacts.ActionConfirm {
		if err := m.integ.ConfirmSubscription(ctx, res.Action.URL); err != nil {
			slog.ErrorContext(ctx, "ingest hook: confirm subscription failed", "integration_id", row.ID, "err", err)
			return Answer{}, fmt.Errorf("%w: %w", ErrUnconfirmed, err)
		}
	}

	if err := m.interpretation.interpret(ctx, s, InterpretInput{Integration: row, Adapter: adapter, Provider: provider, Result: res, Body: in.Body}, receivedAt, 0); err != nil {
		if errors.Is(err, inboundfacts.ErrUnauthentic) {
			return Answer{}, m.refused(ctx, row, adapter, err)
		}
		slog.ErrorContext(ctx, "ingest hook: interpreting the facts failed", "integration_id", row.ID, "err", err)
		return Answer{}, err
	}
	return answer, nil
}

// readByAdapter hands the request to the Integration's Inbound adapter and returns the adapter and
// its Provider, where the facts come from, with the facts it read.
func (m *Receiver) readByAdapter(ctx context.Context, s *scoped.Scoped, row *ent.Integration, in inboundfacts.Callback) (inboundadapter.Adapter, providers.ID, inboundfacts.Result, error) {
	adapter := *row.InboundAdapter
	provider, err := m.integ.ProviderOf(ctx, s, row)
	if err != nil {
		return adapter, provider, inboundfacts.Result{}, fmt.Errorf("find the provider of integration %d: %w", row.ID, err)
	}
	res, err := m.integ.Handle(ctx, row, integrations.HandleInput{Provider: provider, Request: inbound.Request{URL: in.URL, Method: in.Method, Header: in.Header, Body: in.Body}})
	return adapter, provider, res, m.refused(ctx, row, adapter, err)
}

// refused logs what a refused request is and returns err as it is: the refusals are the hook's to
// answer, each with its status.
func (m *Receiver) refused(ctx context.Context, row *ent.Integration, adapter inboundadapter.Adapter, err error) error {
	switch {
	case err == nil:
	case errors.Is(err, inboundfacts.ErrUnauthentic):
		// A forged callback (a STOP, a delivery report, a reply) is refused and left on record.
		slog.WarnContext(ctx, "ingest hook: refused a request that is not authentic", "integration_id", row.ID, "adapter", adapter)
	case errors.Is(err, inboundfacts.ErrUnavailable):
		// Our side failed (the signing certificate): the provider retries.
		slog.ErrorContext(ctx, "ingest hook: verification unavailable", "integration_id", row.ID, "adapter", adapter, "err", err)
	case errors.Is(err, inboundfacts.ErrMalformed):
	case errors.Is(err, inboundfacts.ErrUnreadable):
		// The request was verified, so the fault is the adapter's: the provider retries.
		slog.ErrorContext(ctx, "ingest hook: the request could not be read", "integration_id", row.ID, "adapter", adapter, "err", err)
	default:
		slog.ErrorContext(ctx, "ingest hook: reading the request failed", "integration_id", row.ID, "adapter", adapter, "err", err)
	}
	return err
}
