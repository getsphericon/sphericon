package jobs_test

import (
	"errors"
	"testing"
	"time"

	"github.com/pquerna/otp/totp"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/domain/identity/passkeys"
	"github.com/getsphericon/sphericon/internal/domain/identity/secondfactors"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Umbrella's requirement started 2026-03-01: Rita's grace ends 2026-03-08, Nina's (she
// joined 2026-03-05) 2026-03-12. Sam has a Second factor. Fixture times are UTC.
var (
	ritaDeadline = time.Date(2026, 3, 8, 0, 0, 0, 0, time.UTC)
	ninaDeadline = time.Date(2026, 3, 12, 0, 0, 0, 0, time.UTC)
)

// remind runs the reminder sweep at now: each reminder it claims is published, and its Notice is
// sent when the test reads env.SystemMail.
func remind(t *testing.T, env *testhelper.TestEnv, now time.Time) {
	t.Helper()
	keys := testhelper.Module[*passkeys.Module](env)
	factors := secondfactors.New(env.DB, env.Bus, env.Cipher, testhelper.Module[*users.Module](env), keys, memberships.New(env.Unscoped, env.Bus, testhelper.Module[*workspaces.Module](env), func() time.Time { return now }), func() time.Time { return now })
	sweep := jobs.NewRemindSecondFactorWorker(factors, env.Unscoped)
	require.NoError(t, sweep.Work(t.Context(), job(jobs.RemindSecondFactorArgs{})))
}

func recipients(env *testhelper.TestEnv) []string {
	to := make([]string, 0, len(env.SystemMail.Messages()))
	msgs := env.SystemMail.Messages()
	for i := range msgs {
		to = append(to, msgs[i].To)
	}
	return to
}

func TestSecondFactorReminderIsSentOnceADayBeforeTheDeadline(t *testing.T) {
	env := testhelper.Setup(t)

	remind(t, env, ritaDeadline.Add(-25*time.Hour))
	assert.Empty(t, env.SystemMail.Messages(), "more than a day before any deadline")

	remind(t, env, ritaDeadline.Add(-23*time.Hour))
	msgs := env.SystemMail.Messages()
	require.Equal(t, []string{fixtures.UmbrellaOwnerRitaEmail}, recipients(env), "only Rita's deadline is a day away")
	assert.Contains(t, msgs[0].Subject, "One day left")
	assert.Contains(t, msgs[0].Subject, "Umbrella")
	assert.Contains(t, msgs[0].Text, ritaDeadline.UTC().Format("2006-01-02 15:04 UTC"))
	assert.Contains(t, msgs[0].Text, env.AppURL+"/account/security")

	remind(t, env, ritaDeadline.Add(-22*time.Hour))
	remind(t, env, ritaDeadline.Add(-time.Hour))
	assert.Equal(t, []string{fixtures.UmbrellaOwnerRitaEmail}, recipients(env), "Rita is reminded once")

	remind(t, env, ninaDeadline.Add(-12*time.Hour))
	assert.Equal(t, []string{fixtures.UmbrellaOwnerRitaEmail, fixtures.UmbrellaMemberNinaEmail}, recipients(env),
		"Nina's later Membership has its own deadline; Sam, with a Second factor, gets nothing")
}

// The deadline is printed in the User time zone (ADR 0068), with the zone's name.
func TestSecondFactorReminderShowsTheDeadlineInTheUserTimeZone(t *testing.T) {
	env := testhelper.Setup(t)
	// Berlin's owner joined on 2026-01-01, after its requirement started: her grace ends 2026-01-08 00:00 UTC, 01:00 in her zone.
	berlinDeadline := time.Date(2026, 1, 8, 0, 0, 0, 0, time.UTC)

	remind(t, env, berlinDeadline.Add(-12*time.Hour))
	msgs := env.SystemMail.Messages()
	require.Equal(t, []string{fixtures.BerlinOwnerEmail}, recipients(env))
	assert.Contains(t, msgs[0].Text, "2026-01-08 01:00 Europe/Berlin")
}

func TestNoSecondFactorReminderForAUserWhoEnrolledOrWhoseGraceEnded(t *testing.T) {
	env := testhelper.Setup(t)
	// test writes: Nina starting the second-factor enrollment is the transition under test: with it confirmed she is no longer reminded; a fixture enrollment would change Umbrella's reminders for the other tests
	enrollment, err := testhelper.Module[*secondfactors.Module](env).StartEnrollment(t.Context(), env.DB.User.GetX(t.Context(), fixtures.UmbrellaMemberNinaID), users.IdentityProof{Password: fixtures.UmbrellaMemberNinaPassword})
	require.NoError(t, err)
	code, err := totp.GenerateCode(enrollment.Secret, time.Now())
	require.NoError(t, err)
	// test writes: Nina confirming the enrollment is the transition under test: the reminder sweep must then skip her though Rita's grace has ended
	_, err = testhelper.Module[*secondfactors.Module](env).ConfirmEnrollment(t.Context(), env.DB.User.GetX(t.Context(), fixtures.UmbrellaMemberNinaID), secondfactors.ConfirmInput{EnrollmentID: enrollment.ID, Code: code, Proof: users.IdentityProof{Password: fixtures.UmbrellaMemberNinaPassword}})
	require.NoError(t, err)

	remind(t, env, ninaDeadline.Add(-12*time.Hour))
	assert.Empty(t, env.SystemMail.Messages(), "Nina enrolled; Rita's grace has already ended")
}

func TestSecondFactorReminderIsSentAgainForARestartedRequirement(t *testing.T) {
	env := testhelper.Setup(t)
	remind(t, env, ritaDeadline.Add(-12*time.Hour))
	require.Equal(t, []string{fixtures.UmbrellaOwnerRitaEmail}, recipients(env))

	// Switched off and on again a month later: a new grace for everyone.
	restart := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
	// test writes: the requirement's restart, its start moving a month on, is the change the reminder sweep is checked against.
	_, err := env.DB.Workspace.UpdateOneID(fixtures.UmbrellaID).SetSecondFactorRequiredAt(restart).Save(t.Context())
	require.NoError(t, err)

	remind(t, env, restart.Add(6*24*time.Hour+time.Hour))
	to := recipients(env)
	require.ElementsMatch(t, []string{fixtures.UmbrellaOwnerRitaEmail, fixtures.UmbrellaOwnerRitaEmail, fixtures.UmbrellaMemberNinaEmail}, to)
	assert.Equal(t, fixtures.UmbrellaOwnerRitaEmail, to[0], "the reminder of the earlier grace")
	assert.ElementsMatch(t, []string{fixtures.UmbrellaOwnerRitaEmail, fixtures.UmbrellaMemberNinaEmail}, to[1:],
		"Rita, already reminded in the earlier grace, is reminded again")
}

// A reminder whose send fails is not claimed again by the next tick: its send job is retried on
// its own, and Rita is reminded once.
func TestAFailedSecondFactorReminderIsRetriedByItsSendJob(t *testing.T) {
	env := testhelper.Setup(t)
	env.SystemMail.SetErr(errors.New("smtp down"))
	remind(t, env, ritaDeadline.Add(-12*time.Hour))
	assert.Empty(t, env.SystemMail.Messages(), "the send failed")

	env.SystemMail.SetErr(nil)
	remind(t, env, ritaDeadline.Add(-11*time.Hour))
	env.RetryJobs(t, jobs.SendNoticeArgs{})
	assert.Equal(t, []string{fixtures.UmbrellaOwnerRitaEmail}, recipients(env))
}

// A User who holds a Passkey but no Second factor is withheld after a password login once
// the grace ends (ADR 0051), so the reminder counts her grace like any other User's and
// names the Passkey as a way out.
func TestAPasskeyHolderWithoutASecondFactorIsRemindedAndToldBothWaysOut(t *testing.T) {
	env := testhelper.Setup(t)
	started := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC) // Keys' requirement

	remind(t, env, started.Add(6*24*time.Hour+time.Hour))

	pat := env.SystemMail.To(fixtures.KeysOwnerEmail)
	patReminders := lo.Map(pat, func(m messaging.EmailMessage, _ int) string { return m.Subject })
	require.Equal(t, []string{"One day left to set up two-factor authentication for " + fixtures.KeysName}, patReminders,
		"Keys' owner holds a Passkey and no Second factor: her password sessions are withheld")
	assert.Contains(t, pat[0].Text, "Passkey")
	assert.Contains(t, pat[0].Text, env.AppURL+"/account/security")
}
