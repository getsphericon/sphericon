package site_test

import (
	"context"
	"fmt"
	"net/http"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/workspaceresult"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
)

// resultEvent is a Result's write: the name and a matcher of the customer action.
func resultEvent(name, action string) *siteapi.SiteWorkspaceResultInput {
	return &siteapi.SiteWorkspaceResultInput{Name: siteapi.Name(name), Matcher: siteapi.ResultMatcherInput{Selection: customerSelection(action)}}
}

// customerSelection selects the customer action.
func customerSelection(action string) siteapi.WorkspaceResultSelectionInput {
	return siteapi.WorkspaceResultSelectionInput{OneOf: siteapi.NewCustomerEventSelectionInputWorkspaceResultSelectionInputSum(siteapi.CustomerEventSelectionInput{Action: action})}
}

// systemSelection selects the System action.
func systemSelection(action siteapi.WorkspaceResultAction) siteapi.WorkspaceResultSelectionInput {
	return siteapi.WorkspaceResultSelectionInput{OneOf: siteapi.NewWorkspaceResultSystemSelectionInputWorkspaceResultSelectionInputSum(siteapi.WorkspaceResultSystemSelectionInput{Action: action})}
}

func addResult(t *testing.T, c *siteapi.Client, workspace int64, in *siteapi.SiteWorkspaceResultInput) (siteapi.EntityID, error) {
	t.Helper()
	// test writes: the callers check the Result this adds, or its refusal
	created, err := c.SiteWorkspaceResultsCreate(t.Context(), in, siteapi.SiteWorkspaceResultsCreateParams{WorkspaceID: eid(workspace)})
	if err != nil {
		return "", err
	}
	return created.ID, nil
}

// storedResults are the names of the Workspace's Results, in their order.
func storedResults(t *testing.T, env *testhelper.TestEnv, workspaceID int64) []string {
	t.Helper()
	names, err := env.Unscoped.WorkspaceResult.Query().Where(workspaceresult.WorkspaceID(workspaceID)).
		Order(ent.Asc(workspaceresult.FieldPosition)).Select(workspaceresult.FieldName).Strings(t.Context())
	require.NoError(t, err)
	return names
}

// A Member reads the list, in its order, and each matcher.
func TestSiteWorkspaceResultsListAnswersAMember(t *testing.T) {
	env := testhelper.Setup(t)
	joy := env.SiteActor(t, fixtures.TidewaterMemberJoyEmail)
	params := siteapi.SiteWorkspaceResultsListParams{WorkspaceID: eid(fixtures.TidewaterMillID)}

	list, err := joy.SiteWorkspaceResultsList(t.Context(), params)

	require.NoError(t, err)
	lines := lo.Map(list.Items, func(r siteapi.SiteWorkspaceResultResource, _ int) string {
		selection, _ := r.Matcher.Selection.OneOf.GetCustomerEventSelection()
		return r.Name + ": " + selection.Action
	})
	assert.Equal(t, []string{"Trial: Trial Started", "Call: Call Booked"}, lines)
}

func TestSiteWorkspaceResultsCreateAddsAtTheEnd(t *testing.T) {
	env := testhelper.Setup(t)
	gus := env.SiteActor(t, fixtures.TidewaterAdminGusEmail)
	params := siteapi.SiteWorkspaceResultsCreateParams{WorkspaceID: eid(fixtures.TidewaterMillID)}
	form := fakeResultForm(gofakeit.New(1))
	form.Name = "Demo"

	created, err := gus.SiteWorkspaceResultsCreate(t.Context(), form, params)

	require.NoError(t, err)
	names := storedResults(t, env, fixtures.TidewaterMillID)
	assert.Equal(t, []string{"Trial", "Call", "Demo"}, names)
	recorded := auditedOn(t, env, fixtures.TidewaterMillID, auditaction.WorkspaceResultCreate)
	assert.Equal(t, []string{string(created.ID)}, recorded)
}

func TestSiteWorkspaceResultsUpdateKeepsThePlace(t *testing.T) {
	env := testhelper.Setup(t)
	abe := env.SiteActor(t, fixtures.TidewaterManagerAbeEmail)
	params := siteapi.SiteWorkspaceResultsUpdateParams{WorkspaceID: eid(fixtures.TidewaterMillID), ResultID: eid(fixtures.WorkspaceResultMillTrialID)}
	form := fakeResultForm(gofakeit.New(1))
	form.Name = "Demo"
	form.Matcher.Selection = customerSelection("Demo Held")

	err := abe.SiteWorkspaceResultsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	names := storedResults(t, env, fixtures.TidewaterMillID)
	assert.Equal(t, []string{"Demo", "Call"}, names)
	demo := env.Unscoped.WorkspaceResult.GetX(t.Context(), fixtures.WorkspaceResultMillTrialID)
	assert.Equal(t, "Demo Held", demo.Matcher.Action)
	recorded := auditedOn(t, env, fixtures.TidewaterMillID, auditaction.WorkspaceResultUpdate)
	assert.Equal(t, []string{testhelper.ID(fixtures.WorkspaceResultMillTrialID)}, recorded)
}

func TestSiteWorkspaceResultsReorderKeepsTheNewOrder(t *testing.T) {
	env := testhelper.Setup(t)
	abe := env.SiteActor(t, fixtures.TidewaterManagerAbeEmail)
	params := siteapi.SiteWorkspaceResultsReorderParams{WorkspaceID: eid(fixtures.TidewaterMillID)}
	form := &siteapi.SiteWorkspaceResultOrderInput{Ids: []siteapi.EntityID{eid(fixtures.WorkspaceResultMillCallID), eid(fixtures.WorkspaceResultMillTrialID)}}

	err := abe.SiteWorkspaceResultsReorder(t.Context(), form, params)

	require.NoError(t, err)
	names := storedResults(t, env, fixtures.TidewaterMillID)
	assert.Equal(t, []string{"Call", "Trial"}, names)
}

func TestSiteWorkspaceResultsReorderNamesEveryResultOnce(t *testing.T) {
	env := testhelper.Setup(t)
	abe := env.SiteActor(t, fixtures.TidewaterManagerAbeEmail)
	params := siteapi.SiteWorkspaceResultsReorderParams{WorkspaceID: eid(fixtures.TidewaterMillID)}
	trial := eid(fixtures.WorkspaceResultMillTrialID)

	for name, ids := range map[string][]siteapi.EntityID{
		"one is missing":   {trial},
		"one stands twice": {trial, trial},
	} {
		t.Run(name, func(t *testing.T) {
			form := &siteapi.SiteWorkspaceResultOrderInput{Ids: ids}

			err := abe.SiteWorkspaceResultsReorder(t.Context(), form, params)

			testhelper.SiteRefusal(t, err, http.StatusConflict)
			names := storedResults(t, env, fixtures.TidewaterMillID)
			assert.Equal(t, []string{"Trial", "Call"}, names)
		})
	}
}

func TestSiteWorkspaceResultsDeleteRemovesOne(t *testing.T) {
	env := testhelper.Setup(t)
	abe := env.SiteActor(t, fixtures.TidewaterManagerAbeEmail)
	params := siteapi.SiteWorkspaceResultsDeleteParams{WorkspaceID: eid(fixtures.TidewaterMillID), ResultID: eid(fixtures.WorkspaceResultMillTrialID)}

	err := abe.SiteWorkspaceResultsDelete(t.Context(), params)

	require.NoError(t, err)
	names := storedResults(t, env, fixtures.TidewaterMillID)
	assert.Equal(t, []string{"Call"}, names)
	recorded := auditedOn(t, env, fixtures.TidewaterMillID, auditaction.WorkspaceResultDelete)
	assert.Equal(t, []string{testhelper.ID(fixtures.WorkspaceResultMillTrialID)}, recorded)
}

// A Result counts what a customer achieved, so what a message did is none, and a System action is not taken
// under a customer action's name.
func TestSiteWorkspaceResultsCreateIsRefusedAtItsField(t *testing.T) {
	env := testhelper.Setup(t)
	abe := env.SiteActor(t, fixtures.TidewaterManagerAbeEmail)
	params := siteapi.SiteWorkspaceResultsCreateParams{WorkspaceID: eid(fixtures.TidewaterMillID)}

	for name, tc := range map[string]struct {
		name      siteapi.Name
		selection siteapi.WorkspaceResultSelectionInput
		status    int
		field     string
	}{
		"a name already listed":           {"Trial", customerSelection("Demo Held"), http.StatusConflict, "name"},
		"a click":                         {"Clicks", systemSelection("message.clicked"), http.StatusBadRequest, "matcher.selection.action"},
		"an open":                         {"Opens", systemSelection("email.opened"), http.StatusBadRequest, "matcher.selection.action"},
		"a reply":                         {"Replies", systemSelection("sms.received"), http.StatusBadRequest, "matcher.selection.action"},
		"a System action as a customer's": {"Sent", customerSelection("message.sent"), http.StatusBadRequest, "matcher.selection.action"},
	} {
		t.Run(name, func(t *testing.T) {
			form := fakeResultForm(gofakeit.New(1))
			form.Name = tc.name
			form.Matcher.Selection = tc.selection

			_, err := abe.SiteWorkspaceResultsCreate(t.Context(), form, params)

			refused := testhelper.SiteRefusal(t, err, tc.status)
			fields := lo.Keys(refused.Fields)
			assert.Equal(t, []string{tc.field}, fields)
			names := storedResults(t, env, fixtures.TidewaterMillID)
			assert.Equal(t, []string{"Trial", "Call"}, names)
		})
	}
}

// Forge lists the twenty Results a Workspace may have.
func TestSiteWorkspaceResultsCreatePastTwentyIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	abe := env.SiteActor(t, fixtures.TidewaterManagerAbeEmail)
	params := siteapi.SiteWorkspaceResultsCreateParams{WorkspaceID: eid(fixtures.TidewaterForgeID)}
	form := fakeResultForm(gofakeit.New(1))
	twenty := lo.Times(20, func(i int) string { return fmt.Sprintf("Result %d", i+1) })

	_, err := abe.SiteWorkspaceResultsCreate(t.Context(), form, params)

	refused := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Contains(t, refused.Fields, "name")
	names := storedResults(t, env, fixtures.TidewaterForgeID)
	assert.Equal(t, twenty, names)
}

func TestAMemberDoesNotChangeTheResultsList(t *testing.T) {
	env := testhelper.Setup(t)
	mill := eid(fixtures.TidewaterMillID)
	trial, call := eid(fixtures.WorkspaceResultMillTrialID), eid(fixtures.WorkspaceResultMillCallID)

	for name, change := range map[string]func(ctx context.Context, joy *siteapi.Client) error{
		"by adding one": func(ctx context.Context, joy *siteapi.Client) error {
			_, err := joy.SiteWorkspaceResultsCreate(ctx, fakeResultForm(gofakeit.New(1)), siteapi.SiteWorkspaceResultsCreateParams{WorkspaceID: mill})
			return err
		},
		"by changing one": func(ctx context.Context, joy *siteapi.Client) error {
			return joy.SiteWorkspaceResultsUpdate(ctx, fakeResultForm(gofakeit.New(1)), siteapi.SiteWorkspaceResultsUpdateParams{WorkspaceID: mill, ResultID: trial})
		},
		"by its order": func(ctx context.Context, joy *siteapi.Client) error {
			return joy.SiteWorkspaceResultsReorder(ctx, &siteapi.SiteWorkspaceResultOrderInput{Ids: []siteapi.EntityID{call, trial}}, siteapi.SiteWorkspaceResultsReorderParams{WorkspaceID: mill})
		},
		"by removing one": func(ctx context.Context, joy *siteapi.Client) error {
			return joy.SiteWorkspaceResultsDelete(ctx, siteapi.SiteWorkspaceResultsDeleteParams{WorkspaceID: mill, ResultID: trial})
		},
	} {
		t.Run(name, func(t *testing.T) {
			joy := env.SiteActor(t, fixtures.TidewaterMemberJoyEmail)

			err := change(t.Context(), joy)

			testhelper.SiteRefusal(t, err, http.StatusForbidden)
			names := storedResults(t, env, fixtures.TidewaterMillID)
			assert.Equal(t, []string{"Trial", "Call"}, names)
		})
	}
}

// Kiln's Results name the Tag "wholesale" and the Custom field "plan".
func TestSiteTagsDeleteIsRefusedWhileAResultNamesTheTag(t *testing.T) {
	env := testhelper.Setup(t)
	abe := env.SiteActor(t, fixtures.TidewaterManagerAbeEmail)
	params := siteapi.SiteTagsDeleteParams{WorkspaceID: eid(fixtures.TidewaterKilnID), TagID: eid(fixtures.TagKilnWholesaleID)}

	err := abe.SiteTagsDelete(t.Context(), params)

	refused := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Equal(t, []siteapi.SiteErrorUsedBy{{
		Kind: siteapi.SiteErrorUsedByKindWorkspaceResult, ID: eid(fixtures.WorkspaceResultKilnTaggedID), Name: "Tagged",
	}}, refused.UsedBy)
	kept := env.Unscoped.Tag.GetX(t.Context(), fixtures.TagKilnWholesaleID)
	assert.Equal(t, "wholesale", kept.Name)
}

func TestSiteCustomFieldsUpdateOfTheTypeIsRefusedWhileAResultNamesTheField(t *testing.T) {
	env := testhelper.Setup(t)
	abe := env.SiteActor(t, fixtures.TidewaterManagerAbeEmail)
	params := siteapi.SiteCustomFieldsUpdateParams{WorkspaceID: eid(fixtures.TidewaterKilnID), CustomFieldID: eid(fixtures.CustomFieldKilnPlanID)}
	form := &siteapi.SiteUpdateCustomFieldInput{Type: siteapi.NewOptCustomFieldType(siteapi.CustomFieldTypeNumber)}

	_, err := abe.SiteCustomFieldsUpdate(t.Context(), form, params)

	refused := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Equal(t, []siteapi.SiteErrorUsedBy{{
		Kind: siteapi.SiteErrorUsedByKindWorkspaceResult, ID: eid(fixtures.WorkspaceResultKilnPlanID), Name: "Plan",
	}}, refused.UsedBy)
	kept := env.Unscoped.CustomField.GetX(t.Context(), fixtures.CustomFieldKilnPlanID)
	assert.Equal(t, "string", string(kept.Type))
}

// The refusal points at the test of the filter that names the Tag.
func TestSiteWorkspaceResultsCreateRefusesATagTheWorkspaceLacks(t *testing.T) {
	env := testhelper.Setup(t)
	abe := env.SiteActor(t, fixtures.TidewaterManagerAbeEmail)
	params := siteapi.SiteWorkspaceResultsCreateParams{WorkspaceID: eid(fixtures.TidewaterMillID)}
	form := fakeResultForm(gofakeit.New(1))
	form.Matcher.Selection = systemSelection("contact.tagged")
	form.Matcher.Filter = siteapi.NewOptEventFilterInput(testhelper.ConditionInput[siteapi.EventFilterInput](t,
		`{"kind":"group","combinator":"and","entries":[{"kind":"property","key":"tag","test":{"kind":"text","operator":"eq","value":"wholesale"}}]}`))

	_, err := abe.SiteWorkspaceResultsCreate(t.Context(), form, params)

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, refused.Fields, "matcher.filter.entries[0]")
	names := storedResults(t, env, fixtures.TidewaterMillID)
	assert.Equal(t, []string{"Trial", "Call"}, names)
}

// Kiln keeps two Automations, whose goals are kiln_paid, which its Results list already, and kiln_renewed.
func TestSiteWorkspaceResultsSuggestionsAreTheGoalsTheListLacks(t *testing.T) {
	env := testhelper.Setup(t)
	abe := env.SiteActor(t, fixtures.TidewaterManagerAbeEmail)
	params := siteapi.SiteWorkspaceResultsSuggestionsParams{WorkspaceID: eid(fixtures.TidewaterKilnID)}

	suggested, err := abe.SiteWorkspaceResultsSuggestions(t.Context(), params)

	require.NoError(t, err)
	actions := lo.Map(suggested.Items, func(m siteapi.ResultMatcher, _ int) string {
		selection, _ := m.Selection.OneOf.GetCustomerEventSelection()
		return selection.Action
	})
	assert.Equal(t, []string{"kiln_renewed"}, actions)
}
