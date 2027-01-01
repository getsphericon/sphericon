package tracking_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/sending/privaterelayranges"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// Machine engagement (ADR 0053): an open or click made by software is an Event flagged machine and
// stays out of human engagement. The hit's user-agent and address are read for the verdict and never kept.

const (
	personUA  = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.0 Safari/605.1.15"
	scannerUA = "Mozilla/5.0 (compatible; Googlebot/2.1; +http://www.google.com/bot.html)"

	personAddr      = "192.0.2.10"    // outside every listed range
	relayAddr       = "198.51.100.77" // inside the PrivateRelayRange fixture
	relayAddrV6     = "2001:db8:1::5" // inside the PrivateRelayRangeV6 fixture
	publishedRange  = "203.0.113.0/24"
	publishedAddr   = "203.0.113.9"
	publishedRowCSV = publishedRange + ",US,US-CA,Los Angeles,\n"
)

// hit is a GET from a client with this user-agent and address, behind the proxy that appends the
// connecting address to X-Forwarded-For.
func hit(t *testing.T, env *testhelper.TestEnv, path, userAgent, addr string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil)
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("X-Forwarded-For", addr)
	return env.Serve(req)
}

func clickPathTo(t *testing.T, env *testhelper.TestEnv, messageID int64, dest string) string {
	t.Helper()
	link, err := env.Tracker.ClickURL(env.Tracked(t, messageID), dest)
	require.NoError(t, err)
	return strings.TrimPrefix(link, env.Tracker.Origin())
}

func onlyEngagement(t *testing.T, env *testhelper.TestEnv, name string) *sendingevents.EmailEngagement {
	t.Helper()
	got := testhelper.Queued[*sendingevents.EmailEngagement](t, env, name)
	messageIDs := lo.Map(got, func(e *sendingevents.EmailEngagement, _ int) int64 { return e.OutboundMessageID })
	require.Equal(t, []int64{fixtures.OutboundMessageTrackingSampleID}, messageIDs, name)
	e := got[0]
	return e
}

func TestAScannerOpenIsAMachineEventAndLeavesHumanOpensAtZero(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	resp := hit(t, env, openPath(t, env, fixtures.OutboundMessageTrackingSampleID), scannerUA, personAddr)
	assert.Equal(t, http.StatusOK, resp.Code, "the pixel is served all the same")

	e := onlyEngagement(t, env, systemevent.EmailOpened)
	assert.True(t, e.Machine)
	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	assert.Nil(t, env.Unscoped.OutboundMessage.GetX(ctx, fixtures.OutboundMessageTrackingSampleID).OpenedAt, "a machine open stamps nothing")
	stats := figures(t, env, fixtures.BroadcastSentUntrackedID)
	assert.Zero(t, stats.Opened)
}

func TestAScannerClickRedirectsAndCountsNowhere(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	resp := hit(t, env, clickPathTo(t, env, fixtures.OutboundMessageTrackingSampleID, linkA), scannerUA, personAddr)
	assert.Equal(t, http.StatusFound, resp.Code)
	assert.Equal(t, linkA, resp.Header().Get("Location"))

	e := onlyClick(t, env)
	assert.True(t, e.Machine)
	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	assert.Nil(t, env.Unscoped.OutboundMessage.GetX(ctx, fixtures.OutboundMessageTrackingSampleID).ClickedAt, "a machine click stamps nothing")
	stats := figures(t, env, fixtures.BroadcastSentUntrackedID)
	assert.Zero(t, stats.Clicked)

	perLink := linkClicks(t, env)
	assert.Empty(t, perLink, "a machine click is no row of the link table")
}

func TestAHitFromAPrivateRelayRangeIsMachine(t *testing.T) {
	env := testhelper.Setup(t)

	for _, addr := range []string{relayAddr, relayAddrV6} {
		hit(t, env, openPath(t, env, fixtures.OutboundMessageTrackingSampleID), personUA, addr)
	}

	opened := testhelper.Queued[*sendingevents.EmailEngagement](t, env, systemevent.EmailOpened)
	machine := lo.Map(opened, func(e *sendingevents.EmailEngagement, _ int) bool { return e.Machine })
	require.Equal(t, []bool{true, true}, machine)
	stats := figures(t, env, fixtures.BroadcastSentUntrackedID)
	assert.Zero(t, stats.Opened)
}

func TestAPersonsHitIsUnaffected(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	hit(t, env, openPath(t, env, fixtures.OutboundMessageTrackingSampleID), personUA, personAddr)
	hit(t, env, clickPathTo(t, env, fixtures.OutboundMessageTrackingSampleID, linkA), personUA, personAddr)

	open := onlyEngagement(t, env, systemevent.EmailOpened)
	assert.False(t, open.Machine)
	click := onlyClick(t, env)
	assert.False(t, click.Machine)
	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	msg := env.Unscoped.OutboundMessage.GetX(ctx, fixtures.OutboundMessageTrackingSampleID)
	assert.NotNil(t, msg.OpenedAt)
	assert.NotNil(t, msg.ClickedAt)
	got := figures(t, env, fixtures.BroadcastSentUntrackedID)
	assert.Equal(t, 1, got.Opened)
	assert.Equal(t, 1, got.Clicked)
}

// The mailbox providers' own display proxies load a message's images to show it, so an open through
// one is the person's; a click through the same proxy stays machine (ADR 0053, #1736).
const (
	gmailProxyUA = "Mozilla/5.0 (Windows NT 5.1; rv:11.0) Gecko Firefox/11.0 (via ggpht.com GoogleImageProxy)"
	yahooProxyUA = "YahooMailProxy; https://help.yahoo.com/kb/yahoo-mail-proxy-SLN28749.html"
)

func TestADisplayProxyOpenIsThePersonsAndItsClickIsMachine(t *testing.T) {
	for name, userAgent := range map[string]string{"Gmail": gmailProxyUA, "Yahoo": yahooProxyUA} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			ctx := t.Context()

			hit(t, env, openPath(t, env, fixtures.OutboundMessageTrackingSampleID), userAgent, personAddr)
			hit(t, env, clickPathTo(t, env, fixtures.OutboundMessageTrackingSampleID, linkA), userAgent, personAddr)

			open := onlyEngagement(t, env, systemevent.EmailOpened)
			assert.False(t, open.Machine, "the proxy loaded the images of a message being shown")
			click := onlyClick(t, env)
			assert.True(t, click.Machine, "the proxy also fetches the URLs a message carries")

			env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
			msg := env.Unscoped.OutboundMessage.GetX(ctx, fixtures.OutboundMessageTrackingSampleID)
			assert.NotNil(t, msg.OpenedAt, "an open through a display proxy is the person's")
			assert.Nil(t, msg.ClickedAt, "a click through one is not")
			got := figures(t, env, fixtures.BroadcastSentUntrackedID)
			assert.Equal(t, 1, got.Opened)
			assert.Zero(t, got.Clicked)
		})
	}
}

func TestAutomationReportsCountRepeatedMachineAndHumanOpensSeparately(t *testing.T) {
	env := testhelper.Setup(t)
	const id = fixtures.OutboundMessageAutomationTrackedID
	const automationID = fixtures.AutomationWelcomeSeriesID
	c := env.ExternalScoped(t, apitokens.ScopeAutomationsRead)
	check := func(human, machine int32) {
		t.Helper()
		report := automationReport(t, env, automationID)
		site := automationEmailFigures(t, report)
		assert.Equal(t, siteapi.OpenCount{Value: human, Confidence: siteapi.FigureConfidenceLow}, site.Opens)
		assert.Equal(t, siteapi.OpenCount{Value: machine, Confidence: siteapi.FigureConfidenceLow}, site.MachineOpens)
		external, err := c.AutomationsReport(t.Context(), externalapi.AutomationsReportParams{AutomationID: testhelper.EID[externalapi.EntityID](automationID)})
		require.NoError(t, err)
		email := externalAutomationEmailFigures(t, external)
		assert.Equal(t, externalapi.OpenCount{Value: human, Confidence: externalapi.FigureConfidenceLow}, email.Opens)
		assert.Equal(t, externalapi.OpenCount{Value: machine, Confidence: externalapi.FigureConfidenceLow}, email.MachineOpens)
	}
	path := openPath(t, env, id)
	hit(t, env, path, scannerUA, personAddr)
	hit(t, env, path, personUA, relayAddr)
	check(0, 2)
	hit(t, env, path, personUA, personAddr)
	hit(t, env, path, personUA, personAddr)
	hit(t, env, clickPathTo(t, env, id, linkA), personUA, personAddr)
	hit(t, env, clickPathTo(t, env, id, linkB), scannerUA, personAddr)
	check(2, 2)
	report := automationReport(t, env, automationID)
	email := automationEmailFigures(t, report)
	assert.EqualValues(t, 1, email.Clicks)
	linkURLs := lo.Map(report.Links, func(l siteapi.LinkClicks, _ int) string { return l.URL })
	assert.Equal(t, []string{linkA}, linkURLs)
}

func TestAMachineOpenOrClickIsNoMatchOfASegmentCondition(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	alice := testhelper.JSONOf(t, &siteapi.AttributeLeafInput{
		Kind: siteapi.AttributeLeafInputKindAttribute, Attribute: siteapi.ContactAttributeEmail,
		Test: siteapi.AttributeTestInput{OneOf: siteapi.NewTextTestInputAttributeTestInputSum(siteapi.TextTestInput{
			Kind: siteapi.TextTestInputKindText, Operator: siteapi.TextOperatorEq, Value: fixtures.ContactAliceEmail,
		})},
	})
	matching := func(action string, channels []siteapi.ChannelStateChannel, times int32) int32 {
		t.Helper()
		event := testhelper.JSONOf(t, &siteapi.EventLeafInput{
			Kind: siteapi.EventLeafInputKindEvent,
			Selection: siteapi.EventCountSelectionInput{OneOf: siteapi.NewCountSystemEventSelectionInputEventCountSelectionInputSum(siteapi.CountSystemEventSelectionInput{
				Kind: siteapi.CountSystemEventSelectionInputKindSystem, Action: siteapi.CountSystemEventAction(action), Channels: channels,
			})},
			Operator: siteapi.EventCountOperatorAtLeast, Times: times,
		})
		def := testhelper.GroupOf(t, conditiontree.And, alice, event)
		// test writes: the Segment preview is a read over POST that stores nothing; its count of matches is what the test asserts
		out, err := c.SiteSegmentsPreview(t.Context(), &siteapi.SitePreviewSegmentInput{
			Condition: siteapi.NewOptSegmentConditionInput(testhelper.ConditionInput[siteapi.SegmentConditionInput](t, def)),
		}, siteapi.SiteSegmentsPreviewParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
		require.NoError(t, err)
		res := out
		return res.Count
	}

	email := []siteapi.ChannelStateChannel{siteapi.ChannelStateChannelEmail}
	others := []siteapi.ChannelStateChannel{siteapi.ChannelStateChannelSMS, siteapi.ChannelStateChannelTelegram}
	every := append([]siteapi.ChannelStateChannel{siteapi.ChannelStateChannelEmail}, others...)
	hit(t, env, openPath(t, env, fixtures.OutboundMessageTrackingSampleID), scannerUA, personAddr)
	hit(t, env, clickPathTo(t, env, fixtures.OutboundMessageTrackingSampleID, linkA), scannerUA, personAddr)
	assert.Zero(t, matching(systemevent.EmailOpened, email, 1), "a machine open is no open")
	assert.Zero(t, matching(systemevent.MessageClicked, email, 1), "a machine click is no click")

	hit(t, env, openPath(t, env, fixtures.OutboundMessageTrackingSampleID), personUA, personAddr)
	hit(t, env, clickPathTo(t, env, fixtures.OutboundMessageTrackingSampleID, linkB), personUA, personAddr)
	assert.EqualValues(t, 1, matching(systemevent.EmailOpened, email, 1))
	assert.EqualValues(t, 1, matching(systemevent.MessageClicked, email, 1))
	assert.EqualValues(t, 1, matching(systemevent.MessageClicked, every, 1))
	assert.Zero(t, matching(systemevent.MessageClicked, others, 1))

	assert.Zero(t, matching(systemevent.MessageClicked, every, 2), "only one human click so far")
	hit(t, env, clickPathTo(t, env, fixtures.OutboundMessageTrackingSampleID, linkB), personUA, personAddr)
	assert.EqualValues(t, 1, matching(systemevent.MessageClicked, every, 2), "repeat human clicks are independent")
}

func TestTheEventListLeavesOutMachineEventsUnlessAskedFor(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	list := func(includeMachine bool) *siteapi.SiteEventsListOK {
		t.Helper()
		out, err := c.SiteEventsList(t.Context(), siteapi.SiteEventsListParams{
			WorkspaceID:    testhelper.EID[siteapi.EntityID](fixtures.AcmeID),
			Action:         siteapi.NewOptString(systemevent.EmailOpened),
			ContactID:      siteapi.NewOptEntityID(testhelper.EID[siteapi.EntityID](fixtures.ContactAliceID)),
			IncludeMachine: siteapi.NewOptBool(includeMachine),
		})
		require.NoError(t, err)
		res := out
		return res
	}

	hit(t, env, openPath(t, env, fixtures.OutboundMessageTrackingSampleID), scannerUA, personAddr)
	hit(t, env, openPath(t, env, fixtures.OutboundMessageTrackingSampleID), personUA, personAddr)

	assert.EqualValues(t, 1, list(false).TotalItems, "the page and its total leave the machine open out")
	assert.EqualValues(t, 2, list(true).TotalItems)
}

func TestNeitherTheAddressNorTheUserAgentIsStored(t *testing.T) {
	env := testhelper.Setup(t)

	hit(t, env, openPath(t, env, fixtures.OutboundMessageTrackingSampleID), scannerUA, relayAddr)

	for _, e := range env.QueuedEnvelopes(t, systemevent.EmailOpened) {
		assert.NotContains(t, string(e.Data), relayAddr)
		assert.NotContains(t, string(e.Data), "Googlebot")
	}
	rows := env.Unscoped.Event.Query().AllX(t.Context())
	for _, row := range rows {
		props, err := json.Marshal(row.Properties)
		require.NoError(t, err)
		assert.NotContains(t, string(props), relayAddr)
		assert.NotContains(t, string(props), "Googlebot")
	}
}

func TestRefreshReplacesTheRangesAndAFailedRefreshKeepsThem(t *testing.T) {
	env := testhelper.Setup(t)
	path := openPath(t, env, fixtures.OutboundMessageTrackingSampleID)
	// Each hit adds one open, whose Machine flag is the one expected of it; the opens before it
	// keep theirs.
	var want []bool
	machineHit := func(addr string, machine bool, msg string) {
		t.Helper()
		hit(t, env, path, personUA, addr)
		want = append(want, machine)
		opened := testhelper.Queued[*sendingevents.EmailEngagement](t, env, systemevent.EmailOpened)
		flags := lo.Map(opened, func(e *sendingevents.EmailEngagement, _ int) bool { return e.Machine })
		require.Equal(t, want, flags, msg)
	}
	machineHit(relayAddr, true, "the fixture range is listed")
	machineHit(publishedAddr, false, "the published range is not listed yet")

	env.PrivateRelay.Fail(errors.New("apple is down"))
	// test writes: the refresh of the ranges is the operation under test: a failed fetch keeps the old ones
	require.ErrorContains(t, testhelper.Module[*privaterelayranges.Detector](env).Refresh(t.Context()), "apple is down")
	machineHit(relayAddr, true, "a failed fetch keeps the old ranges")

	env.PrivateRelay.Publish("not a range\n\n")
	// test writes: the refresh of the ranges is the operation under test: a failed fetch keeps the old ones
	require.ErrorContains(t, testhelper.Module[*privaterelayranges.Detector](env).Refresh(t.Context()), "holds no range")
	machineHit(relayAddr, true, "a list with no range keeps the old ranges")

	env.PrivateRelay.Publish(publishedRowCSV)
	// test writes: the successful refresh replaces the ranges whole
	require.NoError(t, testhelper.Module[*privaterelayranges.Detector](env).Refresh(t.Context()))
	machineHit(publishedAddr, true, "the published range is listed")
	machineHit(relayAddr, false, "the list is replaced as a whole")
}

func onlyClick(t *testing.T, env *testhelper.TestEnv) *sendingevents.MessageClick {
	t.Helper()
	got := testhelper.Queued[*sendingevents.MessageClick](t, env, systemevent.MessageClicked)
	require.Equal(t, []int64{fixtures.OutboundMessageTrackingSampleID}, lo.Map(got, func(e *sendingevents.MessageClick, _ int) int64 {
		return e.OutboundMessageID
	}))
	return got[0]
}
