package entry_test

import (
	"strconv"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"pgregory.net/rapid"

	"github.com/getsphericon/sphericon/internal/domain/orchestration/stateless/entry"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/entrypolicy"
	"github.com/getsphericon/sphericon/internal/vocabulary/runstate"
)

var epoch = time.Unix(0, 0).UTC()

func TestEntryWindowsAreHalfOpen(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		duration := rapid.IntRange(1, 3600).Draw(rt, "duration")
		delta := rapid.IntRange(-3601, 3601).Draw(rt, "seconds from start")
		end := epoch.Add(time.Duration(duration) * time.Second)
		prior := []entry.Run{{BeganAt: epoch, EndedAt: &end, Progress: runstate.ProgressStateCompleted, KeyValue: new("A")}}
		v := entry.Version{Policy: entrypolicy.Again, Cooldown: time.Hour}
		got := entry.Attempt{At: epoch.Add(time.Duration(delta) * time.Second)}.SkipReason(v, prior)
		want := lo.Ternary(delta >= 0 && delta < duration, automationstep.SkipActiveEnrollment,
			lo.Ternary(delta > -3600 && delta < 3600, automationstep.SkipCooldown, automationstep.SkipReason("")))
		assert.Equal(rt, want, got)
	})
}

func TestKeyedEntryCeilingIncludesOtherKeys(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		recent := rapid.IntRange(0, 12).Draw(rt, "recent")
		oldActive := rapid.IntRange(0, 12).Draw(rt, "active before the window")
		dayAgo := epoch.Add(-24 * time.Hour)
		runs := make([]entry.Run, 0, recent+oldActive)
		for range recent {
			runs = append(runs, entry.Run{BeganAt: dayAgo.Add(time.Second), EndedAt: &epoch, Progress: runstate.ProgressStateCompleted, KeyValue: new("other")})
		}
		for i := range oldActive {
			runs = append(runs, entry.Run{BeganAt: dayAgo, Progress: runstate.ProgressStateActive, KeyValue: new(strconv.Itoa(i))})
		}
		v := entry.Version{Policy: entrypolicy.Once, Keyed: true}
		got := entry.Attempt{At: epoch, KeyValue: new("new")}.SkipReason(v, runs)
		want := lo.Ternary(max(recent, oldActive) >= 10, automationstep.SkipEnrollmentCeiling, automationstep.SkipReason(""))
		assert.Equal(rt, want, got)
	})
}

func ended(began time.Time, key *string) entry.Run {
	end := began.Add(time.Minute)
	return entry.Run{Progress: runstate.ProgressStateCompleted, BeganAt: began, EndedAt: &end, KeyValue: key}
}

func TestEntryChecks(t *testing.T) {
	later := epoch.Add(48 * time.Hour)
	week := epoch.Add(-7 * 24 * time.Hour)
	once := entry.Version{AutomationID: 1, Policy: entrypolicy.Once}
	again := entry.Version{AutomationID: 1, Policy: entrypolicy.Again, Cooldown: 24 * time.Hour}
	keyedAgain := func() entry.Version { v := again; v.Keyed = true; return v }()
	keyed := func(v entry.Version) entry.Version { v.Keyed = true; return v }

	tests := []struct {
		name    string
		version entry.Version
		attempt entry.Attempt
		prior   []entry.Run
		want    automationstep.SkipReason
	}{
		{"a first entry is admitted", once, entry.Attempt{At: epoch}, nil, ""},
		{"once refuses any earlier Enrollment", once, entry.Attempt{At: later}, []entry.Run{ended(epoch, nil)}, automationstep.SkipOnce},
		{"again admits one past the cooldown", again, entry.Attempt{At: later}, []entry.Run{ended(epoch, nil)}, ""},
		{"again refuses one within the cooldown", again, entry.Attempt{At: epoch.Add(time.Hour)}, []entry.Run{ended(epoch, nil)}, automationstep.SkipCooldown},
		{"again admits one exactly a cooldown after", again, entry.Attempt{At: epoch.Add(24 * time.Hour)}, []entry.Run{ended(epoch, nil)}, ""},
		{"again admits one exactly a cooldown before", again, entry.Attempt{At: epoch.Add(-24 * time.Hour)}, []entry.Run{ended(epoch, nil)}, ""},
		{"an active Enrollment refuses under every policy", again, entry.Attempt{At: later}, []entry.Run{{Progress: runstate.ProgressStateActive, BeganAt: week}}, automationstep.SkipActiveEnrollment},
		{"a keyed version without the key's value", keyed(once), entry.Attempt{At: epoch}, nil, automationstep.SkipNoEnrollmentKey},
		{"a keyed version judges each value apart", keyed(once), entry.Attempt{At: later, KeyValue: new("b")}, []entry.Run{ended(epoch, new("a"))}, ""},
		{"a keyed version's same value is refused under once", keyed(once), entry.Attempt{At: later, KeyValue: new("a")}, []entry.Run{ended(epoch, new("a"))}, automationstep.SkipOnce},
		{"a keyed version's active Enrollment of another value does not refuse", keyedAgain, entry.Attempt{At: later, KeyValue: new("b")}, []entry.Run{{Progress: runstate.ProgressStateActive, BeganAt: week, KeyValue: new("a")}}, ""},
		{"a keyed version's active Enrollment of the same value refuses", keyedAgain, entry.Attempt{At: later, KeyValue: new("a")}, []entry.Run{{Progress: runstate.ProgressStateActive, BeganAt: week, KeyValue: new("a")}}, automationstep.SkipActiveEnrollment},
		{"a keyed version's cooldown counts per value", keyedAgain, entry.Attempt{At: epoch.Add(time.Hour), KeyValue: new("b")}, []entry.Run{ended(epoch, new("a"))}, ""},
		{"a keyed version's cooldown of the same value refuses", keyedAgain, entry.Attempt{At: epoch.Add(time.Hour), KeyValue: new("a")}, []entry.Run{ended(epoch, new("a"))}, automationstep.SkipCooldown},
		{"a cycle", once, entry.Attempt{At: epoch, Chain: []int64{2, 1}}, nil, automationstep.SkipCycle},
		{"a date Trigger skips on no Entry policy", entry.Version{AutomationID: 1, Policy: entrypolicy.Once, DateTrigger: true}, entry.Attempt{At: later, Chain: []int64{1}}, []entry.Run{ended(epoch, nil)}, ""},
		{"a date Trigger skips on an active Enrollment", entry.Version{AutomationID: 1, DateTrigger: true}, entry.Attempt{At: later}, []entry.Run{{Progress: runstate.ProgressStateActive, BeganAt: epoch}}, automationstep.SkipActiveEnrollment},
		{"the first check to refuse gives the reason", keyed(once), entry.Attempt{At: epoch, Chain: []int64{1}}, []entry.Run{{Progress: runstate.ProgressStateActive, BeganAt: epoch}}, automationstep.SkipNoEnrollmentKey},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.attempt.SkipReason(tt.version, tt.prior))
		})
	}
}

// Every Entry policy and every prior run's state: a Contact with no earlier Enrollment is always
// admitted, and one with an active Enrollment never is.
func TestEntryOverEveryPolicyAndPriorRun(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		v := entry.Version{
			AutomationID: 1,
			Policy:       rapid.SampledFrom([]entrypolicy.Policy{entrypolicy.Once, entrypolicy.Again}).Draw(rt, "policy"),
			Cooldown:     time.Hour,
		}
		a := entry.Attempt{At: epoch}
		assert.Empty(rt, a.SkipReason(v, nil))
		prior := entry.Run{Progress: runstate.ProgressStateActive, BeganAt: epoch.Add(time.Duration(rapid.IntRange(-1e6, 1e6).Draw(rt, "began")) * time.Second)}
		assert.Equal(rt, automationstep.SkipActiveEnrollment, a.SkipReason(v, []entry.Run{prior}))
	})
}
