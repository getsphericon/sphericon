package external_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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

func resultsClient(t *testing.T, env *testhelper.TestEnv) *externalapi.Client {
	t.Helper()
	return env.ExternalScoped(t, apitokens.ScopeResultsRead, apitokens.ScopeResultsWrite)
}

// unlistedResultsClient is resultsClient of Initech, whose fixtures hold no Result, for a test that
// reads the whole list.
func unlistedResultsClient(t *testing.T, env *testhelper.TestEnv) *externalapi.Client {
	t.Helper()
	return env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.InitechID, apitokens.ScopeResultsRead, apitokens.ScopeResultsWrite))
}

func listedResultNames(t *testing.T, c *externalapi.Client) []string {
	t.Helper()
	list, err := c.WorkspaceResultsList(t.Context())
	require.NoError(t, err)
	return lo.Map(list.Items, func(r externalapi.WorkspaceResultResource, _ int) string { return r.Name })
}

// Another Workspace's Result is not found: not listed, read, changed or removed.
func TestExternalAResultOfAnotherWorkspaceIsNotFound(t *testing.T) {
	env := testhelper.Setup(t)
	c := resultsClient(t, env)
	ctx := t.Context()
	id := entityIDString(fixtures.WorkspaceResultGlobexID)

	_, err := c.WorkspaceResultsGet(ctx, externalapi.WorkspaceResultsGetParams{ResultID: id})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
	_, err = c.WorkspaceResultsUpdate(ctx, &externalapi.UpdateWorkspaceResultInput{Name: externalapi.NewOptName("pwned")},
		externalapi.WorkspaceResultsUpdateParams{ResultID: id, IfMatch: testhelper.ETag(1)})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
	err = c.WorkspaceResultsDelete(ctx, externalapi.WorkspaceResultsDeleteParams{ResultID: id})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
	names := listedResultNames(t, c)
	assert.NotContains(t, names, "Globex only result")
}

func TestExternalTheResultsListIsKeptInItsOrder(t *testing.T) {
	env := testhelper.Setup(t)
	c := unlistedResultsClient(t, env)
	ctx := t.Context()

	trial, err := c.WorkspaceResultsCreate(ctx, resultInput("Trial", "Trial Started"), externalapi.WorkspaceResultsCreateParams{})
	require.NoError(t, err)
	call, err := c.WorkspaceResultsCreate(ctx, resultInput("Call", "Call Booked"), externalapi.WorkspaceResultsCreateParams{})
	require.NoError(t, err)
	added := listedResultNames(t, c)
	assert.Equal(t, []string{"Trial", "Call"}, added)

	require.NoError(t, c.WorkspaceResultsReorder(ctx, &externalapi.ReorderWorkspaceResultsInput{Ids: []externalapi.EntityID{call.Response.ID, trial.Response.ID}}, externalapi.WorkspaceResultsReorderParams{}))
	reordered := listedResultNames(t, c)
	assert.Equal(t, []string{"Call", "Trial"}, reordered)

	// A new name keeps the matcher. The move changed the Result, so the edit names what is read after it.
	moved, err := c.WorkspaceResultsGet(ctx, externalapi.WorkspaceResultsGetParams{ResultID: call.Response.ID})
	require.NoError(t, err)
	params := externalapi.WorkspaceResultsUpdateParams{ResultID: call.Response.ID, IfMatch: moved.ETag}
	renamed, err := c.WorkspaceResultsUpdate(ctx, &externalapi.UpdateWorkspaceResultInput{Name: externalapi.NewOptName("Demo")}, params)
	require.NoError(t, err)
	assert.NotEqual(t, moved.ETag, renamed.ETag)
	read, err := c.WorkspaceResultsGet(ctx, externalapi.WorkspaceResultsGetParams{ResultID: call.Response.ID})
	require.NoError(t, err)
	assert.Equal(t, "Demo", read.Response.Name)
	selection, ok := read.Response.Matcher.Selection.OneOf.GetCustomerEventSelection()
	require.True(t, ok)
	assert.Equal(t, "Call Booked", selection.Action)

	// An edit made on the Result as it was before the rename is refused.
	changed := resultInput("", "Demo Held").Matcher
	_, err = c.WorkspaceResultsUpdate(ctx, &externalapi.UpdateWorkspaceResultInput{Matcher: externalapi.NewOptResultMatcherInput(changed)}, params)
	testhelper.ExternalRefusal(t, err, http.StatusPreconditionFailed)
	params.IfMatch = renamed.ETag
	updated, err := c.WorkspaceResultsUpdate(ctx, &externalapi.UpdateWorkspaceResultInput{Matcher: externalapi.NewOptResultMatcherInput(changed)}, params)
	require.NoError(t, err)
	selection, ok = updated.Response.Matcher.Selection.OneOf.GetCustomerEventSelection()
	require.True(t, ok)
	assert.Equal(t, "Demo Held", selection.Action)

	require.NoError(t, c.WorkspaceResultsDelete(ctx, externalapi.WorkspaceResultsDeleteParams{ResultID: trial.Response.ID}))
	left := listedResultNames(t, c)
	assert.Equal(t, []string{"Demo"}, left)
}

func TestExternalAResultIsRefusedAsInTheFrontend(t *testing.T) {
	env := testhelper.Setup(t)
	c := unlistedResultsClient(t, env)
	ctx := t.Context()
	create := func(in *externalapi.CreateWorkspaceResultInput) error {
		// test writes: the callers check the refusal of this create
		_, err := c.WorkspaceResultsCreate(ctx, in, externalapi.WorkspaceResultsCreateParams{})
		return err
	}
	trial, err := c.WorkspaceResultsCreate(ctx, resultInput("Trial", "Trial Started"), externalapi.WorkspaceResultsCreateParams{})
	require.NoError(t, err)

	click := resultInput("Clicks", "")
	click.Matcher.Selection.OneOf = externalapi.NewWorkspaceResultSystemSelectionInputWorkspaceResultSelectionInputSum(
		externalapi.WorkspaceResultSystemSelectionInput{Action: externalapi.WorkspaceResultAction("message.clicked")})
	for _, tc := range []struct {
		name   string
		in     *externalapi.CreateWorkspaceResultInput
		status int
		field  string
	}{
		{"a name already listed", resultInput("Trial", "Call Booked"), http.StatusConflict, "name"},
		{"a blank name", resultInput("  ", "Call Booked"), http.StatusBadRequest, "name"},
		{"a click", click, http.StatusBadRequest, "matcher.selection.action"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			refusal := testhelper.ExternalRefusal(t, create(tc.in), tc.status)
			assert.Contains(t, testhelper.FieldDetails(refusal.Errors), testhelper.FieldPointer(tc.field), "%+v", refusal)
		})
	}

	// A new order names every Result of the list once.
	err = c.WorkspaceResultsReorder(ctx, &externalapi.ReorderWorkspaceResultsInput{Ids: []externalapi.EntityID{trial.Response.ID, trial.Response.ID}}, externalapi.WorkspaceResultsReorderParams{})
	testhelper.ExternalRefusal(t, err, http.StatusConflict)

	others := lo.Times(19, func(i int) string { return fmt.Sprintf("Result %d", i) })
	for _, name := range others {
		require.NoError(t, create(resultInput(name, "Trial Started")))
	}
	testhelper.ExternalRefusal(t, create(resultInput("One too many", "Trial Started")), http.StatusConflict)
	kept := listedResultNames(t, c)
	assert.Equal(t, append([]string{"Trial"}, others...), kept)
}

func TestExternalTheGoalsOfAutomationsAreSuggestedAsResults(t *testing.T) {
	env := testhelper.Setup(t)
	c := resultsClient(t, env)
	suggested := func() []string {
		t.Helper()
		res, err := c.WorkspaceResultsSuggestions(t.Context())
		require.NoError(t, err)
		return lo.FilterMap(res.Items, func(m externalapi.ResultMatcher, _ int) (string, bool) {
			s, ok := m.Selection.OneOf.GetCustomerEventSelection()
			return s.Action, ok
		})
	}
	require.Contains(t, suggested(), "payment_succeeded")

	_, err := c.WorkspaceResultsCreate(t.Context(), resultInput("Paid", "payment_succeeded"), externalapi.WorkspaceResultsCreateParams{})
	require.NoError(t, err)

	assert.NotContains(t, suggested(), "payment_succeeded")
}

func TestExternalEachWriteOfAResultIsAuditedUnderTheToken(t *testing.T) {
	env := testhelper.Setup(t)
	c := resultsClient(t, env)
	ctx := t.Context()

	created, err := c.WorkspaceResultsCreate(ctx, resultInput("Trial", "Trial Started"), externalapi.WorkspaceResultsCreateParams{})
	require.NoError(t, err)
	_, err = c.WorkspaceResultsUpdate(ctx, &externalapi.UpdateWorkspaceResultInput{Name: externalapi.NewOptName("Demo")},
		externalapi.WorkspaceResultsUpdateParams{ResultID: created.Response.ID, IfMatch: created.ETag})
	require.NoError(t, err)
	require.NoError(t, c.WorkspaceResultsDelete(ctx, externalapi.WorkspaceResultsDeleteParams{ResultID: created.Response.ID}))

	got := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	actions := lo.Map(got, func(e *events.AuditEntry, _ int) auditaction.Action { return e.Action })
	assert.Equal(t, []auditaction.Action{"workspace_result.create", "workspace_result.update", "workspace_result.delete"}, actions)
	assert.Equal(t, events.ActorAPIToken, got[0].Actor.Kind)
}
