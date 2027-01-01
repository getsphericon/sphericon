package site_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/trackingdomain"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/trackinghost"
)

// trackingHosts are the hosts of the Workspace's Tracking domains as stored, each with
// its place in the rotation.
func trackingHosts(t *testing.T, env *testhelper.TestEnv, workspaceID int64) map[string]trackinghost.RotationState {
	t.Helper()
	domains, err := env.Unscoped.TrackingDomain.Query().Where(trackingdomain.WorkspaceID(workspaceID)).All(t.Context())
	require.NoError(t, err)
	return lo.SliceToMap(domains, func(d *ent.TrackingDomain) (string, trackinghost.RotationState) { return d.Host, d.RotationState })
}

// The Tracking domains are listed current first, each with its CNAME at the Instance's edge host and the
// TXT record of its own token (ADR 0173).
func TestSiteTrackingDomainsListsThemCurrentFirstWithTheRecordToPublish(t *testing.T) {
	env := testhelper.Setup(t)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	params := siteapi.SiteTrackingDomainsListParams{WorkspaceID: eid(fixtures.GlobexID)}

	domains, err := jane.SiteTrackingDomainsList(t.Context(), params)

	require.NoError(t, err)
	hosts := lo.Map(domains, func(domain siteapi.TrackingDomainResource, _ int) string { return domain.Host })
	require.Equal(t, []string{fixtures.TrackingDomainGlobexHost, fixtures.TrackingDomainGlobexReplacementHost}, hosts)
	current, replacement := domains[0], domains[1]
	assert.Equal(t, siteapi.TrackingDomainRotationStateCurrent, current.RotationState)
	assert.Equal(t, siteapi.TrackingDomainServingStateDNSVerified, current.ServingState)
	assert.True(t, current.ServedAt.IsNull())
	assert.Equal(t, siteapi.CnameRecord{Type: siteapi.CnameRecordTypeCNAME, Host: fixtures.TrackingDomainGlobexHost, Target: testhelper.TrackingCNAMETarget}, current.Record)
	assert.Equal(t, siteapi.DNSRecordTypeTXT, current.OwnershipRecord.Type)
	assert.Equal(t, "_sphericon-tracking."+fixtures.TrackingDomainGlobexHost, current.OwnershipRecord.Host)
	assert.Equal(t, "sphericon-tracking=fixture-"+fixtures.TrackingDomainGlobexHost, current.OwnershipRecord.Value)
	assert.Equal(t, siteapi.TrackingDomainRotationStateReplacement, replacement.RotationState)
}

func TestSiteTrackingDomainsAreReadByAMember(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	params := siteapi.SiteTrackingDomainsListParams{WorkspaceID: eid(fixtures.AcmeID)}

	domains, err := mary.SiteTrackingDomainsList(t.Context(), params)

	require.NoError(t, err)
	hosts := lo.Map(domains, func(d siteapi.TrackingDomainResource, _ int) string { return d.Host })
	assert.Equal(t, []string{fixtures.TrackingDomainAcmeHost}, hosts)
}

// Acme's current host does not serve, so a new one replaces it at once and starts pending.
func TestSiteTrackingDomainsSetReplacesAHostThatDoesNotServe(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteTrackingDomainsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := &siteapi.SetTrackingDomainInput{Host: "Links.Acme.com"}

	domain, err := john.SiteTrackingDomainsCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, "links.acme.com", domain.Host)
	assert.Equal(t, siteapi.TrackingDomainRotationStateCurrent, domain.RotationState)
	assert.Equal(t, siteapi.TrackingDomainServingStatePending, domain.ServingState)
	hosts := trackingHosts(t, env, fixtures.AcmeID)
	assert.Equal(t, map[string]trackinghost.RotationState{"links.acme.com": trackinghost.Current}, hosts)
}

// A host at the DNS limit of 253 characters is taken with its root dot and the spaces around it:
// the contract bounds the host as typed from below only, the length that counts is the one stored.
func TestSiteTrackingDomainsSetTakesAHostAtTheDNSLimitAsTyped(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteTrackingDomainsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	// Three labels of 63, one of 57 and "com", joined by four dots: 253 characters.
	host := strings.Repeat("a", 63) + "." + strings.Repeat("b", 63) + "." + strings.Repeat("c", 63) + "." +
		strings.Repeat("d", 57) + ".com"
	form := &siteapi.SetTrackingDomainInput{Host: "  " + host + ".  "}

	domain, err := john.SiteTrackingDomainsCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, host, domain.Host)
	hosts := trackingHosts(t, env, fixtures.AcmeID)
	assert.Equal(t, map[string]trackinghost.RotationState{host: trackinghost.Current}, hosts)
}

// The frontend sends the host as typed, and the server refuses it on its field, the frontend's place for
// the message (ADR 0206): spaces alone are no host, and a registrable domain cannot hold a CNAME. The
// dedicated hosts of the Instance are its own as the app's is: none of them is a Workspace's Tracking
// domain (ADR 0071).
func TestSiteTrackingDomainsSetRefusesAHostThatCannotServe(t *testing.T) {
	invalid := i18n.TIn(i18n.English, i18n.ErrorsTrackingDomainInvalid, nil)
	ownHost := i18n.TIn(i18n.English, i18n.ErrorsTrackingDomainOwnHost, nil)
	for name, tc := range map[string]struct{ host, want string }{
		"spaces alone":   {"   ", "host must be at least 1 characters"},
		"an apex":        {"acme.com", invalid},
		"the MCP's host": {"mcp.sphericon.example", ownHost},
		"the media host": {"media.sphericon.example", ownHost},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t, testhelper.WithConfig(func(c *config.Config) {
				c.MCPURL, c.MediaURL = "https://mcp.sphericon.example", "https://media.sphericon.example"
			}))
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteTrackingDomainsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
			form := &siteapi.SetTrackingDomainInput{Host: tc.host}

			_, err := john.SiteTrackingDomainsCreate(t.Context(), form, params)

			refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Equal(t, siteapi.SiteErrorFields{"host": tc.want}, refused.Fields)
			hosts := trackingHosts(t, env, fixtures.AcmeID)
			assert.Equal(t, map[string]trackinghost.RotationState{fixtures.TrackingDomainAcmeHost: trackinghost.Current}, hosts)
		})
	}
}

// Removing a current host that never served deletes it and the replacement takes its place; removing the
// replacement cancels it.
func TestSiteTrackingDomainsRemoveLeavesTheOtherCurrent(t *testing.T) {
	for name, tc := range map[string]struct {
		domainID int64
		left     string
	}{
		"the current host": {fixtures.TrackingDomainGlobexID, fixtures.TrackingDomainGlobexReplacementHost},
		"the replacement":  {fixtures.TrackingDomainGlobexReplacementID, fixtures.TrackingDomainGlobexHost},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
			params := siteapi.SiteTrackingDomainsRemoveParams{WorkspaceID: eid(fixtures.GlobexID), TrackingDomainID: eid(tc.domainID)}

			err := jane.SiteTrackingDomainsRemove(t.Context(), params)

			require.NoError(t, err)
			removed := env.Unscoped.TrackingDomain.Query().Where(trackingdomain.ID(tc.domainID)).ExistX(t.Context())
			assert.False(t, removed)
			hosts := trackingHosts(t, env, fixtures.GlobexID)
			assert.Equal(t, map[string]trackinghost.RotationState{tc.left: trackinghost.Current}, hosts)
		})
	}
}

func TestSiteTrackingDomainsRemoveOfTheOnlyHostLeavesNone(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteTrackingDomainsRemoveParams{WorkspaceID: eid(fixtures.AcmeID), TrackingDomainID: eid(fixtures.TrackingDomainAcmeID)}

	err := john.SiteTrackingDomainsRemove(t.Context(), params)

	require.NoError(t, err)
	hosts := trackingHosts(t, env, fixtures.AcmeID)
	assert.Empty(t, hosts)
}

// Setting, verifying and removing need tracking_domains:manage, which a member lacks.
func TestSiteTrackingDomainsWritesAreForOwnersAndAdmins(t *testing.T) {
	domainID := eid(fixtures.TrackingDomainAcmeID)
	for name, write := range map[string]func(t *testing.T, mary *siteapi.Client) error{
		"setting": func(t *testing.T, mary *siteapi.Client) error {
			t.Helper()
			_, err := mary.SiteTrackingDomainsCreate(t.Context(), &siteapi.SetTrackingDomainInput{Host: "links.acme.com"}, siteapi.SiteTrackingDomainsCreateParams{WorkspaceID: eid(fixtures.AcmeID)})
			return err
		},
		"verifying": func(t *testing.T, mary *siteapi.Client) error {
			t.Helper()
			_, err := mary.SiteTrackingDomainsVerify(t.Context(), siteapi.SiteTrackingDomainsVerifyParams{WorkspaceID: eid(fixtures.AcmeID), TrackingDomainID: domainID})
			return err
		},
		"removing": func(t *testing.T, mary *siteapi.Client) error {
			t.Helper()
			return mary.SiteTrackingDomainsRemove(t.Context(), siteapi.SiteTrackingDomainsRemoveParams{WorkspaceID: eid(fixtures.AcmeID), TrackingDomainID: domainID})
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			mary := env.SiteActor(t, fixtures.MemberMaryEmail)

			err := write(t, mary)

			testhelper.SiteRefusal(t, err, http.StatusForbidden)
			hosts := trackingHosts(t, env, fixtures.AcmeID)
			assert.Equal(t, map[string]trackinghost.RotationState{fixtures.TrackingDomainAcmeHost: trackinghost.Current}, hosts)
		})
	}
}

// Without a CNAME target the Instance offers no Tracking domains: the Workspace names no target.
func TestSiteWorkspacesListNamesTheTargetOfTrackingDomains(t *testing.T) {
	for name, want := range map[string]siteapi.OptString{
		"with a target":    siteapi.NewOptString(testhelper.TrackingCNAMETarget),
		"without a target": {},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t, testhelper.WithConfig(func(c *config.Config) { c.TrackingCNAMETarget = want.Value }))
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)

			workspaces, err := john.SiteWorkspacesList(t.Context())

			require.NoError(t, err)
			targets := lo.SliceToMap(workspaces, func(workspace siteapi.SiteWorkspaceResource) (siteapi.EntityID, siteapi.OptString) {
				return workspace.ID, workspace.TrackingTarget
			})
			assert.Equal(t, map[siteapi.EntityID]siteapi.OptString{eid(fixtures.AcmeID): want}, targets)
		})
	}
}

func TestSiteTrackingDomainsSetIsOffWithoutATarget(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithConfig(func(c *config.Config) { c.TrackingCNAMETarget = "" }))
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteTrackingDomainsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := &siteapi.SetTrackingDomainInput{Host: "links.acme.com"}

	_, err := john.SiteTrackingDomainsCreate(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}
