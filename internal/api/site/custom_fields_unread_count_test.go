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
	for name, tc := range map[string]struct {
		field     int64
		candidate siteapi.CustomFieldType
		want      int32
	}{
		"the score's string, boolean and list are no number": {fixtures.CustomFieldWonkaScoreID, siteapi.CustomFieldTypeNumber, 3},
		"all but the score's boolean are no boolean":         {fixtures.CustomFieldWonkaScoreID, siteapi.CustomFieldTypeBool, 6},
		"all but the score's string are no text":             {fixtures.CustomFieldWonkaScoreID, siteapi.CustomFieldTypeString, 6},
		"no score is a date":                                 {fixtures.CustomFieldWonkaScoreID, siteapi.CustomFieldTypeDatetime, 7},
		"no text is a number":                                {fixtures.CustomFieldWonkaSeenAtID, siteapi.CustomFieldTypeNumber, 9},
		"every text is read as text":                         {fixtures.CustomFieldWonkaSeenAtID, siteapi.CustomFieldTypeString, 0},
		"soon and a date with a space are no date":           {fixtures.CustomFieldWonkaSeenAtID, siteapi.CustomFieldTypeDatetime, 2},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			willy := env.SiteActor(t, fixtures.WonkaOwnerWillyEmail)
			params := siteapi.SiteCustomFieldsUnreadCountParams{WorkspaceID: eid(fixtures.WonkaID), CustomFieldID: eid(tc.field), Type: tc.candidate}

			unread, err := willy.SiteCustomFieldsUnreadCount(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, tc.want, unread.Count)
		})
	}
}
