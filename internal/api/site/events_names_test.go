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
		ID: siteapi.NewNilEntityId(siteapi.EntityId(id)), Name: name,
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

// The feed names what each Event's row is about as the Workspace has it now: the Tag (whatever the
// case the change recorded) and the Custom field, by what the Event recorded once they are gone,
// and the Automation and the Broadcast, archived or not.
func TestSiteEventsListNamesWhatAnEventIsAbout(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	res, err := c.SiteEventsList(t.Context(), siteapi.SiteEventsListParams{
		WorkspaceId: fixtures.AcmePublicID,
		Email:       siteapi.NewOptString("feed.names@example.com"),
		PageSize:    siteapi.NewOptInt32(100),
	})
	require.NoError(t, err)
	byID := lo.KeyBy(res.Items, func(e siteapi.SiteEventResource) siteapi.EntityId { return e.ID })

	type named struct {
		Tag, CustomField, Automation, Broadcast siteapi.NilSiteEventReference
	}
	of := func(id int64) named {
		e := byID[siteapi.EntityId(id)]
		return named{Tag: e.Tag, CustomField: e.CustomField, Automation: e.Automation, Broadcast: e.Broadcast}
	}

	assert.Equal(t, named{Tag: reference(fixtures.TagVipID, fixtures.TagVipName), CustomField: none, Automation: none, Broadcast: none},
		of(fixtures.EventTaggedKnownTagID))
	assert.Equal(t, named{Tag: gone("retired-tag"), CustomField: none, Automation: none, Broadcast: none},
		of(fixtures.EventTaggedGoneTagID))
	assert.Equal(t, named{Tag: none, CustomField: reference(fixtures.CustomFieldAcmePlanID, fixtures.CustomFieldAcmePlanName), Automation: none, Broadcast: none},
		of(fixtures.EventFieldChangedKnownFieldID))
	assert.Equal(t, named{Tag: none, CustomField: gone("seats"), Automation: none, Broadcast: none},
		of(fixtures.EventFieldChangedGoneFieldID))
	assert.Equal(t, named{Tag: none, CustomField: none, Automation: reference(fixtures.AutomationArchivedID, fixtures.AutomationArchivedName), Broadcast: none},
		of(fixtures.EventEnrolledArchivedAutomationID))
	assert.Equal(t, named{Tag: none, CustomField: none, Automation: none, Broadcast: reference(fixtures.BroadcastSentID, fixtures.BroadcastSentName)},
		of(fixtures.EventOpenedSentBroadcastID))
}
