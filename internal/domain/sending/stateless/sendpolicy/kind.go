package sendpolicy

import "github.com/getsphericon/sphericon/internal/vocabulary/messagekind"

// Kind is what a message of its kind may be made to do by the limits on the way out: count and wait
// under the limits of one recipient (ADR 0178), and be deferred by the limits of the sender (ADR
// 0023). A Test send is no Outbound message (it never reaches Send) and has none.
type Kind struct {
	// Counts: the message takes a place under the Frequency cap of each Destination it is claimed for.
	Counts bool
	// Waits: the Frequency cap and the Sending window hold the message back.
	Waits bool
	// Defers: a spent Provider limit or Send cap, or a provider's "too fast", is a Deferral of the
	// message. One that does not defer spends both buckets without waiting, and a provider's "too
	// fast" is a retryable error for its caller.
	Defers bool
}

// KindOf is the policy of a message of kind. Its switch has no default, so a new kind of Outbound
// message fails the exhaustive linter until it says all three.
func KindOf(kind messagekind.Kind) Kind {
	switch kind {
	case messagekind.Broadcast, messagekind.Automation:
		// Marketing, so it counts and waits under the limits of its recipient (ADR 0178), and the
		// Provider limit, the Send cap and the provider defer it (ADR 0023).
		return Kind{Counts: true, Waits: true, Defers: true}
	case messagekind.Confirmation, messagekind.Preference:
		// A message about the person's own address (ADR 0013) neither counts nor waits under the
		// limits of its recipient (ADR 0178). It is no Transactional message, so the Provider
		// limit, the Send cap and the provider defer it as they defer marketing (ADR 0023).
		return Kind{Defers: true}
	case messagekind.Transactional:
		// A message about the person's own business (email-only, ADR 0077) neither counts nor
		// waits under the limits of its recipient (ADR 0178), and is never deferred (ADR 0023: it
		// stays synchronous). It still spends the Provider limit and the Send cap, which may go
		// negative, so later marketing sends wait longer; a provider's "too fast" is a retryable
		// error for the caller.
		return Kind{}
	}
	return Kind{}
}
