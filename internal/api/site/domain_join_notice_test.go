package site_test

import (
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/membership"
	"github.com/getsphericon/sphericon/ent/scoped"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestTheMemberWhoTurnedDomainJoinOnIsToldWhoJoinedAndHow(t *testing.T) {
	env := testhelper.Setup(t)
	newcomer := env.SiteAnonymous(t)
	form := fakeJoinProofForm(gofakeit.New(1), joinVerifyToken(t, env, fixtures.NewcomerID))

	_, err := newcomer.SiteAuthEmailVerificationsCreate(t.Context(), form, siteapi.SiteAuthEmailVerificationsCreateParams{})

	require.NoError(t, err)
	notices := env.SystemMail.To(fixtures.JoinderOwnerEmail)
	subjects := lo.Map(notices, func(m messaging.EmailMessage, _ int) string { return m.Subject })
	require.Equal(t, []string{"Newcomer joined Joinder"}, subjects)
	assert.Contains(t, notices[0].Text, "the domain joinder.test")
	assert.Contains(t, notices[0].Text, "/team")
}

// Only the member who turned the switch on is told, and only one who asked to be and still has
// access. The joiner gets the welcome of a new account and no word of the join.
func TestAJoinTellsTheMemberWhoOpenedTheWayAndNobodyElse(t *testing.T) {
	for name, tc := range map[string]struct {
		userID     int64
		newcomer   string
		recipients []string
	}{
		"the owner turned it on":            {fixtures.NewcomerID, fixtures.NewcomerEmail, []string{fixtures.JoinderOwnerEmail}},
		"an admin turned it on":             {fixtures.NewcomerJoinAdminOpenedID, fixtures.NewcomerJoinAdminOpenedEmail, []string{fixtures.JoinAdminOpenedAdminEmail}},
		"the box was unticked":              {fixtures.NewcomerJoinQuietID, fixtures.NewcomerJoinQuietEmail, []string{}},
		"the one who did lost their access": {fixtures.NewcomerJoinLostOpenerID, fixtures.NewcomerJoinLostOpenerEmail, []string{}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			newcomer := env.SiteAnonymous(t)
			form := fakeJoinProofForm(gofakeit.New(1), joinVerifyToken(t, env, tc.userID))

			_, err := newcomer.SiteAuthEmailVerificationsCreate(t.Context(), form, siteapi.SiteAuthEmailVerificationsCreateParams{})

			require.NoError(t, err)
			recipients := lo.Map(env.SystemMail.Messages(), func(m messaging.EmailMessage, _ int) string { return m.To })
			assert.ElementsMatch(t, append(tc.recipients, tc.newcomer), recipients)
			welcomes := env.SystemMail.To(tc.newcomer)
			assert.NotContains(t, welcomes[0].Text, "joined")
		})
	}
}

// The Notice is decided when the event is handled: a Membership deleted before that is told to nobody.
func TestNobodyIsToldOfAJoinWhoseMembershipIsGoneBeforeDelivery(t *testing.T) {
	env := testhelper.Setup(t)
	newcomer := env.SiteAnonymous(t)
	form := fakeJoinProofForm(gofakeit.New(1), joinVerifyToken(t, env, fixtures.NewcomerID))

	_, err := newcomer.SiteAuthEmailVerificationsCreate(t.Context(), form, siteapi.SiteAuthEmailVerificationsCreateParams{})

	require.NoError(t, err)
	err = env.Bus.WithinScopedTx(t.Context(), scoped.New(env.DB, fixtures.JoinderID), func(tx *scoped.Scoped) error {
		// test writes: the joiner's Membership goes between the join and the Notice's job: the order is the rule under test
		_, err := tx.Membership().Delete().Where(membership.UserID(fixtures.NewcomerID)).Exec(t.Context())
		return err
	})
	require.NoError(t, err)
	notices := env.SystemMail.To(fixtures.JoinderOwnerEmail)
	assert.Empty(t, notices)
}
