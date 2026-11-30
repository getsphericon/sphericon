package site_test

import (
	"net/http"
	"sort"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/timezone"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestSiteEventsListMostRecentFirst(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	ok, err := c.SiteEventsList(t.Context(), siteapi.SiteEventsListParams{WorkspaceId: fixtures.AcmePublicID})
	require.NoError(t, err)

	// The page is ordered most-recent-first: each item's createdAt is >= the next.
	require.NotEmpty(t, ok.Items)
	for i := 1; i < len(ok.Items); i++ {
		assert.Falsef(t, time.Time(ok.Items[i-1].CreatedAt).Before(time.Time(ok.Items[i].CreatedAt)),
			"events must be newest-first, but item %d is older than item %d", i-1, i)
	}
}

func TestSiteEventsListFilterByAction(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	ok, err := c.SiteEventsList(t.Context(), siteapi.SiteEventsListParams{
		WorkspaceId: fixtures.AcmePublicID,
		Action:      siteapi.NewOptString("purchase"),
	})
	require.NoError(t, err)

	// The action filter selects only matching events.
	require.NotEmpty(t, ok.Items)
	for _, it := range ok.Items {
		assert.Equal(t, "purchase", it.Action)
	}
}

func TestSiteEventsListFilterByEmail(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	// Upper-cased on purpose: the match must be case-insensitive because contact
	// emails are stored as entered while collect events are lowercased.
	ok, err := c.SiteEventsList(t.Context(), siteapi.SiteEventsListParams{
		WorkspaceId: fixtures.AcmePublicID,
		Email:       siteapi.NewOptString("ALICE@example.com"),
	})
	require.NoError(t, err)

	// The email filter selects only alice's events (case-insensitively); bob's are
	// excluded. Alice's single seeded event is her page_view.
	require.NotEmpty(t, ok.Items)
	for _, it := range ok.Items {
		require.False(t, it.Email.Null)
		assert.Equal(t, fixtures.ContactAliceEmail, it.Email.Value)
	}
	assert.Equal(t, "page_view", ok.Items[0].Action)
}

func TestSiteEventsListUnknownWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	_, err := c.SiteEventsList(t.Context(), siteapi.SiteEventsListParams{WorkspaceId: "NoSuchWs"})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

// SiteEventsActions returns the workspace's distinct actions, sorted — the
// segment builder uses it to populate event conditions. A duplicate page_view
// must still appear once.
func TestSiteEventsActions(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()

	// Many fixture events are page_views: de-duplication shows it once.
	res, err := c.SiteEventsActions(ctx, siteapi.SiteEventsActionsParams{WorkspaceId: fixtures.AcmePublicID})
	require.NoError(t, err)

	assert.True(t, sort.StringsAreSorted(res.Actions), "actions are sorted")
	seen := map[string]int{}
	for _, a := range res.Actions {
		seen[a]++
	}
	assert.Equal(t, 1, seen["page_view"], "distinct: page_view appears once despite duplicates")
	assert.Contains(t, res.Actions, "purchase", "known seeded action is present")
}

func TestSiteEventsActionsUnknownWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	_, err := c.SiteEventsActions(t.Context(), siteapi.SiteEventsActionsParams{WorkspaceId: "NoSuchWs"})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

// SiteEventsPropertyKeys returns the property keys seen on the recent events of one action,
// distinct and sorted: the Enrollment key picker's suggestions (fixture lesson_completed events
// carry course and lesson).
func TestSiteEventsPropertyKeysOfAnAction(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	res, err := c.SiteEventsPropertyKeys(t.Context(), siteapi.SiteEventsPropertyKeysParams{
		WorkspaceId: fixtures.AcmePublicID, Action: "lesson_completed",
	})
	require.NoError(t, err)
	none, err := c.SiteEventsPropertyKeys(t.Context(), siteapi.SiteEventsPropertyKeysParams{
		WorkspaceId: fixtures.AcmePublicID, Action: "never_recorded",
	})
	require.NoError(t, err)

	assert.Equal(t, []string{"course", "lesson"}, res.Keys)
	assert.Empty(t, none.Keys)
}

// trailingDays is the n calendar dates ending on today's date, oldest first.
func trailingDays(today time.Time, n int) []string {
	y, m, d := today.Date()
	return lo.Times(n, func(i int) string {
		return time.Date(y, m, d-(n-1)+i, 0, 0, 0, 0, time.UTC).Format(time.DateOnly)
	})
}

// acmeToday is the instant at in Acme's time zone, whose date is its Report day.
func acmeToday(t *testing.T, env *testhelper.TestEnv, at time.Time) time.Time {
	t.Helper()
	acme, err := env.DB.Workspace.Get(t.Context(), fixtures.AcmeID)
	require.NoError(t, err)
	loc, err := timezone.Location(acme.Timezone)
	require.NoError(t, err)
	return at.In(loc)
}

func TestSiteContactTimelineCountsLinkedEventsByOccurrence(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	// The report runs on the instant the fixtures count from, so its days are known.
	clock.Set(env.FixturesNow())
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	days := trailingDays(acmeToday(t, env, env.FixturesNow()), 30)
	params := siteapi.SiteEventsContactTimelineParams{WorkspaceId: fixtures.AcmePublicID, ContactId: fixtures.ContactLiamID}
	for _, tc := range []struct {
		machine bool
		count   int32
	}{{false, 2}, {true, 3}} {
		params.IncludeMachine = siteapi.NewOptBool(tc.machine)
		result, err := c.SiteEventsContactTimeline(ctx, params)
		require.NoError(t, err)
		require.Equal(t, days, result.Days)
		counts := map[string]int32{}
		for _, p := range result.Points {
			require.Contains(t, result.Days, p.Day)
			counts[p.Action] += p.Count
		}
		assert.Equal(t, tc.count, counts["rule_click"])
	}
	page, err := c.SiteEventsList(ctx, siteapi.SiteEventsListParams{WorkspaceId: fixtures.AcmePublicID, Action: siteapi.NewOptString("rule_click")})
	require.NoError(t, err)
	byID := lo.KeyBy(page.Items, func(e siteapi.SiteEventResource) siteapi.EntityId { return e.ID })
	assert.True(t, byID[fixtures.EventRuleClickAnonymousID].ContactId.Null)
	assert.Equal(t, siteapi.NewNilEntityId(fixtures.ContactLiamID), byID[fixtures.EventRuleClickLiamID].ContactId)
}
