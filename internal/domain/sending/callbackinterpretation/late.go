package callbackinterpretation

import (
	"context"
	"errors"
	"time"

	"github.com/riverqueue/river"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/inboundfacts"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/vocabulary/inboundadapter"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// A Delivery notice can reach the hook before the message it is about is committed: a Provider posts a
// text's final status as soon as the carrier answers, which can be before the send's transaction
// records the message's id, and does not post it again. Such a notice is not lost: it is deferred to
// a job and read again shortly before an unresolved report is recorded without message correlation.

// LateNoticeDelays are the waits before each new reading of a notice that matched no message: the
// first is after the first reading.
var LateNoticeDelays = []time.Duration{5 * time.Second, 30 * time.Second, 2 * time.Minute}

// LateNoticeArgs is a Delivery notice read again later, because it matched no message when it came.
// The notice keeps what finds and settles the message (its provider id, kind, status and error
// code, and normalized SMS refusal) and drops where it went: a job row is not erased with a
// Contact, so it holds no number or provider explanation.
type LateNoticeArgs struct {
	jobkind.Workspace

	IntegrationID int64                       `json:"integrationId"`
	Adapter       inboundadapter.Adapter      `json:"adapter"`
	Provider      providers.ID                `json:"provider"`
	Notice        inboundfacts.DeliveryNotice `json:"notice"`
	// Attempt is how many times the notice has been read: 1 after the hook's reading.
	Attempt int `json:"attempt"`
}

// Kind identifies the job.
func (LateNoticeArgs) Kind() string { return "ingest_late_notice" }

// InsertOpts retries a reading that fails like any job; a notice that still matches nothing queues
// the next reading itself.
func (LateNoticeArgs) InsertOpts() river.InsertOpts { return river.InsertOpts{MaxAttempts: 5} }

// deferNotice queues n to be read again after the wait of the next attempt, in the request's
// transaction, so a rolled-back one queues nothing.
func (tx Tx) deferNotice(ctx context.Context, n inboundfacts.DeliveryNotice) error {
	n.Destination, n.Reason = "", ""
	return tx.bus.EnqueueIn(ctx, tx.Scoped, LateNoticeArgs{
		WorkspaceID:   tx.Integration.WorkspaceID,
		IntegrationID: tx.Integration.ID, Adapter: tx.Adapter, Provider: tx.Provider, Notice: n, Attempt: tx.attempt + 1,
	}, &river.InsertOpts{ScheduledAt: tx.Now.Add(LateNoticeDelays[tx.attempt])})
}

// InterpretLate reads a deferred notice again, as Interpret read it when it came, in s, the
// Workspace of the Integration the args name; one erased since ends it quietly. A notice that still
// matches no message is deferred again, until the attempts are spent.
func (m *Module) InterpretLate(ctx context.Context, s *scoped.Scoped, args LateNoticeArgs) error {
	row, err := m.integ.Get(ctx, s, args.IntegrationID)
	if errors.Is(err, integrations.ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	return m.interpret(ctx, s, InterpretInput{Integration: row, Adapter: args.Adapter, Provider: args.Provider, Result: inboundfacts.Result{Notices: []inboundfacts.DeliveryNotice{args.Notice}}}, m.now(), args.Attempt)
}
