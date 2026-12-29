package site_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/invitation"
	"github.com/getsphericon/sphericon/ent/organization"
	"github.com/getsphericon/sphericon/ent/organizationhold"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/organizations"
	"github.com/getsphericon/sphericon/internal/domain/sending/holds"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/workspacedeletion"
)

// Bluth Group has no live Workspace: Bluth, deleted five days ago, is its only one, and Dan is its
// only Organization Owner.
const (
	bluthOrganizationID = 12

	blockMessage = "Settle the account first."
	blockURL     = "https://account.example.test/settle"
)

func deleteOrganization(t *testing.T, c *siteapi.Client, id int64) error {
	t.Helper()
	// test writes: the deletion is the operation under test: every caller asserts its outcome
	return c.SiteOrganizationsDelete(t.Context(), siteapi.SiteOrganizationsDeleteParams{OrganizationID: organizationID(id)})
}

func previewOrganizationDeletion(t *testing.T, c *siteapi.Client, id int64) *siteapi.SiteOrganizationDeletion {
	t.Helper()
	preview, err := c.SiteOrganizationsPreviewDeletion(t.Context(), siteapi.SiteOrganizationsPreviewDeletionParams{OrganizationID: organizationID(id)})
	require.NoError(t, err)
	return preview
}

func deletionNames(list []siteapi.SiteOrganizationDeletionWorkspace) []string {
	return lo.Map(list, func(w siteapi.SiteOrganizationDeletionWorkspace, _ int) string { return w.Name })
}

func setBlock(t *testing.T, env *testhelper.TestEnv, id int64) error {
	t.Helper()
	// test writes: an Edition sets the block, core has no endpoint for it, and what it holds back is under test
	return testhelper.Module[*organizations.Module](env).SetDeletionBlock(t.Context(), organizations.SetDeletionBlockInput{
		OrganizationID: id, Key: "account",
		Message: blockMessage, ActionURL: new(blockURL),
	})
}

func erase(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	// test writes: the erasure job is what takes the deleted Workspaces away
	_, err := testhelper.Module[*workspacedeletion.UseCase](env).EraseDue(t.Context())
	require.NoError(t, err)
}

func restoreWorkspace(t *testing.T, c *siteapi.Client, id int64) error {
	t.Helper()
	// test writes: the restore is the operation under test: every caller asserts its outcome
	_, err := c.SiteWorkspaceDeletionsRestore(t.Context(), siteapi.SiteWorkspaceDeletionsRestoreParams{WorkspaceID: testhelper.EID[siteapi.EntityID](id)})
	return err
}

func TestAnOrganizationWithNoWorkspaceIsDeletedAndItsPagesAreGone(t *testing.T) {
	env := testhelper.Setup(t)
	dan := env.SiteActor(t, fixtures.DeletedWorkspaceOwnerDanEmail)
	done := deleteOrganization(t, dan, bluthOrganizationID)
	require.NoError(t, done)
	erase(t, env)

	_, readErr := dan.SiteOrganizationsGet(t.Context(), siteapi.SiteOrganizationsGetParams{OrganizationID: organizationID(bluthOrganizationID)})
	listed := organizationsOfMe(t, dan)
	offer := namingOffer(t, dan)

	testhelper.SiteRefusal(t, readErr, http.StatusNotFound)
	assert.Empty(t, listed)
	assert.True(t, offer.Due, "a person left with no Membership and no role names an Organization")
	entries := env.OrganizationAuditEntries(t, bluthOrganizationID, "organization.delete")
	actors := lo.Map(entries, func(e *ent.OrganizationAuditEntry, _ int) string { return lo.FromPtr(e.ActorName) })
	assert.Equal(t, []string{fixtures.DeletedWorkspaceOwnerDanName}, actors)
	tombstone, err := env.DB.Organization.Query().Where(organization.ID(bluthOrganizationID)).Only(t.Context())
	require.NoError(t, err)
	assert.Empty(t, tombstone.Name)
}

func TestAnOrganizationWithALiveWorkspaceIsNotDeletedAndTheWorkspaceIsNamed(t *testing.T) {
	env := testhelper.Setup(t)
	nadia := env.SiteActor(t, fixtures.HarborOrgOwnerNadiaEmail)

	preview := previewOrganizationDeletion(t, nadia, fixtures.HarborOrganizationID)
	err := deleteOrganization(t, nadia, fixtures.HarborOrganizationID)

	assert.Equal(t, []string{"Harbor Bakery", "Harbor Cycles", "Harbor Dental"}, deletionNames(preview.LiveWorkspaces))
	assert.Equal(t, []string{"Harbor Florist"}, deletionNames(preview.DeletedWorkspaces))
	problem := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Contains(t, testhelper.SiteMessage(problem), "Harbor Bakery, Harbor Cycles, Harbor Dental")
	still := organizationsOfMe(t, nadia)
	assert.Equal(t, []string{"Harbor Agency owner"}, still)
}

func TestADeletionBlockHoldsTheDeletionBackUntilItIsCleared(t *testing.T) {
	env := testhelper.Setup(t)
	dan := env.SiteActor(t, fixtures.DeletedWorkspaceOwnerDanEmail)
	done := setBlock(t, env, bluthOrganizationID)
	require.NoError(t, done)

	preview := previewOrganizationDeletion(t, dan, bluthOrganizationID)
	refused := deleteOrganization(t, dan, bluthOrganizationID)

	shown := lo.Map(preview.Blocks, func(b siteapi.SiteOrganizationDeletionBlock, _ int) string {
		url, _ := b.ActionURL.Get()
		return b.Message + " " + string(url)
	})
	assert.Equal(t, []string{blockMessage + " " + blockURL}, shown)
	problem := testhelper.SiteRefusal(t, refused, http.StatusConflict)
	assert.Contains(t, testhelper.SiteMessage(problem), blockMessage)
	assert.Contains(t, testhelper.SiteMessage(problem), blockURL)

	// test writes: the setter clears its block
	require.NoError(t, testhelper.Module[*organizations.Module](env).ClearDeletionBlock(t.Context(),
		organizations.DeletionBlockKey{OrganizationID: bluthOrganizationID, Key: "account"}))

	done2 := deleteOrganization(t, dan, bluthOrganizationID)
	require.NoError(t, done2)
}

func TestAWorkspaceDeletedYesterdayIsNamedErasedAndNotRestored(t *testing.T) {
	env := testhelper.Setup(t)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	deleteWorkspace(t, jane, fixtures.GlobexID)

	preview := previewOrganizationDeletion(t, jane, fixtures.GlobexOrganizationID)
	done := deleteOrganization(t, jane, fixtures.GlobexOrganizationID)
	require.NoError(t, done)
	restoreErr := restoreWorkspace(t, jane, fixtures.GlobexID)
	restorable, err := jane.SiteWorkspaceDeletionsList(t.Context())
	require.NoError(t, err)
	erase(t, env)

	assert.Equal(t, []string{"Globex"}, deletionNames(preview.DeletedWorkspaces))
	testhelper.SiteRefusal(t, restoreErr, http.StatusConflict)
	assert.Empty(t, restorable)
	ws, err := env.DB.Workspace.Get(t.Context(), fixtures.GlobexID)
	require.NoError(t, err)
	assert.NotNil(t, ws.ErasedAt)
}

func TestRolesInvitationsAndHoldsEndWithTheOrganization(t *testing.T) {
	env := testhelper.Setup(t)
	nadia := env.SiteActor(t, fixtures.HarborOrgOwnerNadiaEmail)
	bo := env.SiteActor(t, fixtures.HarborBillingBoEmail)
	wes := env.SiteActor(t, fixtures.HarborWorkspaceOwnerWesEmail)
	holdOrganization(t, env, fixtures.HarborOrganizationID, "review")
	for _, id := range []int64{fixtures.HarborBakeryID, fixtures.HarborCyclesID, fixtures.HarborDentalID} {
		deleteWorkspace(t, wes, id)
	}

	done := deleteOrganization(t, nadia, fixtures.HarborOrganizationID)
	require.NoError(t, done)

	ofNadia, ofBo := organizationsOfMe(t, nadia), organizationsOfMe(t, bo)
	assert.Empty(t, ofNadia)
	assert.Empty(t, ofBo)
	_, linkErr := bo.SiteOrganizationsCreateAccountLinkToken(t.Context(),
		siteapi.SiteOrganizationsCreateAccountLinkTokenParams{OrganizationID: organizationID(fixtures.HarborOrganizationID)})
	testhelper.SiteRefusal(t, linkErr, http.StatusNotFound)
	pending, err := env.DB.Invitation.Query().
		Where(invitation.OrganizationID(fixtures.HarborOrganizationID), invitation.AcceptedAtIsNil()).IDs(t.Context())
	require.NoError(t, err)
	assert.Empty(t, pending)
	held, err := env.DB.OrganizationHold.Query().Where(organizationhold.OrganizationID(fixtures.HarborOrganizationID)).IDs(t.Context())
	require.NoError(t, err)
	assert.Empty(t, held)

	// An outside service can put neither a hold nor a block on what is deleted.
	done2 := setBlock(t, env, fixtures.HarborOrganizationID)
	require.ErrorIs(t, done2, organizations.ErrNotFound)
	// test writes: the hold's refusal is under test
	_, err = testhelper.Module[*holds.Holds](env).SetOnOrganization(t.Context(), holds.SetOnOrganizationInput{
		OrganizationID: fixtures.HarborOrganizationID, Actor: staffActor,
		Hold: holds.SetInput{Key: "late", SetBy: "service-a", Hold: holds.Input{
			ReasonCode: "review", Message: organizationHoldMessage, ExpiresAt: time.Now().Add(time.Hour),
		}},
	})
	require.ErrorIs(t, err, organizations.ErrNotFound)
}

func TestAfterTheDeletionANewWorkspaceGoesToANewOrganization(t *testing.T) {
	env := testhelper.Setup(t)
	dan := env.SiteActor(t, fixtures.DeletedWorkspaceOwnerDanEmail)
	done := deleteOrganization(t, dan, bluthOrganizationID)
	require.NoError(t, done)

	offer := newWorkspaceOffer(t, dan)
	_, intoDeleted := createIn(t, dan, siteapi.SiteCreateWorkspaceInput{Name: "Back", OrganizationID: siteapi.NewOptEntityID(organizationID(bluthOrganizationID))})

	assert.True(t, offer.OrganizationNameRequired)
	assert.Empty(t, offer.Organizations)
	testhelper.SiteRefusal(t, intoDeleted, http.StatusNotFound)
}

func TestThePlacingStepPutsNoWorkspaceInADeletedOrganization(t *testing.T) {
	env := testhelper.Setup(t)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	deleteWorkspace(t, jane, fixtures.GlobexID)
	done := deleteOrganization(t, jane, fixtures.GlobexOrganizationID)
	require.NoError(t, done)
	inTx(t, env, func(tx *ent.Client) error {
		// test writes: a Workspace the release before this one makes has no Organization (ADR 0368)
		return tx.Workspace.UpdateOneID(fixtures.GlobexID).ClearOrganizationID().Exec(t.Context())
	})

	placeWorkspaces(t, env)

	placed := organizationOf(t, env, fixtures.GlobexID)
	assert.NotEqual(t, int64(fixtures.GlobexOrganizationID), placed.ID)
}

func TestTheLastOrganizationOwnerDeletesThemselfAfterTheOrganization(t *testing.T) {
	env := testhelper.Setup(t)
	dan := env.SiteActor(t, fixtures.DeletedWorkspaceOwnerDanEmail)
	in := &deleteUserInput{Email: fixtures.DeletedWorkspaceOwnerDanEmail, CurrentPassword: siteapi.NewOptString(fixtures.DeletedWorkspaceOwnerDanPassword)}
	before := deleteUser(t, env, dan, in)
	testhelper.SiteRefusal(t, before, http.StatusBadRequest)
	done := deleteOrganization(t, dan, bluthOrganizationID)
	require.NoError(t, done)

	after := deleteUser(t, env, dan, in)

	require.NoError(t, after)
}

func TestOnlyAnOrganizationOwnerDeletesAnOrganization(t *testing.T) {
	env := testhelper.Setup(t)

	for name, want := range map[string]struct {
		email  string
		status int
	}{
		"a member of a Workspace": {fixtures.MemberMaryEmail, http.StatusNotFound},
		"a Billing member of it":  {fixtures.HarborBillingBoEmail, http.StatusForbidden},
	} {
		t.Run(name, func(t *testing.T) {
			err := deleteOrganization(t, env.SiteActor(t, want.email), fixtures.HarborOrganizationID)

			testhelper.SiteRefusal(t, err, want.status)
		})
	}
}

func TestOnSelfHostedTheOrganizationIsNotDeleted(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithMode(config.ModeSelfHosted))
	dan := env.SiteActor(t, fixtures.DeletedWorkspaceOwnerDanEmail)

	_, previewErr := dan.SiteOrganizationsPreviewDeletion(t.Context(), siteapi.SiteOrganizationsPreviewDeletionParams{OrganizationID: organizationID(bluthOrganizationID)})
	err := deleteOrganization(t, dan, bluthOrganizationID)
	me, meErr := dan.SiteUserGetMe(t.Context())

	testhelper.SiteRefusal(t, previewErr, http.StatusConflict)
	testhelper.SiteRefusal(t, err, http.StatusConflict)
	require.NoError(t, meErr)
	deletable := lo.Map(me.Organizations, func(o siteapi.SiteUserOrganization, _ int) bool { return o.DeletionAvailable })
	assert.Equal(t, []bool{false}, deletable)
}

// deletionMeets runs the deletion of the Organization id and other at the same moment, both waiting
// for the Organization's row, and answers their errors by name.
func deletionMeets(t *testing.T, env *testhelper.TestEnv, c *siteapi.Client, id int64, other testhelper.Writer) map[string]error {
	t.Helper()
	orgs := testhelper.Module[*organizations.Module](env)
	held, let, ended := make(chan struct{}), make(chan struct{}), make(chan error, 1)
	go func() {
		ctx := context.WithoutCancel(t.Context())
		ended <- env.Bus.WithinTx(ctx, func(tx *ent.Client) error {
			// test writes: the row is held so that both writers wait for it
			err := orgs.ClaimIn(ctx, tx, id)
			close(held)
			<-let
			return err
		})
	}()
	testhelper.Receive(t, held, "the Organization is claimed")
	errs := env.QueueBehind(t, func() { close(let) }, other, testhelper.Writer{Name: "delete", Run: func() error {
		// test writes: the deletion is what meets the other writer
		return c.SiteOrganizationsDelete(t.Context(), siteapi.SiteOrganizationsDeleteParams{OrganizationID: organizationID(id)})
	}})
	done := testhelper.Receive(t, ended, "the claim ends")
	require.NoError(t, done)
	return errs
}

func TestAWorkspaceRestoredAsItsOrganizationIsDeletedDoesNotStayInIt(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	dan := env.SiteActor(t, fixtures.DeletedWorkspaceOwnerDanEmail)

	errs := deletionMeets(t, env, dan, bluthOrganizationID, testhelper.Writer{Name: "restore", Run: func() error {
		return restoreWorkspace(t, dan, fixtures.BluthID)
	}})

	require.NoError(t, errs["restore"])
	testhelper.SiteRefusal(t, errs["delete"], http.StatusConflict)
}

func TestAWorkspaceCreatedAsItsOrganizationIsDeletedDoesNotStayInIt(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	dan := env.SiteActor(t, fixtures.DeletedWorkspaceOwnerDanEmail)

	errs := deletionMeets(t, env, dan, bluthOrganizationID, testhelper.Writer{Name: "create", Run: func() error {
		_, err := dan.SiteWorkspacesCreate(t.Context(), &siteapi.SiteCreateWorkspaceInput{
			Name: "Back", OrganizationID: siteapi.NewOptEntityID(organizationID(bluthOrganizationID)),
		})
		return err
	}})

	require.NoError(t, errs["create"])
	testhelper.SiteRefusal(t, errs["delete"], http.StatusConflict)
}

// bluthToken is the secret of an Organization token of Bluth's Organization, made by dan.
func bluthToken(t *testing.T, dan *siteapi.Client) string {
	t.Helper()
	// test writes: the token is made as a person makes it
	made, err := dan.SiteOrganizationTokensCreate(t.Context(), &bluthTokenInput,
		siteapi.SiteOrganizationTokensCreateParams{OrganizationID: organizationID(bluthOrganizationID)})
	require.NoError(t, err)
	return made.Token
}

// bluthTokenInput is an Organization token of Bluth's Organization that lists and creates Workspaces.
var bluthTokenInput = siteapi.SiteCreateOrganizationTokenInput{
	Name: "provisioning", Scopes: []siteapi.OrganizationTokenScope{siteapi.OrganizationTokenScopeWorkspacesRead, siteapi.OrganizationTokenScopeWorkspacesWrite},
}

func listByToken(t *testing.T, env *testhelper.TestEnv, secret string) error {
	t.Helper()
	_, err := env.ExternalWithToken(t, secret).OrganizationWorkspacesList(t.Context(), externalapi.OrganizationWorkspacesListParams{
		OrganizationID: testhelper.EID[externalapi.EntityID](bluthOrganizationID),
	})
	return err
}

func TestTheTokensOfADeletedOrganizationAuthenticateNothing(t *testing.T) {
	env := testhelper.Setup(t)
	dan := env.SiteActor(t, fixtures.DeletedWorkspaceOwnerDanEmail)
	secret := bluthToken(t, dan)
	before := listByToken(t, env, secret)
	require.NoError(t, before)

	done := deleteOrganization(t, dan, bluthOrganizationID)
	require.NoError(t, done)

	after := listByToken(t, env, secret)
	testhelper.ExternalRefusal(t, after, http.StatusUnauthorized)
}

func TestAWorkspaceCreatedByATokenAsItsOrganizationIsDeletedDoesNotStayInIt(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	dan := env.SiteActor(t, fixtures.DeletedWorkspaceOwnerDanEmail)
	script := env.ExternalWithToken(t, bluthToken(t, dan))

	errs := deletionMeets(t, env, dan, bluthOrganizationID, testhelper.Writer{Name: "create", Run: func() error {
		// test writes: the creation is what the deletion is raced against
		_, err := script.OrganizationWorkspacesCreate(context.WithoutCancel(t.Context()), &externalapi.CreateOrganizationWorkspaceInput{Name: "Meanwhile"},
			externalapi.OrganizationWorkspacesCreateParams{OrganizationID: testhelper.EID[externalapi.EntityID](bluthOrganizationID)})
		return err
	}})

	require.NoError(t, errs["create"])
	testhelper.SiteRefusal(t, errs["delete"], http.StatusConflict)
}

func TestATokenMadeAsItsOrganizationIsDeletedEndsWithIt(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	dan := env.SiteActor(t, fixtures.DeletedWorkspaceOwnerDanEmail)
	var secret string

	errs := deletionMeets(t, env, dan, bluthOrganizationID, testhelper.Writer{Name: "mint", Run: func() error {
		made, err := dan.SiteOrganizationTokensCreate(context.WithoutCancel(t.Context()), &bluthTokenInput,
			siteapi.SiteOrganizationTokensCreateParams{OrganizationID: organizationID(bluthOrganizationID)})
		if err == nil {
			secret = made.Token
		}
		return err
	}})

	require.NoError(t, errs["mint"])
	require.NoError(t, errs["delete"])
	after := listByToken(t, env, secret)
	testhelper.ExternalRefusal(t, after, http.StatusUnauthorized)
}

func TestAPendingBillingInvitationEndsWithTheOrganization(t *testing.T) {
	env := testhelper.Setup(t)
	dan := env.SiteActor(t, fixtures.DeletedWorkspaceOwnerDanEmail)
	// test writes: the invitation is made as a person makes it, and its end is under test
	_, err := dan.SiteOrganizationBillingMembersCreate(t.Context(), &siteapi.SiteCreateOrganizationBillingMemberInput{Email: "accounts@example.com"},
		siteapi.SiteOrganizationBillingMembersCreateParams{OrganizationID: organizationID(bluthOrganizationID)})
	require.NoError(t, err)

	done := deleteOrganization(t, dan, bluthOrganizationID)
	require.NoError(t, done)

	pending, err := env.DB.Invitation.Query().
		Where(invitation.OrganizationID(bluthOrganizationID), invitation.AcceptedAtIsNil()).IDs(t.Context())
	require.NoError(t, err)
	assert.Empty(t, pending)
}
