package site_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/joindomain"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/dnstest"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
)

// The records that prove the fixture Join domains (fixtures/join_domains.yml).
const (
	pendingDomainHost  = "_sphericon-join.eu.acme.com"
	pendingDomainValue = "sphericon-join=acme-pending-token"
	heldDomainHost     = "_sphericon-join.held.test"
	acmeHeldValue      = "sphericon-join=acme-held-token"
	globexHeldValue    = "sphericon-join=globex-held-token"
)

// joinDomainsEnv is a test environment whose TXT lookups are answered by a zone of the
// test's own, so a test publishes and withdraws the proof records itself.
func joinDomainsEnv(t *testing.T) (*testhelper.TestEnv, *dnstest.Zone) {
	t.Helper()
	zone := dnstest.NewZone(t)
	return testhelper.Setup(t, testhelper.WithTXTLookup(zone.LookupTXT)), zone
}

func mustAddJoinDomain(t *testing.T, c *siteapi.Client, ws siteapi.EntityID, domain string) *siteapi.SiteJoinDomainResource {
	t.Helper()
	// test writes: adding the join domain is the operation under test: every caller asserts the canonical form it stores or the refusal
	res, err := c.SiteJoinDomainsCreate(t.Context(), &siteapi.SiteAddJoinDomainInput{Domain: domain}, siteapi.SiteJoinDomainsCreateParams{WorkspaceID: ws})
	require.NoErrorf(t, err, "adding %s", domain)
	return res
}

func verifyJoinDomain(c *siteapi.Client, ws, id siteapi.EntityID) (*siteapi.SiteJoinDomainResource, error) {
	// test writes: verifying the join domain is the operation under test: every caller asserts the claim it verifies, moves or refuses
	return c.SiteJoinDomainsVerify(context.Background(), siteapi.SiteJoinDomainsVerifyParams{WorkspaceID: ws, JoinDomainID: id})
}

// storedJoinDomain is the claim with id, nil once it is removed.
func storedJoinDomain(t *testing.T, env *testhelper.TestEnv, id int64) *ent.JoinDomain {
	t.Helper()
	found, err := env.Unscoped.JoinDomain.Query().Where(joindomain.ID(id)).Only(t.Context())
	require.NoError(t, ent.MaskNotFound(err))
	return found
}

// Another Workspace's claim is never listed. The pending one carries the record to publish.
func TestSiteJoinDomainsListAnswersVerifiedAndPending(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteJoinDomainsListParams{WorkspaceID: eid(fixtures.AcmeID)}

	list, err := john.SiteJoinDomainsList(t.Context(), params)

	require.NoError(t, err)
	verified := lo.SliceToMap(list, func(d siteapi.SiteJoinDomainResource) (string, bool) { return d.Domain, d.Verified })
	assert.Equal(t, map[string]bool{
		fixtures.JoinDomainVerifiedDomain:       true,
		fixtures.JoinDomainAcmeHeldDomain:       true,
		fixtures.JoinDomainPendingDomain:        false,
		fixtures.JoinDomainAcmeHandedOverDomain: false,
	}, verified)
	records := lo.SliceToMap(list, func(d siteapi.SiteJoinDomainResource) (string, siteapi.DNSRecord) { return d.Domain, d.Record })
	pending := records[fixtures.JoinDomainPendingDomain]
	assert.Equal(t, pendingDomainHost, pending.Host)
	assert.Equal(t, pendingDomainValue, pending.Value)
}

// The canonical form is what is stored. The Audit entry names the domain, and the token stays out of the log.
func TestSiteJoinDomainsCreateStoresTheCanonicalForm(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteJoinDomainsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := &siteapi.SiteAddJoinDomainInput{Domain: "  Bücher-Canon.TEST. "}

	added, err := john.SiteJoinDomainsCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, "xn--bcher-canon-thb.test", added.Domain)
	assert.False(t, added.Verified)
	assert.Equal(t, "_sphericon-join.xn--bcher-canon-thb.test", added.Record.Host)
	created := env.AuditEntries(t, fixtures.AcmeID, auditaction.JoinDomainCreate)
	named := lo.Map(created, func(e *events.AuditEntry, _ int) string { return e.TargetName })
	require.Equal(t, []string{"xn--bcher-canon-thb.test"}, named)
	diff := diffOf(t, created[0])
	assert.NotContains(t, diff, added.Record.Value)
}

// A pending claim of another Workspace never blocks: each claim has a token of its own.
func TestSiteJoinDomainsCreateOfADomainAnotherWorkspaceClaims(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteJoinDomainsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := &siteapi.SiteAddJoinDomainInput{Domain: fixtures.JoinDomainGlobexDomain}

	added, err := john.SiteJoinDomainsCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, fixtures.JoinDomainGlobexDomain, added.Domain)
	assert.NotEqual(t, "sphericon-join=globex-pending-token", added.Record.Value)
}

func TestSiteJoinDomainsCreateIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteJoinDomainsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}

	for name, tc := range map[string]struct {
		domain, message string
		status          int
	}{
		"for one it has, in another spelling": {"ACME.com.", "this domain is already added", http.StatusConflict},
		"for what names no domain":            {"not a domain", "not a valid domain name", http.StatusBadRequest},
		"for an address":                      {"192.0.2.1", "not a valid domain name", http.StatusBadRequest},
		"for a name with no zone":             {"localhost", "not a valid domain name", http.StatusBadRequest},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := john.SiteJoinDomainsCreate(t.Context(), &siteapi.SiteAddJoinDomainInput{Domain: tc.domain}, params)

			problem := testhelper.SiteRefusal(t, err, tc.status)
			message := testhelper.SiteMessage(problem)
			assert.Equal(t, tc.message, message)
			created := env.AuditEntries(t, fixtures.AcmeID, auditaction.JoinDomainCreate)
			assert.Empty(t, created)
		})
	}
}

func TestSiteJoinDomainsVerifyFindsThePublishedRecord(t *testing.T) {
	env, zone := joinDomainsEnv(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	zone.PublishTXT(t, pendingDomainHost, pendingDomainValue)

	verified, err := verifyJoinDomain(john, eid(fixtures.AcmeID), eid(fixtures.JoinDomainPendingID))

	require.NoError(t, err)
	assert.True(t, verified.Verified)
	assert.False(t, verified.VerifiedAt.Null)
	assert.False(t, verified.LastCheckedAt.Null)
}

func TestSiteJoinDomainsVerifyIsRefused(t *testing.T) {
	for name, tc := range map[string]struct {
		published map[string]string
		domainID  int64
		status    int
	}{
		"with no record":                     {nil, fixtures.JoinDomainPendingID, http.StatusBadRequest},
		"with a record of another value":     {map[string]string{pendingDomainHost: "another value"}, fixtures.JoinDomainPendingID, http.StatusBadRequest},
		"for the claim of another Workspace": {nil, fixtures.JoinDomainGlobexID, http.StatusNotFound},
	} {
		t.Run(name, func(t *testing.T) {
			env, zone := joinDomainsEnv(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			for host, value := range tc.published {
				zone.PublishTXT(t, host, value)
			}

			_, err := verifyJoinDomain(john, eid(fixtures.AcmeID), eid(tc.domainID))

			testhelper.SiteRefusal(t, err, tc.status)
			claim := storedJoinDomain(t, env, tc.domainID)
			assert.Nil(t, claim.VerifiedAt)
		})
	}
}

// The holder keeps the domain and the claimant stays pending.
func TestSiteJoinDomainsVerifyOfADomainAnotherWorkspaceStillProvesIsRefused(t *testing.T) {
	env, zone := joinDomainsEnv(t)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	zone.PublishTXT(t, heldDomainHost, acmeHeldValue)
	zone.PublishTXT(t, heldDomainHost, globexHeldValue)

	_, err := verifyJoinDomain(jane, eid(fixtures.GlobexID), eid(fixtures.JoinDomainGlobexHeldClaimID))

	testhelper.SiteRefusal(t, err, http.StatusConflict)
	holder := storedJoinDomain(t, env, fixtures.JoinDomainAcmeHeldID)
	assert.NotNil(t, holder.VerifiedAt)
	claimant := storedJoinDomain(t, env, fixtures.JoinDomainGlobexHeldClaimID)
	assert.Nil(t, claimant.VerifiedAt)
}

// Acme holds held.test, but its record is gone: it keeps a pending claim, and its Owners are told, and only
// they. The move is recorded under the system there, and under Jane in the Workspace that gained the domain.
func TestSiteJoinDomainsVerifyMovesTheDomainWhenTheHoldersRecordIsGone(t *testing.T) {
	env, zone := joinDomainsEnv(t)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	zone.PublishTXT(t, heldDomainHost, globexHeldValue)

	moved, err := verifyJoinDomain(jane, eid(fixtures.GlobexID), eid(fixtures.JoinDomainGlobexHeldClaimID))

	require.NoError(t, err)
	assert.True(t, moved.Verified)
	former := storedJoinDomain(t, env, fixtures.JoinDomainAcmeHeldID)
	assert.Nil(t, former.VerifiedAt)
	handedOver := env.AuditEntries(t, fixtures.AcmeID, auditaction.JoinDomainUpdate)
	handedOverBy := actorKindsOf(handedOver)
	assert.Equal(t, []string{events.ActorSystem}, handedOverBy)
	gained := env.AuditEntries(t, fixtures.GlobexID, auditaction.JoinDomainUpdate)
	gainedBy := actorKindsOf(gained)
	assert.Equal(t, []string{events.ActorUser}, gainedBy)
	mail := env.SystemMail.Messages()
	recipients := testhelper.MailRecipients(mail)
	require.Equal(t, []string{fixtures.OwnerJohnEmail}, recipients)
	assert.Contains(t, mail[0].Subject, fixtures.JoinDomainAcmeHeldDomain)
}

func TestSiteJoinDomainsVerifyMovesTheDomainThoughTheMailFails(t *testing.T) {
	env, zone := joinDomainsEnv(t)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	zone.PublishTXT(t, heldDomainHost, globexHeldValue)
	env.SystemMail.SetErr(errors.New("smtp down"))

	moved, err := verifyJoinDomain(jane, eid(fixtures.GlobexID), eid(fixtures.JoinDomainGlobexHeldClaimID))

	require.NoError(t, err)
	assert.True(t, moved.Verified)
}

// It touches no Membership: Dana, who joined by the domain, keeps hers.
func TestSiteJoinDomainsRemoveDeletesOnlyTheClaim(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteJoinDomainsRemoveParams{WorkspaceID: eid(fixtures.AcmeID), JoinDomainID: eid(fixtures.JoinDomainVerifiedID)}

	err := john.SiteJoinDomainsRemove(t.Context(), params)

	require.NoError(t, err)
	claim := storedJoinDomain(t, env, fixtures.JoinDomainVerifiedID)
	assert.Nil(t, claim)
	members := env.DB.Scoped(fixtures.AcmeID).Membership().Query().IDsX(t.Context())
	assert.ElementsMatch(t, []int64{
		fixtures.AcmeOwnerMembershipID, fixtures.AcmeAdminMembershipID, fixtures.AcmeMemberMembershipID, fixtures.AcmeDomainJoinerDeactivatedMembershipID,
	}, members)
}

func TestSiteJoinDomainsRemoveOfAnotherWorkspacesClaimIsNotFound(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteJoinDomainsRemoveParams{WorkspaceID: eid(fixtures.AcmeID), JoinDomainID: eid(fixtures.JoinDomainGlobexID)}

	err := john.SiteJoinDomainsRemove(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	claim := storedJoinDomain(t, env, fixtures.JoinDomainGlobexID)
	assert.NotNil(t, claim)
}

func TestAMemberDoesNotManageTheJoinDomains(t *testing.T) {
	env := testhelper.Setup(t)
	acme, pending := eid(fixtures.AcmeID), eid(fixtures.JoinDomainPendingID)

	for name, call := range map[string]func(ctx context.Context, mary *siteapi.Client) error{
		"by listing them": func(ctx context.Context, mary *siteapi.Client) error {
			_, err := mary.SiteJoinDomainsList(ctx, siteapi.SiteJoinDomainsListParams{WorkspaceID: acme})
			return err
		},
		"by adding one": func(ctx context.Context, mary *siteapi.Client) error {
			_, err := mary.SiteJoinDomainsCreate(ctx, &siteapi.SiteAddJoinDomainInput{Domain: "forbidden.test"}, siteapi.SiteJoinDomainsCreateParams{WorkspaceID: acme})
			return err
		},
		"by verifying one": func(ctx context.Context, mary *siteapi.Client) error {
			_, err := mary.SiteJoinDomainsVerify(ctx, siteapi.SiteJoinDomainsVerifyParams{WorkspaceID: acme, JoinDomainID: pending})
			return err
		},
		"by removing one": func(ctx context.Context, mary *siteapi.Client) error {
			return mary.SiteJoinDomainsRemove(ctx, siteapi.SiteJoinDomainsRemoveParams{WorkspaceID: acme, JoinDomainID: pending})
		},
	} {
		t.Run(name, func(t *testing.T) {
			mary := env.SiteActor(t, fixtures.MemberMaryEmail)

			err := call(t.Context(), mary)

			testhelper.SiteRefusal(t, err, http.StatusForbidden)
			claims := env.DB.Scoped(fixtures.AcmeID).JoinDomain().Query().IDsX(t.Context())
			assert.ElementsMatch(t, []int64{
				fixtures.JoinDomainVerifiedID, fixtures.JoinDomainPendingID, fixtures.JoinDomainAcmeHeldID, fixtures.JoinDomainAcmeHandedOverID,
			}, claims)
		})
	}
}
