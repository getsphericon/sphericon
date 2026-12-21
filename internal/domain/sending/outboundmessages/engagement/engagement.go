// Package engagement records an open or a click of an Outbound message (ADR 0053, ADR 0111): it
// resolves the token of the hit, checks that the message is tracked and that its Destination still
// consents to being tracked (ADR 0120), judges whether a machine made it, and publishes the Event in
// the transaction of that check. The message's report stamp follows the Event through its consumer
// (ADR 0113).
//
// It is the part of outboundmessages that holds the raw client: an open or a click token names an
// Outbound message, and a short link's token a tracked link, before any scope exists, so the
// Workspace is read off that row (docs/architecture/workspace-scoping.md, Workspace scoping). The
// message's Contact is read through its owner, contacts, in that Workspace's scope.
package engagement

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/trackedlink"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/contacts/engagementtracking"
	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/privaterelayranges"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// ErrInvalidToken means the token of an open or a click does not decode.
var ErrInvalidToken = errors.New("engagement: invalid token")

// ErrNotFound means the token names no message or link here: an unknown short link, or one of
// another Workspace than the Tracking host the hit came in on (ADR 0038).
var ErrNotFound = errors.New("engagement: not found")

// Hit is one request to a tracked link.
type Hit struct {
	// UserAgent and Address judge whether a machine made the hit (ADR 0053); neither is kept.
	UserAgent, Address string
	// Host is the Workspace whose Tracking host the hit came in on, 0 on the Instance's own host
	// (ADR 0038).
	Host int64
	// MayRecord is asked once the hit is about to be recorded, and is false while the client
	// address has spent its tracking budget (ADR 0025): the hit is answered all the same and
	// recorded nowhere. It counts the hit against that budget, so a hit that would record nothing
	// anyway (a bad token, another Workspace's link, a Test send's) does not ask it.
	MayRecord func() bool
}

// Recorder resolves tracking links and records opens and clicks of Outbound messages.
type Recorder struct {
	client    *ent.Unscoped
	tracker   *messagetoken.Tracker
	recording *Recording
}

func New(client *ent.Unscoped, tracker *messagetoken.Tracker, recording *Recording) *Recorder {
	return &Recorder{client: client, tracker: tracker, recording: recording}
}

// Recording checks tracking eligibility and publishes engagement events.
type Recording struct {
	client   *ent.Unscoped
	bus      *events.Bus
	contacts *contacts.Module
	consents *engagementtracking.Module
	detector *privaterelayranges.Detector
	now      func() time.Time
}

// NewRecording builds the engagement event recording. people reads the Contact a message went to and consents whether its
// Destination is tracked; now is the Instance clock a hit is observed at.
func NewRecording(client *ent.Unscoped, bus *events.Bus, people *contacts.Module, consents *engagementtracking.Module, detector *privaterelayranges.Detector, now func() time.Time) *Recording {
	return &Recording{client: client, bus: bus, contacts: people, consents: consents, detector: detector, now: now}
}

// Open records an open of the message the token names. Every open is an Event of its own: a
// repeated open is a real engagement, and the message's stamp counts it once.
func (r *Recorder) Open(ctx context.Context, token string, hit Hit) error {
	open, err := r.tracker.ReadOpen(token)
	if err != nil {
		return ErrInvalidToken
	}
	if open.Inert {
		// A Test send's or a Preview's pixel (ADR 0256) names no message: nothing to record.
		return r.inertHost(open.Message.WorkspaceID, hit)
	}
	m := open.Message
	_, _, err = r.recording.record(ctx, m, hit, privaterelayranges.AnOpen, func(e engaged, machine bool, at time.Time) events.DomainEvent {
		return e.engagement(systemevent.EmailOpened, "", machine, at)
	})
	return err
}

// Click records a click on the link the token signs and returns that link, with the recipient's
// Link identity token when the click was recorded (withLinkIdentity).
func (r *Recorder) Click(ctx context.Context, token string, hit Hit) (string, error) {
	click, err := r.tracker.ReadClick(token)
	if err != nil {
		return "", ErrInvalidToken
	}
	if click.Inert {
		// A Test send's or a Preview's link (ADR 0256) names no message: it redirects, nothing recorded.
		return click.Destination, r.inertHost(click.Message.WorkspaceID, hit)
	}
	return r.click(ctx, click.Message, click.Destination, hit)
}

// inertHost is ErrNotFound for an inert token's hit on a Tracking host of another Workspace (ADR
// 0038), as a live token's is.
func (r *Recorder) inertHost(workspaceID int64, hit Hit) error {
	if !linktarget.OnHost(hit.Host, workspaceID) {
		return ErrNotFound
	}
	return nil
}

// ShortLink records a click on the short tracked link of a Telegram message or an SMS (ADR 0083)
// and returns the URL stored with its token, whatever the message's age (ADR 0215). A Test send's
// link has no message: it records nothing. A link that is not there (it never existed, or an
// Erasure deleted it with its URL) is ErrNotFound.
func (r *Recorder) ShortLink(ctx context.Context, token string, hit Hit) (string, error) {
	link, err := r.client.TrackedLink.Query().Where(trackedlink.Token(token)).Only(ctx)
	switch {
	case ent.IsNotFound(err):
		return "", ErrNotFound
	case err != nil:
		return "", err
	case !linktarget.OnHost(hit.Host, link.WorkspaceID):
		return "", ErrNotFound
	case link.OutboundMessageID == nil:
		return link.URL, nil
	}
	return r.click(ctx, messagetoken.Message{WorkspaceID: link.WorkspaceID, ID: *link.OutboundMessageID}, link.URL, hit)
}

// click records a click on dest in the message m names and returns dest, with the recipient's Link
// identity token when the click was recorded (withLinkIdentity).
func (r *Recorder) click(ctx context.Context, m messagetoken.Message, dest string, hit Hit) (string, error) {
	e, recorded, err := r.recording.record(ctx, m, hit, privaterelayranges.AClick, clickOn(dest))
	if err != nil || !recorded {
		return dest, err
	}
	return r.withLinkIdentity(ctx, e, dest), nil
}

// withLinkIdentity is dest with the Link identity token of the Contact the recorded click's message
// went to (ADR 0160), when its Workspace has turned them on and dest is one of its sites
// (messagetoken.Tracker.WithLinkIdentity); dest as it is for a message with no Contact or no send
// time. Whether a machine made the click does not matter: the tracker keeps a scanner out on the
// site. A read or a mint that fails leaves dest as it is, since a tracked link never refuses its
// recipient (ADR 0025).
func (r *Recorder) withLinkIdentity(ctx context.Context, e engaged, dest string) string {
	if e.contact == nil || e.msg.SentAt == nil {
		return dest
	}
	ws, err := r.client.Scoped(e.msg.WorkspaceID).Workspace(ctx)
	if err != nil {
		slog.ErrorContext(ctx, "engagement: reading the link identity settings failed", "message_id", e.msg.ID, "err", err)
		return dest
	}
	if !ws.LinkIdentityEnabled {
		return dest
	}
	id := messagetoken.LinkIdentity{WorkspaceID: e.msg.WorkspaceID, ContactID: e.contact.ID}
	link, err := r.tracker.WithLinkIdentity(dest, id, *e.msg.SentAt, ws.LinkIdentityHosts)
	if err != nil {
		slog.ErrorContext(ctx, "engagement: link identity token failed", "message_id", e.msg.ID, "err", err)
		return dest
	}
	return link
}

// record publishes the Event eventOf builds for a hit on the message m names. A hit on a Tracking
// host is refused as ErrNotFound unless m is that host's Workspace's (ADR 0038), which the signed
// token says without a read. Nothing is recorded, silently, for a message that is not tracked
// (outboundmessages.IsTracked) or whose Destination's effective consent is no longer to track (ADR
// 0120), and for one that is not there, whose Contact is gone (erased) or whose Destination was
// cleared; a read that fails for any other reason, or a failed publish, records nothing and is
// logged, since a tracked link never refuses its recipient (ADR 0025).
//
// recorded says whether the Event was published; e is then what the check read.
//
// The check and the publish are one transaction that holds the message's row FOR SHARE: a
// withdrawal of the message's tracking, which takes the row for its update, either waits for the
// Event to commit (and then removes it) or commits first, and the check sees it.
func (r *Recording) record(ctx context.Context, m messagetoken.Message, hit Hit, kind privaterelayranges.Kind, eventOf func(e engaged, machine bool, at time.Time) events.DomainEvent) (e engaged, recorded bool, err error) {
	if !linktarget.OnHost(hit.Host, m.WorkspaceID) {
		return engaged{}, false, ErrNotFound
	}
	if !hit.MayRecord() {
		return engaged{}, false, nil
	}
	// Judged before the transaction: the detector reads its ranges through a connection of its own.
	machine := r.detector.IsMachine(ctx, privaterelayranges.IsMachineInput{Kind: kind, UserAgent: hit.UserAgent, ClientAddr: hit.Address})
	err = r.bus.WithinScopedTx(ctx, r.client.Scoped(m.WorkspaceID), func(ts *ent.Scoped, pub events.Publisher) error {
		read, ok, err := r.engagedOf(ctx, ts, m.ID)
		if err != nil || !ok {
			return err
		}
		if err := pub.Publish(ctx, eventOf(read, machine, r.now())); err != nil {
			return err
		}
		e, recorded = read, true
		return nil
	})
	if err != nil {
		slog.ErrorContext(ctx, "engagement: recording failed", "message_id", m.ID, "err", err)
		return engaged{}, false, nil
	}
	return e, recorded, nil
}

// engaged is the Outbound message a hit names, with the Contact it went to when there is one. A
// Transactional send to an address with no Contact is kept by address. email is the message's own
// Destination on email, never the Contact's current address; a click on another Channel names the
// message's Destination too (sendingevents.LinkClick).
type engaged struct {
	msg     *ent.OutboundMessage
	contact *ent.Contact // nil: the message has no Contact
	email   string
}

// engagedOf reads the message id names, locked FOR SHARE in the transaction ts is bound to, and
// its Contact, and says whether a hit on it may be recorded: the message is there and tracked, it
// has a Destination whose effective consent is to track, and its Contact, when it has one, is
// still there. Not found anywhere is no failure.
func (r *Recording) engagedOf(ctx context.Context, ts *ent.Scoped, id int64) (engaged, bool, error) {
	msg, err := ts.OutboundMessage().Query().Where(outboundmessage.ID(id)).ForShare().Only(ctx)
	if ent.IsNotFound(err) {
		return engaged{}, false, nil
	}
	if err != nil {
		return engaged{}, false, fmt.Errorf("read the message: %w", err)
	}
	if !outboundmessages.IsTracked(msg) || msg.Destination == "" {
		return engaged{}, false, nil
	}
	// A message rendered once for several Destinations (a Telegram message to a Contact's chats) is
	// recorded only while every one of them consents.
	for _, dest := range lo.Uniq(append([]string{msg.Destination}, msg.Destinations...)) {
		consent, err := r.consents.Of(ctx, ts, msg.Channel, dest)
		if err != nil {
			return engaged{}, false, err
		}
		if consent.Effective != engagementtracking.Track {
			return engaged{}, false, nil
		}
	}
	e := engaged{msg: msg}
	switch msg.Channel {
	case channels.Email:
		e.email = msg.Destination
	case channels.SMS, channels.Telegram: // The message destination is not an email address.
	}
	if msg.ContactID == nil {
		return e, true, nil
	}
	c, err := r.contacts.Get(ctx, ts, *msg.ContactID)
	if errors.Is(err, contacts.ErrNotFound) {
		return engaged{}, false, nil
	}
	if err != nil {
		return engaged{}, false, fmt.Errorf("read the message's contact: %w", err)
	}
	e.contact = c
	return e, true, nil
}

func (e engaged) contactID() int64 {
	if e.contact == nil {
		return 0 // kept by address
	}
	return e.contact.ID
}

// source is what sent the message, as its Events name it: the Broadcast, or the Automation with the
// version and the Step id that sent it (ADR 0122); zero for neither. Every Channel's Event of a hit
// takes it from here.
type source struct {
	broadcastID, automationID int64
	step                      *automationstep.Sent
}

func (e engaged) source() source {
	return source{
		broadcastID: lo.FromPtr(e.msg.BroadcastID), automationID: lo.FromPtr(e.msg.AutomationID),
		step: outboundmessages.SentStep(e.msg),
	}
}

func (e engaged) engagement(action, dest string, machine bool, at time.Time) *sendingevents.EmailEngagement {
	from := e.source()
	return &sendingevents.EmailEngagement{
		ObservedAt: at, Action: action, WorkspaceID: e.msg.WorkspaceID, ContactID: e.contactID(),
		Email: e.email, BroadcastID: from.broadcastID, URL: dest,
		AutomationID: from.automationID, AutomationStep: from.step,
		OutboundMessageID: e.msg.ID,
		Machine:           machine,
	}
}

// clickOn builds the occurrence using the identity and sending context on the locked message.
func clickOn(dest string) func(e engaged, machine bool, at time.Time) events.DomainEvent {
	return func(e engaged, machine bool, at time.Time) events.DomainEvent {
		from := e.source()
		return &sendingevents.MessageClick{
			ObservedAt: at, Channel: e.msg.Channel, WorkspaceID: e.msg.WorkspaceID,
			ContactID: e.contactID(), Email: e.email, Destination: e.msg.Destination, URL: dest,
			IntegrationID: lo.FromPtr(e.msg.IntegrationID), OutboundMessageID: e.msg.ID,
			BroadcastID: from.broadcastID, AutomationID: from.automationID, AutomationStep: from.step,
			EnrollmentID: lo.FromPtr(e.msg.AutomationRunID), Machine: machine, Surface: outboundmessages.SurfaceOf(e.msg.Kind),
			SendingSource: lo.FromPtr(e.msg.SendingSource), SendingDomain: lo.FromPtr(e.msg.SendingDomain),
			ProviderMessageID: lo.FromPtr(e.msg.ProviderMessageID),
		}
	}
}
