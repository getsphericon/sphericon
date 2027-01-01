package condition_test

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
)

func sourceKind(position string, test leaf) leaf {
	return leaf{"kind": "source", "position": position, "test": test}
}

func sourceDetail(position, detail string, test leaf) leaf {
	return leaf{"kind": "sourceDetail", "position": position, "detail": detail, "test": test}
}

func oscorpMatches(t *testing.T, env *testhelper.TestEnv, l any) []string {
	t.Helper()
	return emailsIn(t, env, fixtures.OscorpID, segmentOf(l))
}

// Anna's two Sources differ, Andy's are direct and Bella's is unknown: a kind, and unknown and
// direct, are told apart, and "is not" passes over the unknown, which only a negated group takes in.
func TestSourceKindTests(t *testing.T) {
	env := testhelper.Setup(t)
	const anna, andy, bella = fixtures.OscorpAnnaEmail, fixtures.OscorpAndyEmail, fixtures.OscorpBellaEmail

	for name, tc := range map[string]struct {
		leaf any
		want []string
	}{
		"first is":           {sourceKind("first", text("eq", "organic_search")), []string{anna}},
		"last is":            {sourceKind("last", text("eq", "paid_search")), []string{anna}},
		"not of the other":   {sourceKind("first", text("eq", "paid_search")), nil},
		"direct":             {sourceKind("last", text("eq", "direct")), []string{andy}},
		"is not direct":      {sourceKind("last", text("neq", "direct")), []string{anna}},
		"is not paid search": {sourceKind("last", text("neq", "paid_search")), []string{andy}},
		"known":              {sourceKind("last", presence("set")), []string{andy, anna}},
		"unknown":            {sourceKind("last", presence("notSet")), []string{bella}},
		"negated is":         {negated(sourceKind("last", text("eq", "paid_search"))), []string{andy, bella}},
		"negated direct":     {negated(sourceKind("last", text("eq", "direct"))), []string{anna, bella}},
		"negated is not":     {negated(sourceKind("last", text("neq", "direct"))), []string{andy, bella}},
	} {
		got := oscorpMatches(t, env, tc.leaf)
		assert.Equal(t, tc.want, got, name)
	}
}

// Each detail is compared as a Contact attribute is, contains alone ignoring the letter case. A detail
// the Source does not give (Andy's) and every detail of an unknown one (Bella's) fail "is not" and
// hold "is not set".
func TestSourceDetailTests(t *testing.T) {
	env := testhelper.Setup(t)
	const anna, andy, bella = fixtures.OscorpAnnaEmail, fixtures.OscorpAndyEmail, fixtures.OscorpBellaEmail

	for name, value := range map[conditiontree.SourceDetail]string{
		conditiontree.DetailCampaignID: "2200", conditiontree.DetailCampaignName: "Spring Sale",
		conditiontree.DetailUtmSource: "Google", conditiontree.DetailUtmMedium: "cpc",
		conditiontree.DetailUtmTerm: "garden tools", conditiontree.DetailUtmContent: "banner-a",
		conditiontree.DetailReferrer: "https://news.example.com/Deals",
	} {
		detail := string(name)
		for name, tc := range map[string]struct {
			leaf any
			want []string
		}{
			"is":           {sourceDetail("last", detail, text("eq", value)), []string{anna}},
			"begins with":  {sourceDetail("last", detail, text("beginsWith", value[:2])), []string{anna}},
			"contains":     {sourceDetail("last", detail, text("contains", strings.ToUpper(value[1:]))), []string{anna}},
			"is not it":    {sourceDetail("last", detail, text("neq", value)), nil},
			"is not other": {sourceDetail("last", detail, text("neq", "other")), []string{anna}},
			"set":          {sourceDetail("last", detail, presence("set")), []string{anna}},
			"not set":      {sourceDetail("last", detail, presence("notSet")), []string{andy, bella}},
			"negated is":   {negated(sourceDetail("last", detail, text("eq", value))), []string{andy, bella}},
		} {
			got := oscorpMatches(t, env, tc.leaf)
			assert.Equal(t, tc.want, got, detail+" "+name)
		}
	}
}

func TestSourceDetailKeepsTheLetterCaseButInContains(t *testing.T) {
	env := testhelper.Setup(t)

	exact := oscorpMatches(t, env, sourceDetail("last", "utmSource", text("eq", "google")))
	prefix := oscorpMatches(t, env, sourceDetail("last", "utmSource", text("beginsWith", "goo")))
	part := oscorpMatches(t, env, sourceDetail("last", "utmSource", text("contains", "goo")))

	assert.Empty(t, exact)
	assert.Empty(t, prefix)
	assert.Equal(t, []string{fixtures.OscorpAnnaEmail}, part)
}

func TestSourceDetailReadsThePositionItNames(t *testing.T) {
	env := testhelper.Setup(t)

	got := oscorpMatches(t, env, sourceDetail("first", "referrer", text("eq", "https://www.google.com/")))
	other := oscorpMatches(t, env, sourceDetail("last", "referrer", text("eq", "https://www.google.com/")))

	assert.Equal(t, []string{fixtures.OscorpAnnaEmail}, got)
	assert.Empty(t, other)
}

// A Branch path of an Automation reads one Contact by the same compile.
func TestABranchReadsTheSources(t *testing.T) {
	env := testhelper.Setup(t)
	conds := []conditiontree.Branch{
		branchOf(sourceKind("last", text("eq", "paid_search"))),
		branchOf(sourceKind("last", presence("notSet"))),
		branchOf(sourceDetail("last", "campaignName", text("eq", "Spring Sale"))),
	}

	got, err := condition.New(time.Now).Outcomes(t.Context(), scoped.New(env.DB, fixtures.OscorpID), condition.OutcomesInput{ContactID: fixtures.OscorpAnnaID, Conditions: conds})

	require.NoError(t, err)
	assert.Equal(t, []conditiontree.Truth{conditiontree.TruthTrue, conditiontree.TruthFalse, conditiontree.TruthTrue}, got)
}
