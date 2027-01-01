package external_test

import (
	"encoding/json"
	"net/http"
	"testing"
	"uuid"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automationversion"

	"github.com/getsphericon/sphericon/ent/automation"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
)

// The ids a Branch of these tests is written with: the Branch, its paths and a Step of one.
const (
	branchID    = "1a6b8d1e-6c2a-4a55-8f7e-3c1d2b4a5e01"
	vipPathID   = "1a6b8d1e-6c2a-4a55-8f7e-3c1d2b4a5e02"
	otherwiseID = "1a6b8d1e-6c2a-4a55-8f7e-3c1d2b4a5e03"
	vipStepID   = "1a6b8d1e-6c2a-4a55-8f7e-3c1d2b4a5e04"
	nestedID    = "1a6b8d1e-6c2a-4a55-8f7e-3c1d2b4a5e05"
)

// vipCondition is a Branch path's Condition that tests the Tag "vip".
const vipCondition = `{"kind":"group","combinator":"and","entries":[{"kind":"tag","name":"vip","operator":"has"}]}`

// saveBranch creates an Automation whose root path holds the Branch given, then a wait.
func saveBranch(t *testing.T, c *externalapi.Client, branch externalapi.BranchStepInput) (*externalapi.AutomationResource, error) {
	t.Helper()
	// test writes: saving the branch step through /api is the operation under test: every caller asserts what the save keeps or the refusal it answers
	return testhelper.ResponseOf(c.AutomationsCreate(t.Context(), &externalapi.CreateAutomationInput{
		Name: "Branches", Trigger: testhelper.ExternalTrigger("signup"),
		Steps: externalapi.NewOptAutomationPathInput(testhelper.ExternalPath(
			branch,
			externalapi.WaitStepInput{Seconds: 60},
		)),
	}, externalapi.AutomationsCreateParams{}))
}

// A Branch is kept as written (ADR 0124): its paths in order with their ids, Conditions and Steps,
// a Branch nested in a path, its otherwise; the Step after it stays after it.
func TestExternalAutomationKeepsABranchesTree(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, stepAuthorScopes...)

	written := testhelper.ExternalBranch(t, `{"type":"branch","paths":[
		{"condition":{"kind":"group","combinator":"and","entries":[{"kind":"tag","name":"vip","operator":"has"}]},"steps":[
			{"type":"apply_tag","tag":"thanked"},
			{"type":"branch","paths":[{"condition":{"kind":"group","combinator":"and","entries":[{"kind":"tag","name":"vip","operator":"has"}]},"steps":[]}],"otherwise":{"steps":[]}}
		]}],
		"otherwise":{"steps":[{"type":"wait","seconds":5}]}}`)
	written.ID, written.Paths[0].ID, written.Otherwise.ID = stepID(branchID), stepID(vipPathID), stepID(otherwiseID)
	written.Paths[0].Steps[0].OneOf.ApplyTagStepInput.ID = stepID(vipStepID)
	written.Paths[0].Steps[1].OneOf.BranchStepInput.ID = stepID(nestedID)

	// The answer is the Automation read back from storage.
	created, err := saveBranch(t, c, written)

	require.NoError(t, err)
	steps := created.Draft.Value.Steps.Steps
	types := stepTypes(steps)
	require.Equal(t, []externalapi.AutomationStepSumType{externalapi.BranchStepAutomationStepSum, externalapi.WaitStepAutomationStepSum}, types)
	b := steps[0].OneOf.BranchStep
	assert.Equal(t, branchID, uuid.UUID(b.ID).String())
	pathIDs := lo.Map(b.Paths, func(p externalapi.BranchPath, _ int) string { return uuid.UUID(p.ID).String() })
	require.Equal(t, []string{vipPathID}, pathIDs)
	cond, err := b.Paths[0].Condition.MarshalJSON()
	require.NoError(t, err)
	assert.JSONEq(t, vipCondition, string(cond))
	vipTypes := pathStepTypes(b.Paths[0].Steps)
	require.Equal(t, []externalapi.PathStepSumType{externalapi.ApplyTagStepPathStepSum, externalapi.BranchStepPathStepSum}, vipTypes)
	assert.Equal(t, vipStepID, uuid.UUID(b.Paths[0].Steps[0].OneOf.ApplyTagStep.ID).String())
	nested := b.Paths[0].Steps[1].OneOf
	assert.NotEmpty(t, nested.BranchStep.Paths[0].ID, "a nested path is given an id")
	assert.NotEmpty(t, nested.BranchStep.Otherwise.ID)
	assert.Equal(t, otherwiseID, uuid.UUID(b.Otherwise.ID).String())
	otherwiseTypes := stepTypes(b.Otherwise.Steps)
	assert.Equal(t, []externalapi.AutomationStepSumType{externalapi.WaitStepAutomationStepSum}, otherwiseTypes)
	assert.False(t, b.Unknown.Set, "a Branch saved without an unknown path has none")
	assertStoredAutomation(t, env, created, "Branches")
}

// refusedNaming asserts err is the refusal of a save that names the Step by its id and kind.
func refusedNaming(t *testing.T, err error, id, kind string) string {
	t.Helper()
	refused := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	detail := refused.Detail.Or("")
	assert.Contains(t, detail, id)
	assert.Contains(t, detail, "("+kind+")")
	return detail
}

// A Branch path's Condition is checked as a Rule's: one naming a Custom field the Workspace lacks
// is refused, naming the Branch.
func TestExternalAutomationRefusesABranchConditionOnAnUnknownCustomField(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, stepAuthorScopes...)

	branch := testhelper.ExternalBranch(t, `{"type":"branch","paths":[
		{"condition":{"kind":"group","combinator":"and","entries":[
			{"kind":"customField","key":"no_such_field","test":{"kind":"presence","operator":"set"}}]},"steps":[]}],
		"otherwise":{"steps":[]}}`)
	branch.ID = stepID(branchID)

	_, err := saveBranch(t, c, branch)

	detail := refusedNaming(t, err, branchID, "branch")
	assert.Contains(t, detail, "no_such_field")
	assertNoAutomationNamed(t, env, fixtures.AcmeID, "Branches")
}

// assertNoAutomationNamed asserts the Workspace holds no Automation of the name: a refused save
// stored nothing.
func assertNoAutomationNamed(t *testing.T, env *testhelper.TestEnv, workspaceID int64, name string) {
	t.Helper()
	stored := env.Unscoped.Automation.Query().Where(automation.WorkspaceID(workspaceID), automation.Name(name)).IDsX(t.Context())
	assert.Empty(t, stored)
}

// assertStoredAutomation asserts the id and revision the answer gives, which a client sends next, are
// those of the stored Automation of the name.
func assertStoredAutomation(t *testing.T, env *testhelper.TestEnv, answered *externalapi.AutomationResource, name string) {
	t.Helper()
	stored := env.Unscoped.Automation.GetX(t.Context(), testhelper.Key(answered.ID))
	assert.Equal(t, name, stored.Name)
	assert.Equal(t, stored.Revision, int64(answered.Revision))
	// The newest version holds the Steps the answer shows: the draft, or the live one without a draft.
	shown := answered.Draft.Or(answered.Live.Value)
	newest := env.Unscoped.AutomationVersion.Query().Where(automationversion.AutomationID(stored.ID)).
		Order(ent.Desc(automationversion.FieldVersion)).FirstX(t.Context())
	answeredJSON := testhelper.JSONOf(t, &shown.Steps)
	answeredPath := pathIDs(t, []byte(answeredJSON))
	storedJSON, err := json.Marshal(newest.Steps)
	require.NoError(t, err)
	storedPath := pathIDs(t, storedJSON)
	assert.Equal(t, answeredPath, storedPath)
}

// rootPath is a path of Steps by its id and theirs.
type rootPath struct {
	ID    string `json:"id"`
	Steps []struct {
		ID string `json:"id"`
	} `json:"steps"`
}

func pathIDs(t *testing.T, document []byte) rootPath {
	t.Helper()
	var path rootPath
	require.NoError(t, json.Unmarshal(document, &path))
	return path
}

// A Branch path's Condition takes the order test (ADR 0162).
func TestExternalAutomationBranchConditionTakesAnOrderTest(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, stepAuthorScopes...)
	for name, leaf := range map[string]string{
		"a count":    `{"kind":"order","test":{"measure":"count","operator":"atLeast","times":2}}`,
		"the latest": `{"kind":"order","test":{"measure":"last","when":{"kind":"withinLast","days":90}}}`,
	} {
		t.Run(name, func(t *testing.T) {
			branch := branchWith(t, testhelper.GroupOf(t, conditiontree.And, leaf))

			created, err := saveBranch(t, c, branch)

			require.NoError(t, err)
			assertStoredAutomation(t, env, created, "Branches")
		})
	}
}

func TestExternalAutomationRefusesAnOrderTestBoundByANegativeCount(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, stepAuthorScopes...)
	branch := branchWith(t, testhelper.GroupOf(t, conditiontree.And, `{"kind":"order","test":{"measure":"count","operator":"atLeast","times":-1}}`))

	_, err := saveBranch(t, c, branch)

	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assertNoAutomationNamed(t, env, fixtures.AcmeID, "Branches")
}

// branchWith is the Branch branchID whose one path holds the Condition written as condition.
func branchWith(t *testing.T, condition string) externalapi.BranchStepInput {
	t.Helper()
	return externalapi.BranchStepInput{
		ID:   stepID(branchID),
		Type: externalapi.BranchStepInputTypeBranch,
		Paths: []externalapi.BranchPathInput{{
			Condition: testhelper.ConditionInput[externalapi.BranchConditionInput](t, condition),
		}},
	}
}

// branchOnSender is a Branch whose one path's Condition counts the action's Events sent by the
// Broadcast id (ADR 0153).
func branchOnSender(t *testing.T, selection string, id int64) externalapi.BranchStepInput {
	t.Helper()
	var counted externalapi.EventCountSelectionInput
	require.NoError(t, counted.UnmarshalJSON([]byte(selection)))
	sentBy := testhelper.JSONOf(t, &externalapi.SentByLeafInput{
		Kind: externalapi.SentByLeafInputKindSentBy, Sender: externalapi.MessageSenderBroadcast, ID: testhelper.EID[externalapi.EntityID](id),
	})
	leaf := testhelper.JSONOf(t, &externalapi.EventLeafInput{
		Kind: externalapi.EventLeafInputKindEvent, Selection: counted, Operator: externalapi.EventCountOperatorAtLeast, Times: 1,
		Filter: externalapi.NewOptEventFilterInput(testhelper.ConditionInput[externalapi.EventFilterInput](t, testhelper.GroupOf(t, conditiontree.And, sentBy))),
	})
	return branchWith(t, testhelper.GroupOf(t, conditiontree.And, leaf))
}

// A Branch path's event test takes a filter as a Segment's does (ADR 0153): one naming a Broadcast
// of the Workspace, archived or not, is saved.
func TestExternalAutomationBranchConditionNamesWhatSentAMessage(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, stepAuthorScopes...)
	branch := branchOnSender(t, `{"kind":"system","action":"message.clicked","channels":["email"]}`, fixtures.BroadcastArchivedID)

	created, err := saveBranch(t, c, branch)

	require.NoError(t, err)
	assertStoredAutomation(t, env, created, "Branches")
}

// One naming a Broadcast the Workspace does not have is refused (400) naming the Branch, the path
// and the test, and so is a sent-by test of an action no message sends.
func TestExternalAutomationRefusesABranchConditionNamingNoSender(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, stepAuthorScopes...)
	for name, tc := range map[string]struct {
		selection string
		sender    int64
		detail    string
	}{
		"another Workspace's Broadcast": {`{"kind":"system","action":"message.clicked","channels":["email"]}`, fixtures.BroadcastDunderNewsletterID, branchID + " (branch): path 1: entry 0: filter: entry 0:"},
		"an action no message sends":    {`{"kind":"customer","action":"order.completed"}`, fixtures.BroadcastArchivedID, branchID},
	} {
		t.Run(name, func(t *testing.T) {
			branch := branchOnSender(t, tc.selection, tc.sender)

			_, err := saveBranch(t, c, branch)

			detail := refusedNaming(t, err, branchID, "branch")
			assert.Contains(t, detail, tc.detail)
			assertNoAutomationNamed(t, env, fixtures.AcmeID, "Branches")
		})
	}
}
