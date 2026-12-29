package site_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/invitation"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/postgres"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func mintOrganizationToken(t *testing.T, c *siteapi.Client, name string) (*siteapi.SiteCreateOrganizationTokenResponse, error) {
	t.Helper()
	// test writes: the token is made as a person makes it: every caller asserts its outcome
	return c.SiteOrganizationTokensCreate(t.Context(), &siteapi.SiteCreateOrganizationTokenInput{
		Name: siteapi.Name(name), Scopes: []siteapi.OrganizationTokenScope{siteapi.OrganizationTokenScopeWorkspacesRead},
	}, siteapi.SiteOrganizationTokensCreateParams{OrganizationID: harborOrganization})
}

// Devon is an Organization Owner when their write is admitted, and Nadia's removal of them commits
// first: the write reads the role again, under the lock of the removal, and is refused.
func TestAWriteMadeAsItsOrganizationOwnerIsRemovedIsRefused(t *testing.T) {
	type write func(t *testing.T, devon *siteapi.Client, made siteapi.EntityID, revision siteapi.Revision) error
	for name, run := range map[string]write{
		"taking ownership of a Workspace": func(t *testing.T, devon *siteapi.Client, _ siteapi.EntityID, _ siteapi.Revision) error {
			t.Helper()
			return takeOwnership(t, devon, fixtures.HarborOrganizationID, fixtures.HarborBakeryID)
		},
		"making a token": func(t *testing.T, devon *siteapi.Client, _ siteapi.EntityID, _ siteapi.Revision) error {
			t.Helper()
			_, err := mintOrganizationToken(t, devon, "devon's")
			return err
		},
		"revoking a token": func(t *testing.T, devon *siteapi.Client, made siteapi.EntityID, _ siteapi.Revision) error {
			t.Helper()
			// test writes: the revocation is the operation under test
			return devon.SiteOrganizationTokensRevoke(t.Context(), siteapi.SiteOrganizationTokensRevokeParams{OrganizationID: harborOrganization, TokenID: made})
		},
		"renaming the Organization": func(t *testing.T, devon *siteapi.Client, _ siteapi.EntityID, revision siteapi.Revision) error {
			t.Helper()
			// test writes: the rename is the operation under test
			_, err := devon.SiteOrganizationsUpdate(t.Context(), &siteapi.SiteUpdateOrganizationInput{Name: "Devon's", Revision: revision},
				siteapi.SiteOrganizationsUpdateParams{OrganizationID: harborOrganization})
			return err
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t, testhelper.Committed())
			nadia := env.SiteActor(t, fixtures.HarborOrgOwnerNadiaEmail)
			appointed := appoint(t, nadia, fixtures.HarborDevonID)
			require.NoError(t, appointed)
			devon := env.SiteActor(t, fixtures.HarborDevonEmail)
			made, err := mintOrganizationToken(t, nadia, "nadia's")
			require.NoError(t, err)
			before, err := nadia.SiteOrganizationsGet(t.Context(), siteapi.SiteOrganizationsGetParams{OrganizationID: harborOrganization})
			require.NoError(t, err)
			roles := workspaceRoles(t, devon)

			errs := env.QueueBehindKey(t, postgres.OrganizationOwnersKey(fixtures.HarborOrganizationID),
				testhelper.Writer{Name: "remove", Run: func() error { return removeOwner(t, nadia, fixtures.HarborDevonID) }},
				testhelper.Writer{Name: "write", Run: func() error { return run(t, devon, made.Resource.ID, before.Revision) }},
			)

			require.NoError(t, errs["remove"])
			testhelper.SiteRefusal(t, errs["write"], http.StatusForbidden)
			after, err := nadia.SiteOrganizationsGet(t.Context(), siteapi.SiteOrganizationsGetParams{OrganizationID: harborOrganization})
			require.NoError(t, err)
			assert.Equal(t, before.Name, after.Name)
			tokens, err := nadia.SiteOrganizationTokensList(t.Context(), siteapi.SiteOrganizationTokensListParams{OrganizationID: harborOrganization})
			require.NoError(t, err)
			revoked := lo.Map(tokens, func(token siteapi.SiteOrganizationTokenResource, _ int) bool { return !token.RevokedAt.Null })
			assert.Equal(t, []bool{false}, revoked, "Nadia's token alone, still active")
			rolesAfter := workspaceRoles(t, devon)
			assert.Equal(t, roles, rolesAfter)
		})
	}
}

// The change holds the Organization before it locks a role's or an Invitation's row, so it waits
// for the deletion's lock there, and the two do not deadlock.
func TestAChangeOfAnInvitationAndTheDeletionOfItsOrganizationTakeTurns(t *testing.T) {
	for name, change := range map[string]func(t *testing.T, c *siteapi.Client, id siteapi.EntityID) error{
		"a resend": func(t *testing.T, c *siteapi.Client, id siteapi.EntityID) error {
			t.Helper()
			// test writes: the resend is the operation under test
			_, err := c.SiteOrganizationInvitationsResend(t.Context(), siteapi.SiteOrganizationInvitationsResendParams{OrganizationID: harborOrganization, InvitationID: id})
			return err
		},
		"a revocation": func(t *testing.T, c *siteapi.Client, id siteapi.EntityID) error {
			t.Helper()
			// test writes: the revocation is the operation under test
			return c.SiteOrganizationInvitationsDelete(t.Context(), siteapi.SiteOrganizationInvitationsDeleteParams{OrganizationID: harborOrganization, InvitationID: id})
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t, testhelper.Committed())
			nadia := env.SiteActor(t, fixtures.HarborOrgOwnerNadiaEmail)
			wes := env.SiteActor(t, fixtures.HarborWorkspaceOwnerWesEmail)
			for _, ws := range []int64{fixtures.HarborBakeryID, fixtures.HarborCyclesID, fixtures.HarborDentalID} {
				deleteWorkspace(t, wes, ws)
			}
			id, _ := invitedToBilling(t, env, accountant)

			errs := deletionMeets(t, env, nadia, fixtures.HarborOrganizationID,
				testhelper.Writer{Name: "change", Run: func() error { return change(t, nadia, id) }})

			assert.NoError(t, errs["change"])
			assert.NoError(t, errs["delete"])
		})
	}
}

// holdInvitation holds the row of the pending Invitation id in a transaction of its own until
// release is called.
func holdInvitation(t *testing.T, env *testhelper.TestEnv, id siteapi.EntityID) (release func()) {
	t.Helper()
	return env.HoldOpen(t, env.DB.Scoped(fixtures.HarborBakeryID), func(ts *ent.Scoped) error {
		u, err := env.Bus.UnscopedIn(ts)
		if err != nil {
			return err
		}
		// test writes: the row is held so that the writers wait for it
		_, err = u.Invitation.Query().Where(invitation.ID(testhelper.Key(id))).ForUpdate().Only(t.Context())
		return err
	})
}

// The acceptance holds the Invitation's row when the resend reads it: the resend waits, then finds it
// accepted, and mails no dead link.
func TestAResendThatMeetsTheAcceptanceOfABillingInvitationFindsNone(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	id, token := invitedToBilling(t, env, accountant)
	nadia := env.SiteActor(t, fixtures.HarborOrgOwnerNadiaEmail)
	anonymous := env.SiteAnonymous(t)
	release := holdInvitation(t, env, id)

	errs := env.QueueBehind(t, release,
		testhelper.Writer{Name: "accept", Run: func() error {
			return acceptInvitation(t, anonymous, token, &siteapi.SiteAcceptInvitationInput{
				Name: siteapi.NewOptUserName("Ada Lovelace"), Password: siteapi.NewOptString(formPassword),
				SignupItems: testhelper.RequiredSignupAnswers(),
			})
		}},
		testhelper.Writer{Name: "resend", Run: func() error {
			// test writes: the resend is the operation under test
			_, err := nadia.SiteOrganizationInvitationsResend(t.Context(), siteapi.SiteOrganizationInvitationsResendParams{OrganizationID: harborOrganization, InvitationID: id})
			return err
		}},
	)

	require.NoError(t, errs["accept"])
	testhelper.SiteRefusal(t, errs["resend"], http.StatusNotFound)
	log := billingLog(t, env)
	assert.Equal(t, []string{
		"organization.billing_member_invite by " + fixtures.HarborOrgOwnerNadiaName,
		"organization.billing_member_add by Ada Lovelace",
	}, log)
}

// Devon invited two addresses, and Nadia takes his role while she invites the same two in the
// opposite order: both lock the Invitations by their ids, whatever order the addresses came in.
func TestABatchAndTheEndOfAnOwnersRoleTakeTurnsOverTheSameInvitations(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	nadia := env.SiteActor(t, fixtures.HarborOrgOwnerNadiaEmail)
	err := appoint(t, nadia, fixtures.HarborDevonID)
	require.NoError(t, err)
	const first, second = "first@example.com", "second@example.com"
	sent, err := inviteFromHarbor(t, env.SiteActor(t, fixtures.HarborDevonEmail), threeOfHarbor(), first, second)
	require.NoError(t, err)
	release := holdInvitation(t, env, sent.Invitations[0].ID)

	errs := env.QueueBehind(t, release,
		testhelper.Writer{Name: "remove", Run: func() error { return removeOwner(t, nadia, fixtures.HarborDevonID) }},
		testhelper.Writer{Name: "invite", Run: func() error {
			_, err := inviteFromHarbor(t, nadia, threeOfHarbor(), second, first)
			return err
		}},
	)

	require.NoError(t, errs["remove"])
	require.NoError(t, errs["invite"])
	for _, address := range []string{first, second} {
		_, pending := invitationTo(t, env, testhelper.EID[siteapi.EntityID](fixtures.HarborBakeryID), address)
		assert.True(t, pending, "%s is invited by Nadia", address)
	}
}
