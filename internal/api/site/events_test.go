package site_test

import (
	"errors"
	"net/http"
	"sort"
	"strconv"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	entevent "github.com/getsphericon/sphericon/ent/event"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
	"github.com/getsphericon/sphericon/internal/vocabulary/timezone"
)

func TestSystemClickAppearsInWorkspaceAndContactHistoryOnlyAfterCommit(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	const link = "https://example.com/catalogue-history"
	click := &sendingevents.MessageClick{
		Channel: channels.Email, WorkspaceID: fixtures.AcmeID,
		DedupID: "catalogue-history", ContactID: fixtures.ContactAliceID,
		Email: fixtures.ContactAliceEmail, Destination: fixtures.ContactAliceEmail, URL: link,
		OutboundMessageID: fixtures.OutboundMessageTrackingSampleID, SendingDomain: "example.com", ProviderMessageID: "catalogue-provider",
	}

	read := func(contactID siteapi.OptEntityId) []siteapi.SiteEventResource {
		t.Helper()
		page, err := c.SiteEventsList(ctx, siteapi.SiteEventsListParams{
			WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID),
			Action:      siteapi.NewOptString(systemevent.MessageClicked),
			ContactId:   contactID,
		})
		require.NoError(t, err)
		return lo.Filter(page.Items, func(item siteapi.SiteEventResource, _ int) bool {
			return string(item.Properties.Value["url"]) == `"`+link+`"`
		})
	}

	rollback := errors.New("roll back the change")
	err := env.Bus.WithinTx(ctx, func(_ *ent.Client, pub events.Publisher) error {
		if err := pub.Publish(ctx, click); err != nil {
			return err
		}
		return rollback
	})
	require.ErrorIs(t, err, rollback)
	assert.Empty(t, read(siteapi.OptEntityId{}))

	require.NoError(t, env.Bus.Publish(ctx, click))
	require.NoError(t, env.Bus.Publish(ctx, click))
	workspace := read(siteapi.OptEntityId{})
	require.Equal(t, []string{`"` + link + `"`}, lo.Map(workspace, func(item siteapi.SiteEventResource, _ int) string {
		return string(item.Properties.Value["url"])
	}))
	contactID := testhelper.EID[siteapi.EntityId](fixtures.ContactAliceID)
	assert.Equal(t, workspace, read(siteapi.NewOptEntityId(contactID)))
	assert.Equal(t, contactID, workspace[0].ContactId.Value)
	assert.Equal(t, siteapi.NewOptChannelStateChannel(siteapi.ChannelStateChannelEmail), workspace[0].Channel)
	assert.NotContains(t, workspace[0].Properties.Value, "via")
	typed, ok := workspace[0].System.Get()
	require.True(t, ok)
	data, err := typed.MarshalJSON()
	require.NoError(t, err)
	assert.JSONEq(t, `{"action":"message.clicked","channel":"email","properties":{"channel":"email","url":"https://example.com/catalogue-history","sendingDomain":"example.com","providerMessageId":"catalogue-provider","destination":"alice@example.com","machine":false,"outboundMessageId":`+strconv.FormatInt(fixtures.OutboundMessageTrackingSampleID, 10)+`}}`, string(data))

	require.NoError(t, env.Bus.Publish(ctx, &sendingevents.MessageClick{Channel: channels.Telegram,
		WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactAliceID,
		Destination: "214365879", URL: link,
	}))
	telegram, err := c.SiteEventsList(ctx, siteapi.SiteEventsListParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID),
		Action:      siteapi.NewOptString(systemevent.MessageClicked),
		ContactId:   siteapi.NewOptEntityId(contactID),
	})
	require.NoError(t, err)
	before, found := lo.Find(telegram.Items, func(item siteapi.SiteEventResource) bool {
		return item.Channel.Value == siteapi.ChannelStateChannelTelegram && string(item.Properties.Value["url"]) == `"`+link+`"`
	})
	require.True(t, found)
	require.True(t, before.System.IsSet())

	eraser := env.ExternalScoped(t, apitokens.ScopeContactsErase)
	// test writes: Erasure must redact both click projections in the public history.
	err = eraser.ContactsDelete(ctx, externalapi.ContactsDeleteParams{ContactId: testhelper.EID[externalapi.EntityId](fixtures.ContactAliceID)})
	require.NoError(t, err)
	page, err := c.SiteEventsList(ctx, siteapi.SiteEventsListParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID),
		Action:      siteapi.NewOptString(systemevent.MessageClicked),
	})
	require.NoError(t, err)
	erased, found := lo.Find(page.Items, func(item siteapi.SiteEventResource) bool { return item.ID == workspace[0].ID })
	require.True(t, found)
	assert.True(t, erased.ContactId.Null)
	typed, ok = erased.System.Get()
	require.True(t, ok)
	data, err = typed.MarshalJSON()
	require.NoError(t, err)
	assert.JSONEq(t, `{"action":"message.clicked","channel":"email","redacted":true,"properties":{"channel":"email","machine":false,"sendingDomain":"example.com"}}`, string(data))
	telegram, err = c.SiteEventsList(ctx, siteapi.SiteEventsListParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID),
		Action:      siteapi.NewOptString(systemevent.MessageClicked),
	})
	require.NoError(t, err)
	erased, found = lo.Find(telegram.Items, func(item siteapi.SiteEventResource) bool { return item.ID == before.ID })
	require.True(t, found)
	typed, ok = erased.System.Get()
	require.True(t, ok)
	data, err = typed.MarshalJSON()
	require.NoError(t, err)
	assert.JSONEq(t, `{"action":"message.clicked","channel":"telegram","redacted":true,"properties":{"channel":"telegram","machine":false}}`, string(data))
	t.Run("channel-less and uncorrelated facts", testSystemHistoryKeepsChannelLessFactsAndUncorrelatedObservations)
}

func testSystemHistoryKeepsChannelLessFactsAndUncorrelatedObservations(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	const email = "catalogue-history@example.com"

	writer := env.ExternalScoped(t, apitokens.ScopeContactsWrite)
	// test writes: creating the Contact publishes the Channel-less fact under test.
	_, err := writer.ContactsBatchUpsert(ctx, &externalapi.UpsertContactsInput{Contacts: []externalapi.UpsertContactInput{
		{Email: externalapi.NewOptNilEmailAddress(email)},
	}}, externalapi.ContactsBatchUpsertParams{})
	require.NoError(t, err)
	require.NoError(t, env.Bus.Publish(ctx, &sendingevents.MessageDelivery{
		WorkspaceID: fixtures.AcmeID, Action: systemevent.EmailBounced, Email: email,
		BounceKind: systemevent.BounceKindHard, ProviderMessageID: "unmatched-provider-message",
	}))

	page, err := c.SiteEventsList(ctx, siteapi.SiteEventsListParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID),
		Email:       siteapi.NewOptString(email),
	})
	require.NoError(t, err)
	typed := make(map[string]string)
	for i := range page.Items {
		item := &page.Items[i]
		fact, ok := item.System.Get()
		require.True(t, ok, item.Action)
		body, err := fact.MarshalJSON()
		require.NoError(t, err)
		typed[item.Action] = string(body)
	}
	assert.JSONEq(t, `{"action":"contact.created","channel":null,"properties":{"source":"api"}}`, typed[systemevent.ContactCreated])
	assert.JSONEq(t, `{"action":"email.bounced","channel":"email","properties":{"bounceKind":"hard","providerMessageId":"unmatched-provider-message"}}`, typed[systemevent.EmailBounced])
}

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

	require.NoError(t, c.SiteContactsDelete(ctx, siteapi.SiteContactsDeleteParams{WorkspaceId: workspace, ContactId: idStr(fixtures.ContactExportSubjectID)}))

	after, err := c.SiteEventsActions(ctx, siteapi.SiteEventsActionsParams{WorkspaceId: workspace})
	require.NoError(t, err)
	assert.NotContains(t, after.Actions, fixtures.EventExportCustomAction)
}

// An Event is reported redacted because an Erasure anonymized it, not because it happens to hold no
// identity reference: a kept-anonymous action with every reference absent that no Erasure touched
// is not redacted.
func TestSiteEventsRedactedMeansAnonymizedByAnErasure(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	const link = "https://example.com/never-erased"
	require.NoError(t, env.Bus.Publish(ctx, &sendingevents.MessageClick{
		Channel: channels.Telegram, WorkspaceID: fixtures.AcmeID, Destination: "314159265", URL: link,
	}))
	// test writes: the row carries none of the references an Erasure clears, without having been erased.
	_, err := env.Unscoped.Event.Update().
		Where(entevent.WorkspaceID(fixtures.AcmeID), entevent.Action(systemevent.MessageClicked), entevent.URL(link)).
		ClearSourceID().ClearContactID().ClearEmail().ClearPhone().ClearVisitorID().ClearSubjectID().
		Save(ctx)
	require.NoError(t, err)

	page, err := c.SiteEventsList(ctx, siteapi.SiteEventsListParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID),
		Action:      siteapi.NewOptString(systemevent.MessageClicked),
	})
	require.NoError(t, err)
	item, found := lo.Find(page.Items, func(item siteapi.SiteEventResource) bool {
		return string(item.Properties.Value["url"]) == `"`+link+`"`
	})
	require.True(t, found)
	fact, ok := item.System.Get()
	require.True(t, ok)
	body, err := fact.MarshalJSON()
	require.NoError(t, err)
	assert.NotContains(t, string(body), "redacted")
}
