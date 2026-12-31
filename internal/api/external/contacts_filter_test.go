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

// A list of a Segment's Contacts is the frontend's list of the same Segment, and another filter
// narrows it further. An unknown Segment, and one of another Workspace, are not found.
func TestExternalContactsListKeepsTheContactsOfASegment(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsRead, apitokens.ScopeSegmentsRead)
	pro := externalapi.NewOptEntityID(entityIDString(fixtures.SegmentProPlanID))
	frontend, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteSegmentContactsList(t.Context(), siteapi.SiteSegmentContactsListParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), SegmentID: testhelper.EID[siteapi.EntityID](fixtures.SegmentProPlanID),
		PageSize: siteapi.NewOptInt32(100),
	})
	require.NoError(t, err)

	members := contactsBy(t, c, externalapi.ContactsListParams{SegmentID: pro})
	nobody := contactsBy(t, c, externalapi.ContactsListParams{SegmentID: pro, CreatedAfter: externalapi.NewOptTimestamp(externalapi.Timestamp(time.Now().Add(time.Hour)))})
	_, foreign := c.ContactsList(t.Context(), externalapi.ContactsListParams{SegmentID: externalapi.NewOptEntityID(entityIDString(fixtures.SegmentAllContactsGlobexID))})

	shown := lo.Map(frontend.Items, func(it siteapi.SiteContactResource, _ int) externalapi.EntityID { return externalapi.EntityID(it.ID) })
	assert.Equal(t, shown, members)
	assert.Contains(t, members, entityIDString(fixtures.ContactLiamID))
	assert.Empty(t, nobody)
	testhelper.ExternalRefusal(t, foreign, http.StatusNotFound)
}

// Who is in a Segment is read by a token that reads Segments.
func TestExternalContactsListOfASegmentTakesTheScopeOfSegments(t *testing.T) {
	env := testhelper.Setup(t)

	_, err := env.ExternalScoped(t, apitokens.ScopeContactsRead).ContactsList(t.Context(),
		externalapi.ContactsListParams{SegmentID: externalapi.NewOptEntityID(entityIDString(fixtures.SegmentProPlanID))})

	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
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

// Fixtures: Liam was created two days ago and Emma four, both changed yesterday; Noah was created six
// days ago and never changed.
func TestExternalContactsListKeepsTheContactsCreatedOrChangedSince(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsRead)
	since := func(ago time.Duration) externalapi.OptTimestamp {
		return externalapi.NewOptTimestamp(externalapi.Timestamp(time.Now().Add(-ago)))
	}

	created := contactsBy(t, c, externalapi.ContactsListParams{CreatedAfter: since(3 * 24 * time.Hour)})
	changed := contactsBy(t, c, externalapi.ContactsListParams{UpdatedAfter: since(36 * time.Hour)})

	assert.Equal(t, []externalapi.EntityID{entityIDString(fixtures.ContactLiamID)}, created)
	assert.Equal(t, []externalapi.EntityID{entityIDString(fixtures.ContactLiamID), entityIDString(fixtures.ContactEmmaID)}, changed)
}
