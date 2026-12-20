package site_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/sendingdomain"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestSiteSendingDomainsCRUD(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspaceID := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)

	// Invalid domain is rejected.
	_, err := c.SiteSendingDomainsCreate(ctx, &siteapi.CreateSendingDomainInput{Domain: "not a domain"},
		siteapi.SiteSendingDomainsCreateParams{WorkspaceId: workspaceID})
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)

	// Create mints a keypair and returns the DNS records to publish.
	res, err := c.SiteSendingDomainsCreate(ctx, &siteapi.CreateSendingDomainInput{Domain: "Marketing.Example.COM"},
		siteapi.SiteSendingDomainsCreateParams{WorkspaceId: workspaceID})
	require.NoError(t, err)
	assert.Equal(t, "marketing.example.com", res.Domain, "domain is normalized")
	assert.Equal(t, "sphericon", res.DkimSelector, "selector defaults to sphericon")
	assert.False(t, res.Verified, "a new domain starts unverified")
	assert.Equal(t, "sphericon._domainkey.marketing.example.com", res.DkimRecord.Host)
	assert.Contains(t, res.DkimRecord.Value, "v=DKIM1; k=rsa; p=")
	assert.Equal(t, siteapi.DnsRecordTypeTXT, res.DkimRecord.Type)
	assert.Equal(t, "_dmarc.marketing.example.com", res.DmarcRecord.Host)

	// The private key is never exposed in any JSON field of the resource.
	raw, err := json.Marshal(res)
	require.NoError(t, err)
	assert.NotContains(t, string(raw), "PRIVATE KEY")

	// ...but it is persisted encrypted (never the plaintext PEM) and decryptable.
	id := testhelper.Key(res.ID)
	row, err := env.Unscoped.SendingDomain.Get(ctx, id)
	require.NoError(t, err)
	assert.NotContains(t, row.DkimPrivateKeyEncrypted, "PRIVATE KEY", "stored key must be ciphertext, not PEM")
	assert.NotEmpty(t, row.DkimPrivateKeyEncrypted)

	// Adding the same domain again conflicts.
	_, err = c.SiteSendingDomainsCreate(ctx, &siteapi.CreateSendingDomainInput{Domain: "marketing.example.com"},
		siteapi.SiteSendingDomainsCreateParams{WorkspaceId: workspaceID})
	testhelper.SiteRefusal(t, err, http.StatusConflict)

	// Fetch it back by id.
	gotRes, err := c.SiteSendingDomainsGet(ctx, siteapi.SiteSendingDomainsGetParams{WorkspaceId: workspaceID, SendingDomainId: res.ID})
	require.NoError(t, err)
	assert.Equal(t, res.ID, gotRes.ID)

	// Verify answers once the DKIM check is done (NXDOMAIN stub → stays unverified).
	verRes, err := c.SiteSendingDomainsVerify(ctx, siteapi.SiteSendingDomainsVerifyParams{WorkspaceId: workspaceID, SendingDomainId: res.ID})
	require.NoError(t, err)
	assert.False(t, verRes.Verified)
	assert.False(t, verRes.LastCheckedAt.IsNull())

	// Delete; a fetch by id still opens it, an unknown id is a 404.
	err = c.SiteSendingDomainsDelete(ctx, siteapi.SiteSendingDomainsDeleteParams{WorkspaceId: workspaceID, SendingDomainId: res.ID})
	require.NoError(t, err)

	_, err = c.SiteSendingDomainsGet(ctx, siteapi.SiteSendingDomainsGetParams{WorkspaceId: workspaceID, SendingDomainId: res.ID})
	require.NoError(t, err)

	_, err = c.SiteSendingDomainsGet(ctx, siteapi.SiteSendingDomainsGetParams{WorkspaceId: workspaceID, SendingDomainId: testhelper.EID[siteapi.EntityId](999999)})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

func TestSiteSendingDomainsShowALostVerification(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	res, err := c.SiteSendingDomainsGet(t.Context(), siteapi.SiteSendingDomainsGetParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), SendingDomainId: testhelper.EID[siteapi.EntityId](fixtures.SendingDomainLostID),
	})

	require.NoError(t, err)
	assert.False(t, res.Verified, "a lost verification is not verified")
	assert.False(t, res.VerifiedAt.Null, "when it was verified is shown")
	assert.False(t, res.VerificationLostAt.Null, "when it was lost is shown")
}

func TestSiteSendingDomainsListScopedToWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()

	page, err := c.SiteSendingDomainsList(ctx, siteapi.SiteSendingDomainsListParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	require.NoError(t, err)

	// The list holds Acme's fixture rows, read dynamically (don't hardcode the dataset).
	want, err := env.Unscoped.SendingDomain.Query().Where(sendingdomain.WorkspaceID(fixtures.AcmeID), sendingdomain.DiscardedAtIsNil()).IDs(ctx)
	require.NoError(t, err)
	listed := lo.Map(page.Items, func(d siteapi.SendingDomainResource, _ int) int64 { return testhelper.Key(d.ID) })
	assert.ElementsMatch(t, want, listed)
	for _, item := range page.Items {
		assert.NotEmpty(t, item.Domain)
		assert.Equal(t, "sphericon._domainkey."+item.Domain, item.DkimRecord.Host)
	}
}

func TestSiteSendingDomainsExactMatch(t *testing.T) {
	c := testhelper.Setup(t).SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteSendingDomainsListParams{
		WorkspaceId: acme(),
		Domain:      siteapi.NewOptString("MAIL.ACME.COM"),
	}
	exact, err := c.SiteSendingDomainsList(t.Context(), params)
	require.NoError(t, err)
	assert.Equal(t, []string{"mail.acme.com"}, lo.Map(exact.Items, func(d siteapi.SendingDomainResource, _ int) string { return d.Domain }))

	params.Domain = siteapi.NewOptString("acme.com")
	suffix, err := c.SiteSendingDomainsList(t.Context(), params)
	require.NoError(t, err)
	assert.Empty(t, suffix.Items)
}

func TestSiteSendingDomainsFilterVerificationBeforePaging(t *testing.T) {
	c := testhelper.Setup(t).SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteSendingDomainsListParams{
		WorkspaceId: acme(),
		Search:      siteapi.NewOptString(".ACME.COM"),
		Verified:    siteapi.NewOptBool(true),
		PageSize:    siteapi.NewOptInt32(1),
		Page:        siteapi.NewOptInt32(1),
	}
	verified, err := c.SiteSendingDomainsList(t.Context(), params)
	require.NoError(t, err)
	assert.EqualValues(t, 1, verified.TotalItems)
	assert.Equal(t, []string{"mail.acme.com"}, lo.Map(verified.Items, func(d siteapi.SendingDomainResource, _ int) string { return d.Domain }))

	params.Verified = siteapi.NewOptBool(false)
	params.Page = siteapi.NewOptInt32(3)
	unverified, err := c.SiteSendingDomainsList(t.Context(), params)
	require.NoError(t, err)
	assert.EqualValues(t, 3, unverified.TotalItems)
	assert.Equal(t, []string{"lost.acme.com"}, lo.Map(unverified.Items, func(d siteapi.SendingDomainResource, _ int) string { return d.Domain }))
}

func TestSiteSendingDomainsRequireMembership(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	// A real, authenticated user with no membership on acme must get 404 — never
	// another tenant's sending domains.
	c := env.SiteActor(t, fixtures.OutsiderOscarEmail)
	_, err := c.SiteSendingDomainsList(ctx, siteapi.SiteSendingDomainsListParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}
