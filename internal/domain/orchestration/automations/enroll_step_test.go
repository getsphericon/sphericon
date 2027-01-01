package automations_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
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
	s := scoped.New(env.DB, fixtures.EnrollStepID)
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
	s := scoped.New(env.DB, fixtures.EnrollStepID)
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
	require.ErrorIs(t, publishErr, automations.ErrInvalidStep, "Publish refuses an archived target")
	fields := refusedFields(t, publishErr)
	assert.Equal(t, []string{"steps.steps[0].automationId"}, fields)
}

// An Enroll step holds its target from inside a path of a fork as from the root path.
func TestAnAutomationEnrolledInFromAPathOfAForkIsNotArchived(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*automations.Module](env)
	s := scoped.New(env.DB, fixtures.EnrollStepID)
	ctx := t.Context()
	source, target := int64(fixtures.AutomationEnrollSourceID), int64(fixtures.AutomationEnrollTargetID)
	for _, other := range []int64{fixtures.AutomationEnrollSourceSecondID, fixtures.AutomationEnrollSourceThirdID} {
		// test writes: an inactive Automation holds nothing, so only the nested Enroll step is left
		_, err := m.Deactivate(ctx, s, other)
		require.NoError(t, err)
	}
	steps := automationstep.Root(automationstep.New(automationstep.Split{Paths: []automationstep.SplitPath{
		{Weight: 50, Steps: enrollingIn(target).Steps},
		{Weight: 50, Steps: []automationstep.Step{}},
	}}))
	drafted, err := m.Update(ctx, s, source, automations.UpdateInput{Steps: &steps})
	require.NoError(t, err)
	// test writes: the Publish puts the nested Enroll step in the live version the Archive reads
	_, err = m.Publish(ctx, s, source, drafted.Revision)
	require.NoError(t, err)

	_, archiveErr := m.Archive(ctx, s, target)

	refused, ok := liveuse.As(archiveErr)
	require.True(t, ok)
	assert.Equal(t, []liveuse.User{{Kind: liveuse.Automation, ID: source, Name: "Enroll Source"}}, refused.Users)
}

// An Enroll step naming an Automation whose live version has a date Trigger is refused on save and
// on Publish, naming it (ADR 0126): no Enrollment exists without an occurrence to count. Only the
// target's live version is read: a date Trigger in its draft does not refuse.
func TestAnEnrollStepNamingADateTriggeredAutomationIsRefusedOnSaveAndPublish(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*automations.Module](env)
	s := scoped.New(env.DB, fixtures.EnrollStepID)
	ctx := t.Context()
	source, target := int64(fixtures.AutomationEnrollSourceInactiveID), int64(fixtures.AutomationEnrollTargetID)
	dated := int64(fixtures.AutomationEnrollTargetDatedID)

	_, saveErr := m.Update(ctx, s, source, automations.UpdateInput{Steps: enrollingIn(dated)})

	require.ErrorIs(t, saveErr, automations.ErrInvalidStep)
	require.ErrorContains(t, saveErr, "Enroll TargetDated")

	// The draft of the target holds a date Trigger; its live version is still an Event Trigger.
	_, err := m.Update(ctx, s, target, automations.UpdateInput{Trigger: automations.DateTrigger{Date: birthday(0, "10:00")}})
	require.NoError(t, err)
	drafted, err := m.Update(ctx, s, source, automations.UpdateInput{Steps: enrollingIn(target)})
	require.NoError(t, err, "a target's draft is not read")

	// The target publishes its date Trigger after the save: Publish reads the target's live version.
	for _, holder := range []int64{fixtures.AutomationEnrollSourceID, fixtures.AutomationEnrollSourceSecondID, fixtures.AutomationEnrollSourceThirdID} {
		// test writes: an inactive Automation holds nothing, so the target's Publish below is not refused by it
		_, err := m.Deactivate(ctx, s, holder)
		require.NoError(t, err)
	}
	// test writes: the Publish moves the target's date Trigger live before the source's Publish reads it
	_, err = m.Publish(ctx, s, target, testhelper.AutomationRevisionIn(ctx, t, s, target))
	require.NoError(t, err)
	_, publishErr := m.Publish(ctx, s, source, drafted.Revision)

	require.ErrorIs(t, publishErr, automations.ErrInvalidStep)
	require.ErrorContains(t, publishErr, "Enroll Target")
}

// Publishing a date Trigger on an Automation an active Automation's live version enrolls into is
// refused, naming them; once they are deactivated, the Publish succeeds (decision 8 of #1773).
func TestAnAutomationAnActiveAutomationEnrollsInIsRefusedItsDateTrigger(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*automations.Module](env)
	s := scoped.New(env.DB, fixtures.EnrollStepID)
	ctx := t.Context()
	target := int64(fixtures.AutomationEnrollTargetID)
	_, err := m.Update(ctx, s, target, automations.UpdateInput{Trigger: automations.DateTrigger{Date: birthday(0, "10:00")}})
	require.NoError(t, err)
	holders := []int64{fixtures.AutomationEnrollSourceID, fixtures.AutomationEnrollSourceSecondID, fixtures.AutomationEnrollSourceThirdID}

	// test writes: the Publish is the operation under test
	_, refused := m.Publish(ctx, s, target, testhelper.AutomationRevisionIn(ctx, t, s, target))

	require.ErrorIs(t, refused, automations.ErrDateTriggerEnrolledInto)
	for _, name := range []string{"Enroll Source", "Enroll SourceSecond", "Enroll SourceThird"} {
		require.ErrorContains(t, refused, name)
	}
	for _, holder := range holders {
		// test writes: an inactive Automation holds nothing
		_, err := m.Deactivate(ctx, s, holder)
		require.NoError(t, err)
	}
	// test writes: the Publish is the operation under test
	_, published := m.Publish(ctx, s, target, testhelper.AutomationRevisionIn(ctx, t, s, target))
	require.NoError(t, published)
}
