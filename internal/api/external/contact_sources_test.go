package external_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The personal data export holds what is kept of where the person came from.
func TestExternalContactsExportHoldsTheSources(t *testing.T) {
	env := testhelper.Setup(t)

	res, err := env.ExternalScoped(t, apitokens.ScopeContactsExport).ContactDataExportsCreate(t.Context(), externalapi.ContactDataExportsCreateParams{ContactID: entityIDString(fixtures.ContactLiamID)})
	require.NoError(t, err)
	doc, _, _ := readExport(t, res)

	assert.Equal(t, "Spring courses", doc.FirstSource.Value.CampaignName.Value)
	assert.Equal(t, externalapi.ContactSourceKindMessage, doc.LastSource.Value.Kind)
}

// A list of Contacts gives the same Sources as one Contact does.
func TestExternalContactsListGivesTheSources(t *testing.T) {
	env := testhelper.Setup(t)

	res, err := env.ExternalScoped(t, apitokens.ScopeContactsRead).ContactsList(t.Context(), externalapi.ContactsListParams{
		PageSize: externalapi.NewOptInt32(100),
	})

	require.NoError(t, err)
	liam, found := lo.Find(res.Items, func(c externalapi.ContactResource) bool {
		return c.ID == testhelper.EID[externalapi.EntityID](fixtures.ContactLiamID)
	})
	require.True(t, found)
	assert.Equal(t, externalapi.ContactSourceKindPaidSocial, liam.FirstSource.Value.Kind)
	assert.Equal(t, externalapi.ContactSourceKindMessage, liam.LastSource.Value.Kind)
}

// A lookup by an address answers the Contact as a read does.
func TestExternalContactLookupGivesTheSources(t *testing.T) {
	env := testhelper.Setup(t)

	res, err := env.ExternalScoped(t, apitokens.ScopeContactsRead).ContactLookupsCreate(t.Context(), &externalapi.LookupContactInput{
		Key: externalapi.ContactAliasKeyEmail, Value: fixtures.ContactLiamEmail,
	})

	require.NoError(t, err)
	assert.Equal(t, "Spring courses", res.Contact.Value.FirstSource.Value.CampaignName.Value)
}
