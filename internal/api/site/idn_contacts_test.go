package site_test

import (
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
)

const (
	idnAddress      = "Anna@" + idnDomain
	idnAddressASCII = "anna@" + idnDomainASCII
)

// annas are the Contacts of ContactRecords with either form of Anna's address.
func annas(t *testing.T, env *testhelper.TestEnv) []*ent.Contact {
	t.Helper()
	return env.Unscoped.Contact.Query().Where(contact.WorkspaceID(fixtures.ContactRecordsID), contact.EmailContainsFold("anna@")).AllX(t.Context())
}

// An address typed in its Unicode form is stored in its canonical ASCII form (ADR 0244).
func TestSiteContactsCreateStoresTheCanonicalFormOfTheAddress(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteContactsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeNewContactForm(gofakeit.New(1))
	form.Email = siteapi.NewOptString(idnAddress)

	created, err := john.SiteContactsCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, idnAddressASCII, created.Email)
}

// A CSV row with the ASCII form of an address updates the Contact of that address
// and makes no new Contact (ADR 0244).
func TestSiteContactImportsRunMatchesAContactByTheCanonicalFormOfItsAddress(t *testing.T) {
	env := testhelper.Setup(t)
	rhea := env.SiteActor(t, fixtures.ContactRecordsOwnerRheaEmail)
	imp := readyImport(t, env, fixtures.ContactRecordsOwnerMembershipID, "email,first name\n"+idnAddressASCII+",Anna\n")
	params := siteapi.SiteContactImportsRunParams{WorkspaceID: eid(fixtures.ContactRecordsID), ImportID: eid(imp.Import.ID)}

	_, err := rhea.SiteContactImportsRun(t.Context(), params)

	require.NoError(t, err)
	done := endedImport(t, env, imp)
	assert.Equal(t, 0, done.Import.Created)
	assert.Equal(t, 1, done.Import.Updated)
	written := lo.Map(annas(t, env), func(c *ent.Contact, _ int) []string { return []string{c.Email.String(), lo.FromPtr(c.FirstName)} })
	assert.Equal(t, [][]string{{idnAddressASCII, "Anna"}}, written)
}

// A Suppression recorded for one form of an address holds for a send to either.
func TestSiteSuppressionsCreateHoldsWhicheverFormOfTheAddressIsSentTo(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteSuppressionsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeSuppressionForm(gofakeit.New(1))
	form.Destination = idnAddress

	_, err := john.SiteSuppressionsCreate(t.Context(), form, params)

	require.NoError(t, err)
	ascii := nextSend(t, env, channels.Email, idnAddressASCII, sendingsource.Broadcasts())
	unicode := nextSend(t, env, channels.Email, idnAddress, sendingsource.Broadcasts())
	assert.Equal(t, skipreason.Suppressed, ascii.Reason, "the Suppression holds for the ASCII form")
	assert.Equal(t, skipreason.Suppressed, unicode.Reason, "and for the Unicode form")
}

// eitherForm are the two ways to write the one address.
var eitherForm = map[string]string{"Unicode": idnAddress, "ASCII": idnAddressASCII}

// The Privacy request lookup finds a Contact by either form of its address.
func TestSitePrivacyLookupsCreateFindsAContactByEitherFormOfItsAddress(t *testing.T) {
	for name, address := range eitherForm {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			rhea := env.SiteActor(t, fixtures.ContactRecordsOwnerRheaEmail)

			held := lookup(t, rhea, eid(fixtures.ContactRecordsID), address)

			assert.True(t, held.ContactHeld)
		})
	}
}

// An Erasure finds a Contact by either form of its address.
func TestSitePrivacyErasuresCreateErasesAContactByEitherFormOfItsAddress(t *testing.T) {
	for name, address := range eitherForm {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			rhea := env.SiteActor(t, fixtures.ContactRecordsOwnerRheaEmail)
			params := siteapi.SitePrivacyErasuresCreateParams{WorkspaceID: eid(fixtures.ContactRecordsID)}
			form := &siteapi.SitePrivacyErasureInput{Address: address}

			err := rhea.SitePrivacyErasuresCreate(t.Context(), form, params)

			require.NoError(t, err)
			left := annas(t, env)
			assert.Empty(t, left)
		})
	}
}
