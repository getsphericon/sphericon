package instancestates_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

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
