package site_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/outboundmessage"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/statistics"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
)

// A content variant Split (ADR 0192) is compared on the click rate and the Revenue per recipient of
// its paths' emails beside the goal rate. Acme's Owner builds the Automation as a Workspace does: a
// Split of two emails, an Event that enrolls each Contact, the module clock that moves them through
// the Split, a link followed, an Order the shop reports, and the report read on /site. The path of
// a Contact is the hash's: each test enrolls the Contacts whose draw is the path it wants
// (automationstep.Draw), and sets none.

const (
	variantSplit = "7a1c3e5f-2b4d-4f60-8a1b-0000000000a1"
	controlPath  = "7a1c3e5f-2b4d-4f60-8a1b-0000000000b1"
	variantPath  = "7a1c3e5f-2b4d-4f60-8a1b-0000000000b2"
	controlMail  = "7a1c3e5f-2b4d-4f60-8a1b-0000000000c1"
	variantMail  = "7a1c3e5f-2b4d-4f60-8a1b-0000000000c2"
	cartLink     = "https://acme.example.com/cart"

	// personBrowser is a person's browser following a link, never software reading it (ADR 0053).
	personBrowser = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.0 Safari/605.1.15"
)

// acmeSplit is Acme's Automation under test: a 50/50 Split of two emails.
type acmeSplit struct {
	env   *testhelper.TestEnv
	clock *testhelper.Clock
	owner *siteapi.Client
	id    siteapi.EntityId
	next  int
}

func newAcmeSplit(t *testing.T) *acmeSplit {
	t.Helper()
	return newAcmeSplitOf(t, func(email func(id, subject string) string) string {
		return `{"id":"` + controlPath + `","weight":50,"steps":[` + email(controlMail, "Your cart waits") + `]},` +
			`{"id":"` + variantPath + `","weight":50,"steps":[` + email(variantMail, "Still thinking?") + `]}`
	})
}

// newAcmeSplitOf is newAcmeSplit with the Split's two paths as paths writes them, given the email
// Step of a path as its JSON.
func newAcmeSplitOf(t *testing.T, paths func(email func(id, subject string) string) string) *acmeSplit {
	t.Helper()
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	clock.Set(env.FixturesNow())
	w := &acmeSplit{env: env, clock: clock, owner: env.SiteActor(t, fixtures.OwnerJohnEmail)}
	ws := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)
	email := func(id, subject string) string {
		return `{"id":"` + id + `","type":"email","subject":"` + subject + `","doc":[{"type":"paragraph","content":[{"type":"text","text":"Your cart waits","styles":{}}]},` + footerParagraph + `]}`
	}
	// test writes: saving and publishing the Automation as its Owner does is the set-up of every test here
	created, err := w.owner.SiteAutomationsCreate(t.Context(), &siteapi.CreateAutomationInput{
		Name:      "Cart split",
		Trigger:   testhelper.SiteTrigger("cart_left"),
		GoalEvent: siteapi.NewOptNilEventMatcherInput(testhelper.SiteMatcher("Order Completed")),
		Steps: testhelper.SitePathEdit(testhelper.SiteSplit(t, `{"id":"`+variantSplit+`","type":"split","paths":[`+
			paths(email)+`]}`)),
	}, siteapi.SiteAutomationsCreateParams{WorkspaceId: ws})
	require.NoError(t, err)
	// test writes: see above
	_, err = w.owner.SiteAutomationsPublish(t.Context(), &siteapi.RevisionInput{Revision: siteapi.Revision(env.AutomationRevision(t.Context(), t, testhelper.Key(created.ID)))},
		siteapi.SiteAutomationsPublishParams{WorkspaceId: ws, ID: created.ID})
	require.NoError(t, err)
	w.id = created.ID
	return w
}

// shoppers reaches n new shoppers of Acme through /api, as its shop does, and returns the addresses
// of those whose draw at the Split puts them on each path, the first enrollment's round being 1.
func (w *acmeSplit) shoppers(t *testing.T, n int) (control, variant []string) {
	t.Helper()
	in := &externalapi.UpsertContactsInput{}
	for range n {
		w.next++
		email := fmt.Sprintf("split-%d@example.com", w.next)
		in.Contacts = append(in.Contacts, externalapi.UpsertContactInput{
			SubjectId: externalapi.NewOptNilString("shopper-" + email), Email: externalapi.NewOptNilEmailAddress(externalapi.EmailAddress(email)),
		})
	}
	shop := w.env.ExternalWithToken(t, w.env.ScopedBearerFor(t, fixtures.AcmeID, apitokens.ScopeContactsWrite))
	// test writes: a shopper the shop reports is how a Contact comes to be; the draw of each decides the path
	got, err := shop.ContactsBatchUpsert(t.Context(), in, externalapi.ContactsBatchUpsertParams{})
	require.NoError(t, err)
	split := automationstep.MustParseID(variantSplit)
	for i, r := range got.Results {
		onControl := automationstep.Draw(testhelper.Key(r.ContactId.Value), split, 1) < 50
		control = append(control, lo.Ternary(onControl, string(in.Contacts[i].Email.Value), ""))
		variant = append(variant, lo.Ternary(onControl, "", string(in.Contacts[i].Email.Value)))
	}
	return lo.Compact(control), lo.Compact(variant)
}

// reach has the shoppers leave a cart: each is enrolled by the Event, and the Split's email goes out.
func (w *acmeSplit) reach(t *testing.T, emails []string) {
	t.Helper()
	for _, email := range emails {
		// test writes: the shop's Event is what enrolls a shopper, and the clock the module reads moves them through the Split
		w.env.ShopEmailEvent(t, fixtures.AcmeID, email, "cart_left")
	}
}

// follow has the shoppers follow, in a person's browser, a link of the email they were sent.
func (w *acmeSplit) follow(t *testing.T, emails []string) {
	t.Helper()
	for _, email := range emails {
		sent := w.env.Unscoped.OutboundMessage.Query().Where(outboundmessage.Destination(email), outboundmessage.AutomationID(testhelper.Key(w.id))).OnlyX(t.Context())
		link, err := w.env.Tracker.ClickURL(w.env.Tracked(t, sent.ID), cartLink)
		require.NoError(t, err)
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/e/c/"+link[len(w.env.Tracker.Origin()+"/e/c/"):], nil)
		req.Header.Set("User-Agent", personBrowser)
		req.Header.Set("X-Forwarded-For", "192.0.2.10")
		// test writes: a person following the link of their email is the click the figures count
		require.Equal(t, http.StatusFound, w.env.Serve(req).Code)
	}
	w.env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
}

// order has the shop report an Order of total for each shopper, the ids made from their addresses.
func (w *acmeSplit) order(t *testing.T, total string, emails []string) {
	t.Helper()
	for _, email := range emails {
		// test writes: the Order the shop reports is what earns a click its credit and a shopper their goal
		w.env.ShopEmailOrder(t, fixtures.AcmeID, email, "Order Completed", shopOrder("S-"+email, total, "USD"))
	}
}

func (w *acmeSplit) report(t *testing.T) siteapi.AutomationSplitFigures {
	t.Helper()
	got, err := w.owner.SiteAutomationReportsGet(t.Context(), siteapi.SiteAutomationReportsGetParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), AutomationId: w.id})
	require.NoError(t, err)
	require.NotEmpty(t, got.Splits)
	return got.Splits[0]
}

func comparisonOf(figure siteapi.ComparedFigure, split siteapi.AutomationSplitFigures) siteapi.PathComparison {
	return lo.FindOrElse(split.Comparisons, siteapi.PathComparison{}, func(c siteapi.PathComparison) bool { return c.Figure == figure })
}

// Two paths with one email each are compared on the click rate and the Revenue per recipient beside
// the goal rate, three figures over two paths each read at 5% over 3. The control's 110 emails drew 12
// clicks and 10 Orders of 20.00; the variant's 110 drew 60 clicks and 40 Orders, 20 of 30.00 and 20
// of 40.00: past the minimums, and far apart.
func TestASplitOfTwoEmailsIsComparedOnClickRateAndRevenuePerRecipientBesideTheGoalRate(t *testing.T) {
	w := newAcmeSplit(t)
	control, variant := w.shoppers(t, 300)
	control, variant = control[:110], variant[:110]
	w.reach(t, append(slices.Clone(control), variant...))
	w.follow(t, append(slices.Clone(control[:12]), variant[:60]...))
	w.order(t, "20.00", control[:10])
	w.order(t, "30.00", variant[:20])
	w.order(t, "40.00", variant[20:40])
	w.clock.Advance(8 * 24 * time.Hour)

	got := w.report(t)

	figures := lo.Map(got.Comparisons, func(c siteapi.PathComparison, _ int) siteapi.ComparedFigure { return c.Figure })
	assert.Equal(t, []siteapi.ComparedFigure{siteapi.ComparedFigureGoalRate, siteapi.ComparedFigureClickRate, siteapi.ComparedFigureRevenuePerRecipient}, figures)
	clicks := comparisonOf(siteapi.ComparedFigureClickRate, got)
	assert.Equal(t, siteapi.ComparisonStatusSignificant, clicks.Status)
	assert.Equal(t, siteapi.NewOptComparisonDirection(siteapi.ComparisonDirectionBetter), clicks.Direction)
	assert.EqualValues(t, 110, clicks.Control.Count)
	assert.EqualValues(t, 12, clicks.Control.Successes)
	assert.EqualValues(t, 60, clicks.Path.Successes)
	assert.InDelta(t, 60.0/110, clicks.Path.Value, 1e-9)
	revenue := comparisonOf(siteapi.ComparedFigureRevenuePerRecipient, got)
	assert.Equal(t, siteapi.ComparisonStatusSignificant, revenue.Status)
	assert.EqualValues(t, 10, revenue.Control.Successes, "credited Orders")
	assert.EqualValues(t, 40, revenue.Path.Successes)
	assert.InDelta(t, 20000.0/110, revenue.Control.Value, 1e-9, "cents per tracked email")
	assert.InDelta(t, 140000.0/110, revenue.Path.Value, 1e-9)
	goal := comparisonOf(siteapi.ComparedFigureGoalRate, got)
	assert.Equal(t, siteapi.ComparisonStatusSignificant, goal.Status)
	assert.Empty(t, got.Absent)
	atThirdOfFivePercent := statistics.Compare(statistics.Proportion(110, 12), statistics.Proportion(110, 60), statistics.Options{Comparisons: 3, Minimum: statistics.Minimum{Samples: 100, Successes: 10}})
	assert.Equal(t, siteapi.NewOptFloat64(atThirdOfFivePercent.Lower), clicks.Lower, "read at 5% over three comparisons")
	assert.Equal(t, siteapi.NewOptFloat64(atThirdOfFivePercent.Upper), clicks.Upper)
}

// Below 100 tracked emails and 10 clicks (or credited Orders) a side the comparison is collecting,
// with its estimate. Untracked emails count in neither figure: once Acme's default turns to
// dont_track the sent emails lose their tracking (ADR 0120), and no email is left to count.
func TestAContentVariantBelowTheMinimumsIsCollectingAndCountsOnlyTrackedEmails(t *testing.T) {
	w := newAcmeSplit(t)
	control, variant := w.shoppers(t, 20)
	control, variant = control[:3], variant[:3]
	w.reach(t, append(slices.Clone(control), variant...))
	w.follow(t, control[:1])
	w.order(t, "20.00", control[:1])
	w.clock.Advance(8 * 24 * time.Hour)
	tracked := w.report(t)

	// test writes: the default turned off is the withdrawal under test: the sent emails leave both figures
	w.env.TurnTrackingDefaultOff(t, fixtures.OwnerJohnEmail, fixtures.AcmeID)
	untracked := w.report(t)

	for _, figure := range []siteapi.ComparedFigure{siteapi.ComparedFigureClickRate, siteapi.ComparedFigureRevenuePerRecipient} {
		got := comparisonOf(figure, tracked)
		assert.Equal(t, siteapi.ComparisonStatusCollecting, got.Status, figure)
		assert.EqualValues(t, 3, got.Control.Count, figure)
		assert.EqualValues(t, 3, got.Path.Count, figure)
		assert.EqualValues(t, 1, got.Control.Successes, figure)
		assert.EqualValues(t, 0, got.Path.Successes, figure)
		assert.Greater(t, got.Control.Value, got.Path.Value, figure)
		gone := comparisonOf(figure, untracked)
		assert.EqualValues(t, 0, gone.Control.Count+gone.Path.Count, "untracked emails count in neither side: "+string(figure))
		assert.EqualValues(t, 0, gone.Control.Successes+gone.Path.Successes, "nor do their clicks and Orders: "+string(figure))
	}
}

// A Split whose paths differ in their send Steps (a holdout beside an email) lists both message
// figures absent with the reason `paths_unlike`, and compares the goal rate alone.
func TestASplitWhosePathsDifferInTheirSendStepsHasNoMessageFigures(t *testing.T) {
	w := newAcmeSplitOf(t, func(email func(id, subject string) string) string {
		return `{"id":"` + controlPath + `","weight":50,"steps":[]},{"id":"` + variantPath + `","weight":50,"steps":[` + email(variantMail, "Still thinking?") + `]}`
	})
	_, variant := w.shoppers(t, 30)
	w.reach(t, variant[:3])
	w.clock.Advance(8 * 24 * time.Hour)

	got := w.report(t)

	assert.Equal(t, []siteapi.AbsentFigure{
		{Figure: siteapi.ComparedFigureClickRate, Reason: siteapi.AbsentFigureReasonPathsUnlike},
		{Figure: siteapi.ComparedFigureRevenuePerRecipient, Reason: siteapi.AbsentFigureReasonPathsUnlike},
	}, got.Absent)
	figures := lo.Map(got.Comparisons, func(c siteapi.PathComparison, _ int) siteapi.ComparedFigure { return c.Figure })
	assert.Equal(t, []siteapi.ComparedFigure{siteapi.ComparedFigureGoalRate}, figures)
}
