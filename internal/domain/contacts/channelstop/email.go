package channelstop

import (
	"context"
	"fmt"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/channelstop/internal/automationstop"
	"github.com/getsphericon/sphericon/internal/domain/contacts/confirmations"
	"github.com/getsphericon/sphericon/internal/domain/contacts/consentstamps"
	"github.com/getsphericon/sphericon/internal/domain/contacts/stateless/consentorder"
	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

// EmailStop is an opt-out of an email address from a sending source, with the ids of the link it
// was made by for email.unsubscribed to carry: the Contact, the Broadcast and the Outbound message
// the link names, and the Automation of that message. An opt-out made by hand or brought by an import
// names the Contact whose address it is, if any, and nothing else. The Topic email.unsubscribed names
// is the source's, and so is its Automation when the opt-out names none of its own.
type EmailStop struct {
	// Destination is the address, parsed into its Email case.
	Destination emailaddress.Address
	Source      sendingsource.Source
	// Via is how the person opted out: one of events.UnsubscribedBy*, which the opt-out's row and
	// email.unsubscribed both carry.
	Via string
	// At is when the person opted out (ADR 0154).
	At                                        time.Time
	ContactID, BroadcastID, OutboundMessageID int64
	// AutomationID is the Automation the message whose link was used was sent by, 0 for none: under a
	// Topic source the Source does not name it, and the Automation's report still counts the opt-out
	// (ADR 0276). Zero for an opt-out of an Automation's source falls back to the source's own.
	AutomationID int64
}

// EmailStopped is what StopEmail recorded: whether it wrote a new opt-out, and the
// email.unsubscribed that a new one owes, which PublishEmailStop publishes once the caller has added
// its own effects of the opt-out.
type EmailStopped struct {
	stop     EmailStop
	recorded bool
}

// Recorded reports whether the stop wrote a new opt-out. An address opted out of the source
// already, and an opt-out older than the address's opt-out state, did not.
func (d EmailStopped) Recorded() bool { return d.recorded }

// ContactID is the Contact the opt-out names, 0 for none.
func (d EmailStopped) ContactID() int64 { return d.stop.ContactID }

// StopEmail records an email opt-out with its contacts effects but email.unsubscribed: the
// opt-out; and on `everything` the address's Confirmation withdrawn, so stale consent never
// reactivates (ADR 0013), while the email.confirmed Event stays as proof and a narrower
// opt-out touches no Confirmation. It reports whether it wrote a new opt-out, and PublishEmailStop
// then records email.unsubscribed with how and when it was made, after the caller's own effects.
// An address opted out of the source already changes nothing, so a repeated click records nothing
// twice. An opt-out older than the address's opt-out state (a later return stands, ADR 0154)
// changes nothing and is recorded as contact.consent_superseded for the Contact holding the address. Run it
// inside the bus transaction s is bound to.
func (m *Module) StopEmail(ctx context.Context, s *scoped.Scoped, st EmailStop) (EmailStopped, error) {
	via, err := viaOf(st.Via)
	if err != nil {
		return EmailStopped{}, err
	}
	change, err := m.unsubs.Add(ctx, s, unsubscribes.OptOut{
		Channel: channels.Email, Destination: st.Destination.String(), Source: st.Source, ContactID: st.ContactID,
		Via: via, At: consentorder.At(st.At),
	})
	if err != nil {
		return EmailStopped{}, err
	}
	if change.Superseded {
		return EmailStopped{}, m.superseded.Publish(ctx, s, consentstamps.Everything(channels.Email, st.Destination.String()), contactevents.ConsentSuperseded{
			Observation: events.ObservationStop, Via: st.Via, ObservedAt: st.At,
		})
	}
	if change.ID == 0 {
		return EmailStopped{}, nil
	}
	if st.Source == sendingsource.Everything() {
		withdrawal := confirmations.WithdrawInput{Channel: channels.Email, Destination: st.Destination.String(), At: consentorder.At(st.At)}
		if err := m.confirmations.Withdraw(ctx, s, withdrawal); err != nil {
			return EmailStopped{}, err
		}
	}
	st.ContactID = change.ContactID
	return EmailStopped{stop: st, recorded: true}, nil
}

// PublishEmailStop records email.unsubscribed for an opt-out StopEmail wrote, with how and when it
// was made, the ids it names and the Automation of an Automation's source; one that wrote nothing
// records nothing. Run it inside the bus transaction of the stop.
func (m *Module) PublishEmailStop(ctx context.Context, s *scoped.Scoped, d EmailStopped) error {
	if !d.recorded {
		return nil
	}
	st := d.stop
	automationID := st.AutomationID
	if automationID == 0 {
		automationID, _ = st.Source.AutomationID()
	}
	topicID, _ := st.Source.TopicID()
	return m.bus.PublishIn(ctx, s, &contactevents.EmailUnsubscribed{
		WorkspaceID: s.WorkspaceID(), ContactID: st.ContactID,
		Email: st.Destination.String(), BroadcastID: st.BroadcastID, SendingSource: st.Source.Kind(), AutomationID: automationID, TopicID: topicID,
		OutboundMessageID: st.OutboundMessageID, Via: st.Via, ObservedAt: st.At,
	})
}

// stopEmailByHand is StopEmail for an email opt-out that reached the Workspace by another route
// than a link in a message (by hand or brought by an import): of the address in, attributed to the
// Contact whose address it is, if any, and to no message. The zero time is now. Run it inside the
// bus transaction s is bound to, and PublishEmailStop after it.
func (m *Module) stopEmailByHand(ctx context.Context, s *scoped.Scoped, in HandStop) (EmailStopped, error) {
	dest, err := unsubscribes.EmailDestination(in.Destination)
	if err != nil {
		return EmailStopped{}, err
	}
	st := EmailStop{Destination: dest, Source: in.Source, Via: in.Via, At: in.occurredAt(m.now)}
	if st.ContactID, err = s.Contact().Query().Where(contact.EmailEQ(dest)).FirstID(ctx); err != nil && !ent.IsNotFound(err) {
		return EmailStopped{}, fmt.Errorf("find the address's contact: %w", err)
	}
	return m.StopEmail(ctx, s, st)
}

// EmailUnsubscribe records an email opt-out that reached the Workspace by another route than a
// link in a message (stopEmailByHand), with the effects of the link's, in a transaction of its own
// and as the ingest actor, never audited, as the link's are: an opt-out of `everything`,
// `broadcasts` or a Topic. The unsubscribe use case validates an Automation source before
// recording it. A Workspace being erased records nothing. It returns the opt-out, not found when none stands: one
// older than the address's return changes nothing (ADR 0154). Idempotent.
func (m *Module) EmailUnsubscribe(ctx context.Context, s *scoped.Scoped, in HandStop) (*ent.Unsubscribe, error) {
	dest, err := unsubscribes.EmailDestination(in.Destination)
	if err != nil {
		return nil, err
	}
	if err := m.recordOrdinaryEmailStop(ctx, s, in); err != nil {
		return nil, err
	}
	return m.unsubs.Get(ctx, s, unsubscribes.Key{Channel: channels.Email, Destination: dest.String(), Source: in.Source})
}

// RecordEmailByHand records an email opt-out from the source allowed by EmailUnsubscribe, at the
// Instance's current time. It does not read the row back.
func (m *Module) RecordEmailByHand(ctx context.Context, s *scoped.Scoped, in HandStop) error {
	in.At = m.now()
	return m.recordOrdinaryEmailStop(ctx, s, in)
}

// EmailUnsubscribeIn is EmailUnsubscribe inside the bus transaction ts is bound to, for a caller that
// writes the Contact in the same transaction: one of its own would wait for the rows ts holds. It
// does not read the row back.
func (m *Module) EmailUnsubscribeIn(ctx context.Context, ts *scoped.Scoped, in HandStop) error {
	if err := m.checkOrdinaryEmailStop(ctx, ts, in); err != nil {
		return err
	}
	return m.recordEmailHandIn(ctx, events.Ingest(ts), in)
}

// UnsubscribedInStoreIn is EmailUnsubscribeIn for what the store (a Provider and its account) says
// of the address. A zero in.At is a store that says no time: it opts out only if the store did not
// say so the last time (ADR 0384).
func (m *Module) UnsubscribedInStoreIn(ctx context.Context, ts *scoped.Scoped, in HandStop, store string) error {
	key, erased, err := m.storeKey(ctx, ts, in.Destination)
	if err != nil || erased {
		return err
	}
	repeat, err := m.stamps.StoreRefused(ctx, ts, key, store)
	if err != nil || repeat && in.At.IsZero() {
		return err
	}
	return m.EmailUnsubscribeIn(ctx, ts, in)
}

// NotRefusedInStoreIn keeps that the store does not say the address refuses, so its next refusal
// counts. Many stores never say that a person is subscribed. It changes no consent. Run it inside the bus transaction ts is bound to.
func (m *Module) NotRefusedInStoreIn(ctx context.Context, ts *scoped.Scoped, destination, store string) error {
	key, erased, err := m.storeKey(ctx, ts, destination)
	if err != nil || erased {
		return err
	}
	return m.stamps.StoreNotRefused(ctx, ts, key, store)
}

// storeKey is the stamp that keeps what stores say of destination, and whether the Workspace is
// being erased, which records nothing.
func (m *Module) storeKey(ctx context.Context, ts *scoped.Scoped, destination string) (consentstamps.Key, bool, error) {
	dest, err := unsubscribes.EmailDestination(destination)
	if err != nil {
		return consentstamps.Key{}, false, err
	}
	erased, err := workspaces.NewErasures().Erased(ctx, ts)
	return consentstamps.Everything(channels.Email, dest.String()), erased, err
}

func (m *Module) recordOrdinaryEmailStop(ctx context.Context, s *scoped.Scoped, in HandStop) error {
	if err := m.checkOrdinaryEmailStop(ctx, s, in); err != nil {
		return err
	}
	return m.recordEmailHand(ctx, s, in)
}

// checkOrdinaryEmailStop refuses a source EmailUnsubscribe does not take and an unknown Topic.
func (m *Module) checkOrdinaryEmailStop(ctx context.Context, s *scoped.Scoped, in HandStop) error {
	if !AcceptsHand(channels.Email, in.Source, in.Via) {
		return fmt.Errorf("channelstop: an email opt-out by another route is of everything, broadcasts or a topic, not %q", in.Source.String())
	}
	return m.RequireHandTopic(ctx, s, in.Source)
}

// ErrUnknownTopic refuses a Topic's source that names no Topic of this Workspace.
var ErrUnknownTopic = validation.RefuseField(fieldname.SendingSource, "consent: unknown topic in sendingSource", i18n.ErrorsSendingSourceTopicUnknown)

// RequireHandTopic checks that a Topic source belongs to the Workspace. An archived Topic still
// accepts an opt-out.
func (m *Module) RequireHandTopic(ctx context.Context, s *scoped.Scoped, source sendingsource.Source) error {
	topicID, isTopic := source.TopicID()
	if !isTopic {
		return nil
	}
	found, err := m.topics.ByIDs(ctx, s, []int64{topicID})
	if err != nil {
		return err
	}
	if _, ok := found[topicID]; !ok {
		return ErrUnknownTopic
	}
	return nil
}

// RecordAutomationEmailByHand records the checked Automation's email opt-out. Only the unchecked
// subpackage can supply a checked Automation source, after the use case validates it.
func (m *Module) RecordAutomationEmailByHand(ctx context.Context, s *scoped.Scoped, in HandStop, checked automationstop.Checked) error {
	in.Source = checked.SourceFor(in.Source)
	if err := validation.RequireSendingSource(in.Source); err != nil {
		return err
	}
	in.At = m.now()
	return m.recordEmailHand(ctx, s, in)
}

func (m *Module) recordEmailHand(ctx context.Context, s *scoped.Scoped, in HandStop) error {
	return m.bus.WithinScopedTx(ctx, events.Ingest(s), func(ts *scoped.Scoped) error {
		return m.recordEmailHandIn(ctx, ts, in)
	})
}

// recordEmailHandIn is recordEmailHand inside the bus transaction ts is bound to.
func (m *Module) recordEmailHandIn(ctx context.Context, ts *scoped.Scoped, in HandStop) error {
	erased, err := workspaces.NewErasures().Erased(ctx, ts)
	if err != nil || erased {
		return err
	}
	stopped, err := m.stopEmailByHand(ctx, ts, in)
	if err != nil {
		return err
	}
	return m.PublishEmailStop(ctx, ts, stopped)
}
