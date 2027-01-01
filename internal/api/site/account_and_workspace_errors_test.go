package site_test

import (
	"testing"

	"github.com/go-faster/jx"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/event"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// ContactLiam holds the custom field "plan" as the external API writes it.
func TestSiteContactsReadTheCustomFieldsTheAPIWrites(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteContactsGetParams{WorkspaceID: eid(fixtures.AcmeID), ContactID: eid(fixtures.ContactLiamID)}

	contact, err := john.SiteContactsGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, jx.Raw(`"pro"`), contact.CustomFields.Value["plan"])
}

func TestSiteEventsListFiltersByContact(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteEventsListParams{
		WorkspaceID: eid(fixtures.AcmeID), ContactID: siteapi.NewOptEntityID(eid(fixtures.ContactAliceID)),
		PageSize: siteapi.NewOptInt32(100),
	}

	events, err := john.SiteEventsList(t.Context(), params)

	require.NoError(t, err)
	stored, err := env.Unscoped.Event.Query().Where(event.WorkspaceID(fixtures.AcmeID), event.ContactID(fixtures.ContactAliceID)).IDs(t.Context())
	require.NoError(t, err)
	listed := lo.Map(events.Items, func(item siteapi.SiteEventResource, _ int) int64 { return testhelper.Key(item.ID) })
	assert.ElementsMatch(t, stored, listed, "exactly alice's events")
}
