package versioneddefinition_test

import (
	"context"
	"errors"
	"testing"

	"github.com/qmuntal/stateless"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"pgregory.net/rapid"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/versioneddefinition"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
)

var refusals = versioneddefinition.Errors{
	NotFound:         errors.New("not found"),
	Archived:         errors.New("archived"),
	NothingToPublish: errors.New("nothing to publish"),
	NothingToRevert:  errors.New("nothing to revert"),
	RevisionChanged:  errors.New("revision changed"),
}

// Position storage lets these properties exercise the domain's transition decisions alone;
// the generated conditional writer is tested separately against the real database.
type positionMemory struct {
	position ent.VersionPosition
}

func (m *positionMemory) machine(change versioneddefinition.Change) *stateless.StateMachine {
	before := m.position
	return versioneddefinition.Machine(before, change, refusals,
		func(_ context.Context, next ent.VersionPosition) (bool, error) {
			if m.position != before {
				return false, nil
			}
			m.position = next
			return true, nil
		})
}

func (m *positionMemory) fire(ctx context.Context, change versioneddefinition.Change) error {
	machine := m.machine(change)
	return machine.FireCtx(ctx, change.Trigger)
}

func drawKeptPosition(t *rapid.T) ent.VersionPosition {
	live := rapid.Int64Range(1, 1000).Draw(t, "live version")
	draft := rapid.Int64Range(1001, 2000).Draw(t, "draft version")
	return rapid.SampledFrom([]ent.VersionPosition{
		{DraftID: draft},
		{LiveID: live},
		{LiveID: live, DraftID: draft},
		{Active: true, LiveID: live},
		{Active: true, LiveID: live, DraftID: draft},
	}).Draw(t, "kept position")
}

func TestPublishAlwaysPromotesExactlyTheFormerDraft(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		before := drawKeptPosition(t)
		before.DraftID = rapid.Int64Range(1001, 2000).Draw(t, "published draft")
		memory := positionMemory{position: before}

		err := memory.fire(t.Context(), versioneddefinition.Change{Trigger: versioneddefinition.Publish})

		require.NoError(t, err)
		assert.Equal(t, ent.VersionPosition{Active: true, LiveID: before.DraftID}, memory.position)
	})
}

func TestPublishWithoutADraftPreservesTheLiveVersion(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		before := ent.VersionPosition{
			Active: rapid.Bool().Draw(t, "active"),
			LiveID: rapid.Int64Range(1, 1000).Draw(t, "live version"),
		}
		memory := positionMemory{position: before}

		err := memory.fire(t.Context(), versioneddefinition.Change{Trigger: versioneddefinition.Publish})

		require.NoError(t, err)
		assert.Equal(t, ent.VersionPosition{Active: true, LiveID: before.LiveID}, memory.position)
	})
}

func TestAttachingADraftNeverChangesWhatIsLiveOrArmsIt(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		before := drawKeptPosition(t)
		nextDraft := rapid.Int64Range(2001, 3000).Draw(t, "new draft")
		memory := positionMemory{position: before}

		err := memory.fire(t.Context(), versioneddefinition.Change{Trigger: versioneddefinition.Draft, DraftID: nextDraft})

		require.NoError(t, err)
		assert.Equal(t, ent.VersionPosition{Active: before.Active, LiveID: before.LiveID, DraftID: nextDraft}, memory.position)
	})
}

func TestRevertPreservesTheLiveVersionAndItsActivity(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		before := ent.VersionPosition{
			Active:  rapid.Bool().Draw(t, "active"),
			LiveID:  rapid.Int64Range(1, 1000).Draw(t, "live version"),
			DraftID: rapid.Int64Range(1001, 2000).Draw(t, "draft version"),
		}
		memory := positionMemory{position: before}

		err := memory.fire(t.Context(), versioneddefinition.Change{Trigger: versioneddefinition.Revert})

		require.NoError(t, err)
		assert.Equal(t, ent.VersionPosition{Active: before.Active, LiveID: before.LiveID}, memory.position)
	})
}

func TestANeverPublishedDefinitionCannotLoseItsOnlyDraft(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		before := ent.VersionPosition{DraftID: rapid.Int64Range(1, 2000).Draw(t, "only draft")}
		memory := positionMemory{position: before}

		err := memory.fire(t.Context(), versioneddefinition.Change{Trigger: versioneddefinition.Revert})

		require.ErrorIs(t, err, lifecycle.ErrInvalidTransition)
		assert.Equal(t, before, memory.position)
	})
}

func TestArchiveAndUnarchivePreserveVersionsButNeverRearmThem(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		before := drawKeptPosition(t)
		memory := positionMemory{position: before}

		err := memory.fire(t.Context(), versioneddefinition.Change{Trigger: versioneddefinition.Archive})
		require.NoError(t, err)
		assert.Equal(t, ent.VersionPosition{Archived: true, LiveID: before.LiveID, DraftID: before.DraftID}, memory.position)
		err = memory.fire(t.Context(), versioneddefinition.Change{Trigger: versioneddefinition.Unarchive})

		require.NoError(t, err)
		assert.Equal(t, ent.VersionPosition{LiveID: before.LiveID, DraftID: before.DraftID}, memory.position)
	})
}

func TestArchivedDefinitionsRefuseEveryOwnerEdit(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		before := drawKeptPosition(t)
		before.Active = false
		before.Archived = true
		event := rapid.SampledFrom([]versioneddefinition.Trigger{
			versioneddefinition.Draft, versioneddefinition.Edit, versioneddefinition.Publish,
			versioneddefinition.Revert, versioneddefinition.Deactivate, versioneddefinition.Discard,
		}).Draw(t, "owner move")
		memory := positionMemory{position: before}

		err := memory.fire(t.Context(), versioneddefinition.Change{Trigger: event, DraftID: 3001})

		require.ErrorIs(t, err, lifecycle.ErrInvalidTransition)
		assert.Equal(t, before, memory.position)
	})
}

func TestDiscardedDefinitionsCannotResumeOrChangeTheirVersions(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		before := drawKeptPosition(t)
		memory := positionMemory{position: before}
		event := rapid.SampledFrom([]versioneddefinition.Trigger{
			versioneddefinition.Draft, versioneddefinition.Edit, versioneddefinition.Publish,
			versioneddefinition.Revert, versioneddefinition.Deactivate, versioneddefinition.Archive,
			versioneddefinition.Unarchive,
		}).Draw(t, "later move")
		err := memory.fire(t.Context(), versioneddefinition.Change{Trigger: versioneddefinition.Discard})
		require.NoError(t, err)

		err = memory.fire(t.Context(), versioneddefinition.Change{Trigger: event, DraftID: 3001})

		require.ErrorIs(t, err, lifecycle.ErrInvalidTransition)
		assert.Equal(t, ent.VersionPosition{Discarded: true, LiveID: before.LiveID, DraftID: before.DraftID}, memory.position)
	})
}

func TestADraftRequiresAPositiveVersionID(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		before := drawKeptPosition(t)
		memory := positionMemory{position: before}
		invalidID := rapid.Int64Max(0).Draw(t, "invalid version id")

		err := memory.fire(t.Context(), versioneddefinition.Change{Trigger: versioneddefinition.Draft, DraftID: invalidID})

		require.ErrorIs(t, err, lifecycle.ErrInvalidTransition)
		assert.Equal(t, before, memory.position)
	})
}

// These are internal actions, not reentries: activity hooks must not run when only the
// definition changes, even though persisting that change is still mandatory.
func TestDefinitionChangesDoNotExitOrEnterActivity(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		before := ent.VersionPosition{
			Active:  rapid.Bool().Draw(t, "active"),
			LiveID:  rapid.Int64Range(1, 1000).Draw(t, "live version"),
			DraftID: rapid.Int64Range(1001, 2000).Draw(t, "draft version"),
		}
		event := rapid.SampledFrom([]versioneddefinition.Trigger{
			versioneddefinition.Edit, versioneddefinition.Draft,
			versioneddefinition.Revert, versioneddefinition.Publish,
		}).Draw(t, "definition change")
		before.Active = before.Active || event == versioneddefinition.Publish
		memory := positionMemory{position: before}
		machine := memory.machine(versioneddefinition.Change{Trigger: event, DraftID: 3001})
		var hooks []string
		for _, active := range []bool{false, true} {
			machine.Configure(active).
				OnEntry(func(context.Context, ...any) error { hooks = append(hooks, "entry"); return nil }).
				OnExit(func(context.Context, ...any) error { hooks = append(hooks, "exit"); return nil })
		}

		err := machine.FireCtx(t.Context(), event)

		require.NoError(t, err)
		assert.Empty(t, hooks)
		assert.Equal(t, before.Active, memory.position.Active)
	})
}

func TestPublishingAnInactiveDefinitionEntersActiveAfterPersistence(t *testing.T) {
	before := ent.VersionPosition{DraftID: 1}
	memory := positionMemory{position: before}
	machine := memory.machine(versioneddefinition.Change{Trigger: versioneddefinition.Publish})
	var hooks []string
	machine.Configure(false).OnExit(func(context.Context, ...any) error {
		hooks = append(hooks, "exit inactive")
		return nil
	})
	machine.Configure(true).OnEntry(func(context.Context, ...any) error {
		assert.Equal(t, ent.VersionPosition{Active: true, LiveID: before.DraftID}, memory.position)
		hooks = append(hooks, "enter active")
		return nil
	})

	err := machine.FireCtx(t.Context(), versioneddefinition.Publish)

	require.NoError(t, err)
	assert.Equal(t, []string{"exit inactive", "enter active"}, hooks)
	state, err := machine.State(t.Context())
	require.NoError(t, err)
	assert.Equal(t, true, state)
}

func TestBothInternalAndActivityChangesRefuseAStaleSnapshot(t *testing.T) {
	cases := []struct {
		name   string
		active bool
		change versioneddefinition.Change
	}{
		{"activation", false, versioneddefinition.Change{Trigger: versioneddefinition.Publish}},
		{"internal publication", true, versioneddefinition.Change{Trigger: versioneddefinition.Publish}},
		{"edit", true, versioneddefinition.Change{Trigger: versioneddefinition.Edit}},
		{"attach draft", true, versioneddefinition.Change{Trigger: versioneddefinition.Draft, DraftID: 4}},
		{"revert", true, versioneddefinition.Change{Trigger: versioneddefinition.Revert}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			before := ent.VersionPosition{Active: tc.active, LiveID: 1, DraftID: 2}
			memory := positionMemory{position: before}
			machine := memory.machine(tc.change)
			entered := false
			machine.Configure(true).OnEntry(func(context.Context, ...any) error {
				entered = true
				return nil
			})
			// A competing edit replaced the draft after this operation loaded its snapshot.
			memory.position.DraftID = 3
			concurrent := memory.position

			err := machine.FireCtx(t.Context(), tc.change.Trigger)

			require.ErrorIs(t, err, lifecycle.ErrInvalidTransition)
			assert.Equal(t, concurrent, memory.position)
			assert.False(t, entered)
		})
	}
}

func TestInternalAndActivityChangesPreserveStorageErrors(t *testing.T) {
	fault := errors.New("storage unavailable")
	for _, tc := range []struct {
		name   string
		active bool
	}{{"activation", false}, {"internal publication", true}} {
		t.Run(tc.name, func(t *testing.T) {
			before := ent.VersionPosition{Active: tc.active, LiveID: 1, DraftID: 2}
			machine := versioneddefinition.Machine(before, versioneddefinition.Change{Trigger: versioneddefinition.Publish}, refusals,
				func(context.Context, ent.VersionPosition) (bool, error) { return false, fault })

			err := machine.FireCtx(t.Context(), versioneddefinition.Publish)

			require.ErrorIs(t, err, fault)
		})
	}
}

func TestTheTableNamesEachRefusalInItsOrder(t *testing.T) {
	const live, draft = 1, 2
	discarded := ent.VersionPosition{Discarded: true, LiveID: live, DraftID: draft}
	archived := ent.VersionPosition{Archived: true, LiveID: live, DraftID: draft}
	cases := []struct {
		name    string
		before  ent.VersionPosition
		trigger versioneddefinition.Trigger
		stale   bool
		want    error
	}{
		{"an edit of a discarded object", discarded, versioneddefinition.Edit, true, refusals.NotFound},
		{"a publish of a discarded object", discarded, versioneddefinition.Publish, true, refusals.NotFound},
		{"a revert of a discarded object", discarded, versioneddefinition.Revert, false, refusals.NotFound},
		{"a deactivation of a discarded object", discarded, versioneddefinition.Deactivate, false, refusals.NotFound},
		{"an archive of a discarded object", discarded, versioneddefinition.Archive, false, refusals.NotFound},
		{"an unarchive of a discarded object", discarded, versioneddefinition.Unarchive, false, refusals.NotFound},
		{"an edit of an archived object", archived, versioneddefinition.Edit, true, refusals.Archived},
		{"a publish of an archived object", archived, versioneddefinition.Publish, true, refusals.Archived},
		{"a revert of an archived object", archived, versioneddefinition.Revert, false, refusals.Archived},
		{"a deactivation of an archived object", archived, versioneddefinition.Deactivate, false, refusals.Archived},
		{"a discard of an archived object", archived, versioneddefinition.Discard, false, refusals.Archived},
		{"a stale edit", ent.VersionPosition{LiveID: live}, versioneddefinition.Edit, true, refusals.RevisionChanged},
		{"a stale publish of nothing", ent.VersionPosition{}, versioneddefinition.Publish, true, refusals.RevisionChanged},
		{"a stale publish of what is live", ent.VersionPosition{Active: true, LiveID: live}, versioneddefinition.Publish, true, refusals.RevisionChanged},
		{"a stale revert of nothing", ent.VersionPosition{DraftID: draft}, versioneddefinition.Revert, true, refusals.RevisionChanged},
		{"a publish of nothing", ent.VersionPosition{}, versioneddefinition.Publish, false, refusals.NothingToPublish},
		{"a revert of the only draft", ent.VersionPosition{DraftID: draft}, versioneddefinition.Revert, false, refusals.NothingToRevert},
		{"a revert without a draft", ent.VersionPosition{Active: true, LiveID: live}, versioneddefinition.Revert, false, refusals.NothingToRevert},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			memory := positionMemory{position: tc.before}

			err := memory.fire(t.Context(), versioneddefinition.Change{Trigger: tc.trigger, Stale: tc.stale})

			require.ErrorIs(t, err, tc.want)
			require.ErrorIs(t, err, lifecycle.ErrInvalidTransition)
			assert.Equal(t, tc.before, memory.position)
		})
	}
}

func TestAMoveWithoutANamedRefusalIsABareRefusal(t *testing.T) {
	memory := positionMemory{position: ent.VersionPosition{}}

	err := memory.fire(t.Context(), versioneddefinition.Change{Trigger: versioneddefinition.Deactivate})

	require.ErrorIs(t, err, lifecycle.ErrInvalidTransition)
	for _, refusal := range []error{refusals.NotFound, refusals.Archived, refusals.NothingToPublish, refusals.NothingToRevert, refusals.RevisionChanged} {
		assert.NotErrorIs(t, err, refusal)
	}
}

// A move the table ignores calls no write: the lifecycle decides by that whether the work before
// the write (Merge, Publishable, Archivable) and the approval after it run at all.
func TestOnlyAMoveTheTableTakesWrites(t *testing.T) {
	cases := []struct {
		name   string
		before ent.VersionPosition
		change versioneddefinition.Change
		writes bool
	}{
		{"a publish of what is live and active", ent.VersionPosition{Active: true, LiveID: 1}, versioneddefinition.Change{Trigger: versioneddefinition.Publish}, false},
		{"a publish of a draft", ent.VersionPosition{Active: true, LiveID: 1, DraftID: 2}, versioneddefinition.Change{Trigger: versioneddefinition.Publish}, true},
		{"a publish of an inactive live version", ent.VersionPosition{LiveID: 1}, versioneddefinition.Change{Trigger: versioneddefinition.Publish}, true},
		{"an archive of an archived object", ent.VersionPosition{Archived: true, LiveID: 1}, versioneddefinition.Change{Trigger: versioneddefinition.Archive}, false},
		{"an archive of a kept object", ent.VersionPosition{LiveID: 1}, versioneddefinition.Change{Trigger: versioneddefinition.Archive}, true},
		{"an edit", ent.VersionPosition{LiveID: 1}, versioneddefinition.Change{Trigger: versioneddefinition.Edit}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			wrote := false
			machine := versioneddefinition.Machine(tc.before, tc.change, refusals,
				func(context.Context, ent.VersionPosition) (bool, error) {
					wrote = true
					return true, nil
				})

			err := machine.FireCtx(t.Context(), tc.change.Trigger)

			require.NoError(t, err)
			assert.Equal(t, tc.writes, wrote)
		})
	}
}
