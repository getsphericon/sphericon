package connections

import (
	"context"
	"errors"
	"time"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventrecording"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/vocabulary/importstream"
	"github.com/getsphericon/sphericon/internal/vocabulary/orderorigin"
)

// OrderSync records orders through the same account and stream access as other imports.
type OrderSync struct {
	accounts  *Module
	recording *eventrecording.Module
}

func NewOrderSync(accounts *Module, recording *eventrecording.Module) *OrderSync {
	return &OrderSync{accounts: accounts, recording: recording}
}

// PrepareImport applies the pages of historical orders.
func (m *OrderSync) PrepareImport() PrepareImportEffects { return m.apply(nil) }

// PrepareReconciliation applies the pages of a reconciliation: what was ordered since liveSince is
// live, what was ordered before is history (ADR 0044).
func (m *OrderSync) PrepareReconciliation(liveSince time.Time) PrepareImportEffects {
	return m.apply(&liveSince)
}

// apply applies the pages of orders, all of them history where liveSince is nil.
func (m *OrderSync) apply(liveSince *time.Time) PrepareImportEffects {
	return func(_ context.Context, binding AccountBinding, _ importstream.Settings, page *v1.ReadImportPageResponse) (func(context.Context, *ent.Scoped, *importstream.Progress) error, error) {
		return func(ctx context.Context, ts *ent.Scoped, progress *importstream.Progress) error {
			if err := m.recordOrderPage(ctx, ts, binding, page, liveSince); err != nil {
				return err
			}
			progress.Processed += int64(len(page.GetOperations()))
			return nil
		}, nil
	}
}

func (m *OrderSync) recordOrderPage(ctx context.Context, ts *ent.Scoped, binding AccountBinding, page *v1.ReadImportPageResponse, liveSince *time.Time) error {
	source := orderorigin.Origin{System: string(binding.ProviderID), Store: binding.AccountID}
	for _, operation := range page.GetOperations() {
		order := operation.GetEvent().GetOrder()
		if order == nil {
			return errRecordsRejected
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
			return errRecordsRejected
		default:
			return err
		}
	}
	return nil
}
