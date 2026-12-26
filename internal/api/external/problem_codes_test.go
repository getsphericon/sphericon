package external_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Every problem carries a code from the catalog, and an input the API refuses is a 400 whose
// `errors` list points, by JSON Pointer (RFC 6901), at each bad field, a nested one included
// (ADR 0222).
func TestExternalRefusedInputIs400WithPointersAndCodes(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	edited := env.ExternalVia(t, env.ScopedBearer(t, authorScopes...), externalapi.WithRequestEditor(testhelper.EditBody(func(body map[string]any) {
		body["variants"].([]any)[0].(map[string]any)["subjct"] = "Hello"
	})))

	// test writes: the create over /api is the operation under test: the problem code of the refusal
	_, err := testhelper.CreateEmailBroadcast(ctx, edited, &externalapi.CreateEmailBroadcastInput{
		Name:      "Typo",
		Variants:  testhelper.ExternalEmailVariants(externalapi.EmailBroadcastVariantInput{Subject: externalapi.NewOptString("Hello")}),
		SegmentID: externalapi.NewOptEntityID(entityIDString(fixtures.SegmentAllContactsAcmeID)),
	})

	refused := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, externalapi.ProblemCodeInvalidRequest, refused.Code)
	assert.Equal(t, []externalapi.FieldProblem{{
		Pointer: "/variants/0/subjct",
		Code:    externalapi.ProblemCodeUnknownProperty,
		Detail:  "unknown property: the contract does not declare it",
	}}, refused.Errors)
}

// A value the module refuses is placed by pointer too, with the catalog's code for a bad value.
func TestExternalRefusedValueNamesItsPointer(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeSegmentsWrite)

	_, err := c.SegmentsCreate(t.Context(), &externalapi.CreateSegmentInput{
		Name:      "",
		Condition: testhelper.ConditionInput[externalapi.SegmentConditionInput](t, `{"kind":"group","combinator":"and","entries":[]}`),
	}, externalapi.SegmentsCreateParams{})

	refused := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, externalapi.ProblemCodeInvalidRequest, refused.Code)
	assert.Equal(t, []string{"/name"}, lo.Map(refused.Errors, func(e externalapi.FieldProblem, _ int) string { return e.Pointer }))
	assert.Equal(t, []externalapi.ProblemCode{externalapi.ProblemCodeInvalidValue}, lo.Map(refused.Errors, func(e externalapi.FieldProblem, _ int) externalapi.ProblemCode { return e.Code }))
}

// An action the resource's state refuses is a 409 with a code of its own: here an Automation that
// live Enrollments still use cannot be archived.
func TestExternalActionTheStateRefusesIs409WithItsOwnCode(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeAutomationsWrite, apitokens.ScopeAutomationsRead)

	_, err := c.AutomationsArchive(t.Context(), externalapi.AutomationsArchiveParams{AutomationID: entityIDString(fixtures.AutomationWelcomeSeriesID)})

	refused := testhelper.ExternalRefusal(t, err, http.StatusConflict)
	assert.Equal(t, externalapi.ProblemCodeInUse, refused.Code)
}

// A resource of another Workspace is a 404, as one that does not exist is.
func TestExternalResourceOfAnotherWorkspaceIs404WithACode(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeAutomationsRead)

	_, err := c.AutomationsGet(t.Context(), externalapi.AutomationsGetParams{AutomationID: entityIDString(fixtures.AutomationGlobexID)})

	refused := testhelper.ExternalRefusal(t, err, http.StatusNotFound)
	assert.Equal(t, externalapi.ProblemCodeNotFound, refused.Code)
}

// The refusals that no module decides carry a code as well: a credential that does not hold, and
// a scope the token lacks.
func TestExternalAuthenticationAndPermissionProblemsCarryACode(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	_, err := env.ExternalAnonymous(t).AutomationsList(ctx, externalapi.AutomationsListParams{})
	unauthorized := testhelper.ExternalRefusal(t, err, http.StatusUnauthorized)
	_, err = env.ExternalScoped(t, apitokens.ScopeSegmentsRead).AutomationsList(ctx, externalapi.AutomationsListParams{})
	forbidden := testhelper.ExternalRefusal(t, err, http.StatusForbidden)

	assert.Equal(t, externalapi.ProblemCodeUnauthorized, unauthorized.Code)
	assert.Equal(t, externalapi.ProblemCodeForbidden, forbidden.Code)
}
