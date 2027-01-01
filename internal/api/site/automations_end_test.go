package site_test

import (
	"testing"
	"uuid"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// An End is a Step of its own with no fields but its id (ADR 0124): a path that ends with one keeps it.
func TestSiteAutomationsCreateKeepsAnEnd(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteAutomationsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	endID := siteapi.StepID(uuid.MustParse("0f6b8d1e-6c2a-4a55-8f7e-3c1d2b4a5e71"))
	form := fakeNewAutomationForm(gofakeit.New(1))
	form.Steps = testhelper.SitePathEdit(siteapi.WaitStepInput{Seconds: 60}, siteapi.EndStepInput{ID: siteapi.NewOptStepID(endID)})

	created, err := john.SiteAutomationsCreate(t.Context(), form, params)

	require.NoError(t, err)
	steps := created.Draft.Value.Steps.Steps
	require.Equal(t, []siteapi.AutomationStepSumType{siteapi.WaitStepAutomationStepSum, siteapi.EndStepAutomationStepSum}, stepTypes(steps))
	assert.Equal(t, endID, steps[1].OneOf.EndStep.ID)
}
