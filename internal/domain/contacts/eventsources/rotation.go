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
	ID         int64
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
		ID: row.ID, Prefix: row.Prefix, IssuedAt: row.IssuedAt, ExpiresAt: *row.ExpiresAt, LastUsedAt: row.LastUsedAt,
	}
}

// RotateKey issues a replacement and schedules expiry of its predecessor in the same transaction.
func (m *Module) RotateKey(ctx context.Context, s *ent.Scoped, inputID int64) (Issued, error) {
	var out Issued
	err := m.bus.WithinWorkspaceLockTx(ctx, s, func(l *ent.WorkspaceLocked, _ events.Publisher) error {
		ts := l.Scope()
		return constraints.Write(ctx, ts, func() error {
			now := m.now().Truncate(time.Microsecond)
			input, err := findInput(ctx, ts, inputID, now)
			if err != nil {
				return err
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
				ID: old.ID, Prefix: old.Prefix, IssuedAt: old.IssuedAt, ExpiresAt: expiresAt, LastUsedAt: old.LastUsedAt,
			}
			return nil
		})
	})
	return out, err
}

// KeyView is the safe metadata of one valid Key of an input.
type KeyView struct {
	ID         int64
	Prefix     string
	IssuedAt   time.Time
	ExpiresAt  *time.Time
	LastUsedAt *time.Time
}

// Keys lists an input's valid Keys: the current one, then a rotation's predecessor with the end of its overlap.
func (m *Module) Keys(ctx context.Context, s *ent.Scoped, inputID int64) ([]KeyView, error) {
	input, err := findInput(ctx, s, inputID, m.now())
	if err != nil {
		return nil, err
	}
	out := make([]KeyView, 0, len(input.Edges.Keys))
	for _, row := range input.Edges.Keys {
		out = append(out, KeyView{ID: row.ID, Prefix: row.Prefix, IssuedAt: row.IssuedAt, ExpiresAt: row.ExpiresAt, LastUsedAt: row.LastUsedAt})
	}
	return out, nil
}

// RetireKey invalidates one Key of the input; a Key it does not hold is not found.
func (m *Module) RetireKey(ctx context.Context, s *ent.Scoped, inputID, keyID int64) error {
	return m.bus.WithinWorkspaceLockTx(ctx, s, func(l *ent.WorkspaceLocked, _ events.Publisher) error {
		ts := l.Scope()
		input, err := findInput(ctx, ts, inputID, m.now())
		if err != nil {
			return err
		}
		n, err := ts.EventSourceKey().Delete().
			Where(eventsourcekey.EventSourceInputID(input.ID), eventsourcekey.ID(keyID)).Exec(ctx)
		if err != nil {
			return err
		}
		if n == 0 {
			return ErrNotFound
		}
		return nil
	})
}
