package ee_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ee/eetest"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

type facetActor struct {
	Kind siteapi.AuditActorKind
	ID   string
	Name string
}

func auditFacets(t *testing.T, c *siteapi.Client, workspaceID siteapi.EntityID) *siteapi.SiteAuditFacets {
	t.Helper()
	res, err := c.SiteAuditFacets(t.Context(), siteapi.SiteAuditFacetsParams{WorkspaceID: workspaceID})
	require.NoError(t, err)
	return res
}

func facetActors(facets *siteapi.SiteAuditFacets) []facetActor {
	return lo.Map(facets.Actors, func(a siteapi.AuditActor, _ int) facetActor {
		return facetActor{Kind: a.Kind, ID: a.ID.Or(""), Name: a.Name.Or("")}
	})
}

// Globex's fixture log: Jane (user 2) under two names, an unnamed API token and the system.
func TestAuditFacetsOfferWhatOccursInTheLog(t *testing.T) {
	env := eetest.Setup(t)
	facets := auditFacets(t, env.SiteActor(t, fixtures.OwnerJaneEmail), testhelper.EID[siteapi.EntityID](fixtures.GlobexID))

	assert.Equal(t, []siteapi.AuditAction{
		siteapi.AuditActionIntegrationDelete, siteapi.AuditActionIntegrationUpdate, siteapi.AuditActionMembershipUpdate,
		siteapi.AuditActionTagCreate, siteapi.AuditActionWebhookEndpointCreate,
	}, facets.Actions)
	assert.Equal(t, []string{"integration", "membership", "tag", "webhook_endpoint"}, facets.TargetTypes)
	assert.Equal(t, []facetActor{
		{Kind: siteapi.AuditActorKindAPIToken, ID: "77"},
		{Kind: siteapi.AuditActorKindSystem},
		{Kind: siteapi.AuditActorKindUser, ID: "2", Name: `=HYPERLINK("http://evil")`},
	}, facetActors(facets), "one entry per actor, named by its newest entry")
}

// Initech's log holds an entry by a platform Staff member: the facets name no staff identity.
func TestAuditFacetsNeverExposeAStaffIdentity(t *testing.T) {
	env := eetest.Setup(t)
	facets := auditFacets(t, env.SiteActor(t, fixtures.InitechOwnerOlgaEmail), testhelper.EID[siteapi.EntityID](fixtures.InitechID))

	assert.Equal(t, []facetActor{
		{Kind: siteapi.AuditActorKindStaff, Name: "Sphericon staff"},
		{Kind: siteapi.AuditActorKindUser, ID: "9", Name: "Peter"},
	}, facetActors(facets))
}

func TestAuditFacetsAreOwnerAndAdminOnly(t *testing.T) {
	env := eetest.Setup(t)

	_, member := env.SiteActor(t, fixtures.MemberMaryEmail).SiteAuditFacets(t.Context(), siteapi.SiteAuditFacetsParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	testhelper.SiteRefusal(t, member, http.StatusForbidden, "a member is refused")

	_, cross := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteAuditFacets(t.Context(), siteapi.SiteAuditFacetsParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.GlobexID)})
	testhelper.SiteRefusal(t, cross, http.StatusNotFound, "John cannot address Globex's log")
}
