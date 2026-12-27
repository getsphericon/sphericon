// Package unsubscriberecording records an Unsubscribe by a link or by hand together with what
// needs a context above contacts: the Enrollment a Telegram Automation link exits, and the message
// a link opt-out is attributed to. The opt-out's contacts effects are the Channel stops'
// (channelstop). Attribution to a received Broadcast message follows through the internal event's
// anonymous consumer (ADR 0115), independently of that safety transaction.
package unsubscriberecording

import (
	"context"
	"fmt"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/channelstop"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactlock"
	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

// Link records opt-outs from tracked messages, including one-click requests on a Tracking host.
type Link struct {
	bus         *events.Bus
	messages    *outboundmessages.Messages
	automations *automations.Module
	stops       *channelstop.Module
	tracker     *messagetoken.Tracker
	now         func() time.Time
}

// NewLink builds recording and host checks for a signed link.
func NewLink(bus *events.Bus, enrollments *automations.Module, stops *channelstop.Module, tracker *messagetoken.Tracker, now func() time.Time) *Link {
	return &Link{bus: bus, messages: outboundmessages.NewMessages(), automations: enrollments, stops: stops, tracker: tracker, now: now}
}

// record writes a per-(channel, destination, sending source) opt-out (ADR 0001) from a signed link,
// made the way via says, one of events.UnsubscribedBy*: an email opt-out's row and
// email.unsubscribed carry it, a Telegram, SMS or WhatsApp link records `link` whatever it says. The opt-out
// is the destination's, so it records even when no Contact holds it, and names the Contact that
// holds it now, not the one the message went to. The opt-out, any Telegram link exit, published
// facts and durable work for anonymous attribution live in one
// transaction gated on the existence check, so a repeated POST (mailbox retry or a
// double click) is a complete no-op and concurrent POSTs are counted exactly once. s is the scope
// of the token's Workspace, which the entry point builds from it; the writes go through it as the
// ingest actor (never audited), since no membership or API token stands behind them.
func (u *Link) record(ctx context.Context, s *ent.Scoped, target linktarget.Unsubscribe, via string) error {
	dest, err := unsubscribes.Destination(target.Channel, target.Destination)
	if err != nil {
		return err
	}
	target.Destination = dest
	at := u.now()
	// The Workspace comes from the sealed unsubscribe token (no membership or api
	// token here), so this is a scope source outside the site/external/job list.
	return u.bus.WithinScopedTx(ctx, events.Ingest(s), func(sc *ent.Scoped, pub events.Publisher) error {
		erased, err := workspaces.NewErasures().Erased(ctx, sc)
		if err != nil || erased {
			return err
		}
		target.ContactID, err = unsubscribes.NewPreferenceHolders().PreferenceContact(ctx, sc, target)
		if err != nil {
			return err
		}
		switch target.Channel {
		case channels.SMS:
			return u.publishSMSStop(ctx, sc, pub, target, at)
		case channels.Email:
			return u.stopEmail(ctx, sc, pub, target, via, at)
		case channels.Telegram:
			return u.stopTelegram(ctx, sc, pub, target, at)
		case channels.WhatsApp:
			return u.stopWhatsApp(ctx, sc, target, at)
		}
		return fmt.Errorf("unsubscriberecording: unknown channel %q", target.Channel)
	})
}

// stopEmail records the Channel stop and publishes the attribution and email.unsubscribed
// in the same transaction.
func (u *Link) stopEmail(ctx context.Context, sc *ent.Scoped, pub events.Publisher, target linktarget.Unsubscribe, via string, at time.Time) error {
	address, err := emailaddress.Parse(target.Destination)
	if err != nil {
		return err
	}
	// The message supplies the originating Automation for links scoped to a Topic (ADR 0276).
	var origin outboundmessages.Origin
	if _, ofAutomation := target.Source.AutomationID(); !ofAutomation && target.OutboundMessageID != 0 {
		origin, err = u.messages.FindOrigin(ctx, sc, target.OutboundMessageID)
		if err != nil {
			return err
		}
	}
	stopped, err := u.stops.StopEmail(ctx, sc, channelstop.EmailStop{
		Destination: address, Source: target.Source, Via: via, At: at, ContactID: target.ContactID,
		BroadcastID: target.BroadcastID, OutboundMessageID: target.OutboundMessageID, AutomationID: origin.AutomationID,
	})
	if err != nil || !stopped.Recorded() {
		return err
	}
	if err := publishAttribution(ctx, pub, target, at); err != nil {
		return err
	}
	return u.stops.PublishEmailStop(ctx, sc, stopped)
}

// stopTelegram records the opt-out of a Telegram link with the Channel stops' Telegram effects (the
// row and telegram.unsubscribed say `link`, and the Event names the bot the message went out
// through) and adds the exit and attribution before the telegram.unsubscribed
// of every Contact the user is Bound to, in the transaction sc is bound to.
func (u *Link) stopTelegram(ctx context.Context, sc *ent.Scoped, pub events.Publisher, target linktarget.Unsubscribe, at time.Time) error {
	var origin outboundmessages.Origin
	if target.OutboundMessageID != 0 {
		var err error
		if origin, err = u.messages.FindOrigin(ctx, sc, target.OutboundMessageID); err != nil {
			return err
		}
	}
	stopped, err := u.stops.StopTelegramByLink(ctx, sc, channelstop.TelegramLinkStop{
		Destination: target.Destination, Source: target.Source, At: at, IntegrationID: origin.IntegrationID,
		ContactID: target.ContactID, BroadcastID: target.BroadcastID, AutomationID: origin.AutomationID, OutboundMessageID: target.OutboundMessageID,
	})
	if err != nil || !stopped.Recorded() {
		return err
	}
	if automationID, isAutomation := target.Source.AutomationID(); isAutomation && stopped.ContactID() != 0 {
		if _, err := u.automations.ExitOnTelegramLink(ctx, sc, automationID, stopped.ContactID()); err != nil {
			return err
		}
	}
	if err := publishAttribution(ctx, pub, target, at); err != nil {
		return err
	}
	return u.stops.PublishTelegramStop(ctx, sc, stopped)
}

// publishSMSStop reports the stop of the number whose text's link was followed; the opt-out and its
// effects are its subscriber's (ADR 0114). The link names the Contact the text was sent to and the
// text's Broadcast but not its Automation, since an SMS link is for everything, so the Broadcast and
// the Automation are read from the text.
func (u *Link) publishSMSStop(ctx context.Context, sc *ent.Scoped, pub events.Publisher, target linktarget.Unsubscribe, at time.Time) error {
	contactID, err := contactlock.New().Referenced(ctx, sc, target.ContactID)
	if err != nil {
		return err
	}
	stop := &sendingevents.SmsStopObserved{
		WorkspaceID: target.WorkspaceID, Phone: target.Destination, Via: events.UnsubscribedByLink,
		OutboundMessageID: target.OutboundMessageID, ContactID: contactID, ObservedAt: at,
	}
	if target.OutboundMessageID != 0 {
		origin, err := u.messages.FindOrigin(ctx, sc, target.OutboundMessageID)
		if err != nil {
			return err
		}
		stop.BroadcastID, stop.AutomationID = origin.BroadcastID, origin.AutomationID
	}
	return pub.Publish(ctx, stop)
}

// stopWhatsApp records the opt-out of a WhatsApp number whose link was followed, so the Broadcast and the Automation are read from the message.
func (u *Link) stopWhatsApp(ctx context.Context, sc *ent.Scoped, target linktarget.Unsubscribe, at time.Time) error {
	contactID, err := contactlock.New().Referenced(ctx, sc, target.ContactID)
	if err != nil {
		return err
	}
	stop := channelstop.LinkStop{Destination: target.Destination, Source: target.Source, OutboundMessageID: target.OutboundMessageID, ContactID: contactID, At: at}
	if target.OutboundMessageID != 0 {
		origin, err := u.messages.FindOrigin(ctx, sc, target.OutboundMessageID)
		if err != nil {
			return err
		}
		stop.BroadcastID, stop.AutomationID = origin.BroadcastID, origin.AutomationID
	}
	return u.stops.StopWhatsAppByLink(ctx, sc, stop)
}

// publishAttribution records a real opt-out attributed to the message whose signed link was
// followed. The deferred accounting fact contains no personal data and outlives Contact Erasure.
func publishAttribution(ctx context.Context, pub events.Publisher, target linktarget.Unsubscribe, at time.Time) error {
	if target.OutboundMessageID == 0 {
		return nil
	}
	return pub.Publish(ctx, &contactevents.MessageUnsubscribed{WorkspaceID: target.WorkspaceID, OutboundMessageID: target.OutboundMessageID, ObservedAt: at})
}
