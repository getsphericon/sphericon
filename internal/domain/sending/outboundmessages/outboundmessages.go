// Package outboundmessages owns the Outbound messages and is the one place a message leaves sphericon on a Workspace's behalf, on any
// Channel (ADR 0015, ADR 0079). Every surface — Broadcast, Automation step, Transactional — hands
// it a Request and gets back a typed Outcome; none re-implements any part of what lies between
// "this message is wanted" and "the provider accepted it". The pipeline is one, in Send:
//
//   - replay: an already-recorded send returns its recorded Outcome (idempotency);
//   - holds: Workspace freeze, then the Send route of the Request's Channel and the Channel's own
//     check (email: an unverified Sending domain) — reversible, per-source, never consumed as a
//     per-recipient failure;
//   - the targets: where the message goes on its Channel, read only;
//   - Send-eligibility of each target, fail-closed: a target it forbids is dropped, and when none is
//     left the send is Skipped (final for that destination), recorded as a decided message under
//     the Request's idempotency key with no claim taken first;
//   - the Sending window of a marketing text (sendingwindow, ADR 0134): outside it the send is a
//     Deferral until it opens in every zone the recipient may be in, recording nothing, and when no
//     moment of the week is open in all of them it is Skipped with no_local_time, recorded as a
//     decided message;
//   - claim: the Outbound message row is taken before the provider is called, under
//     the Request's idempotency key, with a lease against racing retries; a new claim of a
//     marketing message is checked against the Frequency cap of each target and written with its
//     count, under the lock of each Destination a cap holds (frequencycap, ADR 0178): a target over
//     its cap is dropped, and when none is left the send is Skipped, recorded as a decided message;
//   - render, the Provider limit and the Send cap, the provider call;
//   - the record of the result and the Channel's sent Event, in one transaction.
//
// The Transactional send itself is the module's too (SendTransactional, transactional.go, ADR
// 0112): it reads the Template the request references and resolves its Contact, then sends
// through Send.
//
// Only a Channel's renderer and provider adapter differ (channel.go). Email's (email.go) holds
// the Sending-domain gate, the unsubscribe footer and RFC 8058 headers, the open pixel and DKIM
// signing (inside the EmailSender); a Test send and the System sender are email's (testsend.go).
package outboundmessages

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"strings"
	"time"

	"github.com/getsphericon/sphericon/internal/kernel/i18n"

	"github.com/getsphericon/sphericon/internal/vocabulary/deferralcause"
	"github.com/getsphericon/sphericon/internal/vocabulary/deliverystate"
	"github.com/getsphericon/sphericon/internal/vocabulary/messagekind"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"

	"github.com/samber/lo"
	"golang.org/x/text/language"
	"golang.org/x/text/language/display"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/domain/sending/frequencycap"
	"github.com/getsphericon/sphericon/internal/domain/sending/holds"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/providerlimit"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingwindow"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/fieldtags"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/sendpolicy"
	"github.com/getsphericon/sphericon/internal/domain/sending/templateholds"
	"github.com/getsphericon/sphericon/internal/domain/sending/templateuse"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
	"github.com/getsphericon/sphericon/internal/infra/ratelimit"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/kernel/messagefailure"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

// Outcome is what an Outbound send did. Sent, Unconfirmed, Skipped and Failed are final for the
// destination; Held and Deferral are reversible Outcomes — nothing was consumed, the
// caller should try the same Request again later (a Held after its own delay, a Deferral
// when Result.Retry says).
type Outcome string

const (
	// Sent: the provider accepted the message (not "delivered" — see GLOSSARY).
	Sent Outcome = "sent"
	// Skipped: the send is final for this destination (Send-eligibility forbids it, it has none).
	// Result.SkippedReason says why.
	Skipped Outcome = "skipped"
	// Failed: this one message can never be sent (e.g. its template failed to render).
	// Result.Failure says what it failed with.
	Failed Outcome = "failed"
	// Unconfirmed: the message was handed to the provider and the provider's answer never came (a
	// timeout, a broken connection, a worker lost mid-call, ADR 0245). Final and never resent: it may
	// or may not have gone out. It counts against every send limit as Sent does.
	Unconfirmed Outcome = "unconfirmed"
	// Held: the source cannot send right now. Result.Hold says why.
	Held Outcome = "held"
	// Deferral: the send waits. Per source, a send limit is spent — the Integration's Provider
	// limit (ADR 0023), the Workspace's Send cap (ADR 0067) or the provider's own: nothing is
	// wrong with the source, it is busy, and Result.Wait says when capacity returns. Per
	// recipient, the recipient may not get it yet — an Automation's send over its Destination's
	// Frequency cap (ADR 0137, ADR 0178): Result.Until is the moment it may. Either way no hold
	// reason, no claim, no attempt consumed, and Result.Cause says what it waits for.
	Deferral Outcome = "deferral"
	// Refused: a Test send the System sender will not make (ADR 0041). Result.Refusal is a Refuse*
	// constant; unlike a Held it does not clear by waiting.
	Refused Outcome = "refused"
	// Withdrawn: the source stopped taking new messages before this one was claimed or decided
	// (Request.Stopped, a cancelled Broadcast, ADR 0150). Nothing was sent or recorded, and it is
	// final: the same Request is withdrawn again.
	Withdrawn Outcome = "withdrawn"
)

// Backoffs for a provider reply that says it is busy and names no wait of its own (ADR 0023). The core
// does not auto-tune the Provider limit; it only waits. A daily quota refills gradually, so its wait is
// long.
const (
	DeferralBackoff = 30 * time.Second
	QuotaBackoff    = time.Hour
)

// deferralBackoff is the wait an error asks for that says the provider is too busy, its quota is spent
// or it does not answer, zero when err says none of them.
func deferralBackoff(err error) time.Duration {
	if d, ok := errors.AsType[deferError](err); ok {
		return d.wait
	}
	if asked, ok := errors.AsType[*messaging.WaitError](err); ok {
		return asked.Wait
	}
	switch {
	case errors.Is(err, messaging.ErrExecutorBusy):
		// A local slot frees as soon as another call completes, and the send already waited for
		// one in its worker. Queue a short jittered retry, with no provider throttle penalty.
		return sendpolicy.NoPlaceFloor
	case errors.Is(err, messaging.ErrQuotaExceeded):
		return QuotaBackoff
	case errors.Is(err, messaging.ErrBusy), errors.Is(err, messaging.ErrNotAnswering):
		return DeferralBackoff
	default:
		return 0
	}
}

// ReasonMessageRefused starts the failure of a message the provider refused for its own
// Destination, or with an answer that concerns no one else (an invalid number, a code that tells
// nothing): "message_refused: <the provider's words> (error <code>)". The message fails alone: the
// source's other messages, and an Automation's next steps, go on (Result.MessageOnly).
const ReasonMessageRefused = "message_refused"

// Reasons a Test send from the System sender is Refused (ADR 0041).
const (
	// RefuseOtherRecipient: the Workspace has no verified Sending domain, so a Test send
	// may only go to the address of the User who asks.
	RefuseOtherRecipient = "other_recipient"
	// RefuseNoSystemSender: the Instance has no outbound mail, so there is no System sender
	// (or one that names no From to send from).
	RefuseNoSystemSender = "no_system_sender"
)

// HoldDetail words a Hold reason for a human (an API problem detail). The single place the wording
// lives, so every surface that reports a Held outcome agrees.
func HoldDetail(reason holdreason.Reason) i18n.Text {
	switch reason {
	case holdreason.WorkspaceSuspended, holdreason.WorkspacePendingDeletion, holdreason.StaffHold:
		return holds.Message(reason)
	case holdreason.NoIntegration:
		return i18n.Msg(i18n.ReasonsHoldNoIntegration, nil)
	case holdreason.NoConnection:
		return i18n.Msg(i18n.ReasonsHoldNoConnection, nil)
	case holdreason.UnverifiedDomain:
		return i18n.Msg(i18n.ReasonsHoldUnverifiedDomain, nil)
	case holdreason.SettingsUnusable:
		return i18n.Msg(i18n.ReasonsHoldSettingsUnusable, nil)
	case holdreason.ProviderStopped:
		return i18n.Msg(i18n.ReasonsHoldProviderStopped, nil)
	case holdreason.ProviderRefused:
		return i18n.Msg(i18n.ReasonsHoldProviderRefused, nil)
	case holdreason.TemplateUnavailable:
		return i18n.Msg(i18n.ReasonsHoldTemplateUnavailable, nil)
	case holdreason.ContentRefused:
		return i18n.Msg(i18n.ReasonsHoldContentRefused, nil)
	case holdreason.HighBounces:
		return i18n.Msg(i18n.ReasonsHoldHighBounces, nil)
	}
	return i18n.Msg(i18n.ReasonsHoldUnknown, map[string]any{"Reason": string(reason)})
}

// RefuseDetail words the reason a Test send was Refused for a human, as HoldDetail does a Hold's.
func RefuseDetail(reason string) i18n.Text {
	switch reason {
	case RefuseOtherRecipient:
		return i18n.Msg(i18n.ReasonsTestOwnAddress, nil)
	case RefuseNoSystemSender:
		return i18n.Msg(i18n.ReasonsTestNoSystemSender, nil)
	default:
		return i18n.Msg(i18n.ReasonsTestRefused, map[string]any{"Reason": reason})
	}
}

// ErrInProgress means another attempt holds a live claim on this idempotency key.
// It is retryable; a stale claim (older than the lease) is taken over instead.
var ErrInProgress = errors.New("outbound: a send with this key is already in progress")

// ErrNoTracker means a marketing send (a Request with a Source) was attempted
// without the Tracker that builds its unsubscribe link. A marketing message must
// never leave without one (ADR 0012), so this is a configuration error, never a
// silent downgrade.
var ErrNoTracker = errors.New("outbound: marketing send requires an unsubscribe tracker")

// Result is the outcome of a Send.
type Result struct {
	Outcome Outcome
	// Wait is, for a per-source Deferral (a Provider limit, the Send cap, the provider), how long
	// until capacity returns.
	Wait time.Duration
	// Until is, for a per-recipient Deferral (the Frequency cap, a Sending window), the moment the
	// recipient's send may go: its release moment. Zero for every other Outcome.
	Until time.Time
	// Cause is, for a Deferral of a Send, what it waits for; empty for every other Outcome and
	// for a Test send (its cap is Limit).
	Cause deferralcause.Cause
	// NoPlace says a Deferral is for want of a place among the calls made at once, not one the
	// provider asked for (sendpolicy.Deferral.NoPlace).
	NoPlace bool
	// SkippedReason is why a Skipped send was skipped.
	SkippedReason skipreason.Reason
	// Failure is what a Failed send failed with.
	Failure string
	// Refusal is why a Test send was Refused, a Refuse* constant.
	Refusal string
	// Hold is why a Held send is held.
	Hold holdreason.Reason
	// MessageID is the Outbound message row; zero when Held (nothing was recorded).
	MessageID int64
	// Replayed is true when the Outcome was read back from an earlier attempt.
	Replayed bool
	// From is, for a Test send that was Sent, the From address it went out from.
	From string
	// Captured is true for a Test send that went through a sender that delivers nowhere
	// outside: the message was kept, not sent to the address named (ADR 0058).
	Captured bool
	// Sender is, for a Test send that was Sent, the sender that made it (ADR 0256).
	Sender TestSender
}

// TestSender is the sender that made a Test send, decided once where the System sender stands in
// (ADR 0041, ADR 0256).
type TestSender string

const (
	// SenderSystem: the System sender stood in for the Integration.
	SenderSystem TestSender = "system"
	// SenderIntegration: the Integration the Send route resolved made it, captured or delivered.
	SenderIntegration TestSender = "integration"
)

// MessageOnly reports whether a Failed is this message's alone (ReasonMessageRefused), so the source
// goes on past it. It reads the recorded failure, so a replayed Result answers as the first did.
func (r Result) MessageOnly() bool {
	return r.Outcome == Failed && strings.HasPrefix(r.Failure, ReasonMessageRefused+":")
}

// Senders builds the EmailSender email's provider adapter sends through, for the Integration a
// Send route resolved; a nil one is ErrNoProvider. *messaging.Resolver satisfies it.
type Senders interface {
	EmailSender(ctx context.Context, s *scoped.Scoped, integ *ent.Integration) (messaging.EmailSender, error)
}

// TestSendBudget meters Test sends from the System sender, per User and per Workspace
// (ADR 0041, ADR 0025). TakeTestSend reserves one slot of each and returns the zero Refusal
// when it was granted; otherwise the Refusal says how long until a slot frees and which cap
// was hit.
type TestSendBudget interface {
	TakeTestSend(ctx context.Context, userID, workspaceID int64) (ratelimit.Refusal, error)
}

// DefaultLease is how long a pending claim blocks other attempts before a retry may
// take it over. It must outlast every attempt that can hold a claim (ADR 0015, ADR 0144): a send
// job, under its timeout, and a Transactional request. A shorter lease lets a retry take over a
// send that is still live, and the provider gets the message twice.
const DefaultLease = 5 * time.Minute

// Module is the Outbound send module.
type Module struct {
	*Routing
	*Links
	*Claims
	*Recipients
	*TestDelivery
	*WorkspacePolicy

	channels      map[channels.Channel]channel
	windows       *sendingwindow.Module
	templates     *templateuse.Module
	templateHolds *templateholds.Module
}

// New builds Outbound send from the roles that route, prepare, deliver and account for its messages.
func New(routing *Routing, links *Links, claims *Claims, recipients *Recipients, tests *TestDelivery, workspacePolicy *WorkspacePolicy) *Module {
	m := &Module{
		Routing: routing, Links: links, Claims: claims, Recipients: recipients,
		TestDelivery: tests, WorkspacePolicy: workspacePolicy,
		windows: sendingwindow.New(), templates: templateuse.New(), templateHolds: templateholds.New(),
	}
	m.channels = map[channels.Channel]channel{}
	for _, ch := range channels.All() {
		if part := m.partOf(ch); part != nil {
			m.channels[ch] = part
		}
	}
	return m
}

// Now reads the module's clock: the moment a Deferral's Wait is measured from, so a
// caller that records when the deferred send is due uses the same clock.
func (m *Module) Now() time.Time { return m.now() }

// AsSystem returns s acting as the `system` actor (ADR 0022), for a job or automation
// step that changes an audited entity in the normal course of work.
func (m *Module) AsSystem(s *scoped.Scoped) *scoped.Scoped {
	return m.bus.Act(s, events.Actor{Kind: events.ActorSystem})
}

// partOf is the part of the send that is ch's own, nil for a Channel no message is sent on.
func (m *Module) partOf(ch channels.Channel) channel {
	switch ch {
	case channels.Email:
		return emailChannel{m: m}
	case channels.Telegram:
		return telegramChannel{m: m}
	case channels.SMS:
		return smsChannel{m: m}
	case channels.WhatsApp:
		return whatsAppChannel{m: m}
	}
	return nil
}

// channel is the part of the send of ch, an error for a Channel no message is sent on.
func (m *Module) channel(ch channels.Channel) (channel, error) {
	c, ok := m.channels[ch]
	if !ok {
		return nil, fmt.Errorf("outbound: no message is sent on channel %q", ch)
	}
	return c, nil
}

// Request describes one message to send on one Channel. Content is the already-bound Message
// content, whose Channel is the send's (a marketing surface passes its own copy, Transactional
// the live Template's current content — see ADR 0003, 0005); the module never looks it up.
type Request struct {
	// inert marks a message that is no send (a Test send's, a Preview's): the tokens of its links
	// name only the Workspace (linksOf).
	inert bool
	// Key is unique per logical send: a retry of the same send repeats it. Required.
	Key string

	// Destination is where the message goes on its Channel (on email the address). Contact, when
	// the destination resolves to one, supplies merge tags and attribution; ContactID alone
	// attributes only. A send to a Contact may leave it empty when the Contact has no Destination
	// on the Channel: the send is then Skipped with skipreason.NoDestination.
	Destination string
	Contact     *ent.Contact
	ContactID   int64

	// Content is the Message content: its Channel is the Channel the message goes out on.
	// Required.
	Content Content
	// Variables are extra merge tags; they win over Contact fields.
	Variables map[string]any

	// IntegrationID is the Integration of the Channel the message goes through; nil is that
	// Channel's default. Its Send route decides: one that cannot send, or one of another Channel,
	// holds the message (no_integration), never falling back to the default.
	IntegrationID *int64

	// Track turns on open/click tracking for this message: the tracking token names the
	// Outbound message (ADR 0053).
	Track bool

	// Extras are what a Transactional email carries beyond its content; zero on any other send.
	Extras EmailExtras

	// Ref is the surface record the message is sent for, and so its kind and its mode of
	// Send-eligibility. Required.
	Ref Ref

	// Stopped, when set, says when the source stopped taking new messages: the surface that owns
	// it reads its own state (a cancelled Broadcast, ADR 0150). It is asked once a new claim, or a
	// Skipped decided before the claim, is written, so a stop that raced the write is seen: one
	// committed before the question withdraws the row (Withdrawn, nothing recorded), and one
	// committed after it finds the row, a message that goes out or stays Skipped. A claim another
	// attempt left behind is asked too, once its lease has run out: one written after the stop is a
	// withdrawal that never finished, and is withdrawn instead of taken over; one written before it
	// goes on.
	Stopped SourceStop

	// HoldSource holds, in the claim's transaction and to its commit, the sender the message is sent
	// under, and refuses the claim with an error (ErrSourceMoved) when the sender no longer is what the
	// send was checked under: the Automation's Topic (ADR 0276). It is the sender's own module's, as
	// the sender's row is not the Outbound send's to read. Nil holds nothing.
	HoldSource func(context.Context, *scoped.Scoped) error

	// Pause, when set, is how the caller lets go of what it holds around the send while the send
	// waits for its slot under a rate per second (ADR 0409).
	Pause Pause

	// BeforePendingOutcome fences hand-over and decisions on pending claims against a source Hold.
	BeforePendingOutcome func(context.Context, *scoped.Scoped) (*Result, error)

	// Waited is how the send has waited at its place before this attempt, which its Outbound
	// message keeps once decided (ADR 0178); the zero value for a send that has not waited.
	Waited Waited
}

// Kind is the surface that asked for the send: its Ref's.
func (r Request) Kind() messagekind.Kind { return r.Ref.Kind() }

// Mode is what Send-eligibility checks the message for: its Ref's.
func (r Request) Mode() eligibility.Mode { return r.Ref.mode() }

// policy is what the limits on the way out may make the message do: its Ref's.
func (r Request) policy() sendpolicy.Kind { return sendpolicy.KindOf(r.Kind()) }

// source is the unsubscribe Sending source of a marketing message (`broadcasts`, an
// Automation's), the zero Source for a message that carries none.
func (r Request) source() sendingsource.Source { return r.Mode().Source() }

// SourceAutomationID is the Automation the Sending source of the stored message m names: its own
// Automation on an `automation` source, nil on any other, whose message may still name the
// Automation that sent it.
func SourceAutomationID(m *ent.OutboundMessage) *int64 {
	if m.SendingSource == nil || *m.SendingSource != sendingsource.KindAutomation {
		return nil
	}
	return m.AutomationID
}

// SourceTopicID is the Topic the Sending source of the stored message m names: its own Topic on a
// `topic` source, nil on any other.
func SourceTopicID(m *ent.OutboundMessage) *int64 {
	if m.SendingSource == nil || *m.SendingSource != sendingsource.KindTopic {
		return nil
	}
	return m.TopicID
}

// broadcastID is the Broadcast the message is sent for, 0 for none.
func (r Request) broadcastID() int64 {
	b, _ := r.Ref.owners()
	return b
}

// automationID is the Automation the message is sent for, 0 for none.
func (r Request) automationID() int64 {
	_, a := r.Ref.owners()
	return a
}

// Channel is the Channel the message goes out on: its content's.
func (r Request) Channel() channels.Channel { return r.Content.Channel() }

// contactID is the Contact the message is attributed to, 0 for none.
func (r Request) contactID() int64 {
	if r.Contact != nil {
		return r.Contact.ID
	}
	return r.ContactID
}

// contactEmail is the email address of the Contact the message is addressed to, "" for none.
func (r Request) contactEmail() string {
	if r.Contact == nil {
		return ""
	}
	return lo.FromPtr(r.Contact.Email).String()
}

func (r Request) validate() error {
	switch {
	case r.Key == "":
		return errors.New("outbound: idempotency key required")
	case r.Content == nil:
		return errors.New("outbound: content required")
	case r.Ref == nil:
		return errors.New("outbound: ref required")
	case destination(r.Destination) == "" && r.Contact == nil:
		return errors.New("outbound: destination required")
	}
	return r.Ref.check()
}

// Send performs one Outbound send. A returned error is a retryable infrastructure
// failure (provider unreachable, database error, ErrInProgress); every decided
// outcome — including Skipped, Failed and Held — is a Result with a nil error.
func (m *Module) Send(ctx context.Context, s *scoped.Scoped, req Request) (Result, error) {
	if err := req.validate(); err != nil {
		return Result{}, err
	}
	if !req.source().IsZero() && m.tracker == nil {
		return Result{}, ErrNoTracker
	}
	onChannel := req.Channel()
	ch, err := m.channel(onChannel)
	if err != nil {
		return Result{}, err
	}
	dest := destination(req.Destination)

	// A recorded send replays its Outcome — even while the Workspace is frozen: the
	// message already left (or was already decided), nothing new is being sent.
	existing, err := m.find(ctx, s, req.Key)
	if err != nil {
		return Result{}, err
	}
	if existing != nil && existing.DeliveryState != deliverystate.Pending {
		return replayResult(existing), nil
	}

	// The Contact must still exist: a send queued before its Erasure is dropped here,
	// the one chokepoint every worker passes (ADR 0021), before anything is claimed or
	// recorded that would keep the erased person's address.
	if gone, err := m.contactErased(ctx, s, req); err != nil {
		return Result{}, err
	} else if gone {
		// Nothing is recorded for it: the message row would carry the erased person's address. One an
		// earlier attempt left pending is the caller's to settle, by the rules of its source.
		return Result{Outcome: Skipped, SkippedReason: skipreason.ContactErased}, nil
	}

	ws, err := workspace(ctx, s)
	if err != nil {
		return Result{}, err
	}
	g, err := m.sourceGate(ctx, s, ws, req)
	if err != nil {
		return Result{}, err
	}
	retry := g.dueRetry(m.now())
	if g.hold != "" && retry == nil {
		return Result{Outcome: Held, Hold: g.hold}, nil
	}

	call := send{m: m, req: req, ws: ws, ch: ch, g: g, dest: dest, existing: existing, retry: retry}
	res, err := call.run(ctx, s)
	if ferr := m.finishTemplateRetry(ctx, s, call.retry, res); ferr != nil {
		slog.WarnContext(ctx, "outbound: the template hold was not settled", "key", req.Key, "error", ferr)
	}
	return res, err
}

// send holds the facts shared by the steps of one Outbound send after its gate.
type send struct {
	m        *Module
	req      Request
	ws       *ent.Workspace
	ch       channel
	g        gateResult
	dest     string
	existing *ent.OutboundMessage
	// retry is set for a source held for its template whose retry is due.
	retry *templateRetry
}

func (call *send) run(ctx context.Context, s *scoped.Scoped) (Result, error) {
	// Where the message goes is the Channel's to resolve, read only and before the claim: a Channel
	// of Bindings reads the Contact's Bindings of the routed Integration. A Contact with no
	// Destination on the Channel has nothing to send to, and a target Send-eligibility forbids is
	// dropped: when none is left, the send is Skipped, recorded as a decided message under the key
	// with no claim taken first, after the holds (ADR 0079, 0081, 0178).
	eligible, skip, err := call.m.recipients(ctx, s, call.req, call.ch, call.g.route, call.dest)
	if err != nil {
		return Result{}, err
	}
	if len(eligible) == 0 {
		attempt := call.attempt(sendpolicy.Judgement{})
		return attempt.skipUnclaimed(ctx, s, skip)
	}

	// The Sending window follows Send-eligibility and precedes the Frequency cap.
	window, stop, err := call.m.checkSendingWindow(ctx, s, call.req, eligible, call.m.now())
	if err != nil {
		return Result{}, err
	}
	attempt := call.attempt(window)
	if stop != nil {
		if stop.Outcome == Skipped {
			return attempt.skipUnclaimed(ctx, s, stop.SkippedReason)
		}
		return *stop, nil
	}

	if call.retry != nil {
		goes, err := call.m.claimTemplateRetry(ctx, s, call.retry)
		if err != nil {
			return Result{}, err
		}
		if !goes {
			return Result{Outcome: Held, Hold: holdreason.TemplateUnavailable}, nil
		}
	}

	// The Frequency cap sits here, before the claim (ADR 0178): under the lock of each Destination a
	// cap holds, a target over its cap is dropped and a new claim is written to the rest with its
	// count; with none left, the send is Skipped, or an Automation's deferred until a place frees
	// (claimNew, overCap).
	c, replay, err := attempt.claim(ctx, s, eligible)
	if err != nil {
		return Result{}, err
	}
	if replay != nil {
		return *replay, nil
	}
	return call.sendClaimed(ctx, s, c)
}

// sendClaimed renders and hands over the work claimed for this attempt.
func (call *send) sendClaimed(ctx context.Context, s *scoped.Scoped, c claimed) (Result, error) {
	msg, eligible := c.msg, c.targets
	if len(eligible) == 0 {
		// A claim taken over whose every Destination with a place is gone or ineligible since.
		return call.m.decideOrRelease(ctx, s, call.req, msg, func(ts *scoped.Scoped) (Result, error) {
			return call.skip(ctx, ts, msg, skipreason.NoDestination)
		})
	}

	// Whether the message goes out tracked is decided now, after the claim, so a refusal recorded
	// meanwhile finds the row (ADR 0120); the decision is on the row before the provider is called.
	tracked, err := call.decideTracking(ctx, s, c)
	if err != nil {
		call.m.release(ctx, s, msg)
		return Result{}, err
	}

	// What the render decided is the message's fact, recorded before the provider is called: a
	// message whose render failed decided nothing.
	rendered, err := call.renderDecided(ctx, s, msg, eligible[0].dest, tracked)
	if err != nil {
		return call.unrendered(ctx, s, msg, err)
	}

	// Capacity is reserved, and its slot waited for, before the hand-over is recorded, with no
	// transaction open. SMS checks the current route again inside the transaction that marks it.
	sms, isSMS := rendered.(smsMessage)
	// letGo ends a claim that does not go out now: a taken over SMS keeps its row, which names the
	// Integration it was handed to before.
	letGo := func() {
		if isSMS && msg.IntegrationID != nil {
			call.m.release(ctx, s, msg)
			return
		}
		call.dropClaim(ctx, s, msg)
	}
	reserved, err := call.m.reserve(ctx, s, call.req, call.g.route, call.ws)
	if err != nil {
		call.m.release(ctx, s, msg)
		return Result{}, err
	}
	if reserved.Wait > 0 {
		letGo()
		return Result{Outcome: Deferral, Cause: reserved.Cause, Wait: reserved.Wait}, nil
	}
	spent := spendingOf(reserved.Spent)
	if reserved.Slot > 0 {
		w := slotted{claimed: c, rendered: rendered, tracked: tracked, spent: &spent, letGo: letGo}
		if res, err := call.waitForSlot(ctx, s, &w, reserved.Slot); res != nil || err != nil {
			return lo.FromPtr(res), err
		}
		c, rendered = w.claimed, w.rendered
	}
	var finalGate func(*scoped.Scoped) (handOverResult, error)
	if isSMS {
		finalGate = func(ts *scoped.Scoped) (handOverResult, error) {
			return call.smsAtHandOver(ctx, ts, sms)
		}
	}

	// A worker never calls the provider until its hand-over mark has committed (ADR 0245).
	handed, err := call.handOver(ctx, s, msg, finalGate)
	if err != nil {
		call.m.release(ctx, s, msg)
		call.m.giveBack(ctx, s, msg.ID, &spent)
		return Result{}, err
	}
	if stopped := handed.stopped; stopped != nil {
		switch stopped.Outcome {
		case Skipped, Failed: // decided in the fenced transaction
		case Withdrawn:
			call.dropClaim(ctx, s, msg)
		case Sent, Held, Deferral, Unconfirmed, Refused:
			letGo()
		}
		call.m.giveBack(ctx, s, msg.ID, &spent)
		return *stopped, nil
	}
	if handed.rerouted {
		// The route moved since the reservation: the new one's holds, and the old one is given back.
		// The message stays counted under the Send cap, once.
		call.m.giveBack(ctx, s, msg.ID, &spending{call: spent.call, taken: true})
		spent.call = []providerlimit.Spent{handed.spent}
	}
	call.spendCopies(ctx, s, rendered, handed.route, msg.ID, &spent)
	listened, heard := providerexecutor.Listen(ctx)
	d := call.deliver(listened, s, c, rendered, handed.route, &spent)
	res, err := call.settle(ctx, s, msg, rendered, d)
	call.hear(ctx, s, handed.route, heard, d)
	call.m.giveBack(ctx, s, msg.ID, &spent)
	return res, err
}

// hear keeps what the calls of the send heard of the account of route (ADR 0327), after what the
// provider refused is stored: a refusal is recorded only if nothing wrote the account's state since
// the send read it. A send that is put off for a provider that does not answer waits for the account.
// A failure is logged and changes nothing: the next send hears it again.
func (call *send) hear(ctx context.Context, s *scoped.Scoped, route Route, heard *providerexecutor.Heard, d delivery) {
	ctx, cancel := outliving(ctx)
	defer cancel()
	var waitingUntil time.Time
	if d.stopped != nil && d.stopped.Outcome == Deferral && d.stopped.Cause == deferralcause.NotAnswering {
		waitingUntil = call.m.now().Add(d.stopped.Wait)
	}
	if err := call.m.standing.Heard(ctx, s, integrations.HeardInput{Integration: route.Integration, Heard: heard, WaitingUntil: waitingUntil}); err != nil {
		slog.WarnContext(ctx, "outbound: what the provider said of the account was not stored", "error", err)
	}
}

// unrendered settles the claim msg whose render failed with err.
func (call *send) unrendered(ctx context.Context, s *scoped.Scoped, msg *ent.OutboundMessage, err error) (Result, error) {
	if !isContentError(err) {
		// The storage behind the content failed, not the content, or the claim was taken over:
		// retry rather than record a message that could have been sent as Failed for good.
		call.m.release(ctx, s, msg)
		return Result{}, err
	}
	return call.m.decideOrRelease(ctx, s, call.req, msg, func(ts *scoped.Scoped) (Result, error) {
		return call.m.fail(ctx, ts, msg, messagefailure.Unrendered(err), outcomeInvalidContent)
	})
}

// slotted is the claimed send that took a slot and waits for it: what it goes on with, and how it
// ends when it does not.
type slotted struct {
	claimed

	rendered any
	tracked  bool
	spent    *spending
	// letGo ends a claim that does not go out now.
	letGo func()
}

// waitForSlot waits for the slot w took and settles what the wait came to (awaitSlot). A Result or an
// error ends the send there; with neither it goes on with w, its targets and message those that are
// still to be sent.
func (call *send) waitForSlot(ctx context.Context, s *scoped.Scoped, w *slotted, slot time.Duration) (*Result, error) {
	msg := w.msg
	kept, stopped, err := call.awaitSlot(ctx, s, w.claimed, slot)
	if err != nil {
		// The wait ends with ctx where the process stops; the claim is released all the same.
		released, cancel := outliving(ctx)
		defer cancel()
		// A claim of this attempt's own that the caller no longer wants leaves nothing. One an
		// earlier attempt left stays, released, for the caller to settle.
		if errors.Is(err, lifecycle.ErrInvalidTransition) && call.existing == nil {
			call.dropClaim(released, s, msg)
		} else {
			call.m.release(released, s, msg)
		}
		call.m.giveBack(ctx, s, msg.ID, w.spent)
		return nil, err
	}
	if stopped != nil {
		switch stopped.Outcome {
		case Skipped:
			res, err := call.m.decideOrRelease(ctx, s, call.req, msg, func(ts *scoped.Scoped) (Result, error) {
				return call.skip(ctx, ts, msg, stopped.SkippedReason)
			})
			call.m.giveBack(ctx, s, msg.ID, w.spent)
			return &res, err
		case Withdrawn: // the claim is gone already
		case Sent, Held, Deferral, Unconfirmed, Failed, Refused:
			w.letGo()
		}
		call.m.giveBack(ctx, s, msg.ID, w.spent)
		return stopped, nil
	}
	// What was rendered for a dropped target, its unsubscribe link for one, is not sent to another.
	// What the first render decided of tracking stands.
	if first := kept[0]; first != w.targets[0] {
		if w.rendered, err = call.render(ctx, s, msg, first.dest, w.tracked); err != nil {
			res, err := call.unrendered(ctx, s, msg, err)
			call.m.giveBack(ctx, s, msg.ID, w.spent)
			return &res, err
		}
	}
	w.targets = kept
	return nil, nil
}

// delivery is what the provider handoff of a send came to: the target that took it, a Held or a
// Deferral that stopped it, what Send-eligibility says of those that did not, whether an answer never
// came, and the error.
type delivery struct {
	first      *accepted
	stopped    *Result
	skip       skipreason.Reason
	unanswered bool
	err        error
}

// settle records what the handoff came to and answers the send's Result.
func (call *send) settle(ctx context.Context, s *scoped.Scoped, msg *ent.OutboundMessage, rendered any, d delivery) (Result, error) {
	first, skip, unanswered := d.first, d.skip, d.unanswered
	if first != nil {
		return call.recordSent(ctx, s, msg, *first, renderedSubject(rendered))
	}
	if d.err != nil {
		return call.settleRefusal(ctx, s, msg, d)
	}
	if unanswered {
		return call.m.unconfirm(ctx, s, msg, call.m.now())
	}
	// Nothing reached a target. Use the reason Send-eligibility would now give.
	if skip == "" {
		skip = skipreason.NoDestination
	}
	return call.skip(ctx, s, msg, skip)
}

func (call *send) settleRefusal(ctx context.Context, s *scoped.Scoped, msg *ent.OutboundMessage, d delivery) (Result, error) {
	// A refusal may be of a send whose attempt was cancelled while it waited for a place, with its
	// hand-over marked: a mark left behind would end Unconfirmed a message that never left.
	ctx, cancel := outliving(ctx)
	defer cancel()
	err := d.err
	if refusal, ok := errors.AsType[smsContentRefusalError](err); ok {
		return call.m.recordContentRefusal(ctx, s, msg, refusal)
	}
	if d.stopped != nil {
		// A Held or a Deferral is a definite refusal: nothing was handed over after all.
		call.m.unmark(ctx, s, msg)
		call.dropClaim(ctx, s, msg)
		return *d.stopped, nil
	}
	if ce, ok := errors.AsType[contentError](err); ok {
		// The provider refused the message itself, as it will on every attempt.
		return call.m.fail(ctx, s, msg, ce.Error(), outcomeProviderRefused)
	}
	if d.first != nil || d.unanswered {
		// A target may have taken the message, so the claim stays handed over.
		return Result{}, err
	}
	if releaseErr := call.m.releaseAfterProviderRefusal(ctx, s, call.req, msg); releaseErr != nil {
		return Result{}, errors.Join(err, releaseErr)
	}
	return Result{}, err
}

// renderedSubject is the subject line of the rendered message, "" for a Channel whose messages
// have none: what the recipient received, kept on the Outbound message (#899).
func renderedSubject(rendered any) string {
	if email, ok := rendered.(messaging.EmailMessage); ok {
		return email.Subject
	}
	return ""
}

// checkSendingWindow returns the judgement to record on the message. It checks every attempt,
// including a claim left behind, so no text goes out at night.
// Outside the window the send waits for it to open in every zone the recipient may be in: the
// Result is a Deferral until then, which writes nothing and leaves any row under the key to the
// attempt that sends. With no moment of the week open in all of them the Result is a Skipped,
// recorded as one decided before the claim. A STOP or anything else that came while it waited is
// read again from the top when it opens, and the Frequency cap only then. The Result is nil when the
// send goes on, and the zero one with an error.
func (m *Module) checkSendingWindow(ctx context.Context, s *scoped.Scoped, req Request, eligible []target, at time.Time) (sendpolicy.Judgement, *Result, error) {
	judged, err := m.judgeWindow(ctx, s, req, eligible, at)
	switch {
	case err != nil:
		return judged, nil, err
	case judged.NoLocalTime:
		return judged, &Result{Outcome: Skipped, SkippedReason: skipreason.NoLocalTime}, nil
	case !judged.Open:
		return judged, &Result{Outcome: Deferral, Cause: deferralcause.SendingWindow, Until: judged.Opens}, nil
	}
	return judged, nil, nil
}

// judgeWindow reads the Sending window for req at now (ADR 0134): a message that may wait
// (sendpolicy.Kind.Waits) is judged by the window of its Channel that holds its number, the one target a
// text has, and by the Contact's time zone; a Channel no window holds is open. Any other message is
// open whatever the hour.
func (m *Module) judgeWindow(ctx context.Context, s *scoped.Scoped, req Request, targets []target, at time.Time) (sendpolicy.Judgement, error) {
	policy := req.policy()
	if !policy.Waits {
		return sendpolicy.Judgement{Open: true}, nil
	}
	rule, err := m.windows.Rule(ctx, s, req.Channel())
	if err != nil {
		return sendpolicy.Judgement{}, err
	}
	var zone *string
	if req.Contact != nil {
		zone = req.Contact.TimeZone
	}
	return rule.Judge(targets[0].dest, zone, at)
}

// recipients is the targets of req that Send-eligibility allows, read only: those its Channel
// resolves through the route g (dest is the Request's own Destination), each checked on its own.
// When none is left, skip says why: no_destination when the Channel resolves none.
func (m *Recipients) recipients(ctx context.Context, s *scoped.Scoped, req Request, ch channel, route Route, dest string) (eligible []target, skip skipreason.Reason, err error) {
	targets, err := ch.targets(ctx, s, req, route, dest)
	if err != nil {
		return nil, "", err
	}
	if len(targets) == 0 {
		return nil, skipreason.NoDestination, nil
	}
	return m.eligibleTargets(ctx, s, req, route, targets)
}

// eligibleTargets is the targets that pass Send-eligibility, each checked on its own at send time
// for the Request's Contact (its Control group, ADR 0163), fail-closed: an error is a check that
// could not be made. When none passes, skip is the first
// one's reason.
func (m *Recipients) eligibleTargets(ctx context.Context, s *scoped.Scoped, req Request, route Route, targets []target) (eligible []target, skip skipreason.Reason, err error) {
	onChannel := req.Channel()
	for _, t := range targets {
		dec, err := m.eligibility.Check(ctx, s, eligibility.CheckInput{Channel: onChannel, Destination: t.dest, ContactID: req.contactID(), Mode: req.Mode().Captured(route.Captures())})
		if err != nil {
			return nil, "", err
		}
		if dec.Eligible {
			eligible = append(eligible, t)
		} else if skip == "" {
			skip = dec.Reason
		}
	}
	return eligible, skip, nil
}

// deliver hands the rendered message to each target in turn and returns the first the provider
// accepted. A target that fails after one has accepted is not retried, which would send the first
// again. Before any has: stopped is the Held or Deferral Result the failure means (the caller drops
// the claim), else the error is retryable, except a contentError, which is the message's own. A
// target the provider says reaches no one is dropped (its Channel's unreachable, skip is the reason
// it now has) and one whose person stopped at the provider (a blocked bot, a number that texted STOP
// to the sender) is their opt-out (recordOptedOut, skip is unsubscribed_everything); one that refuses
// the message for good, for that target alone (chatRefusedError), is a failed target only. The
// message goes on to the others: first is nil when none took it and none failed, and a contentError
// with the first refusal's description when none took it and one refused. A target whose answer never
// came (messaging.ErrAmbiguous) is neither: unanswered says one such was met, and the message is
// Unconfirmed when none took it (ADR 0245). spent learns what each call came to.
func (call *send) deliver(ctx context.Context, s *scoped.Scoped, c claimed, rendered any, route Route, spent *spending) delivery {
	messageID := c.msg.ID
	origin := messaging.Origin{WorkspaceID: s.WorkspaceID(), OriginID: cmp.Or(call.req.broadcastID(), call.req.automationID()), OutboundMessageID: messageID, Surface: SurfaceOf(call.req.Kind()), Source: call.req.source()}
	var d delivery
	var refused *chatRefusedError
	for i, t := range c.targets {
		if i > 0 {
			// The first call is what reserve took a token for.
			spent.call = []providerlimit.Spent{call.m.spendCall(ctx, s, route, messageID)}
		}
		receipt, err := route.Sender.send(ctx, call.g.as, rendered, t, origin)
		err = route.Sender.classify(err)
		spent.answered(err)
		if err == nil {
			if d.first == nil {
				d.first = &accepted{to: t, receipt: receipt, integration: route.Integration}
			}
			continue
		}
		if errors.Is(err, messaging.ErrAmbiguous) {
			// The request may have reached the provider: the target is neither taken nor refused. The
			// message goes on to the others, and is Unconfirmed when none takes it.
			d.unanswered = true
			slog.WarnContext(ctx, "outbound: a target's answer never came", "message_id", messageID, "err", err)
			continue
		}
		if _, stopped := errors.AsType[optedOutError](err); stopped {
			if err := call.recordOptedOut(ctx, s, c.msg, t, route.Integration.ID); err != nil {
				d.err = err
				return d
			}
			// The person's opt-out outweighs a dropped target's reason.
			d.skip = skipreason.UnsubscribedEverything
			continue
		}
		if _, gone := errors.AsType[unreachableError](err); gone {
			reason, err := call.dropTarget(ctx, s, t, messageID)
			if err != nil {
				d.err = err
				return d
			}
			if d.skip == "" {
				d.skip = reason
			}
			continue
		}
		if cr, ok := errors.AsType[chatRefusedError](err); ok {
			if refused == nil {
				refused = &cr
			}
			continue
		}
		if d.first != nil {
			slog.WarnContext(ctx, "outbound: a target did not take the message", "message_id", messageID, "err", err)
			continue
		}
		if d.unanswered {
			// An earlier target may have taken the message: whatever this one says, the message is
			// not released to be sent again.
			slog.WarnContext(ctx, "outbound: a target did not take the message after an unanswered one", "message_id", messageID, "err", err)
			continue
		}
		if stop, serr := call.stopOf(ctx, s, route, err); stop != nil || serr != nil {
			return delivery{stopped: stop, skip: d.skip, err: serr}
		}
		if isContentError(err) {
			return delivery{skip: d.skip, err: err}
		}
		return delivery{skip: d.skip, err: providerError{err: err}}
	}
	if d.first == nil && refused != nil && !d.unanswered {
		d.err = contentError{errors.New(refused.description)}
	}
	return d
}

// stopOf is the Held or Deferral Result a provider's refusal of the first send means, nil when it
// means neither. The error is the one to return with it: the refusal itself, or the failure to
// remember it.
func (call *send) stopOf(ctx context.Context, s *scoped.Scoped, route Route, err error) (*Result, error) {
	if reason := heldBy(err); reason != "" {
		if rerr := call.rememberHold(ctx, s, route, reason, refusedSenderOnly(err)); rerr != nil {
			return nil, rerr
		}
		// The adapter found the source blocked only at the provider (email: the Sending
		// domain lost verification between prepare and the signer): a hold, not a failure.
		// The claim is dropped so the same Request can run again.
		return &Result{Outcome: Held, Hold: reason}, err
	}
	policy := call.req.policy()
	if wait := deferralBackoff(err); wait > 0 && policy.Defers {
		// The provider answered "too fast" or "quota exceeded", or does not answer: it did not
		// take the message. A Deferral, like our own spent limit: the claim
		// is dropped, no attempt is consumed and the same Request runs again later.
		// A message that never defers (Transactional, ADR 0023) falls through to the
		// retryable error, which releases the claim for the caller's retry.
		cause := deferralcause.SlowDown
		if errors.Is(err, messaging.ErrNotAnswering) {
			cause = deferralcause.NotAnswering
		}
		return &Result{Outcome: Deferral, Cause: cause, Wait: wait, NoPlace: errors.Is(err, messaging.ErrExecutorBusy)}, err
	}
	return nil, nil
}

// rememberHold stores what the provider refused for as long as the refusal stands, so that the sends
// it holds do not ask the provider meanwhile. senderOnly says it refused this sender alone.
func (call *send) rememberHold(ctx context.Context, s *scoped.Scoped, route Route, reason holdreason.Reason, senderOnly bool) error {
	switch {
	case senderOnly:
		// The sender's Integration holds until it is saved again, and the others of its Connection
		// go on (ADR 0403).
		return call.m.refuseSender(ctx, s, route.Integration)
	case reason == holdreason.ProviderRefused:
		// Every send through the Connection holds until new credentials are saved.
		return call.m.refuse(ctx, s, route.Integration)
	case reason == holdreason.TemplateUnavailable:
		return call.holdTemplate(ctx, s, route)
	}
	return nil
}

// dropTarget removes a target its provider said reaches no one, in a transaction of its own that
// also frees the message's place at it, and returns the Skipped reason the target now has.
func (call *send) dropTarget(ctx context.Context, s *scoped.Scoped, t target, messageID int64) (skipreason.Reason, error) {
	var skip skipreason.Reason
	err := call.m.freePlace(ctx, s, messageID, t, func(ts *scoped.Scoped) error {
		var err error
		skip, err = call.ch.unreachable(ctx, ts, call, t, messageID)
		return err
	})
	return skip, err
}

// freePlace runs op in a transaction of its own that also frees the message's place at target t:
// the message never reaches it (ADR 0178).
func (m *Module) freePlace(ctx context.Context, s *scoped.Scoped, messageID int64, t target, op func(*scoped.Scoped) error) error {
	return m.bus.WithinScopedTx(ctx, s, func(ts *scoped.Scoped) error {
		if err := op(ts); err != nil {
			return err
		}
		return m.caps.Uncount(ctx, ts, frequencycap.UncountInput{MessageID: messageID, Destination: t.dest})
	})
}

// refuse records that the provider refused the credentials of the Integration's Connection
// (ProviderRefusedAt), which holds every Integration's Send route through it
// (holdreason.ProviderRefused).
func (m *Routing) refuse(ctx context.Context, s *scoped.Scoped, integ *ent.Integration) error {
	if err := m.standing.RecordRefused(ctx, s, integ); err != nil {
		return fmt.Errorf("outbound: hold the refused integration: %w", err)
	}
	return nil
}

// refuseSender records that the provider refused the Integration's sender alone, which holds that
// Integration's Send route (holdreason.ProviderRefused).
func (m *Routing) refuseSender(ctx context.Context, s *scoped.Scoped, integ *ent.Integration) error {
	if err := m.standing.RecordSenderRefused(ctx, s, integ); err != nil {
		return fmt.Errorf("outbound: hold the refused sender: %w", err)
	}
	return nil
}

// accepted is the first target the provider took a message for.
type accepted struct {
	integration *ent.Integration
	to          target
	receipt     messaging.Receipt
}

// ErrContactErased is the failure of a message whose Contact was erased (ADR 0021) before a retry
// sent it.
var ErrContactErased = messagefailure.Cause(messagefailure.ContactErased)

// contactErased reports whether the Request carries a Contact that no longer exists in
// the Workspace. A send with no Contact (a Transactional address) is never erased here.
func (m *Module) contactErased(ctx context.Context, s *scoped.Scoped, req Request) (bool, error) {
	c := req.Contact
	if c == nil || c.WorkspaceID != s.WorkspaceID() {
		// No Contact, or another Workspace's row (not "erased": the claim refuses it).
		return false, nil
	}
	exists, err := s.Contact().Query().Where(contact.ID(c.ID)).Exist(ctx)
	return !exists, err
}

// Preflight reports whether a Workspace could send content right now through the Integration of
// its Channel integrationID names (nil is that Channel's default), without sending or recording
// anything. Planning code (Broadcast) calls it to fail or pause fast instead of finding out per
// recipient; the answer is the same Send route and gate Send applies.
func (m *Module) Preflight(ctx context.Context, s *scoped.Scoped, content Content, integrationID *int64) (holdreason.Reason, error) {
	ws, err := workspace(ctx, s)
	if err != nil {
		return "", err
	}
	return m.PreflightWith(ctx, s, ws, PreflightInput{Content: content, IntegrationID: integrationID})
}

// PreflightInput is the send Preflight is asked about: its content, and the Integration of its
// Channel it goes through (nil is that Channel's default).
type PreflightInput struct {
	Content       Content
	IntegrationID *int64
}

// PreflightWith is Preflight for a caller that already holds the scope's Workspace row ws, as a
// report that asks about many sends at once does.
func (m *Module) PreflightWith(ctx context.Context, s *scoped.Scoped, ws *ent.Workspace, in PreflightInput) (holdreason.Reason, error) {
	if in.Content == nil {
		return "", errors.New("outbound: content required")
	}
	g, err := m.gate(ctx, s, ws, in.Content, in.IntegrationID)
	return g.hold, err
}

// MarkFailed gives up on a pending claim for good (a queue worker calls it when the final retry is
// spent, or when its source no longer takes the send), recording cause, and returns what the message
// came to, as a Send of the key would replay it: Failed, or Unconfirmed for one handed to the
// provider. A message that already reached a final status keeps it, and a key no attempt claimed has
// no message and the zero Result. A live claim is another attempt that may still reach the provider,
// so nothing is failed and the error is ErrInProgress: the caller waits out the lease and asks again.
func (m *Module) MarkFailed(ctx context.Context, s *scoped.Scoped, key string, cause error) (Result, error) {
	msg, err := m.find(ctx, s, key)
	if err != nil || msg == nil {
		return Result{}, err
	}
	if msg.DeliveryState != deliverystate.Pending {
		return replayResult(msg), nil
	}
	// Never fail a message another attempt is working on: only a claim that was released
	// (a definite provider failure) or whose lease has expired. The fence is the lease.
	if msg.HandedOverAt != nil {
		// Handed to the provider: whether it took the message is unknown, and failing it would make
		// room under every cap for a message that may have gone out (ADR 0245).
		return m.takeUnconfirmed(ctx, s, msg)
	}
	return m.failLapsed(ctx, s, msg, messagefailure.Of(cause))
}

// leaseLive says whether the claim on msg is still within its lease: another attempt may be
// working on it.
func (m *Module) leaseLive(msg *ent.OutboundMessage) bool {
	return msg.LeaseEndsAt != nil && m.now().Before(*msg.LeaseEndsAt)
}

// failLapsed moves msg to Failed with failure, fenced by its lease: it matches only a claim whose
// lease has run out, and is ErrInProgress for a final message or a live lease, one the caller looks
// at again later.
func (m *Module) failLapsed(ctx context.Context, s *scoped.Scoped, msg *ent.OutboundMessage, failure string) (Result, error) {
	if err := m.moveToOutcome(ctx, s, msg, outcomeTransition{state: deliverystate.Failed, action: systemevent.MessageFailed, reason: outcomeRetriesExhausted}, []predicate.OutboundMessage{
		outboundmessage.Attempt(msg.Attempt),
		outboundmessage.HandedOverAtIsNil(),
		m.lapsed(),
	}, func(u *scoped.OutboundMessageScopedUpdate) { u.SetFailure(failure) }); err != nil {
		return Result{}, err
	}
	return Result{Outcome: Failed, Failure: failure, MessageID: msg.ID}, nil
}

// SourceStop says when a message's source stopped taking new messages (a cancelled Broadcast, ADR
// 0150): nil while it still takes them.
type SourceStop func(context.Context, *scoped.Scoped) (*time.Time, error)

// Failure is a Broadcast recipient's send that can never go out: the recipient (the Request key its
// send is made under, and its Broadcast, recipient and Contact ids, which the caller maps from its
// own rows), how it has waited so far, the Channel of its Broadcast, which the message is on, why,
// and the source's stop (Request.Stopped), asked as a claim asks it.
type Failure struct {
	Key         string
	BroadcastID int64
	RecipientID int64
	// ContactID is the recipient's Contact, 0 for none.
	ContactID int64
	Waited    Waited
	Channel   channels.Channel
	// TopicID is the Topic the Broadcast belongs to (ADR 0276), 0 for none: the Failed message is
	// stamped as a send of it is (eligibility.BroadcastTopic).
	TopicID              int64
	Cause                error
	Stopped              SourceStop
	BeforePendingOutcome func(context.Context, *scoped.Scoped) (*Result, error)
}

// FailRecipient ends a Broadcast recipient's send as Failed with cause, for a recipient that
// can never go out: its Contact has no address, or its last attempt failed. Every recipient
// ends with exactly one Outbound message (ADR 0015), so this records one even when no attempt
// ever claimed the key, with the recipient's wait (ADR 0178). It is idempotent: a message already final is replayed, not rewritten
// (a send that reached the provider stays Sent).
//
// A live claim is another attempt that may still reach the provider, so nothing is failed and
// the error is ErrInProgress: the caller waits out the lease and asks again. The source's stop is
// asked as a claim asks it (Failure.Stopped): a failure recorded where no message was, and a claim
// left behind after the stop, are withdrawn, and the recipient keeps no row.
func (m *Module) FailRecipient(ctx context.Context, s *scoped.Scoped, f Failure) (Result, error) {
	cause, key := f.Cause, f.Key
	msg, err := m.find(ctx, s, key)
	if err != nil {
		return Result{}, err
	}
	req := Request{Key: key, Ref: BroadcastRef{BroadcastID: f.BroadcastID, RecipientID: f.RecipientID, TopicID: eligibility.BroadcastTopic(f.Channel, f.TopicID)}, BeforePendingOutcome: f.BeforePendingOutcome}
	if msg == nil {
		var holder *ent.OutboundMessage
		res, err := m.beforePendingOutcome(ctx, s, req, func(ts *scoped.Scoped) (Result, error) {
			create := ts.OutboundMessage().Create().
				SetChannel(f.Channel).
				SetIdempotencyKey(key).
				SetDeliveryState(deliverystate.Failed).
				SetFailure(messagefailure.Of(cause))
			stampRef(create, req.Ref)
			f.Waited.stamp(create)
			if f.ContactID != 0 {
				create.SetContactID(f.ContactID)
			}
			id, found, err := m.insert(ctx, ts, req, create)
			holder = found
			if err != nil || holder != nil {
				return Result{}, err
			}
			withdrawn, err := withdrawIfStopped(ctx, ts, f.Stopped, id, outboundmessage.DeliveryStateEQ(deliverystate.Failed))
			if err != nil || withdrawn {
				return lo.FromPtr(withdrawnResult(withdrawn)), err
			}
			if err := m.publishOutcome(ctx, ts, id, systemevent.MessageFailed, outcomeRecipientFailed, ""); err != nil {
				return Result{}, err
			}
			return Result{Outcome: Failed, Failure: messagefailure.Of(cause), MessageID: id}, nil
		})
		if err != nil || holder == nil {
			return res, err
		}
		// Lost the insert race to an attempt's claim: judge that row like any other.
		msg = holder
	}
	if msg.DeliveryState != deliverystate.Pending {
		return replayResult(msg), nil
	}
	if m.leaseLive(msg) {
		return Result{}, ErrInProgress
	}
	if withdrawn, err := m.withdrawLeftBehind(ctx, s, f.Stopped, msg); err != nil || withdrawn {
		return lo.FromPtr(withdrawnResult(withdrawn)), err
	}
	if msg.HandedOverAt != nil {
		// Handed to the provider, and the answer never came: never failed, never resent (ADR 0245).
		return m.takeUnconfirmed(ctx, s, msg)
	}
	return m.beforePendingOutcome(ctx, s, req, func(ts *scoped.Scoped) (Result, error) {
		return m.failLapsed(ctx, ts, msg, messagefailure.Of(cause))
	})
}

// workspace loads the Workspace row the scoped client is confined to.
func workspace(ctx context.Context, s *scoped.Scoped) (*ent.Workspace, error) {
	ws, err := s.Workspace(ctx)
	if err != nil {
		return nil, fmt.Errorf("outbound: load workspace %d: %w", s.WorkspaceID(), err)
	}
	return ws, nil
}

// gateResult is the outcome of the source-level checks plus what they resolved.
type gateResult struct {
	hold holdreason.Reason
	// route is the Send route the message goes through.
	route Route
	// as is who the message goes out as, as the route's adapter prepared it.
	as sendAs
	// template is the template hold behind a hold of template_unavailable (sourceGate), nil otherwise.
	template *templateRetry
}

// captured is the sender's own word that its messages stay inside (ADR 0058).
func (g gateResult) captured() bool { return !g.route.DeliversOutside() }

// gate runs the source-level checks, in order: Workspace freeze (the reason holds names:
// deletion, suspension, Staff hold, in that priority; a Test send from the System sender passes it
// too), then the Send route of content's Channel through the Integration integrationID names (nil
// is that Channel's default) and its own hold, and the Channel's own check of content (through).
func (m *Module) gate(ctx context.Context, s *scoped.Scoped, ws *ent.Workspace, content Content, integrationID *int64) (gateResult, error) {
	hold, err := m.holds.ReasonOf(ctx, s, ws)
	if err != nil || hold != "" {
		return gateResult{hold: hold}, err
	}
	onChannel := content.Channel()
	route, err := m.Route(ctx, s, onChannel, integrationID)
	if err != nil {
		return gateResult{}, err
	}
	return m.through(ctx, s, route, content)
}

// through runs the checks of a send of content through a resolved Send route, after the Workspace
// freeze: the route's own hold, then its adapter's (email: a verified Sending domain for the
// effective From address). A hold keeps the route, and an adapter's the From it stopped at, for a
// caller that names them (the Path preview).
func (m *Module) through(ctx context.Context, s *scoped.Scoped, route Route, content Content) (gateResult, error) {
	if route.Held() {
		return gateResult{hold: route.Hold, route: route}, nil
	}
	as, hold, err := route.Sender.prepare(ctx, s, content)
	return gateResult{hold: hold, route: route, as: as}, err
}

func replayResult(msg *ent.OutboundMessage) Result {
	r := Result{MessageID: msg.ID, Replayed: true}
	switch msg.DeliveryState {
	case deliverystate.Sent:
		r.Outcome = Sent
	case deliverystate.Skipped:
		r.Outcome, r.SkippedReason = Skipped, lo.FromPtr(msg.SkippedReason)
	case deliverystate.Failed:
		r.Outcome, r.Failure = Failed, lo.FromPtr(msg.Failure)
	case deliverystate.Unconfirmed:
		r.Outcome = Unconfirmed
	case deliverystate.Pending:
		// A claim not settled has no outcome to replay; it reads as a failure as before.
		r.Outcome, r.Failure = Failed, lo.FromPtr(msg.Failure)
	}
	return r
}

// contactTag is the merge tag of one of a Contact's core fields, the name every send binds it as.
type contactTag string

const (
	tagEmail     contactTag = "email"
	tagFirstName contactTag = "first_name"
	tagLastName  contactTag = "last_name"
	tagCity      contactTag = "city"
	tagCountry   contactTag = "country"
	tagLocale    contactTag = "locale"
)

// Bindings builds the Liquid merge-tag context: the Contact's custom fields first, each under its
// key (fieldtags.Of), then its core fields (so a custom field can never shadow email/first_name/
// last_name/city/country/locale), then the Request's own variables, which win. Both win by the first
// name: with `event` bound, a custom field `event.plan` is not. The country is its English name,
// which reads in a sentence where a code would not.
func Bindings(c *ent.Contact, vars map[string]any) map[string]any {
	b := map[string]any{}
	if c != nil {
		b = fieldtags.Of(c.CustomFields)
		b[string(tagEmail)] = lo.FromPtr(c.Email)
		b[string(tagFirstName)] = lo.FromPtr(c.FirstName)
		b[string(tagLastName)] = lo.FromPtr(c.LastName)
		b[string(tagCity)] = lo.FromPtr(c.City)
		b[string(tagCountry)] = countryName(lo.FromPtr(c.Country))
		b[string(tagLocale)] = lo.FromPtr(c.Locale)
	}
	maps.Copy(b, vars)
	return b
}

// countryName is the English name of an ISO 3166-1 alpha-2 code ("Germany" for DE), the code
// itself when it names no region, and empty for none.
func countryName(code string) string {
	if code == "" {
		return ""
	}
	region, err := language.ParseRegion(code)
	if err != nil {
		return code
	}
	if name := display.English.Regions().Name(region); name != "" {
		return name
	}
	return code
}

// EventVariables are the merge tags of the Event a message or a call is about, under `event`: its
// action and its properties. A Rule's http Action binds the Event the Rule fired on, an
// Automation's steps the Event their Enrollment began on (#752), so both are written alike. An
// empty action and nil properties still bind `event`, so every `event.*` tag renders empty and a
// Contact's custom field named `event` never stands in for it.
func EventVariables(action string, properties map[string]any) map[string]any {
	return map[string]any{"event": map[string]any{"action": action, "properties": properties}}
}

// AwaitedEvent is the copy an Enrollment keeps of the Event one of its Wait for event Steps arrived
// on (ADR 0136): its action and its properties.
type AwaitedEvent struct {
	Action     string
	Properties map[string]any
}

// KeptResponse is the response an Enrollment keeps of one of its HTTP steps (ADR 0161): its status
// code and the JSON object it carried, nil when the body was dropped.
type KeptResponse struct {
	Status int
	Body   map[string]any
}

// Kept is what an Enrollment received on its way and keeps for its later Steps, by the name of the
// Step that received each: the Events its Wait for event Steps arrived on (ADR 0136) and the
// responses of its HTTP steps (ADR 0161).
type Kept struct {
	Awaited map[string]AwaitedEvent
	HTTP    map[string]KeptResponse
}

// EnrollmentVariables are the merge tags an Automation's steps bind besides the Contact's: `event`,
// the copy of the Event the Enrollment began on (#752: its action and properties), empty when no
// Event began it;
// `awaited`, the copies of the Events its Wait for event Steps arrived on, by each Step's name (ADR
// 0136), as `event` is: `awaited.<name>.action` and `awaited.<name>.properties.<key>`; and `http`,
// the responses its HTTP steps kept, by each Step's name (ADR 0161): `http.<name>.status` and
// `http.<name>.body.<key>`, the body empty when it was dropped. A name with nothing kept is absent,
// and `awaited` and `http` are bound even when they hold none, so every such tag then renders empty
// and a Contact's custom field named `awaited` or `http` never stands in for it.
func EnrollmentVariables(eventAction string, eventProperties map[string]any, kept Kept) map[string]any {
	awaited := make(map[string]any, len(kept.Awaited))
	for name, a := range kept.Awaited {
		awaited[name] = EventVariables(a.Action, a.Properties)["event"]
	}
	responses := make(map[string]any, len(kept.HTTP))
	for name, r := range kept.HTTP {
		body := r.Body
		if body == nil {
			body = map[string]any{}
		}
		responses[name] = map[string]any{"status": r.Status, "body": body}
	}
	vars := EventVariables(eventAction, eventProperties)
	vars["awaited"] = awaited
	vars["http"] = responses
	return vars
}

// recordSent marks the claim Sent and publishes the Channel's sent Event in one transaction, so
// the send fact reaches the Event log iff the message is recorded as sent. The provider call
// precedes this transaction, so delivery to the provider is at-least-once; the idempotency key and
// the Event DedupID make a retry safe.
func (call *send) recordSent(ctx context.Context, s *scoped.Scoped, msg *ent.OutboundMessage, first accepted, subject string) (Result, error) {
	now := call.m.now()
	req, dest, receipt := call.req, first.to.dest, first.receipt
	integ := first.integration
	err := call.m.bus.WithinScopedTx(ctx, s, func(ts *scoped.Scoped) error {
		current, err := ts.OutboundMessage().Query().Where(ownsClaim(msg)...).
			Select(outboundmessage.FieldContactID, outboundmessage.FieldDestination).ForUpdate().Only(ctx)
		if ent.IsNotFound(err) {
			return ErrInProgress
		}
		if err != nil {
			return err
		}
		// Erasure can anonymize a pending message while the provider is accepting it.
		// A live claim has a Destination, or a Contact whose Bindings supply it.
		if current.ContactID == nil && current.Destination == "" {
			dest, subject = "", ""
			req.Contact = nil
			switch req.Channel() {
			case channels.SMS:
				receipt.MessageID = ""
			case channels.Email, channels.Telegram, channels.WhatsApp:
				// Only the SMS delivery report resolves its erased number through the provider ID.
			}
		}
		// A lost fence: our claim was taken over while the provider call ran (we outlived
		// the lease). The taker owns the record; rolling back keeps it, and its
		// sent Event, the only ones.
		if err := moveOrStale(ctx, ts, msg, deliverystate.Sent, func(upd *scoped.OutboundMessageScopedUpdate) {
			upd.SetSentAt(now)
			// A Channel of Bindings had no Destination at the claim: it is the first that accepted.
			if dest != "" {
				upd.SetDestination(dest)
			}
			if subject != "" {
				upd.SetSubject(subject)
			}
			upd.SetIntegrationID(integ.ID)
			if integ.Edges.Connection != nil {
				upd.SetAcceptedConnectionID(integ.Edges.Connection.ID).
					SetAcceptedConnectionManaged(integ.Edges.Connection.Managed)
			}
			if receipt.MessageID != "" {
				upd.SetProviderMessageID(receipt.MessageID)
			}
			if call.g.captured() {
				upd.SetCaptured(true)
			}
		}); err != nil {
			return err
		}
		if err := call.m.publishOutcome(ctx, ts, msg.ID, systemevent.MessageSent, "", req.contactEmail()); err != nil {
			return err
		}
		return call.m.publishConfirmedDelivery(ctx, ts, sentFact{
			observedAt: now, workspaceID: s.WorkspaceID(), req: req, messageID: msg.ID,
			contactID: lo.FromPtr(current.ContactID), dest: dest, as: call.g.as, receipt: receipt, captured: call.g.captured(),
		})
	})
	if err != nil {
		return Result{}, err
	}
	return Result{Outcome: Sent, MessageID: msg.ID}, nil
}

// recordOptedOut records that the person at target stopped at the provider, which refused the send
// for it: the Channel's opt-out (channel.optedOut), in a transaction of its own that also frees the
// message's place at it.
func (call *send) recordOptedOut(ctx context.Context, s *scoped.Scoped, msg *ent.OutboundMessage, t target, integrationID int64) error {
	return call.m.freePlace(ctx, s, msg.ID, t, func(ts *scoped.Scoped) error {
		return call.ch.optedOut(ctx, ts, integrationID, stopObservation{msg: msg, to: t, at: call.m.now()})
	})
}
