// Package hookownership classifies a provider callback relative to an Integration.
package hookownership

// HookOwnership is the current provider-side state relative to the Integration's URL.
type HookOwnership string

const (
	HookFree        HookOwnership = "free"
	HookOwned       HookOwnership = "owned"
	HookHeld        HookOwnership = "held"
	HookUnknown     HookOwnership = "unknown"
	HookManual      HookOwnership = "manual"
	HookUnavailable HookOwnership = "unavailable"
)

type HookChange string

const (
	HookRegister HookChange = "register"
	HookRelease  HookChange = "release"
)

// Inspect classifies a successful provider read against the Integration's URL.
func Inspect(current, expected string, heldElsewhere bool) HookOwnership {
	switch {
	case heldElsewhere:
		return HookHeld
	case current == expected:
		return HookOwned
	case current == "":
		return HookFree
	default:
		return HookHeld
	}
}

// MayChange applies ownership and enabled-state requirements to a callback change.
func MayChange(action HookChange, ownership HookOwnership, enabled bool) bool {
	switch action {
	case HookRegister:
		return ownership == HookFree && enabled
	case HookRelease:
		return ownership == HookOwned
	}
	return false
}
