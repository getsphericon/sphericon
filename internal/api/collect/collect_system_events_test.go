package collect_test

import (
	"net/http"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/go-faster/jx"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/customfield"
	collectapi "github.com/getsphericon/sphericon/gen/collect"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// fakePlanIdentifyForm is a claimed Identify that says the plan, as JSON, and a trait no Custom field is
// defined for.
func fakePlanIdentifyForm(f *gofakeit.Faker, email, plan string) *collectapi.CollectIdentifyInput {
	form := fakeCollectIdentifyForm(f)
	form.Email = collectapi.NewOptNilEmailAddress(collectapi.EmailAddress(email))
	form.Traits = collectapi.NewOptNilJSONObject(collectapi.JSONObject{"plan": jx.Raw(plan), "undefined_trait": jx.Raw(`"x"`)})
	return form
}

// An Identify records contact.field_changed for the defined Custom field whose stored value it
// changes (#897). A trait no Custom field is defined for is dropped, and no definition is made.
func TestIdentifyRecordsCustomFieldChanges(t *testing.T) {
	env := testhelper.Setup(t)
	form := fakePlanIdentifyForm(gofakeit.New(1), "planner@example.com", `"pro"`)

	err := env.CollectAcme(t).CollectIdentifyCreate(t.Context(), form)

	require.NoError(t, err)
	changes := env.FieldChanges(t)
	assert.Equal(t, []map[string]any{{"key": "plan", "value": "pro"}}, changes, "a value where there was none")
	declared := env.Unscoped.CustomField.Query().
		Where(customfield.WorkspaceID(fixtures.AcmeID), customfield.Key("undefined_trait")).ExistX(t.Context())
	assert.False(t, declared, "no Custom field is defined through the collect key")
}

// It is a claim (ADR 0171): it sets a value where there was none, and never replaces or clears one, so
// it records nothing of a value there is. Liam's plan is "pro".
func TestAClaimedIdentifyNeitherRepeatsReplacesNorClearsACustomField(t *testing.T) {
	for name, plan := range map[string]string{"the same value": `"pro"`, "another value": `"team"`, "a null": `null`} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			form := fakePlanIdentifyForm(gofakeit.New(1), fixtures.ContactLiamEmail, plan)

			err := env.CollectAcme(t).CollectIdentifyCreate(t.Context(), form)

			require.NoError(t, err)
			changes := env.FieldChanges(t)
			assert.Empty(t, changes)
			liam := env.Unscoped.Contact.GetX(t.Context(), fixtures.ContactLiamID)
			assert.Equal(t, "pro", liam.CustomFields["plan"])
		})
	}
}

// A customer's Event never claims an Enrollment's action.
func TestCollectRefusesAutomationActions(t *testing.T) {
	env := testhelper.Setup(t)
	tracked := fakeCollectEvent(gofakeit.New(1))
	tracked.Action = systemevent.AutomationCompleted
	form := fakeCollectEventsForm(tracked)

	// test writes: collecting a reserved action is the operation under test: its refusal is asserted
	err := testhelper.CollectEvents(t.Context(), env.CollectAcme(t), form)

	refused := testhelper.CollectRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, refused.Detail.Or(""), "reserved")
	published := env.QueuedEnvelopes(t)
	assert.Empty(t, published, "nothing is published")
}
