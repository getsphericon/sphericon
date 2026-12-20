// Package segmentsunchecked holds the segments module's unchecked save (ADR 0110): a Segment's
// Condition may name, in an event test's filter, a Broadcast or an Automation (ADR 0153), which
// only a module above contacts can answer for, so that check is the use case
// internal/usecase/segmentsaving's, the one kind of package easement lets import this one, and
// which builds its Module. Every other rule of the Segment's own row stays here: its name, its
// Condition (segments.Module.Validate), its revision and its archive. The segments module does not
// import it.
package segmentsunchecked

import (
	"context"
	"encoding/json"
	"reflect"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/segment"
	"github.com/getsphericon/sphericon/internal/domain/contacts/segments"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
)

// Module is the segments module's unchecked save (docs/architecture/modules.md, the unchecked
// operations).
type Module struct {
	bus      *events.Bus
	segments *segments.Module
}

// New builds the unchecked save over the bus, which runs a save in one transaction under the
// Workspace's lock (ADR 0099), and the segments module, whose rules a save keeps.
func New(bus *events.Bus, segs *segments.Module) *Module {
	return &Module{bus: bus, segments: segs}
}

// Create validates the name and the condition and stores the Segment, without asking whether the
// Broadcasts and Automations its event tests name are the Workspace's: that is the use case's. It
// holds the Workspace's lock (ADR 0099): the Condition may name a Tag or test a Custom field, and
// the delete of that Tag and the retype of that field check for it under the same lock. A nil
// Condition is the empty group. It returns the Segment as segments.Module.Get reads it, with its
// authors.
func (m *Module) Create(ctx context.Context, ws *ent.Scoped, in segments.CreateInput) (*ent.Segment, error) {
	name, err := validation.Name(in.Name)
	if err != nil {
		return nil, err
	}
	cond := conditiontree.Segment{Group: conditiontree.Empty()}
	if in.Condition != nil {
		cond = *in.Condition
	}
	var seg *ent.Segment
	err = m.bus.WithinWorkspaceLockTx(ctx, ws, func(wl *ent.WorkspaceLocked, _ events.Publisher) error {
		if err := m.segments.Validate(ctx, wl.Scope(), cond); err != nil {
			return err
		}
		seg, err = wl.Segment().Create().SetName(name).SetCondition(cond).SetVersion(1).Save(ctx)
		if err != nil {
			return err
		}
		return m.appendVersion(ctx, wl, seg)
	})
	if err != nil {
		return nil, err
	}
	return m.segments.Get(ctx, ws, seg.ID)
}

// Update validates a changed name and condition exactly as Create does, then applies the change,
// under the Workspace's lock as Create. An archived Segment is segments.ErrArchived: it is
// read-only until it is unarchived (ADR 0100), so the change is an update conditioned on its not
// being archived (ADR 0109) and on the revision it was made on (ADR 0119):
// segments.ErrRevisionChanged when the Segment has moved past it; a missing one is
// segments.ErrNotFound. It returns the Segment as segments.Module.Get reads it, with its authors.
func (m *Module) Update(ctx context.Context, ws *ent.Scoped, id int64, in segments.UpdateInput) (*ent.Segment, error) {
	name, err := validation.NamePatch(in.Name)
	if err != nil {
		return nil, err
	}
	in.Name = name
	var seg *ent.Segment
	err = m.bus.WithinWorkspaceLockTx(ctx, ws, func(wl *ent.WorkspaceLocked, _ events.Publisher) error {
		if cond, ok := in.Condition.Get(); ok {
			if err := m.segments.Validate(ctx, wl.Scope(), cond); err != nil {
				return err
			}
		}
		changed := false
		var current *ent.Segment
		if cond, ok := in.Condition.Get(); ok {
			current, err = wl.Segment().Get(ctx, id)
			if err != nil {
				return db.NotFoundAs(err, segments.ErrNotFound)
			}
			changed, err = changesCondition(current.Condition, cond)
			if err != nil {
				return err
			}
		}
		q := wl.Segment().EditAt(id, in.Revision).Where(segment.ArchivedAtIsNil()).
			Refusing(segments.ErrNotFound, segments.ErrRevisionChanged, segments.RefuseArchived)
		in.Name.ApplySet(q.SetName)
		in.Condition.ApplySet(q.SetCondition)
		if changed {
			q.SetVersion(current.Version + 1)
		}
		seg, err = q.Save(ctx)
		if err != nil || !changed {
			return err
		}
		return m.appendVersion(ctx, wl, seg)
	})
	if err != nil {
		return nil, db.NotFoundAs(err, segments.ErrNotFound)
	}
	return m.segments.Get(ctx, ws, seg.ID)
}

// changesCondition reports whether a save of next over the stored Condition changes it. A leaf
// keeps the spelling it was written in, so the two are compared as the JSON values they hold, as
// Postgres compares a jsonb column (ADR 0169): the same Condition in another key order or spacing is
// no change, and the revision hook treats the write as none too (ADR 0119).
func changesCondition(stored, next conditiontree.Segment) (bool, error) {
	was, err := jsonValue(stored)
	if err != nil {
		return false, err
	}
	now, err := jsonValue(next)
	if err != nil {
		return false, err
	}
	return !reflect.DeepEqual(was, now), nil
}

// jsonValue is a Condition as the generic JSON value its document holds.
func jsonValue(c conditiontree.Segment) (any, error) {
	raw, err := json.Marshal(c)
	if err != nil {
		return nil, err
	}
	var v any
	err = json.Unmarshal(raw, &v)
	return v, err
}

// appendVersion writes the Segment version a save made (ADR 0316): the Segment's number and its
// Condition as the save left them, with the scope's Author, none for a write that has one not.
// The Segment's own row holds the number; the version row is immutable.
func (m *Module) appendVersion(ctx context.Context, wl *ent.WorkspaceLocked, seg *ent.Segment) error {
	author, err := wl.Scope().Author()
	if err != nil {
		return err
	}
	c := wl.SegmentVersion().Create().SetSegmentID(seg.ID).SetNumber(seg.Version).SetCondition(seg.Condition)
	if author.Kind != "" {
		c.SetKind(author.Kind).
			SetNillableUserID(author.UserID).
			SetNillableUserName(nonEmpty(author.UserName)).
			SetNillableTokenID(author.TokenID).
			SetNillableTokenName(nonEmpty(author.TokenName)).
			SetNillableClientName(nonEmpty(author.ClientName)).
			SetNillableClientHost(nonEmpty(author.ClientHost))
	}
	return c.Exec(ctx)
}

// nonEmpty is a name as a version stores it: nil for none.
func nonEmpty(v string) *string {
	if v == "" {
		return nil
	}
	return &v
}
