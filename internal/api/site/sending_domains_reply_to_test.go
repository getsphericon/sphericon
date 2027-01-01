package site_test

import (
	"net/http"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

// The default Reply-To of a new domain (ADR 0257) is kept in Email case.
func TestSiteSendingDomainsCreateWithADefaultReplyTo(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteSendingDomainsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeNewSendingDomainForm(gofakeit.New(1))
	form.DefaultReplyTo = siteapi.NewOptNilEmailAddress("Help@Example.com")

	domain, err := john.SiteSendingDomainsCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.NewNilEmailAddress("help@example.com"), domain.DefaultReplyTo)
	stored, err := env.Unscoped.SendingDomain.Get(t.Context(), testhelper.Key(domain.ID))
	require.NoError(t, err)
	assert.Equal(t, new(emailaddress.Address("help@example.com")), stored.DefaultReplyTo)
}

// The default Reply-To of mail.acme.com, help@mail.acme.com in the fixtures, is changed, kept by a
// body that leaves it out, or cleared by null. None of it touches the domain's verification or its key.
func TestSiteSendingDomainsUpdateTheDefaultReplyTo(t *testing.T) {
	cleared := siteapi.OptNilEmailAddress{Set: true, Null: true}
	for name, tc := range map[string]struct {
		sent siteapi.OptNilEmailAddress
		want siteapi.NilEmailAddress
		kept *emailaddress.Address
	}{
		"another address": {siteapi.NewOptNilEmailAddress("team@example.com"), siteapi.NewNilEmailAddress("team@example.com"), new(emailaddress.Address("team@example.com"))},
		"left out":        {siteapi.OptNilEmailAddress{}, siteapi.NewNilEmailAddress("help@mail.acme.com"), new(emailaddress.Address("help@mail.acme.com"))},
		"null":            {cleared, siteapi.NilEmailAddress{Null: true}, nil},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteSendingDomainsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), SendingDomainID: eid(fixtures.SendingDomainVerifiedID)}
			form := &siteapi.UpdateSiteSendingDomainInput{DefaultReplyTo: tc.sent}
			before, err := env.Unscoped.SendingDomain.Get(t.Context(), fixtures.SendingDomainVerifiedID)
			require.NoError(t, err)

			domain, err := john.SiteSendingDomainsUpdate(t.Context(), form, params)

			require.NoError(t, err)
			assert.Equal(t, tc.want, domain.DefaultReplyTo)
			assert.True(t, domain.Verified, "a verified domain stays verified")
			assert.Equal(t, "sphericon", domain.DkimSelector)
			stored, err := env.Unscoped.SendingDomain.Get(t.Context(), fixtures.SendingDomainVerifiedID)
			require.NoError(t, err)
			assert.Equal(t, before.DkimPublicKey, domain.DkimRecord.Value)
			assert.Equal(t, before.DkimPublicKey, stored.DkimPublicKey)
			assert.Equal(t, tc.kept, stored.DefaultReplyTo)
		})
	}
}

// The default Reply-To is one bare address, with no display name.
func TestSiteSendingDomainsRefuseAnInvalidDefaultReplyTo(t *testing.T) {
	for _, typed := range []siteapi.EmailAddress{"not an address", "Help Desk <help@example.com>", "a@example.com, b@example.com"} {
		t.Run(string(typed), func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteSendingDomainsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), SendingDomainID: eid(fixtures.SendingDomainVerifiedID)}
			form := &siteapi.UpdateSiteSendingDomainInput{DefaultReplyTo: siteapi.NewOptNilEmailAddress(typed)}

			_, err := john.SiteSendingDomainsUpdate(t.Context(), form, params)

			refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Contains(t, refused.Fields, "defaultReplyTo")
			stored, err := env.Unscoped.SendingDomain.Get(t.Context(), fixtures.SendingDomainVerifiedID)
			require.NoError(t, err)
			assert.Equal(t, new(emailaddress.Address("help@mail.acme.com")), stored.DefaultReplyTo)
		})
	}
}
