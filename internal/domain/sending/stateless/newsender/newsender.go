// Package newsender decides why an account takes no new sender. The read of a Connection reports the
// answer, and both the creation of a sender and a move of one to the account refuse by it.
package newsender

// Blocker is why an account takes no new sender; empty when it takes one.
type Blocker string

const (
	None                Blocker = ""
	ProviderUnavailable Blocker = "providerUnavailable"
	Paused              Blocker = "paused"
	HasSender           Blocker = "hasSender"
)

// Account is what the answer turns on.
type Account struct {
	// ProviderAvailable is a Provider a sender can be added for on at least one Channel.
	ProviderAvailable bool
	Paused            bool
	// OneSender is a Provider that takes one sender per account.
	OneSender bool
	HasSender bool
}

// Of is why the account takes no new sender.
func Of(a Account) Blocker {
	switch {
	case !a.ProviderAvailable:
		return ProviderUnavailable
	case a.Paused:
		return Paused
	case a.OneSender && a.HasSender:
		return HasSender
	}
	return None
}
