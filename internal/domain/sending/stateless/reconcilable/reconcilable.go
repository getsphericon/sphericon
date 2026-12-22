// Package reconcilable decides whether a reconciliation reads a Connection (ADR 0350): an account
// that is not paused and still holds its authorization, and whose subscription, of a stream kept
// live by one, is active. A reconciliation that finds it does not hold reads nothing.
package reconcilable

// Account is what the decision reads of a Connection and of the stream's subscription.
type Account struct {
	// External and Provider are the account's identity, at least one of which it has: the address it
	// was authorized at, or the id the Provider names it by.
	External, Provider string
	// Authorized is whether the Connection still holds its authorization.
	Authorized bool
	Paused     bool
	// Subscribed is true of a stream no subscription keeps live.
	Subscribed bool
}

// Reads is whether a reconciliation reads the account.
func (a Account) Reads() bool {
	return (a.External != "" || a.Provider != "") && a.Authorized && !a.Paused && a.Subscribed
}
