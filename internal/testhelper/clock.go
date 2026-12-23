package testhelper

import (
	"sync"
	"testing"
	"time"

	"github.com/samber/lo"
)

// Clock is a clock a test sets and moves by hand: the Instance reads it through
// WithClock(clock.Now), and a module a test builds takes clock.Now. It is safe for concurrent use,
// so writers racing on goroutines of their own read it while the test moves it.
type Clock struct {
	mu sync.Mutex
	at time.Time
}

// NewClock is a Clock standing at at.
func NewClock(at time.Time) *Clock { return &Clock{at: at} }

// Now is the time the clock stands at.
func (c *Clock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.at
}

// Set moves the clock to at.
func (c *Clock) Set(at time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.at = at
}

// Advance moves the clock forward by d.
func (c *Clock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.at = c.at.Add(d)
}

// StaffHoldWindowAgo is how long before FixturesNow a clock stands inside the window of the
// fixtures' Staff holds: they began two to three days before FixturesNow and lapsed one day before
// it, so an hour before they lapse every one of them is active, with no row written, and moving
// the clock on two hours lapses them.
const StaffHoldWindowAgo = 25 * time.Hour

// SetupInStaffHoldWindow is Setup with the Instance's clock, returned, standing inside the window of
// the fixtures' Staff holds (StaffHoldWindowAgo): a test that wants a Workspace frozen moves the
// clock there, and moves it on to FixturesNow or after for the hold to lapse.
func SetupInStaffHoldWindow(t *testing.T, opts ...Option) (*TestEnv, *Clock) {
	t.Helper()
	return setupBeforeFixturesNow(t, StaffHoldWindowAgo, opts...)
}

// setupBeforeFixturesNow is Setup with the Instance's clock, returned, standing ago before FixturesNow.
func setupBeforeFixturesNow(t *testing.T, ago time.Duration, opts ...Option) (*TestEnv, *Clock) {
	t.Helper()
	clock := NewClock(time.Now())
	env := Setup(t, append(opts, WithClock(clock.Now))...)
	clock.Set(env.FixturesNow().Add(-ago))
	return env, clock
}

// SetupAtFixturesNow is Setup with the Instance's clock standing at FixturesNow, the instant the
// fixtures' relative dates count from, so a report's days are known.
func SetupAtFixturesNow(t *testing.T, opts ...Option) *TestEnv {
	t.Helper()
	return SetupAtFixturesDaysAgo(t, 0, opts...)
}

// SetupAtFixturesDaysAgo is Setup with the Instance's clock standing days before FixturesNow.
func SetupAtFixturesDaysAgo(t *testing.T, days int, opts ...Option) *TestEnv {
	t.Helper()
	// FixturesNow is in UTC, where every day is 24 hours.
	env, _ := setupBeforeFixturesNow(t, time.Duration(days)*24*time.Hour, opts...)
	return env
}

// TrailingDays are the n calendar days that end on today's date, oldest first, as a report's
// series names them (YYYY-MM-DD).
func TrailingDays(today time.Time, n int) []string {
	y, m, d := today.Date()
	return lo.Times(n, func(i int) string {
		return time.Date(y, m, d-(n-1)+i, 0, 0, 0, 0, time.UTC).Format(time.DateOnly)
	})
}
