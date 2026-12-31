package site_test

import (
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A version saved without ids comes back as a root path of typed Steps, the path and each Step given
// an id of its own (ADR 0122).
func TestSiteAutomationsCreateGivesThePathAndEachStepAnID(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteAutomationsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeNewAutomationForm(gofakeit.New(1))

	created, err := john.SiteAutomationsCreate(t.Context(), form, params)

	require.NoError(t, err)
	path := created.Draft.Value.Steps
	require.Equal(t, []siteapi.AutomationStepSumType{siteapi.EmailStepAutomationStepSum, siteapi.WaitStepAutomationStepSum}, stepTypes(path.Steps))
	emailID, waitID := path.Steps[0].OneOf.EmailStep.ID, path.Steps[1].OneOf.WaitStep.ID
	assert.NotEqual(t, siteapi.StepID{}, path.ID)
	assert.NotEqual(t, siteapi.StepID{}, emailID)
	assert.NotEqual(t, siteapi.StepID{}, waitID)
	assert.NotEqual(t, emailID, waitID)
}

// A save keeps the ids it sends, and a Step added then gets one of its own.
func TestSiteAutomationsUpdateKeepsTheIDsOfThePathAndItsSteps(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteAutomationsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), AutomationID: eid(fixtures.AutomationWinBackID)}
	form := fakeAutomationForm(gofakeit.New(1))
	form.Steps = winBackSteps(storedWinBackEmail(), siteapi.ApplyTagStepInput{Tag: "new"})

	updated, err := john.SiteAutomationsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	path := updated.Draft.Value.Steps
	require.Equal(t, []siteapi.AutomationStepSumType{
		siteapi.WaitStepAutomationStepSum, siteapi.EmailStepAutomationStepSum, siteapi.ApplyTagStepAutomationStepSum,
	}, stepTypes(path.Steps))
	addedID := path.Steps[2].OneOf.ApplyTagStep.ID
	assert.Equal(t, winBackPathID, path.ID)
	assert.Equal(t, winBackWaitID, path.Steps[0].OneOf.WaitStep.ID)
	assert.Equal(t, winBackEmailID, path.Steps[1].OneOf.EmailStep.ID)
	assert.NotContains(t, []siteapi.StepID{{}, winBackPathID, winBackWaitID, winBackEmailID}, addedID)
}
