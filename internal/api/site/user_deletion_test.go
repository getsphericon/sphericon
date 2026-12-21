package site_test

import (
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/pquerna/otp/totp"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent/membership"
	"github.com/getsphericon/sphericon/ent/passkey"
	"github.com/getsphericon/sphericon/ent/recoverycode"
	entuser "github.com/getsphericon/sphericon/ent/user"
	"github.com/getsphericon/sphericon/ent/useridentity"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	apiauth "github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

// deleteUserInput is what a test proves a User with before deleting: the password, or the token of
// the mailed link, and the Second factor code. Email is the console dialog's typed address, which
// the server no longer reads.
type deleteUserInput struct {
	Email           string
	CurrentPassword siteapi.OptString
	Token           siteapi.OptString
	Code            siteapi.OptString
}

// proofCookieToken is the session token a proof's Set-Cookie carries.
func proofCookieToken(t *testing.T, setCookie string) string {
	t.Helper()
	cookie, err := http.ParseSetCookie(setCookie)
	require.NoError(t, err)
	return cookie.Value
}

// proveUser proves the User of c with the password or the mailed link that in holds and answers the client of
// the session reissued with the proof (ADR 0176).
func proveUser(t *testing.T, env *testhelper.TestEnv, c *siteapi.Client, in *deleteUserInput) (*siteapi.Client, error) {
	t.Helper()
	if in.Token.Set {
		// test writes: the proof is the step a deletion needs, whose refusals the callers assert
		res, err := c.SiteUserDeletionLinkProofsCreate(t.Context(), &siteapi.SiteDeletionLinkProofInput{Token: in.Token.Value, Code: in.Code})
		if err != nil {
			return nil, err
		}
		return env.SiteWithToken(t, proofCookieToken(t, res.SetCookie)), nil
	}
	// test writes: the proof is the step a deletion needs, whose refusals the callers assert
	res, err := c.SiteUserPasswordProofsCreate(t.Context(), &siteapi.SitePasswordProofInput{CurrentPassword: in.CurrentPassword.Value, Code: in.Code})
	if err != nil {
		return nil, err
	}
	return env.SiteWithToken(t, proofCookieToken(t, res.SetCookie)), nil
}

// deleteUser proves the User of c, then deletes them with the session that holds the proof.
func deleteUser(t *testing.T, env *testhelper.TestEnv, c *siteapi.Client, in *deleteUserInput) error {
	t.Helper()
	proven, err := proveUser(t, env, c, in)
	if err != nil {
		return err
	}
	// test writes: the user deletion is the operation under test: every caller asserts its refusal or the state it leaves
	_, err = proven.SiteUserDeleteMe(t.Context())
	return err
}

func userExists(t *testing.T, env *testhelper.TestEnv, email string) bool {
	t.Helper()
	exists, err := env.DB.User.Query().Where(entuser.Email(emailaddress.Address(email))).Exist(t.Context())
	require.NoError(t, err)
	return exists
}

func TestAUserWithAPasswordDeletesThemself(t *testing.T) {
	env := testhelper.Setup(t)
	session := env.SiteToken(t, fixtures.MemberMaryEmail, nil)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)

	err := deleteUser(t, env, mary, &deleteUserInput{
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

func TestDeletingWithoutAFreshProofIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)

	// test writes: the deletion refused for want of a proof is the operation under test
	_, err := mary.SiteUserDeleteMe(t.Context())

	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	exists := userExists(t, env, fixtures.MemberMaryEmail)
	assert.True(t, exists)
}

func TestAProofOlderThanTheFreshnessWindowIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	stale := time.Now().Add(-time.Hour)
	token := env.SiteToken(t, fixtures.MemberMaryEmail, func(c *apiauth.SessionClaims) { c.Proof = jwt.NewNumericDate(stale) })

	// test writes: the deletion refused for a stale proof is the operation under test
	_, err := env.SiteWithToken(t, token).SiteUserDeleteMe(t.Context())

	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	exists := userExists(t, env, fixtures.MemberMaryEmail)
	assert.True(t, exists)
}

func TestAFreshPasskeyCheckOrProviderLoginIsAProof(t *testing.T) {
	for name, edit := range map[string]func(*apiauth.SessionClaims){
		"passkey check":  func(c *apiauth.SessionClaims) { c.PasskeyCheck = jwt.NewNumericDate(time.Now()) },
		"provider login": func(c *apiauth.SessionClaims) { c.ProviderLogin = jwt.NewNumericDate(time.Now()) },
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			token := env.SiteToken(t, fixtures.MemberMaryEmail, edit)

			// test writes: the deletion by a proof of the session's own is the operation under test
			_, err := env.SiteWithToken(t, token).SiteUserDeleteMe(t.Context())

			require.NoError(t, err)
			exists := userExists(t, env, fixtures.MemberMaryEmail)
			assert.False(t, exists)
		})
	}
}

func TestAWrongPasswordDeletesNothingAndCountsOnTheLoginBudget(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithRateLimits(config.RateLimits{LoginFailures: 3}))
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)

	for range 3 {
		err := deleteUser(t, env, mary, &deleteUserInput{Email: fixtures.MemberMaryEmail, CurrentPassword: siteapi.NewOptString("wrong")})
		testhelper.SiteRefusal(t, err, http.StatusForbidden)
	}

	exists := userExists(t, env, fixtures.MemberMaryEmail)
	assert.True(t, exists)
	status := loginStatus(t, env, fixtures.MemberMaryEmail, fixtures.MemberMaryPassword)
	assert.Equal(t, http.StatusTooManyRequests, status)
	right := deleteUser(t, env, mary, &deleteUserInput{Email: fixtures.MemberMaryEmail, CurrentPassword: siteapi.NewOptString(fixtures.MemberMaryPassword)})
	testhelper.SiteRefusal(t, right, http.StatusTooManyRequests, "while the delay runs even the right password is refused")
	exists = userExists(t, env, fixtures.MemberMaryEmail)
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

	err := deleteUser(t, env, sam, &deleteUserInput{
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

	err := deleteUser(t, env, sam, &deleteUserInput{
		Email:           fixtures.SecondFactorSamEmail,
		CurrentPassword: siteapi.NewOptString(fixtures.SecondFactorSamPassword),
		Code:            siteapi.NewOptString(fixtures.SecondFactorSamRecoveryCode),
	})

	assert.NoError(t, err)
}

func TestAWrongCodeDeletesNothingAndCountsOnTheLoginBudgetAndAMissingOneDoesNotCount(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithRateLimits(config.RateLimits{LoginFailures: 3}))
	sam := env.SiteActor(t, fixtures.SecondFactorSamEmail)
	input := func(code siteapi.OptString) *deleteUserInput {
		return &deleteUserInput{Email: fixtures.SecondFactorSamEmail, CurrentPassword: siteapi.NewOptString(fixtures.SecondFactorSamPassword), Code: code}
	}

	missing := deleteUser(t, env, sam, input(siteapi.OptString{}))
	refused := testhelper.SiteRefusal(t, missing, http.StatusBadRequest)
	details := testhelper.FieldDetails(refused.Errors)
	assert.Contains(t, details, "/code")
	for range 3 {
		wrong := deleteUser(t, env, sam, input(siteapi.NewOptString("000000")))
		testhelper.SiteRefusal(t, wrong, http.StatusForbidden)
	}

	exists := userExists(t, env, fixtures.SecondFactorSamEmail)
	assert.True(t, exists)
	right := deleteUser(t, env, sam, input(siteapi.NewOptString(totpCode(t))))
	testhelper.SiteRefusal(t, right, http.StatusTooManyRequests, "three wrong codes took the delay, even the right code waits")
	exists = userExists(t, env, fixtures.SecondFactorSamEmail)
	assert.True(t, exists)
}

func TestTheOnlyOwnerOfLiveWorkspacesIsRefusedWithTheirList(t *testing.T) {
	env := testhelper.Setup(t)
	dora := env.SiteActor(t, fixtures.SoleOwnerDoraEmail)

	err := deleteUser(t, env, dora, &deleteUserInput{Email: fixtures.SoleOwnerDoraEmail, CurrentPassword: siteapi.NewOptString(fixtures.SoleOwnerDoraPassword)})

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	listed := lo.Map(refused.Workspaces, func(w siteapi.SoleOwnedWorkspace, _ int) string { return w.Name })
	assert.Equal(t, []string{fixtures.PiedPiperName, fixtures.AviatoName}, listed)
	assert.Equal(t, testhelper.EID[siteapi.EntityID](fixtures.PiedPiperID), refused.Workspaces[0].ID)
	exists := userExists(t, env, fixtures.SoleOwnerDoraEmail)
	assert.True(t, exists)
	assert.Empty(t, env.SystemMail.Messages())
	remaining := workspaceIDs(t, dora)
	assert.Equal(t, []siteapi.EntityID{testhelper.EID[siteapi.EntityID](fixtures.PiedPiperID), testhelper.EID[siteapi.EntityID](fixtures.AviatoID)}, remaining)
}

func TestTheOnlyOwnerOfAWorkspaceInItsDeletionWindowIsNotBlocked(t *testing.T) {
	env := testhelper.Setup(t)
	dan := env.SiteActor(t, fixtures.DeletedWorkspaceOwnerDanEmail)

	err := deleteUser(t, env, dan, &deleteUserInput{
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
	err := deleteUser(t, env, env.SiteActor(t, fixtures.MemberMaryEmail), &deleteUserInput{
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
	err := deleteUser(t, env, env.SiteActor(t, fixtures.AdminAliceEmail), &deleteUserInput{
		Email: fixtures.AdminAliceEmail, CurrentPassword: siteapi.NewOptString(fixtures.AdminAlicePassword),
	})
	require.NoError(t, err)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)

	items, err := john.SiteInvitationsList(t.Context(), siteapi.SiteInvitationsListParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)
	sent, found := lo.Find(items, func(inv siteapi.SiteInvitationResource) bool {
		return string(inv.Email) == fixtures.InvitationSentByAliceEmail
	})
	require.True(t, found)
	assert.True(t, sent.InvitedByEmail.Null, "no sender is shown")

	err = john.SiteInvitationsDelete(t.Context(), siteapi.SiteInvitationsDeleteParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), InvitationID: sent.ID,
	})
	require.NoError(t, err)
}

func TestAContactAndAStaffMemberWithTheUsersAddressAreUntouched(t *testing.T) {
	env := testhelper.Setup(t)
	staffBefore := env.DB.StaffMember.GetX(t.Context(), fixtures.StaffDualingID)

	err := deleteUser(t, env, env.SiteActor(t, fixtures.DualingMemberEmail), &deleteUserInput{
		Email: fixtures.DualingMemberEmail, CurrentPassword: siteapi.NewOptString(fixtures.DualingMemberPassword),
	})
	require.NoError(t, err)

	contactAfter, err := env.DB.Scoped(fixtures.DualingID).Contact().Get(t.Context(), fixtures.ContactDualingMemberID)
	require.NoError(t, err)
	assert.Equal(t, new("Dual"), contactAfter.FirstName)
	assert.Equal(t, fixtures.DualingMemberEmail, lo.FromPtr(contactAfter.Email).String())
	staffAfter := env.DB.StaffMember.GetX(t.Context(), fixtures.StaffDualingID)
	assert.Equal(t, staffBefore.Email, staffAfter.Email)
	assert.Equal(t, staffBefore.PasswordHash, staffAfter.PasswordHash)
	assert.Equal(t, staffBefore.TotpSecretEncrypted, staffAfter.TotpSecretEncrypted)
}

func TestAuditEntriesOfTheDeletedUserKeepTheirIdAndName(t *testing.T) {
	env := testhelper.Setup(t)
	err := deleteUser(t, env, env.SiteActor(t, fixtures.MemberMaryEmail), &deleteUserInput{
		Email: fixtures.MemberMaryEmail, CurrentPassword: siteapi.NewOptString(fixtures.MemberMaryPassword),
	})
	require.NoError(t, err)

	got := entriesNamed(t, env, fixtures.OwnerJohnEmail, testhelper.EID[siteapi.EntityID](fixtures.AcmeID), events.ActionMembershipDelete)

	targets := auditTargetIDs(got)
	require.Equal(t, []string{strconv.FormatInt(fixtures.AcmeMemberMembershipID, 10)}, targets)
	assert.Equal(t, siteapi.AuditActorKindUser, got[0].Actor.Kind)
	assert.Equal(t, fixtures.MemberMaryName, got[0].Actor.Name.Value)
	assert.Equal(t, testhelper.ID(fixtures.MemberMaryID), got[0].Actor.ID.Value)
	globex := entriesNamed(t, env, fixtures.OwnerJaneEmail, testhelper.EID[siteapi.EntityID](fixtures.GlobexID), events.ActionMembershipDelete)
	globexTargets := auditTargetIDs(globex)
	assert.Equal(t, []string{strconv.FormatInt(fixtures.GlobexMaryMembershipID, 10)}, globexTargets, "every Workspace the User belonged to records its own removal")
}

func TestDeletingAUserRemovesTheirPasskeys(t *testing.T) {
	env := testhelper.Setup(t)
	pat := env.SiteActor(t, fixtures.PasskeyPatEmail)
	passkeys := env.DB.Passkey.Query().Where(passkey.UserID(fixtures.PasskeyPatID)).IDsX(t.Context())
	require.Equal(t, []int64{fixtures.PasskeyPatLaptopID}, passkeys)

	err := deleteUser(t, env, pat, &deleteUserInput{
		Email:           fixtures.PasskeyPatEmail,
		CurrentPassword: siteapi.NewOptString(fixtures.PasskeyPatPassword),
	})

	require.NoError(t, err)
	exists := userExists(t, env, fixtures.PasskeyPatEmail)
	assert.False(t, exists)
	left := env.DB.Passkey.Query().Where(passkey.UserID(fixtures.PasskeyPatID)).IDsX(t.Context())
	assert.Empty(t, left)
}
