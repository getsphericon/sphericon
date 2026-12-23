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
	"github.com/getsphericon/sphericon/internal/domain/sending/inbound"
	"github.com/getsphericon/sphericon/internal/domain/sending/inbound/smscallback"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/inboundfacts"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/vocabulary/inboundadapter"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// ErrNoHook means no Integration of a live Workspace has the ingest key, or the one that has it
// reads no callbacks. A Workspace in its deletion window takes no new data (ADR 0043).
var ErrNoHook = errors.New("callbackinterpretation: no hook at this key")

// ErrUnconfirmed means the subscription the provider asked to confirm could not be confirmed.
// The provider asks again.
var ErrUnconfirmed = errors.New("callbackinterpretation: subscription confirmation failed")

// ErrMethod means a legacy hook received a request other than POST.
var ErrMethod = errors.New("callbackinterpretation: the hook requires POST")

// Callback is one request to the Ingest hook `POST /hooks/{key}` (ADR 0037).
type Callback struct {
	// Key is the ingest key of the hook URL: it belongs to one Integration and so names its
	// Workspace.
	Key string
	// URL carries the public origin and the original escaped path and query.
	URL    string
	Method string
	Header http.Header
	Body   []byte
}

// Answer carries an optional HTTP challenge response.
type Answer = inboundfacts.Answer

// Receiver authenticates and reads Ingest hooks before handing their facts to interpretation.
type Receiver struct {
	client         *ent.Unscoped
	integ          *integrations.Ingest
	interpretation *Module
	now            func() time.Time
	sms            *smscallback.Handler
}

func NewReceiver(client *ent.Unscoped, integ *integrations.Ingest, interpretation *Module, now func() time.Time, executor providerexec.CallbackExecutor) *Receiver {
	return &Receiver{client: client, integ: integ, interpretation: interpretation, now: now, sms: smscallback.New(executor)}
}

// Receive reads one callback. The Integration's Inbound adapter verifies the request and turns
// its payload into facts. Receive confirms a subscription the adapter asks to confirm and
// interprets the facts in one transaction of the Integration's Workspace as the ingest actor.
//
// The refusals come back as the Inbound adapters' own (inboundfacts.ErrUnauthentic, ErrUnavailable,
// ErrMalformed, ErrUnreadable), beside ErrNoHook and ErrUnconfirmed; any other error is our own
// failure, and the provider retries. A valid request that carries nothing to record is no error.
func (m *Receiver) Receive(ctx context.Context, in Callback) (Answer, error) {
	receivedAt := m.now()
	row, err := m.integ.ByIngestKey(ctx, m.client, in.Key)
	if errors.Is(err, integrations.ErrNotFound) {
		return Answer{}, ErrNoHook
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
	if row.Channel.SetsUpSMSAccount() {
		return m.receiveDeliveryCallback(ctx, row, in, receivedAt)
	}
	if in.Method != http.MethodPost {
		return Answer{}, ErrMethod
	}
	if row.InboundAdapter == nil {
		return Answer{}, ErrNoHook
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

	if err := m.interpretation.interpret(ctx, s, InterpretInput{Integration: row, Adapter: adapter, Provider: provider, Result: res}, receivedAt, 0); err != nil {
		slog.ErrorContext(ctx, "ingest hook: interpreting the facts failed", "integration_id", row.ID, "err", err)
		return Answer{}, err
	}
	return answer, nil
}

// readByAdapter hands the request to the Integration's Inbound adapter and returns the adapter and
// its Provider, where the facts come from, with the facts it read.
func (m *Receiver) readByAdapter(ctx context.Context, s *ent.Scoped, row *ent.Integration, in Callback) (inboundadapter.Adapter, providers.ID, inboundfacts.Result, error) {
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
