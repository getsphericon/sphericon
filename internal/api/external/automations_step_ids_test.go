package external_test

import (
	"net/http"
	"testing"
	"uuid"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
)

var stepAuthorScopes = []apitokens.Scope{apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite}

var (
	keptPathID = automationstep.MustParseID("0f6b8d1e-6c2a-4a55-8f7e-3c1d2b4a5e60")
	keptStepID = automationstep.MustParseID("0f6b8d1e-6c2a-4a55-8f7e-3c1d2b4a5e61")
)

// stepIDs are the ids of a version's Steps, in order.
func stepIDs(p externalapi.AutomationPath) []string {
	ids := make([]string, len(p.Steps))
	for i := range p.Steps {
		ids[i] = externalStepID(&p.Steps[i])
	}
	return ids
}

// stepTypes are the kinds of the Steps, in order.
func stepTypes(steps []externalapi.AutomationStep) []externalapi.AutomationStepSumType {
	return lo.Map(steps, func(st externalapi.AutomationStep, _ int) externalapi.AutomationStepSumType { return st.OneOf.Type })
}

// pathStepTypes are the kinds of the Steps of a Branch's path, in order.
func pathStepTypes(steps []externalapi.PathStep) []externalapi.PathStepSumType {
	return lo.Map(steps, func(st externalapi.PathStep, _ int) externalapi.PathStepSumType { return st.OneOf.Type })
}

// splitPathStepTypes are the kinds of the Steps of a Split's path, in order.
func splitPathStepTypes(steps []externalapi.SplitPathStep) []externalapi.SplitPathStepSumType {
	return lo.Map(steps, func(st externalapi.SplitPathStep, _ int) externalapi.SplitPathStepSumType { return st.OneOf.Type })
}

func externalStepID(st *externalapi.AutomationStep) string {
	switch s := &st.OneOf; s.Type {
	case externalapi.EmailStepAutomationStepSum:
		return uuid.UUID(s.EmailStep.ID).String()
	case externalapi.WaitStepAutomationStepSum:
		return uuid.UUID(s.WaitStep.ID).String()
	case externalapi.ApplyTagStepAutomationStepSum:
		return uuid.UUID(s.ApplyTagStep.ID).String()
	case externalapi.RemoveTagStepAutomationStepSum:
		return uuid.UUID(s.RemoveTagStep.ID).String()
	case externalapi.HTTPStepAutomationStepSum:
		return uuid.UUID(s.HTTPStep.ID).String()
	case externalapi.TelegramStepAutomationStepSum:
		return uuid.UUID(s.TelegramStep.ID).String()
	case externalapi.EndStepAutomationStepSum:
		return uuid.UUID(s.EndStep.ID).String()
	default:
		return uuid.UUID(s.SMSStep.ID).String()
	}
}

// A version saved without ids comes back as a root path of typed Steps, the path and each Step
// given an id; the ids it was saved with are kept by the next save, and a Step added then gets one
// of its own (ADR 0122).
func TestExternalAutomationVersionIsARootPathOfTypedStepsWithIDs(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, stepAuthorScopes...)

	created, err := c.AutomationsCreate(ctx, &externalapi.CreateAutomationInput{
		Name: "Ids", Trigger: testhelper.ExternalTrigger("signup"),
		Steps: externalapi.NewOptAutomationPathInput(testhelper.ExternalPath(
			externalapi.EmailStepInput{Subject: "Hi", Doc: testhelper.ExternalBlocks(t, testhelper.ParagraphBlocks("Hi"))},
			externalapi.WaitStepInput{Seconds: 60},
		)),
	}, externalapi.AutomationsCreateParams{})
	require.NoError(t, err)

	first := created.Response.Draft.Value.Steps
	firstTypes := stepTypes(first.Steps)
	require.Equal(t, []externalapi.AutomationStepSumType{externalapi.EmailStepAutomationStepSum, externalapi.WaitStepAutomationStepSum}, firstTypes)
	assert.NotEmpty(t, first.ID, "the root path is given an id")
	assert.Equal(t, "Hi", first.Steps[0].OneOf.EmailStep.Subject)
	assert.EqualValues(t, 60, first.Steps[1].OneOf.WaitStep.Seconds)
	ids := stepIDs(first)
	assert.NotEmpty(t, ids[0])
	assert.NotEmpty(t, ids[1])
	assert.NotEqual(t, ids[0], ids[1])

	resent := testhelper.ExternalPath(
		externalapi.ApplyTagStepInput{Tag: "new"},
		externalapi.EmailStepInput{ID: externalapi.NewOptStepID(externalapi.StepID(uuid.MustParse(ids[0]))), Subject: "Hi again", Doc: testhelper.ExternalBlocks(t, testhelper.ParagraphBlocks("Hi"))},
		externalapi.WaitStepInput{ID: externalapi.NewOptStepID(externalapi.StepID(uuid.MustParse(ids[1]))), Seconds: 120},
	)
	resent.ID = externalapi.NewOptStepID(first.ID)
	updated, err := c.AutomationsUpdate(ctx, &externalapi.UpdateAutomationInput{
		Steps: externalapi.NewOptAutomationPathInput(resent),
	}, externalapi.AutomationsUpdateParams{AutomationID: created.Response.ID, IfMatch: testhelper.ETag(int64(created.Response.Revision))})
	require.NoError(t, err)

	second := updated.Response.Draft.Value.Steps
	assert.Equal(t, first.ID, second.ID, "the path keeps its id")
	secondTypes := stepTypes(second.Steps)
	require.Equal(t, []externalapi.AutomationStepSumType{
		externalapi.ApplyTagStepAutomationStepSum, externalapi.EmailStepAutomationStepSum, externalapi.WaitStepAutomationStepSum,
	}, secondTypes)
	got := stepIDs(second)
	assert.NotEmpty(t, got[0])
	assert.NotContains(t, ids, got[0], "an added Step gets an id of its own")
	assert.Equal(t, ids, got[1:], "each Step keeps the id it was saved with")
}

// An id the client minted is kept as it is.
func TestExternalAutomationKeepsTheIDsAClientMints(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, stepAuthorScopes...)
	path := testhelper.ExternalPath(externalapi.WaitStepInput{ID: externalapi.NewOptStepID(externalapi.StepID(keptStepID)), Seconds: 60})
	path.ID = externalapi.NewOptStepID(externalapi.StepID(keptPathID))

	created, err := c.AutomationsCreate(ctx, &externalapi.CreateAutomationInput{
		Name: "Minted", Trigger: testhelper.ExternalTrigger("signup"), Steps: externalapi.NewOptAutomationPathInput(path),
	}, externalapi.AutomationsCreateParams{})
	require.NoError(t, err)

	steps := created.Response.Draft.Value.Steps
	assert.EqualValues(t, keptPathID, steps.ID)
	assert.Equal(t, []string{keptStepID.String()}, stepIDs(steps))
}

// An id two Steps (or a Step and the path) share refuses the save. A malformed id is no StepID:
// ogen refuses it before the save (format uuid).
func TestExternalAutomationRefusesADuplicateStepID(t *testing.T) {
	cases := map[string]externalapi.AutomationPathInput{
		"duplicate": testhelper.ExternalPath(
			externalapi.WaitStepInput{ID: externalapi.NewOptStepID(externalapi.StepID(keptStepID)), Seconds: 60},
			externalapi.ApplyTagStepInput{ID: externalapi.NewOptStepID(externalapi.StepID(keptStepID)), Tag: "vip"},
		),
		"shared with the path": {
			ID:    externalapi.NewOptStepID(externalapi.StepID(keptStepID)),
			Steps: []externalapi.AutomationStepInput{testhelper.ExternalStep(externalapi.WaitStepInput{ID: externalapi.NewOptStepID(externalapi.StepID(keptStepID)), Seconds: 60})},
		},
	}
	for name, path := range cases {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.ExternalScoped(t, stepAuthorScopes...)

			_, err := c.AutomationsCreate(t.Context(), &externalapi.CreateAutomationInput{
				Name: "Bad ids", Trigger: testhelper.ExternalTrigger("signup"), Steps: externalapi.NewOptAutomationPathInput(path),
			}, externalapi.AutomationsCreateParams{})

			testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
		})
	}
}

// A Step is closed (ADR 0148): a field nobody declares, and a field of another kind, are a 400
// naming the path of the property, the Step by its index.
func TestExternalAutomationRefusesAFieldItsStepKindDoesNotHold(t *testing.T) {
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
			edited := env.ExternalVia(t, env.ScopedBearer(t, stepAuthorScopes...), externalapi.WithRequestEditor(testhelper.EditBody(func(body map[string]any) {
				steps := body["steps"].(map[string]any)["steps"].([]any)
				steps[1].(map[string]any)[tc.field] = 5
			})))

			_, err := edited.AutomationsCreate(t.Context(), &externalapi.CreateAutomationInput{
				Name: "Closed", Trigger: testhelper.ExternalTrigger("signup"),
				Steps: externalapi.NewOptAutomationPathInput(testhelper.ExternalPath(
					externalapi.WaitStepInput{Seconds: 60},
					externalapi.ApplyTagStepInput{Tag: "vip"},
				)),
			}, externalapi.AutomationsCreateParams{})

			refused := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
			assert.Contains(t, testhelper.FieldDetails(refused.Errors), testhelper.FieldPointer("steps.steps[1]."+tc.field))
		})
	}
}
