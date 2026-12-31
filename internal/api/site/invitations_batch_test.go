package site_test

import (
	"path"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/memberrole"
)

// A pending Invitation is renewed with the new Role, a repeated address counts once, and a member is skipped.
func TestSiteInvitationsCreateOfSeveralAddressesAnswersEachLinkAndTheSkippedOnes(t *testing.T) {
	env := testhelper.Setup(t)
	abe := env.SiteActor(t, fixtures.TidewaterManagerAbeEmail)
	params := siteapi.SiteInvitationsCreateParams{WorkspaceID: eid(fixtures.TidewaterMillID)}
	form := fakeInvitationForm(gofakeit.New(1))
	form.Emails = []siteapi.SiteInvitationAddress{
		"New1@acme.test", fixtures.TidewaterMemberJoyEmail, "new2@acme.test", " new1@acme.test", fixtures.InvitationTidewaterMillTeamEmail,
	}
	form.Role = siteapi.SiteInvitableRoleAdmin

	res, err := abe.SiteInvitationsCreate(t.Context(), form, params)

	require.NoError(t, err)
	invited := lo.Map(res.Invitations, func(i siteapi.SiteIssuedInvitation, _ int) string {
		return string(i.Resource.Email) + ": " + string(i.Resource.Role)
	})
	require.Equal(t, []string{"new1@acme.test: admin", "new2@acme.test: admin", "friend@guild.test: admin"}, invited)
	assert.Equal(t, []siteapi.SiteSkippedInvitation{{Email: fixtures.TidewaterMemberJoyEmail, Reason: siteapi.SiteInvitationSkipReasonAlreadyMember}}, res.Skipped)
	links := lo.Map(res.Invitations, func(i siteapi.SiteIssuedInvitation, _ int) string { return i.InviteURL })
	different := lo.Uniq(links)
	assert.Equal(t, links, different)
	assert.Contains(t, links[0], "/invitations/")
	assert.Equal(t, eid(fixtures.InvitationTidewaterMillTeamID), res.Invitations[2].Resource.ID)
	renewed := storedInvitation(t, env, fixtures.InvitationTidewaterMillTeamID)
	assert.Equal(t, credentials.HashSecret(path.Base(links[2])), renewed.TokenHash)
	places := invitedPlaces(t, env, fixtures.InvitationTidewaterMillTeamID)
	assert.Equal(t, map[int64]memberrole.Invited{fixtures.TidewaterMillID: memberrole.InvitedAdmin}, places)
	mail := env.SystemMail.Messages()
	mailedTo := lo.Map(mail, func(message messaging.EmailMessage, _ int) string { return message.To })
	assert.ElementsMatch(t, []string{"new1@acme.test", "new2@acme.test", "friend@guild.test"}, mailedTo)
}

func TestSiteInvitationsResendRenewsAPendingInvitationAndShowsItsNewLink(t *testing.T) {
	env := testhelper.Setup(t)
	gus := env.SiteActor(t, fixtures.TidewaterAdminGusEmail)
	params := siteapi.SiteInvitationsResendParams{WorkspaceID: eid(fixtures.TidewaterMillID), InvitationID: eid(fixtures.InvitationTidewaterMillTeamID)}

	resent, err := gus.SiteInvitationsResend(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, eid(fixtures.InvitationTidewaterMillTeamID), resent.Resource.ID)
	assert.Equal(t, siteapi.SiteInvitableRoleMember, resent.Resource.Role)
	link := path.Base(resent.InviteURL)
	assert.NotEqual(t, fixtures.InvitationTidewaterMillTeamToken, link)
	renewed := storedInvitation(t, env, fixtures.InvitationTidewaterMillTeamID)
	assert.Equal(t, credentials.HashSecret(link), renewed.TokenHash)
	mail := env.SystemMail.Messages()
	mailedTo := lo.Map(mail, func(message messaging.EmailMessage, _ int) string { return message.To })
	assert.Equal(t, []string{fixtures.InvitationTidewaterMillTeamEmail}, mailedTo)
}
