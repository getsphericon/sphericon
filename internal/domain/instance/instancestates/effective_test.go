package instancestates_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"pgregory.net/rapid"

	"github.com/getsphericon/sphericon/internal/domain/instance/instancestates"
)

func TestTheTelemetrySettingFollowsTheEnvironment(t *testing.T) {
	yes, no := true, false
	byEnvironment := instancestates.Setting{Locked: true, LockedBy: instancestates.LockEnvironment}
	byDoNotTrack := instancestates.Setting{Locked: true, LockedBy: instancestates.LockDoNotTrack}
	tests := map[string]struct {
		telemetry  *bool
		doNotTrack bool
		stored     bool
		want       instancestates.Setting
	}{
		"unset follows a stored on":                {stored: true, want: instancestates.Setting{Enabled: true}},
		"unset follows a stored off":               {want: instancestates.Setting{}},
		"true is on and locked over a stored off":  {telemetry: &yes, want: instancestates.Setting{Enabled: true, Locked: true, LockedBy: instancestates.LockEnvironment}},
		"false is off and locked over a stored on": {telemetry: &no, stored: true, want: byEnvironment},
		"do not track is off and locked":           {doNotTrack: true, stored: true, want: byDoNotTrack},
		"do not track never switches on":           {telemetry: &yes, doNotTrack: true, stored: true, want: byDoNotTrack},
		"false wins over do not track":             {telemetry: &no, doNotTrack: true, stored: true, want: byEnvironment},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			env := instancestates.Environment{Telemetry: tc.telemetry, DoNotTrack: tc.doNotTrack}

			setting := instancestates.Effective(env, tc.stored)

			assert.Equal(t, tc.want, setting)
		})
	}
}

// lockOf is who decides the report (ADR 0032): an environment that says off, then
// SPHERICON_DO_NOT_TRACK, then an environment that says on, else nobody.
func lockOf(telemetry *bool, doNotTrack bool) instancestates.Lock {
	switch {
	case telemetry != nil && !*telemetry:
		return instancestates.LockEnvironment
	case doNotTrack:
		return instancestates.LockDoNotTrack
	case telemetry != nil:
		return instancestates.LockEnvironment
	}
	return ""
}

func TestTheTelemetrySettingIsTheStoredOneUnlessLocked(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		telemetry := rapid.SampledFrom([]*bool{nil, new(true), new(false)}).Draw(rt, "telemetry")
		doNotTrack := rapid.Bool().Draw(rt, "do not track")
		stored := rapid.Bool().Draw(rt, "stored")
		env := instancestates.Environment{Telemetry: telemetry, DoNotTrack: doNotTrack}

		setting := instancestates.Effective(env, stored)

		locked := telemetry != nil || doNotTrack
		assert.Equal(rt, locked, setting.Locked)
		assert.Equal(rt, lockOf(telemetry, doNotTrack), setting.LockedBy)
		forcedOn := !doNotTrack && telemetry != nil && *telemetry
		assert.Equal(rt, forcedOn || (!locked && stored), setting.Enabled)
	})
}
