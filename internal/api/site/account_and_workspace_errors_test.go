package site_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/event"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The site API reads the custom fields the external API writes; it writes none itself (ADR 0203).
func TestSiteContactsReadTheCustomFieldsTheAPIWrites(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	api := env.ExternalAnchor(t)
	ctx := t.Context()

	// ContactLiam holds the custom field "plan" set to "pro" in the fixtures.
	params := siteapi.SiteContactsGetParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: siteapi.EntityId(idStr(fixtures.ContactLiamID))}
	res, err := c.SiteContactsGet(ctx, params)
	require.NoError(t, err)
	assert.JSONEq(t, `"pro"`, string(res.CustomFields.Value["plan"]))

	// test writes: the external API's update is the write the site API's read is compared before and after: the new value
	_, err = api.ContactsUpdate(ctx, &externalapi.UpdateContactInput{
		CustomFields: externalapi.NewOptNilJsonObject(externalapi.JsonObject{"plan": []byte(`"platinum"`)}),
	}, externalapi.ContactsUpdateParams{ID: externalapi.EntityId(idStr(fixtures.ContactLiamID)), IfMatch: testhelper.ETag(int64(res.Revision))})
	require.NoError(t, err)
	upd, err := c.SiteContactsGet(ctx, params)
	require.NoError(t, err)
	assert.JSONEq(t, `"platinum"`, string(upd.CustomFields.Value["plan"]))
}

func TestSiteEventsListFiltersByContact(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()

	all, err := c.SiteEventsList(ctx, siteapi.SiteEventsListParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), PageSize: siteapi.NewOptInt32(100)})
	require.NoError(t, err)
	allPage := all

	res, err := c.SiteEventsList(ctx, siteapi.SiteEventsListParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ContactId: siteapi.NewOptEntityId(idStr(fixtures.ContactAliceID)),
		PageSize: siteapi.NewOptInt32(100),
	})
	require.NoError(t, err)
	page := res
	assert.Less(t, page.TotalItems, allPage.TotalItems, "the contact filter narrows the list")
	want, err := env.Unscoped.Event.Query().Where(event.WorkspaceID(fixtures.AcmeID), event.ContactID(fixtures.ContactAliceID)).IDs(ctx)
	require.NoError(t, err)
	listed := lo.Map(page.Items, func(item siteapi.SiteEventResource, _ int) int64 { return testhelper.Key(item.ID) })
	assert.ElementsMatch(t, want, listed, "exactly alice's events")
}
