package connections

import (
	"bytes"
	"context"
	"errors"
	"maps"
	"time"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventrecording"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/domain/sending/providerfeatures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/importstream"
	"github.com/getsphericon/sphericon/internal/vocabulary/orderorigin"
)

var errOrderImportUnavailable = validation.Unavailable("order import: provider unavailable", i18n.ErrorsOrderImportUnavailable)

type OrderImportProgress struct {
	Progress   importstream.Progress
	SyncMode   string
	Parameters map[string]string
}

func (m *Module) ReadOrderImportProgress(ctx context.Context, s *ent.Scoped, id int64, streamID string) (OrderImportProgress, error) {
	_, state, err := m.readImportStream(ctx, s, id, streamID)
	if err != nil {
		return OrderImportProgress{}, err
	}
	return OrderImportProgress{Progress: state.Progress, SyncMode: state.Settings.SyncMode, Parameters: state.Settings.Parameters}, nil
}

// OrderSync records orders through the same account and stream access as other imports.
type OrderSync struct {
	accounts  *Module
	recording *eventrecording.Module
}

func NewOrderSync(accounts *Module, recording *eventrecording.Module) *OrderSync {
	return &OrderSync{accounts: accounts, recording: recording}
}

func (m *OrderSync) RunOrderImport(ctx context.Context, s *ent.Scoped, run ImportRun, options ImportOptions) (OrderImportProgress, error) {
	_, err := m.accounts.runImportPage(ctx, s, ImportPageInput{
		Run: run, Reader: v1.ImportReader_IMPORT_READER_ORDERS, Prepare: m.prepareImport,
	}, &importstream.Settings{SyncMode: options.SyncMode, Parameters: options.Parameters})
	if err != nil {
		return OrderImportProgress{}, err
	}
	return m.accounts.ReadOrderImportProgress(ctx, s, run.Target.ConnectionID, run.Target.StreamID)
}

// PrepareImport applies the pages of historical orders.
func (m *OrderSync) PrepareImport() PrepareImportEffects { return m.prepareImport }

// prepareImport applies a page of historical orders (PrepareImportEffects).
func (m *OrderSync) prepareImport(_ context.Context, binding AccountBinding, _ importstream.Settings, page *v1.ReadImportPageResponse) (func(context.Context, *ent.Scoped, *importstream.Progress) error, error) {
	return func(ctx context.Context, ts *ent.Scoped, progress *importstream.Progress) error {
		if err := m.recordOrderPage(ctx, ts, binding, page, nil); err != nil {
			return err
		}
		progress.Processed += int64(len(page.GetOperations()))
		return nil
	}, nil
}

func (m *OrderSync) recordOrderPage(ctx context.Context, ts *ent.Scoped, binding AccountBinding, page *v1.ReadImportPageResponse, liveSince *time.Time) error {
	source := orderorigin.Origin{System: string(binding.ProviderID), Store: binding.AccountID}
	for _, operation := range page.GetOperations() {
		order := operation.GetEvent().GetOrder()
		if order == nil {
			return errOrderImportUnavailable
		}
		_, err := m.recording.RecordProviderOrderIn(ctx, ts, eventrecording.ProviderOrder{
			Origin: source, Order: order, Historical: liveSince == nil, LiveSince: liveSince,
			Delivery: eventrecording.BusinessEvent{Operation: operation.GetEvent(), ReceivedAt: m.accounts.now()},
		})
		switch {
		case err == nil:
		case errors.Is(err, orders.ErrConflictingFact):
			// Each read converges on the existing financial fact. A conflicting direct delivery is settled by a Member.
		case errors.Is(err, events.ErrRejected):
			return errOrderImportUnavailable
		default:
			return err
		}
	}
	return nil
}

const reconciliationDelay = 2 * time.Minute

// ReconcileOrders recovers one page per linked stream. Each stream advances with its accepted
// facts, independently of the Member's historical import and other streams.
func (m *OrderSync) ReconcileOrders(ctx context.Context, s *ent.Scoped, id int64) error {
	row, err := readConnection(ctx, s, id, nil)
	if errors.Is(err, ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	windows, err := reconciliations(ctx, s, id)
	if err != nil {
		return err
	}
	if !SyncsOrders(row, len(windows) != 0) {
		return nil
	}
	binding, err := m.accounts.GetAccountBinding(ctx, s, id, true)
	if err != nil {
		return err
	}
	subscriptions, err := topicRows(ctx, s, id)
	if err != nil {
		return err
	}
	var result error
	for _, stream := range providerfeatures.ReconciledOrderStreams(binding.definition) {
		live := subscriptions[stream.GetLiveTopicId()]
		saved := windows[stream.GetId()]
		if live == nil || !live.Active || saved.From.IsZero() {
			continue
		}
		if err := m.reconcileOrderStream(ctx, s, reconciliationRead{connectionID: id, binding: binding, stream: stream, live: live, saved: saved}); err != nil {
			result = errors.Join(result, err)
		}
	}
	return result
}

// reconciliationRead is one stream's next page: what it is read with, checked again before it is applied.
type reconciliationRead struct {
	connectionID int64
	binding      AccountBinding
	stream       *v1.ImportStream
	live         *ent.ConnectionTopicSubscription
	saved        importstream.Reconciliation
}

func (m *OrderSync) reconcileOrderStream(ctx context.Context, s *ent.Scoped, read reconciliationRead) error {
	id, binding, stream, live, saved := read.connectionID, read.binding, read.stream, read.live, read.saved
	streamID := stream.GetId()
	next := saved
	if next.Until.IsZero() {
		next.Until = m.accounts.now().UTC().Add(-reconciliationDelay).Truncate(time.Second)
		state, err := readStreamState(ctx, s, id, streamID)
		if err != nil {
			return err
		}
		settings := state.Settings
		next.SyncMode, next.Parameters = settings.SyncMode, settings.Parameters
		if next.SyncMode == "" && len(stream.GetSyncModes()) != 0 {
			next.SyncMode = stream.GetSyncModes()[0]
		}
	}
	if !next.From.Before(next.Until) {
		return nil
	}
	if err := providercatalog.ValidateImportStream(stream, v1.ImportReader_IMPORT_READER_ORDERS, next.SyncMode, next.Parameters); err != nil {
		return err
	}
	window := &v1.ImportReadWindow{
		UpdatedFrom: next.From.Format(time.RFC3339Nano), UpdatedUntil: next.Until.Format(time.RFC3339Nano),
	}
	page, err := m.accounts.readImportPage(ctx, binding, streamID, ImportOptions{SyncMode: next.SyncMode, Parameters: next.Parameters}, next.Checkpoint, window)
	if err != nil {
		return err
	}
	return m.accounts.bus.WithinWorkspaceLockTx(ctx, s, func(l *ent.WorkspaceLocked, _ events.Publisher) error {
		ts := l.Scope()
		current, err := readConnection(ctx, ts, id, nil)
		if errors.Is(err, ErrNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
		subscriptions, err := topicRows(ctx, ts, id)
		if err != nil {
			return err
		}
		windows, err := reconciliations(ctx, ts, id)
		if err != nil {
			return err
		}
		fresh, reconciled := windows[streamID]
		freshLive := subscriptions[stream.GetLiveTopicId()]
		if freshLive == nil || freshLive.ID != live.ID || !SyncsOrders(current, freshLive.Active) ||
			binding.ProviderID != current.ProviderID || int64(binding.Version) != int64(current.SettingsVersion) ||
			binding.sealed != current.AuthorizationEncrypted || !reconciled || !sameReconciliation(saved, fresh) {
			return nil
		}
		if err := m.recordOrderPage(ctx, ts, binding, page, &live.RegisteredAt); err != nil {
			return err
		}
		next.Checkpoint = page.GetCheckpoint()
		if page.GetComplete() {
			// Overlap one visibility window so a recently indexed change cannot fall in the gap.
			next = importstream.Reconciliation{Topic: saved.Topic, From: next.Until.Add(-reconciliationDelay)}
		}
		if err := writeReconciliation(ctx, ts, id, streamID, &next); err != nil {
			return err
		}
		return ts.Connection().UpdateOneID(id).SetLastStoreSyncAt(m.accounts.now()).Exec(ctx)
	})
}

func sameReconciliation(a, b importstream.Reconciliation) bool {
	return a.Topic == b.Topic && a.From.Equal(b.From) && a.Until.Equal(b.Until) &&
		a.SyncMode == b.SyncMode && maps.Equal(a.Parameters, b.Parameters) && bytes.Equal(a.Checkpoint, b.Checkpoint)
}
