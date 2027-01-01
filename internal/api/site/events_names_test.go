package site_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// eventAbout is what a row of the feed names.
type eventAbout struct {
	Tag, CustomField, Automation siteapi.NilSiteEventReference
	Broadcast                    siteapi.NilSiteEventBroadcastReference
}

// nothingNamed is a row that names nothing; a case fills the one reference it is about.
func nothingNamed(fill func(*eventAbout)) eventAbout {
	about := eventAbout{
		Tag: siteapi.NilSiteEventReference{Null: true}, CustomField: siteapi.NilSiteEventReference{Null: true},
		Automation: siteapi.NilSiteEventReference{Null: true}, Broadcast: siteapi.NilSiteEventBroadcastReference{Null: true},
	}
	fill(&about)
	return about
}

// eventReference is a record an Event's row names, with its id while the Workspace has it.
func eventReference(id int64, name string) siteapi.NilSiteEventReference {
	return siteapi.NewNilSiteEventReference(siteapi.SiteEventReference{ID: siteapi.NewNilEntityID(eid(id)), Name: name})
}

// eventReferenceGone is a record an Event's row names by what the Event recorded, once the Workspace no
// longer has it.
func eventReferenceGone(name string) siteapi.NilSiteEventReference {
	return siteapi.NewNilSiteEventReference(siteapi.SiteEventReference{ID: siteapi.NilEntityID{Null: true}, Name: name})
}

// eventBroadcast is the Broadcast an Event's row names, with the Channel whose pages open it.
func eventBroadcast(id int64, name string, channel siteapi.BroadcastChannel) siteapi.NilSiteEventBroadcastReference {
	return siteapi.NewNilSiteEventBroadcastReference(siteapi.SiteEventBroadcastReference{ID: eid(id), Name: name, Channel: channel})
}

// The feed names what each Event's row is about as the Workspace has it now: the Tag (whatever the
// case the change recorded) and the Custom field, by what the Event recorded once they are gone,
// and the Automation and the Broadcast, archived or not, the Broadcast with its Channel: an
// archived Automation is named by an Enrollment and by an opt-out of its source alike.
func TestSiteEventsListNamesWhatAnEventIsAbout(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	// The Events under test are the ones of their day.
	params := siteapi.SiteEventsListParams{
		WorkspaceID: eid(fixtures.AcmeID), PageSize: siteapi.NewOptInt32(100),
		OccurredAfter:  siteapi.NewOptTimestamp(siteapi.Timestamp(env.FixturesNow().Add(-121 * 24 * time.Hour))),
		OccurredBefore: siteapi.NewOptTimestamp(siteapi.Timestamp(env.FixturesNow().Add(-119 * 24 * time.Hour))),
	}

	log, err := john.SiteEventsList(t.Context(), params)

	require.NoError(t, err)
	about := lo.SliceToMap(log.Items, func(e siteapi.SiteEventResource) (siteapi.EntityID, eventAbout) {
		return e.ID, eventAbout{Tag: e.Tag, CustomField: e.CustomField, Automation: e.Automation, Broadcast: e.Broadcast}
	})
	archivedAutomation := nothingNamed(func(a *eventAbout) {
		a.Automation = eventReference(fixtures.AutomationArchivedID, fixtures.AutomationArchivedName)
	})
	assert.Equal(t, map[siteapi.EntityID]eventAbout{
		eid(fixtures.EventTaggedKnownTagID): nothingNamed(func(a *eventAbout) { a.Tag = eventReference(fixtures.TagVipID, fixtures.TagVipName) }),
		eid(fixtures.EventTaggedGoneTagID):  nothingNamed(func(a *eventAbout) { a.Tag = eventReferenceGone("retired-tag") }),
		eid(fixtures.EventFieldChangedKnownFieldID): nothingNamed(func(a *eventAbout) {
			a.CustomField = eventReference(fixtures.CustomFieldAcmePlanID, fixtures.CustomFieldAcmePlanName)
		}),
		eid(fixtures.EventFieldChangedGoneFieldID):          nothingNamed(func(a *eventAbout) { a.CustomField = eventReferenceGone("seats") }),
		eid(fixtures.EventEnrolledArchivedAutomationID):     archivedAutomation,
		eid(fixtures.EventUnsubscribedArchivedAutomationID): archivedAutomation,
		eid(fixtures.EventOpenedSentBroadcastID): nothingNamed(func(a *eventAbout) {
			a.Broadcast = eventBroadcast(fixtures.BroadcastSentID, fixtures.BroadcastSentName, siteapi.BroadcastChannelEmail)
		}),
		eid(fixtures.EventSentSmsBroadcastID): nothingNamed(func(a *eventAbout) {
			a.Broadcast = eventBroadcast(fixtures.BroadcastSmsSentID, fixtures.BroadcastSmsSentName, siteapi.BroadcastChannelSMS)
		}),
	}, about)
}
