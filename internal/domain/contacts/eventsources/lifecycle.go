package eventsources

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/eventsource"
	"github.com/getsphericon/sphericon/ent/eventsourceinput"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
)

func onPlatform(platform Platform) predicate.EventSourceInput {
	return eventsourceinput.HasEventSourceWith(eventsource.Platform(platform))
}

// SetEnabled changes admission of new deliveries without changing any credential.
func (m *Module) SetEnabled(ctx context.Context, s *ent.Scoped, platform Platform, inputID int64, enabled bool) error {
	return m.bus.WithinWorkspaceLockTx(ctx, s, func(l *ent.WorkspaceLocked, _ events.Publisher) error {
		err := l.Scope().EventSourceInput().UpdateOneID(inputID).
			Where(onPlatform(platform), eventsourceinput.ArchivedAtIsNil()).SetEnabled(enabled).Exec(ctx)
		if !ent.IsNotFound(err) {
			return err
		}
		archived, err := l.Scope().EventSourceInput().QueryArchived().Where(eventsourceinput.ID(inputID), onPlatform(platform)).Exist(ctx)
		if err != nil {
			return err
		}
		if archived {
			return errArchived
		}
		return ErrNotFound
	})
}

// Archive removes the input from use and revokes all its Keys in the same transaction.
func (m *Module) Archive(ctx context.Context, s *ent.Scoped, platform Platform, inputID int64) error {
	return m.bus.WithinWorkspaceLockTx(ctx, s, func(l *ent.WorkspaceLocked, _ events.Publisher) error {
		ts := l.Scope()
		if err := ts.EventSourceInput().Archive(ctx, inputID, m.now(), onPlatform(platform)); err != nil {
			return db.NotFoundAs(err, ErrNotFound)
		}
		return revokeIn(ctx, ts, inputID)
	})
}

// Unarchive restores the input and its history. A new Key must be issued separately.
func (m *Module) Unarchive(ctx context.Context, s *ent.Scoped, platform Platform, inputID int64) error {
	return m.bus.WithinWorkspaceLockTx(ctx, s, func(l *ent.WorkspaceLocked, _ events.Publisher) error {
		inputs := l.Scope().EventSourceInput()
		found, err := inputs.QueryWithArchived().Where(eventsourceinput.ID(inputID), onPlatform(platform)).Exist(ctx)
		if err != nil {
			return err
		}
		if !found {
			return ErrNotFound
		}
		err = inputs.Unarchive(ctx, inputID)
		return db.NotFoundAs(err, ErrNotFound)
	})
}
