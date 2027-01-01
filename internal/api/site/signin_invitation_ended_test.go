package site_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/pagelinks"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/signinreason"
)

// revokeAsTheUserIsCreated is an ent hook that revokes the Invitation id just before a User is
// written: the sign-in has read it as pending by then.
func revokeAsTheUserIsCreated(id int64) ent.Hook {
	return func(next ent.Mutator) ent.Mutator {
		return ent.MutateFunc(func(ctx context.Context, m ent.Mutation) (ent.Value, error) {
			if u, ok := m.(*ent.UserMutation); ok && m.Op().Is(ent.OpCreate) {
				// test writes: a concurrent revocation simulated inside a hook is the race under test
				if err := testhelper.UnscopedOf(u.Client()).Invitation.DeleteOneID(id).Exec(ctx); err != nil {
					return nil, err
				}
			}
			return next.Mutate(ctx, m)
		})
	}
}

func TestSigninAnInvitationRevokedBeforeTheUserIsWrittenCreatesNobodyOnAClosedInstance(t *testing.T) {
	// No Sign-up items, so the callback creates the User itself.
	env, fake := signinEnv(t, testhelper.WithMode(config.ModeSelfHosted),
		testhelper.WithFirstRunKeeping("users.yml", "workspaces.yml", "memberships.yml", "invitations.yml", "invitation_workspaces.yml"))
	env.DB.User.Use(revokeAsTheUserIsCreated(fixtures.InvitationAcmeNinaID))

	params := signinReturn(t, env, fake, "google", newcomer, signinFromInvitation(fixtures.InvitationAcmeNinaToken))

	refused, err := env.SiteAnonymous(t).SiteAuthSignInProviderCallback(t.Context(), params)

	require.NoError(t, err)
	landing := signinLandingOf(t, refused.Location)
	assert.Equal(t, signinRefusedOn(pagelinks.InvitationsToken(fixtures.InvitationAcmeNinaToken).String(), signinreason.InvitationInvalid), landing)
	assertSigninNoSession(t, refused.SetCookie)
	made := signupUserIDs(t, env, newcomer.Email)
	assert.Empty(t, made)
}
