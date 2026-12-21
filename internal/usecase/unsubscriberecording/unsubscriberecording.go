// Package unsubscriberecording records an Unsubscribe by a link or by hand together with what
// needs a context above contacts: the Enrollment a Telegram Automation link exits, and the message
// a link opt-out is attributed to. The opt-out's contacts effects are the Channel stops'
// (channelstop). Attribution to a received Broadcast message follows through the internal event's
// anonymous consumer (ADR 0115), independently of that safety transaction.
package unsubscriberecording

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/channelstop"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactconsent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactlock"
	"github.com/getsphericon/sphericon/internal/domain/contacts/topics"
	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/preferenceactions"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

// UseCase records Unsubscribes. Every call receives the Workspace-scoped client (ADR 0017) built
// by the entry point; the use case opens the transaction the modules it calls join.
type UseCase struct {
	bus         *events.Bus
	out         *outboundmessages.Module
	automations *automations.Module
	unsubs      *unsubscribes.Module
	stops       *channelstop.Module
	consent     *contactconsent.Module
	actions     *preferenceactions.Module
	topics      *topics.Module
	locks       *contactlock.Module
	tracker     *messagetoken.Tracker
	workspaces  *workspaces.Module
	now         func() time.Time
}

// New builds opt-out recording and the Preference page with their scoped operations.
func New(bus *events.Bus, out *outboundmessages.Module, enrollments *automations.Module, unsubs *unsubscribes.Module,
	stops *channelstop.Module, consent *contactconsent.Module, topicsModule *topics.Module, actions *preferenceactions.Module,
	tracker *messagetoken.Tracker, spaces *workspaces.Module, now func() time.Time,
) *UseCase {
	return &UseCase{
		bus: bus, out: out, automations: enrollments, unsubs: unsubs, stops: stops, consent: consent, topics: topicsModule,
		actions: actions, locks: contactlock.New(), tracker: tracker, workspaces: spaces, now: now,
	}
}

// RecordLink writes a per-(channel, destination, sending source) opt-out
// (ADR 0001) from a signed token — no contact-row lookup, so the opt-out records
// even if the contact was deleted between send and click (the point of
// destination-keying). The default in-email link is scoped to its sending source;
// "everything" is the deliberate escalation. The opt-out, any Telegram link exit, published facts
// and durable work for anonymous attribution live in one
// transaction gated on the existence check, so a repeated POST (mailbox retry or a
// double click) is a complete no-op and concurrent POSTs are counted exactly once. s is the scope
// of the token's Workspace, which the entry point builds from it; the writes go through it as the
// ingest actor (never audited), since no membership or API token stands behind them.
func (u *UseCase) RecordLink(ctx context.Context, s *ent.Scoped, target linktarget.Unsubscribe) error {
	return u.record(ctx, s, target, stop{via: events.UnsubscribedByLink, at: u.now()})
}

// RecordOneClick is RecordLink for a mailbox provider's one-click request on an email's
// `List-Unsubscribe` link (RFC 8058): the same effects, the opt-out made `one_click`. A token of
// another Channel, which no `List-Unsubscribe` header carries, records as its link does.
func (u *UseCase) RecordOneClick(ctx context.Context, s *ent.Scoped, target linktarget.Unsubscribe) error {
	return u.record(ctx, s, target, stop{via: events.UnsubscribedByOneClick, at: u.now()})
}

// RecordUnsubOneClick records a mailbox provider's one-click request, ignoring inert links.
func (u *UseCase) RecordUnsubOneClick(ctx context.Context, s *ent.Scoped, link messagetoken.UnsubLink) error {
	if link.Inert {
		return nil
	}
	return u.RecordOneClick(ctx, s, link.Target())
}

// stop is how and when an opt-out recorded through the link's effects was made: by the link, by a
// one-click request or by hand through the API, now.
type stop struct {
	// via is one of events.UnsubscribedBy*, which an email opt-out's row and email.unsubscribed
	// carry; a Telegram or SMS link records `link` whatever it says.
	via string
	at  time.Time
	// byHand is an opt-out made by another route than a link: it names the Contact whose address
	// it is, and no message (channelstop.StopEmailByHand).
	byHand       bool
	page         bool
	originSource sendingsource.Source
}

// record is RecordLink for an opt-out made as st says.
func (u *UseCase) record(ctx context.Context, s *ent.Scoped, target linktarget.Unsubscribe, st stop) error {
	// A link signed with no destination records nothing; any other is the owner's to normalize.
	if strings.TrimSpace(target.Destination) == "" {
		return nil
	}
	dest, err := unsubscribes.Destination(target.Channel, target.Destination)
	switch {
	case errors.Is(err, unsubscribes.ErrDestinationInvalid) && target.Channel == channels.Email:
		// The link was signed with it: an email string that is no address is a fault, not a refusal.
		return emailaddress.ErrInvalid
	case err != nil:
		return err
	}
	target.Destination = dest
	if target.WorkspaceID == 0 || target.Source.IsZero() || target.Channel == "" {
		return nil
	}
	// The Workspace comes from the sealed unsubscribe token (no membership or api
	// token here), so this is a scope source outside the site/external/job list.
	return u.bus.WithinScopedTx(ctx, events.Ingest(s), func(sc *ent.Scoped, pub events.Publisher) error {
		erased, err := workspaces.NewErasures().Erased(ctx, sc)
		if err != nil || erased {
			return err
		}
		if st.page {
			target.ContactID, err = u.unsubs.PreferenceContact(ctx, sc, target)
			if err != nil {
				return err
			}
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

// stopEmail records the Channel stop and publishes the attribution and email.unsubscribed
// in the same transaction.
func (u *UseCase) stopEmail(ctx context.Context, sc *ent.Scoped, pub events.Publisher, target linktarget.Unsubscribe, st stop) error {
	var stopped channelstop.EmailStopped
	var err error
	if st.byHand {
		stopped, err = u.stops.StopEmailByHand(ctx, sc, channelstop.HandStop{
			Destination: target.Destination, Source: target.Source, Via: st.via, At: st.at,
		})
	} else {
		var address emailaddress.Address
		if address, err = emailaddress.Parse(target.Destination); err != nil {
			return err
		}
		// A message's link under a Topic names the Topic, not its Automation, which the Event and the
		// Automation's report still carry (ADR 0276): it is read from the message. An Automation's own
		// source names it already.
		var origin outboundmessages.Origin
		if _, ofAutomation := target.Source.AutomationID(); !ofAutomation && target.OutboundMessageID != 0 {
			if origin, err = u.out.FindOrigin(ctx, sc, target.OutboundMessageID); err != nil {
				return err
			}
		}
		stopped, err = u.stops.StopEmail(ctx, sc, channelstop.EmailStop{
			Destination: address, Source: target.Source, Via: st.via, At: st.at, ContactID: target.ContactID,
			BroadcastID: target.BroadcastID, OutboundMessageID: target.OutboundMessageID, AutomationID: origin.AutomationID,
		})
	}
	if err != nil || !stopped.Recorded() {
		return err
	}
	if err := publishAttribution(ctx, pub, target, st.at); err != nil {
		return err
	}
	return u.stops.PublishEmailStop(ctx, sc, stopped)
}

// stopTelegram records the opt-out of a Telegram link with the Channel stops' Telegram effects (the
// row and telegram.unsubscribed say `link`, and the Event names the bot the message went out
// through) and adds the exit and attribution before the telegram.unsubscribed
// of every Contact the user is Bound to, in the transaction sc is bound to.
func (u *UseCase) stopTelegram(ctx context.Context, sc *ent.Scoped, pub events.Publisher, target linktarget.Unsubscribe, st stop) error {
	var origin outboundmessages.Origin
	if target.OutboundMessageID != 0 {
		var err error
		if origin, err = u.out.FindOrigin(ctx, sc, target.OutboundMessageID); err != nil {
			return err
		}
	}
	automationID := origin.AutomationID
	if !origin.Found {
		automationID, _ = st.originSource.AutomationID()
		if !st.page {
			automationID, _ = target.Source.AutomationID()
		}
	}
	stopped, err := u.stops.StopTelegramByLink(ctx, sc, channelstop.TelegramLinkStop{
		Destination: target.Destination, Source: target.Source, At: st.at, IntegrationID: origin.IntegrationID,
		ContactID: target.ContactID, BroadcastID: target.BroadcastID, AutomationID: automationID, OutboundMessageID: target.OutboundMessageID,
	})
	if err != nil || !stopped.Recorded() {
		return err
	}
	if automationID, isAutomation := target.Source.AutomationID(); isAutomation && stopped.ContactID() != 0 {
		if _, err := u.automations.ExitOnTelegramLink(ctx, sc, automationID, stopped.ContactID()); err != nil {
			return err
		}
	}
	if err := publishAttribution(ctx, pub, target, st.at); err != nil {
		return err
	}
	return u.stops.PublishTelegramStop(ctx, sc, stopped)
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
	stop := &sendingevents.SmsStopObserved{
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
	return pub.Publish(ctx, &contactevents.MessageUnsubscribed{WorkspaceID: target.WorkspaceID, OutboundMessageID: target.OutboundMessageID, ObservedAt: at})
}
