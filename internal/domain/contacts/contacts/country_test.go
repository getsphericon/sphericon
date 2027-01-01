package contacts_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/createdvia"
)

// The module reads a country as an ISO 3166-1 alpha-2 code on every write, whatever door it comes
// through: a lower-case or padded code is stored upper case, anything else is refused on the
// country field instead of reaching the database's check.
func TestEveryWriteReadsTheCountryAsAnISOCode(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*contacts.Module](env)
	ctx := t.Context()
	s := scoped.New(env.DB, fixtures.AcmeID)

	// test writes: Create is the write whose country the module reads
	c, err := m.Create(ctx, s, createdvia.Manual, contacts.CreateInput{Email: new("country@example.com"), Country: new(" de ")})
	require.NoError(t, err)
	assert.Equal(t, "DE", *c.Contact.Country)

	for name, write := range map[string]func() error{
		"create": func() error {
			// test writes: the refused Create is the operation under test
			_, err := m.Create(ctx, s, createdvia.Manual, contacts.CreateInput{Email: new("usa@example.com"), Country: new("usa")})
			return err
		},
		"update": func() error {
			_, err := m.Update(ctx, s, fixtures.ContactAliceID, contacts.UpdateInput{Origin: createdvia.Manual, Revision: new(testhelper.ContactRevisionIn(ctx, t, s, fixtures.ContactAliceID)), Country: patch.Set("U5")})
			return err
		},
	} {
		t.Run(name, func(t *testing.T) {
			err := write()
			var refusal *validation.RefusalError
			require.ErrorAs(t, err, &refusal)
			assert.Equal(t, "country", refusal.Field())
		})
	}
}
