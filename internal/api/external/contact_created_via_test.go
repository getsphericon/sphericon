package external_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/contact"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/createdvia"
)

func TestContactsCreatedThroughTheExternalAPICarryTheAPISource(t *testing.T) {
	for name, create := range map[string]func(*testing.T, *externalapi.Client, externalapi.EmailAddress) error{
		"one create": func(t *testing.T, c *externalapi.Client, address externalapi.EmailAddress) error {
			t.Helper()
			_, err := c.ContactsCreate(t.Context(), &externalapi.CreateContactInput{Email: externalapi.NewOptNilEmailAddress(address)}, externalapi.ContactsCreateParams{})
			return err
		},
		"a batch upsert": func(t *testing.T, c *externalapi.Client, address externalapi.EmailAddress) error {
			t.Helper()
			_, err := c.ContactsBatchUpsert(t.Context(), &externalapi.UpsertContactsInput{
				Contacts: []externalapi.UpsertContactInput{{Email: externalapi.NewOptNilEmailAddress(address)}},
			}, externalapi.ContactsBatchUpsertParams{})
			return err
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)

			err := create(t, c, "source@example.com")

			require.NoError(t, err)
			stored, err := env.Unscoped.Contact.Query().Where(contact.Email("source@example.com")).Only(t.Context())
			require.NoError(t, err)
			assert.Equal(t, createdvia.API, stored.CreatedVia)
		})
	}
}
