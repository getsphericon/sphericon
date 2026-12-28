package site_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func acmeInvitations() siteapi.SiteInvitationsCreateParams {
	return siteapi.SiteInvitationsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)}
}

func TestAnInviteOfSeveralAddressesAnswersEachLinkAndTheSkippedOnes(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)

	res, err := owner.SiteInvitationsCreate(t.Context(), &siteapi.SiteCreateInvitationInput{
		Emails: []siteapi.SiteInvitationAddress{"New1@acme.test", fixtures.MemberMaryEmail, "new2@acme.test", " new1@acme.test", fixtures.InvitationAcmePendingEmail},
		Role:   siteapi.SiteInvitableRoleAdmin,
	}, acmeInvitations())

	require.NoError(t, err)
	invited := make([]siteapi.EmailAddress, 0, len(res.Invitations))
	links := make([]string, 0, len(res.Invitations))
	for _, issued := range res.Invitations {
		invited = append(invited, issued.Resource.Email)
		assert.Equal(t, siteapi.SiteInvitableRoleAdmin, issued.Resource.Role)
		assert.Contains(t, issued.InviteURL, "/invitations/")
		links = append(links, issued.InviteURL)
	}
	assert.Equal(t, []siteapi.EmailAddress{"new1@acme.test", "new2@acme.test", fixtures.InvitationAcmePendingEmail}, invited, "a pending one is renewed, a repeat counts once")
	assert.ElementsMatch(t, links, lo.Uniq(links), "each has a link of its own")
	assert.Equal(t, []siteapi.SiteSkippedInvitation{{Email: fixtures.MemberMaryEmail, Reason: siteapi.SiteInvitationSkipReasonAlreadyMember}}, res.Skipped)
	mailedTo := lo.Map(env.SystemMail.Messages(), func(message messaging.EmailMessage, _ int) string { return message.To })
	assert.ElementsMatch(t, []string{"new1@acme.test", "new2@acme.test", fixtures.InvitationAcmePendingEmail}, mailedTo, "each invited address is mailed")
}

func TestAnInvalidAddressInABatchIsRefusedOnItsIndex(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)

	_, err := owner.SiteInvitationsCreate(t.Context(), &siteapi.SiteCreateInvitationInput{
		Emails: []siteapi.SiteInvitationAddress{"ok@acme.test", "fine@acme.test", "nope"}, Role: siteapi.SiteInvitableRoleMember,
	}, acmeInvitations())

	problem := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, map[string]string(problem.Fields), "emails[2]")
	assert.Empty(t, env.SystemMail.Messages(), "nobody was invited")
}

func TestABatchPastTheDailyLimitIsRefusedWholeAndSaysHowManyRemain(t *testing.T) {
	limited := testhelper.Setup(t, testhelper.WithConfig(func(c *config.Config) { c.InvitationsPerOrganizationPerDay = 2 }))
	owner := limited.SiteActor(t, fixtures.OwnerJohnEmail)
	_, err := owner.SiteInvitationsCreate(t.Context(), &siteapi.SiteCreateInvitationInput{
		Emails: []siteapi.SiteInvitationAddress{"a@acme.test", "b@acme.test", "c@acme.test"}, Role: siteapi.SiteInvitableRoleMember,
	}, acmeInvitations())

	problem := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Contains(t, testhelper.SiteMessage(problem), "at most 2 a day")
	assert.Empty(t, limited.SystemMail.Messages(), "nothing was invited")
}

func TestEveryIssueCountsAgainstTheDailyLimitWhateverBecameOfTheInvitation(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithConfig(func(c *config.Config) { c.InvitationsPerOrganizationPerDay = 4 }))
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	acme := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	invite := func(emails ...siteapi.SiteInvitationAddress) (*siteapi.SiteCreateInvitationsResponse, error) {
		// test writes: inviting is the operation under test: the daily limit counts what it issues
		return owner.SiteInvitationsCreate(t.Context(), &siteapi.SiteCreateInvitationInput{Emails: emails, Role: siteapi.SiteInvitableRoleMember}, acmeInvitations())
	}
	first, err := invite("limit-a@acme.test")
	require.NoError(t, err)
	id := first.Invitations[0].Resource.ID

	// test writes: a resend, a renewal by a second invite of the address and a revocation each end or renew the Invitation, and none gives the issue back
	_, err = owner.SiteInvitationsResend(t.Context(), siteapi.SiteInvitationsResendParams{WorkspaceID: acme, InvitationID: id})
	require.NoError(t, err)
	_, err = invite("limit-a@acme.test")
	require.NoError(t, err)
	require.NoError(t, owner.SiteInvitationsDelete(t.Context(), siteapi.SiteInvitationsDeleteParams{WorkspaceID: acme, InvitationID: id}))
	_, err = invite("limit-a@acme.test")
	require.NoError(t, err, "the fourth issue of the day fits")

	_, err = invite("limit-b@acme.test")
	problem := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Contains(t, testhelper.SiteMessage(problem), "at most 4 a day", "created, resent, renewed and re-invited after a revoke are four issues")
}

func TestResendRenewsAPendingInvitationAndShowsItsNewLinkOnce(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	created, err := owner.SiteInvitationsCreate(t.Context(), &siteapi.SiteCreateInvitationInput{
		Emails: []siteapi.SiteInvitationAddress{"again@acme.test"}, Role: siteapi.SiteInvitableRoleAdmin,
	}, acmeInvitations())
	require.NoError(t, err)
	first := created.Invitations[0]

	renewed, err := owner.SiteInvitationsResend(t.Context(), siteapi.SiteInvitationsResendParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), InvitationID: first.Resource.ID,
	})

	require.NoError(t, err)
	assert.Equal(t, first.Resource.ID, renewed.Resource.ID)
	assert.Equal(t, siteapi.SiteInvitableRoleAdmin, renewed.Resource.Role)
	assert.NotEqual(t, first.InviteURL, renewed.InviteURL, "a fresh link")
	mailedTo := lo.Map(env.SystemMail.Messages(), func(message messaging.EmailMessage, _ int) string { return message.To })
	assert.Equal(t, []string{"again@acme.test", "again@acme.test"}, mailedTo, "it is mailed again")

	member := env.SiteActor(t, fixtures.MemberMaryEmail)
	_, err = member.SiteInvitationsResend(t.Context(), siteapi.SiteInvitationsResendParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), InvitationID: first.Resource.ID,
	})
	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	_, err = owner.SiteInvitationsResend(t.Context(), siteapi.SiteInvitationsResendParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), InvitationID: idStr(99999),
	})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}
