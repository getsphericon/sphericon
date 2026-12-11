package site_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// reference is a record an Event's row names, with its id while the Workspace has it.
func reference(id int64, name string) siteapi.NilSiteEventReference {
	return siteapi.NewNilSiteEventReference(siteapi.SiteEventReference{
		ID: siteapi.NewNilEntityId(testhelper.EID[siteapi.EntityId](id)), Name: name,
	})
}

// gone is a record an Event's row names by what the Event recorded, once the Workspace no longer
// has it.
func gone(name string) siteapi.NilSiteEventReference {
	return siteapi.NewNilSiteEventReference(siteapi.SiteEventReference{
		ID: siteapi.NilEntityId{Null: true}, Name: name,
	})
}

var none = siteapi.NilSiteEventReference{Null: true}

// broadcastReference is the Broadcast an Event's row names, with the Channel whose pages open it.
func broadcastReference(id int64, name string, channel siteapi.BroadcastChannel) siteapi.NilSiteEventBroadcastReference {
	return siteapi.NewNilSiteEventBroadcastReference(siteapi.SiteEventBroadcastReference{
		ID: testhelper.EID[siteapi.EntityId](id), Name: name, Channel: channel,
	})
}

var noBroadcast = siteapi.NilSiteEventBroadcastReference{Null: true}

// The feed names what each Event's row is about as the Workspace has it now: the Tag (whatever the
// case the change recorded) and the Custom field, by what the Event recorded once they are gone,
// and the Automation and the Broadcast, archived or not, the Broadcast with its Channel: an
// archived Automation is named by an Enrollment and by an opt-out of its source alike.
func TestSiteEventsListNamesWhatAnEventIsAbout(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	res, err := c.SiteEventsList(t.Context(), siteapi.SiteEventsListParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID),
		Email:       siteapi.NewOptString("feed.names@example.com"),
		PageSize:    siteapi.NewOptInt32(100),
	})
	require.NoError(t, err)
	byID := lo.KeyBy(res.Items, func(e siteapi.SiteEventResource) siteapi.EntityId { return e.ID })

	type named struct {
		Tag, CustomField, Automation siteapi.NilSiteEventReference
		Broadcast                    siteapi.NilSiteEventBroadcastReference
	}
	of := func(id int64) named {
		e := byID[testhelper.EID[siteapi.EntityId](id)]
		return named{Tag: e.Tag, CustomField: e.CustomField, Automation: e.Automation, Broadcast: e.Broadcast}
	}

	assert.Equal(t, named{Tag: reference(fixtures.TagVipID, fixtures.TagVipName), CustomField: none, Automation: none, Broadcast: noBroadcast},
		of(fixtures.EventTaggedKnownTagID))
	assert.Equal(t, named{Tag: gone("retired-tag"), CustomField: none, Automation: none, Broadcast: noBroadcast},
		of(fixtures.EventTaggedGoneTagID))
	assert.Equal(t, named{Tag: none, CustomField: reference(fixtures.CustomFieldAcmePlanID, fixtures.CustomFieldAcmePlanName), Automation: none, Broadcast: noBroadcast},
		of(fixtures.EventFieldChangedKnownFieldID))
	assert.Equal(t, named{Tag: none, CustomField: gone("seats"), Automation: none, Broadcast: noBroadcast},
		of(fixtures.EventFieldChangedGoneFieldID))
	assert.Equal(t, named{Tag: none, CustomField: none, Automation: reference(fixtures.AutomationArchivedID, fixtures.AutomationArchivedName), Broadcast: noBroadcast},
		of(fixtures.EventEnrolledArchivedAutomationID))
	assert.Equal(t, named{Tag: none, CustomField: none, Automation: reference(fixtures.AutomationArchivedID, fixtures.AutomationArchivedName), Broadcast: noBroadcast},
		of(fixtures.EventUnsubscribedArchivedAutomationID))
	assert.Equal(t, named{Tag: none, CustomField: none, Automation: none, Broadcast: broadcastReference(fixtures.BroadcastSentID, fixtures.BroadcastSentName, siteapi.BroadcastChannelEmail)},
		of(fixtures.EventOpenedSentBroadcastID))
	assert.Equal(t, named{Tag: none, CustomField: none, Automation: none, Broadcast: broadcastReference(fixtures.BroadcastSmsSentID, fixtures.BroadcastSmsSentName, siteapi.BroadcastChannelSMS)},
		of(fixtures.EventSentSmsBroadcastID))
}
