// Package orderimport imports paid order history through the shared Order intake.
package orderimport

import (
	"context"
	"errors"
	"time"

	providerexec "github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventrecording"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/orderorigin"
)

var (
	errUnavailable = validation.Unavailable("order import: provider unavailable", i18n.ErrorsOrderImportUnavailable)
	errAccess      = validation.Unprocessable("order import: order access refused", i18n.ErrorsOrderImportAccess)
)

type UseCase struct {
	connections *connections.Module
	recording   *eventrecording.Module
	executor    providerexec.Executor
	bus         *events.Bus
	now         func() time.Time
}

func New(accounts *connections.Module, recording *eventrecording.Module, executor providerexec.Executor, bus *events.Bus, now func() time.Time) *UseCase {
	return &UseCase{connections: accounts, recording: recording, executor: executor, bus: bus, now: now}
}

type Progress struct {
	Started, Complete bool
	Processed         int64
}

func progress(c connections.OrderImportCheckpoint) Progress {
	return Progress{Started: c.Started(), Complete: c.Complete(), Processed: c.Processed}
}

func (u *UseCase) Progress(ctx context.Context, s *ent.Scoped, id int64) (Progress, error) {
	account, err := u.connections.OrderImport(ctx, s, id)
	return progress(account.Checkpoint), err
}

func (u *UseCase) Run(ctx context.Context, s *ent.Scoped, id int64) (Progress, error) {
	account, err := u.connections.OrderImport(ctx, s, id)
	row, checkpoint := account.Row, account.Checkpoint
	if err != nil || checkpoint.Complete() {
		return progress(checkpoint), err
	}
	authorization, err := u.connections.AuthorizeShopify(ctx, s, id)
	if err != nil {
		return Progress{}, err
	}
	before := checkpoint.Before
	if before.IsZero() {
		before = historicalCutoff(row, u.now())
	}
	page, err := u.readPage(ctx, &v1.ListOrdersRequest{
		ProviderId: string(row.ProviderID), SettingsVersion: account.SettingsVersion,
		Account: authorization["shop"], AccessToken: authorization["accessToken"],
		PageToken: checkpoint.Cursor, Before: before.Format(time.RFC3339Nano),
	})
	if err != nil {
		return Progress{}, err
	}
	next := page.GetNextPageToken()

	var result Progress
	err = u.bus.WithinWorkspaceLockTx(ctx, s, func(l *ent.WorkspaceLocked, _ events.Publisher) error {
		ts := l.Scope()
		fresh, err := u.connections.OrderImport(ctx, ts, id)
		if err != nil {
			return err
		}
		current, saved := fresh.Row, fresh.Checkpoint
		if current.Paused || current.AuthorizationEncrypted == "" {
			return errAccess
		}
		if current.SettingsVersion != row.SettingsVersion {
			return errUnavailable
		}
		if !saved.Before.Equal(checkpoint.Before) || saved.Cursor != checkpoint.Cursor || saved.Processed != checkpoint.Processed {
			// Another request committed the page while this one was reading it.
			result = progress(saved)
			return nil
		}
		if checkpoint.Before.IsZero() && current.OrderSubscriptionSince != nil && before.After(*current.OrderSubscriptionSince) {
			// The subscription started while Shopify was reading the first history page.
			// Read again with the new boundary so the import cannot claim a live order.
			return errUnavailable
		}
		if err := u.recordPage(ctx, ts, current, page, nil); err != nil {
			return err
		}
		saved = connections.OrderImportCheckpoint{Before: before, Cursor: next, Processed: saved.Processed + int64(len(page.GetOrders()))}
		result = progress(saved)
		return u.connections.SaveOrderImportIn(ctx, l, id, saved)
	})
	return result, err
}

func (u *UseCase) readPage(ctx context.Context, request *v1.ListOrdersRequest) (*v1.ListOrdersResponse, error) {
	reader, ok := u.executor.(providerexec.OrderReader)
	if !ok {
		return nil, errUnavailable
	}
	page, err := reader.ListOrders(ctx, request)
	if err != nil || page == nil {
		return nil, errUnavailable
	}
	switch page.GetIssue() {
	case v1.CheckIssue_CHECK_ISSUE_UNSPECIFIED:
	case v1.CheckIssue_CHECK_ISSUE_INVALID_CREDENTIALS, v1.CheckIssue_CHECK_ISSUE_PERMISSION_DENIED:
		return nil, errAccess
	default:
		return nil, errUnavailable
	}
	next := page.GetNextPageToken()
	if len(next) > 8192 || (next != "" && next == request.GetPageToken()) {
		return nil, errUnavailable
	}
	return page, nil
}

func (u *UseCase) recordPage(ctx context.Context, ts *ent.Scoped, row *ent.Connection, page *v1.ListOrdersResponse, liveSince *time.Time) error {
	source := orderorigin.Origin{System: string(row.ProviderID), Store: *row.ExternalAccount}
	for _, order := range page.GetOrders() {
		err := u.recording.RecordProviderOrderIn(ctx, ts, eventrecording.ProviderOrder{
			Origin: source, Order: order, Backfill: liveSince == nil, LiveSince: liveSince,
		})
		switch {
		case err == nil:
		case errors.Is(err, orders.ErrConflictingFact):
			if err := u.connections.NoteOrderConflictIn(ctx, ts, row.ID, u.now()); err != nil {
				return err
			}
		case errors.Is(err, events.ErrRejected):
			return errUnavailable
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
