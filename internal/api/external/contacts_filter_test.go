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
// narrows it further. A Segment of another Workspace is not found.
func TestExternalContactsListKeepsTheContactsOfASegment(t *testing.T) {
	pro := externalapi.NewOptEntityID(entityIDString(fixtures.SegmentProPlanID))
	proMembers := lo.Map([]int64{fixtures.ContactLiamID, fixtures.ContactAvaID, 105, 108, 110, 113, 115, 118, 120, 123, 125, fixtures.ContactOptedOutOfWelcomeID, fixtures.ContactExportSubjectID},
		func(id int64, _ int) externalapi.EntityID { return entityIDString(id) })
	for name, tc := range map[string]struct {
		list func(*testing.T, *testhelper.TestEnv) []externalapi.EntityID
		want []externalapi.EntityID
	}{
		"the API": {func(t *testing.T, env *testhelper.TestEnv) []externalapi.EntityID {
			t.Helper()
			return contactsBy(t, env.ExternalScoped(t, apitokens.ScopeContactsRead, apitokens.ScopeSegmentsRead), externalapi.ContactsListParams{SegmentID: pro})
		}, proMembers},
		"the frontend": {func(t *testing.T, env *testhelper.TestEnv) []externalapi.EntityID {
			t.Helper()
			res, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteSegmentContactsList(t.Context(), siteapi.SiteSegmentContactsListParams{
				WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), SegmentID: testhelper.EID[siteapi.EntityID](fixtures.SegmentProPlanID),
				PageSize: siteapi.NewOptInt32(100),
			})
			require.NoError(t, err)
			return lo.Map(res.Items, func(it siteapi.SiteContactResource, _ int) externalapi.EntityID { return externalapi.EntityID(it.ID) })
		}, proMembers},
		"another filter narrows it": {func(t *testing.T, env *testhelper.TestEnv) []externalapi.EntityID {
			t.Helper()
			return contactsBy(t, env.ExternalScoped(t, apitokens.ScopeContactsRead, apitokens.ScopeSegmentsRead), externalapi.ContactsListParams{
				SegmentID: pro, CreatedAfter: externalapi.NewOptTimestamp(externalapi.Timestamp(time.Now().Add(time.Hour))),
			})
		}, []externalapi.EntityID{}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)

			members := tc.list(t, env)

			assert.Equal(t, tc.want, members)
		})
	}
}

func TestExternalContactsListOfAnotherWorkspacesSegmentIsNotFound(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsRead, apitokens.ScopeSegmentsRead)

	_, err := c.ContactsList(t.Context(), externalapi.ContactsListParams{SegmentID: externalapi.NewOptEntityID(entityIDString(fixtures.SegmentAllContactsGlobexID))})

	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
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
	for name, tc := range map[string]struct {
		tag  string
		want []externalapi.EntityID
	}{
		"its Tag":        {"SxCursor-B", []externalapi.EntityID{entityIDString(fixtures.SxCursorContactAID)}},
		"an unknown Tag": {"no such tag", []externalapi.EntityID{}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := sxCursor(t, env, apitokens.ScopeContactsRead)

			tagged := contactsBy(t, c, externalapi.ContactsListParams{Tag: externalapi.NewOptString(tc.tag)})

			assert.Equal(t, tc.want, tagged)
		})
	}
}

// Fixtures: Liam was created two days ago and Emma four, both changed yesterday; Noah was created six
// days ago and never changed.
func TestExternalContactsListKeepsTheContactsCreatedOrChangedSince(t *testing.T) {
	since := func(ago time.Duration) externalapi.OptTimestamp {
		return externalapi.NewOptTimestamp(externalapi.Timestamp(time.Now().Add(-ago)))
	}
	for name, tc := range map[string]struct {
		filter externalapi.ContactsListParams
		want   []externalapi.EntityID
	}{
		"created": {externalapi.ContactsListParams{CreatedAfter: since(3 * 24 * time.Hour)}, []externalapi.EntityID{entityIDString(fixtures.ContactLiamID)}},
		"changed": {
			externalapi.ContactsListParams{UpdatedAfter: since(36 * time.Hour)},
			[]externalapi.EntityID{entityIDString(fixtures.ContactLiamID), entityIDString(fixtures.ContactEmmaID)},
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.ExternalScoped(t, apitokens.ScopeContactsRead)

			listed := contactsBy(t, c, tc.filter)

			assert.Equal(t, tc.want, listed)
		})
	}
}
