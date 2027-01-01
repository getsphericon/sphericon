package automations_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/versioneddefinition"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
)

// Two Saves made on one revision: the second is refused with ErrRevisionChanged, and the draft's
// steps are the first's (ADR 0119).
func TestASaveOnARevisionAlreadyMovedPastIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*automations.Module](env)
	ctx := t.Context()
	s := scoped.New(env.DB, fixtures.AcmeID)
	read := env.AutomationRevision(ctx, t, fixtures.AutomationWinBackID)
	first := []automationstep.Payload{automationstep.ApplyTag{Tag: "first"}}
	second := []automationstep.Payload{automationstep.ApplyTag{Tag: "second"}}

	saved, err := m.Update(ctx, s, fixtures.AutomationWinBackID, automations.UpdateInput{Revision: new(read), Steps: steps(first...)})
	require.NoError(t, err)
	_, err = m.Update(ctx, s, fixtures.AutomationWinBackID, automations.UpdateInput{Revision: new(read), Steps: steps(second...)})

	require.ErrorIs(t, err, automations.ErrRevisionChanged)
	stored, err := m.Get(ctx, s, fixtures.AutomationWinBackID)
	require.NoError(t, err)
	storedSteps := draftSteps(t, stored)
	assert.Equal(t, first, storedSteps)
	assert.Equal(t, saved.Revision, stored.Revision)
}

// A Save that renames the Automation and edits its draft is one write of the row: it moves the
// revision once.
func TestARenameAndADraftEditMoveTheRevisionOnce(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*automations.Module](env)
	ctx := t.Context()
	s := scoped.New(env.DB, fixtures.AcmeID)
	read := env.AutomationRevision(ctx, t, fixtures.AutomationWinBackID)
	name := "Renamed"
	renamed := []automationstep.Payload{automationstep.ApplyTag{Tag: "renamed"}}

	saved, err := m.Update(ctx, s, fixtures.AutomationWinBackID, automations.UpdateInput{Revision: new(read), Name: &name, Steps: steps(renamed...)})

	require.NoError(t, err)
	assert.Equal(t, "Renamed", saved.Name)
	savedSteps := draftSteps(t, saved)
	assert.Equal(t, renamed, savedSteps)
	assert.Equal(t, read+1, saved.Revision)
}

// Publish made on a stale revision is refused and publishes nothing.
func TestAPublishOnARevisionAlreadyMovedPastPublishesNothing(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*automations.Module](env)
	ctx := t.Context()
	s := scoped.New(env.DB, fixtures.AcmeID)
	read := env.AutomationRevision(ctx, t, fixtures.AutomationWinBackID)
	name := "Moved meanwhile"
	_, err := m.Update(ctx, s, fixtures.AutomationWinBackID, automations.UpdateInput{Revision: new(read), Name: &name})
	require.NoError(t, err)

	_, err = m.Publish(ctx, s, fixtures.AutomationWinBackID, read)

	require.ErrorIs(t, err, automations.ErrRevisionChanged)
	stored, err := m.Get(ctx, s, fixtures.AutomationWinBackID)
	require.NoError(t, err)
	live, _ := versioneddefinition.LiveAndDraft(stored)
	assert.Nil(t, live, "nothing went live")
}
