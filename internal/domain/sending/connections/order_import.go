package connections

import (
	"context"
	"errors"
	"slices"
	"time"

	providerexec "github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventrecording"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/orderorigin"
)

var (
	errOrderImportUnavailable = validation.Unavailable("order import: provider unavailable", i18n.ErrorsOrderImportUnavailable)
	errOrderImportAccess      = validation.Conflict("order import: order access refused", i18n.ErrorsOrderImportAccess)
)

// OrderImportCheckpoint identifies the last committed page of a historical import.
type OrderImportCheckpoint struct {
	Before    time.Time
	Cursor    string
	Processed int64
}

func (c OrderImportCheckpoint) Started() bool  { return !c.Before.IsZero() }
func (c OrderImportCheckpoint) Complete() bool { return c.Started() && c.Cursor == "" }

type OrderImportConnection struct {
	Row             *ent.Connection
	SettingsVersion uint32
	Checkpoint      OrderImportCheckpoint
}

func (m *Module) OrderImport(ctx context.Context, s *ent.Scoped, id int64) (OrderImportConnection, error) {
	row, err := readOAuthAccount(ctx, s, id)
	if err != nil {
		return OrderImportConnection{}, err
	}
	version := row.SettingsVersion
	if version <= 0 {
		return OrderImportConnection{}, errSettingsChanged
	}
	checkpoint := OrderImportCheckpoint{Cursor: row.OrderImportCursor, Processed: row.OrderImportProcessed}
	if row.OrderImportBefore != nil {
		checkpoint.Before = *row.OrderImportBefore
	}
	return OrderImportConnection{Row: row, SettingsVersion: narrow.Uint32(int64(version)), Checkpoint: checkpoint}, nil
}

// OrderSync reads orders from stores, records their events and advances the store's checkpoints.
type OrderSync struct {
	accounts  *Module
	recording *eventrecording.Module
	executor  providerexec.Executor
}

func NewOrderSync(accounts *Module, recording *eventrecording.Module, executor providerexec.Executor) *OrderSync {
	return &OrderSync{accounts: accounts, recording: recording, executor: executor}
}

// saveOrderImportIn commits the checkpoint with the accepted order facts while the caller holds the Workspace lock.
func (m *OrderSync) saveOrderImportIn(ctx context.Context, l *ent.WorkspaceLocked, id int64, checkpoint OrderImportCheckpoint) error {
	return l.Scope().Connection().UpdateOneID(id).
		SetOrderImportBefore(checkpoint.Before).
		SetOrderImportCursor(checkpoint.Cursor).
		SetOrderImportProcessed(checkpoint.Processed).
		SetLastStoreSyncAt(m.accounts.now()).
		Exec(ctx)
}

type OrderReconciliationCheckpoint struct {
	From   time.Time
	Until  *time.Time
	Cursor string
}

// saveOrderReconciliationIn advances the store's reconciliation checkpoint with its accepted facts.
func (m *OrderSync) saveOrderReconciliationIn(ctx context.Context, l *ent.WorkspaceLocked, id int64, checkpoint OrderReconciliationCheckpoint) error {
	update := l.Scope().Connection().UpdateOneID(id).SetOrderReconcileFrom(checkpoint.From).SetLastStoreSyncAt(m.accounts.now())
	if checkpoint.Until == nil {
		return update.ClearOrderReconcileUntil().ClearOrderReconcileCursor().Exec(ctx)
	}
	return update.SetOrderReconcileUntil(*checkpoint.Until).SetOrderReconcileCursor(checkpoint.Cursor).Exec(ctx)
}

type OrderImportProgress struct {
	Started, Complete bool
	Processed         int64
}

func orderImportProgress(c OrderImportCheckpoint) OrderImportProgress {
	return OrderImportProgress{Started: c.Started(), Complete: c.Complete(), Processed: c.Processed}
}

func (m *Module) ReadOrderImportProgress(ctx context.Context, s *ent.Scoped, id int64) (OrderImportProgress, error) {
	account, err := m.OrderImport(ctx, s, id)
	return orderImportProgress(account.Checkpoint), err
}

func (m *OrderSync) RunOrderImport(ctx context.Context, s *ent.Scoped, id int64) (OrderImportProgress, error) {
	account, err := m.accounts.OrderImport(ctx, s, id)
	row, checkpoint := account.Row, account.Checkpoint
	if err != nil || checkpoint.Complete() {
		return orderImportProgress(checkpoint), err
	}
	authorization, err := m.accounts.AuthorizeStoreSync(ctx, s, id)
	if err != nil {
		return OrderImportProgress{}, err
	}
	if authorization.Version != account.SettingsVersion {
		return OrderImportProgress{}, errSettingsChanged
	}
	before := checkpoint.Before
	if before.IsZero() {
		if err := m.accounts.requireStoreCapability(ctx, s, id, v1.Capability_CAPABILITY_COMMERCE_SYNC, ""); err != nil {
			return OrderImportProgress{}, err
		}
		before = historicalCutoff(row, m.accounts.now())
	}
	page, err := m.readOrderPage(ctx, &v1.ListOrdersRequest{
		ProviderId: string(row.ProviderID), SettingsVersion: account.SettingsVersion,
		Account: authorization.Account, AccessToken: authorization.AccessToken,
		PageToken: checkpoint.Cursor, Before: before.Format(time.RFC3339Nano),
	})
	if err != nil {
		return OrderImportProgress{}, err
	}
	next := page.GetNextPageToken()

	var result OrderImportProgress
	err = m.accounts.bus.WithinWorkspaceLockTx(ctx, s, func(l *ent.WorkspaceLocked, _ events.Publisher) error {
		ts := l.Scope()
		fresh, err := m.accounts.OrderImport(ctx, ts, id)
		if err != nil {
			return err
		}
		current, saved := fresh.Row, fresh.Checkpoint
		if current.Paused || current.AuthorizationEncrypted == "" {
			return errOrderImportAccess
		}
		if current.SettingsVersion != row.SettingsVersion {
			return errOrderImportUnavailable
		}
		if !saved.Before.Equal(checkpoint.Before) || saved.Cursor != checkpoint.Cursor || saved.Processed != checkpoint.Processed {
			// Another request committed the page while this one was reading it.
			result = orderImportProgress(saved)
			return nil
		}
		if checkpoint.Before.IsZero() && current.OrderSubscriptionSince != nil && before.After(*current.OrderSubscriptionSince) {
			// The subscription started while the adapter was reading the first history page.
			// Read again with the new boundary so the import cannot claim a live order.
			return errOrderImportUnavailable
		}
		if err := m.recordOrderPage(ctx, ts, current, page, nil); err != nil {
			return err
		}
		saved = OrderImportCheckpoint{Before: before, Cursor: next, Processed: saved.Processed + int64(len(page.GetOrders()))}
		result = orderImportProgress(saved)
		return m.saveOrderImportIn(ctx, l, id, saved)
	})
	return result, err
}

func (m *OrderSync) readOrderPage(ctx context.Context, request *v1.ListOrdersRequest) (*v1.ListOrdersResponse, error) {
	reader, ok := m.executor.(providerexec.OrderReader)
	if !ok {
		return nil, errOrderImportUnavailable
	}
	page, err := reader.ListOrders(ctx, request)
	if err != nil || page == nil {
		return nil, errOrderImportUnavailable
	}
	switch page.GetIssue() {
	case v1.CheckIssue_CHECK_ISSUE_UNSPECIFIED:
	case v1.CheckIssue_CHECK_ISSUE_INVALID_CREDENTIALS, v1.CheckIssue_CHECK_ISSUE_PERMISSION_DENIED:
		return nil, errOrderImportAccess
	default:
		return nil, errOrderImportUnavailable
	}
	next := page.GetNextPageToken()
	if len(next) > 8192 || (next != "" && next == request.GetPageToken()) {
		return nil, errOrderImportUnavailable
	}
	return page, nil
}

func (m *OrderSync) recordOrderPage(ctx context.Context, ts *ent.Scoped, row *ent.Connection, page *v1.ListOrdersResponse, liveSince *time.Time) error {
	source := orderorigin.Origin{System: string(row.ProviderID), Store: *row.ExternalAccount}
	for _, order := range page.GetOrders() {
		err := m.recording.RecordProviderOrderIn(ctx, ts, eventrecording.ProviderOrder{
			Origin: source, Order: order, Backfill: liveSince == nil, LiveSince: liveSince,
		})
		switch {
		case err == nil:
		case errors.Is(err, orders.ErrConflictingFact):
			// A conflicting reconciled order keeps the fact already accepted; only a live delivery is settled by a Member.
		case errors.Is(err, events.ErrRejected):
			return errOrderImportUnavailable
		default:
			return err
		}
	}
	return nil
}

func historicalCutoff(row *ent.Connection, now time.Time) time.Time {
	before := now.UTC().Truncate(time.Second)
	if row.OrderSubscriptionSince != nil && row.OrderSubscriptionSince.Before(before) {
		return *row.OrderSubscriptionSince
	}
	return before
}

const reconciliationDelay = 2 * time.Minute

type reconciliationWindow struct {
	from, until time.Time
	cursor      string
}

func reconciliationWindowOf(row *ent.Connection) reconciliationWindow {
	saved := reconciliationWindow{cursor: row.OrderReconcileCursor}
	if row.OrderReconcileFrom != nil {
		saved.from = *row.OrderReconcileFrom
	}
	if row.OrderReconcileUntil != nil {
		saved.until = *row.OrderReconcileUntil
	}
	return saved
}

func (w reconciliationWindow) matches(other reconciliationWindow) bool {
	return w.cursor == other.cursor && w.from.Equal(other.from) && w.until.Equal(other.until)
}

// ReconcileOrders recovers one page of paid orders, using the subscription start to distinguish historical orders. Its window and cursor are
// independent of the Member's historical import. Both reads converge on the same Order identity.
func (m *OrderSync) ReconcileOrders(ctx context.Context, s *ent.Scoped, id int64) error {
	account, err := m.accounts.OrderImport(ctx, s, id)
	if errors.Is(err, ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	row := account.Row
	if !SyncsOrders(row) {
		return nil
	}
	setup, err := m.accounts.OrderCallbackSetup(ctx, row)
	if err != nil {
		return err
	}
	if !slices.Contains(setup.Manifest.GetCapabilities(), v1.Capability_CAPABILITY_COMMERCE_SYNC) {
		return nil
	}
	saved := reconciliationWindowOf(row)
	from := saved.from
	if from.IsZero() {
		from = row.CreatedAt
	}
	until := saved.until
	if until.IsZero() {
		until = m.accounts.now().UTC().Add(-reconciliationDelay).Truncate(time.Second)
	}
	if !from.Before(until) {
		return nil
	}
	_, authorization, err := m.accounts.currentOAuth(ctx, s, id, true)
	if err != nil {
		return err
	}
	page, err := m.readOrderPage(ctx, &v1.ListOrdersRequest{
		ProviderId: string(row.ProviderID), SettingsVersion: account.SettingsVersion, Account: *row.ExternalAccount,
		AccessToken: authorization.AccessToken, PageToken: saved.cursor,
		UpdatedAfter: from.Format(time.RFC3339Nano), UpdatedBefore: until.Format(time.RFC3339Nano),
	})
	if err != nil {
		return err
	}
	if !page.GetUpdatedWindowApplied() {
		// An older remote executor would otherwise silently read the wrong window.
		return errOrderImportUnavailable
	}
	return m.accounts.bus.WithinWorkspaceLockTx(ctx, s, func(l *ent.WorkspaceLocked, _ events.Publisher) error {
		ts := l.Scope()
		fresh, err := m.accounts.OrderImport(ctx, ts, id)
		if errors.Is(err, ErrNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
		current := fresh.Row
		if !SyncsOrders(current) || row.SettingsVersion != current.SettingsVersion || !saved.matches(reconciliationWindowOf(current)) {
			return nil
		}
		if err := m.recordOrderPage(ctx, ts, current, page, current.OrderSubscriptionSince); err != nil {
			return err
		}
		if next := page.GetNextPageToken(); next != "" {
			return m.saveOrderReconciliationIn(ctx, l, id, OrderReconciliationCheckpoint{From: from, Until: &until, Cursor: next})
		}
		// Overlap one visibility window so a recently indexed change cannot fall in the gap.
		return m.saveOrderReconciliationIn(ctx, l, id, OrderReconciliationCheckpoint{From: until.Add(-reconciliationDelay)})
	})
}
