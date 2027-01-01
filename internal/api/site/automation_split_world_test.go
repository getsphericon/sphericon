package site_test

import (
	"crypto/rand"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/samber/lo"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
)

// The Automation under the Split report tests (ADR 0192) is Acme's: a cart left enrolls a shopper,
// who is sent down a path of a Split by the hash of their Contact and the Split (automationstep.Draw).
// A test lets the Owner author it as a Workspace does, has the shop report shoppers and Events, moves
// the module clock, and reads the report on /ui. The path of a shopper is the hash's: a test picks
// the shoppers whose draw is the path it wants and sets no path.

const (
	variantSplit = "7a1c3e5f-2b4d-4f60-8a1b-0000000000a1"
	controlPath  = "7a1c3e5f-2b4d-4f60-8a1b-0000000000b1"
	variantPath  = "7a1c3e5f-2b4d-4f60-8a1b-0000000000b2"
	thirdPath    = "7a1c3e5f-2b4d-4f60-8a1b-0000000000b3"
	controlMail  = "7a1c3e5f-2b4d-4f60-8a1b-0000000000c1"
	variantMail  = "7a1c3e5f-2b4d-4f60-8a1b-0000000000c2"
	cartLink     = "https://acme.example.com/cart"
	// boughtAction is the Event that is the goal of the Automations of these tests unless they say
	// another: a plain action, so it carries no Order.
	boughtAction = "bought"
	oneDay       = 24 * time.Hour

	// personBrowser is a person's browser following a link, never software reading it (ADR 0053).
	personBrowser = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.0 Safari/605.1.15"
)

// pathSpec is a path of the Split under test: its id and weight, and the id of the email it sends
// ("" for a path that sends nothing).
type pathSpec struct {
	id     string
	weight int32
	mail   string
}

// splitSpec is the Automation under test: the paths of its Split and its goal Event ("" for none).
type splitSpec struct {
	paths []pathSpec
	goal  string
	// wait makes each path hold a long Wait, so an Enrollment stands on it after leaving the Split.
	wait bool
}

// twoEmails is a 50/50 Split of two emails with a purchase for its goal.
var twoEmails = splitSpec{
	paths: []pathSpec{{controlPath, 50, controlMail}, {variantPath, 50, variantMail}},
	goal:  "Order Completed",
}

// acmeSplit is Acme's Automation under test.
type acmeSplit struct {
	env   *testhelper.TestEnv
	clock *testhelper.Clock
	owner *siteapi.Client
	id    siteapi.EntityID
	spec  splitSpec
	next  int
}

func newAcmeSplit(t *testing.T) *acmeSplit {
	t.Helper()
	return newAcmeSplitOf(t, twoEmails)
}

// newAcmeSplitOf is newAcmeSplit for the Split spec describes.
func newAcmeSplitOf(t *testing.T, spec splitSpec) *acmeSplit {
	t.Helper()
	clock := testhelper.NewClock(time.Now())
	// Committed: the Steps send through the run fence, which holds a connection beside the send's own.
	// The report clock advances past the SaaS requirement's grace period in these scenarios.
	env := testhelper.Setup(t, testhelper.WithMode(config.ModeSelfHosted), testhelper.WithClock(clock.Now), testhelper.Committed())
	clock.Set(env.FixturesNow())
	w := &acmeSplit{env: env, clock: clock, owner: env.SiteActor(t, fixtures.OwnerJohnEmail), spec: spec}
	ws := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	splitPaths := lo.Map(spec.paths, func(p pathSpec, _ int) siteapi.SplitPathInput { return p.input(t, spec.wait) })
	in := &siteapi.CreateAutomationInput{
		PublicName: siteapi.NewOptName("Experiment updates"),
		Name:       "Cart split",
		Trigger:    testhelper.SiteTrigger("cart_left"),
		Steps: testhelper.SitePathEdit(siteapi.SplitStepInput{
			ID: siteapi.NewOptStepID(siteapi.StepID(uuid.MustParse(variantSplit))), Paths: splitPaths,
		}),
	}
	if spec.goal != "" {
		in.GoalEvent = siteapi.NewOptNilEventMatcherInput(testhelper.SiteMatcher(spec.goal))
	}
	// test writes: the Owner authoring and publishing the Split and its goal is the Automation whose report every test here reads
	created, err := w.owner.SiteAutomationsCreate(t.Context(), in, siteapi.SiteAutomationsCreateParams{WorkspaceID: ws})
	require.NoError(t, err)
	w.id = created.ID
	w.publish(t)
	return w
}

func (p pathSpec) input(t *testing.T, wait bool) siteapi.SplitPathInput {
	t.Helper()
	steps := []siteapi.SplitPathStepInput{}
	if wait {
		steps = []siteapi.SplitPathStepInput{{OneOf: siteapi.NewWaitStepInputSplitPathStepInputSum(siteapi.WaitStepInput{Seconds: 2592000})}}
	}
	if p.mail != "" {
		steps = []siteapi.SplitPathStepInput{{OneOf: siteapi.NewEmailStepInputSplitPathStepInputSum(siteapi.EmailStepInput{
			ID: siteapi.NewOptStepID(siteapi.StepID(uuid.MustParse(p.mail))), Subject: "Your cart waits",
			Doc: testhelper.SiteBlocks(t, withFooter(testhelper.ParagraphBlocks("Your cart waits"))),
		})}}
	}
	return siteapi.SplitPathInput{ID: siteapi.NewOptStepID(siteapi.StepID(uuid.MustParse(p.id))), Weight: p.weight, Steps: steps}
}

// publish publishes the Owner's draft of the Automation as a new live version.
func (w *acmeSplit) publish(t *testing.T) {
	t.Helper()
	// test writes: see newAcmeSplitOf
	_, err := w.owner.SiteAutomationsPublish(t.Context(), &siteapi.RevisionInput{Revision: siteapi.Revision(w.env.AutomationRevision(t.Context(), t, testhelper.Key(w.id)))},
		siteapi.SiteAutomationsPublishParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), AutomationID: w.id})
	require.NoError(t, err)
}

// split is the Split as the hash reads it: the paths' ids and weights.
func (w *acmeSplit) split() automationstep.Split {
	return automationstep.Split{Paths: lo.Map(w.spec.paths, func(p pathSpec, _ int) automationstep.SplitPath {
		return automationstep.SplitPath{ID: automationstep.MustParseID(p.id), Weight: int(p.weight)}
	})}
}

// shoppersByPath reaches n new shoppers of Acme through /api, as its shop does, and returns the
// addresses of those whose draw at the Split puts them on each path, in the paths' order, the first
// enrollment's round being 1.
func (w *acmeSplit) shoppersByPath(t *testing.T, n int) [][]string {
	t.Helper()
	in := &externalapi.UpsertContactsInput{}
	for range n {
		w.next++
		email := fmt.Sprintf("split-%d@example.com", w.next)
		in.Contacts = append(in.Contacts, externalapi.UpsertContactInput{
			SubjectID: externalapi.NewOptNilString("shopper-" + email), Email: externalapi.NewOptNilEmailAddress(externalapi.EmailAddress(email)),
			EmailVerified: externalapi.NewOptBool(true),
		})
	}
	return w.drawn(t, in, func(c externalapi.UpsertContactInput) string { return string(c.Email.Value) })
}

// phoneOnly reaches n new shoppers of Acme who left only a phone number, so no email of the Split
// can reach them, and returns their numbers by the path their draw puts them on.
func (w *acmeSplit) phoneOnly(t *testing.T, n int) [][]string {
	t.Helper()
	in := &externalapi.UpsertContactsInput{}
	for range n {
		w.next++
		phone := fmt.Sprintf("+1415555%04d", w.next)
		in.Contacts = append(in.Contacts, externalapi.UpsertContactInput{
			SubjectID: externalapi.NewOptNilString("shopper-" + phone), Phone: externalapi.NewOptNilString(phone),
		})
	}
	return w.drawn(t, in, func(c externalapi.UpsertContactInput) string { return c.Phone.Value })
}

// drawn upserts the Contacts of in as Acme's shop and groups what name gives of each by the path
// its draw lands on.
func (w *acmeSplit) drawn(t *testing.T, in *externalapi.UpsertContactsInput, name func(externalapi.UpsertContactInput) string) [][]string {
	t.Helper()
	shop := w.env.ExternalWithToken(t, w.env.ScopedBearerFor(t, fixtures.AcmeID, apitokens.ScopeContactsWrite))
	// test writes: a shopper the shop reports is how a Contact comes to be; the draw of each decides the path
	got, err := shop.ContactsBatchUpsert(t.Context(), in, externalapi.ContactsBatchUpsertParams{})
	require.NoError(t, err)
	split, step := w.split(), automationstep.MustParseID(variantSplit)
	byPath := make([][]string, len(w.spec.paths))
	for i := range got.Results {
		path := split.At(automationstep.Draw(testhelper.Key(got.Results[i].ContactID.Value), step, 1))
		at := lo.IndexOf(lo.Map(split.Paths, func(p automationstep.SplitPath, _ int) automationstep.ID { return p.ID }), path)
		byPath[at] = append(byPath[at], name(in.Contacts[i]))
	}
	return byPath
}

// reach has the shoppers leave a cart: each is enrolled by the Event, and the Split sends them down
// their path at once.
func (w *acmeSplit) reach(t *testing.T, emails []string) {
	t.Helper()
	// test writes: the shop's Event is what enrolls a shopper, and the clock the module reads moves them through the Split
	w.env.ShopEmailEvents(t, fixtures.AcmeID, emails, "cart_left")
}

// reachByPhone is reach for shoppers known by their phone number.
func (w *acmeSplit) reachByPhone(t *testing.T, phones []string) {
	t.Helper()
	for _, phone := range phones {
		// test writes: see reach
		w.env.ShopEvent(t, fixtures.AcmeID, phone, "cart_left")
	}
}

// achieve has the shoppers record the goal Event of the Automation, which is not an Order.
func (w *acmeSplit) achieve(t *testing.T, emails []string) {
	t.Helper()
	// test writes: the goal Event arrives on its own, whatever became of the Enrollment
	w.env.ShopEmailEvents(t, fixtures.AcmeID, emails, w.spec.goal)
}

// record has the shoppers' shop report the Event.
func (w *acmeSplit) record(t *testing.T, action string, emails []string) {
	t.Helper()
	// test writes: the Event arrives on its own, whatever became of the Enrollment
	w.env.ShopEmailEvents(t, fixtures.AcmeID, emails, action)
}

// achieveFromHistory has the shop load the goal Event of the shoppers as history, dated at, which
// reaches no Automation.
func (w *acmeSplit) achieveFromHistory(t *testing.T, emails []string, at time.Time) {
	t.Helper()
	w.recordFromHistory(t, w.spec.goal, emails, at)
}

// recordFromHistory is achieveFromHistory for any Event.
func (w *acmeSplit) recordFromHistory(t *testing.T, action string, emails []string, at time.Time) {
	t.Helper()
	in := &externalapi.RecordEventsInput{Backfill: externalapi.NewOptBool(true)}
	for _, email := range emails {
		in.Events = append(in.Events, externalapi.EventInput{
			SubjectID: externalapi.NewOptNilString("shopper-" + email), Email: externalapi.NewOptNilEmailAddress(externalapi.EmailAddress(email)), Action: action,
			OccurredAt: externalapi.NewOptNilTimestamp(externalapi.Timestamp(at)), ClientEventID: externalapi.NewOptNilClientEventID(externalapi.ClientEventID(rand.Text())),
		})
	}
	shop := w.env.ExternalWithToken(t, w.env.ScopedBearerFor(t, fixtures.AcmeID, apitokens.ScopeEventsWrite))
	// test writes: loaded history is the Event whose conversion is under test
	require.NoError(t, testhelper.RecordEvents(t.Context(), shop, in))
}

// follow has the shoppers follow, in a person's browser, a link of the email they were sent.
func (w *acmeSplit) follow(t *testing.T, emails []string) {
	t.Helper()
	for _, email := range emails {
		sent := w.env.Unscoped.OutboundMessage.Query().Where(outboundmessage.Destination(email), outboundmessage.AutomationID(testhelper.Key(w.id))).OnlyX(t.Context())
		link, err := w.env.Tracker.ClickURL(w.env.Tracked(t, sent.ID), cartLink)
		require.NoError(t, err)
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, strings.TrimPrefix(link, w.env.Tracker.Origin()), nil)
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
	w.orderNamed(t, "S", total, emails)
}

// orderNamed is order with the ids made from the name too, for a shopper's further Order.
func (w *acmeSplit) orderNamed(t *testing.T, name, total string, emails []string) {
	t.Helper()
	for _, email := range emails {
		// test writes: the Order the shop reports is what earns a click its credit and a shopper their goal
		w.env.ShopEmailOrder(t, fixtures.AcmeID, email, "Order Completed", shopOrder(name+"-"+email, total, "USD"))
	}
}

// reportOf reads the Automation's report on /ui, the live version's Split when version is nil.
func (w *acmeSplit) reportOf(t *testing.T, version *int32) siteapi.AutomationReport {
	t.Helper()
	params := siteapi.SiteAutomationReportsGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), AutomationID: w.id}
	if version != nil {
		params.Version = siteapi.NewOptInt32(*version)
	}
	got, err := w.owner.SiteAutomationReportsGet(t.Context(), params)
	require.NoError(t, err)
	return *got
}

// report is the first Split of the live version's report.
func (w *acmeSplit) report(t *testing.T) siteapi.AutomationSplitFigures {
	t.Helper()
	got := w.reportOf(t, nil)
	require.NotEmpty(t, got.Splits)
	return got.Splits[0]
}

func comparisonOf(figure siteapi.ComparedFigure, split siteapi.AutomationSplitFigures) siteapi.PathComparison {
	return lo.FindOrElse(split.Comparisons, siteapi.PathComparison{}, func(c siteapi.PathComparison) bool { return c.Figure == figure })
}

// comparisonFor is the comparison of the path with the id against the control.
func comparisonFor(id string, split siteapi.AutomationSplitFigures) siteapi.PathComparison {
	return lo.FindOrElse(split.Comparisons, siteapi.PathComparison{}, func(c siteapi.PathComparison) bool {
		return c.Path.PathID == siteapi.StepID(automationstep.MustParseID(id))
	})
}

// pathOf is the figures of the path with the id in the Split.
func pathOf(id string, split siteapi.AutomationSplitFigures) siteapi.AutomationSplitPathFigures {
	return lo.FindOrElse(split.Paths, siteapi.AutomationSplitPathFigures{}, func(p siteapi.AutomationSplitPathFigures) bool {
		return p.PathID == siteapi.StepID(automationstep.MustParseID(id))
	})
}
