package site_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func listTrackingDomains(t *testing.T, c *siteapi.Client, ws siteapi.EntityID) []siteapi.TrackingDomainResource {
	t.Helper()
	list, err := c.SiteTrackingDomainsList(t.Context(), siteapi.SiteTrackingDomainsListParams{WorkspaceID: ws})
	require.NoError(t, err)
	return list
}

// trackingHosts are the hosts of a Tracking domain list, in its order.
func trackingHosts(list []siteapi.TrackingDomainResource) []string {
	return lo.Map(list, func(d siteapi.TrackingDomainResource, _ int) string { return d.Host })
}

func setTrackingDomain(t *testing.T, c *siteapi.Client, ws siteapi.EntityID, host string) (*siteapi.TrackingDomainResource, error) {
	t.Helper()
	// test writes: setting the tracking domain is the operation under test: every caller asserts what it stores or the refusal of the host
	return c.SiteTrackingDomainsCreate(t.Context(), &siteapi.SetTrackingDomainInput{Host: host},
		siteapi.SiteTrackingDomainsCreateParams{WorkspaceID: ws})
}

// Any member reads the Workspace's Tracking domains, current first, each with its CNAME at the
// Instance's edge host.
func TestSiteTrackingDomainsListsThemCurrentFirstWithTheRecordToPublish(t *testing.T) {
	env := testhelper.Setup(t)

	list := listTrackingDomains(t, env.SiteActor(t, fixtures.OwnerJaneEmail), testhelper.EID[siteapi.EntityID](fixtures.GlobexID))
	hosts := trackingHosts(list)
	require.Equal(t, []string{fixtures.TrackingDomainGlobexHost, fixtures.TrackingDomainGlobexReplacementHost}, hosts)
	assert.Equal(t, siteapi.TrackingDomainRotationStateCurrent, list[0].RotationState)
	assert.Equal(t, siteapi.TrackingDomainServingStateDNSVerified, list[0].ServingState)
	assert.True(t, list[0].ServedAt.IsNull())
	assert.Equal(t, siteapi.TrackingDomainRotationStateReplacement, list[1].RotationState)

	rec := list[0].Record
	assert.Equal(t, siteapi.CnameRecordTypeCNAME, rec.Type)
	assert.Equal(t, fixtures.TrackingDomainGlobexHost, rec.Host)
	assert.Equal(t, testhelper.TrackingCNAMETarget, rec.Target)
	own := list[0].OwnershipRecord
	assert.Equal(t, siteapi.DNSRecordTypeTXT, own.Type)
	assert.Equal(t, "_sphericon-tracking."+fixtures.TrackingDomainGlobexHost, own.Host)
	assert.Equal(t, "sphericon-tracking=fixture-"+fixtures.TrackingDomainGlobexHost, own.Value, "the row's own token (ADR 0173)")

	member := listTrackingDomains(t, env.SiteActor(t, fixtures.MemberMaryEmail), testhelper.EID[siteapi.EntityID](fixtures.AcmeID))
	memberHosts := trackingHosts(member)
	require.Equal(t, []string{fixtures.TrackingDomainAcmeHost}, memberHosts, "a member reads them too")
}

// The current host does not serve, so a new one replaces it at once and starts pending.
func TestSiteTrackingDomainsSetReplacesAHostThatDoesNotServe(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	got, err := setTrackingDomain(t, c, testhelper.EID[siteapi.EntityID](fixtures.AcmeID), "Links.Acme.com")
	require.NoError(t, err)
	assert.Equal(t, "links.acme.com", got.Host)
	assert.Equal(t, siteapi.TrackingDomainRotationStateCurrent, got.RotationState)
	assert.Equal(t, siteapi.TrackingDomainServingStatePending, got.ServingState)

	list := listTrackingDomains(t, c, testhelper.EID[siteapi.EntityID](fixtures.AcmeID))
	hosts := trackingHosts(list)
	assert.Equal(t, []string{"links.acme.com"}, hosts)
}

// A host at the DNS limit of 253 characters is taken with its root dot and the spaces around it:
// the contract bounds the host as typed from below only, the length that counts is the one stored.
func TestSiteTrackingDomainsSetTakesAHostAtTheDNSLimitAsTyped(t *testing.T) {
	env := testhelper.Setup(t)
	// Three labels of 63, one of 57 and "com", joined by four dots: 253 characters.
	host := strings.Repeat("a", 63) + "." + strings.Repeat("b", 63) + "." + strings.Repeat("c", 63) + "." +
		strings.Repeat("d", 57) + ".com"

	got, err := setTrackingDomain(t, env.SiteActor(t, fixtures.OwnerJohnEmail), testhelper.EID[siteapi.EntityID](fixtures.AcmeID), "  "+host+".  ")
	require.NoError(t, err)
	assert.Equal(t, host, got.Host)
}

// Spaces alone are no host: the frontend sends the host as typed, and the server refuses it as
// blank on its field, the frontend's place for the message (ADR 0206).
func TestSiteTrackingDomainsSetRefusesSpacesAloneOnTheHost(t *testing.T) {
	env := testhelper.Setup(t)

	_, err := setTrackingDomain(t, env.SiteActor(t, fixtures.OwnerJohnEmail), testhelper.EID[siteapi.EntityID](fixtures.AcmeID), "   ")
	problem := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, map[string]string(problem.Fields), "host")
}

func TestSiteTrackingDomainsSetRefusesAnApexHost(t *testing.T) {
	env := testhelper.Setup(t)

	_, err := setTrackingDomain(t, env.SiteActor(t, fixtures.OwnerJohnEmail), testhelper.EID[siteapi.EntityID](fixtures.AcmeID), "acme.com")
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
}

// The dedicated hosts of the Instance are its own as the app's is: none of them is a Workspace's
// Tracking domain (ADR 0071).
func TestSiteTrackingDomainsSetRefusesTheInstancesDedicatedHosts(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithConfig(func(c *config.Config) {
		c.MCPURL, c.MediaURL = "https://mcp.sphericon.example", "https://media.sphericon.example"
	}))
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ws := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	ownHost := i18n.TIn(i18n.English, i18n.ErrorsTrackingDomainOwnHost, nil)

	for _, host := range []string{"mcp.sphericon.example", "media.sphericon.example"} {
		_, err := setTrackingDomain(t, c, ws, host)

		problem := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
		assert.Equalf(t, ownHost, problem.Fields["host"], "%s", host)
	}
}

// Removing a current host that never served deletes it and the replacement takes its place;
// cancelling that replacement leaves none.
func TestSiteTrackingDomainsRemovePromotesTheReplacementThenCancelsIt(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJaneEmail)
	ctx := t.Context()
	remove := func(id int64) error {
		return c.SiteTrackingDomainsRemove(ctx, siteapi.SiteTrackingDomainsRemoveParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.GlobexID), TrackingDomainID: testhelper.EID[siteapi.EntityID](id)})
	}

	err := remove(fixtures.TrackingDomainGlobexID)
	require.NoError(t, err)
	list := listTrackingDomains(t, c, testhelper.EID[siteapi.EntityID](fixtures.GlobexID))
	hosts := trackingHosts(list)
	require.Equal(t, []string{fixtures.TrackingDomainGlobexReplacementHost}, hosts)
	assert.Equal(t, siteapi.TrackingDomainRotationStateCurrent, list[0].RotationState)

	err = remove(fixtures.TrackingDomainGlobexReplacementID)
	require.NoError(t, err)
	remaining := listTrackingDomains(t, c, testhelper.EID[siteapi.EntityID](fixtures.GlobexID))
	assert.Empty(t, remaining)
}

// Setting, verifying and removing need tracking_domains:manage, which a member lacks.
func TestSiteTrackingDomainsWritesAreForOwnersAndAdmins(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.MemberMaryEmail)
	ctx := t.Context()
	ws := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)

	_, err := setTrackingDomain(t, c, ws, "links.acme.com")
	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	_, err = c.SiteTrackingDomainsVerify(ctx, siteapi.SiteTrackingDomainsVerifyParams{WorkspaceID: ws, TrackingDomainID: testhelper.EID[siteapi.EntityID](fixtures.TrackingDomainAcmeID)})
	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	err = c.SiteTrackingDomainsRemove(ctx, siteapi.SiteTrackingDomainsRemoveParams{WorkspaceID: ws, TrackingDomainID: testhelper.EID[siteapi.EntityID](fixtures.TrackingDomainAcmeID)})
	testhelper.SiteRefusal(t, err, http.StatusForbidden)
}

// Without a CNAME target the Instance offers no Tracking domains: the Workspace names no
// target and a host cannot be set.
func TestSiteTrackingDomainsAreOffWithoutATarget(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithConfig(func(c *config.Config) { c.TrackingCNAMETarget = "" }))
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	workspaces, err := c.SiteWorkspacesList(t.Context())
	require.NoError(t, err)
	ids := listedWorkspaceIDs(workspaces)
	require.Equal(t, []siteapi.EntityID{testhelper.EID[siteapi.EntityID](fixtures.AcmeID)}, ids)
	assert.False(t, workspaces[0].TrackingTarget.IsSet())
	_, err = setTrackingDomain(t, c, testhelper.EID[siteapi.EntityID](fixtures.AcmeID), "links.acme.com")
	testhelper.SiteRefusal(t, err, http.StatusNotFound)

	on := testhelper.Setup(t)
	workspaces, err = on.SiteActor(t, fixtures.OwnerJohnEmail).SiteWorkspacesList(t.Context())
	require.NoError(t, err)
	assert.Equal(t, testhelper.TrackingCNAMETarget, workspaces[0].TrackingTarget.Value)
}
