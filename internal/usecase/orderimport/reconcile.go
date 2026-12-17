package orderimport

import (
	"context"
	"errors"
	"time"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/infra/events"
)

const reconciliationDelay = 2 * time.Minute

type reconciliationWindow struct {
	from, until time.Time
	cursor      string
}

func window(row *ent.Connection) reconciliationWindow {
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

// Reconcile recovers one page of paid orders, using the subscription start to distinguish historical orders. Its window and cursor are
// independent of the Member's historical import. Both reads converge on the same Order identity.
func (u *UseCase) Reconcile(ctx context.Context, s *ent.Scoped, id int64) error {
	account, err := u.connections.OrderImport(ctx, s, id)
	if errors.Is(err, connections.ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	row := account.Row
	if row.Paused || row.OrderSubscriptionState != connection.OrderSubscriptionStateActive || row.AuthorizationEncrypted == "" {
		return nil
	}
	saved := window(row)
	from := saved.from
	if from.IsZero() {
		from = row.CreatedAt
	}
	until := saved.until
	if until.IsZero() {
		until = u.now().UTC().Add(-reconciliationDelay).Truncate(time.Second)
	}
	if !from.Before(until) {
		return nil
	}
	authorization, err := u.connections.AuthorizeShopify(ctx, s, id)
	if err != nil {
		return err
	}
	page, err := u.readPage(ctx, &v1.ListOrdersRequest{
		ProviderId: row.ProviderID, SettingsVersion: account.SettingsVersion, Account: authorization["shop"],
		AccessToken: authorization["accessToken"], PageToken: saved.cursor,
		UpdatedAfter: from.Format(time.RFC3339Nano), UpdatedBefore: until.Format(time.RFC3339Nano),
	})
	if err != nil {
		return err
	}
	if !page.GetUpdatedWindowApplied() {
		// An older remote executor would otherwise silently read the wrong window.
		return errUnavailable
	}
	return u.bus.WithinWorkspaceLockTx(ctx, s, func(l *ent.WorkspaceLocked, _ events.Publisher) error {
		ts := l.Scope()
		fresh, err := u.connections.OrderImport(ctx, ts, id)
		if errors.Is(err, connections.ErrNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
		current := fresh.Row
		if current.Paused || current.OrderSubscriptionState != connection.OrderSubscriptionStateActive || current.AuthorizationEncrypted == "" ||
			row.SettingsVersion != current.SettingsVersion || !saved.matches(window(current)) {
			return nil
		}
		if err := u.recordPage(ctx, ts, current, page, current.OrderSubscriptionSince); err != nil {
			return err
		}
		if next := page.GetNextPageToken(); next != "" {
			return u.connections.SaveOrderReconciliationIn(ctx, l, id, connections.OrderReconciliationCheckpoint{From: from, Until: &until, Cursor: next})
		}
		// Overlap one visibility window so a recently indexed change cannot fall in the gap.
		return u.connections.SaveOrderReconciliationIn(ctx, l, id, connections.OrderReconciliationCheckpoint{From: until.Add(-reconciliationDelay)})
	})
}
