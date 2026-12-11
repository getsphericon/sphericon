package commandline_test

import (
	"context"
	"net/http"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/pquerna/otp/totp"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	staffapi "github.com/getsphericon/sphericon/gen/staff"
	"github.com/getsphericon/sphericon/internal/app"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/cleanup"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestStaffCreateBootstrapsTheFirstStaffMember(t *testing.T) {
	database := testhelper.EmptyDBURL(t)
	t.Setenv("SPHERICON_DATABASE_URL", database)
	t.Setenv("SPHERICON_LICENSE_KEY", "")
	t.Setenv("SPHERICON_MODE", "selfhosted")
	t.Setenv("SPHERICON_ENV", "test")
	_, err := db.ApplyMigrations(t.Context(), database)
	require.NoError(t, err)

	binary := buildStaffCLI(t)
	out, err := runStaffCLI(t, binary, "create", "  Ops@Example.test  ")
	require.NoError(t, err, "%s", out)
	password := staffPasswordFromOutput(t, out)

	a, err := app.New("test")
	require.NoError(t, err)
	t.Cleanup(func() { cleanup.Shutdown(a.Shutdown(context.WithoutCancel(t.Context()))) })
	env := &testhelper.TestEnv{Server: a.Server.Handler()}
	anonymous := env.StaffAnonymous(t)
	challenge, err := anonymous.StaffAuthLogin(t.Context(), &staffapi.StaffLoginInput{Email: "ops@example.test", Password: password})
	require.NoError(t, err)
	require.True(t, challenge.Enrolment.Set)
	code, err := totp.GenerateCode(challenge.Enrolment.Value.Secret, time.Now())
	require.NoError(t, err)
	signedIn, err := anonymous.StaffAuthSecondFactor(t.Context(), &staffapi.StaffSecondFactorInput{
		Challenge: challenge.Challenge, Code: code,
	})
	require.NoError(t, err)
	cookie, err := http.ParseSetCookie(signedIn.SetCookie)
	require.NoError(t, err)
	member := env.StaffWithToken(t, cookie.Value)
	me, err := member.StaffMeGet(t.Context())
	require.NoError(t, err)
	require.ElementsMatch(t, staffapi.StaffPermission("").AllValues(), me.Permissions)
	_, err = member.StaffInstanceGetState(t.Context())
	require.NoError(t, err)

	out, err = runStaffCLI(t, binary, "create", "another@example.test")
	require.Error(t, err)
	require.Contains(t, out, "already bootstrapped")
	require.NotContains(t, out, "password (shown once)")
}

func TestStaffPasswordRecoveryPreservesAccessAndEndsEarlierSessionsAndChallenges(t *testing.T) {
	binary := buildStaffCLI(t)
	env, clock := staffRecoveryInstance(t)
	email := fixtures.StaffEnrolledEmail
	password := fixtures.StaffEnrolledPassword
	secret := fixtures.StaffEnrolledTotpSecret
	cookie := env.StaffSignIn(t, email, password, func() string { return staffCode(t, secret, clock.Now()) })
	member := env.StaffWithToken(t, cookie.Value)
	before, err := member.StaffMeGet(t.Context())
	require.NoError(t, err)
	auditBefore := staffAuditHistory(t, member)
	require.NotEmpty(t, auditBefore.Items)
	require.Equal(t, before.ID, auditBefore.Items[0].Actor.Value.ID)

	anonymous := env.StaffAnonymous(t)
	login := &staffapi.StaffLoginInput{Email: email, Password: password}
	pending, err := anonymous.StaffAuthLogin(t.Context(), login)
	require.NoError(t, err)
	clock.Advance(30 * time.Second)
	code := staffCode(t, secret, clock.Now())

	out, err := runStaffCLI(t, binary, "reset-password", "  "+strings.ToUpper(email)+"  ")
	require.NoError(t, err, "%s", out)
	recovered := staffPasswordFromOutput(t, out)
	require.NotEqual(t, password, recovered)

	_, err = member.StaffMeGet(t.Context())
	testhelper.StaffRefusal(t, err, http.StatusUnauthorized)
	_, err = anonymous.StaffAuthSecondFactor(t.Context(), &staffapi.StaffSecondFactorInput{
		Challenge: pending.Challenge, Code: code,
	})
	testhelper.StaffRefusal(t, err, http.StatusUnauthorized)
	_, err = anonymous.StaffAuthLogin(t.Context(), login)
	testhelper.StaffRefusal(t, err, http.StatusUnauthorized)

	newCookie := env.StaffSignIn(t, email, recovered, func() string { return code })
	newMember := env.StaffWithToken(t, newCookie.Value)
	after, err := newMember.StaffMeGet(t.Context())
	require.NoError(t, err)
	require.Equal(t, before.ID, after.ID)
	require.Equal(t, before.Email, after.Email)
	require.ElementsMatch(t, before.Permissions, after.Permissions)
	auditAfter := staffAuditHistory(t, newMember)
	require.Equal(t, auditBefore, auditAfter)
}

func TestStaffTOTPRecoveryRequiresNewEnrolmentAndEndsEarlierSessionsAndChallenges(t *testing.T) {
	binary := buildStaffCLI(t)
	env, clock := staffRecoveryInstance(t)
	email := fixtures.StaffEnrolledEmail
	password := fixtures.StaffEnrolledPassword
	secret := fixtures.StaffEnrolledTotpSecret
	cookie := env.StaffSignIn(t, email, password, func() string { return staffCode(t, secret, clock.Now()) })
	member := env.StaffWithToken(t, cookie.Value)
	before, err := member.StaffMeGet(t.Context())
	require.NoError(t, err)
	auditBefore := staffAuditHistory(t, member)

	anonymous := env.StaffAnonymous(t)
	login := &staffapi.StaffLoginInput{Email: email, Password: password}
	pending, err := anonymous.StaffAuthLogin(t.Context(), login)
	require.NoError(t, err)
	clock.Advance(30 * time.Second)
	oldCode := staffCode(t, secret, clock.Now())

	out, err := runStaffCLI(t, binary, "reset-totp", email)
	require.NoError(t, err, "%s", out)
	require.Contains(t, out, "re-enrol at next login")

	_, err = member.StaffMeGet(t.Context())
	testhelper.StaffRefusal(t, err, http.StatusUnauthorized)
	_, err = anonymous.StaffAuthSecondFactor(t.Context(), &staffapi.StaffSecondFactorInput{
		Challenge: pending.Challenge, Code: oldCode,
	})
	testhelper.StaffRefusal(t, err, http.StatusUnauthorized)

	challenge, err := anonymous.StaffAuthLogin(t.Context(), login)
	require.NoError(t, err)
	require.Equal(t, staffapi.StaffLoginOutcomeEnrolment, challenge.Outcome)
	require.True(t, challenge.Enrolment.Set)
	newSecret := challenge.Enrolment.Value.Secret
	require.NotEqual(t, secret, newSecret)
	confirmed, err := anonymous.StaffAuthSecondFactor(t.Context(), &staffapi.StaffSecondFactorInput{
		Challenge: challenge.Challenge, Code: staffCode(t, newSecret, clock.Now()),
	})
	require.NoError(t, err)
	newCookie, err := http.ParseSetCookie(confirmed.SetCookie)
	require.NoError(t, err)
	newMember := env.StaffWithToken(t, newCookie.Value)
	after, err := newMember.StaffMeGet(t.Context())
	require.NoError(t, err)
	require.Equal(t, before.ID, after.ID)
	require.Equal(t, before.Email, after.Email)
	require.ElementsMatch(t, before.Permissions, after.Permissions)
	auditAfter := staffAuditHistory(t, newMember)
	require.Equal(t, auditBefore, auditAfter)
}

func buildStaffCLI(t *testing.T) string {
	t.Helper()
	binary := filepath.Join(t.TempDir(), "sphericon")
	build := exec.CommandContext(t.Context(), "go", "build", "-o", binary, "github.com/getsphericon/sphericon/cmd/sphericon")
	output, err := build.CombinedOutput()
	require.NoError(t, err, "%s", output)
	return binary
}

func runStaffCLI(t *testing.T, binary, command, email string) (string, error) {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), binary, "staff", command, email)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func staffPasswordFromOutput(t *testing.T, out string) string {
	t.Helper()
	const label = "password (shown once): "
	require.Equal(t, 1, strings.Count(out, label))
	_, rest, _ := strings.Cut(out, label)
	password, _, _ := strings.Cut(rest, "\n")
	require.NotEmpty(t, password)
	return password
}

func staffRecoveryInstance(t *testing.T) (*testhelper.TestEnv, *testhelper.Clock) {
	t.Helper()
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.Committed(), testhelper.WithClock(clock.Now),
		testhelper.WithoutLicense(), testhelper.WithMode(config.ModeSelfHosted))
	cfg := testhelper.Module[*config.Config](env)
	t.Setenv("SPHERICON_DATABASE_URL", cfg.DatabaseURL)
	t.Setenv("SPHERICON_LICENSE_KEY", "")
	t.Setenv("SPHERICON_MODE", "selfhosted")
	t.Setenv("SPHERICON_ENV", "test")
	return env, clock
}

func staffCode(t *testing.T, secret string, at time.Time) string {
	t.Helper()
	code, err := totp.GenerateCode(secret, at)
	require.NoError(t, err)
	return code
}

func staffAuditHistory(t *testing.T, member *staffapi.Client) *staffapi.StaffInstanceAuditEntryList {
	t.Helper()
	audit, err := member.StaffInstanceListAuditEntries(t.Context(), staffapi.StaffInstanceListAuditEntriesParams{})
	require.NoError(t, err)
	return audit
}
