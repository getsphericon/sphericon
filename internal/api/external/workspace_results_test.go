package external_test

import (
	"net/http"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/workspaceresult"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
)

// resultInput is a new Result that counts the customer action.
func resultInput(name, action string) *externalapi.CreateWorkspaceResultInput {
	return &externalapi.CreateWorkspaceResultInput{Name: externalapi.Name(name), Matcher: externalapi.ResultMatcherInput{
		Selection: externalapi.WorkspaceResultSelectionInput{OneOf: externalapi.NewCustomerEventSelectionInputWorkspaceResultSelectionInputSum(externalapi.CustomerEventSelectionInput{Action: action})},
	}}
}

// fakeExternalResultForm is a new Result filled from faker.
func fakeExternalResultForm(faker *gofakeit.Faker) *externalapi.CreateWorkspaceResultInput {
	return resultInput(faker.ProductName(), faker.Regex("[a-z]{8}_done"))
}

// millResults is the script of Tidewater's Mill, whose fixtures list Trial and then Call.
func millResults(t *testing.T, env *testhelper.TestEnv) *externalapi.Client {
	t.Helper()
	return env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.TidewaterMillID, apitokens.ScopeResultsRead, apitokens.ScopeResultsWrite))
}

// listedResults are the names of the Workspace's Results as stored, in the list's order.
func listedResults(t *testing.T, env *testhelper.TestEnv, workspaceID int64) []string {
	t.Helper()
	rows, err := env.Unscoped.WorkspaceResult.Query().Where(workspaceresult.WorkspaceID(workspaceID)).
		Order(ent.Asc(workspaceresult.FieldPosition), ent.Asc(workspaceresult.FieldID)).All(t.Context())
	require.NoError(t, err)
	return lo.Map(rows, func(r *ent.WorkspaceResult, _ int) string { return r.Name })
}

// storedResultAction is the customer action the stored Result counts.
func storedResultAction(t *testing.T, env *testhelper.TestEnv, id int64) string {
	t.Helper()
	row, err := env.Unscoped.WorkspaceResult.Get(t.Context(), id)
	require.NoError(t, err)
	return testhelper.Document(t, row.Matcher)
}

func TestExternalTheResultsListIsTheWorkspacesOwnInItsOrder(t *testing.T) {
	env := testhelper.Setup(t)
	c := millResults(t, env)

	list, err := c.WorkspaceResultsList(t.Context())

	require.NoError(t, err)
	names := lo.Map(list.Items, func(r externalapi.WorkspaceResultResource, _ int) string { return r.Name })
	assert.Equal(t, []string{"Trial", "Call"}, names)
}

func TestExternalAResultOfAnotherWorkspaceIsNotRead(t *testing.T) {
	env := testhelper.Setup(t)
	c := millResults(t, env)
	params := externalapi.WorkspaceResultsGetParams{ResultID: entityIDString(fixtures.WorkspaceResultGlobexID)}

	_, err := c.WorkspaceResultsGet(t.Context(), params)

	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
}

func TestExternalAResultOfAnotherWorkspaceIsNotChanged(t *testing.T) {
	env := testhelper.Setup(t)
	c := millResults(t, env)
	form := &externalapi.UpdateWorkspaceResultInput{Name: externalapi.NewOptName("pwned")}
	params := externalapi.WorkspaceResultsUpdateParams{ResultID: entityIDString(fixtures.WorkspaceResultGlobexID), IfMatch: testhelper.ETag(1)}

	_, err := c.WorkspaceResultsUpdate(t.Context(), form, params)

	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
	stored := env.Unscoped.WorkspaceResult.GetX(t.Context(), fixtures.WorkspaceResultGlobexID)
	assert.Equal(t, "Globex only result", stored.Name)
	assert.Equal(t, int64(1), stored.Revision)
}

func TestExternalAResultOfAnotherWorkspaceIsNotDeleted(t *testing.T) {
	env := testhelper.Setup(t)
	c := millResults(t, env)
	params := externalapi.WorkspaceResultsDeleteParams{ResultID: entityIDString(fixtures.WorkspaceResultGlobexID)}

	err := c.WorkspaceResultsDelete(t.Context(), params)

	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
	kept, err := env.Unscoped.WorkspaceResult.Query().Where(workspaceresult.ID(fixtures.WorkspaceResultGlobexID)).Exist(t.Context())
	require.NoError(t, err)
	assert.True(t, kept)
}

func TestExternalANewResultIsListedLast(t *testing.T) {
	env := testhelper.Setup(t)
	c := millResults(t, env)
	form := fakeExternalResultForm(gofakeit.New(1))

	created, err := c.WorkspaceResultsCreate(t.Context(), form, externalapi.WorkspaceResultsCreateParams{})

	require.NoError(t, err)
	stored := env.Unscoped.WorkspaceResult.GetX(t.Context(), testhelper.Key(created.Response.ID))
	assert.Equal(t, testhelper.ETag(stored.Revision), created.ETag)
	names := listedResults(t, env, fixtures.TidewaterMillID)
	assert.Equal(t, []string{"Trial", "Call", string(form.Name)}, names)
	sent := testhelper.JSONOf(t, &form.Matcher.Selection.OneOf)
	answered := testhelper.JSONOf(t, &created.Response.Matcher.Selection.OneOf)
	assert.JSONEq(t, sent, answered)
	selection, ok := form.Matcher.Selection.OneOf.GetCustomerEventSelectionInput()
	require.True(t, ok)
	action := storedResultAction(t, env, stored.ID)
	written := testhelper.JSONOf(t, &externalapi.CustomerEventSelection{Kind: externalapi.CustomerEventSelectionKindCustomer, Action: selection.Action})
	assert.JSONEq(t, written, action)
}

// A move changes the Result, so an edit after it names a new revision.
func TestExternalTheResultsAreReordered(t *testing.T) {
	env := testhelper.Setup(t)
	c := millResults(t, env)
	form := &externalapi.ReorderWorkspaceResultsInput{Ids: []externalapi.EntityID{
		entityIDString(fixtures.WorkspaceResultMillCallID), entityIDString(fixtures.WorkspaceResultMillTrialID),
	}}

	err := c.WorkspaceResultsReorder(t.Context(), form, externalapi.WorkspaceResultsReorderParams{})

	require.NoError(t, err)
	names := listedResults(t, env, fixtures.TidewaterMillID)
	assert.Equal(t, []string{"Call", "Trial"}, names)
	moved := env.Unscoped.WorkspaceResult.GetX(t.Context(), fixtures.WorkspaceResultMillCallID)
	assert.Equal(t, int64(2), moved.Revision)
}

func TestExternalARenamedResultKeepsItsMatcher(t *testing.T) {
	env := testhelper.Setup(t)
	c := millResults(t, env)
	form := &externalapi.UpdateWorkspaceResultInput{Name: externalapi.NewOptName("Demo")}
	params := externalapi.WorkspaceResultsUpdateParams{ResultID: entityIDString(fixtures.WorkspaceResultMillCallID), IfMatch: testhelper.ETag(1)}

	renamed, err := c.WorkspaceResultsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	stored := env.Unscoped.WorkspaceResult.GetX(t.Context(), fixtures.WorkspaceResultMillCallID)
	assert.Equal(t, "Demo", stored.Name)
	assert.Equal(t, int64(2), stored.Revision)
	assert.Equal(t, testhelper.ETag(stored.Revision), renamed.ETag)
	action := storedResultAction(t, env, stored.ID)
	kept := testhelper.JSONOf(t, &externalapi.CustomerEventSelection{Kind: externalapi.CustomerEventSelectionKindCustomer, Action: "Call Booked"})
	assert.JSONEq(t, kept, action)
}

func TestExternalAResultCountsWhatItsNewMatcherNames(t *testing.T) {
	env := testhelper.Setup(t)
	c := millResults(t, env)
	form := &externalapi.UpdateWorkspaceResultInput{Matcher: externalapi.NewOptResultMatcherInput(resultInput("", "Demo Held").Matcher)}
	params := externalapi.WorkspaceResultsUpdateParams{ResultID: entityIDString(fixtures.WorkspaceResultMillCallID), IfMatch: testhelper.ETag(1)}

	updated, err := c.WorkspaceResultsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	selection, ok := updated.Response.Matcher.Selection.OneOf.GetCustomerEventSelection()
	require.True(t, ok)
	assert.Equal(t, "Demo Held", selection.Action)
	action := storedResultAction(t, env, fixtures.WorkspaceResultMillCallID)
	kept := testhelper.JSONOf(t, &externalapi.CustomerEventSelection{Kind: externalapi.CustomerEventSelectionKindCustomer, Action: "Demo Held"})
	assert.JSONEq(t, kept, action)
}

// The Result was renamed once, so the ETag of revision 1 is what an earlier read held.
func TestExternalAResultUpdateOnAStaleRevisionIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.SpendlabID, apitokens.ScopeResultsWrite))
	form := &externalapi.UpdateWorkspaceResultInput{
		Name: externalapi.NewOptName("Demo"), Matcher: externalapi.NewOptResultMatcherInput(resultInput("", "Demo Held").Matcher),
	}
	params := externalapi.WorkspaceResultsUpdateParams{ResultID: entityIDString(fixtures.WorkspaceResultSpendlabRenamedID), IfMatch: testhelper.ETag(1)}

	_, err := c.WorkspaceResultsUpdate(t.Context(), form, params)

	testhelper.ExternalRefusal(t, err, http.StatusPreconditionFailed)
	stored := env.Unscoped.WorkspaceResult.GetX(t.Context(), fixtures.WorkspaceResultSpendlabRenamedID)
	assert.Equal(t, "Renamed trial", stored.Name)
	assert.Equal(t, int64(2), stored.Revision)
	action := storedResultAction(t, env, stored.ID)
	kept := testhelper.JSONOf(t, &externalapi.CustomerEventSelection{Kind: externalapi.CustomerEventSelectionKindCustomer, Action: "Trial Started"})
	assert.JSONEq(t, kept, action)
}

func TestExternalAResultIsDeleted(t *testing.T) {
	env := testhelper.Setup(t)
	c := millResults(t, env)
	params := externalapi.WorkspaceResultsDeleteParams{ResultID: entityIDString(fixtures.WorkspaceResultMillTrialID)}

	err := c.WorkspaceResultsDelete(t.Context(), params)

	require.NoError(t, err)
	names := listedResults(t, env, fixtures.TidewaterMillID)
	assert.Equal(t, []string{"Call"}, names)
}

func TestExternalAResultIsRefusedAsInTheFrontend(t *testing.T) {
	click := resultInput("Clicks", "")
	click.Matcher.Selection.OneOf = externalapi.NewWorkspaceResultSystemSelectionInputWorkspaceResultSelectionInputSum(
		externalapi.WorkspaceResultSystemSelectionInput{Action: externalapi.WorkspaceResultAction("message.clicked")})
	for name, tc := range map[string]struct {
		form   *externalapi.CreateWorkspaceResultInput
		status int
		field  string
	}{
		"a name already listed": {resultInput("Trial", "Call Booked"), http.StatusConflict, "name"},
		"a blank name":          {resultInput("  ", "Call Booked"), http.StatusBadRequest, "name"},
		"a click":               {click, http.StatusBadRequest, "matcher.selection.action"},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := millResults(t, env)

			_, err := c.WorkspaceResultsCreate(t.Context(), tc.form, externalapi.WorkspaceResultsCreateParams{})

			refusal := testhelper.ExternalRefusal(t, err, tc.status)
			assert.Contains(t, testhelper.FieldDetails(refusal.Errors), testhelper.FieldPointer(tc.field), "%+v", refusal)
			names := listedResults(t, env, fixtures.TidewaterMillID)
			assert.Equal(t, []string{"Trial", "Call"}, names)
		})
	}
}

// A new order names every Result of the list once.
func TestExternalAnOrderThatNamesAResultTwiceIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	c := millResults(t, env)
	trial := entityIDString(fixtures.WorkspaceResultMillTrialID)
	form := &externalapi.ReorderWorkspaceResultsInput{Ids: []externalapi.EntityID{trial, trial}}

	err := c.WorkspaceResultsReorder(t.Context(), form, externalapi.WorkspaceResultsReorderParams{})

	testhelper.ExternalRefusal(t, err, http.StatusConflict)
	names := listedResults(t, env, fixtures.TidewaterMillID)
	assert.Equal(t, []string{"Trial", "Call"}, names)
}

// A list holds twenty Results, and Forge's is full.
func TestExternalAResultBeyondTheTwentiethIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.TidewaterForgeID, apitokens.ScopeResultsWrite))
	form := fakeExternalResultForm(gofakeit.New(1))
	full := listedResults(t, env, fixtures.TidewaterForgeID)

	_, err := c.WorkspaceResultsCreate(t.Context(), form, externalapi.WorkspaceResultsCreateParams{})

	testhelper.ExternalRefusal(t, err, http.StatusConflict)
	names := listedResults(t, env, fixtures.TidewaterForgeID)
	assert.Equal(t, full, names)
}

func suggestedActions(items []externalapi.ResultMatcher) []string {
	return lo.FilterMap(items, func(m externalapi.ResultMatcher, _ int) (string, bool) {
		s, ok := m.Selection.OneOf.GetCustomerEventSelection()
		return s.Action, ok
	})
}

func TestExternalTheGoalsOfAutomationsAreSuggestedAsResults(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeResultsRead)

	res, err := c.WorkspaceResultsSuggestions(t.Context())

	require.NoError(t, err)
	actions := suggestedActions(res.Items)
	assert.Contains(t, actions, "payment_succeeded")
}

// Kiln's list holds kiln_paid, one goal of its Automation: only the other, kiln_renewed, is suggested.
func TestExternalAGoalAlreadyListedIsNotSuggested(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.TidewaterKilnID, apitokens.ScopeResultsRead))

	res, err := c.WorkspaceResultsSuggestions(t.Context())

	require.NoError(t, err)
	actions := suggestedActions(res.Items)
	assert.Equal(t, []string{"kiln_renewed"}, actions)
}

func TestExternalACreatedResultIsAuditedUnderTheToken(t *testing.T) {
	env := testhelper.Setup(t)
	c := millResults(t, env)
	form := fakeExternalResultForm(gofakeit.New(1))

	_, err := c.WorkspaceResultsCreate(t.Context(), form, externalapi.WorkspaceResultsCreateParams{})

	require.NoError(t, err)
	audited := resultAudit(t, env)
	assert.Equal(t, []resultAuditLine{{auditaction.Action("workspace_result.create"), events.ActorAPIToken}}, audited)
}

func TestExternalAnUpdatedResultIsAuditedUnderTheToken(t *testing.T) {
	env := testhelper.Setup(t)
	c := millResults(t, env)
	form := &externalapi.UpdateWorkspaceResultInput{Name: externalapi.NewOptName("Demo")}
	params := externalapi.WorkspaceResultsUpdateParams{ResultID: entityIDString(fixtures.WorkspaceResultMillCallID), IfMatch: testhelper.ETag(1)}

	_, err := c.WorkspaceResultsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	audited := resultAudit(t, env)
	assert.Equal(t, []resultAuditLine{{auditaction.Action("workspace_result.update"), events.ActorAPIToken}}, audited)
}

func TestExternalADeletedResultIsAuditedUnderTheToken(t *testing.T) {
	env := testhelper.Setup(t)
	c := millResults(t, env)
	params := externalapi.WorkspaceResultsDeleteParams{ResultID: entityIDString(fixtures.WorkspaceResultMillCallID)}

	err := c.WorkspaceResultsDelete(t.Context(), params)

	require.NoError(t, err)
	audited := resultAudit(t, env)
	assert.Equal(t, []resultAuditLine{{auditaction.Action("workspace_result.delete"), events.ActorAPIToken}}, audited)
}

// resultAuditLine is one audit entry of a write of a Result.
type resultAuditLine struct {
	Action auditaction.Action
	Actor  string
}

func resultAudit(t *testing.T, env *testhelper.TestEnv) []resultAuditLine {
	t.Helper()
	return lo.Map(testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry), func(e *events.AuditEntry, _ int) resultAuditLine {
		return resultAuditLine{e.Action, e.Actor.Kind}
	})
}
