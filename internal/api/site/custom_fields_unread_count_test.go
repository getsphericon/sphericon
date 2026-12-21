package site_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The retype count (ADR 0247) is how many Contacts hold a stored value a candidate type does not
// read, by the reading of a Custom field's own type: a missing key and a JSON null are no value
// and are not counted.
//
// Wonka's score is 10, 9.5, -2.5 and 1.0 (numbers), "10", true, [10], null (Null) or missing (None,
// Offset): seven values. Its seen_at is a string in an ISO form for seven Contacts, "soon" for
// Text and "2026-01-01 00:00:00" (a space, no ISO form) for Null: nine values, None has none.
func TestTheRetypeCountIsTheContactsWhoseValueTheCandidateTypeDoesNotRead(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.WonkaOwnerWillyEmail)
	count := func(field int64, candidate siteapi.CustomFieldType) int32 {
		res, err := c.SiteCustomFieldsUnreadCount(t.Context(), siteapi.SiteCustomFieldsUnreadCountParams{
			WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.WonkaID), CustomFieldId: testhelper.EID[siteapi.EntityId](field), Type: candidate,
		})
		require.NoError(t, err)
		return res.Count
	}

	assert.Equal(t, int32(3), count(fixtures.CustomFieldWonkaScoreID, siteapi.CustomFieldTypeNumber), "the string, the boolean and the list")
	assert.Equal(t, int32(6), count(fixtures.CustomFieldWonkaScoreID, siteapi.CustomFieldTypeBool), "all but the boolean")
	assert.Equal(t, int32(6), count(fixtures.CustomFieldWonkaScoreID, siteapi.CustomFieldTypeString), "all but the string")
	assert.Equal(t, int32(7), count(fixtures.CustomFieldWonkaScoreID, siteapi.CustomFieldTypeDatetime), "no value is a date")
	assert.Equal(t, int32(9), count(fixtures.CustomFieldWonkaSeenAtID, siteapi.CustomFieldTypeNumber), "every string")
	assert.Equal(t, int32(0), count(fixtures.CustomFieldWonkaSeenAtID, siteapi.CustomFieldTypeString), "every string is read")
	assert.Equal(t, int32(2), count(fixtures.CustomFieldWonkaSeenAtID, siteapi.CustomFieldTypeDatetime), "soon, and a date with a space")
}
