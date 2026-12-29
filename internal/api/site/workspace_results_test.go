package site_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
)

// resultEvent is a Result's write: the name and a matcher of the customer action.
func resultEvent(name, action string) *siteapi.SiteWorkspaceResultInput {
	return &siteapi.SiteWorkspaceResultInput{Name: siteapi.Name(name), Matcher: siteapi.ResultMatcherInput{
		Selection: siteapi.WorkspaceResultSelectionInput{OneOf: siteapi.NewCustomerEventSelectionInputWorkspaceResultSelectionInputSum(siteapi.CustomerEventSelectionInput{Action: action})},
	}}
}

// resultSystem is a Result's write whose matcher selects a System action.
func resultSystem(name string, action siteapi.WorkspaceResultAction) *siteapi.SiteWorkspaceResultInput {
	in := resultEvent(name, "")
	in.Matcher.Selection.OneOf = siteapi.NewWorkspaceResultSystemSelectionInputWorkspaceResultSelectionInputSum(siteapi.WorkspaceResultSystemSelectionInput{Action: action})
	return in
}

// propertyFilter is the Event filter that tests that the Event's property is the value.
func propertyFilter(t *testing.T, key, value string) siteapi.EventFilterInput {
	t.Helper()
	return testhelper.ConditionInput[siteapi.EventFilterInput](t, fmt.Sprintf(
		`{"kind":"group","combinator":"and","entries":[{"kind":"property","key":%q,"test":{"kind":"text","operator":"eq","value":%q}}]}`, key, value))
}

func addResult(t *testing.T, c *siteapi.Client, workspace int64, in *siteapi.SiteWorkspaceResultInput) (siteapi.EntityID, error) {
	t.Helper()
	// test writes: the callers check the Result this adds, or its refusal
	created, err := c.SiteWorkspaceResultsCreate(t.Context(), in, siteapi.SiteWorkspaceResultsCreateParams{WorkspaceID: idStr(workspace)})
	if err != nil {
		return "", err
	}
	return created.ID, nil
}

func resultNames(t *testing.T, c *siteapi.Client, workspace int64) []string {
	t.Helper()
	list, err := c.SiteWorkspaceResultsList(t.Context(), siteapi.SiteWorkspaceResultsListParams{WorkspaceID: idStr(workspace)})
	require.NoError(t, err)
	return lo.Map(list.Items, func(r siteapi.SiteWorkspaceResultResource, _ int) string { return r.Name })
}

func TestTheResultsListIsKeptInItsOrderAndAudited(t *testing.T) {
	env := testhelper.Setup(t)
	admin := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	initech := idStr(fixtures.InitechID)

	trial, err := addResult(t, admin, fixtures.InitechID, resultEvent("Trial", "Trial Started"))
	require.NoError(t, err)
	call, err := addResult(t, admin, fixtures.InitechID, resultEvent("Call", "Call Booked"))
	require.NoError(t, err)
	names1 := resultNames(t, admin, fixtures.InitechID)
	assert.Equal(t, []string{"Trial", "Call"}, names1)

	require.NoError(t, admin.SiteWorkspaceResultsReorder(t.Context(), &siteapi.SiteWorkspaceResultOrderInput{Ids: []siteapi.EntityID{call, trial}},
		siteapi.SiteWorkspaceResultsReorderParams{WorkspaceID: initech}))
	require.NoError(t, admin.SiteWorkspaceResultsUpdate(t.Context(), resultEvent("Demo", "Demo Held"),
		siteapi.SiteWorkspaceResultsUpdateParams{WorkspaceID: initech, ResultID: call}))
	names2 := resultNames(t, admin, fixtures.InitechID)
	assert.Equal(t, []string{"Demo", "Trial"}, names2)

	// A Member reads the list and each matcher.
	list, err := env.SiteActor(t, fixtures.InitechMemberMaxEmail).SiteWorkspaceResultsList(t.Context(), siteapi.SiteWorkspaceResultsListParams{WorkspaceID: initech})
	require.NoError(t, err)
	selection, ok := list.Items[0].Matcher.Selection.OneOf.GetCustomerEventSelection()
	require.True(t, ok)
	assert.Equal(t, "Demo Held", selection.Action)

	require.NoError(t, admin.SiteWorkspaceResultsDelete(t.Context(), siteapi.SiteWorkspaceResultsDeleteParams{WorkspaceID: initech, ResultID: trial}))
	names3 := resultNames(t, admin, fixtures.InitechID)
	assert.Equal(t, []string{"Demo"}, names3)

	audited := lo.FilterMap(testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry), func(e *events.AuditEntry, _ int) (auditaction.Action, bool) {
		return e.Action, e.TargetType == "workspace_result"
	})
	assert.Subset(t, audited, []auditaction.Action{"workspace_result.create", "workspace_result.update", "workspace_result.delete"})
}

func TestANewOrderNamesEveryResultOnce(t *testing.T) {
	env := testhelper.Setup(t)
	admin := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	trial, err := addResult(t, admin, fixtures.InitechID, resultEvent("Trial", "Trial Started"))
	require.NoError(t, err)
	_, err = addResult(t, admin, fixtures.InitechID, resultEvent("Call", "Call Booked"))
	require.NoError(t, err)

	for _, ids := range [][]siteapi.EntityID{{trial}, {trial, trial}} {
		err = admin.SiteWorkspaceResultsReorder(t.Context(), &siteapi.SiteWorkspaceResultOrderInput{Ids: ids},
			siteapi.SiteWorkspaceResultsReorderParams{WorkspaceID: idStr(fixtures.InitechID)})
		testhelper.SiteRefusal(t, err, http.StatusConflict)
	}
	names4 := resultNames(t, admin, fixtures.InitechID)
	assert.Equal(t, []string{"Trial", "Call"}, names4)
}

func TestAResultIsRefusedAtItsField(t *testing.T) {
	env := testhelper.Setup(t)
	admin := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	_, err := addResult(t, admin, fixtures.InitechID, resultEvent("Trial", "Trial Started"))
	require.NoError(t, err)

	for _, tc := range []struct {
		name   string
		in     *siteapi.SiteWorkspaceResultInput
		status int
		field  string
	}{
		{"a name already listed", resultEvent("Trial", "Call Booked"), http.StatusConflict, "name"},
		{"a blank name", resultEvent("  ", "Call Booked"), http.StatusBadRequest, "name"},
		{"a click", resultSystem("Clicks", siteapi.WorkspaceResultAction("message.clicked")), http.StatusBadRequest, "matcher.selection.action"},
		{"an open", resultSystem("Opens", siteapi.WorkspaceResultAction("email.opened")), http.StatusBadRequest, "matcher.selection.action"},
		{"a reply", resultSystem("Replies", siteapi.WorkspaceResultAction("sms.received")), http.StatusBadRequest, "matcher.selection.action"},
		{"a System action as a customer's", resultEvent("Sent", "message.sent"), http.StatusBadRequest, "matcher.selection.action"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := addResult(t, admin, fixtures.InitechID, tc.in)
			refusal := testhelper.SiteRefusal(t, err, tc.status)
			assert.Contains(t, refusal.Fields, tc.field, "%+v", refusal)
		})
	}
	names5 := resultNames(t, admin, fixtures.InitechID)
	assert.Equal(t, []string{"Trial"}, names5)
}

func TestTheResultsListHoldsTwentyResults(t *testing.T) {
	env := testhelper.Setup(t)
	admin := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	added := make([]string, 0, 20)
	for i := range 20 {
		added = append(added, fmt.Sprintf("Result %d", i))
		_, err := addResult(t, admin, fixtures.InitechID, resultEvent(added[i], "Trial Started"))
		require.NoError(t, err)
	}

	_, err := addResult(t, admin, fixtures.InitechID, resultEvent("One too many", "Trial Started"))

	refusal := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Contains(t, refusal.Fields, "name")
	kept := resultNames(t, admin, fixtures.InitechID)
	assert.Equal(t, added, kept)
}

func TestAMemberDoesNotChangeTheResultsList(t *testing.T) {
	env := testhelper.Setup(t)
	member := env.SiteActor(t, fixtures.MemberMaryEmail)

	_, err := addResult(t, member, fixtures.AcmeID, resultEvent("Trial", "Trial Started"))

	testhelper.SiteRefusal(t, err, http.StatusForbidden)
}

func TestATagOrCustomFieldAResultNamesIsNotRemoved(t *testing.T) {
	env := testhelper.Setup(t)
	admin := env.SiteActor(t, fixtures.OwnerJohnEmail)
	acme := idStr(fixtures.AcmeID)

	tagged := resultSystem("Tagged", siteapi.WorkspaceResultAction("contact.tagged"))
	tagged.Matcher.Filter = siteapi.NewOptEventFilterInput(propertyFilter(t, "tag", fixtures.TagUnusedName))
	taggedID, err := addResult(t, admin, fixtures.AcmeID, tagged)
	require.NoError(t, err)
	changed := resultSystem("Plan", siteapi.WorkspaceResultAction("contact.field_changed"))
	changed.Matcher.Filter = siteapi.NewOptEventFilterInput(propertyFilter(t, "customFieldKey", "plan"))
	changedID, err := addResult(t, admin, fixtures.AcmeID, changed)
	require.NoError(t, err)

	// test writes: both removals are the operations under test
	err = admin.SiteTagsDelete(t.Context(), siteapi.SiteTagsDeleteParams{WorkspaceID: acme, TagID: idStr(fixtures.TagUnusedID)})
	refusal := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Equal(t, []siteapi.SiteErrorUsedBy{{Kind: siteapi.SiteErrorUsedByKindWorkspaceResult, ID: taggedID, Name: "Tagged"}}, refusal.UsedBy)

	_, err = updateField(admin, acme, idStr(fixtures.CustomFieldAcmePlanID), &siteapi.SiteUpdateCustomFieldInput{Type: siteapi.NewOptCustomFieldType(siteapi.CustomFieldTypeNumber)})
	refusal = testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Contains(t, refusal.UsedBy, siteapi.SiteErrorUsedBy{Kind: siteapi.SiteErrorUsedByKindWorkspaceResult, ID: changedID, Name: "Plan"})

	// A filter naming a Tag the Workspace lacks is refused at the test that names it.
	missing := resultSystem("Missing", siteapi.WorkspaceResultAction("contact.tagged"))
	missing.Matcher.Filter = siteapi.NewOptEventFilterInput(propertyFilter(t, "tag", "no such tag"))
	_, err = addResult(t, admin, fixtures.AcmeID, missing)
	refusal = testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, refusal.Fields, "matcher.filter.entries[0]")
}

func TestTheGoalsOfKeptAutomationsAreSuggested(t *testing.T) {
	env := testhelper.Setup(t)
	admin := env.SiteActor(t, fixtures.OwnerJohnEmail)
	acme := idStr(fixtures.AcmeID)
	suggested := func() []string {
		t.Helper()
		res, err := admin.SiteWorkspaceResultsSuggestions(t.Context(), siteapi.SiteWorkspaceResultsSuggestionsParams{WorkspaceID: acme})
		require.NoError(t, err)
		return lo.FilterMap(res.Items, func(m siteapi.ResultMatcher, _ int) (string, bool) {
			s, ok := m.Selection.OneOf.GetCustomerEventSelection()
			return s.Action, ok
		})
	}

	before := suggested()
	require.Contains(t, before, "payment_succeeded")

	_, err := addResult(t, admin, fixtures.AcmeID, resultEvent("Paid", "payment_succeeded"))
	require.NoError(t, err)

	assert.NotContains(t, suggested(), "payment_succeeded")
}
