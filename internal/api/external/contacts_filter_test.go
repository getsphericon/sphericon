package external_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// contactsBy is the ids of the Contacts c lists by filter, at most a hundred.
func contactsBy(t *testing.T, c *externalapi.Client, filter externalapi.ContactsListParams) []externalapi.EntityID {
	t.Helper()
	filter.PageSize = externalapi.NewOptInt32(100)
	page, err := c.ContactsList(t.Context(), filter)
	require.NoError(t, err)
	return lo.Map(page.Items, func(it externalapi.ContactResource, _ int) externalapi.EntityID { return it.ID })
}

// A list of a Segment's Contacts is the console's list of the same Segment, and another filter
// narrows it further. An unknown Segment, and one of another Workspace, are not found.
func TestExternalContactsListKeepsTheContactsOfASegment(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsRead)
	pro := externalapi.NewOptEntityID(entityIDString(fixtures.SegmentProPlanID))
	console, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteSegmentContactsList(t.Context(), siteapi.SiteSegmentContactsListParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), SegmentID: testhelper.EID[siteapi.EntityID](fixtures.SegmentProPlanID),
		PageSize: siteapi.NewOptInt32(100),
	})
	require.NoError(t, err)

	members := contactsBy(t, c, externalapi.ContactsListParams{SegmentID: pro})
	nobody := contactsBy(t, c, externalapi.ContactsListParams{SegmentID: pro, CreatedAfter: externalapi.NewOptTimestamp(externalapi.Timestamp(time.Now().Add(time.Hour)))})
	_, foreign := c.ContactsList(t.Context(), externalapi.ContactsListParams{SegmentID: externalapi.NewOptEntityID(entityIDString(fixtures.SegmentAllContactsGlobexID))})

	shown := lo.Map(console.Items, func(it siteapi.SiteContactResource, _ int) externalapi.EntityID { return externalapi.EntityID(it.ID) })
	assert.Equal(t, shown, members)
	assert.Contains(t, members, entityIDString(fixtures.ContactLiamID))
	assert.Empty(t, nobody)
	testhelper.ExternalRefusal(t, foreign, http.StatusNotFound)
}

// SxCursor's Contact A is the only one that carries its Tag B; the name matches whatever its case.
func TestExternalContactsListKeepsTheContactsOfATag(t *testing.T) {
	env := testhelper.Setup(t)
	c := sxCursor(t, env, apitokens.ScopeContactsRead)

	tagged := contactsBy(t, c, externalapi.ContactsListParams{Tag: externalapi.NewOptString("SxCursor-B")})
	unknown := contactsBy(t, c, externalapi.ContactsListParams{Tag: externalapi.NewOptString("no such tag")})

	assert.Equal(t, []externalapi.EntityID{entityIDString(fixtures.SxCursorContactAID)}, tagged)
	assert.Empty(t, unknown)
}

// A Contact written since is in the list of the changed ones, one created since in the list of the new
// ones too; a Contact nobody touched is in neither.
func TestExternalContactsListKeepsTheContactsCreatedOrChangedSince(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsRead, apitokens.ScopeContactsWrite)
	since := externalapi.NewOptTimestamp(externalapi.Timestamp(time.Now().Add(-time.Minute)))
	read, err := c.ContactsGet(t.Context(), externalapi.ContactsGetParams{ContactID: entityIDString(fixtures.ContactAliceID)})
	require.NoError(t, err)
	// test writes: the changed Contact is what the filter under test must find
	_, err = c.ContactsUpdate(t.Context(), &externalapi.UpdateContactInput{City: externalapi.NewOptNilContactCity("Lisbon")},
		externalapi.ContactsUpdateParams{ContactID: entityIDString(fixtures.ContactAliceID), IfMatch: read.ETag})
	require.NoError(t, err)
	// test writes: the new Contact is what the filter under test must find
	made, err := c.ContactsCreate(t.Context(), &externalapi.CreateContactInput{Email: externalapi.NewOptNilEmailAddress("since@example.com")}, externalapi.ContactsCreateParams{})
	require.NoError(t, err)

	changed := contactsBy(t, c, externalapi.ContactsListParams{UpdatedAfter: since})
	created := contactsBy(t, c, externalapi.ContactsListParams{CreatedAfter: since})

	assert.Equal(t, []externalapi.EntityID{entityIDString(fixtures.ContactAliceID), made.Response.ID}, changed)
	assert.Equal(t, []externalapi.EntityID{made.Response.ID}, created)
}
