package site_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactimports"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

const (
	idnAddress      = "Anna@" + idnDomain
	idnAddressASCII = "anna@" + idnDomainASCII
)

// createIDNContact creates Acme's Contact of the Unicode form of the address.
func createIDNContact(t *testing.T, c *siteapi.Client) {
	t.Helper()
	// test writes: creating the Contact with the Unicode form of its address is what the callers check: it is stored in ASCII, and the import and the Privacy lookup then match it by either form
	_, err := c.SiteContactsCreate(t.Context(), &siteapi.SiteCreateContactInput{Email: siteapi.NewOptString(idnAddress)},
		siteapi.SiteContactsCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	require.NoError(t, err)
}

// A CSV row with the ASCII form of an address updates the Contact created with its Unicode form
// and makes no new Contact (ADR 0244).
func TestAContactImportMatchesAContactByTheCanonicalFormOfItsAddress(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	createIDNContact(t, owner)

	imp := uploaded(t, owner, "email,first name\n"+idnAddressASCII+",Anna\n")
	ws := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)
	_, err := saveMapping(t, owner, imp, mappingInput(t, imp))
	require.NoError(t, err)
	_, err = owner.SiteContactImportsRun(t.Context(), siteapi.SiteContactImportsRunParams{WorkspaceId: ws, ImportId: imp.ID})
	require.NoError(t, err)
	// Only the import's job: creating the first Contact queued webhook deliveries no test worker serves.
	env.PerformEnqueuedJobs(t, contactimports.RunArgs{})
	done, err := owner.SiteContactImportsGet(t.Context(), siteapi.SiteContactImportsGetParams{WorkspaceId: ws, ImportId: imp.ID})
	require.NoError(t, err)

	assert.Equal(t, siteapi.ContactImportCounts{Processed: 1, Updated: 1}, done.Counts)
	rows, err := env.Unscoped.Contact.Query().Where(contact.WorkspaceID(fixtures.AcmeID), contact.EmailContains("anna@")).All(t.Context())
	require.NoError(t, err)
	emails := lo.Map(rows, func(c *ent.Contact, _ int) string { return c.Email.String() })
	firstNames := lo.Map(rows, func(c *ent.Contact, _ int) string { return lo.FromPtr(c.FirstName) })
	assert.Equal(t, []string{idnAddressASCII}, emails)
	assert.Equal(t, []string{"Anna"}, firstNames)
}

// An opt-out and a Suppression recorded for one form of an address hold for a send to the other.
func TestAnOptOutAndASuppressionHoldWhicheverFormOfTheAddressIsSentTo(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	ws := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)
	check := func(destination string) bool {
		verdict, err := eligibility.New().Check(ctx, env.DB.Scoped(fixtures.AcmeID), eligibility.CheckInput{Channel: channels.Email, Destination: destination, Mode: eligibility.Marketing(sendingsource.Broadcasts())})
		require.NoError(t, err)
		return verdict.Eligible
	}
	require.True(t, check(idnAddressASCII))

	_, err := owner.SiteSuppressionsCreate(ctx, &siteapi.SiteCreateSuppressionInput{Destination: idnAddress}, siteapi.SiteSuppressionsCreateParams{WorkspaceId: ws})
	require.NoError(t, err)

	assert.False(t, check(idnAddressASCII), "the Suppression holds for the ASCII form")
	assert.False(t, check(idnAddress), "and for the Unicode form")
}

// The Privacy request lookup and an Erasure find a Contact by either form of its address.
func TestThePrivacyLookupAndErasureFindAContactByEitherFormOfItsAddress(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ws := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)
	createIDNContact(t, owner)

	for _, form := range []string{idnAddress, idnAddressASCII} {
		held := lookup(t, owner, ws, form)
		assert.True(t, held.ContactHeld, form)
	}
	err := eraseByEmail(t, owner, ws, idnAddressASCII)
	require.NoError(t, err)

	still, err := env.Unscoped.Contact.Query().Where(contact.WorkspaceID(fixtures.AcmeID), contact.EmailContains("anna@")).Exist(t.Context())
	require.NoError(t, err)
	assert.False(t, still)

	createIDNContact(t, owner)
	err = eraseByEmail(t, owner, ws, idnAddress)
	require.NoError(t, err)
	still, err = env.Unscoped.Contact.Query().Where(contact.WorkspaceID(fixtures.AcmeID), contact.EmailContains("anna@")).Exist(t.Context())
	require.NoError(t, err)
	assert.False(t, still)
}
