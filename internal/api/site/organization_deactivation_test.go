package site_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/identity/invitations"
	"github.com/getsphericon/sphericon/internal/domain/identity/organizations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
)

func deactivateEverywhere(t *testing.T, c *siteapi.Client, organizationID siteapi.EntityID, userID int64) error {
	t.Helper()
	// test writes: the Deactivation everywhere is the operation under test: every caller asserts its outcome
	return c.SiteOrganizationPeopleDeactivateEverywhere(t.Context(), siteapi.SiteOrganizationPeopleDeactivateEverywhereParams{
		OrganizationID: organizationID, UserID: testhelper.EID[siteapi.EntityID](userID),
	})
}

func previewDeactivation(t *testing.T, c *siteapi.Client, organizationID siteapi.EntityID, userID int64) (*siteapi.SiteOrganizationDeactivationPreview, error) {
	t.Helper()
	return c.SiteOrganizationPeoplePreviewDeactivation(t.Context(), siteapi.SiteOrganizationPeoplePreviewDeactivationParams{
		OrganizationID: organizationID, UserID: testhelper.EID[siteapi.EntityID](userID),
	})
}

func placeNames(places []siteapi.SiteOrganizationPersonPlace) []string {
	return lo.Map(places, func(p siteapi.SiteOrganizationPersonPlace, _ int) string { return p.Name })
}

// recordedOn is the Memberships' part of the Audit log of a Workspace.
func recordedOn(t *testing.T, env *testhelper.TestEnv, workspaceID int64) []string {
	t.Helper()
	entries := env.AuditEntries(t, workspaceID,
		auditaction.MembershipTakeOwnership, auditaction.MembershipDeactivate)
	return lo.Map(entries, func(e *events.AuditEntry, _ int) string {
		return string(e.Action) + " " + e.TargetName + " by " + e.Actor.Name
	})
}

// restore brings the deleted Harbor Florist back, as its Owner.
func restoreFlorist(t *testing.T, c *siteapi.Client) {
	t.Helper()
	// test writes: the restore is how the Deactivation in a deleted Workspace is observed
	_, err := c.SiteWorkspaceDeletionsRestore(t.Context(), siteapi.SiteWorkspaceDeletionsRestoreParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.HarborFloristID),
	})
	require.NoError(t, err)
}

// contactsRead is the read a Personal token or an Agent connection of the Workspace makes.
func contactsRead(t *testing.T, c *externalapi.Client) error {
	t.Helper()
	_, err := c.ContactsList(t.Context(), externalapi.ContactsListParams{})
	return err
}

// Wes is the only Owner of Bakery, Cycles and the deleted Florist, and one of two of Dental (ADR 0411).
func TestAnOrganizationOwnerDeactivatesAPersonEverywhere(t *testing.T) {
	env := testhelper.Setup(t)
	nadia := env.SiteActor(t, fixtures.HarborOrgOwnerNadiaEmail)

	preview, err := previewDeactivation(t, nadia, harborOrganization, fixtures.HarborWorkspaceOwnerWesID)
	require.NoError(t, err)
	err = deactivateEverywhere(t, nadia, harborOrganization, fixtures.HarborWorkspaceOwnerWesID)

	require.NoError(t, err)
	assert.Equal(t, []string{"Harbor Bakery", "Harbor Cycles", "Harbor Dental", "Harbor Florist"}, placeNames(preview.Loses))
	assert.Equal(t, []string{"Harbor Bakery", "Harbor Cycles", "Harbor Florist"}, placeNames(preview.BecomesOwnerOf))
	handedOver := []string{
		"membership.take_ownership Nadia Okafor by Nadia Okafor",
		"membership.deactivate Wes Lindqvist by Nadia Okafor",
	}
	bakery, cycles := recordedOn(t, env, fixtures.HarborBakeryID), recordedOn(t, env, fixtures.HarborCyclesID)
	florist, dental := recordedOn(t, env, fixtures.HarborFloristID), recordedOn(t, env, fixtures.HarborDentalID)
	assert.Equal(t, handedOver, bakery)
	assert.Equal(t, handedOver, cycles)
	assert.Equal(t, handedOver, florist)
	assert.Equal(t, []string{"membership.deactivate Wes Lindqvist by Nadia Okafor"}, dental)
	restoreFlorist(t, nadia)
	wes := env.SiteActor(t, fixtures.HarborWorkspaceOwnerWesEmail)
	seen := workspaceIDs(t, wes)
	assert.Empty(t, seen, "the restored Workspace does not let them in")
	again, err := previewDeactivation(t, nadia, harborOrganization, fixtures.HarborWorkspaceOwnerWesID)
	require.NoError(t, err)
	assert.Empty(t, again.Loses)
}

func TestTheirPersonalTokensAndAgentConnectionsStopWorkingInEach(t *testing.T) {
	env := testhelper.Setup(t)
	nadia := env.SiteActor(t, fixtures.HarborOrgOwnerNadiaEmail)
	personal := map[int64]string{}
	connection := map[int64]string{}
	for _, ws := range []int64{fixtures.HarborBakeryID, fixtures.HarborCyclesID, fixtures.HarborFloristID} {
		personal[ws] = env.PersonalBearerIn(t, ws, fixtures.HarborWorkspaceOwnerWesEmail, apitokens.ScopeContactsRead)
	}
	for _, ws := range []int64{fixtures.HarborBakeryID, fixtures.HarborFloristID} {
		connection[ws] = env.AgentConnectionBearerIn(t, ws, fixtures.HarborWorkspaceOwnerWesEmail, apitokens.ScopeContactsRead)
	}
	token, agent := env.ExternalWithToken(t, personal[fixtures.HarborBakeryID]), env.ExternalOverMCP(t, connection[fixtures.HarborBakeryID])
	tokenBefore, agentBefore := contactsRead(t, token), contactsRead(t, agent)
	require.NoError(t, tokenBefore)
	require.NoError(t, agentBefore)

	err := deactivateEverywhere(t, nadia, harborOrganization, fixtures.HarborWorkspaceOwnerWesID)

	require.NoError(t, err)
	restoreFlorist(t, nadia)
	for ws, bearer := range personal {
		testhelper.ExternalRefusal(t, contactsRead(t, env.ExternalWithToken(t, bearer)), http.StatusUnauthorized, "the Personal token of workspace %d", ws)
	}
	for ws, bearer := range connection {
		testhelper.ExternalRefusal(t, contactsRead(t, env.ExternalOverMCP(t, bearer)), http.StatusUnauthorized, "the Agent connection of workspace %d", ws)
	}
}

// Tess is in three Workspaces of Harbor and in Tess Studio, of an Organization of her own.
func TestAWorkspaceOfAnotherOrganizationStillLetsThemIn(t *testing.T) {
	env := testhelper.Setup(t)
	nadia := env.SiteActor(t, fixtures.HarborOrgOwnerNadiaEmail)
	studio := env.PersonalBearerIn(t, fixtures.TessStudioID, fixtures.HarborTessEmail, apitokens.ScopeContactsRead)
	bakery := env.PersonalBearerIn(t, fixtures.HarborBakeryID, fixtures.HarborTessEmail, apitokens.ScopeContactsRead)

	err := deactivateEverywhere(t, nadia, harborOrganization, fixtures.HarborTessID)

	require.NoError(t, err)
	listed := workspaceIDs(t, env.SiteActor(t, fixtures.HarborTessEmail))
	assert.Equal(t, []siteapi.EntityID{testhelper.EID[siteapi.EntityID](fixtures.TessStudioID)}, listed)
	inStudio := contactsRead(t, env.ExternalWithToken(t, studio))
	require.NoError(t, inStudio)
	testhelper.ExternalRefusal(t, contactsRead(t, env.ExternalWithToken(t, bakery)), http.StatusUnauthorized)
}

// What they made to admit others ends with their access (ADR 0354).
func TestTheirJoinLinkAndInvitationsEnd(t *testing.T) {
	env := testhelper.Setup(t)
	nadia := env.SiteActor(t, fixtures.HarborOrgOwnerNadiaEmail)
	wes := env.SiteActor(t, fixtures.HarborWorkspaceOwnerWesEmail)
	bakery := testhelper.EID[siteapi.EntityID](fixtures.HarborBakeryID)
	// test writes: the Join link and the Invitation are what the Deactivation is to end
	_, linkToken := makeJoinLink(t, wes, bakery, false)
	_, err := wes.SiteInvitationsCreate(t.Context(),
		&siteapi.SiteCreateInvitationInput{Emails: []siteapi.SiteInvitationAddress{"friend@example.com"}, Role: siteapi.SiteInvitableRoleMember},
		siteapi.SiteInvitationsCreateParams{WorkspaceID: bakery})
	require.NoError(t, err)

	err = deactivateEverywhere(t, nadia, harborOrganization, fixtures.HarborWorkspaceOwnerWesID)

	require.NoError(t, err)
	team := harborTeam(t, env, bakery, fixtures.HarborOrgOwnerNadiaEmail)
	invited := lo.Map(team, func(i siteapi.SiteInvitationResource, _ int) string { return string(i.Email) })
	assert.NotContains(t, invited, "friend@example.com")
	_, err = env.SiteAnonymous(t).SitePublicJoinLinksLookup(t.Context(), siteapi.SitePublicJoinLinksLookupParams{Token: linkToken})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

// inviteTessBackIntoCycles takes Tess out of Cycles and invites her there again, answering the
// accept token.
func inviteTessBackIntoCycles(t *testing.T, env *testhelper.TestEnv) string {
	t.Helper()
	wes := env.SiteActor(t, fixtures.HarborWorkspaceOwnerWesEmail)
	cycles := testhelper.EID[siteapi.EntityID](fixtures.HarborCyclesID)
	membership := idStr(fixtures.HarborTessCyclesMembershipID)
	// test writes: they make Tess a person of the Organization with an Invitation to accept
	_, err := wes.SiteMembershipsDeactivate(t.Context(), siteapi.SiteMembershipsDeactivateParams{WorkspaceID: cycles, MembershipID: membership})
	require.NoError(t, err)
	// test writes: as above
	err = wes.SiteMembershipsDelete(t.Context(), siteapi.SiteMembershipsDeleteParams{WorkspaceID: cycles, MembershipID: membership})
	require.NoError(t, err)
	_, token := invitedByNadia(t, env, fixtures.HarborTessEmail,
		[]siteapi.SiteOrganizationInvitationWorkspace{into(cycles, siteapi.SiteInvitableRoleMember)})
	return token
}

func TestTheirPendingInvitationEnds(t *testing.T) {
	env := testhelper.Setup(t)
	token := inviteTessBackIntoCycles(t, env)

	err := deactivateEverywhere(t, env.SiteActor(t, fixtures.HarborOrgOwnerNadiaEmail), harborOrganization, fixtures.HarborTessID)

	require.NoError(t, err)
	err = acceptInvitation(t, env.SiteActor(t, fixtures.HarborTessEmail), token, &siteapi.SiteAcceptInvitationInput{})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

// Tess accepts an Invitation into Cycles while she is Deactivated everywhere: whichever of the two
// goes first, she is left in no Workspace of the Organization.
func TestADeactivationEverywhereBesideAnAcceptanceLeavesNoAccess(t *testing.T) {
	for name, tc := range map[string]struct {
		order      []string
		acceptance int
	}{
		"the acceptance first":   {order: []string{"acceptance", "deactivation"}, acceptance: http.StatusOK},
		"the deactivation first": {order: []string{"deactivation", "acceptance"}, acceptance: http.StatusNotFound},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t, testhelper.Committed())
			token := inviteTessBackIntoCycles(t, env)
			tess := env.SiteActor(t, fixtures.HarborTessEmail)
			nadia := env.SiteActor(t, fixtures.HarborOrgOwnerNadiaEmail)
			module := testhelper.Module[*invitations.Module](env)
			pending, err := module.PendingInvitation(t.Context(), token)
			require.NoError(t, err)
			release := env.HoldOpen(t, env.DB.Scoped(fixtures.HarborCyclesID), func(ts *ent.Scoped) error {
				_, err := module.LockPendingIn(t.Context(), ts, pending)
				return err
			})
			writers := map[string]func() error{
				"acceptance": func() error { return acceptInvitation(t, tess, token, &siteapi.SiteAcceptInvitationInput{}) },
				"deactivation": func() error {
					return deactivateEverywhere(t, nadia, harborOrganization, fixtures.HarborTessID)
				},
			}

			errs := env.QueueBehind(t, release, lo.Map(tc.order, func(name string, _ int) testhelper.Writer {
				return testhelper.Writer{Name: name, Run: writers[name]}
			})...)

			require.NoError(t, errs["deactivation"])
			status := siteStatusOf(errs["acceptance"])
			assert.Equal(t, tc.acceptance, status)
			seen := workspaceIDs(t, tess)
			assert.Equal(t, []siteapi.EntityID{testhelper.EID[siteapi.EntityID](fixtures.TessStudioID)}, seen)
		})
	}
}

// siteStatusOf is the status a call of the frontend's API answered: 200 for none refused.
func siteStatusOf(err error) int {
	if refused, ok := errors.AsType[*siteapi.SiteErrorStatusCodeWithHeaders](err); ok {
		return refused.StatusCode
	}
	return lo.Ternary(err == nil, http.StatusOK, 0)
}

// John and the second user of Acme's Organization both own it.
func TestAnOrganizationOwnerIsNotDeactivatedEverywhere(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	organization := testhelper.EID[siteapi.EntityID](fixtures.AcmeOrganizationID)
	before := workspaceIDs(t, john)

	for name, userID := range map[string]int64{"themself": fixtures.OwnerJohnID, "another owner": 23} {
		_, err := previewDeactivation(t, john, organization, userID)
		testhelper.SiteRefusal(t, err, http.StatusConflict, name)
		err = deactivateEverywhere(t, john, organization, userID)
		testhelper.SiteRefusal(t, err, http.StatusConflict, name)
	}

	after := workspaceIDs(t, john)
	assert.Equal(t, before, after)
	entries := env.AuditEntries(t, fixtures.AcmeID, auditaction.MembershipDeactivate)
	assert.Empty(t, entries)
}

func TestADeactivationEverywhereIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	nadia := env.SiteActor(t, fixtures.HarborOrgOwnerNadiaEmail)

	err := deactivateEverywhere(t, nadia, harborOrganization, fixtures.OwnerJohnID)
	testhelper.SiteRefusal(t, err, http.StatusNotFound, "a person of another Organization")
	_, err = previewDeactivation(t, nadia, harborOrganization, fixtures.OwnerJohnID)
	testhelper.SiteRefusal(t, err, http.StatusNotFound)

	err = deactivateEverywhere(t, env.SiteActor(t, fixtures.HarborWorkspaceOwnerWesEmail), harborOrganization, fixtures.HarborTessID)
	testhelper.SiteRefusal(t, err, http.StatusNotFound, "a Workspace's Owner with no role in the Organization")
}

// On selfhosted whoever is deactivated may be creating a Workspace of the Organization at that
// moment: it is waited for, and reached too.
func TestADeactivationEverywhereReachesAWorkspaceCreatedMeanwhile(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithMode(config.ModeSelfHosted), testhelper.Committed())
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	creator, err := env.DB.User.Get(t.Context(), fixtures.MemberMaryID)
	require.NoError(t, err)
	held, let, ended := make(chan struct{}), make(chan struct{}), make(chan error, 1)
	go func() {
		ctx := context.WithoutCancel(t.Context())
		ended <- env.Bus.WithinTx(ctx, func(tx *ent.Client) error {
			// test writes: the creation in flight is what the Deactivation is raced against
			_, err := testhelper.Module[*organizations.Module](env).CreateWorkspaceIn(ctx, tx,
				organizations.CreateWorkspaceInput{Creator: creator, Name: "Meanwhile"})
			close(held)
			<-let
			return err
		})
	}()
	testhelper.Receive(t, held, "the Workspace is written")

	errs := env.QueueBehind(t, func() { close(let) }, testhelper.Writer{Name: "deactivate", Run: func() error {
		return deactivateEverywhere(t, john, acmeOrganization, fixtures.MemberMaryID)
	}})

	created := testhelper.Receive(t, ended, "the creation commits")
	require.NoError(t, created)
	require.NoError(t, errs["deactivate"])
	left, err := mary.SiteWorkspacesList(t.Context())
	require.NoError(t, err)
	assert.Equal(t, []siteapi.EntityID{testhelper.EID[siteapi.EntityID](fixtures.GlobexID)}, listedWorkspaceIDs(left))
}

// wesInvites makes Nadia an Owner beside Wes in each of his Workspaces, so that he may go, and
// answers an Invitation he sent from the team of one.
func wesInvites(t *testing.T, env *testhelper.TestEnv, nadia, wes *siteapi.Client) siteapi.EntityID {
	t.Helper()
	for _, ws := range []int64{fixtures.HarborBakeryID, fixtures.HarborCyclesID, fixtures.HarborDentalID} {
		err := takeOwnership(t, nadia, fixtures.HarborOrganizationID, ws)
		require.NoError(t, err)
	}
	bakery := testhelper.EID[siteapi.EntityID](fixtures.HarborBakeryID)
	// test writes: the Invitation is what the Deactivation and the deletion both end
	_, err := wes.SiteInvitationsCreate(t.Context(),
		&siteapi.SiteCreateInvitationInput{Emails: []siteapi.SiteInvitationAddress{"friend@example.com"}, Role: siteapi.SiteInvitableRoleMember},
		siteapi.SiteInvitationsCreateParams{WorkspaceID: bakery})
	require.NoError(t, err)
	sent, found := invitationTo(t, env, bakery, "friend@example.com")
	require.True(t, found)
	return sent.ID
}

// Wes deletes himself while Nadia deactivates him everywhere: the deletion waits for the
// Deactivation on his User, before either holds what the other needs.
func TestADeactivationEverywhereAndTheirOwnDeletionTakeTurns(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	nadia := env.SiteActor(t, fixtures.HarborOrgOwnerNadiaEmail)
	wes := env.SiteActor(t, fixtures.HarborWorkspaceOwnerWesEmail)
	id := wesInvites(t, env, nadia, wes)
	proven, err := proveUser(t, env, wes, &deleteUserInput{CurrentPassword: siteapi.NewOptString(fixtures.HarborWorkspaceOwnerWesPassword)})
	require.NoError(t, err)
	release := holdInvitation(t, env, id)

	errs := env.QueueBehind(t, release,
		testhelper.Writer{Name: "deactivate", Run: func() error {
			return deactivateEverywhere(t, nadia, harborOrganization, fixtures.HarborWorkspaceOwnerWesID)
		}},
		testhelper.Writer{Name: "delete", Run: func() error {
			// test writes: the deletion is the writer under test
			_, err := proven.SiteUserDeleteMe(t.Context())
			return err
		}},
	)

	require.NoError(t, errs["deactivate"])
	require.NoError(t, errs["delete"])
}

// The preview says that Wes's Invitation would end while another change holds it: it only reads.
func TestThePreviewOfADeactivationWaitsForNoInvitation(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	nadia := env.SiteActor(t, fixtures.HarborOrgOwnerNadiaEmail)
	id := wesInvites(t, env, nadia, env.SiteActor(t, fixtures.HarborWorkspaceOwnerWesEmail))
	release := holdInvitation(t, env, id)
	defer release()
	answered := make(chan error, 1)

	go func() {
		_, err := previewDeactivation(t, nadia, harborOrganization, fixtures.HarborWorkspaceOwnerWesID)
		answered <- err
	}()

	err := testhelper.Receive(t, answered, "the preview answers while the Invitation is held")
	require.NoError(t, err)
}
