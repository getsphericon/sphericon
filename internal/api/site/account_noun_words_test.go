package site_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A Provider that names no word for its accounts gets the app's, in the Instance's language.
func TestAProviderWithNoAccountNounGetsTheCatalogsInTheInstancesLanguage(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithLocale(t, "es"))
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteConnectionsCatalogParams{WorkspaceID: eid(fixtures.AcmeID)}

	catalog, err := john.SiteConnectionsCatalog(t.Context(), params)

	require.NoError(t, err)
	nouns := lo.Map(catalog, func(entry siteapi.SiteProviderCatalogEntry, _ int) string { return entry.AccountNoun })
	plurals := lo.Map(catalog, func(entry siteapi.SiteProviderCatalogEntry, _ int) string { return entry.AccountNounPlural })
	noun := i18n.TIn(i18n.Spanish, i18n.ReasonsProviderAccount, nil)
	plural := i18n.TIn(i18n.Spanish, i18n.ReasonsProviderAccounts, nil)
	assert.Contains(t, nouns, noun)
	assert.NotContains(t, nouns, "account")
	assert.Contains(t, plurals, plural)
}
