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
)

// A sending domain is stored in its ASCII (punycode) form, the one DNS and DKIM use, without the
// spaces and the final dot it was typed with, and so is its selector.
func TestSiteSendingDomainsCreateNormalizesNames(t *testing.T) {
	for name, tc := range map[string]struct {
		typed, stored string
	}{
		"an internationalized domain":    {"Café.Bücher.de", "xn--caf-dma.xn--bcher-kva.de"},
		"spaces and a dot after the end": {" Mail.Example.COM. ", "mail.example.com"},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteSendingDomainsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
			form := fakeNewSendingDomainForm(gofakeit.New(1))
			form.Domain, form.DkimSelector = tc.typed, siteapi.NewOptString(" sel1 ")

			domain, err := john.SiteSendingDomainsCreate(t.Context(), form, params)

			require.NoError(t, err)
			assert.Equal(t, tc.stored, domain.Domain)
			assert.Equal(t, "sel1", domain.DkimSelector)
			stored, err := env.Unscoped.SendingDomain.Get(t.Context(), testhelper.Key(domain.ID))
			require.NoError(t, err)
			assert.Equal(t, tc.stored, stored.Domain)
			assert.Equal(t, "sel1", stored.DkimSelector)
		})
	}
}

// Names that are not valid registrable domains are refused.
func TestSiteSendingDomainsCreateRefusesWhatIsNoRegistrableDomain(t *testing.T) {
	for _, typed := range []string{
		"not a domain", "localhost", "a..example.com", "192.0.2.1", "-bad.example.com", "exa mple.com", "https://example.com", "under_score.example.com",
	} {
		t.Run(typed, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteSendingDomainsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
			form := fakeNewSendingDomainForm(gofakeit.New(1))
			form.Domain = typed

			_, err := john.SiteSendingDomainsCreate(t.Context(), form, params)

			testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			kept := sendingDomainsOfAcmeNamed(t, env, typed)
			assert.Empty(t, kept)
		})
	}
}
