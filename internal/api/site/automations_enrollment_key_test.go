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

// An Event Trigger's Enrollment key (ADR 0165) is stored trimmed, and a blank one, as the frontend's
// input leaves it, is none (ADR 0206).
func TestSiteAutomationsCreateTrimsTheEnrollmentKey(t *testing.T) {
	for name, tc := range map[string]struct{ typed, stored string }{
		"padded": {" order_id ", "order_id"},
		"blank":  {"  ", ""},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteAutomationsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
			form := fakeNewAutomationForm(gofakeit.New(1))
			form.Trigger.OneOf.EventTriggerInput.EnrollmentKey = siteapi.NewOptString(tc.typed)

			created, err := john.SiteAutomationsCreate(t.Context(), form, params)

			require.NoError(t, err)
			assert.Equal(t, tc.stored, created.Draft.Value.Trigger.OneOf.EventTrigger.EnrollmentKey)
		})
	}
}

// A Trigger replaces its Enrollment key with it: one written without a key removes the key.
func TestSiteAutomationsUpdateRemovesTheEnrollmentKeyWithTheTrigger(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteAutomationsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), AutomationID: eid(fixtures.AutomationOrderSeriesID)}
	form := fakeAutomationForm(gofakeit.New(1))
	form.Trigger = siteapi.NewOptAutomationTriggerInput(testhelper.SiteTrigger("order_series_placed"))

	updated, err := john.SiteAutomationsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, "order_id", updated.Live.Value.Trigger.OneOf.EventTrigger.EnrollmentKey)
	assert.Empty(t, updated.Draft.Value.Trigger.OneOf.EventTrigger.EnrollmentKey)
}

// Each of a Contact's Enrollments in a keyed Automation shows its key value (fixture Order series:
// Alice's orders A and B).
func TestSiteEnrollmentsShowTheirKeyValue(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteEnrollmentsListParams{WorkspaceID: eid(fixtures.AcmeID), AutomationID: eid(fixtures.AutomationOrderSeriesID)}

	listed, err := john.SiteEnrollmentsList(t.Context(), params)

	require.NoError(t, err)
	keys := lo.SliceToMap(listed.Items, func(e siteapi.EnrollmentResource) (siteapi.EntityID, string) { return e.ID, e.KeyValue.Or("") })
	assert.Equal(t, map[siteapi.EntityID]string{
		eid(fixtures.AutomationRunOrderSeriesAID): "A",
		eid(fixtures.AutomationRunOrderSeriesBID): "B",
	}, keys)
}
