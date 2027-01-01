package external_test

import (
	"net/http"
	"slices"
	"testing"
	"uuid"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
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

// editCalls writes the Steps of the Automation's draft.
func editCalls(t *testing.T, c *externalapi.Client, a *externalapi.AutomationResource, steps ...any) (*externalapi.AutomationResource, error) {
	t.Helper()
	// test writes: editing the saved Automation through /api is the operation under test: both callers assert the refusal of a step name another step holds
	return testhelper.ResponseOf(c.AutomationsUpdate(t.Context(), &externalapi.UpdateAutomationInput{Steps: testhelper.ExternalPathEdit(steps...)},
		externalapi.AutomationsUpdateParams{AutomationID: a.ID, IfMatch: testhelper.ETag(int64(a.Revision))}))
}

// An HTTP step's name is its Step's for the Automation's life (ADR 0161): renaming it, giving two of
// them one name, giving a Wait for event the name an HTTP step holds, and giving a new one the name
// an HTTP step of an earlier version had are refused, naming the Step: a name is unique in the
// Automation.
func TestExternalAutomationRefusesAnHTTPStepNameThatIsNotItsOwn(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, append(slices.Clone(stepAuthorScopes), apitokens.ScopeAutomationsPublish)...)
	ctx := t.Context()

	_, twice := saveCalls(t, c, call(couponCallID, "coupon"), call(loyaltyCallID, "coupon"))
	_, beside := saveCalls(t, c, call(couponCallID, "coupon"), purchaseWait(t, waitForEventID, "coupon"))
	a, err := saveCalls(t, c, call(couponCallID, "coupon"))
	require.NoError(t, err)
	_, renamed := editCalls(t, c, a, call(couponCallID, "voucher"))
	published, err := c.AutomationsPublish(ctx, externalapi.AutomationsPublishParams{AutomationID: a.ID, IfMatch: testhelper.ETag(int64(a.Revision))})
	require.NoError(t, err)
	_, reused := editCalls(t, c, &published.Response, call(loyaltyCallID, "coupon"))

	detail := refusedNaming(t, twice, loyaltyCallID, "http")
	assert.Contains(t, detail, couponCallID)
	detail = refusedNaming(t, beside, waitForEventID, "wait_for_event")
	assert.Contains(t, detail, couponCallID)
	detail = refusedNaming(t, renamed, couponCallID, "http")
	assert.Contains(t, detail, `"coupon"`)
	detail = refusedNaming(t, reused, loyaltyCallID, "http")
	assert.Contains(t, detail, couponCallID)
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

// A Branch may test the response of an HTTP step that can come before it; one naming an HTTP step
// after it, or none of the version, is refused, naming the Branch.
func TestExternalAutomationBranchTestsOnlyAnEarlierHTTPStepsResponse(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, stepAuthorScopes...)

	_, after := saveCalls(t, c, call(couponCallID, "coupon"), branchOn(t, responseIs(t, "coupon")))
	_, before := saveCalls(t, c, branchOn(t, responseIs(t, "coupon")), call(couponCallID, "coupon"))
	_, nobody := saveCalls(t, c, call(couponCallID, "coupon"), branchOn(t, responseIs(t, "loyalty")))

	require.NoError(t, after)
	detail := refusedNaming(t, before, "", "branch")
	assert.Contains(t, detail, `"coupon"`)
	detail = refusedNaming(t, nobody, "", "branch")
	assert.Contains(t, detail, `"loyalty"`)
}

// An Enrollment returns the response its HTTP step kept by the Step's name while it runs, in the
// list and alone, and no longer once it ends.
func TestExternalEnrollmentsReturnTheKeptResponseWhileTheEnrollmentRuns(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.EnrollingID, apitokens.ScopeContactsRead, apitokens.ScopeEnrollmentsRead))
	automationID, runID := int64(fixtures.AutomationEnrollingCouponID), int64(fixtures.AutomationRunEnrollingCouponCallingID)
	get := externalapi.EnrollmentsGetParams{EnrollmentID: entityIDString(runID)}

	running, err := c.EnrollmentsGet(ctx, get)
	require.NoError(t, err)
	listed, err := c.EnrollmentsList(ctx, externalapi.EnrollmentsListParams{AutomationID: entityIDString(automationID)})
	require.NoError(t, err)
	// test writes: the exit on subscription.cancelled is the operation under test.
	recordFor(t, env, "subscription.cancelled", nil)
	ended, err := c.EnrollmentsGet(ctx, get)
	require.NoError(t, err)

	names := lo.Map(running.HTTP, func(r externalapi.KeptResponse, _ int) string { return r.Name })
	require.Equal(t, []string{"coupon"}, names)
	kept := running.HTTP[0]
	assert.Equal(t, "coupon", kept.Name)
	assert.Equal(t, int32(http.StatusOK), kept.Status)
	assert.JSONEq(t, `"X1"`, string(kept.Body.Value["code"]))
	assert.False(t, kept.Dropped.Set)
	listedIDs := lo.Map(listed.Items, func(e externalapi.EnrollmentResource, _ int) int64 { return testhelper.Key(e.ID) })
	require.Equal(t, []int64{runID}, listedIDs)
	assert.Equal(t, running.HTTP, listed.Items[0].HTTP, "the list returns it too")
	assert.Equal(t, externalapi.EnrollmentProgressStateExited, ended.ProgressState)
	assert.Empty(t, ended.HTTP, "cleared when it ended")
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
