package external_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/contact"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/contactsource"
)

func TestContactsCreatedThroughTheExternalAPICarryTheAPISource(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)
	ctx := t.Context()

	_, err := c.ContactsCreate(ctx, &externalapi.CreateContactInput{Email: externalapi.NewOptNilEmailAddress("source-single@example.com")}, externalapi.ContactsCreateParams{})
	require.NoError(t, err)
	_, err = c.ContactsBatchUpsert(ctx, &externalapi.UpsertContactsInput{
		Contacts: []externalapi.UpsertContactInput{{Email: externalapi.NewOptNilEmailAddress("source-batch@example.com")}},
	}, externalapi.ContactsBatchUpsertParams{})
	require.NoError(t, err)

	single, err := env.Unscoped.Contact.Query().Where(contact.Email("source-single@example.com")).Only(ctx)
	require.NoError(t, err)
	batch, err := env.Unscoped.Contact.Query().Where(contact.Email("source-batch@example.com")).Only(ctx)
	require.NoError(t, err)
	assert.Equal(t, contactsource.API, single.Source)
	assert.Equal(t, contactsource.API, batch.Source)
}
