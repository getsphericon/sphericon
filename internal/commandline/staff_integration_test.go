package commandline_test

import (
	"context"
	"fmt"
	"net/http"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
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
	setStaffCLIEnv(t, database)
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
	// test writes: the first sign-in of the bootstrapped Staff member is what the test checks the bootstrap by
	challenge, err := anonymous.StaffAuthLogin(t.Context(), &staffapi.StaffLoginInput{Email: "ops@example.test", Password: password})
	require.NoError(t, err)
	require.True(t, challenge.Enrolment.Set)
	code := staffCode(t, challenge.Enrolment.Value.Secret, time.Now())
	// test writes: the second factor of the bootstrapped member's first sign-in is what the test checks the bootstrap by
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

// staffSession is a recovery instance with the enrolled staff member signed in, and a second
// login that waits at its second factor with a code generated a step later.
type staffSession struct {
	env         *testhelper.TestEnv
	clock       *testhelper.Clock
	member      *staffapi.Client
	anonymous   *staffapi.Client
	login       *staffapi.StaffLoginInput
	pending     *staffapi.StaffLoginResult
	before      *staffapi.StaffMeResource
	auditBefore *staffapi.StaffInstanceAuditEntryList
	code        string
}

func signedInWithPending(t *testing.T) staffSession {
	t.Helper()
	env, clock := staffRecoveryInstance(t)
	email := fixtures.StaffEnrolledEmail
	password := fixtures.StaffEnrolledPassword
	secret := fixtures.StaffEnrolledTotpSecret
	// test writes: the member's sign-in opens the session the recovery command must end, so it is a step of the scenario
	cookie := env.StaffSignIn(t, email, password, func() string { return staffCode(t, secret, clock.Now()) })
	member := env.StaffWithToken(t, cookie.Value)
	before, err := member.StaffMeGet(t.Context())
	require.NoError(t, err)
	auditBefore := staffAuditHistory(t, member)

	anonymous := env.StaffAnonymous(t)
	login := &staffapi.StaffLoginInput{Email: email, Password: password}
	// test writes: the login leaves the pending challenge the recovery command must end, so it is a step of the scenario
	pending, err := anonymous.StaffAuthLogin(t.Context(), login)
	require.NoError(t, err)
	clock.Advance(30 * time.Second)
	return staffSession{
		env: env, clock: clock, member: member, anonymous: anonymous, login: login, pending: pending,
		before: before, auditBefore: auditBefore, code: staffCode(t, secret, clock.Now()),
	}
}

// requireAccessPreserved is that the member signed in again keeps what it had before the recovery:
// its identity, its permissions and its audit history.
func (s staffSession) requireAccessPreserved(t *testing.T, cookie *http.Cookie) {
	t.Helper()
	newMember := s.env.StaffWithToken(t, cookie.Value)
	after, err := newMember.StaffMeGet(t.Context())
	require.NoError(t, err)
	require.Equal(t, s.before.ID, after.ID)
	require.Equal(t, s.before.Email, after.Email)
	require.ElementsMatch(t, s.before.Permissions, after.Permissions)
	auditAfter := staffAuditHistory(t, newMember)
	require.Equal(t, s.auditBefore, auditAfter)
}

func TestStaffPasswordRecoveryPreservesAccessAndEndsEarlierSessionsAndChallenges(t *testing.T) {
	binary := buildStaffCLI(t)
	s := signedInWithPending(t)
	email := fixtures.StaffEnrolledEmail
	require.NotEmpty(t, s.auditBefore.Items)
	require.Equal(t, s.before.ID, s.auditBefore.Items[0].Actor.Value.ID)

	out, err := runStaffCLI(t, binary, "reset-password", "  "+strings.ToUpper(email)+"  ")
	require.NoError(t, err, "%s", out)
	recovered := staffPasswordFromOutput(t, out)
	require.NotEqual(t, fixtures.StaffEnrolledPassword, recovered)

	_, err = s.member.StaffMeGet(t.Context())
	testhelper.StaffRefusal(t, err, http.StatusUnauthorized)
	// test writes: the second factor of the challenge issued before the recovery is refused after it
	_, err = s.anonymous.StaffAuthSecondFactor(t.Context(), &staffapi.StaffSecondFactorInput{
		Challenge: s.pending.Challenge, Code: s.code,
	})
	testhelper.StaffRefusal(t, err, http.StatusUnauthorized)
	// test writes: the login after the recovery is refused with the old password
	_, err = s.anonymous.StaffAuthLogin(t.Context(), s.login)
	testhelper.StaffRefusal(t, err, http.StatusUnauthorized)

	// test writes: the sign-in with the recovered password is what the test checks the preserved access by
	s.requireAccessPreserved(t, s.env.StaffSignIn(t, email, recovered, func() string { return s.code }))
}

func TestStaffTOTPRecoveryRequiresNewEnrolmentAndEndsEarlierSessionsAndChallenges(t *testing.T) {
	binary := buildStaffCLI(t)
	s := signedInWithPending(t)

	out, err := runStaffCLI(t, binary, "reset-totp", fixtures.StaffEnrolledEmail)
	require.NoError(t, err, "%s", out)
	require.Contains(t, out, "re-enrol at next login")

	_, err = s.member.StaffMeGet(t.Context())
	testhelper.StaffRefusal(t, err, http.StatusUnauthorized)
	// test writes: the second factor of the challenge issued before the recovery is refused after it
	_, err = s.anonymous.StaffAuthSecondFactor(t.Context(), &staffapi.StaffSecondFactorInput{
		Challenge: s.pending.Challenge, Code: s.code,
	})
	testhelper.StaffRefusal(t, err, http.StatusUnauthorized)

	// test writes: the login after the TOTP recovery starts the new enrolment the test checks
	challenge, err := s.anonymous.StaffAuthLogin(t.Context(), s.login)
	require.NoError(t, err)
	require.Equal(t, staffapi.StaffLoginOutcomeEnrolment, challenge.Outcome)
	require.True(t, challenge.Enrolment.Set)
	newSecret := challenge.Enrolment.Value.Secret
	require.NotEqual(t, fixtures.StaffEnrolledTotpSecret, newSecret)
	// test writes: the second factor confirms the new enrolment the test checks
	confirmed, err := s.anonymous.StaffAuthSecondFactor(t.Context(), &staffapi.StaffSecondFactorInput{
		Challenge: challenge.Challenge, Code: staffCode(t, newSecret, s.clock.Now()),
	})
	require.NoError(t, err)
	newCookie, err := http.ParseSetCookie(confirmed.SetCookie)
	require.NoError(t, err)
	s.requireAccessPreserved(t, newCookie)
}

// staffCLI is the CLI binary, built once for the package into binaryDir.
var staffCLI = sync.OnceValues(func() (string, error) {
	binary := filepath.Join(binaryDir, "sphericon")
	output, err := exec.Command("go", "build", "-o", binary, "github.com/getsphericon/sphericon/cmd/sphericon").CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("build the CLI: %w\n%s", err, output)
	}
	return binary, nil
})

func buildStaffCLI(t *testing.T) string {
	t.Helper()
	binary, err := staffCLI()
	require.NoError(t, err)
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
	setStaffCLIEnv(t, testhelper.Module[*config.Config](env).DatabaseURL)
	return env, clock
}

// setStaffCLIEnv points the CLI the test runs at the database, as a self-hosted test instance.
func setStaffCLIEnv(t *testing.T, databaseURL string) {
	t.Helper()
	t.Setenv("SPHERICON_DATABASE_URL", databaseURL)
	t.Setenv("SPHERICON_LICENSE_KEY", "")
	t.Setenv("SPHERICON_MODE", "selfhosted")
	t.Setenv("SPHERICON_ENV", "test")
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
