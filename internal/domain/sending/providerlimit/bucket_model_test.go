package providerlimit_test

import (
	"math"
	"slices"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/time/rate"
	"pgregory.net/rapid"

	"github.com/getsphericon/sphericon/ent/connectionlimiter"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/providerlimit"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/ratebucket"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// limitsModel is the specification of the limits. The rate per second is golang.org/x/time/rate in
// tenths of a message: a limiter whose burst is a tenth of a second of the ceiling, at least one
// message, from which a message may borrow what is regained within ratebucket.MaxSlotWait. A maximum per 24 hours is a list of the moments messages went at,
// each counting until the end of its hour of the clock is 24 hours old. A marketing send needs room
// under every limit and is counted under each or none; a Transactional send is counted without
// waiting. A bucket not spent from yet is full at any ceiling. A changed ceiling keeps the balance: the
// limiter reads the ceilings on each call and applies them to the bucket as of its last write (ADR
// 0023), so each call of the model first sets it at that write (SetLimitAt and SetBurstAt), and lifts
// the burst again after it, so a lowered ceiling caps the balance only when a call reads it.
type limitsModel struct {
	perSecond, perDay, sendCap *int

	second  *rate.Limiter // nil without a rate per second
	written time.Time     // the last message; zero before the first
	went    []time.Time
}

func newLimitsModel(limits providerlimit.Limits, sendCap *int) *limitsModel {
	m := &limitsModel{perDay: limits.PerDay, sendCap: sendCap}
	if limits.PerSecond != nil {
		m.setPerSecond(*limits.PerSecond)
	}
	return m
}

// tenths is what one message takes of the model's per-second limiter.
const tenths = 10

// atSecond runs fn on the per-second limiter with the ceiling in force, as of the last write.
func (m *limitsModel) atSecond(fn func(*rate.Limiter)) {
	if m.second == nil {
		return
	}
	m.second.SetLimitAt(m.written, rate.Limit(tenths**m.perSecond))
	m.second.SetBurstAt(m.written, max(tenths, *m.perSecond))
	fn(m.second)
	m.second.SetBurstAt(m.written, math.MaxInt)
}

// wait is how long until every limit has room for one more message at now (zero when each does), the
// wait for the slot a granted one takes, and whether rounding could decide either way.
func (m *limitsModel) wait(now time.Time, broadcast bool) (wait, slot time.Duration, borderline bool) {
	m.atSecond(func(lim *rate.Limiter) {
		tokens := lim.TokensAt(now) / tenths
		if tokens < 1 {
			slot = time.Duration((1 - tokens) / float64(*m.perSecond) * float64(time.Second))
		}
		borderline = math.Abs(tokens-1) < 1e-6 || (slot-ratebucket.MaxSlotWait).Abs() < 2*time.Millisecond
		if slot > ratebucket.MaxSlotWait {
			wait = slot
		}
	})
	for _, maximum := range []*int{m.perDay, m.sendCap} {
		if maximum == nil {
			continue
		}
		part := *maximum
		if broadcast {
			part -= part / 10
		}
		wait = max(wait, m.opens(part, now).Sub(now))
	}
	if wait > 0 {
		slot = 0
	}
	return wait, slot, borderline
}

// opens is the first moment from now on at which fewer than part of the messages still count.
func (m *limitsModel) opens(part int, now time.Time) time.Time {
	backs := lo.FilterMap(m.went, func(at time.Time, _ int) (time.Time, bool) {
		back := at.Truncate(time.Hour).Add(25 * time.Hour)
		return back, back.After(now)
	})
	if len(backs) < part {
		return now
	}
	slices.SortFunc(backs, time.Time.Compare)
	return backs[len(backs)-part]
}

// take counts one message at now under every limit.
func (m *limitsModel) take(now time.Time) {
	m.atSecond(func(lim *rate.Limiter) {
		lim.ReserveN(now, tenths)
		m.written = now // before the burst is lifted, which is as of this write
	})
	m.written = now
	m.went = append(m.went, now)
}

// giveBackSlot returns a message's token to the per-second limiter, up to its burst.
func (m *limitsModel) giveBackSlot(now time.Time) {
	m.atSecond(func(lim *rate.Limiter) {
		lim.SetBurstAt(now, max(tenths, *m.perSecond))
		lim.ReserveN(now, -tenths)
		m.written = now
	})
}

// setPerSecond changes the rate per second; the next call applies it.
func (m *limitsModel) setPerSecond(ceiling int) {
	m.perSecond = &ceiling
	if m.written.IsZero() {
		m.second = rate.NewLimiter(rate.Limit(tenths*ceiling), max(tenths, ceiling)) // not spent from yet: full
	}
}

// drawLimits draws the ceilings of a run: per second, per day or both, and a Send cap or none.
func drawLimits(t *rapid.T) (limits providerlimit.Limits, sendCap *int) {
	if rapid.Bool().Draw(t, "limited per second") {
		limits.PerSecond = new(rapid.IntRange(1, 20).Draw(t, "per second"))
	}
	if limits.PerSecond == nil || rapid.Bool().Draw(t, "limited per day") {
		limits.PerDay = new(rapid.IntRange(1, 40).Draw(t, "per day"))
	}
	if rapid.Bool().Draw(t, "send cap") {
		sendCap = new(rapid.IntRange(1, 40).Draw(t, "send cap per day"))
	}
	return limits, sendCap
}

// limiterRun drives the limiter and the model side by side: each exported method is an action of
// the state machine rapid draws.
type limiterRun struct {
	s      *scoped.Scoped
	within providerlimit.Tx
	model  *limitsModel
	now    time.Time
	// spent is what each message of model.went was counted as, in the same order.
	spent []providerlimit.Spent
	// rates is the rate per second each was spent under, zero for none.
	rates []int
}

// buckets spends at the run's clock as it stands at each call.
func (r *limiterRun) buckets() *providerlimit.Buckets {
	return providerlimit.NewBuckets(r.within, func() time.Time { return r.now })
}

// reservation is what a send spends from, with the ceilings the model holds now.
func (r *limiterRun) reservation(broadcast bool) providerlimit.Reservation {
	return providerlimit.Reservation{
		ConnectionID: fixtures.ConnectionAcmeVonageID,
		Limits:       providerlimit.Limits{PerSecond: r.model.perSecond, PerDay: r.model.perDay},
		SendCap:      r.model.sendCap,
		Broadcast:    broadcast,
	}
}

// Reserve asks for one message, of a Broadcast or not: granted exactly when the model has room under
// each limit, and when denied, with the model's wait (rounded up to a millisecond), after which it is granted.
func (r *limiterRun) Reserve(t *rapid.T) {
	broadcast := rapid.Bool().Draw(t, "broadcast")
	want, slot, borderline := r.model.wait(r.now, broadcast)

	// test writes: Reserve is the operation under test: the model test asserts every reservation against the model
	reserved, err := r.buckets().Reserve(t.Context(), r.s, r.reservation(broadcast))

	require.NoErrorf(t, err, "reserve at %v", r.now)
	expected := expectedWait(want, borderline, reserved.Wait)
	modelGrants := expected == 0
	granted := reserved.Wait == 0
	assert.Equalf(t, modelGrants, granted, "at %v the model waits %v, the limiter %v", r.now, expected, reserved.Wait)
	assert.InDeltaf(t, expected, reserved.Wait, float64(2*time.Millisecond), "at %v the wait", r.now)
	if granted && !borderline {
		assert.InDeltaf(t, slot, reserved.Slot, float64(2*time.Millisecond), "at %v the slot", r.now)
	}
	if reserved.Wait != 0 {
		r.now = r.now.Add(reserved.Wait)
		// test writes: Reserve is the operation under test: the model test asserts a reservation after the reported wait is granted
		again, err := r.buckets().Reserve(t.Context(), r.s, r.reservation(broadcast))
		require.NoError(t, err)
		require.Zerof(t, again.Wait, "after the reported wait of %v the reservation still waits", reserved.Wait)
		reserved = again
	}
	r.took(reserved.Spent)
}

func (r *limiterRun) took(spent providerlimit.Spent) {
	r.model.take(r.now)
	r.spent = append(r.spent, spent)
	r.rates = append(r.rates, lo.FromPtr(r.model.perSecond))
}

// expectedWait is the wait the limiter must report: the model's, or the limiter's own when a bucket
// holds so close to one token that rounding may decide either way.
func expectedWait(model time.Duration, borderline bool, limiter time.Duration) time.Duration {
	if borderline {
		return limiter
	}
	return model
}

// Spend takes a token for a Transactional send, granted or not.
func (r *limiterRun) Spend(t *rapid.T) {
	// test writes: Spend is the operation under test: the model test asserts it against the model
	spent, err := r.buckets().Spend(t.Context(), r.s, r.reservation(false))
	require.NoErrorf(t, err, "spend at %v", r.now)
	r.took(spent)
}

// GiveBack gives any earlier message back: it counts under no maximum per 24 hours any more, and the
// rate per second stays spent once the provider was called; a message no call was made for gives its
// slot back too (drawn only while the rate is the one it was spent under).
func (r *limiterRun) GiveBack(t *rapid.T) {
	if len(r.spent) == 0 {
		t.Skip("nothing was spent yet")
	}
	i := rapid.IntRange(0, len(r.spent)-1).Draw(t, "message")
	spent := r.spent[i]
	unused := r.rates[i] > 0 && r.rates[i] == lo.FromPtr(r.model.perSecond) && rapid.Bool().Draw(t, "no call made")
	if !unused {
		spent = spent.Called()
	}
	// test writes: GiveBack is the operation under test: the reservations after it are asserted against the model
	require.NoError(t, r.buckets().GiveBack(t.Context(), r.s, spent))
	if unused {
		r.model.giveBackSlot(r.now)
	}
	r.spent = slices.Delete(r.spent, i, i+1)
	r.rates = slices.Delete(r.rates, i, i+1)
	r.model.went = slices.Delete(r.model.went, i, i+1)
}

// LetTimePass moves the clock by up to two minutes, or now and then by up to a day.
func (r *limiterRun) LetTimePass(t *rapid.T) {
	most := 120_000
	if rapid.IntRange(0, 9).Draw(t, "long wait") == 0 {
		most = 86_400_000
	}
	r.now = r.now.Add(time.Duration(rapid.IntRange(0, most).Draw(t, "milliseconds")) * time.Millisecond)
}

// ChangeCeiling raises or lowers the ceiling of one limit that applies.
func (r *limiterRun) ChangeCeiling(t *rapid.T) {
	var change []func()
	if r.model.perSecond != nil {
		change = append(change, func() { r.model.setPerSecond(rapid.IntRange(1, 20).Draw(t, "per second")) })
	}
	if r.model.perDay != nil {
		change = append(change, func() { r.model.perDay = new(rapid.IntRange(1, 40).Draw(t, "per day")) })
	}
	if r.model.sendCap != nil {
		change = append(change, func() { r.model.sendCap = new(rapid.IntRange(1, 40).Draw(t, "send cap")) })
	}
	change[rapid.IntRange(0, len(change)-1).Draw(t, "limit")]()
}

// Check holds nothing between actions: each action checks what it did.
func (*limiterRun) Check(*rapid.T) {}

// Whatever mix of marketing sends, Transactional sends, messages given back, waiting and changed ceilings, a reservation is
// granted exactly when the model has room under every limit, the Connection's two and the Send cap, and
// a denied one reports the model's wait, after which it is granted.
func TestTheLimitsFollowTheModel(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.AcmeID)
	start := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)

	rapid.Check(t, func(t *rapid.T) {
		// Each run starts from no limiter rows, so the first reservation creates them.
		// test writes: the property's runs share this one test database, so each run clears the limiter rows the run before it left
		env.Unscoped.ConnectionLimiter.Delete().Where(connectionlimiter.ConnectionID(fixtures.ConnectionAcmeVonageID)).ExecX(t.Context())
		// test writes: the same reset between runs, for the Send cap's limiter row
		_, err := s.SendCapLimiter().Delete().Exec(t.Context())
		require.NoError(t, err)
		limits, sendCap := drawLimits(t)
		run := &limiterRun{s: s, within: env.Bus.WithinAuditTx, model: newLimitsModel(limits, sendCap), now: start}

		t.Repeat(rapid.StateMachineActions(run))
	})
}
