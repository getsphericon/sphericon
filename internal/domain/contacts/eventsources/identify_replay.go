package eventsources

import (
	"context"
	"crypto/sha256"
	"fmt"

	"github.com/getsphericon/sphericon/ent/eventsourceidentify"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/eventintake"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/drain"
)

// identifyRetention is the window of every receipt (ADR 0326, ADR 0215), not the seven days of ADR 0295.
const identifyRetention = events.ReceiptLifetime

// Identified reports whether a successful Identify still protects its message ID. A fast check
// before DNS can skip work on ordinary retries. ClaimIdentifyIn decides concurrent deliveries.
func (m *Module) Identified(ctx context.Context, s *scoped.Scoped, inputID int64, messageID string) (bool, error) {
	hash := sha256.Sum256([]byte(messageID))
	return s.EventSourceIdentify().Query().Where(
		eventsourceidentify.EventSourceInputID(inputID),
		eventsourceidentify.MessageIDHash(hash[:]),
		eventsourceidentify.CreatedAtGT(m.now().Add(-identifyRetention)),
	).Exist(ctx)
}

// ClaimIdentifyIn reserves the ID in the same transaction that applies the Identify. Concurrent
// inserts wait for the unique key, so a rolled-back claim lets the next delivery apply. The delete
// makes expired IDs reusable even before the scheduled prune.
func (m *Module) ClaimIdentifyIn(ctx context.Context, s *scoped.Scoped, inputID int64, messageID string) (bool, error) {
	if err := eventintake.CheckSourceMessageID(messageID); err != nil {
		return false, err
	}
	hash := sha256.Sum256([]byte(messageID))
	now := m.now()
	_, err := s.EventSourceIdentify().Delete().Where(
		eventsourceidentify.EventSourceInputID(inputID),
		eventsourceidentify.MessageIDHash(hash[:]),
		eventsourceidentify.CreatedAtLTE(now.Add(-identifyRetention)),
	).Exec(ctx)
	if err != nil {
		return false, fmt.Errorf("eventsources: remove expired Identify receipt: %w", err)
	}
	_, err = s.EventSourceIdentify().Create().
		SetEventSourceInputID(inputID).
		SetMessageIDHash(hash[:]).
		SetCreatedAt(now).
		OnConflictColumns(eventsourceidentify.FieldWorkspaceID, eventsourceidentify.FieldEventSourceInputID, eventsourceidentify.FieldMessageIDHash).
		DoNothing().
		ID(ctx)
	return db.Inserted(err)
}

// PruneIdentifies removes expired replay protection across Workspaces in bounded batches.
func (m *Module) PruneIdentifies(ctx context.Context) (int, error) {
	expired := eventsourceidentify.CreatedAtLTE(m.now().Add(-identifyRetention))
	total, err := drain.Batches(drain.Size, func() (int, error) {
		return m.unscoped.EventSourceIdentify.Delete().Where(
			db.BatchBy(drain.Size, eventsourceidentify.FieldCreatedAt, expired),
		).Exec(ctx)
	})
	if err != nil {
		return total, fmt.Errorf("eventsources: prune expired Identify receipts: %w", err)
	}
	return total, nil
}
