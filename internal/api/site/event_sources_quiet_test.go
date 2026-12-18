package site_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A Quiet Event source input is a Needs attention item (GLOSSARY). These tests move the clock
// around deliveries to /sources and read the resulting history and report on /site.

// hushedKey is the Key of Hushed's Segment Event source (fixtures/event_sources.yml).
const hushedKey = "omes_hushedsegmnt_hushed-segment-secret-000000000000000000"

const (
	trackCall    = `{"type":"track","event":"Course Started","userId":"quiet-1","messageId":%q}`
	identifyCall = `{"type":"identify","userId":"quiet-1","messageId":%q,"traits":{"plan":"pro"}}`
	// An Event of a year ago is taken as a Backfill.
	backfillCall = `{"type":"track","event":"Course Started","userId":"quiet-1","messageId":%q,"timestamp":"2025-06-01T10:00:00Z"}`
	// A track with no event name is refused, and a group call is ignored.
	refusedCall = `{"type":"track","userId":"quiet-1","messageId":%q}`
	ignoredCall = `{"type":"group","userId":"quiet-1","groupId":"g-1","messageId":%q}`
)

// postToSegment posts the call, with the message id, through Hushed's Segment Event source,
// and requires the status of the answer.
func postToSegment(t *testing.T, env *testhelper.TestEnv, call, messageID string, status int) {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/sources/segment", strings.NewReader(fmt.Sprintf(call, messageID)))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+hushedKey)
	rec := env.Serve(req)
	require.Equal(t, status, rec.Code, rec.Body.String())
}

// quietItem is what an item about a quiet input says, its moment in UTC.
type quietItem struct {
	Source   siteapi.SiteAttentionEventSourceSubject
	Severity siteapi.AttentionSeverity
	Since    time.Time
}

// quietSources is the items of Hushed's report about quiet inputs.
func quietSources(t *testing.T, env *testhelper.TestEnv) []quietItem {
	t.Helper()
	report, err := env.SiteActor(t, fixtures.HushedOwnerEmail).SiteAttentionGet(t.Context(), siteapi.SiteAttentionGetParams{WorkspaceId: hushed()})
	require.NoError(t, err)
	return lo.FilterMap(report.Items, func(i siteapi.SiteAttentionItem, _ int) (quietItem, bool) {
		source, _ := i.Subject.Value.OneOf.GetSiteAttentionEventSourceSubject()
		return quietItem{Source: source, Severity: i.Severity, Since: time.Time(i.Since.Value).UTC()}, i.Kind == siteapi.AttentionKindEventSourceQuiet
	})
}

// quietSegment is the item about the Segment Event source, which last delivered at since.
func quietSegment(since time.Time) quietItem {
	return quietItem{
		Source: siteapi.SiteAttentionEventSourceSubject{
			Type: siteapi.SiteAttentionEventSourceSubjectTypeEventSource, ID: testhelper.EID[siteapi.EntityId](fixtures.EventSourceHushedSegmentID), Platform: "segment",
			InputId: testhelper.EID[siteapi.EntityId](fixtures.EventSourceHushedSegmentDefaultID), InputName: fixtures.EventSourceHushedSegmentDefaultName,
		},
		Severity: siteapi.AttentionSeverityDegraded, Since: since,
	}
}

func hushed() siteapi.EntityId { return testhelper.EID[siteapi.EntityId](fixtures.HushedID) }

// setupQuiet is the Instance on a clock that stands at the fixtures' present, three days after both
// Event sources of Hushed last delivered, and that moment.
func setupQuiet(t *testing.T) (*testhelper.TestEnv, *testhelper.Clock, time.Time) {
	t.Helper()
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	now := env.FixturesNow().UTC().Truncate(time.Second)
	clock.Set(now)
	return env, clock, now.Add(-72 * time.Hour)
}

// Fixtures: Hushed's RudderStack Event source last delivered when its Segment one did and was
// disconnected since, so it is never an item.
func TestAConnectedEventSourceThatDeliversNothingForADayNeedsAttentionUntilItsNextDelivery(t *testing.T) {
	env, clock, last := setupQuiet(t)

	threeDaysOn := quietSources(t, env)
	delivered := clock.Now()
	postToSegment(t, env, identifyCall, "m-1", http.StatusOK)
	afterTheNext := quietSources(t, env)
	clock.Advance(23 * time.Hour)
	withinADay := quietSources(t, env)
	clock.Advance(time.Hour)
	afterADay := quietSources(t, env)

	assert.Equal(t, []quietItem{quietSegment(last)}, threeDaysOn)
	assert.Empty(t, afterTheNext, "an Identify taken is a delivery too")
	assert.Empty(t, withinADay)
	assert.Equal(t, []quietItem{quietSegment(delivered)}, afterADay)
}

// A source whose every call is refused or ignored has nothing taken, so it is quiet too.
func TestACallThatIsRefusedOrIgnoredIsNoDelivery(t *testing.T) {
	env, _, last := setupQuiet(t)

	postToSegment(t, env, refusedCall, "m-1", http.StatusBadRequest)
	postToSegment(t, env, ignoredCall, "m-2", http.StatusOK)
	afterRefusals := quietSources(t, env)
	postToSegment(t, env, backfillCall, "m-3", http.StatusOK)
	afterABackfill := quietSources(t, env)

	assert.Equal(t, []quietItem{quietSegment(last)}, afterRefusals)
	assert.Empty(t, afterABackfill, "a Backfill taken is a delivery")
}

func TestTheEventSourcesListSaysWhenEachLastDelivered(t *testing.T) {
	env, clock, last := setupQuiet(t)
	postToSegment(t, env, trackCall, "m-1", http.StatusOK)

	list, err := env.SiteActor(t, fixtures.HushedOwnerEmail).SiteEventSourcesList(t.Context(), siteapi.SiteEventSourcesListParams{WorkspaceId: hushed()})

	require.NoError(t, err)
	delivered := lo.SliceToMap(list, func(it siteapi.SiteEventSourceResource) (siteapi.EntityId, time.Time) {
		return it.InputId, time.Time(it.LastDeliveredAt.Value).UTC()
	})
	assert.Equal(t, clock.Now(), delivered[testhelper.EID[siteapi.EntityId](fixtures.EventSourceHushedSegmentDefaultID)])
	assert.Equal(t, last, delivered[testhelper.EID[siteapi.EntityId](fixtures.EventSourceHushedRudderStackDefaultID)])
}
