package standingchange_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/standingchange"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
)

func TestBetweenSaysWhatBecameOfTheSending(t *testing.T) {
	sends := standingchange.Standing{}
	reviewed := standingchange.Standing{Probation: true}
	stopped := standingchange.Standing{Holds: []holdreason.Reason{holdreason.ProviderStopped}}
	refused := standingchange.Standing{Holds: []holdreason.Reason{holdreason.ProviderRefused}}
	told := standingchange.Standing{Holds: stopped.Holds, Told: true}
	both := standingchange.Standing{Holds: []holdreason.Reason{holdreason.ProviderRefused, holdreason.ProviderStopped}}
	for name, tc := range map[string]struct {
		before, after standingchange.Standing
		want          standingchange.Change
	}{
		"nothing changed":                     {sends, sends, standingchange.Change{}},
		"a stop":                              {sends, stopped, standingchange.Change{Stopped: []holdreason.Reason{holdreason.ProviderStopped}}},
		"the same reason again":               {stopped, stopped, standingchange.Change{}},
		"a reason added":                      {stopped, both, standingchange.Change{Stopped: []holdreason.Reason{holdreason.ProviderRefused}}},
		"one reason ends, another stands":     {both, refused, standingchange.Change{}},
		"one reason takes another's place":    {refused, stopped, standingchange.Change{Stopped: []holdreason.Reason{holdreason.ProviderStopped}}},
		"the last reason of a told stop ends": {told, sends, standingchange.Change{Resumed: true}},
		"the end of an untold stop":           {stopped, sends, standingchange.Change{}},
		"a told stop turns into probation":    {told, reviewed, standingchange.Change{Resumed: true}},
		"an untold stop turns into probation": {stopped, reviewed, standingchange.Change{ProbationStarted: true}},
		"probation begins":                    {sends, reviewed, standingchange.Change{ProbationStarted: true}},
		"probation goes on":                   {reviewed, reviewed, standingchange.Change{}},
		"probation ends":                      {reviewed, sends, standingchange.Change{}},
		"probation of a held account":         {refused, standingchange.Standing{Holds: refused.Holds, Probation: true}, standingchange.Change{}},
	} {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tc.want, standingchange.Between(tc.before, tc.after))
		})
	}
}
