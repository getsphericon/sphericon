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
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/timezone"
)

func TestSiteEventsListMostRecentFirst(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	ok, err := c.SiteEventsList(t.Context(), siteapi.SiteEventsListParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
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
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID),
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
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID),
		Email:       siteapi.NewOptString("ALICE@example.com"),
	})
	require.NoError(t, err)

	// The email filter selects only alice's events (case-insensitively); bob's are
	// excluded. Her newest event is the page_view.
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

	_, err := c.SiteEventsList(t.Context(), siteapi.SiteEventsListParams{WorkspaceId: testhelper.EID[siteapi.EntityId](999999)})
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
	res, err := c.SiteEventsActions(ctx, siteapi.SiteEventsActionsParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	require.NoError(t, err)

	assert.True(t, sort.StringsAreSorted(res.Actions), "actions are sorted")
	seen := map[string]int{}
	for _, a := range res.Actions {
		seen[a]++
	}
	assert.Equal(t, 1, seen["page_view"], "distinct: page_view appears once despite duplicates")
	assert.Contains(t, res.Actions, "purchase", "known seeded action is present")
}

// The event actions carry the actions and the message actions alone: every Event is kept (ADR
// 0215), so no kept days and no actions kept apart.
func TestSiteEventsActionsNameNoRetention(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	res, err := c.SiteEventsActions(t.Context(), siteapi.SiteEventsActionsParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	require.NoError(t, err)

	keys := testhelper.JSONKeys(t, res)
	assert.Equal(t, []string{"actions", "messageActions"}, keys)
}

func TestSiteEventsActionsUnknownWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	_, err := c.SiteEventsActions(t.Context(), siteapi.SiteEventsActionsParams{WorkspaceId: testhelper.EID[siteapi.EntityId](999999)})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

// SiteEventsPropertyKeys returns the property keys seen on the recent events of one action,
// distinct and sorted: the Enrollment key picker's suggestions (fixture lesson_completed events
// carry course and lesson).
func TestSiteEventsPropertyKeysOfAnAction(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	res, err := c.SiteEventsPropertyKeys(t.Context(), siteapi.SiteEventsPropertyKeysParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), Action: "lesson_completed",
	})
	require.NoError(t, err)
	none, err := c.SiteEventsPropertyKeys(t.Context(), siteapi.SiteEventsPropertyKeysParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), Action: "never_recorded",
	})
	require.NoError(t, err)

	assert.Equal(t, []string{"course", "lesson"}, res.Keys)
	assert.Empty(t, none.Keys)
}

// acmeToday is the instant at in Acme's time zone, whose date is its Report day.
func acmeToday(t *testing.T, env *testhelper.TestEnv, at time.Time) time.Time {
	t.Helper()
	return todayIn(t, env, fixtures.AcmeID, at)
}

// todayIn is at in the time zone of the Workspace.
func todayIn(t *testing.T, env *testhelper.TestEnv, workspaceID int64, at time.Time) time.Time {
	t.Helper()
	acme, err := env.DB.Workspace.Get(t.Context(), workspaceID)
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
	days := testhelper.TrailingDays(acmeToday(t, env, env.FixturesNow()), 30)
	params := siteapi.SiteEventsContactTimelineParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ContactId: testhelper.EID[siteapi.EntityId](fixtures.ContactLiamID)}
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
	page, err := c.SiteEventsList(ctx, siteapi.SiteEventsListParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), Action: siteapi.NewOptString("rule_click")})
	require.NoError(t, err)
	byID := lo.KeyBy(page.Items, func(e siteapi.SiteEventResource) siteapi.EntityId { return e.ID })
	assert.True(t, byID[testhelper.EID[siteapi.EntityId](fixtures.EventRuleClickAnonymousID)].ContactId.Null)
	assert.Equal(t, siteapi.NewNilEntityId(testhelper.EID[siteapi.EntityId](fixtures.ContactLiamID)), byID[testhelper.EID[siteapi.EntityId](fixtures.EventRuleClickLiamID)].ContactId)
}

// An Erasure removes the Events of the erased Contact, so an action no other Event carries leaves
// the list.
func TestSiteEventsActionsDropsAnActionWhoseLastEventWasErased(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspace := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)

	before, err := c.SiteEventsActions(ctx, siteapi.SiteEventsActionsParams{WorkspaceId: workspace})
	require.NoError(t, err)
	require.Contains(t, before.Actions, fixtures.EventExportCustomAction)

	require.NoError(t, c.SiteContactsDelete(ctx, siteapi.SiteContactsDeleteParams{WorkspaceId: workspace, ID: idStr(fixtures.ContactExportSubjectID)}))

	after, err := c.SiteEventsActions(ctx, siteapi.SiteEventsActionsParams{WorkspaceId: workspace})
	require.NoError(t, err)
	assert.NotContains(t, after.Actions, fixtures.EventExportCustomAction)
}
