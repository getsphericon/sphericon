package versioneddefinition

import (
	"context"

	"github.com/qmuntal/stateless"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
)

// Trigger names one operation of the Versioned definition lifecycle.
type Trigger string

const (
	Draft      Trigger = "draft"
	Edit       Trigger = "edit"
	Publish    Trigger = "publish"
	Revert     Trigger = "revert"
	Deactivate Trigger = "deactivate"
	Archive    Trigger = "archive"
	Unarchive  Trigger = "unarchive"
	Discard    Trigger = "discard"
)

// Change supplies an operation and, for Draft, the version to attach as the new draft. Stale marks
// an editor's move made on a revision the object has moved past (ADR 0119).
type Change struct {
	Trigger Trigger
	DraftID int64
	Stale   bool
}

// PublicationDecision is the action of the saved definition, or the reason it offers none.
type PublicationDecision string

const (
	PublishDraft         PublicationDecision = "publish"
	ResumeLive           PublicationDecision = "resume"
	NothingToPublish     PublicationDecision = "nothingToPublish"
	ArchivedPublication  PublicationDecision = "archived"
	DiscardedPublication PublicationDecision = "discarded"
)

// PublicationDecisionFor describes the lifecycle move before dependency and revision checks.
func PublicationDecisionFor(before ent.VersionPosition) PublicationDecision {
	switch {
	case before.Discarded:
		return DiscardedPublication
	case before.Archived:
		return ArchivedPublication
	case before.DraftID != 0:
		return PublishDraft
	case before.LiveID != 0 && !before.Active:
		return ResumeLive
	default:
		return NothingToPublish
	}
}

// Machine configures the activity transitions for one Change against a loaded snapshot. Fire
// change.Trigger once, inside the transaction that loaded before and owns the remaining effects.
// Versions and deletion markers are guards and transition data, not additional machine states.
// Both a transition of the activity state and an internal action use the same conditional position writer.
//
// The table decides every move and names its refusals in errs (ADR 0208): a discarded object is as
// good as absent, an archived one is unarchived first, a stale editor's move is RevisionChanged, and
// an object with nothing to publish or revert says so, in that order. A plain guard picks between the
// moves of one trigger (an Ignore of an object already where the move would take it).
func Machine(before ent.VersionPosition, change Change, errs Errors, write func(ctx context.Context, after ent.VersionPosition) (bool, error)) *stateless.StateMachine {
	const inactive, active = false, true
	after := before
	m, internal := lifecycle.Loaded(before.Active, func(ctx context.Context, _, to bool) (bool, error) {
		next := after
		next.Active = to
		return write(ctx, next)
	})
	refuse := lifecycle.Refusing(m)
	when := func(allowed bool) stateless.GuardFunc {
		return func(context.Context, ...any) bool { return allowed }
	}
	unlessDiscarded := refuse.Unless(before.Discarded, errs.NotFound)
	unlessArchived := refuse.Unless(before.Archived, errs.Archived)
	unlessStale := refuse.Unless(change.Stale, errs.RevisionChanged)
	hasDefinition := when(before.LiveID != 0 || before.DraftID != 0)
	off, on := m.Configure(inactive), m.Configure(active)
	both := []*stateless.StateConfiguration{off, on}
	switch change.Trigger {
	case Draft:
		after.DraftID = change.DraftID
		for _, cfg := range both {
			cfg.InternalTransition(Draft, internal, unlessDiscarded, unlessArchived, unlessStale, when(change.DraftID > 0))
		}
	case Edit:
		for _, cfg := range both {
			cfg.InternalTransition(Edit, internal, unlessDiscarded, unlessArchived, unlessStale, hasDefinition)
		}
	case Revert:
		after.DraftID = 0
		nothingToRevert := refuse.Unless(before.LiveID == 0 || before.DraftID == 0, errs.NothingToRevert)
		for _, cfg := range both {
			cfg.InternalTransition(Revert, internal, unlessDiscarded, unlessArchived, unlessStale, nothingToRevert)
		}
	case Publish:
		decision := PublicationDecisionFor(before)
		if decision == PublishDraft {
			after.LiveID = before.DraftID
			after.DraftID = 0
		}
		nothingToPublish := refuse.Unless(before.LiveID == 0 && before.DraftID == 0, errs.NothingToPublish)
		off.Permit(Publish, active, unlessDiscarded, unlessArchived, unlessStale, nothingToPublish)
		on.InternalTransition(Publish, internal, unlessDiscarded, unlessArchived, unlessStale, when(decision == PublishDraft))
		on.Ignore(Publish, unlessDiscarded, unlessArchived, unlessStale, when(before.LiveID != 0 && decision == NothingToPublish))
	case Deactivate:
		on.Permit(Deactivate, inactive, unlessDiscarded, unlessArchived, hasDefinition)
		off.Ignore(Deactivate, unlessDiscarded, unlessArchived, hasDefinition)
	case Archive:
		after.Archived = true
		on.Permit(Archive, inactive, unlessDiscarded, when(!before.Archived), hasDefinition)
		off.InternalTransition(Archive, internal, unlessDiscarded, when(!before.Archived), hasDefinition)
		off.Ignore(Archive, unlessDiscarded, when(before.Archived))
	case Unarchive:
		after.Archived = false
		off.InternalTransition(Unarchive, internal, unlessDiscarded, when(before.Archived), hasDefinition)
		for _, cfg := range both {
			cfg.Ignore(Unarchive, unlessDiscarded, when(!before.Archived), hasDefinition)
		}
	case Discard:
		after.Discarded = true
		on.Permit(Discard, inactive, unlessArchived, when(!before.Discarded), hasDefinition)
		off.InternalTransition(Discard, internal, unlessArchived, when(!before.Discarded), hasDefinition)
		off.Ignore(Discard, unlessArchived, when(before.Discarded))
	}
	return m
}

// decide fires the table for change over a write that stores nothing: the refusal the table names,
// or whether the move writes (false: the object is already where the move would take it). A move
// that runs work of the definition before its write (Merge, Publishable, Archivable) decides first,
// so that work runs only for a move the table takes.
func (l *Lifecycle[O, V, E, B]) decide(ctx context.Context, before ent.VersionPosition, change Change) (writes bool, err error) {
	return lifecycle.Decide(ctx, func(write lifecycle.Write[ent.VersionPosition]) *stateless.StateMachine {
		return Machine(before, change, l.errs, func(ctx context.Context, after ent.VersionPosition) (bool, error) {
			return write(ctx, before, after)
		})
	}, change.Trigger)
}

// move updates the owner before a body edit: the transaction holds its update lock until the
// draft's write or removal commits. The generated writer also compares the loaded revision, and
// writes rename (empty keeps the name) with the position.
func (l *Lifecycle[O, V, E, B]) move(ctx context.Context, store scoped.VersionedStore[O, V], before ent.VersionState[O, V], change Change, rename string, owner *O) error {
	m := Machine(before.VersionPosition, change, l.errs,
		func(ctx context.Context, after ent.VersionPosition) (bool, error) {
			after.Rename = rename
			return store.CompareAndSwap(ctx, before, after, l.now(), owner)
		})
	return m.FireCtx(ctx, change.Trigger)
}
