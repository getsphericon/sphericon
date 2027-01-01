package site_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/sendingdomain"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

// sendingDomainNames are the domains of items, in their order.
func sendingDomainNames(items []siteapi.SendingDomainResource) []string {
	return lo.Map(items, func(d siteapi.SendingDomainResource, _ int) string { return d.Domain })
}

// sendingDomainsOfAcmeNamed are the ids of Acme's Sending domains of the name, whatever its case.
func sendingDomainsOfAcmeNamed(t *testing.T, env *testhelper.TestEnv, name string) []int64 {
	t.Helper()
	ids, err := env.Unscoped.SendingDomain.Query().
		Where(sendingdomain.WorkspaceID(fixtures.AcmeID), sendingdomain.DomainEqualFold(name)).IDs(t.Context())
	require.NoError(t, err)
	return ids
}

// Adding a Sending domain mints a key pair and answers with the DNS records to publish.
func TestSiteSendingDomainsCreate(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteSendingDomainsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := &siteapi.CreateSendingDomainInput{Domain: "Marketing.Example.COM"}

	domain, err := john.SiteSendingDomainsCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, "marketing.example.com", domain.Domain)
	assert.Equal(t, "sphericon", domain.DkimSelector)
	assert.True(t, domain.DefaultReplyTo.Null, "none unless set")
	assert.False(t, domain.Verified, "a new domain starts unverified")
	assert.Equal(t, siteapi.DNSRecordTypeTXT, domain.DkimRecord.Type)
	assert.Equal(t, "sphericon._domainkey.marketing.example.com", domain.DkimRecord.Host)
	assert.Contains(t, domain.DkimRecord.Value, "v=DKIM1; k=rsa; p=")
	assert.Equal(t, "_dmarc.marketing.example.com", domain.DmarcRecord.Host)
	stored, err := env.Unscoped.SendingDomain.Get(t.Context(), testhelper.Key(domain.ID))
	require.NoError(t, err)
	assert.Equal(t, int64(fixtures.AcmeID), stored.WorkspaceID)
	assert.Equal(t, "marketing.example.com", stored.Domain)
	assert.Equal(t, "sphericon", stored.DkimSelector)
}

// The private key of a Sending domain is stored sealed and is in no field of the response.
func TestSiteSendingDomainsKeepThePrivateKeySealed(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteSendingDomainsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeNewSendingDomainForm(gofakeit.New(1))

	domain, err := john.SiteSendingDomainsCreate(t.Context(), form, params)

	require.NoError(t, err)
	answered, err := json.Marshal(domain)
	require.NoError(t, err)
	assert.NotContains(t, string(answered), "PRIVATE KEY")
	stored, err := env.Unscoped.SendingDomain.Get(t.Context(), testhelper.Key(domain.ID))
	require.NoError(t, err)
	assert.NotContains(t, stored.DkimPrivateKeyEncrypted, "PRIVATE KEY")
	opened, err := env.Cipher.Decrypt(stored.DkimPrivateKeyEncrypted)
	require.NoError(t, err)
	assert.Contains(t, string(opened), "BEGIN PRIVATE KEY")
}

func TestSiteSendingDomainsCreateRefusesADomainTheWorkspaceKeeps(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteSendingDomainsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeNewSendingDomainForm(gofakeit.New(1))
	form.Domain = fixtures.SendingDomainVerifiedDomain

	_, err := john.SiteSendingDomainsCreate(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusConflict)
	kept := sendingDomainsOfAcmeNamed(t, env, form.Domain)
	assert.Equal(t, []int64{fixtures.SendingDomainVerifiedID}, kept)
}

func TestSiteSendingDomainsShowALostVerification(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteSendingDomainsGetParams{WorkspaceID: eid(fixtures.AcmeID), SendingDomainID: eid(fixtures.SendingDomainLostID)}

	domain, err := john.SiteSendingDomainsGet(t.Context(), params)

	require.NoError(t, err)
	assert.False(t, domain.Verified, "a lost verification is not verified")
	assert.False(t, domain.VerifiedAt.Null, "when it was verified is shown")
	assert.False(t, domain.VerificationLostAt.Null, "when it was lost is shown")
}

// The list holds the Workspace's own domains and no deleted one.
func TestSiteSendingDomainsList(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteSendingDomainsListParams{WorkspaceID: eid(fixtures.AcmeID)}

	page, err := john.SiteSendingDomainsList(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, []string{
		fixtures.SendingDomainVerifiedDomain, fixtures.SendingDomainUnverifiedDomain, fixtures.SendingDomainCodebasicsDomain,
		fixtures.SendingDomainLaunchDomain, fixtures.SendingDomainLostDomain,
	}, sendingDomainNames(page.Items))
}

// The domain filter matches the whole name, whatever its case; the search matches a part of it. The
// verification is filtered before the page is cut.
func TestSiteSendingDomainsListFilters(t *testing.T) {
	for name, tc := range map[string]struct {
		params siteapi.SiteSendingDomainsListParams
		names  []string
		total  int32
	}{
		"a domain in any case": {siteapi.SiteSendingDomainsListParams{Domain: siteapi.NewOptString("MAIL.ACME.COM")},
			[]string{"mail.acme.com"}, 1},
		"a suffix of domains": {siteapi.SiteSendingDomainsListParams{Domain: siteapi.NewOptString("acme.com")}, []string{}, 0},
		"the first verified one found": {siteapi.SiteSendingDomainsListParams{Search: siteapi.NewOptString(".ACME.COM"),
			Verified: siteapi.NewOptBool(true), PageSize: siteapi.NewOptInt32(1), Page: siteapi.NewOptInt32(1)}, []string{"mail.acme.com"}, 1},
		"the third unverified one found": {siteapi.SiteSendingDomainsListParams{Search: siteapi.NewOptString(".ACME.COM"),
			Verified: siteapi.NewOptBool(false), PageSize: siteapi.NewOptInt32(1), Page: siteapi.NewOptInt32(3)}, []string{"lost.acme.com"}, 3},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := tc.params
			params.WorkspaceID = eid(fixtures.AcmeID)

			page, err := john.SiteSendingDomainsList(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, tc.names, sendingDomainNames(page.Items))
			assert.Equal(t, tc.total, page.TotalItems)
		})
	}
}

// A signed-in User with no Membership in the Workspace never sees its Sending domains.
func TestSiteSendingDomainsRequireMembership(t *testing.T) {
	env := testhelper.Setup(t)
	oscar := env.SiteActor(t, fixtures.OutsiderOscarEmail)
	params := siteapi.SiteSendingDomainsListParams{WorkspaceID: eid(fixtures.AcmeID)}

	_, err := oscar.SiteSendingDomainsList(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

// Another Workspace's Sending domain is not found through one's own.
func TestSiteSendingDomainsOfAnotherWorkspaceAreNotReachable(t *testing.T) {
	workspace, globex := eid(fixtures.AcmeID), eid(fixtures.SendingDomainGlobexID)
	for name, call := range map[string]func(context.Context, *siteapi.Client) error{
		"read": func(ctx context.Context, john *siteapi.Client) error {
			_, err := john.SiteSendingDomainsGet(ctx, siteapi.SiteSendingDomainsGetParams{WorkspaceID: workspace, SendingDomainID: globex})
			return err
		},
		"verify": func(ctx context.Context, john *siteapi.Client) error {
			// test writes: the refused check is the operation under test
			_, err := john.SiteSendingDomainsVerify(ctx, siteapi.SiteSendingDomainsVerifyParams{WorkspaceID: workspace, SendingDomainID: globex})
			return err
		},
		"update": func(ctx context.Context, john *siteapi.Client) error {
			form := &siteapi.UpdateSiteSendingDomainInput{DefaultReplyTo: siteapi.NewOptNilEmailAddress("steal@example.com")}
			// test writes: the refused edit is the operation under test
			_, err := john.SiteSendingDomainsUpdate(ctx, form, siteapi.SiteSendingDomainsUpdateParams{WorkspaceID: workspace, SendingDomainID: globex})
			return err
		},
		"delete": func(ctx context.Context, john *siteapi.Client) error {
			// test writes: the refused delete is the operation under test
			return john.SiteSendingDomainsDelete(ctx, siteapi.SiteSendingDomainsDeleteParams{WorkspaceID: workspace, SendingDomainID: globex})
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)

			err := call(t.Context(), john)

			testhelper.SiteRefusal(t, err, http.StatusNotFound)
			stored, err := env.Unscoped.SendingDomain.Get(t.Context(), fixtures.SendingDomainGlobexID)
			require.NoError(t, err)
			assert.Equal(t, new(emailaddress.Address("help@mail.globex.test")), stored.DefaultReplyTo)
			assert.Nil(t, stored.DiscardedAt)
		})
	}
}
