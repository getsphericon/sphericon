package external_test

import (
	"net/http"
	"testing"
	"uuid"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automation"
	"github.com/getsphericon/sphericon/ent/automationversion"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
)

// The ids the HTTP steps of these tests are written with.
const (
	couponCallID  = "5c1e2d3f-4a5b-4c6d-8e7f-0a1b2c3d4e01"
	loyaltyCallID = "5c1e2d3f-4a5b-4c6d-8e7f-0a1b2c3d4e02"
)

// call is an HTTP step named name, with the id given, as a client writes it.
func call(id, name string) externalapi.HTTPStepInput {
	return externalapi.HTTPStepInput{
		ID:   externalapi.NewOptStepID(externalapi.StepID(uuid.MustParse(id))),
		Name: externalapi.StepName(name),
		Body: "{}",
		URL:  externalapi.NewOptString("https://hooks.example.com/coupons"),
	}
}

// saveCalls creates an Automation whose root path holds the Steps given.
func saveCalls(t *testing.T, c *externalapi.Client, steps ...any) (*externalapi.AutomationResource, error) {
	t.Helper()
	// test writes: saving the HTTP steps through /api is the operation under test: every caller asserts what the save keeps or the refusal of the step name
	return testhelper.ResponseOf(c.AutomationsCreate(t.Context(), &externalapi.CreateAutomationInput{
		Name: "Your coupon", Trigger: testhelper.ExternalTrigger("signup"), Steps: testhelper.ExternalPathEdit(steps...),
	}, externalapi.AutomationsCreateParams{}))
}

// editCalls writes the Steps of the draft of the fixture Automation id, at its first revision.
func editCalls(t *testing.T, c *externalapi.Client, id int64, steps ...any) error {
	t.Helper()
	// test writes: editing the Automation through /api is the operation under test: each caller asserts the refusal of a step name another step holds
	_, err := c.AutomationsUpdate(t.Context(), &externalapi.UpdateAutomationInput{Steps: testhelper.ExternalPathEdit(steps...)},
		externalapi.AutomationsUpdateParams{AutomationID: entityIDString(id), IfMatch: testhelper.ETag(1)})
	return err
}

// assertNoDraft asserts the Automation has no draft: a refused edit stored nothing.
func assertNoDraft(t *testing.T, env *testhelper.TestEnv, automationID int64) {
	t.Helper()
	stored := env.Unscoped.Automation.Query().Where(automation.ID(automationID)).WithLiveAndDraftVersions().OnlyX(t.Context())
	assert.Nil(t, stored.DraftVersion())
}

// A name is unique among an Automation's HTTP steps and Wait for events (ADR 0161): two Steps with
// one name are refused, naming both.
func TestExternalAutomationRefusesTwoStepsOfOneHTTPName(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, stepAuthorScopes...)
	for name, tc := range map[string]struct {
		second        any
		refused, kind string
	}{
		"an HTTP step":     {call(loyaltyCallID, "coupon"), loyaltyCallID, "http"},
		"a Wait for event": {purchaseWait(t, waitForEventID, "coupon"), waitForEventID, "wait_for_event"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := saveCalls(t, c, call(couponCallID, "coupon"), tc.second)

			detail := refusedNaming(t, err, tc.refused, tc.kind)
			assert.Contains(t, detail, couponCallID)
			assertNoAutomationNamed(t, env, fixtures.AcmeID, "Your coupon")
		})
	}
}

// The HTTP step of the fixture Enrolling coupon Automation, named coupon.
const enrollingCouponCallID = "94730000-0000-4000-8000-000000000011"

// storedSteps are the Steps of every version of the fixture Automation, the oldest first.
func storedSteps(t *testing.T, env *testhelper.TestEnv, automationID int64) []automationstep.Path {
	t.Helper()
	versions := env.Unscoped.AutomationVersion.Query().Where(automationversion.AutomationID(automationID)).
		Order(ent.Asc(automationversion.FieldID)).AllX(t.Context())
	return lo.Map(versions, func(v *ent.AutomationVersion, _ int) automationstep.Path { return v.Steps })
}

// An HTTP step's name is its Step's for the Automation's life (ADR 0161): renaming it is refused, of
// an Automation that was never published as of a live one.
func TestExternalAutomationRefusesRenamingAnHTTPStep(t *testing.T) {
	for name, tc := range map[string]struct {
		workspaceID, automationID int64
		stepID, held              string
	}{
		"published":       {fixtures.EnrollingID, fixtures.AutomationEnrollingCouponID, enrollingCouponCallID, `"coupon"`},
		"never published": {fixtures.AcmeID, fixtures.AutomationSealedDraftID, "01900000-0000-0000-0000-000000000001", `"notify"`},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.ExternalWithToken(t, env.ScopedBearerFor(t, tc.workspaceID, apitokens.ScopeAutomationsWrite))
			before := storedSteps(t, env, tc.automationID)

			err := editCalls(t, c, tc.automationID, call(tc.stepID, "voucher"))

			detail := refusedNaming(t, err, tc.stepID, "http")
			assert.Contains(t, detail, tc.held)
			after := storedSteps(t, env, tc.automationID)
			assert.Equal(t, before, after)
		})
	}
}

// A new HTTP step takes no name a step of a published version held.
func TestExternalAutomationRefusesANewStepTheNameAPublishedHTTPStepHolds(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.EnrollingID, apitokens.ScopeAutomationsWrite))

	err := editCalls(t, c, fixtures.AutomationEnrollingCouponID, call(loyaltyCallID, "coupon"))

	detail := refusedNaming(t, err, loyaltyCallID, "http")
	assert.Contains(t, detail, enrollingCouponCallID)
	assertNoDraft(t, env, fixtures.AutomationEnrollingCouponID)
}

// responseIs is a Branch path's test that the code the HTTP step name kept is X1.
func responseIs(t *testing.T, name string) string {
	t.Helper()
	var equalsX1 externalapi.EventPropertyTestInput
	require.NoError(t, equalsX1.UnmarshalJSON([]byte(`{"kind":"text","operator":"eq","value":"X1"}`)))
	leaf := testhelper.JSONOf(t, &externalapi.BranchPropertyLeafInput{
		Kind: externalapi.BranchPropertyLeafInputKindProperty,
		Of: externalapi.BranchPropertySourceInput{OneOf: externalapi.NewHTTPSourceInputBranchPropertySourceInputSum(externalapi.HTTPSourceInput{
			Kind: externalapi.HTTPSourceInputKindHTTP, Name: externalapi.StepName(name),
		})},
		Key: "code", Test: equalsX1,
	})
	return testhelper.GroupOf(t, conditiontree.And, leaf)
}

// branchOn is a Branch whose one path holds the Condition written as doc, as a client writes it.
func branchOn(t *testing.T, doc string) externalapi.BranchStepInput {
	t.Helper()
	return externalapi.BranchStepInput{
		Type:      externalapi.BranchStepInputTypeBranch,
		Paths:     []externalapi.BranchPathInput{{Condition: testhelper.ConditionInput[externalapi.BranchConditionInput](t, doc), Steps: []externalapi.PathStepInput{}}},
		Otherwise: externalapi.AutomationPathInput{Steps: []externalapi.AutomationStepInput{}},
	}
}

// A Branch may test the response of an HTTP step that can come before it.
func TestExternalAutomationBranchTestsAnEarlierHTTPStepsResponse(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, stepAuthorScopes...)
	branch := branchOn(t, responseIs(t, "coupon"))

	created, err := saveCalls(t, c, call(couponCallID, "coupon"), branch)

	require.NoError(t, err)
	assertStoredAutomation(t, env, created, "Your coupon")
}

// One naming an HTTP step after it, or none of the version, is refused, naming the Branch.
func TestExternalAutomationRefusesABranchOnAResponseNotYetThere(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, stepAuthorScopes...)
	for name, tc := range map[string]struct {
		steps []any
		named string
	}{
		"a later step's": {[]any{branchOn(t, responseIs(t, "coupon")), call(couponCallID, "coupon")}, `"coupon"`},
		"no step's":      {[]any{call(couponCallID, "coupon"), branchOn(t, responseIs(t, "loyalty"))}, `"loyalty"`},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := saveCalls(t, c, tc.steps...)

			detail := refusedNaming(t, err, "", "branch")
			assert.Contains(t, detail, tc.named)
			assertNoAutomationNamed(t, env, fixtures.AcmeID, "Your coupon")
		})
	}
}

// An Enrollment returns the response its HTTP step kept by the Step's name while it runs.
func TestExternalEnrollmentReturnsTheKeptResponseWhileItRuns(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.EnrollingID, apitokens.ScopeContactsRead, apitokens.ScopeEnrollmentsRead))
	params := externalapi.EnrollmentsGetParams{EnrollmentID: entityIDString(fixtures.AutomationRunEnrollingCouponCallingID)}

	running, err := c.EnrollmentsGet(t.Context(), params)

	require.NoError(t, err)
	names := lo.Map(running.HTTP, func(r externalapi.KeptResponse, _ int) string { return r.Name })
	require.Equal(t, []string{"coupon"}, names)
	kept := running.HTTP[0]
	assert.Equal(t, int32(http.StatusOK), kept.Status)
	code := testhelper.JSONValue[string](t, kept.Body.Value["code"])
	assert.Equal(t, "X1", code)
	assert.False(t, kept.Dropped.Set)
}

func TestExternalEnrollmentsAreListedWithTheKeptResponse(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.EnrollingID, apitokens.ScopeContactsRead, apitokens.ScopeEnrollmentsRead))
	params := externalapi.EnrollmentsListParams{AutomationID: entityIDString(fixtures.AutomationEnrollingCouponID)}

	listed, err := c.EnrollmentsList(t.Context(), params)

	require.NoError(t, err)
	listedIDs := lo.Map(listed.Items, func(e externalapi.EnrollmentResource, _ int) int64 { return testhelper.Key(e.ID) })
	require.Equal(t, []int64{fixtures.AutomationRunEnrollingCouponCallingID}, listedIDs)
	names := lo.Map(listed.Items[0].HTTP, func(r externalapi.KeptResponse, _ int) string { return r.Name })
	require.Equal(t, []string{"coupon"}, names)
	code := testhelper.JSONValue[string](t, listed.Items[0].HTTP[0].Body.Value["code"])
	assert.Equal(t, "X1", code)
}

// The kept response is cleared when the Enrollment ends.
func TestExternalEndedEnrollmentReturnsNoKeptResponse(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.EnrollingID, apitokens.ScopeContactsRead, apitokens.ScopeEnrollmentsRead))
	params := externalapi.EnrollmentsGetParams{EnrollmentID: entityIDString(fixtures.AutomationRunEnrollingCouponCallingID)}
	// test writes: the exit on subscription.cancelled is the operation under test.
	recordFor(t, env, "subscription.cancelled", nil)

	ended, err := c.EnrollmentsGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, externalapi.EnrollmentProgressStateExited, ended.ProgressState)
	assert.Empty(t, ended.HTTP)
}

// A body the step could not keep is returned as dropped, with why, and no body.
func TestExternalEnrollmentsSayWhyAnHTTPStepDroppedTheBody(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.EnrollingID, apitokens.ScopeContactsRead, apitokens.ScopeEnrollmentsRead))
	runID := int64(fixtures.AutomationRunEnrollingCouponArrayID)

	running, err := c.EnrollmentsGet(t.Context(), externalapi.EnrollmentsGetParams{EnrollmentID: entityIDString(runID)})

	require.NoError(t, err)
	names := lo.Map(running.HTTP, func(r externalapi.KeptResponse, _ int) string { return r.Name })
	require.Equal(t, []string{"coupon"}, names)
	assert.False(t, running.HTTP[0].Body.Set)
	assert.Equal(t, externalapi.NewOptHTTPBodyDropped(externalapi.HTTPBodyDroppedNotObject), running.HTTP[0].Dropped)
}
