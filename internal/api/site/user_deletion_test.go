package site_test

import (
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/pquerna/otp/totp"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/membership"
	"github.com/getsphericon/sphericon/ent/passkey"
	"github.com/getsphericon/sphericon/ent/recoverycode"
	entuser "github.com/getsphericon/sphericon/ent/user"
	"github.com/getsphericon/sphericon/ent/useridentity"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func deleteUser(t *testing.T, c *siteapi.Client, in *siteapi.SiteDeleteUserInput) error {
	t.Helper()
	_, err := c.SiteUserDeleteUser(t.Context(), in)
	return err
}

func userExists(t *testing.T, env *testhelper.TestEnv, email string) bool {
	t.Helper()
	exists, err := env.DB.User.Query().Where(entuser.Email(email)).Exist(t.Context())
	require.NoError(t, err)
	return exists
}

func TestAUserWithAPasswordDeletesThemself(t *testing.T) {
	env := testhelper.Setup(t)
	session := env.SiteToken(t, fixtures.MemberMaryEmail, nil)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)

	err := deleteUser(t, mary, &siteapi.SiteDeleteUserInput{
		Email:           fixtures.MemberMaryEmail,
		CurrentPassword: siteapi.NewOptString(fixtures.MemberMaryPassword),
	})
	require.NoError(t, err)

	exists := userExists(t, env, fixtures.MemberMaryEmail)
	assert.False(t, exists)
	old := sendWithSession(t, env, http.MethodGet, "/site/me", session, "")
	assert.Equal(t, http.StatusUnauthorized, old.Code, "a deleted User's session is dead")
	mail := env.SystemMail.Messages()
	recipients := lo.Map(mail, func(m messaging.EmailMessage, _ int) string { return m.To })
	require.Equal(t, []string{fixtures.MemberMaryEmail}, recipients)
	assert.Contains(t, mail[0].Subject, "deleted")
}

// The console sends the email as it was typed: the spaces after it are not part of it.
func TestATypedEmailWithSpacesAfterItDeletesTheUser(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)

	err := deleteUser(t, mary, &siteapi.SiteDeleteUserInput{
		Email:           fixtures.MemberMaryEmail + "  ",
		CurrentPassword: siteapi.NewOptString(fixtures.MemberMaryPassword),
		Code:            siteapi.NewOptString(""),
	})
	require.NoError(t, err)

	exists := userExists(t, env, fixtures.MemberMaryEmail)
	assert.False(t, exists)
}

func TestAWrongPasswordDeletesNothingAndCountsOnTheLoginBudget(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithRateLimits(config.RateLimits{LoginFailures: 3}))
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)

	for range 3 {
		err := deleteUser(t, mary, &siteapi.SiteDeleteUserInput{Email: fixtures.MemberMaryEmail, CurrentPassword: siteapi.NewOptString("wrong")})
		testhelper.SiteRefusal(t, err, http.StatusForbidden)
	}

	exists := userExists(t, env, fixtures.MemberMaryEmail)
	assert.True(t, exists)
	status := loginStatus(t, env, fixtures.MemberMaryEmail, fixtures.MemberMaryPassword)
	assert.Equal(t, http.StatusTooManyRequests, status)
	right := deleteUser(t, mary, &siteapi.SiteDeleteUserInput{Email: fixtures.MemberMaryEmail, CurrentPassword: siteapi.NewOptString(fixtures.MemberMaryPassword)})
	testhelper.SiteRefusal(t, right, http.StatusTooManyRequests, "while the delay runs even the right password is refused")
	exists = userExists(t, env, fixtures.MemberMaryEmail)
	assert.True(t, exists)
}

func TestATypedEmailThatIsNotTheirsIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)

	err := deleteUser(t, mary, &siteapi.SiteDeleteUserInput{Email: fixtures.OwnerJohnEmail, CurrentPassword: siteapi.NewOptString(fixtures.MemberMaryPassword)})

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.FieldDetails(refused.Errors)["/email"][0], "own email")
	assert.Empty(t, refused.Workspaces)
	exists := userExists(t, env, fixtures.MemberMaryEmail)
	assert.True(t, exists)
}

func totpCode(t *testing.T) string {
	t.Helper()
	code, err := totp.GenerateCode(fixtures.SamSecondFactorTotpSecret, time.Now())
	require.NoError(t, err)
	return code
}

func TestAUserWithASecondFactorConfirmsWithTheirCodeAndItsRowsGo(t *testing.T) {
	env := testhelper.Setup(t)
	sam := env.SiteActor(t, fixtures.SecondFactorSamEmail)

	err := deleteUser(t, sam, &siteapi.SiteDeleteUserInput{
		Email:           fixtures.SecondFactorSamEmail,
		CurrentPassword: siteapi.NewOptString(fixtures.SecondFactorSamPassword),
		Code:            siteapi.NewOptString(totpCode(t)),
	})
	require.NoError(t, err)

	exists := userExists(t, env, fixtures.SecondFactorSamEmail)
	assert.False(t, exists)
	codes, err := env.DB.RecoveryCode.Query().Where(recoverycode.UserID(fixtures.SecondFactorSamID)).IDs(t.Context())
	require.NoError(t, err)
	assert.Empty(t, codes)
	identities, err := env.DB.UserIdentity.Query().Where(useridentity.UserID(fixtures.SecondFactorSamID)).IDs(t.Context())
	require.NoError(t, err)
	assert.Empty(t, identities)
	memberships, err := env.Unscoped.Membership.Query().Where(membership.UserID(fixtures.SecondFactorSamID)).IDs(t.Context())
	require.NoError(t, err)
	assert.Empty(t, memberships)
}

func TestAUserWithASecondFactorCanConfirmWithARecoveryCode(t *testing.T) {
	env := testhelper.Setup(t)
	sam := env.SiteActor(t, fixtures.SecondFactorSamEmail)

	err := deleteUser(t, sam, &siteapi.SiteDeleteUserInput{
		Email:           fixtures.SecondFactorSamEmail,
		CurrentPassword: siteapi.NewOptString(fixtures.SecondFactorSamPassword),
		Code:            siteapi.NewOptString(fixtures.SecondFactorSamRecoveryCode),
	})

	assert.NoError(t, err)
}

func TestAMissingOrWrongCodeDeletesNothingAndCountsOnTheLoginBudget(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithRateLimits(config.RateLimits{LoginFailures: 3}))
	sam := env.SiteActor(t, fixtures.SecondFactorSamEmail)
	input := func(code siteapi.OptString) *siteapi.SiteDeleteUserInput {
		return &siteapi.SiteDeleteUserInput{Email: fixtures.SecondFactorSamEmail, CurrentPassword: siteapi.NewOptString(fixtures.SecondFactorSamPassword), Code: code}
	}

	missing := deleteUser(t, sam, input(siteapi.OptString{}))
	testhelper.SiteRefusal(t, missing, http.StatusForbidden)
	for range 2 {
		wrong := deleteUser(t, sam, input(siteapi.NewOptString("000000")))
		testhelper.SiteRefusal(t, wrong, http.StatusForbidden)
	}

	exists := userExists(t, env, fixtures.SecondFactorSamEmail)
	assert.True(t, exists)
	right := deleteUser(t, sam, input(siteapi.NewOptString(totpCode(t))))
	testhelper.SiteRefusal(t, right, http.StatusTooManyRequests, "three wrong codes took the delay, even the right code waits")
	exists = userExists(t, env, fixtures.SecondFactorSamEmail)
	assert.True(t, exists)
}

func TestTheOnlyOwnerOfLiveWorkspacesIsRefusedWithTheirList(t *testing.T) {
	env := testhelper.Setup(t)
	dora := env.SiteActor(t, fixtures.SoleOwnerDoraEmail)

	err := deleteUser(t, dora, &siteapi.SiteDeleteUserInput{Email: fixtures.SoleOwnerDoraEmail, CurrentPassword: siteapi.NewOptString(fixtures.SoleOwnerDoraPassword)})

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	listed := lo.Map(refused.Workspaces, func(w siteapi.SoleOwnedWorkspace, _ int) string { return w.Name })
	assert.Equal(t, []string{fixtures.PiedPiperName, fixtures.AviatoName}, listed)
	assert.Equal(t, testhelper.EID[siteapi.EntityId](fixtures.PiedPiperID), refused.Workspaces[0].ID)
	exists := userExists(t, env, fixtures.SoleOwnerDoraEmail)
	assert.True(t, exists)
	assert.Empty(t, env.SystemMail.Messages())
	remaining := workspaceIDs(t, dora)
	assert.Equal(t, []siteapi.EntityId{testhelper.EID[siteapi.EntityId](fixtures.PiedPiperID), testhelper.EID[siteapi.EntityId](fixtures.AviatoID)}, remaining)
}

func TestTheOnlyOwnerOfAWorkspaceInItsDeletionWindowIsNotBlocked(t *testing.T) {
	env := testhelper.Setup(t)
	dan := env.SiteActor(t, fixtures.DeletedWorkspaceOwnerDanEmail)

	err := deleteUser(t, dan, &siteapi.SiteDeleteUserInput{
		Email: fixtures.DeletedWorkspaceOwnerDanEmail, CurrentPassword: siteapi.NewOptString(fixtures.DeletedWorkspaceOwnerDanPassword),
	})

	require.NoError(t, err)
	exists := userExists(t, env, fixtures.DeletedWorkspaceOwnerDanEmail)
	assert.False(t, exists)
	left, err := env.Unscoped.Membership.Query().Where(membership.WorkspaceID(fixtures.BluthID)).IDs(t.Context())
	require.NoError(t, err)
	assert.Empty(t, left)
}

func TestADeletedAddressSignsUpAgainWhereSignupIsOpen(t *testing.T) {
	env := testhelper.Setup(t)
	err := deleteUser(t, env.SiteActor(t, fixtures.MemberMaryEmail), &siteapi.SiteDeleteUserInput{
		Email: fixtures.MemberMaryEmail, CurrentPassword: siteapi.NewOptString(fixtures.MemberMaryPassword),
	})
	require.NoError(t, err)

	signUpWithPassword(t, env, "Mary Again", fixtures.MemberMaryEmail, formPassword)

	again, err := env.DB.User.Query().Where(entuser.Email(fixtures.MemberMaryEmail)).Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, "Mary Again", again.Name)
	assert.NotEqual(t, int64(fixtures.MemberMaryID), again.ID, "a new User, not the old one")
}

func TestAnInvitationSentByTheDeletedUserStaysValidWithoutASenderAndCanBeRevoked(t *testing.T) {
	env := testhelper.Setup(t)
	err := deleteUser(t, env.SiteActor(t, fixtures.AdminAliceEmail), &siteapi.SiteDeleteUserInput{
		Email: fixtures.AdminAliceEmail, CurrentPassword: siteapi.NewOptString(fixtures.AdminAlicePassword),
	})
	require.NoError(t, err)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)

	items, err := john.SiteInvitationsList(t.Context(), siteapi.SiteInvitationsListParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	require.NoError(t, err)
	sent, found := lo.Find(items, func(inv siteapi.SiteInvitationResource) bool {
		return string(inv.Email) == fixtures.InvitationSentByAliceEmail
	})
	require.True(t, found)
	assert.True(t, sent.InvitedByEmail.Null, "no sender is shown")

	err = john.SiteInvitationsDelete(t.Context(), siteapi.SiteInvitationsDeleteParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: sent.ID,
	})
	require.NoError(t, err)
}

func TestAContactAndAStaffMemberWithTheUsersAddressAreUntouched(t *testing.T) {
	env := testhelper.Setup(t)
	env.Feed(t, func(tx *ent.Client) error {
		acme := tx.Scoped(fixtures.AcmeID)
		// John is no longer Acme's only Owner, so his deletion goes through.
		if err := acme.Membership().UpdateOneID(fixtures.AcmeMemberMembershipID).SetRole(membership.RoleOwner).Exec(t.Context()); err != nil {
			return err
		}
		// A Contact that carries the User's address (a fixture Contact moves to it).
		return acme.Contact().UpdateOneID(fixtures.ContactAliceID).SetEmail(fixtures.OwnerJohnEmail).SetFirstName("Johnny").Exec(t.Context())
	})
	staffBefore := env.DB.StaffMember.GetX(t.Context(), fixtures.StaffAlsoCustomerID)

	err := deleteUser(t, env.SiteActor(t, fixtures.OwnerJohnEmail), &siteapi.SiteDeleteUserInput{
		Email: fixtures.OwnerJohnEmail, CurrentPassword: siteapi.NewOptString(fixtures.OwnerJohnPassword),
	})
	require.NoError(t, err)

	contactAfter, err := env.DB.Scoped(fixtures.AcmeID).Contact().Get(t.Context(), fixtures.ContactAliceID)
	require.NoError(t, err)
	assert.Equal(t, new("Johnny"), contactAfter.FirstName)
	staffAfter := env.DB.StaffMember.GetX(t.Context(), fixtures.StaffAlsoCustomerID)
	assert.Equal(t, staffBefore.Email, staffAfter.Email)
	assert.Equal(t, staffBefore.PasswordHash, staffAfter.PasswordHash)
	assert.Equal(t, staffBefore.TotpSecretEncrypted, staffAfter.TotpSecretEncrypted)
}

func TestAuditEntriesOfTheDeletedUserKeepTheirIdAndName(t *testing.T) {
	env := testhelper.Setup(t)
	err := deleteUser(t, env.SiteActor(t, fixtures.MemberMaryEmail), &siteapi.SiteDeleteUserInput{
		Email: fixtures.MemberMaryEmail, CurrentPassword: siteapi.NewOptString(fixtures.MemberMaryPassword),
	})
	require.NoError(t, err)

	got := entriesNamed(t, env, fixtures.OwnerJohnEmail, testhelper.EID[siteapi.EntityId](fixtures.AcmeID), events.ActionMembershipDelete)

	targets := auditTargetIDs(got)
	require.Equal(t, []string{strconv.FormatInt(fixtures.AcmeMemberMembershipID, 10)}, targets)
	assert.Equal(t, siteapi.AuditActorKindUser, got[0].Actor.Kind)
	assert.Equal(t, fixtures.MemberMaryName, got[0].Actor.Name.Value)
	assert.Equal(t, testhelper.ID(fixtures.MemberMaryID), got[0].Actor.ID.Value)
	globex := entriesNamed(t, env, fixtures.OwnerJaneEmail, testhelper.EID[siteapi.EntityId](fixtures.GlobexID), events.ActionMembershipDelete)
	globexTargets := auditTargetIDs(globex)
	assert.Equal(t, []string{strconv.FormatInt(fixtures.GlobexMaryMembershipID, 10)}, globexTargets, "every Workspace the User belonged to records its own removal")
}

func TestDeletingAUserRemovesTheirPasskeys(t *testing.T) {
	env := testhelper.Setup(t)
	pat := env.SiteActor(t, fixtures.PasskeyPatEmail)
	passkeys := env.DB.Passkey.Query().Where(passkey.UserID(fixtures.PasskeyPatID)).IDsX(t.Context())
	require.Equal(t, []int64{fixtures.PasskeyPatLaptopID}, passkeys)

	err := deleteUser(t, pat, &siteapi.SiteDeleteUserInput{
		Email:           fixtures.PasskeyPatEmail,
		CurrentPassword: siteapi.NewOptString(fixtures.PasskeyPatPassword),
	})

	require.NoError(t, err)
	exists := userExists(t, env, fixtures.PasskeyPatEmail)
	assert.False(t, exists)
	left := env.DB.Passkey.Query().Where(passkey.UserID(fixtures.PasskeyPatID)).IDsX(t.Context())
	assert.Empty(t, left)
}
