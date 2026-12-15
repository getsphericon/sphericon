package automations_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/liveuse"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
)

// enrollingIn is the steps of one Enroll step naming the Automation.
func enrollingIn(automationID int64) *automationstep.Path {
	return &automationstep.Path{ID: automationstep.NewID(), Steps: []automationstep.Step{
		automationstep.New(automationstep.Enroll{AutomationID: automationID}),
	}}
}

// A save refuses an Enroll step that names its own Automation or one the Workspace does not have.
func TestASaveRefusesAnEnrollStepNamingItsOwnAutomationOrAStrangers(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*automations.Module](env)
	s := env.DB.Scoped(fixtures.EnrollStepID)
	source := int64(fixtures.AutomationEnrollSourceID)

	_, ownErr := m.Update(t.Context(), s, source, automations.UpdateInput{Steps: enrollingIn(source)})
	_, strangerErr := m.Update(t.Context(), s, source, automations.UpdateInput{Steps: enrollingIn(fixtures.AutomationWelcomeSeriesID)})
	_, keptErr := m.Update(t.Context(), s, source, automations.UpdateInput{Steps: enrollingIn(fixtures.AutomationEnrollTargetID)})

	require.ErrorIs(t, ownErr, automations.ErrInvalidStep)
	require.ErrorIs(t, strangerErr, automations.ErrInvalidStep)
	require.NoError(t, keptErr)
}

// An Automation an active Automation's live version enrolls in is not archived, and the refusal
// names it; once that Automation is deactivated, the archive succeeds. Publishing a version whose
// target is archived is refused.
func TestAnAutomationAnActiveAutomationEnrollsInIsNotArchived(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*automations.Module](env)
	s := env.DB.Scoped(fixtures.EnrollStepID)
	ctx := t.Context()
	target := int64(fixtures.AutomationEnrollTargetID)
	// Source, SourceSecond and SourceThird all enroll in Target; the others hold nothing of it.
	holders := []liveuse.User{
		{Kind: liveuse.Automation, ID: fixtures.AutomationEnrollSourceID, Name: "Enroll Source"},
		{Kind: liveuse.Automation, ID: fixtures.AutomationEnrollSourceSecondID, Name: "Enroll SourceSecond"},
		{Kind: liveuse.Automation, ID: fixtures.AutomationEnrollSourceThirdID, Name: "Enroll SourceThird"},
	}

	_, err := m.Archive(ctx, s, target)
	refused, ok := liveuse.As(err)
	require.True(t, ok)
	assert.Equal(t, holders, refused.Users)

	for _, holder := range holders {
		// test writes: the deactivation is the operation under test: an inactive Automation holds nothing
		_, err := m.Deactivate(ctx, s, holder.ID)
		require.NoError(t, err)
	}
	archived, err := m.Archive(ctx, s, target)
	require.NoError(t, err, "an inactive Automation holds nothing")
	assert.NotNil(t, archived.ArchivedAt)

	drafted, err := m.Update(ctx, s, fixtures.AutomationEnrollSourceInactiveID, automations.UpdateInput{Steps: enrollingIn(target)})
	require.NoError(t, err, "a save keeps the archived target the Workspace's own")
	_, publishErr := m.Publish(ctx, s, drafted.ID, drafted.Revision)
	assert.ErrorIs(t, publishErr, automations.ErrInvalidStep, "Publish refuses an archived target")
}
