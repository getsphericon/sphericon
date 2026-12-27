package workspaceresults

import (
	"context"
	"errors"
	"slices"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/resultcredit"
	"github.com/getsphericon/sphericon/ent/resultrecount"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/matchercheck"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/bounds/workspaceresultsbounds"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/eventmatcher"
)

// CreateInput is a new Result.
type CreateInput struct {
	Name    string
	Matcher eventmatcher.Matcher
}

// UpdateInput is a patch of a Result: a field that keeps leaves the stored value.
type UpdateInput struct {
	// Revision is the Result's revision the edit was made on (ADR 0119); nil names none, and the
	// last write wins (ADR 0205).
	Revision *int64
	Name     patch.Field[string]
	Matcher  patch.Field[eventmatcher.Matcher]
}

// Create adds a Result after the others and starts crediting it over the past (recount.go). It refuses a blank or too long name, a name another Result
// has (ErrNameTaken), a matcher that is no Result's (ErrInvalidMatcher, ErrUnknownSender) and one
// more Result than the list holds (ErrListFull).
func (m *Module) Create(ctx context.Context, s *ent.Scoped, in CreateInput) (*ent.WorkspaceResult, error) {
	name, err := validation.Name(in.Name)
	if err != nil {
		return nil, err
	}
	matcher, err := checked(in.Matcher)
	if err != nil {
		return nil, err
	}
	var row *ent.WorkspaceResult
	err = m.write(ctx, s, func(l *ent.WorkspaceLocked, q events.Enqueuer) error {
		if err := m.checkNames(ctx, l.Scope(), matcher); err != nil {
			return err
		}
		listed, err := ordered(l.WorkspaceResult().Query()).All(ctx)
		if err != nil {
			return err
		}
		if len(listed) >= workspaceresultsbounds.WorkspaceResultsMaxItems {
			return ErrListFull.Args(map[string]any{"Max": workspaceresultsbounds.WorkspaceResultsMaxItems})
		}
		position := 0
		if len(listed) > 0 {
			position = listed[len(listed)-1].Position + 1
		}
		err = constraints.Write(ctx, l, func() (err error) {
			row, err = l.WorkspaceResult().Create().SetName(name).SetMatcher(matcher).SetPosition(position).Save(ctx)
			return err
		})
		if err != nil {
			return err
		}
		if err := m.startRecount(ctx, l, q, row.ID); err != nil {
			return err
		}
		row, err = m.Get(ctx, l.Scope(), row.ID)
		return err
	})
	if err != nil {
		return nil, named(err, name)
	}
	return row, nil
}

// Update renames a Result or changes its matcher, holding each to what Create does. A matcher that
// is the stored one again is no change of it, and a changed one drops the Result's credits, which
// were of the old one, and credits the past anew (ADR 0404). A missing Result is ErrNotFound, and one that has
// moved past the revision named is ErrRevisionChanged.
func (m *Module) Update(ctx context.Context, s *ent.Scoped, id int64, in UpdateInput) (*ent.WorkspaceResult, error) {
	name, err := validation.NamePatch(in.Name)
	if err != nil {
		return nil, err
	}
	matcher, changesMatcher := in.Matcher.Get()
	if changesMatcher {
		if matcher, err = checked(matcher); err != nil {
			return nil, err
		}
	}
	var row *ent.WorkspaceResult
	err = m.write(ctx, s, func(l *ent.WorkspaceLocked, q events.Enqueuer) error {
		stored, err := m.Get(ctx, l.Scope(), id)
		if err != nil {
			return err
		}
		set := changesMatcher && !matchercheck.Same(stored.Matcher, matcher)
		if set {
			if err := m.checkNames(ctx, l.Scope(), matcher); err != nil {
				return err
			}
		}
		err = constraints.Write(ctx, l, func() (err error) {
			edit := l.WorkspaceResult().EditAt(id, in.Revision).Refusing(ErrNotFound, ErrRevisionChanged)
			name.ApplySet(edit.SetName)
			if set {
				edit.SetMatcher(matcher)
			}
			row, err = edit.Save(ctx)
			return err
		})
		if err != nil {
			return err
		}
		if set {
			if err := m.recount(ctx, l, q, id); err != nil {
				return err
			}
		}
		row, err = m.Get(ctx, l.Scope(), id)
		return err
	})
	if err != nil {
		if v, ok := name.Get(); ok {
			err = named(err, v)
		}
		return nil, db.NotFoundAs(err, ErrNotFound)
	}
	return row, nil
}

// recount drops the Result's credits and its run, which were of the matcher before, and starts the
// run of the new one. Call it after the Result's row is written: a credit being made and a batch of
// the run hold it, so they are committed by now and go too.
func (m *Module) recount(ctx context.Context, l *ent.WorkspaceLocked, q events.Enqueuer, resultID int64) error {
	if _, err := l.ResultCredit().Delete().Where(resultcredit.ResultID(resultID)).Exec(ctx); err != nil {
		return err
	}
	if _, err := l.ResultRecount().Delete().Where(resultrecount.ResultID(resultID)).Exec(ctx); err != nil {
		return err
	}
	return m.startRecount(ctx, l, q, resultID)
}

// Reorder puts the list in the order of ids, which names every Result of the list once
// (ErrOrderChanged otherwise).
func (m *Module) Reorder(ctx context.Context, s *ent.Scoped, ids []int64) error {
	return m.write(ctx, s, func(l *ent.WorkspaceLocked, _ events.Enqueuer) error {
		listed, err := ordered(l.WorkspaceResult().Query()).All(ctx)
		if err != nil {
			return err
		}
		byID := lo.KeyBy(listed, func(r *ent.WorkspaceResult) int64 { return r.ID })
		kept := slices.Sorted(slices.Values(ids))
		if !slices.Equal(kept, slices.Sorted(slices.Values(lo.Keys(byID)))) {
			return ErrOrderChanged
		}
		for position, id := range ids {
			if byID[id].Position == position {
				continue
			}
			if err := l.WorkspaceResult().UpdateOneID(id).SetPosition(position).Exec(ctx); err != nil {
				return err
			}
		}
		return nil
	})
}

// Delete removes a Result from the list, its credits with it; its Events stay. A missing Result is ErrNotFound.
func (m *Module) Delete(ctx context.Context, s *ent.Scoped, id int64) error {
	return m.write(ctx, s, func(l *ent.WorkspaceLocked, _ events.Enqueuer) error {
		return db.NotFoundAs(l.WorkspaceResult().DeleteOneID(id).Exec(ctx), ErrNotFound)
	})
}

// write runs a change of the list in a transaction under the Workspace's lock, which the Removal
// check takes too, so a Tag or Custom field is not removed while a matcher comes to name it. A job
// the change queues is queued with it.
func (m *Module) write(ctx context.Context, s *ent.Scoped, change func(*ent.WorkspaceLocked, events.Enqueuer) error) error {
	return m.bus.WithinWorkspaceLockEnqueueTx(ctx, s, func(l *ent.WorkspaceLocked, _ events.Publisher, q events.Enqueuer) error {
		return change(l, q)
	})
}

// named is ErrNameTaken naming the name, for an err that is it; any other error as it is.
func named(err error, name string) error {
	if errors.Is(err, ErrNameTaken) {
		return ErrNameTaken.Args(map[string]any{"Name": name})
	}
	return err
}
