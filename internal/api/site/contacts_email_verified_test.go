package site_test

import (
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The Contact's page reads how and when the address was verified (ADR 0428), and an edit of the other
// fields leaves that as it is.
func TestSiteContactsUpdateKeepsHowTheAddressWasVerified(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteContactsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), ContactID: eid(fixtures.ContactExportSubjectID)}
	form := fakeContactForm(gofakeit.New(1))
	form.Email = fixtures.ContactExportSubjectEmail

	contact, err := john.SiteContactsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.EmailVerifiedViaServer, contact.EmailVerification.Value.Via)
	assert.Equal(t, time.Date(2026, time.February, 2, 0, 0, 0, 0, time.UTC), time.Time(contact.EmailVerification.Value.VerifiedAt).UTC())
}

func TestSiteContactsUpdateLeavesANewAddressNotVerified(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteContactsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), ContactID: eid(fixtures.ContactExportSubjectID)}
	form := fakeContactForm(gofakeit.New(1))

	contact, err := john.SiteContactsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, form.Email, contact.Email)
	assert.True(t, contact.EmailVerification.Null)
}

func TestSiteContactsCreateLeavesTheAddressNotVerified(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteContactsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeNewContactForm(gofakeit.New(1))

	contact, err := john.SiteContactsCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.True(t, contact.EmailVerification.Null)
}
