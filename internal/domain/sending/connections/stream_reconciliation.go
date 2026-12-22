package connections

import (
	"bytes"
	"context"
	"errors"
	"maps"
	"slices"
	"time"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/domain/sending/providerfeatures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/jobrun"
	"github.com/getsphericon/sphericon/internal/vocabulary/importstream"
)

// reconciliationDelay is how far a window ends behind the present, and how far the next one reaches
// back over it, so that a change a service lists late is not missed.
const reconciliationDelay = 2 * time.Minute

// reconciliationRead is one page of a stream's window: what it is read with, checked again before it
// is applied.
type reconciliationRead struct {
	target  ImportTarget
	binding AccountBinding
	stream  *v1.ImportStream
	live    topicSubscription
	// saved is the window the stream held when the page was asked for, next what its commit keeps.
	saved, next importstream.Reconciliation
	due         time.Time
}

// reconcilePage reads and commits one page of the stream's due window; done ends the try with out,
// which it does once the window is read whole.
func (m *Module) reconcilePage(ctx context.Context, s *ent.Scoped, in WorkStreamInput) (done bool, out jobrun.Outcome) {
	read, ok, err := m.nextReconciliation(ctx, s, in.Target)
	switch {
	case err != nil && read.due.IsZero():
		return true, jobrun.Outcome{Err: err}
	case err != nil:
		// The account could not be read: a retry of the job would hold up a Member's import.
		return m.failReconciliation(ctx, s, read, err)
	case !ok:
		return true, jobrun.Outcome{}
	}
	page, apply, err := m.readWindow(ctx, &read, in.Reconcile(read.live.Since))
	if err != nil {
		return m.failReconciliation(ctx, s, read, err)
	}
	complete, err := m.commitReconciliation(ctx, s, read, page, apply)
	if errors.Is(err, errOrderImportUnavailable) {
		return m.failReconciliation(ctx, s, read, err)
	}
	if err != nil {
		return true, jobrun.Outcome{Err: err}
	}
	return complete, jobrun.Outcome{}
}

// nextReconciliation is the next page to read of the stream's window; ok is false when none is due.
// A read with its due time set names a window, also beside an error.
func (m *Module) nextReconciliation(ctx context.Context, s *ent.Scoped, target ImportTarget) (reconciliationRead, bool, error) {
	read := reconciliationRead{target: target}
	stored, err := streamRow(ctx, s, target.ConnectionID, target.StreamID)
	if err != nil || stored == nil || stored.Reconciliation == nil || stored.ReconcileAt == nil || stored.ReconcileAt.After(m.now()) {
		return read, false, err
	}
	read.saved, read.next, read.due = *stored.Reconciliation, *stored.Reconciliation, *stored.ReconcileAt
	row, err := readConnection(ctx, s, target.ConnectionID, nil)
	if err != nil || !SyncsOrders(row, true) || read.saved.From.IsZero() {
		return read, false, err
	}
	read.binding, err = m.GetAccountBinding(ctx, s, target.ConnectionID, true)
	if err != nil {
		return read, false, err
	}
	streams := providerfeatures.ReconciledOrderStreams(read.binding.definition)
	index := slices.IndexFunc(streams, func(stream *v1.ImportStream) bool { return stream.GetId() == target.StreamID })
	if index < 0 {
		return read, false, nil
	}
	read.stream = streams[index]
	subscriptions, err := m.openTopicSubscriptions(row)
	if err != nil {
		return read, false, err
	}
	read.live = subscriptions[read.stream.GetLiveTopicId()]
	if !SyncsOrders(row, read.live.Active) {
		return read, false, nil
	}
	if read.next.Until.IsZero() {
		read.next.Until = m.now().UTC().Add(-reconciliationDelay).Truncate(time.Second)
		settings := streamState(stored).Settings
		read.next.SyncMode, read.next.Parameters = settings.SyncMode, settings.Parameters
		if read.next.SyncMode == "" && len(read.stream.GetSyncModes()) != 0 {
			read.next.SyncMode = read.stream.GetSyncModes()[0]
		}
	}
	return read, read.next.From.Before(read.next.Until), nil
}

// readWindow reads the page at the read's position, outside any transaction, and prepares its
// effects.
func (m *Module) readWindow(ctx context.Context, read *reconciliationRead, prepare PrepareImportEffects) (*v1.ReadImportPageResponse, func(context.Context, *ent.Scoped, *importstream.Progress) error, error) {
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
	apply, err := prepare(ctx, read.binding, importstream.Settings{SyncMode: next.SyncMode, Parameters: next.Parameters}, page)
	return page, apply, err
}

// commitReconciliation commits a page's records and position together, and moves the window once it
// is read whole. A page read before the Connection, its subscription or the window changed is
// dropped.
func (m *Module) commitReconciliation(ctx context.Context, s *ent.Scoped, read reconciliationRead, page *v1.ReadImportPageResponse,
	apply func(context.Context, *ent.Scoped, *importstream.Progress) error,
) (complete bool, err error) {
	id, streamID, binding := read.target.ConnectionID, read.target.StreamID, read.binding
	err = m.bus.WithinWorkspaceLockTx(ctx, s, func(lock *ent.WorkspaceLocked, _ events.Publisher) error {
		ts := lock.Scope()
		current, err := readConnection(ctx, ts, id, nil)
		if errors.Is(err, ErrNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
		held, err := importHeld(ctx, ts, current)
		if err != nil {
			return err
		}
		subscriptions, err := m.openTopicSubscriptions(current)
		if err != nil {
			return err
		}
		windows, err := reconciliations(ctx, ts, id)
		if err != nil {
			return err
		}
		fresh, reconciled := windows[streamID]
		live := subscriptions[read.stream.GetLiveTopicId()]
		if held || live.Key != read.live.Key || !SyncsOrders(current, live.Active) ||
			binding.ProviderID != current.ProviderID || int64(binding.Version) != int64(current.SettingsVersion) ||
			binding.sealed != current.AuthorizationEncrypted || !reconciled || !sameReconciliation(read.saved, fresh) {
			return nil
		}
		var counts importstream.Progress
		if err := apply(ctx, ts, &counts); err != nil {
			return err
		}
		next, due := read.next, read.due
		next.Checkpoint, next.Failures = page.GetCheckpoint(), 0
		if complete = page.GetComplete(); complete {
			// Due again at the next sweep.
			next, due = importstream.Reconciliation{Topic: next.Topic, From: next.Until.Add(-reconciliationDelay)}, m.now()
		}
		if err := writeReconciliation(ctx, ts, id, streamID, &next, due); err != nil {
			return err
		}
		return ts.Connection().UpdateOneID(id).SetLastStoreSyncAt(m.now()).Exec(ctx)
	})
	return complete, err
}

// failReconciliation puts off a window whose page was not read, for longer with every failure in a
// row, and ends the job: a job waiting to try again would hold up a Member's import of the stream.
func (m *Module) failReconciliation(ctx context.Context, s *ent.Scoped, read reconciliationRead, cause error) (bool, jobrun.Outcome) {
	if errors.Is(ctx.Err(), context.Canceled) {
		return true, jobrun.Outcome{Err: cause}
	}
	id, streamID := read.target.ConnectionID, read.target.StreamID
	err := m.bus.WithinWorkspaceLockTx(ctx, s, func(lock *ent.WorkspaceLocked, _ events.Publisher) error {
		ts := lock.Scope()
		windows, err := reconciliations(ctx, ts, id)
		if err != nil {
			return err
		}
		window, reconciled := windows[streamID]
		if !reconciled || !sameReconciliation(read.saved, window) {
			return nil
		}
		window.Failures++
		wait := min(importRetryDelay<<min(window.Failures-1, importFailureLimit), importRetryCeiling)
		return writeReconciliation(ctx, ts, id, streamID, &window, m.now().Add(wait))
	})
	if err != nil {
		return true, jobrun.Outcome{Err: err}
	}
	return true, jobrun.Outcome{Cancel: cause}
}

func sameReconciliation(a, b importstream.Reconciliation) bool {
	return a.Topic == b.Topic && a.From.Equal(b.From) && a.Until.Equal(b.Until) &&
		a.SyncMode == b.SyncMode && maps.Equal(a.Parameters, b.Parameters) && bytes.Equal(a.Checkpoint, b.Checkpoint)
}
