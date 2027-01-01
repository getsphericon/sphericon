package external_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/trackingdomain"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// acmeTrackingHosts are the hosts of Acme's Tracking domains as stored.
func acmeTrackingHosts(t *testing.T, env *testhelper.TestEnv) []string {
	t.Helper()
	domains, err := env.Unscoped.TrackingDomain.Query().Where(trackingdomain.WorkspaceID(fixtures.AcmeID)).All(t.Context())
	require.NoError(t, err)
	return lo.Map(domains, func(d *ent.TrackingDomain, _ int) string { return d.Host })
}

// A token creates the Workspace's Tracking domain (ADR 0071), with the CNAME to publish at the
// Instance's edge host. Acme's host does not serve yet, so the new one replaces it at once.
func TestExternalTrackingDomainsCreate(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeTrackingDomainsWrite)
	form := &externalapi.SetTrackingDomainInput{Host: "links.acme.com"}

	created, err := c.TrackingDomainsCreate(t.Context(), form, externalapi.TrackingDomainsCreateParams{})

	require.NoError(t, err)
	domain := created.Response
	assert.Equal(t, externalapi.TrackingDomainRotationStateCurrent, domain.RotationState)
	assert.Equal(t, externalapi.TrackingDomainServingStatePending, domain.ServingState)
	assert.Equal(t, externalapi.CnameRecordTypeCNAME, domain.Record.Type)
	assert.Equal(t, testhelper.TrackingCNAMETarget, domain.Record.Target)
	assert.Equal(t, externalapi.DNSRecordTypeTXT, domain.OwnershipRecord.Type)
	assert.Equal(t, "_sphericon-tracking.links.acme.com", domain.OwnershipRecord.Host)
	assert.Regexp(t, `^sphericon-tracking=[a-z2-7]{32}$`, domain.OwnershipRecord.Value, "a token of its own, made with the row")
	hosts := acmeTrackingHosts(t, env)
	assert.Equal(t, []string{"links.acme.com"}, hosts)
	stored, err := env.Unscoped.TrackingDomain.Get(t.Context(), testhelper.Key(domain.ID))
	require.NoError(t, err)
	assert.Equal(t, "links.acme.com", stored.Host)
	assert.Equal(t, "sphericon-tracking="+stored.OwnershipToken, domain.OwnershipRecord.Value)
}

func TestExternalTrackingDomainsList(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeTrackingDomainsRead)

	list, err := c.TrackingDomainsList(t.Context())

	require.NoError(t, err)
	hosts := lo.Map(list.Items, func(d externalapi.TrackingDomainResource, _ int) string { return d.Host })
	assert.Equal(t, []string{fixtures.TrackingDomainAcmeHost}, hosts)
}

func TestExternalTrackingDomainsGet(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeTrackingDomainsRead)
	params := externalapi.TrackingDomainsGetParams{TrackingDomainID: entityIDString(fixtures.TrackingDomainAcmeID)}

	domain, err := c.TrackingDomainsGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, fixtures.TrackingDomainAcmeHost, domain.Host)
}

// A verification runs the live check: the test DNS publishes nothing for the host.
func TestExternalTrackingDomainsVerify(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeTrackingDomainsWrite)
	params := externalapi.TrackingDomainsVerifyParams{TrackingDomainID: entityIDString(fixtures.TrackingDomainAcmeID)}

	domain, err := c.TrackingDomainsVerify(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, externalapi.TrackingDomainServingStatePending, domain.ServingState)
	stored, err := env.Unscoped.TrackingDomain.Get(t.Context(), fixtures.TrackingDomainAcmeID)
	require.NoError(t, err)
	assert.NotNil(t, stored.CheckedAt, "the live check ran")
}

func TestExternalTrackingDomainsRemove(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeTrackingDomainsWrite)
	params := externalapi.TrackingDomainsRemoveParams{TrackingDomainID: entityIDString(fixtures.TrackingDomainAcmeID)}

	err := c.TrackingDomainsRemove(t.Context(), params)

	require.NoError(t, err)
	hosts := acmeTrackingHosts(t, env)
	assert.Empty(t, hosts)
}
