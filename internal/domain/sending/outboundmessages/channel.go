package outboundmessages

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/contenthosts"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
)

// Content is a Message content value (GLOSSARY, ADR 0078): what one message on one Channel says,
// its shape the Channel's own. Its Channel is the Channel the send goes out on, so a Request
// cannot name one Channel and carry another's content.
type Content interface {
	Channel() channels.Channel
	// Check refuses the parts of the content that cannot go out whatever is done to the rest, each
	// a *PartError (Parts), joined; linkLength is the length of the Workspace's short tracked
	// links, what an SMS text's links count as. A draft passes it with nothing to send yet.
	Check(linkLength int) error
	// CheckWritten refuses content armed to go out (a Broadcast's Schedule, an Automation's
	// Publish) that, as written, has nothing to send (ErrNothingToSend) or breaks its Channel's
	// written-length rule.
	CheckWritten() error
	// CheckRendered refuses content whose text, rendered with vars and no Contact, is over its
	// Channel's length limit: every message of it would fail. linkLength is Check's, and the
	// unsubscribe link is the one vars bind.
	CheckRendered(vars map[string]any, linkLength int) error
	// Hosts is the content as the host extraction of its Channel reads it (contenthosts.Of, ADR
	// 0132), its merge tags unrendered.
	Hosts() contenthosts.Message
}

// A channel is one Channel's part of the Outbound send (ADR 0079): its renderer and its provider
// adapter, the only parts of the send that differ per Channel. Every step of the pipeline is
// Send's; adding a Channel adds its entry to Module.channels and touches none of them.
type channel interface {
	// adapter builds the Channel's provider adapter for the Integration a Send route resolved.
	// integ is the Integration row, never nil. messaging.ErrNoProvider when none can be built.
	adapter(ctx context.Context, s *scoped.Scoped, routes *Routing, integ *ent.Integration) (Adapter, error)
	// targets resolves where the message goes, read only and before the claim: one target per
	// Destination the Channel reaches the Request's recipient at. dest is the Request's own normalized
	// Destination (on email the address, empty for a Contact with none); a Channel of Bindings ignores
	// it and reads the recipient's Bindings on the route's Integration. None is a Skipped
	// no_destination.
	targets(ctx context.Context, s *scoped.Scoped, req Request, route Route, dest string) ([]target, error)
	// tracks is whether req's surface asks for its message to be tracked (ADR 0120): the request's
	// Track, and on a Channel whose content can keep its links as written, that it does not. The
	// send tracks the message only when the Destination consents too (send.decideTracking).
	tracks(req Request) bool
	// render renders req's content for one recipient, whose Outbound message is messageID and
	// Destination dest, into the message the Channel's adapter sends: tracked (the pixel and the
	// rewritten links, the Short tracked links) when tracked is true, its links as written otherwise.
	// A contentError is the message's own and ends the send as Failed; any other error is retried.
	render(ctx context.Context, s *scoped.Scoped, in rendering, tracked bool) (any, error)
	// unreachable drops a target the provider said no longer reaches anyone (an unreachableError
	// its adapter's classify made of a refusal): a Channel of Bindings removes the Binding and records that it is gone, SMS
	// suppresses the number. skip is the Skipped reason Send-eligibility now gives the target
	// (no_destination, suppressed). It runs in a transaction of its own, outside the send's claim.
	unreachable(ctx context.Context, s *scoped.Scoped, call *send, to target, messageID int64) (skip skipreason.Reason, err error)
	// optedOut records the Channel-wide opt-out of a target whose provider refused the message
	// because the person stopped at the provider (an optedOutError of classify: a blocked bot, a number
	// that texted STOP to the sender), attributed to msg, the message that found out (ADR 0077). It
	// runs in a transaction of its own, outside the send's claim.
	optedOut(ctx context.Context, s *scoped.Scoped, integrationID int64, stop stopObservation) error
}

// rendering identifies the message whose content is rendered for a Destination.
// Test and Preview sends render with an inert request and no message ID.
type rendering struct {
	req       Request
	messageID int64
	dest      string
	ws        *ent.Workspace
	// delivers says the message leaves sphericon. Unset, its links are minted as a Captured message's,
	// whose consent counts for no send that delivers outside: a path that forgets to say grants less.
	delivers bool
}

// stopObservation is the provider's response that a target opted out.
type stopObservation struct {
	msg *ent.OutboundMessage
	to  target
	at  time.Time
}

// target is one place a message goes: dest is its Destination, the key of Send-eligibility and what
// the message records, and chat the provider's own address for it when that differs (a Telegram
// chat id), "" when the Destination is the address.
type target struct {
	dest string
	chat string
}

// Adapter is a Channel's provider adapter, built for the Integration of one Send route. Only the
// Channels of this package implement it.
type Adapter interface {
	// DeliversOutside is the sender's own word that its messages leave sphericon (ADR 0058): a send
	// through one that keeps them is recorded as captured.
	DeliversOutside() bool
	// prepare runs the Channel's own checks of a send of content through the adapter, before
	// anything is claimed: hold says why it cannot go now, else as is who it goes out as.
	prepare(ctx context.Context, s *scoped.Scoped, content Content) (as sendAs, hold holdreason.Reason, err error)
	// send hands one message its Channel's renderer made to the provider, for one target. Its error
	// is the provider's as it came: the Outbound send reads it through classify, a Test send, which
	// holds, defers and drops nothing, reads it as it is. An origin of a Test send
	// (messagesurface.Test) has no Outbound message for a provider's report to land on.
	send(ctx context.Context, as sendAs, msg any, to target, origin messaging.Origin) (messaging.Receipt, error)
	// classify takes the course a refusal of the provider calls for, by whom it concerns (ADR
	// 0079): an error wrapping a holdError holds the send, a deferError defers it, an
	// unreachableError, an optedOutError and a chatRefusedError are one target's, and a
	// contentError is the message's own. Any other error, and nil, is left as it came.
	classify(err error) error
}

// sendAs is who a message goes out as, as its adapter's prepare found it: on email the From
// address, its display name and the Sending domain stamped on the Outbound message. A Channel
// with no sender identity of its own leaves it empty.
type sendAs struct {
	key           *messaging.DKIMKey
	address       emailaddress.Address
	name          string
	sendingDomain string
	// replyTo is the Reply-To the mail carries when the message names none: where the precedence
	// of ADR 0257 is decided (emailAdapter.prepare).
	replyTo emailaddress.Address
}

// sentFact is what a Channel's Events of a sent message say.
type sentFact struct {
	observedAt  time.Time
	workspaceID int64
	req         Request
	messageID   int64
	contactID   int64
	dest        string
	as          sendAs
	receipt     messaging.Receipt
	captured    bool
}

// holdError is a provider adapter's word that the send cannot go now for a reason that clears by
// itself (a Hold): nothing left, the claim is dropped and the same Request runs again later.
type holdError struct {
	reason holdreason.Reason
	// sender says the provider refused this sender alone, not its account (ADR 0403).
	sender bool
}

func (e holdError) Error() string { return "outbound: held: " + string(e.reason) }

// heldBy is the Hold reason err carries, "" when it carries none.
func heldBy(err error) holdreason.Reason {
	if h, ok := errors.AsType[holdError](err); ok {
		return h.reason
	}
	return ""
}

// refusedSenderOnly reports that err holds the send for a refusal of its sender alone.
func refusedSenderOnly(err error) bool {
	h, ok := errors.AsType[holdError](err)
	return ok && h.sender
}

// deferError is a provider adapter's word that the provider asked for slower calls and said for
// how long (Telegram's 429 with retry_after): nothing left, the send is deferred by at least wait.
type deferError struct {
	wait time.Duration
	err  error
}

func (e deferError) Error() string { return "outbound: deferred: " + e.err.Error() }
func (e deferError) Unwrap() error { return e.err }

// unreachableError is a provider adapter's word that the target reaches no one any more (Telegram's
// "user is deactivated", "chat not found", a number that is no mobile one): the Channel drops it (the
// Binding goes, the number is suppressed), and the message goes to the others.
type unreachableError struct{ err error }

func (e unreachableError) Error() string { return "outbound: unreachable: " + e.err.Error() }
func (e unreachableError) Unwrap() error { return e.err }

// optedOutError is a provider adapter's word that the person at the target stopped the Workspace's
// messages at the provider (Telegram's "bot was blocked by the user", an SMS refused because the
// number texted STOP): the Channel's opt-out is recorded (channel.optedOut), and the message goes on
// to the others.
type optedOutError struct{ err error }

func (e optedOutError) Error() string { return "outbound: opted out: " + e.err.Error() }
func (e optedOutError) Unwrap() error { return e.err }

// chatRefusedError is a provider adapter's word that one target refuses the message for good and
// that the refusal is that target's alone (Telegram's 403 "bot can't initiate conversation", an
// invalid number on SMS): the message goes on to the other targets. It fails, with the description,
// only when none took it. A description that starts with ReasonMessageRefused fails the message
// alone: its source goes on (Result.MessageOnly).
type chatRefusedError struct{ description string }

func (e chatRefusedError) Error() string { return e.description }

// contentError marks a render failure that comes from the message itself (a template that does
// not render, a link that cannot be rewritten): it is the same on every attempt, so the send ends
// as Failed. Any other render error is a failure of what the render reads (the tracking host
// lookup), which a retry may get past.
type contentError struct{ err error }

func (e contentError) Error() string { return e.err.Error() }
func (e contentError) Unwrap() error { return e.err }

// providerError is a provider's refusal of a message's first target that nothing else names (a
// relay that answered 4xx, or dropped the connection; a reply no adapter classifies): nothing left,
// so the claim is released and the caller may send again (ADR 0023).
type providerError struct{ err error }

// Error does not name the Destination: a message given up keeps the text as its failure, and a job as
// its error, past the Erasure of the Contact (ADR 0021).
func (e providerError) Error() string { return fmt.Sprintf("outbound: send: %v", e.err) }
func (e providerError) Unwrap() error { return e.err }

func isContentError(err error) bool {
	_, ok := errors.AsType[contentError](err)
	return ok
}
