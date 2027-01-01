package versioneddefinition_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/definitionstate"
)

func TestAnArchivableVersionedStoreArchivesInactiveAndNeverDiscards(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	id := int64(fixtures.AutomationWinBackID)
	store := acme(env).Automation().VersionedStore()
	before, err := store.Read(ctx, id)
	require.NoError(t, err)
	after := before.VersionPosition
	after.Active = false
	after.Archived = true

	swapped, err := store.CompareAndSwap(ctx, before, after, time.Now(), nil)

	require.NoError(t, err)
	assert.True(t, swapped)
	archived, err := store.Read(ctx, id)
	require.NoError(t, err)
	assert.True(t, archived.Archived)
	assert.False(t, archived.Active)
	assert.False(t, archived.Discarded)
	restored := archived.VersionPosition
	restored.Archived = false
	swapped, err = store.CompareAndSwap(ctx, archived, restored, time.Now(), nil)
	require.NoError(t, err)
	assert.True(t, swapped)
	kept, err := store.Read(ctx, id)
	require.NoError(t, err)
	assert.False(t, kept.Archived)
	restored.Discarded = true
	_, err = store.CompareAndSwap(ctx, kept, restored, time.Now(), nil)
	require.ErrorIs(t, err, scoped.ErrNotDiscardable)
}

// A stale publication cannot revive an object another writer archived, even though the old
// and new positions have the same live pointer. The complete position is the conditional write.
func TestAVersionedStoreRefusesAStalePosition(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	id := int64(fixtures.AutomationWinBackID)
	store := acme(env).Automation().VersionedStore()
	before, err := store.Read(ctx, id)
	require.NoError(t, err)
	archived := before.VersionPosition
	archived.Active = false
	archived.Archived = true
	swapped, err := store.CompareAndSwap(ctx, before, archived, time.Now(), nil)
	require.NoError(t, err)
	require.True(t, swapped)

	swapped, err = store.CompareAndSwap(ctx, before, before.VersionPosition, time.Now(), nil)

	require.NoError(t, err)
	assert.False(t, swapped)
	stored, err := store.Read(ctx, id)
	require.NoError(t, err)
	assert.True(t, stored.Archived)
	assert.False(t, stored.Active)
}

// Even a writer leaving the activity state and the versions unchanged invalidates an older snapshot. This
// fences a rewrite of the existing draft against another move that read that draft earlier.
func TestAVersionedStoreRefusesAStaleRevisionWithTheSamePosition(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	id := int64(fixtures.AutomationWinBackID)
	store := acme(env).Automation().VersionedStore()
	before, err := store.Read(ctx, id)
	require.NoError(t, err)
	swapped, err := store.CompareAndSwap(ctx, before, before.VersionPosition, time.Now(), nil)
	require.NoError(t, err)
	require.True(t, swapped)

	swapped, err = store.CompareAndSwap(ctx, before, before.VersionPosition, time.Now(), nil)

	require.NoError(t, err)
	assert.False(t, swapped)
}

// The database keeps one live version and one draft per object, whoever writes the version: a
// second of either is refused by its partial unique index, not only by the owner's revision fence.
func TestTheDatabaseRefusesASecondLiveVersionOrDraft(t *testing.T) {
	for _, tc := range []struct {
		name  string
		state definitionstate.PublicationState
	}{
		{"live", definitionstate.PublicationStateLive},
		{"draft", definitionstate.PublicationStateDraft},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env := testhelper.Setup(t)
			ctx := t.Context()
			live := env.Unscoped.AutomationVersion.GetX(ctx, fixtures.AutomationWelcomeSeriesVersionID)

			// test writes: the insert of a second live version or draft is what the index refuses.
			err := env.Unscoped.AutomationVersion.Create().
				SetWorkspaceID(live.WorkspaceID).
				SetAutomationID(live.AutomationID).
				SetVersion(99).
				SetSteps(live.Steps).
				SetTriggerAction(live.TriggerAction).
				SetEntryPolicy(live.EntryPolicy).
				SetCooldownSeconds(live.CooldownSeconds).
				SetPublicationState(tc.state).
				Exec(ctx)

			require.True(t, ent.IsConstraintError(err), "a second %s version of one Automation: %v", tc.name, err)
		})
	}
}

// A superseded version is kept beside the live one and the draft: an object has any number of
// them, so they share no index.
func TestTheDatabaseKeepsAnyNumberOfSupersededVersions(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	live := env.Unscoped.AutomationVersion.GetX(ctx, fixtures.AutomationWelcomeSeriesVersionID)

	for _, number := range []int{97, 98} {
		// test writes: the inserts of superseded versions are what the indexes must let through.
		require.NoError(t, env.Unscoped.AutomationVersion.Create().
			SetWorkspaceID(live.WorkspaceID).
			SetAutomationID(live.AutomationID).
			SetVersion(number).
			SetSteps(live.Steps).
			SetTriggerAction(live.TriggerAction).
			SetEntryPolicy(live.EntryPolicy).
			SetCooldownSeconds(live.CooldownSeconds).
			SetPublicationState(definitionstate.PublicationStateSuperseded).
			Exec(ctx))
	}
}
