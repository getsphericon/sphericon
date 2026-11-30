package site_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/event"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestSiteContactsCustomFieldsRoundTrip(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()

	created, err := c.SiteContactsCreate(ctx, &siteapi.SiteCreateContactInput{
		Email:        siteapi.NewOptNilEmailAddress("cf@example.com"),
		CustomFields: siteapi.NewOptNilJsonObject(siteapi.JsonObject{"plan": []byte(`"gold"`)}),
	}, siteapi.SiteContactsCreateParams{WorkspaceId: fixtures.AcmePublicID})
	require.NoError(t, err)
	res := created
	assert.JSONEq(t, `"gold"`, string(res.CustomFields.Value["plan"]))

	updated, err := c.SiteContactsUpdate(ctx, &siteapi.SiteUpdateContactInput{Revision: siteapi.Revision(env.ContactRevision(ctx, t, int64(res.ID))),
		CustomFields: siteapi.NewOptNilJsonObject(siteapi.JsonObject{"plan": []byte(`"platinum"`)}),
	}, siteapi.SiteContactsUpdateParams{WorkspaceId: fixtures.AcmePublicID, ID: res.ID})
	require.NoError(t, err)
	upd := updated
	assert.JSONEq(t, `"platinum"`, string(upd.CustomFields.Value["plan"]))
}

func TestSiteEventsListFiltersByContact(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()

	all, err := c.SiteEventsList(ctx, siteapi.SiteEventsListParams{WorkspaceId: fixtures.AcmePublicID, PageSize: siteapi.NewOptInt32(100)})
	require.NoError(t, err)
	allPage := all

	res, err := c.SiteEventsList(ctx, siteapi.SiteEventsListParams{
		WorkspaceId: fixtures.AcmePublicID, ContactId: siteapi.NewOptEntityId(idStr(fixtures.ContactAliceID)),
		PageSize: siteapi.NewOptInt32(100),
	})
	require.NoError(t, err)
	page := res
	assert.Less(t, page.TotalItems, allPage.TotalItems, "the contact filter narrows the list")
	want, err := env.DB.Event.Query().Where(event.WorkspaceID(fixtures.AcmeID), event.ContactID(fixtures.ContactAliceID)).IDs(ctx)
	require.NoError(t, err)
	listed := lo.Map(page.Items, func(item siteapi.SiteEventResource, _ int) int64 { return int64(item.ID) })
	assert.ElementsMatch(t, want, listed, "exactly alice's events")
}
