package segments_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/segments"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// idsOf is the ids of Contacts, in their order.
func idsOf(cs []*ent.Contact) []int64 {
	return lo.Map(cs, func(c *ent.Contact, _ int) int64 { return c.ID })
}

// makePro makes a Contact of Acme a member of the Pro plan Segment.
func makePro(t *testing.T, env *testhelper.TestEnv, id int64) {
	t.Helper()
	// test writes: the member added between two pages is the writer the keyset cursor is read against
	err := scoped.New(env.DB, fixtures.AcmeID).Contact().UpdateOneID(id).
		SetCustomFields(map[string]any{"plan": "pro"}).Exec(t.Context())
	require.NoError(t, err)
}

// readMembers reads the Contacts of in a page of two at a time, calling between runs after each
// page but the last, and returns what every page held.
func readMembers(t *testing.T, m *segments.Module, ws *scoped.Scoped, in segments.MembersInput, between func()) []int64 {
	t.Helper()
	pages, err := m.Members(t.Context(), ws, in)
	require.NoError(t, err)
	var read []int64
	for items, err := range pages {
		require.NoError(t, err)
		read = append(read, idsOf(items)...)
		if between != nil {
			between()
		}
	}
	return read
}

// A Segment's members are read by a keyset cursor on the Contact id: each member comes once across
// the pages while members are added, one before the cursor (which offset paging would shift into a
// second read) and one after it (read when the cursor reaches it).
func TestMembersReadsEachMemberOnceWhileMembersAreAdded(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*segments.Module](env)
	ws := scoped.New(env.DB, fixtures.AcmeID)
	segmentID := int64(fixtures.SegmentProPlanID)
	members := readMembers(t, m, ws, segments.MembersInput{SegmentID: &segmentID, PageSize: 1000}, nil)
	require.Subset(t, members, []int64{fixtures.ContactLiamID, fixtures.ContactOptedOutOfWelcomeID, fixtures.ContactExportSubjectID},
		"the fixture's pro-plan Contacts are members")
	// Two named Contacts that are not pro: Alice's id is before the cursor of the first page, Texter's after it.
	earlier, later := int64(fixtures.ContactAliceID), int64(fixtures.ContactTexterID)
	require.NotContains(t, members, earlier)
	require.NotContains(t, members, later)
	require.Less(t, earlier, members[1])
	require.Greater(t, later, members[1])

	added := false
	read := readMembers(t, m, ws, segments.MembersInput{SegmentID: &segmentID, PageSize: 2}, func() {
		if !added {
			added = true
			makePro(t, env, earlier)
			makePro(t, env, later)
		}
	})

	assert.ElementsMatch(t, append(members, later), read)
	assert.IsIncreasing(t, read)
}

// Without a Segment the members are every Contact of the Workspace: Tyrell's seven matrix Contacts
// all come, in id order, across pages of three.
func TestMembersWithoutASegmentReadsEveryContact(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*segments.Module](env)

	read := readMembers(t, m, scoped.New(env.DB, fixtures.TyrellID), segments.MembersInput{PageSize: 3}, nil)

	assert.Subset(t, read, []int64{
		fixtures.TyrellMatrixCleanID, fixtures.TyrellMatrixSuppressedID, fixtures.TyrellMatrixUnsubEverythingID,
		fixtures.TyrellMatrixUnsubBroadcastsID, fixtures.TyrellMatrixUnsubAutomationID, fixtures.TyrellMatrixConfirmedID,
		fixtures.TyrellMatrixConfirmedSuppressedID,
	})
	assert.IsIncreasing(t, read)
}

// An unknown Segment is ErrNotFound, before any page.
func TestMembersOfAnUnknownSegmentIsNotFound(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*segments.Module](env)
	missing := int64(999999)

	_, err := m.Members(t.Context(), scoped.New(env.DB, fixtures.AcmeID), segments.MembersInput{SegmentID: &missing, PageSize: 10})

	require.ErrorIs(t, err, segments.ErrNotFound)
}

// The count of a version is of what Members reads for it, so a version the Segment has none of is refused
// and never counted as the latest.
func TestCountMembersOfAVersionTheSegmentLacksIsNotFound(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*segments.Module](env)
	segmentID, missing := int64(fixtures.SegmentProPlanID), int64(1<<40)

	_, err := m.CountMembers(t.Context(), scoped.New(env.DB, fixtures.AcmeID), segments.MembersInput{SegmentID: &segmentID, Version: &missing})
	require.ErrorIs(t, err, segments.ErrVersionNotFound)
}
