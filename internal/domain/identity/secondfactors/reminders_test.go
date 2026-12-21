package secondfactors_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/domain/identity/passkeys"
	"github.com/getsphericon/sphericon/internal/domain/identity/secondfactors"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events/identityevents"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Umbrella's requirement started 2026-03-01: Rita's grace ends 2026-03-08, Nina's (she
// joined 2026-03-05) 2026-03-12. Fixture times are UTC.
var (
	ritaGraceEnds = time.Date(2026, 3, 8, 0, 0, 0, 0, time.UTC)
	ninaGraceEnds = time.Date(2026, 3, 12, 0, 0, 0, 0, time.UTC)
)

// remindedUsers are the Users of the reminders the test's sweeps claimed, in claim order.
func remindedUsers(t *testing.T, env *testhelper.TestEnv) []int64 {
	t.Helper()
	reminders := testhelper.Queued[*identityevents.SecondFactorReminderDue](t, env, identityevents.NameMembershipSecondFactorReminderDue)
	ids := make([]int64, 0, len(reminders))
	for _, due := range reminders {
		m, err := env.Unscoped.Membership.Get(t.Context(), due.MembershipID)
		require.NoError(t, err)
		ids = append(ids, m.UserID)
	}
	return ids
}

// remindAt runs the reminder sweep of a module whose clock reads at.
func remindAt(t *testing.T, env *testhelper.TestEnv, at time.Time) error {
	t.Helper()
	keys := testhelper.Module[*passkeys.Module](env)
	factors := secondfactors.New(env.DB, env.Bus, env.Cipher, testhelper.Module[*users.Module](env), keys, func() time.Time { return at })
	// test writes: RemindDeadlines is the operation under test: every caller asserts the reminders it queued
	return secondfactors.NewWorkspaceFactors(factors, memberships.New(env.Unscoped, env.Bus, testhelper.Module[*workspaces.Module](env), func() time.Time { return at })).RemindDeadlines(t.Context(), env.Unscoped)
}

func TestRemindDeadlinesClaimsEachGraceOnce(t *testing.T) {
	env := testhelper.Setup(t)

	err := remindAt(t, env, ritaGraceEnds.Add(-25*time.Hour))
	require.NoError(t, err)
	reminded := remindedUsers(t, env)
	assert.Empty(t, reminded, "more than a day before any deadline")

	for _, at := range []time.Duration{-23 * time.Hour, -22 * time.Hour, -time.Hour} {
		err = remindAt(t, env, ritaGraceEnds.Add(at))
		require.NoError(t, err)
	}
	reminded = remindedUsers(t, env)
	assert.Equal(t, []int64{fixtures.UmbrellaOwnerRitaID}, reminded, "Rita is reminded once")

	err = remindAt(t, env, ninaGraceEnds.Add(-12*time.Hour))
	require.NoError(t, err)
	reminded = remindedUsers(t, env)
	assert.Equal(t, []int64{fixtures.UmbrellaOwnerRitaID, fixtures.UmbrellaMemberNinaID}, reminded,
		"Nina's later Membership has its own deadline")
}

// A claimed reminder carries the deadline of the grace it is for.
func TestRemindDeadlinesPublishesTheDeadline(t *testing.T) {
	env := testhelper.Setup(t)

	err := remindAt(t, env, ritaGraceEnds.Add(-12*time.Hour))
	require.NoError(t, err)

	reminded := remindedUsers(t, env)
	require.Equal(t, []int64{fixtures.UmbrellaOwnerRitaID}, reminded)
	due := testhelper.Queued[*identityevents.SecondFactorReminderDue](t, env, identityevents.NameMembershipSecondFactorReminderDue)
	reminder := due[0]
	assert.True(t, ritaGraceEnds.Equal(reminder.Deadline))
	assert.EqualValues(t, fixtures.UmbrellaID, reminder.WorkspaceID)
}

func TestRemindDeadlinesRemindsAgainForARestartedRequirement(t *testing.T) {
	env := testhelper.Setup(t)
	err := remindAt(t, env, ritaGraceEnds.Add(-12*time.Hour))
	require.NoError(t, err)

	// The transition under test: the requirement is lifted and switched on again through the Workspace
	// module, and it starts anew now.
	umbrella := env.DB.Scoped(fixtures.UmbrellaID)
	switchRequirement := testhelper.Module[*workspaces.Module](env).SetSecondFactorRequirement
	_, err = switchRequirement(t.Context(), umbrella, workspaces.SetSecondFactorRequirementInput{Required: false})
	require.NoError(t, err)
	restarted, err := switchRequirement(t.Context(), umbrella, workspaces.SetSecondFactorRequirementInput{Required: true})
	require.NoError(t, err)
	restart := *restarted.SecondFactorRequiredAt
	err = remindAt(t, env, restart.Add(6*24*time.Hour+time.Hour))
	require.NoError(t, err)

	reminded := remindedUsers(t, env)
	assert.Contains(t, reminded[1:], int64(fixtures.UmbrellaOwnerRitaID), "Rita, reminded in the earlier grace, is reminded again")
}
