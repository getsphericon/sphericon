package site_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/go-faster/jx"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/identity/suspension"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
)

const (
	gothamOrganizationID     = 61
	piedPiperOrganizationID  = 10
	doomedOrganizationID     = 902100
	deletionWindowOfAcmeDays = 30
)

func organizationID(id int64) siteapi.EntityID { return testhelper.EID[siteapi.EntityID](id) }

func organizationWorkspaces(t *testing.T, c *siteapi.Client, id int64) []siteapi.SiteOrganizationWorkspaceResource {
	t.Helper()
	list, err := c.SiteOrganizationWorkspacesList(t.Context(), siteapi.SiteOrganizationWorkspacesListParams{OrganizationID: organizationID(id)})
	require.NoError(t, err)
	return list
}

// workspaceLine is what the list says of a Workspace.
type workspaceLine struct {
	Name               string
	Owners             []string
	Suspended, Deleted bool
}

func workspaceLines(list []siteapi.SiteOrganizationWorkspaceResource) []workspaceLine {
	return lo.Map(list, func(w siteapi.SiteOrganizationWorkspaceResource, _ int) workspaceLine {
		owners := lo.Map(w.Owners, func(o siteapi.SiteOrganizationWorkspaceOwner, _ int) string { return string(o.Email) })
		return workspaceLine{w.Name, owners, !w.SuspendedAt.Null, !w.DiscardedAt.Null}
	})
}

func createIn(t *testing.T, c *siteapi.Client, in siteapi.SiteCreateWorkspaceInput) (*siteapi.SiteWorkspaceResource, error) {
	t.Helper()
	// test writes: the creation is the operation under test: every caller asserts its outcome
	return c.SiteWorkspacesCreate(t.Context(), &in)
}

func newWorkspaceOffer(t *testing.T, c *siteapi.Client) *siteapi.SiteNewWorkspaceResource {
	t.Helper()
	offer, err := c.SiteNewWorkspaceGet(t.Context())
	require.NoError(t, err)
	return offer
}

func suspend(t *testing.T, env *testhelper.TestEnv, workspaceID int64) {
	t.Helper()
	// test writes: the suspension is the transition under test
	_, err := testhelper.Module[*suspension.Suspender](env).Suspend(t.Context(), workspaceID, suspension.SuspendInput{By: suspension.System, Reason: "complaint rate"})
	require.NoError(t, err)
}

func TestAnOrganizationOwnerListsEveryWorkspaceOfTheOrganizationAndNoOther(t *testing.T) {
	env := testhelper.Setup(t)
	dora := env.SiteActor(t, fixtures.SoleOwnerDoraEmail)
	suspend(t, env, fixtures.AviatoID)

	list := organizationWorkspaces(t, dora, piedPiperOrganizationID)

	assert.Equal(t, []workspaceLine{
		{"Pied Piper", []string{fixtures.SoleOwnerDoraEmail}, false, false},
		{"Aviato", []string{fixtures.SoleOwnerDoraEmail}, true, false},
	}, workspaceLines(list))
}

func TestTheOrganizationsListMarksADeletedWorkspaceWithItsDates(t *testing.T) {
	env := testhelper.Setup(t)

	list := organizationWorkspaces(t, env.SiteActor(t, fixtures.DoomedOwnerEmail), doomedOrganizationID)

	doomed, listed := lo.Find(list, func(w siteapi.SiteOrganizationWorkspaceResource) bool {
		return w.ID == testhelper.EID[siteapi.EntityID](fixtures.DoomedID)
	})
	require.True(t, listed)
	discarded, deleted := doomed.DiscardedAt.Get()
	require.True(t, deleted)
	erase, due := doomed.EraseAt.Get()
	require.True(t, due)
	assert.Equal(t, deletionWindowOfAcmeDays*24*time.Hour, time.Time(erase).Sub(time.Time(discarded)))
}

func TestOnlyAnOrganizationOwnerListsAndTakesOwnership(t *testing.T) {
	env := testhelper.Setup(t)

	for name, want := range map[string]struct {
		email  string
		status int
	}{
		"a member of a Workspace": {fixtures.MemberMaryEmail, http.StatusNotFound},
		"an Owner of another":     {fixtures.OwnerJaneEmail, http.StatusNotFound},
		"a Billing member of it":  {fixtures.ProviderOnlyPiaEmail, http.StatusForbidden},
	} {
		t.Run(name, func(t *testing.T) {
			c := env.SiteActor(t, want.email)

			_, listErr := c.SiteOrganizationWorkspacesList(t.Context(), siteapi.SiteOrganizationWorkspacesListParams{OrganizationID: acmeOrganization})
			takeErr := takeOwnership(t, c, fixtures.AcmeOrganizationID, fixtures.AcmeID)

			testhelper.SiteRefusal(t, listErr, want.status)
			testhelper.SiteRefusal(t, takeErr, want.status)
		})
	}
}

func TestAnOwnerOfTwoOrganizationsChoosesWhereAWorkspaceGoes(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithMode(config.ModeSaaS))
	dwight := env.SiteActor(t, fixtures.DunderOwnerDwightEmail)
	offer := newWorkspaceOffer(t, dwight)
	choices := lo.Map(offer.Organizations, func(o siteapi.SiteNewWorkspaceOrganization, _ int) string { return o.Name })
	assert.Equal(t, []string{"Dunder Group", "Gotham Group"}, choices)
	assert.False(t, offer.OrganizationNameRequired)

	_, err := createIn(t, dwight, siteapi.SiteCreateWorkspaceInput{Name: "Unchosen"})

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, refused.Fields, "organizationId")

	made, err := createIn(t, dwight, siteapi.SiteCreateWorkspaceInput{Name: "Chosen", OrganizationID: siteapi.NewOptEntityID(organizationID(gothamOrganizationID))})

	require.NoError(t, err)
	assert.Equal(t, organizationID(gothamOrganizationID), made.Organization.Value.ID)
}

func TestOnSaaSAClientOfAnAgencyCreatesAWorkspaceInAnOrganizationOfTheirOwn(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithMode(config.ModeSaaS))
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	offer := newWorkspaceOffer(t, mary)
	assert.Empty(t, offer.Organizations)
	assert.True(t, offer.OrganizationNameRequired)
	assert.Equal(t, "Acme", offer.OrganizationName)

	_, err := createIn(t, mary, siteapi.SiteCreateWorkspaceInput{Name: "Nameless"})

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, refused.Fields, "organizationName")

	_, err = createIn(t, mary, siteapi.SiteCreateWorkspaceInput{Name: "In the agency's", OrganizationID: siteapi.NewOptEntityID(acmeOrganization)})

	testhelper.SiteRefusal(t, err, http.StatusNotFound)

	made, err := createIn(t, mary, siteapi.SiteCreateWorkspaceInput{Name: "Mary's", OrganizationName: siteapi.NewOptName("Mary Studio")})

	require.NoError(t, err)
	assert.Equal(t, "Mary Studio", made.Organization.Value.Name)
	ofMary := organizationsOfMe(t, mary)
	assert.Equal(t, []string{"Mary Studio owner"}, ofMary)
	// The agency's Organization holds what it held.
	agency := organizationWorkspaces(t, env.SiteActor(t, fixtures.OwnerJohnEmail), fixtures.AcmeOrganizationID)
	assert.Equal(t, []string{"Acme"}, lo.Map(agency, func(w siteapi.SiteOrganizationWorkspaceResource, _ int) string { return w.Name }))
}

func TestOnSaaSABillingMemberCreatesNoWorkspaceInTheOrganization(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithMode(config.ModeSaaS))

	_, err := createIn(t, env.SiteActor(t, fixtures.ProviderOnlyPiaEmail),
		siteapi.SiteCreateWorkspaceInput{Name: "Pia's", OrganizationID: siteapi.NewOptEntityID(acmeOrganization)})

	testhelper.SiteRefusal(t, err, http.StatusForbidden)
}

func TestOnSelfHostedAUserWithNoRoleCreatesAWorkspaceInTheOneOrganization(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithMode(config.ModeSelfHosted))
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	offer := newWorkspaceOffer(t, mary)
	assert.Empty(t, offer.Organizations)
	assert.False(t, offer.OrganizationNameRequired)

	made, err := createIn(t, mary, siteapi.SiteCreateWorkspaceInput{Name: "Mary's"})

	require.NoError(t, err)
	assert.Equal(t, acmeOrganization, made.Organization.Value.ID)
}

// sendFromAcme sends a Transactional message of Acme, which reaches the provider only while Acme
// sends.
func sendFromAcme(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	// test writes: the send of the other Workspace is the operation under test
	res, err := env.ExternalScoped(t, apitokens.ScopeEmailsSend).EmailsSend(t.Context(), &externalapi.SendTransactionalEmailInput{
		TemplateID:  testhelper.EID[externalapi.EntityID](fixtures.TemplateWithVariablesID),
		Destination: "customer@example.com",
		Variables:   externalapi.NewOptJSONObject(externalapi.JSONObject{"name": jx.Raw(`"Ada"`), "code": jx.Raw(`1`)}),
	}, externalapi.EmailsSendParams{})
	require.NoError(t, err)
	assert.Equal(t, externalapi.MessageDeliveryStateSent, res.DeliveryState)
}

func TestOnSaaSNoWorkspaceIsCreatedBesideASuspendedOne(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithMode(config.ModeSaaS))
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	second := createWorkspace(t, john, "Second")
	suspend(t, env, testhelper.Key(second.ID))

	_, err := createIn(t, john, siteapi.SiteCreateWorkspaceInput{Name: "Third"})

	refused := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Equal(t, siteapi.SiteErrorCodeWorkspaceSuspendedInOrganization, refused.Code.Value)
	sendFromAcme(t, env)

	// test writes: the lifting of the suspension is the transition under test
	_, err = testhelper.Module[*suspension.Suspender](env).Unsuspend(t.Context(), testhelper.Key(second.ID), suspension.CLI)
	require.NoError(t, err)

	_, err = createIn(t, john, siteapi.SiteCreateWorkspaceInput{Name: "Third"})
	require.NoError(t, err)
}

func TestASuspendedWorkspaceInItsDeletionWindowRefusesNoCreation(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithMode(config.ModeSaaS))
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	second := createWorkspace(t, john, "Second")
	suspend(t, env, testhelper.Key(second.ID))
	// test writes: the deletion of the suspended Workspace is what lifts the refusal
	_, err := john.SiteWorkspacesDelete(t.Context(), siteapi.SiteWorkspacesDeleteParams{WorkspaceID: second.ID})
	require.NoError(t, err)

	_, err = createIn(t, john, siteapi.SiteCreateWorkspaceInput{Name: "Again"})

	require.NoError(t, err)
}

func TestOnSelfHostedASuspendedWorkspaceRefusesNoCreation(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithMode(config.ModeSelfHosted))
	suspend(t, env, fixtures.AcmeID)

	_, err := createIn(t, env.SiteActor(t, fixtures.MemberMaryEmail), siteapi.SiteCreateWorkspaceInput{Name: "Mary's"})

	require.NoError(t, err)
}

func TestACreationDoesNotPassASuspensionInFlight(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithMode(config.ModeSaaS), testhelper.Committed())
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	held, let, ended := make(chan struct{}), make(chan struct{}), make(chan error, 1)
	go func() {
		ended <- env.Bus.WithinTx(context.WithoutCancel(t.Context()), func(tx *ent.Client) error {
			// test writes: the suspension in flight is what the creation is raced against
			_, err := testhelper.Module[*workspaces.Module](env).SuspendIn(context.WithoutCancel(t.Context()), tx, fixtures.AcmeID,
				workspaces.SuspendInput{Kind: suspension.System.Kind, Reason: "complaint rate"})
			close(held)
			<-let
			return err
		})
	}()
	testhelper.Receive(t, held, "the suspension is written")

	errs := env.QueueBehind(t, func() { close(let) }, testhelper.Writer{Name: "create", Run: func() error {
		_, err := john.SiteWorkspacesCreate(t.Context(), &siteapi.SiteCreateWorkspaceInput{Name: "Beside"})
		return err
	}})

	suspendErr := testhelper.Receive(t, ended, "the suspension commits")
	require.NoError(t, suspendErr)
	testhelper.SiteRefusal(t, errs["create"], http.StatusConflict)
}

func takeOwnership(t *testing.T, c *siteapi.Client, organization, workspaceID int64) error {
	t.Helper()
	// test writes: taking ownership is the operation under test: every caller asserts its outcome
	return c.SiteOrganizationWorkspacesTakeOwnership(t.Context(), siteapi.SiteOrganizationWorkspacesTakeOwnershipParams{
		OrganizationID: organizationID(organization), WorkspaceID: testhelper.EID[siteapi.EntityID](workspaceID),
	})
}

// membershipIn is the role, and whether deactivated, of the User email in Acme as its Owner reads
// it.
func membershipIn(t *testing.T, owner *siteapi.Client, email string) siteapi.SiteMembershipResource {
	t.Helper()
	list, err := owner.SiteMembershipsList(t.Context(), siteapi.SiteMembershipsListParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)
	found, ok := lo.Find(list, func(m siteapi.SiteMembershipResource) bool { return string(m.Email) == email })
	require.True(t, ok)
	return found
}

// takingsOfAcme is who took ownership of Acme as whom, as its Audit log says.
func takingsOfAcme(t *testing.T, env *testhelper.TestEnv) []string {
	t.Helper()
	entries := env.AuditEntries(t, fixtures.AcmeID, auditaction.MembershipTakeOwnership)
	return lo.Map(entries, func(e *events.AuditEntry, _ int) string { return e.Actor.Kind + " " + e.TargetName })
}

func TestAnOrganizationOwnerMakesThemselfAnOwnerOfAWorkspaceAndItsAuditLogNamesThem(t *testing.T) {
	env := testhelper.Setup(t)
	pax := env.SiteActor(t, fixtures.ProviderOnlyPaxEmail)
	acme := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	contacts := func() error {
		_, err := pax.SiteContactsList(t.Context(), siteapi.SiteContactsListParams{WorkspaceID: acme})
		return err
	}
	testhelper.SiteRefusal(t, contacts(), http.StatusNotFound)

	took := takeOwnership(t, pax, fixtures.AcmeOrganizationID, fixtures.AcmeID)
	require.NoError(t, took)

	require.NoError(t, contacts())
	mine := membershipIn(t, pax, fixtures.ProviderOnlyPaxEmail)
	assert.Equal(t, siteapi.SiteMembershipRoleOwner, mine.Role)
	assert.Equal(t, siteapi.SiteMembershipSourceOrganization, mine.Source)
	recorded := takingsOfAcme(t, env)
	assert.Equal(t, []string{events.ActorUser + " " + mine.Name}, recorded)

	// An Owner already: nothing changes and nothing is recorded.
	took2 := takeOwnership(t, pax, fixtures.AcmeOrganizationID, fixtures.AcmeID)
	require.NoError(t, took2)
	after := takingsOfAcme(t, env)
	assert.Equal(t, recorded, after)
}

func TestTakingOwnershipRaisesAMemberAndReactivatesADeactivatedOne(t *testing.T) {
	env := testhelper.Setup(t)
	pax := env.SiteActor(t, fixtures.ProviderOnlyPaxEmail)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	acme := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	took := takeOwnership(t, pax, fixtures.AcmeOrganizationID, fixtures.AcmeID)
	require.NoError(t, took)
	mine := membershipIn(t, john, fixtures.ProviderOnlyPaxEmail)
	// test writes: the Role Pax holds before taking ownership again
	_, err := john.SiteMembershipsUpdate(t.Context(), &siteapi.SiteUpdateMembershipInput{Role: siteapi.SiteMembershipRoleMember},
		siteapi.SiteMembershipsUpdateParams{WorkspaceID: acme, MembershipID: mine.ID})
	require.NoError(t, err)

	took2 := takeOwnership(t, pax, fixtures.AcmeOrganizationID, fixtures.AcmeID)
	require.NoError(t, took2)

	raised := membershipIn(t, john, fixtures.ProviderOnlyPaxEmail)
	assert.Equal(t, siteapi.SiteMembershipRoleOwner, raised.Role)

	// test writes: the Deactivation Pax takes ownership over
	_, err = john.SiteMembershipsDeactivate(t.Context(), siteapi.SiteMembershipsDeactivateParams{WorkspaceID: acme, MembershipID: mine.ID})
	require.NoError(t, err)

	took3 := takeOwnership(t, pax, fixtures.AcmeOrganizationID, fixtures.AcmeID)
	require.NoError(t, took3)

	back := membershipIn(t, john, fixtures.ProviderOnlyPaxEmail)
	assert.Equal(t, siteapi.SiteMembershipRoleOwner, back.Role)
	assert.True(t, back.DeactivatedAt.Null)
	recorded := takingsOfAcme(t, env)
	each := events.ActorUser + " " + back.Name
	assert.Equal(t, []string{each, each, each}, recorded)
}

func TestOwnershipIsTakenOnlyOfALiveWorkspaceOfTheOrganization(t *testing.T) {
	env := testhelper.Setup(t)

	for name, err := range map[string]error{
		"a Workspace of another Organization": takeOwnership(t, env.SiteActor(t, fixtures.OwnerJohnEmail), fixtures.AcmeOrganizationID, fixtures.GlobexID),
		"a deleted Workspace":                 takeOwnership(t, env.SiteActor(t, fixtures.DoomedOwnerEmail), doomedOrganizationID, fixtures.DoomedID),
	} {
		testhelper.SiteRefusal(t, err, http.StatusNotFound, name)
	}
}
