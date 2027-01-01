package connections

import (
	"bytes"
	"context"
	"errors"
	"maps"
	"slices"
	"time"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/domain/sending/providerfeatures"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/reconcilable"
	"github.com/getsphericon/sphericon/internal/domain/sending/syncedrecords"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
	"github.com/getsphericon/sphericon/internal/kernel/jobrun"
	"github.com/getsphericon/sphericon/internal/vocabulary/importstream"
	"github.com/getsphericon/sphericon/internal/vocabulary/syncrun"
)

// reconciliationDelay is how far a window ends behind the present, and how far the next one reaches
// back over it, so that a change a service lists late is not missed.
const reconciliationDelay = 2 * time.Minute

// errReconciliationApply marks a page whose records could not be applied: its window is read again
// after a wait.
var errReconciliationApply = errors.New("connections: a reconciliation's page was not applied")

// reconciliationRead is one page of a stream's window: what it is read with, checked again before it
// is applied.
type reconciliationRead struct {
	target  ImportTarget
	binding AccountBinding
	stream  *v1.ImportStream
	// settings are the stream's saved ones: what a customer's fields are selected by.
	settings importstream.Settings
	// live is the subscription that keeps the stream live, nil of a stream with no live topic.
	live *ent.ConnectionTopicSubscription
	// liveSince is from when what occurred is live (ADR 0044).
	liveSince time.Time
	// saved is the window the stream held when the page was asked for, next what its commit keeps.
	saved, next importstream.Reconciliation
	due         time.Time
	// started is when this read of the window began.
	started time.Time
	// gone marks a window of a stream the Provider no longer reconciles.
	gone bool
}

// reconcilePage reads and commits one page of the stream's due window; done ends the try with out,
// which it does once the window is read whole.
func (m *Module) reconcilePage(ctx context.Context, s *scoped.Scoped, target ImportTarget) (done bool, out jobrun.Outcome) {
	read, ok, err := m.nextReconciliation(ctx, s, target)
	switch {
	case err != nil && read.due.IsZero():
		return true, jobrun.Outcome{Err: err}
	case err != nil:
		// The account could not be read: a retry of the job would hold up a Member's import.
		return m.failReconciliation(ctx, s, &read, err)
	case read.gone:
		return true, jobrun.Outcome{Err: m.bus.WithinWorkspaceLockTx(ctx, s, func(lock *scoped.WorkspaceLocked) error {
			return stopRun(ctx, lock.Scope(), target, syncrun.Reconciliation, m.now())
		})}
	case !ok:
		return true, jobrun.Outcome{}
	}
	var apply syncedrecords.Apply
	page, err := m.CallAs(ctx, s, read.binding, func(as AccountBinding) (page *v1.ReadImportPageResponse, refused bool, err error) {
		read.binding = as
		page, apply, err = m.readWindow(ctx, &read)
		refusal, named := errors.AsType[*issueError](err)
		return page, named && refusal.issue == IssueInvalidCredentials, err
	})
	if err != nil {
		return m.failReconciliation(ctx, s, &read, err)
	}
	complete, err := m.commitReconciliation(ctx, s, &read, page, apply)
	if errors.Is(err, errReconciliationApply) {
		return m.failReconciliation(ctx, s, &read, err)
	}
	if err != nil {
		return true, jobrun.Outcome{Err: err}
	}
	return complete, jobrun.Outcome{}
}

// nextReconciliation is the next page to read of the stream's window; ok is false when none is due.
// A read with its due time set names a window, also beside an error.
func (m *Module) nextReconciliation(ctx context.Context, s *scoped.Scoped, target ImportTarget) (reconciliationRead, bool, error) {
	read := reconciliationRead{target: target, started: m.now()}
	stored, err := streamRow(ctx, s, target.ConnectionID, target.StreamID)
	if err != nil || stored == nil || stored.Reconciliation == nil || stored.ReconcileAt == nil || stored.ReconcileAt.After(m.now()) {
		return read, false, err
	}
	read.saved, read.next, read.due = *stored.Reconciliation, *stored.Reconciliation, *stored.ReconcileAt
	row, err := readConnection(ctx, s, target.ConnectionID, nil)
	if err != nil || !reconciles(row, true) || read.saved.From.IsZero() {
		return read, false, err
	}
	declared, err := m.streamOffered(ctx, s, row, target.StreamID, false)
	if err != nil || !declared {
		read.gone = err == nil
		return read, false, err
	}
	read.binding, err = m.GetAccountBinding(ctx, s, target.ConnectionID, true)
	if err != nil {
		return read, false, err
	}
	read.stream, err = providercatalog.ImportStream(read.binding.definition, target.StreamID)
	read.gone = err != nil || !read.stream.GetReadsChanges()
	if read.gone {
		return read, false, nil
	}
	if topic := read.stream.GetLiveTopicId(); topic != "" {
		read.live, err = topicRow(ctx, s, target.ConnectionID, topic)
		if err != nil || read.live == nil || !reconciles(row, read.live.Active) {
			return read, false, err
		}
		read.liveSince = read.live.RegisteredAt
	} else if read.saved.Since != nil {
		read.liveSince = *read.saved.Since
	}
	read.settings = streamState(stored).Settings
	if read.next.Until.IsZero() {
		read.next.Until = m.now().UTC().Add(-reconciliationDelay).Truncate(time.Second)
		read.next.SyncMode, read.next.Parameters = read.settings.SyncMode, read.settings.Parameters
		if read.next.SyncMode == "" && len(read.stream.GetSyncModes()) != 0 {
			read.next.SyncMode = read.stream.GetSyncModes()[0]
		}
	}
	return read, read.next.From.Before(read.next.Until), nil
}

// readWindow reads the page at the read's position, outside any transaction, and prepares its
// records.
func (m *Module) readWindow(ctx context.Context, read *reconciliationRead) (*v1.ReadImportPageResponse, syncedrecords.Apply, error) {
	next := read.next
	if err := providercatalog.ValidateImportStream(read.stream, read.stream.GetReader(), next.SyncMode, next.Parameters); err != nil {
		return nil, nil, err
	}
	page, err := m.readImportPage(ctx, read.binding, read.target.StreamID, ImportOptions{SyncMode: next.SyncMode, Parameters: next.Parameters},
		next.Checkpoint, &v1.ImportReadWindow{
			UpdatedFrom: next.From.Format(time.RFC3339Nano), UpdatedUntil: next.Until.Format(time.RFC3339Nano),
		})
	if err != nil {
		return nil, nil, err
	}
	settings := read.settings
	settings.SyncMode, settings.Parameters = next.SyncMode, next.Parameters
	apply, err := m.records.Prepare(ctx, syncedrecords.Source{
		ConnectionID: read.target.ConnectionID,
		Provider:     read.binding.ProviderID(), Account: read.binding.AccountID, StreamID: read.target.StreamID,
		Reader: read.stream.GetReader(), Settings: settings, LiveSince: &read.liveSince,
		Deals: dealOrders(read.target.ConnectionID),
	}, page)
	return page, apply, err
}

// commitReconciliation commits a page's records and position together, and moves the window once it
// is read whole. A page read before the Connection, its subscription or the window changed is
// dropped.
func (m *Module) commitReconciliation(ctx context.Context, s *scoped.Scoped, read *reconciliationRead, page *v1.ReadImportPageResponse, apply syncedrecords.Apply) (complete bool, err error) {
	id, streamID, binding := read.target.ConnectionID, read.target.StreamID, read.binding
	err = m.bus.WithinWorkspaceLockTx(ctx, s, func(lock *scoped.WorkspaceLocked) error {
		ts := lock.Scope()
		current, err := readConnection(ctx, ts, id, nil)
		if errors.Is(err, ErrNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
		held, err := streamsHeld(ctx, ts, current)
		if err != nil {
			return err
		}
		live, err := m.liveUnchanged(ctx, ts, current, read)
		if err != nil {
			return err
		}
		stored, err := streamRow(ctx, ts, id, streamID)
		if err != nil {
			return err
		}
		fresh, reconciled := reconciliationOf(stored)
		if held || !live || !sameSettings(streamState(stored).Settings, read.settings) ||
			!binding.heldBy(current) || !reconciled || !sameReconciliation(read.saved, fresh) {
			return nil
		}
		var applied syncedrecords.Applied
		if err := apply(ctx, ts, &applied); err != nil {
			return errors.Join(errReconciliationApply, syncedrecords.ErrRejected, err)
		}
		next, due := read.next, read.due
		next.Checkpoint, next.Failures = page.GetCheckpoint(), 0
		if complete = page.GetComplete(); complete {
			next = importstream.Reconciliation{Topic: next.Topic, Since: next.Since, From: next.Until.Add(-reconciliationDelay)}
			due = m.now().Add(providerfeatures.ReconciliationInterval(read.stream))
		}
		if err := writeReconciliation(ctx, ts, id, streamID, &next, due); err != nil {
			return err
		}
		if err := m.recordReconciliationPage(ctx, ts, read.target, read.started, applied, complete); err != nil {
			return err
		}
		return m.writeStoreSync(ctx, ts, id)
	})
	return complete, err
}

// liveUnchanged says whether the read's account may still be reconciled: a stream kept live by a
// subscription still has the one the page was asked under.
func (m *Module) liveUnchanged(ctx context.Context, s *scoped.Scoped, current *ent.Connection, read *reconciliationRead) (bool, error) {
	if read.live == nil {
		return reconciles(current, true), nil
	}
	live, err := topicRow(ctx, s, current.ID, read.stream.GetLiveTopicId())
	if err != nil || live == nil {
		return false, err
	}
	return live.ID == read.live.ID && reconciles(current, live.Active), nil
}

// startReconciliation makes a stream with no live topic due for reconciliation once its import has
// read it to the end (ADR 0350). The first window reads from before the run started, so that no
// change falls between the two. A stream kept live by a subscription is reconciled from the
// subscription on (updateTopicReconciliation).
func (m *Module) startReconciliation(ctx context.Context, s *scoped.Scoped, target ImportTarget, stream *v1.ImportStream, startedAt *time.Time) error {
	if !reconciledByItself(stream) || startedAt == nil {
		return nil
	}
	since, err := streamSince(ctx, s, target, startedAt)
	if err != nil {
		return err
	}
	window := importstream.Reconciliation{Since: since, From: startedAt.UTC().Truncate(time.Second).Add(-reconciliationDelay)}
	if err := stopRun(ctx, s, target, syncrun.Reconciliation, m.now()); err != nil {
		return err
	}
	return writeReconciliation(ctx, s, target.ConnectionID, target.StreamID, &window, m.now().Add(providerfeatures.ReconciliationInterval(stream)))
}

// reconciledByItself says whether the stream is reconciled after its import, with no live topic that
// its subscription opens the window of.
func reconciledByItself(stream *v1.ImportStream) bool {
	return stream.GetReadsChanges() && stream.GetLiveTopicId() == ""
}

// streamSince is from when what a stream with no live topic reports is live: the start of its first
// import, startedAt when this is the one. An import started again keeps it, or what the stream
// reported since its last window would turn into history.
func streamSince(ctx context.Context, s *scoped.Scoped, target ImportTarget, startedAt *time.Time) (*time.Time, error) {
	stored, err := streamRow(ctx, s, target.ConnectionID, target.StreamID)
	if err != nil {
		return nil, err
	}
	if window, _ := reconciliationOf(stored); window.Since != nil {
		return window.Since, nil
	}
	if startedAt == nil {
		return nil, nil
	}
	return new(startedAt.UTC().Truncate(time.Second)), nil
}

// failReconciliation puts off a window whose page was not read, for longer with every failure in a
// row, and ends the job: a job waiting to try again would hold up a Member's import of the stream.
// A page held back, by the Provider's breaker or its share of the workers, leaves the window due,
// for a later sweep (ADR 0351), and one the Provider throttled is due after the wait it asked for.
func (m *Module) failReconciliation(ctx context.Context, s *scoped.Scoped, read *reconciliationRead, cause error) (bool, jobrun.Outcome) {
	if interrupted, cause := jobrun.Interrupted(ctx, cause); interrupted {
		return true, jobrun.Outcome{Err: cause}
	}
	throttled, asked := errors.AsType[*providerexecutor.ThrottledError](cause)
	if _, held := providerexecutor.Postponed(cause); held && !asked {
		return true, jobrun.Outcome{}
	}
	id, streamID := read.target.ConnectionID, read.target.StreamID
	err := m.bus.WithinWorkspaceLockTx(ctx, s, func(lock *scoped.WorkspaceLocked) error {
		ts := lock.Scope()
		stored, err := streamRow(ctx, ts, id, streamID)
		if err != nil {
			return err
		}
		window, reconciled := reconciliationOf(stored)
		if !reconciled || !sameReconciliation(read.saved, window) {
			return nil
		}
		if asked {
			return writeReconciliation(ctx, ts, id, streamID, &window, m.now().Add(throttled.Wait))
		}
		if err := m.recordReconciliationFailure(ctx, ts, read.target, read.started, FailureCode(cause)); err != nil {
			return err
		}
		window.Failures++
		return writeReconciliation(ctx, ts, id, streamID, &window, m.now().Add(retryWait(window.Failures)))
	})
	if err != nil {
		return true, jobrun.Outcome{Err: err}
	}
	// The cause of a throttle would put the job off for the wait, and it would hold up an import.
	if asked {
		return true, jobrun.Outcome{}
	}
	return true, jobrun.Outcome{Cancel: cause}
}

func sameSettings(a, b importstream.Settings) bool {
	return a.Mode == b.Mode && a.SyncMode == b.SyncMode && slices.Equal(a.Fields, b.Fields) && maps.Equal(a.Parameters, b.Parameters)
}

func sameReconciliation(a, b importstream.Reconciliation) bool {
	return a.Topic == b.Topic && a.From.Equal(b.From) && a.Until.Equal(b.Until) &&
		a.SyncMode == b.SyncMode && maps.Equal(a.Parameters, b.Parameters) && bytes.Equal(a.Checkpoint, b.Checkpoint)
}

// reconciles is reconcilable.Account.Reads of a Connection row and its subscription.
func reconciles(row *ent.Connection, subscribed bool) bool {
	return reconcilable.Account{
		External: lo.FromPtr(row.ExternalAccount), Provider: row.ProviderAccountID,
		Authorized: row.AuthorizationEncrypted != "", Paused: row.Paused, Subscribed: subscribed,
	}.Reads()
}
