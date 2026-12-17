// Package versioneddefinition is the lifecycle every Versioned definition shares (ADR 0065, GLOSSARY:
// Versioned definition): today the Automation and the Rule. The definition lives in versions; the
// object points at its live version, what it does, and at its draft, the one version above live.
// An edit writes the draft and never the live version, Publish makes the draft live and the
// object active, Revert drops the draft, Deactivate stops the object and keeps its live version,
// Archive stops it before it leaves the lists, so Unarchive never re-arms a send without a
// Publish, and Discard stops it for good (ADR 0100: an archivable kind is archived, a discardable
// one discarded).
//
// The package owns the moves and their order; each kind of definition supplies its body through
// Definition (merge and validate an edit, compare, write, the check before Publish and before
// Archive), and the generated storage half (ent.VersionedStore, the scoped client's <N>VersionedStore)
// moves the activity state and the versions' publication state. The lifecycle approves what each Publish makes live and
// disowns the draft's Authors on each Revert, through the Approval a kind builds from its Authors
// store and the hosts its versions reach (ADR 0132, ADR 0207). Every persisted move runs through the lifecycle table and one
// conditional write; operations that keep activity use internal transitions, without exit or entry
// callbacks. Each write of the row is audited. Create, Edit, Publish and Archive take the Workspace's lock
// first (ADR 0099): a definition names Tags, Segments, Integrations and Automations whose removal
// checks for it under that lock, a Rule's Condition tests Custom fields whose retype checks for it
// under the same lock, Publish makes it Live use, and Archive checks what still needs it.
// It takes a *ent.Scoped on every call and holds no client; what of it needs the lock takes the
// scope that stands for it, *ent.WorkspaceLocked (ADR 0108): a version's write, Publish's move and
// Archive's check.
package versioneddefinition

import (
	"context"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
)

// Definition is what one kind of Versioned definition supplies to the lifecycle: O is its row, V
// its version, E an edit of its definition and B the body a version stores.
type Definition[O, V, E, B any] interface {
	// Store binds the generated storage operations to the scope.
	Store(s *ent.Scoped) ent.VersionedStore[O, V]
	// Merge lays the edit over base (nil for a new object) and validates the result. It runs under
	// the Workspace lock, in the transaction of the move, where what the definition names checks for
	// it (ADR 0108): a reference it validates cannot change before the version is written.
	Merge(ctx context.Context, l *ent.WorkspaceLocked, base *V, edit E) (B, error)
	// Equal reports whether body is the definition v holds, compared in the canonical form a
	// version stores, so that saving a definition unchanged stores nothing.
	Equal(v *V, body B) bool
	// Write stores body as the object's draft: it rewrites draft in place, or, when draft is nil,
	// inserts the version numbered number. It returns the version's id. A draft is Definition use
	// of what it names (ADR 0099), so it is written under the Workspace lock (ADR 0108).
	Write(ctx context.Context, l *ent.WorkspaceLocked, id int64, number int, draft *V, body B) (int64, error)
	// Publishable refuses a version that cannot go live: the draft Publish promotes, or the
	// inactive live version Publish makes active again. Either arms the object. It reads under the
	// Workspace lock, where what may name the object checks for it (ADR 0108).
	Publishable(ctx context.Context, l *ent.WorkspaceLocked, owner *O, version *V) error
}

// Errors are the refusals of one kind of definition, in its own words, which the lifecycle table
// names beside the guards they stand for (ADR 0208). Every one is required: New refuses a kind
// that leaves one nil.
type Errors struct {
	// NotFound: no such object in the Workspace, or a discarded one where only a kept one acts.
	NotFound error
	// Archived: the object is archived and takes no owner write until it is unarchived (ADR 0100,
	// a 409). Only an Archiving kind names it; New makes it NotFound for any other, which never
	// finds an object archived.
	Archived error
	// NothingToPublish: the object has neither a draft nor a live version.
	NothingToPublish error
	// NothingToRevert: the object has no draft above a live version.
	NothingToRevert error
	// RevisionChanged: an editor's move (Edit, Publish, Revert) named a revision the object has
	// moved past (ADR 0119): someone changed it since the editor read it.
	RevisionChanged error
}

// Archiving is a Definition whose kind is archived, never discarded (ADR 0100): the Automation.
// Archive and Unarchive refuse any other kind (ent.ErrNotArchivable), and Discard refuses this one
// (ent.ErrNotDiscardable), so a kind that leaves the check out is never archived unchecked.
type Archiving[O, V, E, B any] interface {
	Definition[O, V, E, B]
	// Archivable refuses to archive the object while live work still needs it, read under the
	// Workspace lock (ADR 0108). It may also end in-flight work in that transaction.
	Archivable(ctx context.Context, l *ent.WorkspaceLocked, row *O) error
}

// Activating is a Definition that reacts when Publish makes a version live and active.
type Activating[O, V, E, B any] interface {
	Definition[O, V, E, B]
	// Published runs after the move in the Publish transaction. wasActive is the object's state
	// before the move.
	Published(ctx context.Context, l *ent.WorkspaceLocked, version, previousLive *V, wasActive bool) error
}

// Deactivating is a Definition that ends or limits in-flight work when it goes inactive.
type Deactivating interface {
	// Deactivated runs under the Workspace lock after an active object becomes inactive.
	Deactivated(ctx context.Context, l *ent.WorkspaceLocked, liveID int64) error
}

// Lifecycle runs the moves of one kind of Versioned definition.
type Lifecycle[O, V, E, B any] struct {
	bus      *events.Bus
	def      Definition[O, V, E, B]
	approval *Approval[O, V]
	errs     Errors
	now      func() time.Time
}

// New builds the lifecycle of a kind of definition. The bus opens the transaction of each move;
// approval approves what each Publish makes live (ADR 0132); now is the Instance clock an
// activation is dated by. A def that is Activating is told of each version a Publish makes live
// and active; a def that is Archiving is archived, any other discarded.
func New[O, V, E, B any](bus *events.Bus, def Definition[O, V, E, B], approval *Approval[O, V], errs Errors, now func() time.Time) *Lifecycle[O, V, E, B] {
	if _, archiving := def.(Archiving[O, V, E, B]); !archiving {
		errs.Archived = errs.NotFound
	}
	if errs.NotFound == nil || errs.Archived == nil || errs.NothingToPublish == nil || errs.NothingToRevert == nil || errs.RevisionChanged == nil {
		panic("versioneddefinition: a kind names every refusal of Errors")
	}
	if approval == nil {
		panic("versioneddefinition: a kind approves its Publish")
	}
	return &Lifecycle[O, V, E, B]{bus: bus, def: def, approval: approval, errs: errs, now: now}
}

// Owner is the row of a Versioned definition, as ent generates it.
type Owner[O, V any] interface {
	VersionState() ent.VersionState[O, V]
}

// LiveAndDraft returns the object's live version (what it does; nil until it is first published)
// and its draft (the unpublished changes above live; nil when there are none), as loaded on the
// row.
func LiveAndDraft[O, V any](o Owner[O, V]) (live, draft *V) {
	st := o.VersionState()
	return st.Live, st.Draft
}

// Versions are the object's live version and its draft, those it has, in that order: what a
// reader of what the object names reads (a draft names what it will do once published).
func Versions[O, V any](o Owner[O, V]) []*V {
	live, draft := LiveAndDraft(o)
	return lo.Compact([]*V{live, draft})
}

// Base is the version an edit starts from: the draft, else the live version.
func Base[O, V any](o Owner[O, V]) *V {
	live, draft := LiveAndDraft(o)
	return lo.CoalesceOrEmpty(draft, live)
}

// get returns the object with the id, archived or not, with its live version and draft.
func (l *Lifecycle[O, V, E, B]) get(ctx context.Context, s *ent.Scoped, id int64) (*O, error) {
	row, err := l.def.Store(s).Load(ctx, id)
	return row, db.NotFoundAs(err, l.errs.NotFound)
}

// ReviewedVersion holds the approval review and the exact version read under the Workspace lock.
type ReviewedVersion[V any] struct {
	Review  Review
	Version *V
}

// Review reads what a Publish of the object id would approve (ADR 0132) and the version it reviewed.
// The Publish is confirmed on this review, so the review fails with the same error (ADR 0203): a
// refusal from the object table (NotFound, Archived, NothingToPublish), or a version the
// definition finds unpublishable, read under the Workspace lock as Publish reads it. A revision is
// not checked: the review is what names the one the Publish will. An object Publish would leave as
// it is (live and active, no draft) is reviewed without the check, as Publish makes no move.
func (l *Lifecycle[O, V, E, B]) Review(ctx context.Context, s *ent.Scoped, id int64) (ReviewedVersion[V], error) {
	var result ReviewedVersion[V]
	err := l.bus.WithinWorkspaceLockTx(ctx, s, func(wl *ent.WorkspaceLocked, _ events.Publisher) error {
		ts := wl.Scope()
		st, err := l.read(ctx, l.def.Store(ts), id)
		if err != nil {
			return err
		}
		if _, _, err := l.publishable(ctx, wl, st, false); err != nil {
			return err
		}
		result.Version = lo.CoalesceOrEmpty(st.Draft, st.Live)
		result.Review, err = l.approval.review(ctx, ts, st)
		return err
	})
	return result, err
}

// Create stores a new, inactive object whose definition is its draft, version 1: nothing is live
// until it is published. owner writes the object's own row (its name) and returns its id; the
// edit is the whole definition.
func (l *Lifecycle[O, V, E, B]) Create(ctx context.Context, s *ent.Scoped, owner func(ctx context.Context, ts *ent.Scoped) (int64, error), edit E) (*O, error) {
	var id int64
	err := l.bus.WithinWorkspaceLockTx(ctx, s, func(wl *ent.WorkspaceLocked, _ events.Publisher) error {
		ts := wl.Scope()
		body, err := l.def.Merge(ctx, wl, nil, edit)
		if err != nil {
			return err
		}
		if id, err = owner(ctx, ts); err != nil {
			return err
		}
		versionID, err := l.def.Write(ctx, wl, id, 1, nil, body)
		if err != nil {
			return err
		}
		store := l.def.Store(ts)
		st, err := l.position(ctx, store, id)
		if err != nil {
			return err
		}
		return l.move(ctx, store, st, Change{Trigger: Draft, DraftID: versionID}, "", nil)
	})
	if err != nil {
		return nil, err
	}
	return l.get(ctx, s, id)
}

// EditInput is an edit of an object's definition: the revision it was made on (nil names none, and
// the last write wins, ADR 0205), the new name (nil keeps it) and the edit of the definition, which
// Definition.Merge applies to the draft's base.
type EditInput[O, V, E any] struct {
	Revision *int64
	Name     *string
	Edit     E
	// Within, when it is not nil, is the kind's own write of the object's row that belongs to no
	// version (an Automation's Topic, which needs no Publish): it runs in the transaction of the
	// edit, under the Workspace lock, once the edit's checks have passed and its move is written, or
	// when the edit moves nothing. It takes the row's lock itself, since an edit that changed
	// nothing has not. Its error rolls the whole edit back, so one save is one write.
	Within func(ctx context.Context, wl *ent.WorkspaceLocked) error
	// Owner returns the edited owner when its own fields change, or nil to keep them.
	Owner func(ent.VersionState[O, V]) (*O, error)
}

// Edit writes the edit to the object's draft (ADR 0065): the fields it leaves out keep the
// draft's, or the live version's when there is no draft. The live version is never rewritten: the
// first edit above it makes the draft, the version above the newest, and the next ones rewrite the
// draft in place. A definition equal to the one it starts from stores nothing. The activity
// state is untouched. The input's revision is the one the edit was made on (ADR 0119): an object that moved
// past it is RevisionChanged and nothing is written. Its name, when given and different, renames
// the object in the same write as the move, so one save moves the revision once.
func (l *Lifecycle[O, V, E, B]) Edit(ctx context.Context, s *ent.Scoped, id int64, in EditInput[O, V, E]) (*O, error) {
	err := l.bus.WithinWorkspaceLockTx(ctx, s, func(wl *ent.WorkspaceLocked, _ events.Publisher) error {
		if err := l.editDraft(ctx, wl, id, in); err != nil {
			return err
		}
		if in.Within == nil {
			return nil
		}
		return in.Within(ctx, wl)
	})
	if err != nil {
		return nil, err
	}
	return l.get(ctx, s, id)
}

// editDraft moves the owner and its draft together under the Workspace lock.
func (l *Lifecycle[O, V, E, B]) editDraft(ctx context.Context, wl *ent.WorkspaceLocked, id int64, in EditInput[O, V, E]) error {
	ts := wl.Scope()
	store := l.def.Store(ts)
	st, err := l.read(ctx, store, id)
	if err != nil {
		return err
	}
	stale := in.Revision != nil && st.Revision != *in.Revision
	if _, err := l.decide(ctx, st.VersionPosition, Change{Trigger: Edit, Stale: stale}); err != nil {
		return err
	}
	// The table takes no edit of an object without a version, so base is one.
	base := lo.CoalesceOrEmpty(st.Draft, st.Live)
	body, err := l.def.Merge(ctx, wl, base, in.Edit)
	if err != nil {
		return err
	}
	rename := ""
	if in.Name != nil && *in.Name != st.Name {
		rename = *in.Name
	}
	var owner *O
	if in.Owner != nil {
		owner, err = in.Owner(st)
		if err != nil {
			return err
		}
	}
	unchanged := l.def.Equal(base, body)
	if unchanged && rename == "" && owner == nil {
		return nil
	}
	draftID := st.DraftID
	if !unchanged && st.Draft == nil {
		newest, err := store.Newest(ctx, id)
		if err != nil {
			return err
		}
		draftID, err = l.def.Write(ctx, wl, id, newest+1, nil, body)
		if err != nil {
			return err
		}
	}
	change := Change{Trigger: Edit}
	if !unchanged {
		change = Change{Trigger: Draft, DraftID: draftID}
	}
	// Fence the owner before rewriting an existing draft. A concurrent move cannot
	// publish or remove that version between this write and the body's write.
	if err := l.move(ctx, store, st, change, rename, owner); err != nil {
		return err
	}
	if !unchanged && st.Draft != nil {
		if _, err := l.def.Write(ctx, wl, id, 0, st.Draft, body); err != nil {
			return err
		}
	}
	return nil
}

// Publish makes the draft live and the object active: the old live version stays as history, and
// the work already on it finishes there. With no draft it makes an inactive live version active
// again and leaves an active one as it is; with neither it is refused (NothingToPublish). An object
// moving from inactive to active records the moment (activated_at); one already active keeps its
// own. A version the definition finds unpublishable is refused and stays as it was: the draft, or
// the inactive live version a Publish without a draft would make active again. Publish is send-class: the
// surfaces gate it by the publish scope. A discarded object is as good as absent here (NotFound);
// an archived one is unarchived before it is published (Archived). revision is the one of what the
// editor shows (ADR 0119): an object that moved past it is RevisionChanged and nothing is published.
func (l *Lifecycle[O, V, E, B]) Publish(ctx context.Context, s *ent.Scoped, id, revision int64) (*O, error) {
	var published *O
	err := l.bus.WithinWorkspaceLockTx(ctx, s, func(wl *ent.WorkspaceLocked, _ events.Publisher) error {
		ts := wl.Scope()
		st, err := l.read(ctx, l.def.Store(ts), id)
		if err != nil {
			return err
		}
		version, writes, err := l.publishable(ctx, wl, st, st.Revision != revision)
		if err != nil {
			return err
		}
		if writes {
			if err := l.publish(ctx, wl, st, version); err != nil {
				return err
			}
		}
		// Return the version this Publish made live while the Workspace lock still holds.
		published, err = l.get(ctx, ts, id)
		return err
	})
	if err != nil {
		return nil, err
	}
	return published, nil
}

// publishable is the check of a Publish of st, which its Review runs too (ADR 0203): the refusal the
// table names (stale: the editor named a revision st moved past), else whether the Publish writes
// (false: live and active already, nothing to check), and the version it makes live, the draft
// else the inactive live version, which the definition may find unpublishable.
func (l *Lifecycle[O, V, E, B]) publishable(ctx context.Context, wl *ent.WorkspaceLocked, st ent.VersionState[O, V], stale bool) (version *V, writes bool, err error) {
	writes, err = l.decide(ctx, st.VersionPosition, Change{Trigger: Publish, Stale: stale})
	if err != nil || !writes {
		return nil, writes, err
	}
	version = lo.CoalesceOrEmpty(st.Draft, st.Live)
	return version, true, l.def.Publishable(ctx, wl, st.Row, version)
}

// publish makes the version st stands on live and the object active, and approves its Authors and
// the hosts it reaches against st's live version, read before the move: the write that makes it
// Live use (ADR 0099), so it takes the Workspace lock (ADR 0108). version is the one going live,
// which an Activating kind is told of once it is.
func (l *Lifecycle[O, V, E, B]) publish(ctx context.Context, wl *ent.WorkspaceLocked, st ent.VersionState[O, V], version *V) error {
	if err := l.move(ctx, l.def.Store(wl.Scope()), st, Change{Trigger: Publish}, "", nil); err != nil {
		return err
	}
	if err := l.approval.approve(ctx, wl.Scope(), st, version); err != nil {
		return err
	}
	if a, ok := l.def.(Activating[O, V, E, B]); ok {
		return a.Published(ctx, wl, version, st.Live, st.Active)
	}
	return nil
}

// Revert drops the draft: the live version is again the latest. It is refused (NothingToRevert)
// unless there is a draft above a live version, since a never-published object's draft is its
// whole definition. Nothing stands on a draft, so the version goes, and with it the draft's
// unapproved Authors. Revert is authoring. revision is
// the one of what the editor shows (ADR 0119): an object that moved past it is RevisionChanged; nil
// names none (ADR 0205).
func (l *Lifecycle[O, V, E, B]) Revert(ctx context.Context, s *ent.Scoped, id int64, revision *int64) (*O, error) {
	err := l.bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped, _ events.Publisher) error {
		store := l.def.Store(ts)
		st, err := l.position(ctx, store, id)
		if err != nil {
			return err
		}
		// The owner moves through the audited write first, fenced by its revision, so the Audit
		// log records the Revert before the draft goes.
		stale := revision != nil && st.Revision != *revision
		if err := l.move(ctx, store, st, Change{Trigger: Revert, Stale: stale}, "", nil); err != nil {
			return err
		}
		if err := store.DeleteDraft(ctx, id, st.DraftID); err != nil {
			return err
		}
		return l.approval.disown(ctx, ts, id)
	})
	if err != nil {
		return nil, err
	}
	return l.get(ctx, s, id)
}

// Deactivate makes the object inactive: it stops acting, and the work already in flight finishes
// (a Rule's Firings; an Automation's Enrollments end, DeactivateThen). Its live version and draft
// stay. It is authoring: it can only stop sending, never start it. A discarded object is as good
// as absent here (NotFound); an archived one takes no owner write (Archived).
func (l *Lifecycle[O, V, E, B]) Deactivate(ctx context.Context, s *ent.Scoped, id int64) (*O, error) {
	deactivation, ok := l.def.(Deactivating)
	if !ok {
		return l.DeactivateThen(ctx, s, id, nil)
	}

	var deactivated *O
	err := l.bus.WithinWorkspaceLockTx(ctx, s, func(wl *ent.WorkspaceLocked, _ events.Publisher) error {
		ts := wl.Scope()
		store := l.def.Store(ts)
		st, err := l.position(ctx, store, id)
		if err != nil {
			return err
		}
		if err := l.move(ctx, store, st, Change{Trigger: Deactivate}, "", nil); err != nil {
			return err
		}
		if st.Active {
			if err := deactivation.Deactivated(ctx, wl, st.LiveID); err != nil {
				return err
			}
		}
		deactivated, err = l.get(ctx, ts, id)
		return err
	})
	if err != nil {
		return nil, err
	}
	return deactivated, nil
}

// Then is what a move of a kind whose work in flight ends with it does in the transaction of the
// move, after it, with the scope and the publisher bound to that transaction (DeactivateThen).
type Then func(ctx context.Context, ts *ent.Scoped, pub events.Publisher) error

// DeactivateThen is Deactivate for a kind whose work in flight does not finish (the Automation,
// ADR 0212): then runs in the transaction of the move, after it. The move takes the object's row
// first, for update, and decides on the state it reads under that lock, so then runs under a lock on
// the row whether the move writes it or not (the object was inactive already): a Publish that
// would make it active waits for this transaction, or has committed and is seen, and an
// Enrollment made meanwhile holds the share lock this one waits for. An inactive object is left
// with nothing in flight. An error of then rolls the deactivation back.
func (l *Lifecycle[O, V, E, B]) DeactivateThen(ctx context.Context, s *ent.Scoped, id int64, then Then) (*O, error) {
	if err := l.stepThen(ctx, s, id, Deactivate, then); err != nil {
		return nil, err
	}
	return l.get(ctx, s, id)
}

// Archive puts the object aside (ADR 0100): it leaves the lists and acts on nothing, and its history
// stays. It also makes the object inactive, under the same lock as Publish, so an archived object
// is never active and unarchiving it brings it back inactive. The definition may refuse it while
// live work still needs the object. Archiving an archived object changes nothing. It returns the
// object; a kind that is not Archiving is refused (ent.ErrNotArchivable).
func (l *Lifecycle[O, V, E, B]) Archive(ctx context.Context, s *ent.Scoped, id int64) (*O, error) {
	def, ok := l.def.(Archiving[O, V, E, B])
	if !ok {
		return nil, ent.ErrNotArchivable
	}
	err := l.bus.WithinWorkspaceLockTx(ctx, s, func(wl *ent.WorkspaceLocked, _ events.Publisher) error {
		store := l.def.Store(wl.Scope())
		st, err := l.position(ctx, store, id)
		if err != nil {
			return err
		}
		writes, err := l.decide(ctx, st.VersionPosition, Change{Trigger: Archive})
		if err != nil || !writes {
			return err // refused, or archived already
		}
		if err := def.Archivable(ctx, wl, st.Row); err != nil {
			return err
		}
		return l.move(ctx, store, st, Change{Trigger: Archive}, "", nil)
	})
	if err != nil {
		return nil, err
	}
	return l.get(ctx, s, id)
}

// Unarchive brings an archived object back to the lists, inactive: only Publish arms it again.
// Unarchiving one that is not archived changes nothing. It returns the object; a kind that is not
// Archiving is refused (ent.ErrNotArchivable).
func (l *Lifecycle[O, V, E, B]) Unarchive(ctx context.Context, s *ent.Scoped, id int64) (*O, error) {
	if _, ok := l.def.(Archiving[O, V, E, B]); !ok {
		return nil, ent.ErrNotArchivable
	}
	if err := l.step(ctx, s, id, Unarchive); err != nil {
		return nil, err
	}
	return l.get(ctx, s, id)
}

// Discard removes the object for good (ADR 0100): it leaves every list and every new work, is still
// read by id so what refers to it shows its name, and is never restored. It makes the object
// inactive in the same conditional update, so a discarded object never acts again.
// Discarding a discarded object changes nothing. An Archiving kind is refused
// (ent.ErrNotDiscardable).
func (l *Lifecycle[O, V, E, B]) Discard(ctx context.Context, s *ent.Scoped, id int64) error {
	if _, ok := l.def.(Archiving[O, V, E, B]); ok {
		return ent.ErrNotDiscardable
	}
	return l.step(ctx, s, id, Discard)
}

// step runs a move that asks the definition nothing: the machine ignores the move of an object
// already where it would take it, and writes nothing.
func (l *Lifecycle[O, V, E, B]) step(ctx context.Context, s *ent.Scoped, id int64, event Trigger) error {
	return l.stepThen(ctx, s, id, event, nil)
}

// stepThen is step followed by then, in the same transaction, when it is not nil; a step with a then
// locks the object's row first (DeactivateThen).
func (l *Lifecycle[O, V, E, B]) stepThen(ctx context.Context, s *ent.Scoped, id int64, event Trigger, then Then) error {
	return l.bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped, pub events.Publisher) error {
		store := l.def.Store(ts)
		if then != nil {
			// then works on rows that hang on the object's state: lock it before reading the state it
			// decides on, so that state holds until the transaction ends.
			if err := store.Lock(ctx, id); err != nil {
				return db.NotFoundAs(err, l.errs.NotFound)
			}
		}
		st, err := l.position(ctx, store, id)
		if err != nil {
			return err
		}
		if err := l.move(ctx, store, st, Change{Trigger: event}, "", nil); err != nil || then == nil {
			return err
		}
		return then(ctx, ts, pub)
	})
}

// read loads the position the conditional write will compare, archived or not, with the live
// version and the draft.
func (l *Lifecycle[O, V, E, B]) read(ctx context.Context, store ent.VersionedStore[O, V], id int64) (ent.VersionState[O, V], error) {
	st, err := store.Read(ctx, id)
	return st, db.NotFoundAs(err, l.errs.NotFound)
}

// position is read without the versions, for a move that reads no definition.
func (l *Lifecycle[O, V, E, B]) position(ctx context.Context, store ent.VersionedStore[O, V], id int64) (ent.VersionState[O, V], error) {
	st, err := store.Position(ctx, id)
	return st, db.NotFoundAs(err, l.errs.NotFound)
}
