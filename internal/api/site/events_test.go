package site_test

import (
	"net/http"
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

func eventIDs(items []siteapi.SiteEventResource) []siteapi.EntityID {
	return lo.Map(items, func(e siteapi.SiteEventResource, _ int) siteapi.EntityID { return e.ID })
}

// eventOf is the listed Event of the id.
func eventOf(t *testing.T, items []siteapi.SiteEventResource, id int64) siteapi.SiteEventResource {
	t.Helper()
	item, found := lo.Find(items, func(e siteapi.SiteEventResource) bool { return e.ID == eid(id) })
	require.True(t, found, "event %d is listed", id)
	return item
}

// systemFacts is the typed System event of each listed Event that carries one.
func systemFacts(items []siteapi.SiteEventResource) map[siteapi.EntityID]siteapi.SystemHistoryEventSum {
	facts := map[siteapi.EntityID]siteapi.SystemHistoryEventSum{}
	for i := range items {
		if fact, ok := items[i].System.Get(); ok {
			facts[items[i].ID] = fact.OneOf
		}
	}
	return facts
}

// The whole log of the Workspace, the newest first by when each Event happened, without what software did.
func TestSiteEventsList(t *testing.T) {
	env := testhelper.Setup(t)
	lea := env.SiteActor(t, fixtures.EventLogOwnerEmail)
	params := siteapi.SiteEventsListParams{WorkspaceID: eid(fixtures.EventLogID)}

	log, err := lea.SiteEventsList(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, []siteapi.EntityID{
		eid(fixtures.EventEventLogClickID), eid(fixtures.EventEventLogErasedClickID), eid(fixtures.EventEventLogErasedTelegramClickID),
		eid(fixtures.EventEventLogNamelessClickID), eid(fixtures.EventEventLogBouncedID), eid(fixtures.EventEventLogCreatedID),
		eid(fixtures.EventEventLogTrialAnonymousID), eid(fixtures.EventEventLogTrialAgainID), eid(fixtures.EventEventLogTrialID),
		eid(fixtures.EventEventLogCoreFieldChangeID), eid(fixtures.EventEventLogCustomFieldChangeID),
		eid(fixtures.EventEventLogVerifiedID),
	}, eventIDs(log.Items))
}

// fieldChange is the wire form of the System event of a Contact's field change.
func fieldChange(properties siteapi.ContactFieldEventProperties) siteapi.SystemHistoryEventSum {
	return siteapi.NewContactFieldChangedHistoryEventSystemHistoryEventSum(siteapi.ContactFieldChangedHistoryEvent{
		Action:     siteapi.ContactFieldChangedHistoryEventActionContactFieldChanged,
		Properties: siteapi.NewNilContactFieldEventProperties(properties),
	})
}

// messageClick is a click of a message of the Channel its properties name; redacted is unset for one no
// Erasure anonymized.
func messageClick(properties siteapi.MessageClickEventProperties, redacted siteapi.OptBool) siteapi.SystemHistoryEventSum {
	return siteapi.NewMessageClickedHistoryEventSystemHistoryEventSum(siteapi.MessageClickedHistoryEvent{
		Action: siteapi.MessageClickedHistoryEventActionMessageClicked, Channel: properties.Channel, Properties: properties, Redacted: redacted,
	})
}

func newFieldValue(v string) siteapi.OptContactFieldEventPropertiesNewValue {
	return siteapi.NewOptContactFieldEventPropertiesNewValue(siteapi.NewStringContactFieldEventPropertiesNewValue(v))
}

// A System event carries its typed facts and its Channel, null for one about no Channel. It is reported
// redacted because an Erasure anonymized it, and not because it happens to name nobody.
func TestSiteEventsListTypesTheSystemEvents(t *testing.T) {
	env := testhelper.Setup(t)
	lea := env.SiteActor(t, fixtures.EventLogOwnerEmail)
	params := siteapi.SiteEventsListParams{WorkspaceID: eid(fixtures.EventLogID)}

	log, err := lea.SiteEventsList(t.Context(), params)

	require.NoError(t, err)
	facts := systemFacts(log.Items)
	click := eventOf(t, log.Items, fixtures.EventEventLogClickID)
	assert.Equal(t, siteapi.NewNilEntityID(eid(fixtures.ContactEventLogAnnID)), click.ContactID)
	assert.Equal(t, siteapi.NewOptChannelStateChannel(siteapi.ChannelStateChannelEmail), click.Channel)
	catalogueClick := messageClick(siteapi.MessageClickEventProperties{
		Channel: siteapi.ChannelStateChannelEmail, URL: siteapi.NewOptString("https://example.com/catalogue"),
		SendingDomain: siteapi.NewOptString("example.com"), ProviderMessageID: siteapi.NewOptString("catalogue-provider"),
		Destination: siteapi.NewOptString("ann@eventlog.test"), OutboundMessageID: siteapi.NewOptInt64(3700199),
	}, siteapi.OptBool{})
	assert.Equal(t, catalogueClick, facts[eid(fixtures.EventEventLogClickID)])
	erasedClick := messageClick(siteapi.MessageClickEventProperties{
		Channel: siteapi.ChannelStateChannelEmail, SendingDomain: siteapi.NewOptString("example.com"),
	}, siteapi.NewOptBool(true))
	assert.Equal(t, erasedClick, facts[eid(fixtures.EventEventLogErasedClickID)])
	erasedTelegramClick := messageClick(siteapi.MessageClickEventProperties{Channel: siteapi.ChannelStateChannelTelegram}, siteapi.NewOptBool(true))
	assert.Equal(t, erasedTelegramClick, facts[eid(fixtures.EventEventLogErasedTelegramClickID)])
	namelessClick := messageClick(siteapi.MessageClickEventProperties{
		Channel: siteapi.ChannelStateChannelTelegram, URL: siteapi.NewOptString("https://example.com/catalogue"),
	}, siteapi.OptBool{})
	assert.Equal(t, namelessClick, facts[eid(fixtures.EventEventLogNamelessClickID)])
	bounced := siteapi.NewEmailBouncedHistoryEventSystemHistoryEventSum(siteapi.EmailBouncedHistoryEvent{
		Action: siteapi.EmailBouncedHistoryEventActionEmailBounced, Channel: siteapi.EmailBouncedHistoryEventChannelEmail,
		Properties: siteapi.NewNilEmailDeliveryEventProperties(siteapi.EmailDeliveryEventProperties{
			BounceKind: siteapi.NewOptBounceKind(siteapi.BounceKindHard), ProviderMessageID: siteapi.NewOptString("unmatched-provider-message"),
		}),
	})
	assert.Equal(t, bounced, facts[eid(fixtures.EventEventLogBouncedID)])
	created := siteapi.NewContactCreatedHistoryEventSystemHistoryEventSum(siteapi.ContactCreatedHistoryEvent{
		Action:     siteapi.ContactCreatedHistoryEventActionContactCreated,
		Properties: siteapi.NewNilContactCreatedEventProperties(siteapi.ContactCreatedEventProperties{CreatedVia: siteapi.ContactCreatedViaAPI}),
	})
	assert.Equal(t, created, facts[eid(fixtures.EventEventLogCreatedID)])
	verified := siteapi.NewEmailVerifiedHistoryEventSystemHistoryEventSum(siteapi.EmailVerifiedHistoryEvent{
		Action: siteapi.EmailVerifiedHistoryEventActionEmailVerified, Channel: siteapi.EmailVerifiedHistoryEventChannelEmail,
		Properties: siteapi.NewNilEmailVerificationEventProperties(siteapi.EmailVerificationEventProperties{Via: siteapi.EmailVerifiedViaServer}),
	})
	assert.Equal(t, verified, facts[eid(fixtures.EventEventLogVerifiedID)])
	coreChange := fieldChange(siteapi.ContactFieldEventProperties{
		FieldKind: siteapi.ContactEventFieldKindCore, CoreField: siteapi.NewOptContactCoreField(siteapi.ContactCoreFieldFirstName),
		Operation: siteapi.ContactFieldOperationSet, NewValue: newFieldValue("Ann"),
	})
	assert.Equal(t, coreChange, facts[eid(fixtures.EventEventLogCoreFieldChangeID)])
	customChange := fieldChange(siteapi.ContactFieldEventProperties{
		FieldKind: siteapi.ContactEventFieldKindCustom, CustomFieldKey: siteapi.NewOptString("plan"),
		Operation: siteapi.ContactFieldOperationSet, NewValue: newFieldValue("team"),
	})
	assert.Equal(t, customChange, facts[eid(fixtures.EventEventLogCustomFieldChangeID)])
}

func TestSiteEventsListFilters(t *testing.T) {
	env := testhelper.Setup(t)
	lea := env.SiteActor(t, fixtures.EventLogOwnerEmail)
	for name, tc := range map[string]struct {
		params siteapi.SiteEventsListParams
		want   []siteapi.EntityID
	}{
		"by action": {siteapi.SiteEventsListParams{Action: siteapi.NewOptString("trial_extended")}, []siteapi.EntityID{
			eid(fixtures.EventEventLogTrialAnonymousID), eid(fixtures.EventEventLogTrialAgainID), eid(fixtures.EventEventLogTrialID),
		}},
		"by Contact and action": {siteapi.SiteEventsListParams{
			ContactID: siteapi.NewOptEntityID(eid(fixtures.ContactEventLogAnnID)), Action: siteapi.NewOptString("trial_extended"),
		}, []siteapi.EntityID{eid(fixtures.EventEventLogTrialAgainID), eid(fixtures.EventEventLogTrialID)}},
		"with what software did": {siteapi.SiteEventsListParams{
			ContactID: siteapi.NewOptEntityID(eid(fixtures.ContactEventLogAnnID)), Action: siteapi.NewOptString("message.clicked"),
			IncludeMachine: siteapi.NewOptBool(true),
		}, []siteapi.EntityID{eid(fixtures.EventEventLogClickID), eid(fixtures.EventEventLogMachineClickID)}},
	} {
		t.Run(name, func(t *testing.T) {
			params := tc.params
			params.WorkspaceID = eid(fixtures.EventLogID)

			log, err := lea.SiteEventsList(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, tc.want, eventIDs(log.Items))
		})
	}
}

func TestSiteEventsListIsClosedToAnotherWorkspacesMember(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteEventsListParams{WorkspaceID: eid(fixtures.EventLogID)}

	_, err := john.SiteEventsList(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

// The segment builder's event conditions offer each action of the Workspace once, sorted.
func TestSiteEventsActions(t *testing.T) {
	env := testhelper.Setup(t)
	lea := env.SiteActor(t, fixtures.EventLogOwnerEmail)
	params := siteapi.SiteEventsActionsParams{WorkspaceID: eid(fixtures.EventLogID)}

	result, err := lea.SiteEventsActions(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, []string{"contact.created", "contact.field_changed", "email.bounced", "email.verified", "message.clicked", "trial_extended"}, result.Actions)
}

func TestSiteEventsActionsIsClosedToAnotherWorkspacesMember(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteEventsActionsParams{WorkspaceID: eid(fixtures.EventLogID)}

	_, err := john.SiteEventsActions(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

// The Enrollment key picker suggests the property keys of the action's recent Events, distinct and sorted.
func TestSiteEventsPropertyKeys(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	for name, tc := range map[string]struct {
		action string
		want   []string
	}{
		"a recorded action":     {"lesson_completed", []string{"course", "lesson"}},
		"an action never heard": {"never_recorded", []string{}},
	} {
		t.Run(name, func(t *testing.T) {
			params := siteapi.SiteEventsPropertyKeysParams{WorkspaceID: eid(fixtures.AcmeID), Action: tc.action}

			result, err := john.SiteEventsPropertyKeys(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, tc.want, result.Keys)
		})
	}
}

// todayIn is at in the time zone of the Workspace.
func todayIn(t *testing.T, env *testhelper.TestEnv, workspaceID int64, at time.Time) time.Time {
	t.Helper()
	workspace, err := env.DB.Workspace.Get(t.Context(), workspaceID)
	require.NoError(t, err)
	loc, err := timezone.Location(workspace.Timezone)
	require.NoError(t, err)
	return at.In(loc)
}

// The timeline of a Contact counts the Events linked to it on the day each happened, history included: an
// anonymous Event of the same action is not in it, and what software did is on request.
func TestSiteContactTimelinesGet(t *testing.T) {
	env := testhelper.SetupAtFixturesNow(t)
	lea := env.SiteActor(t, fixtures.EventLogOwnerEmail)
	days := testhelper.TrailingDays(todayIn(t, env, fixtures.EventLogID, env.FixturesNow()), 30)
	for name, tc := range map[string]struct {
		machine bool
		want    []siteapi.SiteContactTimelinePoint
	}{
		"people alone": {false, []siteapi.SiteContactTimelinePoint{
			{Day: days[22], Action: "contact.created", Count: 1},
			{Day: days[8], Action: "contact.field_changed", Count: 1},
			{Day: days[9], Action: "contact.field_changed", Count: 1},
			{Day: days[28], Action: "message.clicked", Count: 1},
			{Day: days[21], Action: "trial_extended", Count: 2},
		}},
		"with software": {true, []siteapi.SiteContactTimelinePoint{
			{Day: days[22], Action: "contact.created", Count: 1},
			{Day: days[8], Action: "contact.field_changed", Count: 1},
			{Day: days[9], Action: "contact.field_changed", Count: 1},
			{Day: days[27], Action: "message.clicked", Count: 1},
			{Day: days[28], Action: "message.clicked", Count: 1},
			{Day: days[21], Action: "trial_extended", Count: 2},
		}},
	} {
		t.Run(name, func(t *testing.T) {
			params := siteapi.SiteContactTimelinesGetParams{
				WorkspaceID: eid(fixtures.EventLogID), ContactID: eid(fixtures.ContactEventLogAnnID), IncludeMachine: siteapi.NewOptBool(tc.machine),
			}

			timeline, err := lea.SiteContactTimelinesGet(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, days, timeline.Days)
			assert.Equal(t, tc.want, timeline.Points)
		})
	}
}
