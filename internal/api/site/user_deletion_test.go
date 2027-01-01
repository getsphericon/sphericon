package site_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/pquerna/otp/totp"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/authattempt"
	"github.com/getsphericon/sphericon/ent/membership"
	"github.com/getsphericon/sphericon/ent/passkey"
	"github.com/getsphericon/sphericon/ent/recoverycode"
	entuser "github.com/getsphericon/sphericon/ent/user"
	"github.com/getsphericon/sphericon/ent/useridentity"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	apiauth "github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/attemptkind"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

// deleteUserInput is what a test proves a User with before deleting: the password, or the token of
// the mailed link, and the Second factor code. Email is the frontend dialog's typed address, which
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

// proofOf is the time of the fresh proof the reissued session of a Set-Cookie carries.
func proofOf(t *testing.T, setCookie string) time.Time {
	t.Helper()
	var claims apiauth.SessionClaims
	_, _, err := jwt.NewParser().ParseUnverified(proofCookieToken(t, setCookie), &claims)
	require.NoError(t, err)
	require.NotNil(t, claims.Proof)
	return claims.Proof.Time
}

// failuresOf are the failures counted on the Login throttle of the address, none when nothing is counted.
func failuresOf(t *testing.T, env *testhelper.TestEnv, email string) []int {
	t.Helper()
	counted, err := env.DB.AuthAttempt.Query().Where(authattempt.Email(email), authattempt.KindEQ(attemptkind.Login)).All(t.Context())
	require.NoError(t, err)
	return lo.Map(counted, func(a *ent.AuthAttempt, _ int) int { return a.Failures })
}

// loginBudget is the Instance's Login throttle: a delay after three failures.
var loginBudget = testhelper.WithRateLimits(config.RateLimits{LoginFailures: 3})

func totpCode(t *testing.T) string {
	t.Helper()
	code, err := totp.GenerateCode(fixtures.SamSecondFactorTotpSecret, time.Now())
	require.NoError(t, err)
	return code
}

// Sam has a Second factor: a code of his authenticator or a Recovery code goes with the password.
func TestSiteUserPasswordProofsCreateReissuesTheSessionWithAFreshProof(t *testing.T) {
	for name, tc := range map[string]struct {
		email, password string
		code            siteapi.OptString
	}{
		"for the password":      {fixtures.MemberMaryEmail, fixtures.MemberMaryPassword, siteapi.OptString{}},
		"with the current code": {fixtures.SecondFactorSamEmail, fixtures.SecondFactorSamPassword, siteapi.NewOptString(totpCode(t))},
		"with a Recovery code":  {fixtures.SecondFactorSamEmail, fixtures.SecondFactorSamPassword, siteapi.NewOptString(fixtures.SecondFactorSamRecoveryCode)},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			actor := env.SiteActor(t, tc.email)
			form := &siteapi.SitePasswordProofInput{CurrentPassword: tc.password, Code: tc.code}

			res, err := actor.SiteUserPasswordProofsCreate(t.Context(), form)

			require.NoError(t, err)
			proven := proofOf(t, res.SetCookie)
			assert.WithinDuration(t, time.Now(), proven, time.Minute)
		})
	}
}

// A wrong password or code counts on the budget a login's does (ADR 0025), a missing code does not.
func TestSiteUserPasswordProofsCreateIsRefusedAndCountsAGuess(t *testing.T) {
	for name, tc := range map[string]struct {
		email   string
		form    siteapi.SitePasswordProofInput
		status  int
		fields  []string
		counted []int
	}{
		"for a wrong password": {fixtures.MemberMaryEmail, siteapi.SitePasswordProofInput{CurrentPassword: "wrong"}, http.StatusForbidden, []string{}, []int{1}},
		"for a wrong code": {
			fixtures.SecondFactorSamEmail, siteapi.SitePasswordProofInput{CurrentPassword: fixtures.SecondFactorSamPassword, Code: siteapi.NewOptString("000000")},
			http.StatusForbidden, []string{}, []int{1},
		},
		"for a missing code": {
			fixtures.SecondFactorSamEmail, siteapi.SitePasswordProofInput{CurrentPassword: fixtures.SecondFactorSamPassword},
			http.StatusBadRequest, []string{"code"}, []int{},
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t, loginBudget)
			actor := env.SiteActor(t, tc.email)

			_, err := actor.SiteUserPasswordProofsCreate(t.Context(), &tc.form)

			refused := testhelper.SiteRefusal(t, err, tc.status)
			fields := lo.Keys(refused.Fields)
			assert.Equal(t, tc.fields, fields)
			counted := failuresOf(t, env, tc.email)
			assert.Equal(t, tc.counted, counted)
		})
	}
}

// Vic's failures are past the budget: while the delay runs even the right password is refused.
func TestSiteUserPasswordProofsCreateWaitsForTheLoginThrottle(t *testing.T) {
	env := testhelper.SetupAtFixturesNow(t, loginBudget)
	vic := env.SiteActor(t, fixtures.ThrottledVicEmail)
	form := &siteapi.SitePasswordProofInput{CurrentPassword: fixtures.ThrottledVicPassword}

	_, err := vic.SiteUserPasswordProofsCreate(t.Context(), form)

	testhelper.SiteRefusal(t, err, http.StatusTooManyRequests)
}

// Every Workspace Mary belonged to records its own removal, with her as the actor.
func TestSiteUserDeleteMeRemovesTheUserFromEveryWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActorProven(t, fixtures.MemberMaryEmail)

	_, err := mary.SiteUserDeleteMe(t.Context())

	require.NoError(t, err)
	exists := userExists(t, env, fixtures.MemberMaryEmail)
	assert.False(t, exists)
	left, err := env.Unscoped.Membership.Query().Where(membership.UserID(fixtures.MemberMaryID)).IDs(t.Context())
	require.NoError(t, err)
	assert.Empty(t, left)
	fromAcme := env.AuditEntries(t, fixtures.AcmeID, auditaction.MembershipDelete)
	acmeTargets := auditTargetIDs(fromAcme)
	require.Equal(t, []string{testhelper.ID(fixtures.AcmeMemberMembershipID)}, acmeTargets)
	assert.Equal(t, events.ActorUser, fromAcme[0].Actor.Kind)
	assert.Equal(t, fixtures.MemberMaryName, fromAcme[0].Actor.Name)
	assert.Equal(t, testhelper.ID(fixtures.MemberMaryID), fromAcme[0].Actor.ID)
	fromGlobex := env.AuditEntries(t, fixtures.GlobexID, auditaction.MembershipDelete)
	globexTargets := auditTargetIDs(fromGlobex)
	assert.Equal(t, []string{testhelper.ID(fixtures.GlobexMaryMembershipID)}, globexTargets)
	mail := env.SystemMail.Messages()
	recipients := testhelper.MailRecipients(mail)
	require.Equal(t, []string{fixtures.MemberMaryEmail}, recipients)
	assert.Contains(t, mail[0].Subject, "deleted")
}

func TestSiteUserDeleteMeRemovesTheWaysInOfTheUser(t *testing.T) {
	env := testhelper.Setup(t)

	for name, tc := range map[string]struct {
		email  string
		userID int64
	}{
		"a Second factor and a Linked identity": {fixtures.SecondFactorSamEmail, fixtures.SecondFactorSamID},
		"a Passkey":                             {fixtures.PasskeyPatEmail, fixtures.PasskeyPatID},
	} {
		t.Run(name, func(t *testing.T) {
			leaver := env.SiteActorProven(t, tc.email)

			_, err := leaver.SiteUserDeleteMe(t.Context())

			require.NoError(t, err)
			exists := userExists(t, env, tc.email)
			assert.False(t, exists)
			codes := env.DB.RecoveryCode.Query().Where(recoverycode.UserID(tc.userID)).IDsX(t.Context())
			assert.Empty(t, codes)
			identities := env.DB.UserIdentity.Query().Where(useridentity.UserID(tc.userID)).IDsX(t.Context())
			assert.Empty(t, identities)
			passkeys := env.DB.Passkey.Query().Where(passkey.UserID(tc.userID)).IDsX(t.Context())
			assert.Empty(t, passkeys)
		})
	}
}

// A fresh Passkey check or provider login of the session proves the User as well (ADR 0176).
func TestSiteUserDeleteMeTakesAFreshPasskeyCheckOrProviderLoginAsAProof(t *testing.T) {
	for name, edit := range map[string]func(*apiauth.SessionClaims){
		"passkey check":  func(c *apiauth.SessionClaims) { c.PasskeyCheck = jwt.NewNumericDate(time.Now()) },
		"provider login": func(c *apiauth.SessionClaims) { c.ProviderLogin = jwt.NewNumericDate(time.Now()) },
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			mary := env.SiteWithToken(t, env.SiteToken(t, fixtures.MemberMaryEmail, edit))

			_, err := mary.SiteUserDeleteMe(t.Context())

			require.NoError(t, err)
			exists := userExists(t, env, fixtures.MemberMaryEmail)
			assert.False(t, exists)
		})
	}
}

func TestSiteUserDeleteMeNeedsAFreshProof(t *testing.T) {
	env := testhelper.Setup(t)

	for name, edit := range map[string]func(*apiauth.SessionClaims){
		"with none":         func(*apiauth.SessionClaims) {},
		"with an older one": func(c *apiauth.SessionClaims) { c.Proof = jwt.NewNumericDate(time.Now().Add(-time.Hour)) },
	} {
		t.Run(name, func(t *testing.T) {
			mary := env.SiteWithToken(t, env.SiteToken(t, fixtures.MemberMaryEmail, edit))

			_, err := mary.SiteUserDeleteMe(t.Context())

			testhelper.SiteRefusal(t, err, http.StatusForbidden)
			exists := userExists(t, env, fixtures.MemberMaryEmail)
			assert.True(t, exists)
		})
	}
}

// The refusal lists the live Workspaces that would be left with no Owner.
func TestSiteUserDeleteMeOfTheOnlyOwnerOfLiveWorkspacesIsRefusedWithTheirList(t *testing.T) {
	env := testhelper.Setup(t)
	dora := env.SiteActorProven(t, fixtures.SoleOwnerDoraEmail)

	_, err := dora.SiteUserDeleteMe(t.Context())

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	listed := lo.Map(refused.Workspaces, func(w siteapi.SiteErrorWorkspace, _ int) string { return w.Name })
	require.Equal(t, []string{fixtures.PiedPiperName, fixtures.AviatoName}, listed)
	assert.Equal(t, eid(fixtures.PiedPiperID), refused.Workspaces[0].ID)
	exists := userExists(t, env, fixtures.SoleOwnerDoraEmail)
	assert.True(t, exists)
	kept := workspaceNamesOf(t, env, fixtures.SoleOwnerDoraEmail)
	assert.ElementsMatch(t, []string{fixtures.PiedPiperName, fixtures.AviatoName}, kept)
	mail := env.SystemMail.Messages()
	assert.Empty(t, mail)
}

// Ezra is the only Owner of Egret, which is in its deletion window (ADR 0043) and in no Organization.
func TestSiteUserDeleteMeOfTheOnlyOwnerOfAWorkspaceInItsDeletionWindow(t *testing.T) {
	env := testhelper.Setup(t)
	ezra := env.SiteActorProven(t, fixtures.EgretOwnerEzraEmail)

	_, err := ezra.SiteUserDeleteMe(t.Context())

	require.NoError(t, err)
	exists := userExists(t, env, fixtures.EgretOwnerEzraEmail)
	assert.False(t, exists)
	left, err := env.Unscoped.Membership.Query().Where(membership.WorkspaceID(fixtures.EgretID)).IDs(t.Context())
	require.NoError(t, err)
	assert.Empty(t, left)
}

func TestSiteUserDeleteMeLeavesAContactAndAStaffMemberWithTheAddress(t *testing.T) {
	env := testhelper.Setup(t)
	dual := env.SiteActorProven(t, fixtures.DualingMemberEmail)
	before := env.DB.StaffMember.GetX(t.Context(), fixtures.StaffDualingID)

	_, err := dual.SiteUserDeleteMe(t.Context())

	require.NoError(t, err)
	contact, err := env.DB.Scoped(fixtures.DualingID).Contact().Get(t.Context(), fixtures.ContactDualingMemberID)
	require.NoError(t, err)
	assert.Equal(t, new("Dual"), contact.FirstName)
	assert.Equal(t, new(emailaddress.Address(fixtures.DualingMemberEmail)), contact.Email)
	staff := env.DB.StaffMember.GetX(t.Context(), fixtures.StaffDualingID)
	assert.Equal(t, before.Email, staff.Email)
	assert.Equal(t, before.PasswordHash, staff.PasswordHash)
	assert.Equal(t, before.TotpSecretEncrypted, staff.TotpSecretEncrypted)
}
