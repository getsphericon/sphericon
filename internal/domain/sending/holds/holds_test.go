package holds_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"pgregory.net/rapid"

	"github.com/getsphericon/sphericon/ent"
	enthold "github.com/getsphericon/sphericon/ent/hold"
	"github.com/getsphericon/sphericon/internal/domain/sending/holds"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/holdreason"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func keys(rows []*ent.Hold) []string {
	return lo.Map(rows, func(h *ent.Hold, _ int) string { return h.Key })
}

type world struct {
	t   *testing.T
	env *testhelper.TestEnv
	s   *ent.Scoped
	now time.Time
}

func newWorld(t *testing.T) world {
	t.Helper()
	env := testhelper.Setup(t)
	return world{
		t:   t,
		env: env,
		s:   env.DB.Scoped(fixtures.AcmeID),
		now: time.Now().Truncate(time.Microsecond), // the precision the database stores
	}
}

// until moves the expiry of a fixture hold of Acme: the fixture holds are all lapsed.
func (w world) until(id int64, expires time.Time) {
	w.env.ExtendHold(w.t.Context(), fixtures.AcmeID, id, expires)
}

// holds is the module at the world's clock, honouring Staff holds or not.
func (w world) holds(staffHonoured bool) *holds.Holds {
	return holds.New(w.env.Unscoped, func() bool { return staffHonoured }, 0, func() time.Time { return w.now })
}

func (w world) standing(t *testing.T, staffHonoured bool) holds.Standing {
	t.Helper()
	st, err := w.holds(staffHonoured).Standing(w.t.Context(), w.s)
	require.NoError(t, err)
	return st
}

func TestLiveWorkspaceWithOnlyLapsedHoldsIsNotFrozen(t *testing.T) {
	w := newWorld(t) // the fixture Workspace carries a lapsed hold

	st := w.standing(t, true)

	assert.Empty(t, st.Reason())
	assert.Empty(t, st.Holds())
}

func TestAHoldIsActiveOnlyWhileItsExpiryIsAfterNow(t *testing.T) {
	w := newWorld(t)
	w.until(fixtures.HoldAcmeLapsedID, w.now.Add(time.Hour))
	w.until(fixtures.HoldAcmeSecondLapsedID, w.now)
	w.until(fixtures.HoldAcmeThirdLapsedID, w.now.Add(-time.Hour))

	st := w.standing(t, true)
	staffKeys := keys(st.Staff)
	reason := st.Reason()

	assert.Equal(t, []string{fixtures.HoldAcmeLapsedKey}, staffKeys)
	assert.Equal(t, holdreason.StaffHold, reason)
}

func TestASecondActiveHoldKeepsSendingFrozenAfterTheFirstIsCleared(t *testing.T) {
	w := newWorld(t)
	w.until(fixtures.HoldAcmeSecondLapsedID, w.now.Add(time.Hour))
	w.until(fixtures.HoldAcmeLapsedID, w.now.Add(time.Hour))

	both := w.standing(t, true)
	bothKeys := keys(both.Staff)
	assert.Equal(t, []string{fixtures.HoldAcmeLapsedKey, "lapsed-second"}, bothKeys, "ordered by key")

	_, err := w.s.Hold().Delete().Where(enthold.Key(fixtures.HoldAcmeLapsedKey)).Exec(w.t.Context())
	require.NoError(t, err)

	cleared := w.standing(t, true)
	clearedKeys := keys(cleared.Staff)
	clearedReason := cleared.Reason()
	assert.Equal(t, []string{"lapsed-second"}, clearedKeys)
	assert.Equal(t, holdreason.StaffHold, clearedReason)
}

func TestSuspensionIsItsOwnSourceBesideStaffHolds(t *testing.T) {
	w := newWorld(t)
	w.env.SuspendWorkspace(w.t.Context(), fixtures.AcmeID, w.now)
	w.until(fixtures.HoldAcmeLapsedID, w.now.Add(time.Hour))

	st := w.standing(t, true)
	reason := st.Reason()
	staffKeys := keys(st.Staff)

	assert.Equal(t, holdreason.WorkspaceSuspended, reason, "suspension outranks Staff holds")
	require.NotNil(t, st.SuspendedAt)
	assert.Equal(t, []string{fixtures.HoldAcmeLapsedKey}, staffKeys, "never merged: the hold stays in its own list")
}

func TestDeletionOutranksSuspensionAndStaffHolds(t *testing.T) {
	w := newWorld(t)
	w.env.SuspendWorkspace(w.t.Context(), fixtures.AcmeID, w.now)
	w.env.DeleteWorkspace(t, fixtures.AcmeID, w.now)
	w.until(fixtures.HoldAcmeLapsedID, w.now.Add(time.Hour))

	st := w.standing(t, true)
	reason := st.Reason()
	listed := keys(st.Holds())

	assert.Equal(t, holdreason.WorkspacePendingDeletion, reason)
	require.NotNil(t, st.Deletion)
	assert.Equal(t, holds.KeyPendingDeletion, st.Deletion.Key)
	assert.Equal(t, "this workspace is deleted and pending erasure", st.Deletion.Message)
	assert.NotNil(t, st.SuspendedAt)
	assert.Equal(t, []string{holds.KeyPendingDeletion, fixtures.HoldAcmeLapsedKey}, listed)
}

func TestWithoutTheStaffLicenseHoldsAreIgnoredButDeletionAndSuspensionCount(t *testing.T) {
	w := newWorld(t)
	w.until(fixtures.HoldAcmeLapsedID, w.now.Add(time.Hour))

	unlicensed := w.standing(t, false)
	unlicensedReason := unlicensed.Reason()
	assert.Empty(t, unlicensedReason)
	assert.Empty(t, unlicensed.Staff)

	w.env.SuspendWorkspace(w.t.Context(), fixtures.AcmeID, w.now)
	suspended := w.standing(t, false)
	suspendedReason := suspended.Reason()
	assert.Equal(t, holdreason.WorkspaceSuspended, suspendedReason)

	w.env.DeleteWorkspace(t, fixtures.AcmeID, w.now)
	deleted := w.standing(t, false)
	deletedReason := deleted.Reason()
	assert.Equal(t, holdreason.WorkspacePendingDeletion, deletedReason)
}

// The module's one function decides whether Staff holds count: with it off they are ignored
// while deletion and suspension still count; deletion is reported first.
func TestReasonHonoursTheLicenseFunctionAndReportsDeletionFirst(t *testing.T) {
	w := newWorld(t)
	w.until(fixtures.HoldAcmeLapsedID, w.now.Add(time.Hour))
	clock := func() time.Time { return w.now }
	on := holds.New(nil, func() bool { return true }, 0, clock)
	off := holds.New(nil, func() bool { return false }, 0, clock)
	reason := func(h *holds.Holds) holdreason.Reason {
		t.Helper()
		ws, err := w.s.Workspace(w.t.Context())
		require.NoError(t, err)
		got, err := h.ReasonOf(w.t.Context(), w.s, ws)
		require.NoError(t, err)
		return got
	}

	onReason := reason(on)
	offReason := reason(off)
	assert.Equal(t, holdreason.StaffHold, onReason)
	assert.Empty(t, offReason)

	w.env.SuspendWorkspace(w.t.Context(), fixtures.AcmeID, w.now)
	suspendedOff := reason(off)
	assert.Equal(t, holdreason.WorkspaceSuspended, suspendedOff)

	w.env.DeleteWorkspace(t, fixtures.AcmeID, w.now)
	deletedOn := reason(on)
	deletedOff := reason(off)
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
