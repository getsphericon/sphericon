package seriesdef

import "github.com/getsphericon/sphericon/internal/vocabulary/closedset"

// SkipReason is why an occurrence of a series sent nothing (ADR 0135). It is a closed enum (rule 19 of
// REVIEW.md): a new reason is added by adding its constant, then following the lint errors.
type SkipReason string

const (
	// SkipNoNewItems: the feed held nothing the series had not seen.
	SkipNoNewItems SkipReason = "no_new_items"
	// SkipFeedUnreadable: the feed did not answer, or answered with no feed.
	SkipFeedUnreadable SkipReason = "feed_unreadable"
	// SkipPreviousSending: the issue before it was still sending.
	SkipPreviousSending SkipReason = "previous_sending"
	// SkipHeld: a Hold stopped the Workspace or the series' Send route.
	SkipHeld SkipReason = "held"
	// SkipLate: the app came to it more than an hour late.
	SkipLate SkipReason = "late"
	// SkipTooLong: the message with its items was over its Channel's length limit.
	SkipTooLong SkipReason = "too_long"
	// SkipNotSendable: what the series sends with was no longer fit to send: its Segment, Topic or
	// Integration gone, its message empty, a WhatsApp template withdrawn.
	SkipNotSendable SkipReason = "not_sendable"
)

var skipOrder = closedset.Order[SkipReason]{
	SkipNoNewItems: 0, SkipFeedUnreadable: 1, SkipPreviousSending: 2, SkipHeld: 3, SkipLate: 4, SkipTooLong: 5, SkipNotSendable: 6,
}

// Values is every reason, as an ent enum column takes them.
func (SkipReason) Values() []string { return skipOrder.Values() }
