package external_test

import (
	"fmt"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
)

// A Split's paths are compared with the first on the goal rate on /api as on /ui (ADR 0192): a
// shop reports shoppers, enrolls them by an Event, the goal Event arrives later, the module clock
// moves on and the report is read with its Splits.
const (
	reportSplit   = "3d8f6a10-5b2c-4e7d-9a41-0000000000a1"
	reportControl = "3d8f6a10-5b2c-4e7d-9a41-0000000000b1"
	reportVariant = "3d8f6a10-5b2c-4e7d-9a41-0000000000b2"
)

// Of 110 shoppers a path, 25 of the control's bought within the window and 60 of the variant's: the
// variant is significantly better, read at 5% over the one comparison. A version the Automation never
// published is refused as not found.
func TestTheAutomationReportComparesASplitsPathsOnTheGoalRate(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now), testhelper.Committed()) // the Steps send through the run fence, which holds a connection beside the send's own
	clock.Set(env.FixturesNow())
	c := env.ExternalScoped(t, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite, apitokens.ScopeAutomationsPublish)
	split := testhelper.ExternalSplit(t, `{"type":"split","paths":[{"weight":50,"steps":[]},{"weight":50,"steps":[]}]}`)
	split.ID, split.Paths[0].ID, split.Paths[1].ID = stepID(reportSplit), stepID(reportControl), stepID(reportVariant)
	// test writes: the shop's integration authoring and publishing the Split and its goal is the Automation whose report is read
	created, err := testhelper.ResponseOf(c.AutomationsCreate(t.Context(), &externalapi.CreateAutomationInput{
		Name: "Cart split", Trigger: testhelper.ExternalTrigger("cart_left"),
		GoalEvent: externalapi.NewOptNilEventMatcherInput(testhelper.ExternalMatcher("bought")),
		Steps:     externalapi.NewOptAutomationPathInput(testhelper.ExternalPath(split)),
	}, externalapi.AutomationsCreateParams{}))
	require.NoError(t, err)
	// test writes: see above
	_, err = c.AutomationsPublish(t.Context(), externalapi.AutomationsPublishParams{AutomationID: created.ID, IfMatch: testhelper.ETag(env.AutomationRevision(t.Context(), t, testhelper.Key(created.ID)))})
	require.NoError(t, err)
	byPath := shoppersByPath(t, env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.AcmeID, apitokens.ScopeContactsWrite)), 300)
	control, variant := byPath[0][:110], byPath[1][:110]
	// test writes: the shop's Event enrolls each shopper, and the Split sends them down their path at once
	env.ShopEmailEvents(t, fixtures.AcmeID, slices.Concat(control, variant), "cart_left")
	clock.Advance(24 * time.Hour)
	// test writes: the goal Event arrives on its own a day after, whatever became of the Enrollment
	env.ShopEmailEvents(t, fixtures.AcmeID, slices.Concat(control[:25], variant[:60]), "bought")
	clock.Advance(7 * 24 * time.Hour)

	got, err := c.AutomationsReport(t.Context(), externalapi.AutomationsReportParams{AutomationID: created.ID})
	_, unknown := c.AutomationsReport(t.Context(), externalapi.AutomationsReportParams{AutomationID: created.ID, Version: externalapi.NewOptInt32(99)})

	require.NoError(t, err)
	require.NotEmpty(t, got.Splits)
	reported := got.Splits[0]
	assert.EqualValues(t, 7, reported.ConversionWindowDays)
	goal := lo.FindOrElse(reported.Comparisons, externalapi.PathComparison{}, func(c externalapi.PathComparison) bool {
		return c.Path.PathID == externalapi.StepID(automationstep.MustParseID(reportVariant))
	})
	assert.Equal(t, externalapi.ComparedFigureGoalRate, goal.Figure)
	assert.Equal(t, externalapi.ComparisonStatusSignificant, goal.Status)
	assert.Equal(t, externalapi.NewOptComparisonDirection(externalapi.ComparisonDirectionBetter), goal.Direction)
	assert.EqualValues(t, 25, goal.Control.Successes)
	assert.EqualValues(t, 60, goal.Path.Successes)
	assert.EqualValues(t, 110, goal.Control.Count)
	assert.InDelta(t, 0.3182, goal.Difference, 1e-4)
	assert.InDelta(t, 0.0844, goal.Lower.Value, 1e-4)
	assert.InDelta(t, 0.5520, goal.Upper.Value, 1e-4)
	testhelper.ExternalRefusal(t, unknown, http.StatusNotFound)
}

// shoppersByPath reaches n new shoppers through /api and returns their addresses by the path of the
// Split their draw lands on, in the order of the paths.
func shoppersByPath(t *testing.T, c *externalapi.Client, n int) [][]string {
	t.Helper()
	in := &externalapi.UpsertContactsInput{}
	for i := range n {
		email := fmt.Sprintf("report-split-%d@example.com", i)
		in.Contacts = append(in.Contacts, externalapi.UpsertContactInput{
			SubjectID: externalapi.NewOptNilString("shopper-" + email), Email: externalapi.NewOptNilEmailAddress(externalapi.EmailAddress(email)),
		})
	}
	// test writes: a shopper the shop reports is how a Contact comes to be; the draw of each decides the path
	got, err := c.ContactsBatchUpsert(t.Context(), in, externalapi.ContactsBatchUpsertParams{})
	require.NoError(t, err)
	paths := []automationstep.ID{automationstep.MustParseID(reportControl), automationstep.MustParseID(reportVariant)}
	split := automationstep.Split{Paths: []automationstep.SplitPath{{ID: paths[0], Weight: 50}, {ID: paths[1], Weight: 50}}}
	byPath := make([][]string, len(paths))
	for i := range got.Results {
		at := lo.IndexOf(paths, split.At(automationstep.Draw(testhelper.Key(got.Results[i].ContactID.Value), automationstep.MustParseID(reportSplit), 1)))
		byPath[at] = append(byPath[at], string(in.Contacts[i].Email.Value))
	}
	return byPath
}
