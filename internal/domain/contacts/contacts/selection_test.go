package contacts_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A link of the CSV export stores its selection as JSON, so each case is read back from it first.
func TestSelectionKeepsNobodyForAnEmptyChoice(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.AcmeID)
	everyone, err := s.Contact().Query().IDs(t.Context())
	require.NoError(t, err)

	for name, tc := range map[string]struct {
		selection contacts.Selection
		want      []int64
	}{
		"no choice":                    {contacts.Selection{}, everyone},
		"a choice of nobody":           {contacts.Selection{ContactIDs: []int64{}}, nil},
		"a choice of one":              {contacts.Selection{ContactIDs: []int64{fixtures.ContactAliceID}}, []int64{fixtures.ContactAliceID}},
		"a choice the filter excludes": {contacts.Selection{ContactIDs: []int64{fixtures.ContactAliceID}, Filter: contacts.Filter{Search: fixtures.ContactBobEmail}}, nil},
	} {
		t.Run(name, func(t *testing.T) {
			stored, err := json.Marshal(tc.selection)
			require.NoError(t, err)
			var read contacts.Selection
			require.NoError(t, json.Unmarshal(stored, &read))

			kept, err := s.Contact().Query().Where(read.Where()...).IDs(t.Context())
			require.NoError(t, err)
			assert.ElementsMatch(t, tc.want, kept)
		})
	}
}
