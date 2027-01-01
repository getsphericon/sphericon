package tracking_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/linkclick"
	"github.com/getsphericon/sphericon/internal/usecase/segmentpreview"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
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
	for name, addr := range map[string]string{"IPv4": relayAddr, "IPv6": relayAddrV6} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			pixel := openPath(t, env, fixtures.OutboundMessageTrackingSampleID)

			hit(t, env, pixel, personUA, addr)

			e := onlyEngagement(t, env, systemevent.EmailOpened)
			assert.True(t, e.Machine)
			stats := figures(t, env, fixtures.BroadcastSentUntrackedID)
			assert.Zero(t, stats.Opened)
		})
	}
}

func TestAPersonsOpenIsCounted(t *testing.T) {
	env := testhelper.Setup(t)
	pixel := openPath(t, env, fixtures.OutboundMessageTrackingSampleID)

	hit(t, env, pixel, personUA, personAddr)

	open := onlyEngagement(t, env, systemevent.EmailOpened)
	assert.False(t, open.Machine)
	got := figures(t, env, fixtures.BroadcastSentUntrackedID)
	assert.Equal(t, 1, got.Opened)
	msg := env.Unscoped.OutboundMessage.GetX(t.Context(), fixtures.OutboundMessageTrackingSampleID)
	assert.NotNil(t, msg.OpenedAt)
}

func TestAPersonsClickIsCounted(t *testing.T) {
	env := testhelper.Setup(t)
	link := clickPathTo(t, env, fixtures.OutboundMessageTrackingSampleID, linkA)

	hit(t, env, link, personUA, personAddr)

	click := onlyClick(t, env)
	assert.False(t, click.Machine)
	got := figures(t, env, fixtures.BroadcastSentUntrackedID)
	assert.Equal(t, 1, got.Clicked)
	msg := env.Unscoped.OutboundMessage.GetX(t.Context(), fixtures.OutboundMessageTrackingSampleID)
	assert.NotNil(t, msg.ClickedAt)
}

// The mailbox providers' own display proxies load a message's images to show it, so an open through
// one is the person's; a click through the same proxy stays machine (ADR 0053, #1736).
const (
	gmailProxyUA = "Mozilla/5.0 (Windows NT 5.1; rv:11.0) Gecko Firefox/11.0 (via ggpht.com GoogleImageProxy)"
	yahooProxyUA = "YahooMailProxy; https://help.yahoo.com/kb/yahoo-mail-proxy-SLN28749.html"
)

func TestADisplayProxyOpenIsThePersons(t *testing.T) {
	for name, userAgent := range map[string]string{"Gmail": gmailProxyUA, "Yahoo": yahooProxyUA} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			pixel := openPath(t, env, fixtures.OutboundMessageTrackingSampleID)

			hit(t, env, pixel, userAgent, personAddr)

			open := onlyEngagement(t, env, systemevent.EmailOpened)
			assert.False(t, open.Machine, "the proxy loaded the images of a message being shown")
			got := figures(t, env, fixtures.BroadcastSentUntrackedID)
			assert.Equal(t, 1, got.Opened)
		})
	}
}

func TestADisplayProxyClickIsMachine(t *testing.T) {
	for name, userAgent := range map[string]string{"Gmail": gmailProxyUA, "Yahoo": yahooProxyUA} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			link := clickPathTo(t, env, fixtures.OutboundMessageTrackingSampleID, linkA)

			hit(t, env, link, userAgent, personAddr)

			click := onlyClick(t, env)
			assert.True(t, click.Machine, "the proxy also fetches the URLs a message carries")
			got := figures(t, env, fixtures.BroadcastSentUntrackedID)
			assert.Zero(t, got.Clicked)
		})
	}
}

// The Automation's report counts machine and human opens apart, each Event of its own, and lists
// no link a machine alone clicked. Two machine opens, a person's, and a click of each kind are rows.
func TestAutomationReportsCountRepeatedMachineAndHumanOpensSeparately(t *testing.T) {
	env := testhelper.Setup(t)
	pixel := openPath(t, env, fixtures.OutboundMessageEngagedSeparateID)

	hit(t, env, pixel, personUA, personAddr)

	report := automationReport(t, env, fixtures.EngagedID, fixtures.AutomationEngagedSeparateID)
	email := automationEmailFigures(t, report)
	linkURLs := lo.Map(report.Links, func(l linkclick.Clicks, _ int) string { return l.URL })
	assert.Equal(t, 2, email.Opens)
	assert.Equal(t, 2, email.MachineOpens)
	assert.Equal(t, 1, email.Clicks)
	assert.Equal(t, []string{linkA}, linkURLs)
}

// matching is how many Contacts of the Workspace a Segment of the address and an event condition holds.
func matching(t *testing.T, env *testhelper.TestEnv, workspaceID int64, address, action string, on []siteapi.ChannelStateChannel, times int32) int {
	t.Helper()
	alice := testhelper.JSONOf(t, &siteapi.AttributeLeafInput{
		Kind: siteapi.AttributeLeafInputKindAttribute, Attribute: siteapi.ContactAttributeEmail,
		Test: siteapi.AttributeTestInput{OneOf: siteapi.NewTextTestInputAttributeTestInputSum(siteapi.TextTestInput{
			Kind: siteapi.TextTestInputKindText, Operator: siteapi.TextOperatorEq, Value: address,
		})},
	})
	leaf := testhelper.JSONOf(t, &siteapi.EventLeafInput{
		Kind: siteapi.EventLeafInputKindEvent,
		Selection: siteapi.EventCountSelectionInput{OneOf: siteapi.NewCountSystemEventSelectionInputEventCountSelectionInputSum(siteapi.CountSystemEventSelectionInput{
			Kind: siteapi.CountSystemEventSelectionInputKindSystem, Action: siteapi.CountSystemEventAction(action), Channels: on,
		})},
		Operator: siteapi.EventCountOperatorAtLeast, Times: times,
	})
	var condition conditiontree.Segment
	group := []byte(testhelper.GroupOf(t, conditiontree.And, alice, leaf))
	require.NoError(t, json.Unmarshal(group, &condition))
	counts, err := testhelper.Module[*segmentpreview.UseCase](env).Run(t.Context(), scoped.New(env.DB, workspaceID), segmentpreview.Input{Condition: &condition})
	require.NoError(t, err)
	return counts.Count
}

var (
	emailOnly     = []siteapi.ChannelStateChannel{siteapi.ChannelStateChannelEmail}
	otherChannels = []siteapi.ChannelStateChannel{siteapi.ChannelStateChannelSMS, siteapi.ChannelStateChannelTelegram}
	everyChannel  = append([]siteapi.ChannelStateChannel{siteapi.ChannelStateChannelEmail}, otherChannels...)
)

func TestAMachineOpenIsNoMatchOfASegmentCondition(t *testing.T) {
	env := testhelper.Setup(t)
	pixel := openPath(t, env, fixtures.OutboundMessageTrackingSampleID)

	hit(t, env, pixel, scannerUA, personAddr)

	opened := matching(t, env, fixtures.AcmeID, fixtures.ContactAliceEmail, systemevent.EmailOpened, emailOnly, 1)
	assert.Zero(t, opened)
}

func TestAMachineClickIsNoMatchOfASegmentCondition(t *testing.T) {
	env := testhelper.Setup(t)
	link := clickPathTo(t, env, fixtures.OutboundMessageTrackingSampleID, linkA)

	hit(t, env, link, scannerUA, personAddr)

	clicked := matching(t, env, fixtures.AcmeID, fixtures.ContactAliceEmail, systemevent.MessageClicked, emailOnly, 1)
	assert.Zero(t, clicked)
}

func TestAPersonsOpenMatchesASegmentCondition(t *testing.T) {
	env := testhelper.Setup(t)
	pixel := openPath(t, env, fixtures.OutboundMessageTrackingSampleID)

	hit(t, env, pixel, personUA, personAddr)

	opened := matching(t, env, fixtures.AcmeID, fixtures.ContactAliceEmail, systemevent.EmailOpened, emailOnly, 1)
	assert.Equal(t, 1, opened)
}

func TestAPersonsClickMatchesASegmentConditionOfItsChannel(t *testing.T) {
	env := testhelper.Setup(t)
	link := clickPathTo(t, env, fixtures.OutboundMessageTrackingSampleID, linkB)

	hit(t, env, link, personUA, personAddr)

	onEmail := matching(t, env, fixtures.AcmeID, fixtures.ContactAliceEmail, systemevent.MessageClicked, emailOnly, 1)
	onEvery := matching(t, env, fixtures.AcmeID, fixtures.ContactAliceEmail, systemevent.MessageClicked, everyChannel, 1)
	onOthers := matching(t, env, fixtures.AcmeID, fixtures.ContactAliceEmail, systemevent.MessageClicked, otherChannels, 1)
	twice := matching(t, env, fixtures.AcmeID, fixtures.ContactAliceEmail, systemevent.MessageClicked, everyChannel, 2)
	assert.Equal(t, 1, onEmail)
	assert.Equal(t, 1, onEvery)
	assert.Zero(t, onOthers)
	assert.Zero(t, twice, "one human click so far")
}

// A person's click counts beside the one already recorded of them.
func TestRepeatedHumanClicksAreCountedApartByASegmentCondition(t *testing.T) {
	env := testhelper.Setup(t)
	link := clickPathTo(t, env, fixtures.OutboundMessageScannedClickerID, linkB)

	hit(t, env, link, personUA, personAddr)

	twice := matching(t, env, fixtures.ScannedID, fixtures.ContactScannedClickerEmail, systemevent.MessageClicked, everyChannel, 2)
	assert.Equal(t, 1, twice)
}

// Relayworks has a person's and a machine's email.opened (fixtures).
func TestTheEventListLeavesOutMachineEventsUnlessAskedFor(t *testing.T) {
	for name, tc := range map[string]struct {
		includeMachine bool
		want           []int64
		total          int32
	}{
		"by default":          {false, []int64{fixtures.EventRelayworksHumanOpenID}, 1},
		"with machine events": {true, []int64{fixtures.EventRelayworksHumanOpenID, fixtures.EventRelayworksMachineOpenID}, 2},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			owner := env.SiteActor(t, fixtures.RelayworksOwnerEmail)

			page, err := owner.SiteEventsList(t.Context(), siteapi.SiteEventsListParams{
				WorkspaceID:    testhelper.EID[siteapi.EntityID](fixtures.RelayworksID),
				Action:         siteapi.NewOptString(systemevent.EmailOpened),
				IncludeMachine: siteapi.NewOptBool(tc.includeMachine),
			})

			require.NoError(t, err)
			ids := lo.Map(page.Items, func(e siteapi.SiteEventResource, _ int) siteapi.EntityID { return e.ID })
			want := lo.Map(tc.want, func(id int64, _ int) siteapi.EntityID { return testhelper.EID[siteapi.EntityID](id) })
			assert.ElementsMatch(t, want, ids)
			assert.Equal(t, tc.total, page.TotalItems)
		})
	}
}

func TestNeitherTheAddressNorTheUserAgentIsStored(t *testing.T) {
	env := testhelper.Setup(t)

	hit(t, env, openPath(t, env, fixtures.OutboundMessageTrackingSampleID), scannerUA, relayAddr)

	opens := env.QueuedEnvelopes(t, systemevent.EmailOpened)
	require.NotEmpty(t, opens)
	for _, e := range opens {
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
	for name, tc := range map[string]struct {
		publish func(*testing.T, *testhelper.TestEnv)
		addr    string
		machine bool
	}{
		"the published range is not listed yet":   {unchanged, publishedAddr, false},
		"a failed fetch keeps the old ranges":     {failedFetch, relayAddr, true},
		"a list with no range keeps the old ones": {listWithoutRange, relayAddr, true},
		"the published range is listed":           {publishRanges, publishedAddr, true},
		"the list is replaced as a whole":         {publishRanges, relayAddr, false},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			pixel := openPath(t, env, fixtures.OutboundMessageTrackingSampleID)
			// The detector holds the ranges of the fixtures before the refresh, as a running Instance does.
			testhelper.Module[*privaterelayranges.Detector](env).IsMachine(t.Context(), privaterelayranges.IsMachineInput{
				Kind: privaterelayranges.AnOpen, UserAgent: personUA, ClientAddr: tc.addr,
			})
			tc.publish(t, env)

			hit(t, env, pixel, personUA, tc.addr)

			e := onlyEngagement(t, env, systemevent.EmailOpened)
			assert.Equal(t, tc.machine, e.Machine)
		})
	}
}

// unchanged leaves the ranges of the fixtures.
func unchanged(*testing.T, *testhelper.TestEnv) {}

func failedFetch(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	env.PrivateRelay.Fail(errors.New("apple is down"))
	// test writes: the refresh of the ranges is the operation under test: a failed fetch keeps the old ones
	require.ErrorContains(t, testhelper.Module[*privaterelayranges.Detector](env).Refresh(t.Context()), "apple is down")
}

func listWithoutRange(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	env.PrivateRelay.Publish("not a range\n\n")
	// test writes: the refresh of the ranges is the operation under test: a list with no range keeps the old ones
	require.ErrorContains(t, testhelper.Module[*privaterelayranges.Detector](env).Refresh(t.Context()), "holds no range")
}

// publishRanges publishes a list of one other range.
func publishRanges(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	env.PrivateRelay.Publish(publishedRowCSV)
	// test writes: the successful refresh replaces the ranges whole
	require.NoError(t, testhelper.Module[*privaterelayranges.Detector](env).Refresh(t.Context()))
}

func onlyClick(t *testing.T, env *testhelper.TestEnv) *sendingevents.MessageClick {
	t.Helper()
	got := testhelper.Queued[*sendingevents.MessageClick](t, env, systemevent.MessageClicked)
	require.Equal(t, []int64{fixtures.OutboundMessageTrackingSampleID}, lo.Map(got, func(e *sendingevents.MessageClick, _ int) int64 {
		return e.OutboundMessageID
	}))
	return got[0]
}
