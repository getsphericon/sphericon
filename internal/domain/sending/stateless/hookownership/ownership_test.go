package hookownership_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/hookownership"
)

func TestInspectClassifiesTheProvidersCallbackAgainstTheIntegrations(t *testing.T) {
	const ours, theirs = "https://app.example.com/hooks/1", "https://other.example.com/hooks/1"
	tests := []struct {
		name          string
		current       string
		heldElsewhere bool
		want          hookownership.HookOwnership
	}{
		{"no callback is set", "", false, hookownership.HookFree},
		{"the Integration's own", ours, false, hookownership.HookOwned},
		{"another application's", theirs, false, hookownership.HookHeld},
		{"held in a place its URL does not show", "", true, hookownership.HookHeld},
		{"held elsewhere beside the Integration's own", ours, true, hookownership.HookHeld},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, hookownership.Inspect(tt.current, ours, tt.heldElsewhere))
		})
	}
}

// A callback is registered only where none stands and for an enabled Integration, and released only
// when it is the Integration's own, so a change never takes another application's callback.
func TestMayChangeLeavesACallbackThatIsNotTheIntegrationsAlone(t *testing.T) {
	type may struct{ registerEnabled, registerDisabled, releaseEnabled, releaseDisabled bool }
	tests := map[hookownership.HookOwnership]may{
		hookownership.HookFree:        {registerEnabled: true},
		hookownership.HookOwned:       {releaseEnabled: true, releaseDisabled: true},
		hookownership.HookHeld:        {},
		hookownership.HookUnknown:     {},
		hookownership.HookManual:      {},
		hookownership.HookUnavailable: {},
	}
	for ownership, want := range tests {
		t.Run(string(ownership), func(t *testing.T) {
			got := may{
				registerEnabled:  hookownership.MayChange(hookownership.HookRegister, ownership, true),
				registerDisabled: hookownership.MayChange(hookownership.HookRegister, ownership, false),
				releaseEnabled:   hookownership.MayChange(hookownership.HookRelease, ownership, true),
				releaseDisabled:  hookownership.MayChange(hookownership.HookRelease, ownership, false),
			}
			assert.Equal(t, want, got)
		})
	}
}

func TestMayChangeRefusesAChangeItDoesNotKnow(t *testing.T) {
	assert.False(t, hookownership.MayChange("replace", hookownership.HookFree, true))
	assert.False(t, hookownership.MayChange("replace", hookownership.HookOwned, true))
}

func TestAllowsNumberLeavesAnotherSystemsAppAddressItsNumbers(t *testing.T) {
	for name, tc := range map[string]struct {
		number, app hookownership.HookOwnership
		want        bool
	}{
		"the number's own":                   {hookownership.HookOwned, hookownership.HookHeld, true},
		"a free number behind a free app":    {hookownership.HookFree, hookownership.HookFree, true},
		"a free number behind our app":       {hookownership.HookFree, hookownership.HookOwned, true},
		"a free number behind another's app": {hookownership.HookFree, hookownership.HookHeld, false},
		"a free number, the app unread":      {hookownership.HookFree, hookownership.HookUnknown, false},
		"another's number":                   {hookownership.HookHeld, hookownership.HookFree, false},
	} {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tc.want, hookownership.AllowsNumber(tc.number, tc.app))
		})
	}
}
