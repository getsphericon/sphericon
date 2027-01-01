package site_test

import (
	"net/http"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/automation"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

const waitUntilStepID = "6c1f3a2e-8d4b-4e5f-9a7c-1b2d3e4f5a11"

// A Wait until (ADR 0126) is stored as it was written, by time of day or by a Contact's date.
func TestSiteAutomationsCreateKeepsAWaitUntil(t *testing.T) {
	for name, until := range map[string]string{
		"time of day": `{"form":"time_of_day","localTime":"10:00","weekdays":["tuesday"]}`,
		"date":        `{"form":"date","field":{"kind":"customField","key":"trial_ends_at"},"recurrence":"yearly","offsetDays":-3,"localTime":"10:00"}`,
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteAutomationsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
			written := `{"id":"` + waitUntilStepID + `","type":"wait_until","until":` + until + `}`
			form := fakeNewAutomationForm(gofakeit.New(1))
			form.Steps = testhelper.SitePathEdit(testhelper.SiteWaitUntil(t, written))

			created, err := john.SiteAutomationsCreate(t.Context(), form, params)

			require.NoError(t, err)
			steps := created.Draft.Value.Steps.Steps
			require.Equal(t, []siteapi.AutomationStepSumType{siteapi.WaitUntilStepAutomationStepSum}, stepTypes(steps))
			stored := testhelper.JSONOf(t, &steps[0].OneOf.WaitUntilStep)
			assert.JSONEq(t, written, stored)
		})
	}
}

// drafteryWaitsPath is the path of the fixture Automation that holds every kind of wait, as /ui
// writes and reads it.
const drafteryWaitsPath = `{"id":"35000030-0000-4000-8000-000000000001","steps":[
	{"id":"35000030-0000-4000-8000-000000000002","type":"wait_for_event","name":"purchase","timeoutSeconds":259200,
		"awaits":{"kind":"event","matchers":[{"selection":{"kind":"customer","action":"order.created"},"filter":{"kind":"group","combinator":"and","entries":[
			{"kind":"property","key":"total","test":{"kind":"number","operator":"gt","value":100}}]}}]},
		"arrived":{"id":"35000030-0000-4000-8000-000000000003","steps":[{"id":"35000030-0000-4000-8000-000000000004","type":"apply_tag","tag":"buyer"}]},
		"timedOut":{"id":"35000030-0000-4000-8000-000000000005","steps":[]}},
	{"id":"35000030-0000-4000-8000-000000000006","type":"wait_until","until":{"form":"time_of_day","localTime":"10:00","weekdays":["tuesday"]}},
	{"id":"35000030-0000-4000-8000-000000000007","type":"wait_until","until":{"form":"date","field":{"kind":"birthday"},"recurrence":"yearly","offsetDays":-3,"localTime":"10:00"}},
	{"id":"35000030-0000-4000-8000-000000000008","type":"end"}]}`

// A Wait for event, a Wait until and an End sent back as they were read (ADR 0124, ADR 0126) are the
// Steps the draft holds: the save changes nothing, and the revision stays.
func TestSiteAutomationsUpdateWithTheStoredWaitsIsNoChange(t *testing.T) {
	env := testhelper.Setup(t)
	dora := env.SiteActor(t, fixtures.DrafteryOwnerDoraEmail)
	params := siteapi.SiteAutomationsUpdateParams{WorkspaceID: eid(fixtures.DrafteryID), AutomationID: eid(fixtures.AutomationDrafteryWaitsID)}
	form := &siteapi.SiteUpdateAutomationInput{
		Steps: siteapi.NewOptAutomationPathInput(testhelper.ConditionInput[siteapi.AutomationPathInput](t, drafteryWaitsPath)),
	}

	saved, err := dora.SiteAutomationsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	stored := testhelper.JSONOf(t, &saved.Draft.Value.Steps)
	assert.JSONEq(t, drafteryWaitsPath, stored)
	assert.Equal(t, siteapi.Revision(1), saved.Revision)
}

// A Wait until that cannot be kept refuses the save, naming the Step and the field of it, where the
// frontend shows the reason under the input.
func TestSiteAutomationsCreateRefusesAWaitUntil(t *testing.T) {
	for name, tc := range map[string]struct {
		until, named string
		fields       map[string]string
	}{
		"on a repeated weekday": {
			`{"form":"time_of_day","localTime":"09:00","weekdays":["friday","friday"]}`, "(wait_until)",
			map[string]string{"steps.steps[0]": `repeated weekday: "friday"`},
		},
		"on an unknown Custom field": {
			`{"form":"date","field":{"kind":"customField","key":"renews_on"},"recurrence":"yearly","offsetDays":0,"localTime":"10:00"}`, "renews_on",
			map[string]string{"steps.steps[0].until.field": `the Workspace has no Custom field "renews_on"`},
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteAutomationsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
			form := fakeNewAutomationForm(gofakeit.New(1))
			form.Steps = testhelper.SitePathEdit(testhelper.SiteWaitUntil(t, `{"id":"`+waitUntilStepID+`","type":"wait_until","until":`+tc.until+`}`))

			_, err := john.SiteAutomationsCreate(t.Context(), form, params)

			refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Contains(t, testhelper.SiteMessage(refused), waitUntilStepID)
			assert.Contains(t, testhelper.SiteMessage(refused), tc.named)
			assert.Equal(t, tc.fields, map[string]string(refused.Fields))
			stored := env.Unscoped.Automation.Query().Where(automation.Name(string(form.Name))).IDsX(t.Context())
			assert.Empty(t, stored)
		})
	}
}
