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
func TestTheRetypeCountIsTheContactsWhoseValueTheCandidateTypeDoesNotRead(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	api := env.ExternalAnchor(t)

	// The first value of a key makes the field a number; the rest are shapes it does not read.
	writeFields(t, api, "n1@example.com", map[string]string{"v": `42`})
	for i, raw := range []string{`42.5`, `"42"`, `true`, `"true"`, `"2026-01-15"`, `"soon"`, `["a"]`, `null`} {
		writeFields(t, api, "n"+string(rune('a'+i))+"@example.com", map[string]string{"v": raw})
	}
	writeFields(t, api, "none@example.com", map[string]string{"other": `1`})

	field := fieldByKey(t, c, testhelper.EID[siteapi.EntityId](fixtures.AcmeID), "v")
	count := func(candidate siteapi.CustomFieldType) int32 {
		res, err := c.SiteCustomFieldsUnreadCount(t.Context(), siteapi.SiteCustomFieldsUnreadCountParams{
			WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: field.ID, Type: candidate,
		})
		require.NoError(t, err)
		return res.Count
	}

	// Stored: 42, 42.5, "42", true, "true", "2026-01-15", "soon", ["a"], null (none), and no key.
	assert.Equal(t, int32(6), count(siteapi.CustomFieldTypeNumber), "all but the two numbers")
	assert.Equal(t, int32(7), count(siteapi.CustomFieldTypeBool), "all but the boolean")
	assert.Equal(t, int32(4), count(siteapi.CustomFieldTypeString), "the two numbers, the boolean and the list")
	assert.Equal(t, int32(7), count(siteapi.CustomFieldTypeDatetime), "all but the date")
}
