package eventsources

import (
	"context"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/eventsourcekey"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

const rotationOverlap = 24 * time.Hour

var (
	errRotationInProgress = validation.Conflict("eventsources: rotation is in progress", i18n.ErrorsEventSourceRotationInProgress)
	errNoKeyToRotate      = validation.Conflict("eventsources: no active key to rotate", i18n.ErrorsEventSourceNoKeyToRotate)
)

// PreviousKey holds safe metadata about a Key during the rotation overlap.
type PreviousKey struct {
	Prefix     string
	IssuedAt   time.Time
	ExpiresAt  time.Time
	LastUsedAt *time.Time
}

func previousKey(input *ent.EventSourceInput) *PreviousKey {
	if len(input.Edges.Keys) < 2 {
		return nil
	}
	row := input.Edges.Keys[1]
	return &PreviousKey{
		Prefix: row.Prefix, IssuedAt: row.IssuedAt, ExpiresAt: *row.ExpiresAt, LastUsedAt: row.LastUsedAt,
	}
}

// RotateKey issues a replacement and schedules expiry of its predecessor in the same transaction.
func (m *Module) RotateKey(ctx context.Context, s *ent.Scoped, platform Platform, inputID int64) (Issued, error) {
	var out Issued
	err := m.bus.WithinWorkspaceLockTx(ctx, s, func(l *ent.WorkspaceLocked, _ events.Publisher) error {
		ts := l.Scope()
		return constraints.Write(ctx, ts, func() error {
			now := m.now().Truncate(time.Microsecond)
			input, err := findInput(ctx, ts, platform, inputID, now)
			if err != nil {
				return err
			}
			if input.ArchivedAt != nil {
				return ErrNotFound
			}
			keys := input.Edges.Keys
			if len(keys) == 0 {
				return errNoKeyToRotate
			}
			if len(keys) > 1 {
				return errRotationInProgress
			}
			// A completed rotation can leave an expired predecessor in storage.
			// Removing it here keeps the Key set bounded across rotations.
			if _, err := ts.EventSourceKey().Delete().
				Where(eventsourcekey.EventSourceInputID(input.ID), eventsourcekey.ExpiresAtLTE(now)).Exec(ctx); err != nil {
				return err
			}
			old := keys[0]
			expiresAt := now.Add(rotationOverlap)
			if err := ts.EventSourceKey().UpdateOneID(old.ID).SetExpiresAt(expiresAt).Exec(ctx); err != nil {
				return err
			}
			out, err = issueIn(ctx, ts, input, now)
			if err != nil {
				return err
			}
			out.Source.PreviousKey = &PreviousKey{
				Prefix: old.Prefix, IssuedAt: old.IssuedAt, ExpiresAt: expiresAt, LastUsedAt: old.LastUsedAt,
			}
			return nil
		})
	})
	return out, err
}

// RetirePreviousKey invalidates only the previous Key. Repeating it after expiry or retirement is safe.
func (m *Module) RetirePreviousKey(ctx context.Context, s *ent.Scoped, platform Platform, inputID int64) error {
	return m.bus.WithinWorkspaceLockTx(ctx, s, func(l *ent.WorkspaceLocked, _ events.Publisher) error {
		ts := l.Scope()
		input, err := findInput(ctx, ts, platform, inputID, m.now())
		if err != nil {
			return err
		}
		_, err = ts.EventSourceKey().Delete().
			Where(eventsourcekey.EventSourceInputID(input.ID), eventsourcekey.ExpiresAtNotNil()).Exec(ctx)
		return err
	})
}
