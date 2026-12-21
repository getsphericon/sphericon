package site_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// joinNotices are the mails a person's Domain join sent to the people of Acme, by recipient.
func joinNotices(env *testhelper.TestEnv, addresses ...string) map[string][]string {
	got := map[string][]string{}
	for _, a := range addresses {
		if mails := env.SystemMail.To(a); len(mails) > 0 {
			got[a] = lo.Map(mails, func(m messaging.EmailMessage, _ int) string { return m.Subject })
		}
	}
	return got
}

func TestTheMemberWhoTurnedDomainJoinOnIsToldWhoJoinedAndHowAndNobodyElseIs(t *testing.T) {
	env := testhelper.Setup(t)
	_, err := setDomainJoinAsking(env.SiteActor(t, fixtures.OwnerJohnEmail), true, true)
	require.NoError(t, err)

	signUp(t, env, "newbie@acme.com")

	notices := joinNotices(env, fixtures.OwnerJohnEmail, fixtures.AdminAliceEmail)
	require.Equal(t, []string{"New Colleague joined " + fixtures.AcmeName}, notices[fixtures.OwnerJohnEmail], "the member who turned the switch on is told once")
	body := env.SystemMail.To(fixtures.OwnerJohnEmail)[0].Text
	assert.Contains(t, body, "the domain acme.com")
	assert.Contains(t, body, "/team")
	assert.Empty(t, notices[fixtures.AdminAliceEmail], "another Admin is not told")
	for _, m := range env.SystemMail.To("newbie@acme.com") {
		assert.NotContains(t, m.Text, "joined", "the joiner is told nothing of their own join")
	}
}

func TestAnAdminWhoTurnedDomainJoinOnIsToldNotTheOwner(t *testing.T) {
	env := testhelper.Setup(t)
	_, err := setDomainJoinAsking(env.SiteActor(t, fixtures.AdminAliceEmail), true, true)
	require.NoError(t, err)

	signUp(t, env, "newbie@acme.com")

	notices := joinNotices(env, fixtures.OwnerJohnEmail, fixtures.AdminAliceEmail)
	assert.Equal(t, []string{"New Colleague joined " + fixtures.AcmeName}, notices[fixtures.AdminAliceEmail])
	assert.Empty(t, notices[fixtures.OwnerJohnEmail])
}

func TestNobodyIsToldOfAJoinWhenTheBoxWasUnticked(t *testing.T) {
	env := testhelper.Setup(t)
	_, err := setDomainJoinAsking(env.SiteActor(t, fixtures.OwnerJohnEmail), true, false)
	require.NoError(t, err)

	signUp(t, env, "newbie@acme.com")

	assert.Empty(t, joinNotices(env, fixtures.OwnerJohnEmail, fixtures.AdminAliceEmail))
}

func TestNobodyIsToldOfAJoinWhenTheMemberWhoOpenedTheWayHasLostAccess(t *testing.T) {
	env := testhelper.Setup(t)
	_, err := setDomainJoinAsking(env.SiteActor(t, fixtures.AdminAliceEmail), true, true)
	require.NoError(t, err)
	signUp(t, env, "newbie@acme.com")
	acme := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	// test writes: the member losing access is the state under test: the Notice is decided when the event is handled
	_, err = env.SiteActor(t, fixtures.OwnerJohnEmail).SiteMembershipsDeactivate(t.Context(),
		siteapi.SiteMembershipsDeactivateParams{WorkspaceID: acme, MembershipID: testhelper.EID[siteapi.EntityID](fixtures.AcmeAdminMembershipID)})
	require.NoError(t, err)

	assert.Empty(t, joinNotices(env, fixtures.OwnerJohnEmail, fixtures.AdminAliceEmail))
}

func TestNobodyIsToldOfAJoinWhoseMembershipIsGoneBeforeDelivery(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	_, err := setDomainJoinAsking(owner, true, true)
	require.NoError(t, err)
	signUp(t, env, "newbie@acme.com")
	joined := acmeMembersNamed(acmeMembers(t, owner), "newbie@acme.com")
	require.NotEmpty(t, joined)
	// test writes: removing the joiner is the state under test: the Notice is decided when the event is handled
	acme := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	_, err = owner.SiteMembershipsDeactivate(t.Context(), siteapi.SiteMembershipsDeactivateParams{WorkspaceID: acme, MembershipID: joined[0].ID})
	require.NoError(t, err)
	require.NoError(t, owner.SiteMembershipsDelete(t.Context(), siteapi.SiteMembershipsDeleteParams{WorkspaceID: acme, MembershipID: joined[0].ID}))

	assert.Empty(t, joinNotices(env, fixtures.OwnerJohnEmail))
}

func TestTheSwitchKeepsWhoTurnedItOnLastAndTheirChoice(t *testing.T) {
	env := testhelper.Setup(t)

	on, err := setDomainJoinAsking(env.SiteActor(t, fixtures.OwnerJohnEmail), true, false)
	require.NoError(t, err)
	assert.False(t, on.NotifyMe)
	off, err := setDomainJoinAsking(env.SiteActor(t, fixtures.AdminAliceEmail), false, true)
	require.NoError(t, err)
	assert.False(t, off.NotifyMe, "switching off keeps the choice of who turned it on")
	again, err := setDomainJoinAsking(env.SiteActor(t, fixtures.AdminAliceEmail), true, true)
	require.NoError(t, err)
	assert.True(t, again.NotifyMe, "the next one to turn it on holds it")
}
