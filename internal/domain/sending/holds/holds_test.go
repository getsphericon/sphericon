package holds_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"pgregory.net/rapid"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/identity/organizations"
	"github.com/getsphericon/sphericon/internal/domain/sending/holds"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
)

func keys(rows []*ent.Hold) []string {
	return lo.Map(rows, func(h *ent.Hold, _ int) string { return h.Key })
}

type world struct {
	t   *testing.T
	env *testhelper.TestEnv
	s   *scoped.Scoped
	now time.Time
}

func newWorld(t *testing.T) world {
	t.Helper()
	env := testhelper.Setup(t)
	return world{
		t:   t,
		env: env,
		s:   scoped.New(env.DB, fixtures.AcmeID),
		now: time.Now().Truncate(time.Microsecond), // the precision the database stores
	}
}

// inWindow is newWorld with the clock inside the window of Acme's fixture holds: they began two to three
// days before FixturesNow and lapsed one day before it, so all three are active.
func inWindow(t *testing.T) world {
	t.Helper()
	w := newWorld(t)
	w.now = w.env.FixturesNow().Add(-testhelper.StaffHoldWindowAgo).Truncate(time.Microsecond)
	return w
}

// fixtureHolds are the keys of Acme's three fixture holds, ordered by key.
var fixtureHolds = []string{fixtures.HoldAcmeLapsedKey, fixtures.HoldAcmeSecondLapsedKey, fixtures.HoldAcmeThirdLapsedKey}

// holds is the module at the world's clock, honouring Staff holds or not.
func (w world) holds(staffHonoured bool) *holds.Holds {
	return holds.New(w.env.Unscoped, w.env.Bus, testhelper.Module[*organizations.Module](w.env), func() bool { return staffHonoured }, func() time.Time { return w.now })
}

func (w world) standing(t *testing.T, staffHonoured bool) holds.Standing {
	t.Helper()
	return w.standingOf(t, w.s, staffHonoured)
}

// standingOf is the standing of another Workspace of the fixtures: Frozen (suspended, held by Staff),
// FrozenDoomed (also deleted).
func (w world) standingOf(t *testing.T, s *scoped.Scoped, staffHonoured bool) holds.Standing {
	t.Helper()
	st, err := w.holds(staffHonoured).Standing(w.t.Context(), s)
	require.NoError(t, err)
	return st
}

func TestLiveWorkspaceWithOnlyLapsedHoldsIsNotFrozen(t *testing.T) {
	w := newWorld(t) // the fixture Workspace carries a lapsed hold

	st := w.standing(t, true)

	assert.Empty(t, st.Reason())
	assert.Empty(t, st.Holds())
}

// The fixture holds share one expiry: the clock stands an hour before it, at it, and an hour after.
func TestAHoldIsActiveOnlyWhileItsExpiryIsAfterNow(t *testing.T) {
	w := newWorld(t)
	expiry := w.env.Unscoped.Hold.GetX(t.Context(), fixtures.HoldAcmeLapsedID).ExpiresAt

	w.now = expiry.Add(-time.Hour)
	before := w.standing(t, true)
	beforeKeys := keys(before.Staff)
	beforeReason := before.Reason()
	w.now = expiry
	at := w.standing(t, true)
	w.now = expiry.Add(time.Hour)
	after := w.standing(t, true)

	assert.Equal(t, fixtureHolds, beforeKeys)
	assert.Equal(t, holdreason.StaffHold, beforeReason)
	assert.Empty(t, at.Staff, "a hold expiring at this very moment is not active")
	assert.Empty(t, after.Staff)
}

func TestASecondActiveHoldKeepsSendingFrozenAfterTheFirstIsCleared(t *testing.T) {
	w := inWindow(t)

	both := w.standing(t, true)
	bothKeys := keys(both.Staff)
	assert.Equal(t, fixtureHolds, bothKeys, "ordered by key")

	// test writes: clearing the first hold is the transition: the test compares the standing before and after it
	_, err := w.holds(true).Clear(w.t.Context(), w.s, holds.ClearInput{Key: fixtures.HoldAcmeLapsedKey})
	require.NoError(t, err)

	cleared := w.standing(t, true)
	clearedKeys := keys(cleared.Staff)
	clearedReason := cleared.Reason()
	assert.Equal(t, fixtureHolds[1:], clearedKeys)
	assert.Equal(t, holdreason.StaffHold, clearedReason)
}

func TestSuspensionIsItsOwnSourceBesideStaffHolds(t *testing.T) {
	w := newWorld(t)

	st := w.standingOf(t, scoped.New(w.env.DB, fixtures.FrozenID), true)
	reason := st.Reason()
	staffKeys := keys(st.Staff)

	assert.Equal(t, holdreason.WorkspaceSuspended, reason, "suspension outranks Staff holds")
	require.NotNil(t, st.SuspendedAt)
	assert.Equal(t, []string{fixtures.HoldFrozenReviewKey}, staffKeys, "never merged: the hold stays in its own list")
}

func TestDeletionOutranksSuspensionAndStaffHolds(t *testing.T) {
	w := newWorld(t)

	st := w.standingOf(t, scoped.New(w.env.DB, fixtures.FrozenDoomedID), true)
	reason := st.Reason()
	listed := keys(st.Holds())

	assert.Equal(t, holdreason.WorkspacePendingDeletion, reason)
	require.NotNil(t, st.Deletion)
	assert.Equal(t, holds.KeyPendingDeletion, st.Deletion.Key)
	assert.Equal(t, "this workspace is deleted and pending erasure", st.Deletion.Message)
	assert.NotNil(t, st.SuspendedAt)
	assert.Equal(t, []string{holds.KeyPendingDeletion, fixtures.HoldFrozenDoomedReviewKey}, listed)
}

// The module's one function decides whether Staff holds count: with it off they are ignored
// while deletion and suspension still count; deletion is reported first.
func TestReasonHonoursTheLicenseFunctionAndReportsDeletionFirst(t *testing.T) {
	w := inWindow(t)
	clock := func() time.Time { return w.now }
	on := holds.New(nil, nil, nil, func() bool { return true }, clock)
	off := holds.New(nil, nil, nil, func() bool { return false }, clock)
	reason := func(h *holds.Holds, s *scoped.Scoped) holdreason.Reason {
		t.Helper()
		ws, err := s.Workspace(w.t.Context())
		require.NoError(t, err)
		got, err := h.ReasonOf(w.t.Context(), s, ws)
		require.NoError(t, err)
		return got
	}
	frozen, frozenDoomed := scoped.New(w.env.DB, fixtures.FrozenID), scoped.New(w.env.DB, fixtures.FrozenDoomedID)

	onReason := reason(on, w.s)
	offReason := reason(off, w.s)
	assert.Equal(t, holdreason.StaffHold, onReason)
	assert.Empty(t, offReason)

	suspendedOff := reason(off, frozen)
	assert.Equal(t, holdreason.WorkspaceSuspended, suspendedOff)

	deletedOn := reason(on, frozenDoomed)
	deletedOff := reason(off, frozenDoomed)
	assert.Equal(t, holdreason.WorkspacePendingDeletion, deletedOn)
	assert.Equal(t, holdreason.WorkspacePendingDeletion, deletedOff)
}

func TestStaffSinceIsIndependentOfTheOrderOfRenewedAndOriginalHolds(t *testing.T) {
	require.Zero(t, (holds.Standing{}).StaffSince())
	rapid.Check(t, func(t *rapid.T) {
		earliest := time.Unix(rapid.Int64Range(1, 1000).Draw(t, "earliest"), 0).UTC()
		n := rapid.IntRange(1, 12).Draw(t, "holds")
		staff := make([]*ent.Hold, n)
		start := earliest
		for i := range staff {
			staff[i] = rapid.SampledFrom([]*ent.Hold{
				{CreatedAt: start},
				{CreatedAt: start.Add(-24 * time.Hour), ReactivatedAt: new(start)},
			}).Draw(t, "original or renewed")
			start = start.Add(time.Duration(rapid.IntRange(1, 60).Draw(t, "minutes later")) * time.Minute)
		}
		for i := len(staff) - 1; i > 0; i-- {
			j := rapid.IntRange(0, i).Draw(t, "swap")
			staff[i], staff[j] = staff[j], staff[i]
		}
		require.Equal(t, earliest, (holds.Standing{Staff: staff}).StaffSince())
	})
}

// The Hold of a Workspace pending deletion is the app's own: a person reads it in the Instance's
// language and a program in English (ADR 0381).
func TestThePendingDeletionHoldReadsInItsReadersLanguage(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithLocale(t, "es"))
	s := scoped.New(env.DB, fixtures.FrozenDoomedID)
	m := testhelper.Module[*holds.Holds](env)

	frontend, err := m.Standing(t.Context(), s)
	require.NoError(t, err)
	program, err := m.Standing(i18n.WithEnglish(t.Context()), s)
	require.NoError(t, err)

	deleted := i18n.TIn(i18n.Spanish, i18n.ReasonsHoldDeleted, nil)
	assert.Equal(t, deleted, frontend.Deletion.Message)
	assert.Equal(t, "this workspace is deleted and pending erasure", program.Deletion.Message)
}
