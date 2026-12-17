package automations_test

import (
	"strconv"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"pgregory.net/rapid"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/ent/automationskippedentry"
	"github.com/getsphericon/sphericon/ent/automationversion"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
)

func TestEntryWindowsAreHalfOpen(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		start := time.Unix(0, 0).UTC()
		duration := rapid.IntRange(1, 3600).Draw(rt, "duration")
		delta := rapid.IntRange(-3601, 3601).Draw(rt, "seconds from start")
		end := start.Add(time.Duration(duration) * time.Second)
		prior := []*ent.AutomationRun{{BeganAt: start, EndedAt: &end, ProgressState: automationrun.ProgressStateCompleted, KeyValue: new("A")}}
		v := &ent.AutomationVersion{EntryPolicy: automationversion.EntryPolicyAgain, CooldownSeconds: 3600}
		attempt := automations.EntryAttempt{At: start.Add(time.Duration(delta) * time.Second)}
		got := attempt.SkipReason(v, prior)
		want := lo.Ternary(delta >= 0 && delta < duration, automationskippedentry.ReasonActiveEnrollment,
			lo.Ternary(delta > -3600 && delta < 3600, automationskippedentry.ReasonCooldown, automationskippedentry.Reason("")))
		assert.Equal(rt, want, got)
	})
}

func TestKeyedEntryCeilingIncludesOtherKeys(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		recent := rapid.IntRange(0, 12).Draw(rt, "recent")
		oldActive := rapid.IntRange(0, 12).Draw(rt, "active before the window")
		now := time.Unix(0, 0).UTC()
		dayAgo := now.Add(-24 * time.Hour)
		runs := make([]*ent.AutomationRun, 0, recent+oldActive)
		for range recent {
			runs = append(runs, &ent.AutomationRun{BeganAt: dayAgo.Add(time.Second), EndedAt: &now, ProgressState: automationrun.ProgressStateCompleted, KeyValue: new("other")})
		}
		for i := range oldActive {
			runs = append(runs, &ent.AutomationRun{BeganAt: dayAgo, ProgressState: automationrun.ProgressStateActive, KeyValue: new(strconv.Itoa(i))})
		}
		v := &ent.AutomationVersion{EntryPolicy: automationversion.EntryPolicyOnce, EnrollmentKey: new("order_id")}
		attempt := automations.EntryAttempt{At: now, KeyValue: new("new")}
		got := attempt.SkipReason(v, runs)
		want := lo.Ternary(max(recent, oldActive) >= 10, automationskippedentry.ReasonEnrollmentCeiling, automationskippedentry.Reason(""))
		assert.Equal(rt, want, got)
	})
}
