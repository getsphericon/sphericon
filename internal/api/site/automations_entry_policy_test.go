package site_test

import (
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// An Event Trigger's Entry policy and its cooldown in hours (ADR 0127, ADR 0206) are stored as sent.
func TestSiteAutomationsCreateKeepsTheEntryPolicyAndCooldown(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteAutomationsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeNewAutomationForm(gofakeit.New(1))
	form.Trigger.OneOf.EventTriggerInput.EntryPolicy = siteapi.NewOptEntryPolicy(siteapi.EntryPolicyAgain)
	form.Trigger.OneOf.EventTriggerInput.CooldownHours = siteapi.NewOptEntryCooldownHours(2)

	created, err := john.SiteAutomationsCreate(t.Context(), form, params)

	require.NoError(t, err)
	trigger := created.Draft.Value.Trigger.OneOf.EventTrigger
	assert.Equal(t, siteapi.EntryPolicyAgain, trigger.EntryPolicy)
	assert.Equal(t, siteapi.EntryCooldownHours(2), trigger.CooldownHours)
}

// A Trigger replaces its Entry policy with it: one written without them takes `once` and an hour, where
// the fixture Repeat purchase has `again` and a day.
func TestSiteAutomationsUpdateResetsTheEntryPolicyWithTheTrigger(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteAutomationsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), AutomationID: eid(fixtures.AutomationRepeatPurchaseID)}
	form := fakeAutomationForm(gofakeit.New(1))
	form.Trigger = siteapi.NewOptAutomationTriggerInput(testhelper.SiteTrigger("repeat_purchase_made"))

	updated, err := john.SiteAutomationsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	live, draft := updated.Live.Value.Trigger.OneOf.EventTrigger, updated.Draft.Value.Trigger.OneOf.EventTrigger
	assert.Equal(t, siteapi.EntryPolicyAgain, live.EntryPolicy)
	assert.Equal(t, siteapi.EntryCooldownHours(24), live.CooldownHours)
	assert.Equal(t, siteapi.EntryPolicyOnce, draft.EntryPolicy)
	assert.Equal(t, siteapi.EntryCooldownHours(1), draft.CooldownHours)
}

// A Contact's Enrollments in an Automation that enrolled her twice are each listed with their
// ordinal (fixture Repeat purchase: Alice's two).
func TestSiteEnrollmentsShowTheirOrdinal(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteEnrollmentsListParams{WorkspaceID: eid(fixtures.AcmeID), AutomationID: eid(fixtures.AutomationRepeatPurchaseID)}

	listed, err := john.SiteEnrollmentsList(t.Context(), params)

	require.NoError(t, err)
	ordinals := lo.SliceToMap(listed.Items, func(e siteapi.EnrollmentResource) (siteapi.EntityID, int32) { return e.ID, e.Ordinal })
	assert.Equal(t, map[siteapi.EntityID]int32{
		eid(fixtures.AutomationRunRepeatPurchaseFirstID):  1,
		eid(fixtures.AutomationRunRepeatPurchaseSecondID): 2,
	}, ordinals)
}
