package external_test

import (
	"net/http"
	"strconv"
	"testing"
	"uuid"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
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

// saveBranch creates an Automation whose root path holds the Branch written as doc, then a wait.
func saveBranch(t *testing.T, c *externalapi.Client, doc string) (*externalapi.AutomationResource, error) {
	t.Helper()
	// test writes: saving the branch step through /api is the operation under test: every caller asserts what the save keeps or the refusal it answers
	return testhelper.ResponseOf(c.AutomationsCreate(t.Context(), &externalapi.CreateAutomationInput{
		Name: "Branches", Trigger: testhelper.ExternalTrigger("signup"),
		Steps: externalapi.NewOptAutomationPathInput(testhelper.ExternalPath(
			testhelper.ExternalBranch(t, doc),
			externalapi.WaitStepInput{Seconds: 60},
		)),
	}, externalapi.AutomationsCreateParams{}))
}

// A Branch is kept as written (ADR 0124): its paths in order with their ids, Conditions and Steps,
// a Branch nested in a path, its otherwise; the Step after it stays after it.
func TestExternalAutomationKeepsABranchesTree(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, stepAuthorScopes...)

	created, err := saveBranch(t, c, `{"id":"`+branchID+`","type":"branch","paths":[
		{"id":"`+vipPathID+`","condition":`+vipCondition+`,"steps":[
			{"id":"`+vipStepID+`","type":"apply_tag","tag":"thanked"},
			{"id":"`+nestedID+`","type":"branch","paths":[{"condition":`+vipCondition+`,"steps":[]}],"otherwise":{"steps":[]}}
		]}],
		"otherwise":{"id":"`+otherwiseID+`","steps":[{"type":"wait","seconds":5}]}}`)
	require.NoError(t, err)
	got, err := c.AutomationsGet(t.Context(), externalapi.AutomationsGetParams{AutomationID: created.ID})
	require.NoError(t, err)

	steps := got.Response.Draft.Value.Steps.Steps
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

	_, err := saveBranch(t, c, `{"id":"`+branchID+`","type":"branch","paths":[
		{"condition":{"kind":"group","combinator":"and","entries":[
			{"kind":"customField","key":"no_such_field","test":{"kind":"presence","operator":"set"}}]},"steps":[]}],
		"otherwise":{"steps":[]}}`)

	detail := refusedNaming(t, err, branchID, "branch")
	assert.Contains(t, detail, "no_such_field")
}

// A Branch path's Condition takes the order test (ADR 0162), and the one that bounds a count by a
// negative number is refused.
func TestExternalAutomationBranchConditionTakesAnOrderTest(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, stepAuthorScopes...)
	branchOn := func(leaf string) string {
		return `{"id":"` + branchID + `","type":"branch","paths":[{"condition":{"kind":"group","combinator":"and","entries":[` + leaf +
			`]},"steps":[]}],"otherwise":{"steps":[]}}`
	}

	_, repeat := saveBranch(t, c, branchOn(`{"kind":"order","test":{"measure":"count","operator":"atLeast","times":2}}`))
	_, lapsed := saveBranch(t, c, branchOn(`{"kind":"order","test":{"measure":"last","when":{"kind":"withinLast","days":90}}}`))
	_, negative := saveBranch(t, c, branchOn(`{"kind":"order","test":{"measure":"count","operator":"atLeast","times":-1}}`))

	require.NoError(t, repeat)
	require.NoError(t, lapsed)
	testhelper.ExternalRefusal(t, negative, http.StatusBadRequest)
}

// branchOnSender is a Branch whose one path's Condition counts the action's Events sent by the
// Broadcast id (ADR 0153).
func branchOnSender(selection string, id int64) string {
	return `{"id":"` + branchID + `","type":"branch","paths":[
		{"condition":{"kind":"group","combinator":"and","entries":[
			{"kind":"event","selection":` + selection + `,"operator":"atLeast","times":1,"filter":{"kind":"group","combinator":"and","entries":[
				{"kind":"sentBy","sender":"broadcast","id":"` + strconv.FormatInt(id, 10) + `"}]}}]},"steps":[]}],
		"otherwise":{"steps":[]}}`
}

// A Branch path's event test takes a filter as a Segment's does (ADR 0153): one naming a Broadcast
// of the Workspace, archived or not, is saved; one naming a Broadcast it does not have is refused
// (400) naming the Branch, the path and the test; a sent-by test of an action no message sends is
// refused (400).
func TestExternalAutomationBranchConditionNamesWhatSentAMessage(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, stepAuthorScopes...)

	_, known := saveBranch(t, c, branchOnSender(`{"kind":"system","action":"message.clicked","channels":["email"]}`, fixtures.BroadcastArchivedID))
	_, unknown := saveBranch(t, c, branchOnSender(`{"kind":"system","action":"message.clicked","channels":["email"]}`, fixtures.BroadcastDunderNewsletterID))
	_, notAMessage := saveBranch(t, c, branchOnSender(`{"kind":"customer","action":"order.completed"}`, fixtures.BroadcastArchivedID))

	require.NoError(t, known)
	refused := testhelper.ExternalRefusal(t, unknown, http.StatusBadRequest)
	assert.Contains(t, refused.Detail.Or(""), branchID+" (branch): path 1: entry 0: filter: entry 0:")
	refusedNaming(t, notAMessage, branchID, "branch")
}
