package site_test

import (
	"net/http"
	"testing"
	"uuid"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
)

// A version saved through /site without ids comes back as a root path of typed Steps, the path and
// each Step given an id; the next save keeps the ids it sends, and a Step added then gets one of
// its own (ADR 0122).
func TestSiteAutomationVersionIsARootPathOfTypedStepsWithIDs(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspaceID := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)

	created, err := c.SiteAutomationsCreate(ctx, &siteapi.CreateAutomationInput{
		Name: "Ids", Trigger: testhelper.SiteTrigger("signup"),
		Steps: testhelper.SitePathEdit(
			siteapi.EmailStepInput{Subject: "Hi", Doc: testhelper.SiteBlocks(t, testhelper.ParagraphBlocks("Hi"))},
			siteapi.WaitStepInput{Seconds: 60},
		),
	}, siteapi.SiteAutomationsCreateParams{WorkspaceID: workspaceID})
	require.NoError(t, err)

	first := created.Draft.Value.Steps
	firstTypes := stepTypes(first.Steps)
	require.Equal(t, []siteapi.AutomationStepSumType{siteapi.EmailStepAutomationStepSum, siteapi.WaitStepAutomationStepSum}, firstTypes)
	assert.NotEmpty(t, first.ID, "the root path is given an id")
	assert.Equal(t, "Hi", first.Steps[0].OneOf.EmailStep.Subject)
	assert.EqualValues(t, 60, first.Steps[1].OneOf.WaitStep.Seconds)
	ids := siteStepIDs(first)
	assert.NotEmpty(t, ids[0])
	assert.NotEmpty(t, ids[1])
	assert.NotEqual(t, ids[0], ids[1])

	resent := testhelper.SitePath(
		siteapi.ApplyTagStepInput{Tag: "new"},
		siteapi.EmailStepInput{ID: siteapi.NewOptStepID(siteapi.StepID(uuid.MustParse(ids[0]))), Subject: "Hi again", Doc: testhelper.SiteBlocks(t, testhelper.ParagraphBlocks("Hi"))},
		siteapi.WaitStepInput{ID: siteapi.NewOptStepID(siteapi.StepID(uuid.MustParse(ids[1]))), Seconds: 120},
	)
	resent.ID = siteapi.NewOptStepID(first.ID)
	updated, err := c.SiteAutomationsUpdate(ctx, &siteapi.SiteUpdateAutomationInput{
		Steps: siteapi.NewOptAutomationPathInput(resent),
	}, siteapi.SiteAutomationsUpdateParams{WorkspaceID: workspaceID, AutomationID: created.ID})
	require.NoError(t, err)

	second := updated.Draft.Value.Steps
	assert.Equal(t, first.ID, second.ID, "the path keeps its id")
	secondTypes := stepTypes(second.Steps)
	require.Equal(t, []siteapi.AutomationStepSumType{
		siteapi.ApplyTagStepAutomationStepSum, siteapi.EmailStepAutomationStepSum, siteapi.WaitStepAutomationStepSum,
	}, secondTypes)
	got := siteStepIDs(second)
	assert.NotEmpty(t, got[0])
	assert.NotContains(t, ids, got[0], "an added Step gets an id of its own")
	assert.Equal(t, ids, got[1:], "each Step keeps the id it was saved with")
}

var siteKeptStepID = automationstep.MustParseID("0f6b8d1e-6c2a-4a55-8f7e-3c1d2b4a5e61")

// An id two Steps (or a Step and the path) share refuses the save, naming the Step by its id and
// kind. A malformed id is no StepID: ogen refuses it before the save (format uuid).
func TestSiteAutomationRefusesADuplicateStepID(t *testing.T) {
	cases := map[string]struct {
		path  siteapi.AutomationPathInput
		names string
	}{
		"duplicate": {
			testhelper.SitePath(
				siteapi.WaitStepInput{ID: siteapi.NewOptStepID(siteapi.StepID(siteKeptStepID)), Seconds: 60},
				siteapi.ApplyTagStepInput{ID: siteapi.NewOptStepID(siteapi.StepID(siteKeptStepID)), Tag: "vip"},
			),
			"step " + siteKeptStepID.String() + " (apply_tag)",
		},
		"shared with the path": {
			siteapi.AutomationPathInput{
				ID:    siteapi.NewOptStepID(siteapi.StepID(siteKeptStepID)),
				Steps: []siteapi.AutomationStepInput{testhelper.SiteStep(siteapi.WaitStepInput{ID: siteapi.NewOptStepID(siteapi.StepID(siteKeptStepID)), Seconds: 60})},
			},
			"step " + siteKeptStepID.String() + " (wait)",
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.SiteActor(t, fixtures.OwnerJohnEmail)

			_, err := c.SiteAutomationsCreate(t.Context(), &siteapi.CreateAutomationInput{
				Name: "Bad ids", Trigger: testhelper.SiteTrigger("signup"), Steps: siteapi.NewOptAutomationPathInput(tc.path),
			}, siteapi.SiteAutomationsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})

			refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Contains(t, refused.Detail.Value, tc.names)
		})
	}
}

// A Step is closed (ADR 0148): a field nobody declares, and a field of another kind, are a 400
// naming the path of the property, the Step by its index.
func TestSiteAutomationRefusesAFieldItsStepKindDoesNotHold(t *testing.T) {
	cases := []struct {
		name  string
		field string
	}{
		{"unknown", "nope"},
		{"of another kind", "seconds"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := testhelper.Setup(t)
			edited := env.SiteActorVia(t, fixtures.OwnerJohnEmail, siteapi.WithRequestEditor(testhelper.EditBody(func(body map[string]any) {
				steps := body["steps"].(map[string]any)["steps"].([]any)
				steps[1].(map[string]any)[tc.field] = 5
			})))

			_, err := edited.SiteAutomationsCreate(t.Context(), &siteapi.CreateAutomationInput{
				Name: "Closed", Trigger: testhelper.SiteTrigger("signup"),
				Steps: testhelper.SitePathEdit(
					siteapi.WaitStepInput{Seconds: 60},
					siteapi.ApplyTagStepInput{Tag: "vip"},
				),
			}, siteapi.SiteAutomationsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})

			refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Contains(t, testhelper.FieldDetails(refused.Errors), testhelper.FieldPointer("steps.steps[1]."+tc.field))
		})
	}
}
