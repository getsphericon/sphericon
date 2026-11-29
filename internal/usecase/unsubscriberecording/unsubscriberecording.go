// Package unsubscriberecording records an Unsubscribe by a link or by hand together with what
// needs a context above contacts: the Enrollment an opt-out of an Automation exits, and the message
// a link opt-out is attributed to. The opt-out's contacts effects are the Channel stops'
// (channelstop). Attribution to a received Broadcast message follows through the internal event's
// anonymous consumer (ADR 0115), independently of that safety transaction.
package unsubscriberecording

import (
	"context"
	"fmt"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/unsubscribe"
	"github.com/getsphericon/sphericon/internal/domain/contacts/channelstop"
	"github.com/getsphericon/sphericon/internal/domain/contacts/consentstamps"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactlock"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/channels"
	"github.com/getsphericon/sphericon/internal/kernel/emailcase"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
)

// UseCase records Unsubscribes. Every call receives the Workspace-scoped client (ADR 0017) built
// by the entry point; the use case opens the transaction the modules it calls join.
type UseCase struct {
	bus         *events.Bus
	out         *outboundmessages.Module
	automations *automations.Module
	unsubs      *unsubscribes.Module
	stops       *channelstop.Module
	now         func() time.Time
}

// New builds the unsubscribe use case over the bus, Outbound send, which reads the Broadcast or
// Automation a text came from, the Automations, whose Enrollment an unsubscribe from one exits,
// the opt-outs, which a Telegram link writes and every opt-out is read back from, the Channel stops,
// which record an opt-out on email, telegram and sms with its contacts effects, and the Instance
// clock.
func New(bus *events.Bus, out *outboundmessages.Module, enrollments *automations.Module, unsubs *unsubscribes.Module,
	stops *channelstop.Module, now func() time.Time,
) *UseCase {
	return &UseCase{bus: bus, out: out, automations: enrollments, unsubs: unsubs, stops: stops, now: now}
}

// RecordLink writes a per-(channel, destination, sending source) opt-out
// (ADR 0001) from a signed token — no contact-row lookup, so the opt-out records
// even if the contact was deleted between send and click (the point of
// destination-keying). The default in-email link is scoped to its sending source;
// "everything" is the deliberate escalation. The opt-out, automation exit, published facts
// and durable work for anonymous attribution live in one
// transaction gated on the existence check, so a repeated POST (mailbox retry or a
// double click) is a complete no-op and concurrent POSTs are counted exactly once. s is the scope
// of the token's Workspace, which the entry point builds from it; the writes go through it as the
// ingest actor (never audited), since no membership or API token stands behind them.
func (u *UseCase) RecordLink(ctx context.Context, s *ent.Scoped, target linktarget.Unsubscribe) error {
	return u.record(ctx, s, target, stop{via: events.UnsubscribedByLink, at: u.now()})
}

// stop is how and when an opt-out recorded through the link's effects was made: by the link or by
// hand through the API, now.
type stop struct {
	// via is one of events.UnsubscribedBy*, which email.unsubscribed carries.
	via string
	at  time.Time
	// byHand is an opt-out made by another route than a link: it names the Contact whose address
	// it is, and no message (channelstop.StopEmailByHand).
	byHand bool
}

// record is RecordLink for an opt-out made as st says.
func (u *UseCase) record(ctx context.Context, s *ent.Scoped, target linktarget.Unsubscribe, st stop) error {
	target.Destination = emailcase.Of(target.Destination)
	if target.Destination == "" || target.WorkspaceID == 0 || target.Source == "" || target.Channel == "" {
		return nil
	}
	// The Workspace comes from the signed unsubscribe token (no membership or api
	// token here), so this is a scope source outside the site/external/job list.
	return u.bus.WithinScopedTx(ctx, events.Ingest(s), func(sc *ent.Scoped, pub events.Publisher) error {
		ws, err := sc.Workspace(ctx)
		if err != nil || workspaces.DeletionStateOf(ws) == workspaces.StateErased {
			return err
		}
		switch target.Channel {
		case channels.SMS:
			return u.publishSMSStop(ctx, sc, pub, target, st.at)
		case channels.Email:
			return u.stopEmail(ctx, sc, pub, target, st)
		case channels.Telegram:
			return u.stopTelegram(ctx, sc, pub, target, st)
		}
		return fmt.Errorf("unsubscriberecording: unknown channel %q", target.Channel)
	})
}

// stopEmail records an email opt-out with the Channel stops' email effects and adds the effects
// above contacts (exitAndAttribute) before its email.unsubscribed, in the transaction sc is bound
// to.
func (u *UseCase) stopEmail(ctx context.Context, sc *ent.Scoped, pub events.Publisher, target linktarget.Unsubscribe, st stop) error {
	var stopped channelstop.EmailStopped
	var err error
	if st.byHand {
		stopped, err = u.stops.StopEmailByHand(ctx, sc, channelstop.HandStop{
			Destination: target.Destination, Source: target.Source, Via: st.via, At: st.at,
		})
	} else {
		stopped, err = u.stops.StopEmail(ctx, sc, channelstop.EmailStop{
			Destination: target.Destination, Source: target.Source, Via: st.via, At: st.at, ContactID: target.ContactID,
			BroadcastID: target.BroadcastID, OutboundMessageID: target.OutboundMessageID,
		})
	}
	if err != nil || !stopped.Recorded() {
		return err
	}
	target.ContactID = stopped.ContactID()
	if err := u.exitAndAttribute(ctx, sc, pub, target, st.at); err != nil {
		return err
	}
	return u.stops.PublishEmailStop(ctx, sc, stopped)
}

// stopTelegram records the opt-out of a Telegram link (on email the email.unsubscribed Event says
// how, on Telegram the row does), the effects above contacts and telegram.unsubscribed, in the
// transaction sc is bound to.
func (u *UseCase) stopTelegram(ctx context.Context, sc *ent.Scoped, pub events.Publisher, target linktarget.Unsubscribe, st stop) error {
	change, err := u.unsubs.Add(ctx, sc, unsubscribes.OptOut{
		Channel: channels.Telegram, Destination: target.Destination, Source: target.Source,
		ContactID: target.ContactID, At: consentstamps.At(st.at), Via: unsubscribe.ViaLink,
	})
	if err != nil {
		return err
	}
	if change.Superseded {
		return publishSuperseded(ctx, sc, pub, target, st)
	}
	if change.ID == 0 {
		return nil
	}
	target.ContactID = change.ContactID
	if err := u.exitAndAttribute(ctx, sc, pub, target, st.at); err != nil {
		return err
	}
	automationID, _ := eligibility.ParseAutomationSource(target.Source)
	return publishTelegramUnsubscribed(ctx, sc, pub, target, automationID, change.ID)
}

// exitAndAttribute adds to a new opt-out by a link the effects above contacts: an opt-out of an
// Automation exits its active Enrollment (two effects from one action), and one by a link in a
// message is attributed to it.
func (u *UseCase) exitAndAttribute(ctx context.Context, sc *ent.Scoped, pub events.Publisher, target linktarget.Unsubscribe, at time.Time) error {
	if automationID, isAutomation := eligibility.ParseAutomationSource(target.Source); isAutomation && target.ContactID != 0 {
		if _, err := u.automations.Exit(ctx, sc, automationID, target.ContactID); err != nil {
			return err
		}
	}
	return publishAttribution(ctx, pub, target, at)
}

// publishTelegramUnsubscribed records telegram.unsubscribed for the Contact a Telegram unsubscribe
// link was issued to (the opt-out itself is the row optOutID written above). A link with no
// Contact, or one whose Contact is gone, has nobody to name. The Event is keyed by the opt-out
// row, not the link: a `/start` lifts an opt-out of everything, and a later click on the same link
// is a new opt-out with a new Event, while its source id names neither the user nor the link.
func publishTelegramUnsubscribed(ctx context.Context, sc *ent.Scoped, pub events.Publisher, target linktarget.Unsubscribe, automationID, optOutID int64) error {
	if target.ContactID == 0 {
		return nil
	}
	c, err := sc.Contact().Get(ctx, target.ContactID)
	if ent.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	return pub.Publish(ctx, &events.TelegramUnsubscribed{
		WorkspaceID: target.WorkspaceID, ContactID: c.ID, Email: lo.FromPtr(c.Email), Via: events.UnsubscribedByLink,
		BroadcastID: target.BroadcastID, AutomationID: automationID,
		DedupID: fmt.Sprintf("opt-out:%d", optOutID),
	})
}

// publishSuperseded records an opt-out older than the opt-out state of its destination (a later
// return stands, ADR 0154) as contact.consent_superseded for the Contact the link was issued to:
// it changed nothing. A link with no Contact, or one whose Contact is gone, has nobody to name.
func publishSuperseded(ctx context.Context, sc *ent.Scoped, pub events.Publisher, target linktarget.Unsubscribe, st stop) error {
	if target.ContactID == 0 {
		return nil
	}
	c, err := contactlock.New().Reference(ctx, sc, contact.ID(target.ContactID))
	if ent.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	return pub.Publish(ctx, &events.ConsentSuperseded{
		WorkspaceID: target.WorkspaceID, ContactID: c.ID, Email: lo.FromPtr(c.Email), Channel: string(target.Channel),
		Observation: events.ObservationStop, Via: st.via, ObservedAt: st.at,
	})
}

// publishSMSStop reports the stop of the number whose text's link was followed; the opt-out and its
// effects are its subscriber's (ADR 0114). The link names the Contact the text was sent to and the
// text's Broadcast but not its Automation, since an SMS link is for everything, so the Broadcast and
// the Automation are read from the text.
func (u *UseCase) publishSMSStop(ctx context.Context, sc *ent.Scoped, pub events.Publisher, target linktarget.Unsubscribe, at time.Time) error {
	contactID, err := contactlock.New().Referenced(ctx, sc, target.ContactID)
	if err != nil {
		return err
	}
	stop := &events.SmsStopObserved{
		WorkspaceID: target.WorkspaceID, Phone: target.Destination, Via: events.UnsubscribedByLink,
		OutboundMessageID: target.OutboundMessageID, ContactID: contactID, ObservedAt: at,
	}
	if target.OutboundMessageID != 0 {
		origin, err := u.out.FindOrigin(ctx, sc, target.OutboundMessageID)
		if err != nil {
			return err
		}
		stop.BroadcastID, stop.AutomationID = origin.BroadcastID, origin.AutomationID
	}
	return pub.Publish(ctx, stop)
}

// publishAttribution records a real opt-out attributed to the message whose signed link was
// followed. The deferred accounting fact contains no personal data and outlives Contact Erasure.
func publishAttribution(ctx context.Context, pub events.Publisher, target linktarget.Unsubscribe, at time.Time) error {
	if target.OutboundMessageID == 0 {
		return nil
	}
	return pub.Publish(ctx, &events.MessageUnsubscribed{WorkspaceID: target.WorkspaceID, OutboundMessageID: target.OutboundMessageID, ObservedAt: at})
}
