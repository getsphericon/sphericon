package unsubscribes

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/consentstamps"
	"github.com/getsphericon/sphericon/internal/domain/contacts/stateless/consentorder"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/kernel/destinationproof"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

var errPreferenceHolderMissing = fmt.Errorf("%w: destination has no contact", linktarget.ErrInvalidPreference)

// ErrPreferenceSourceUnavailable refuses a source the Preference page did not offer for return.
var ErrPreferenceSourceUnavailable = validation.InvalidReference("preference page: source not offered", i18n.ErrorsSendingSourceInvalid)

// SupportsSourceReturn reports whether a person can return to one source of the Channel: email, WhatsApp
// and Telegram can, and an SMS opt-out is lifted only as a whole.
func SupportsSourceReturn(channel channels.Channel) bool {
	return channel == channels.Email || channel == channels.Telegram || channel == channels.WhatsApp
}

// preferenceReturn is a checked Destination's return to one source, in the page's transaction: its
// Channel supports one, its source is not zero and ContactID is the holder (LiftPreference).
// Offered contains sources the person may return to without first returning to a wider source.
type preferenceReturn struct {
	Key       Key
	Offered   []sendingsource.Source
	ContactID int64
	// ResolveIntegration reads the Telegram bot only after the lift and Contact lock.
	ResolveIntegration func(context.Context, *scoped.Scoped) (int64, error)
	At                 time.Time
}

// liftFromPreference lifts one offered source opt-out, using fresh Destination proof, and records its
// return when a row is deleted. It joins the caller's transaction.
func (m *Module) liftFromPreference(ctx context.Context, s *scoped.Scoped, in preferenceReturn, proof destinationproof.Proof) error {
	if err := proof.Require(s.WorkspaceID(), in.Key.Channel, in.Key.Destination); err != nil {
		return err
	}
	if in.Key.Source == sendingsource.Everything() || !slices.Contains(in.Offered, in.Key.Source) {
		return ErrPreferenceSourceUnavailable
	}
	lifted, err := m.liftSource(ctx, s, in, proof)
	if err != nil || !lifted {
		return err
	}
	switch in.Key.Channel {
	case channels.Email:
		return m.PublishEmailReturn(ctx, s, EmailReturn{
			ContactID: in.ContactID, Email: in.Key.Destination, Source: in.Key.Source, Via: events.ResubscribedViaPage, ObservedAt: in.At,
			Captured: proof.Captured(),
		})
	case channels.Telegram:
		return m.publishTelegramPreferenceReturn(ctx, s, in)
	case channels.WhatsApp:
		c, err := m.locks.Holder(ctx, s, in.Key.Channel, in.Key.Destination)
		if err != nil {
			return err
		}
		if c == nil || c.ID != in.ContactID {
			return errPreferenceHolderMissing
		}
		return m.PublishWhatsAppReturn(ctx, s, c, WhatsAppReturn{Number: in.Key.Destination, Source: in.Key.Source, Via: events.ResubscribedViaPage, ObservedAt: in.At})
	case channels.SMS:
	}
	return ErrPreferenceSourceUnavailable
}

// liftSource lifts the opt-out in names once the return is admitted over its state (ADR 0154), and
// reports whether it lifted one. A captured proof deletes nothing (returnByCapture).
func (m *Module) liftSource(ctx context.Context, s *scoped.Scoped, in preferenceReturn, proof destinationproof.Proof) (bool, error) {
	if proof.Captured() {
		return m.returnByCapture(ctx, s, consentstamps.Key(in.Key), in.Key.match())
	}
	return m.liftOne(ctx, s, in.Key, consentorder.At(in.At))
}

func (m *Module) liftOne(ctx context.Context, s *scoped.Scoped, key Key, at consentorder.Occurrence) (bool, error) {
	admitted, err := m.stamps.Admit(ctx, s, consentstamps.Observation{
		Key: consentstamps.Key(key), Fact: consentstamps.OptOut, Occurred: at,
	})
	if err != nil || !admitted {
		return false, err
	}
	deleted, err := s.Unsubscribe().Delete().Where(key.storedMatch()...).Exec(ctx)
	if err != nil {
		return false, fmt.Errorf("lift source opt-out: %w", err)
	}
	return deleted > 0, nil
}

func (m *Module) publishTelegramPreferenceReturn(ctx context.Context, s *scoped.Scoped, in preferenceReturn) error {
	locked, err := m.locks.Lock(ctx, s, in.ContactID)
	if err != nil {
		return fmt.Errorf("lock the preference return's Telegram contact: %w", err)
	}
	integrationID, err := in.ResolveIntegration(ctx, s)
	if err != nil {
		return err
	}
	return m.PublishTelegramReturn(ctx, s, locked.Contact(), TelegramReturn{
		Destination: in.Key.Destination, IntegrationID: integrationID, Source: in.Key.Source, Via: events.ResubscribedViaPage, ObservedAt: in.At,
	})
}

// TelegramReturn is the return of a Telegram user to a sending source, on the bot of IntegrationID.
type TelegramReturn struct {
	Destination   string
	IntegrationID int64
	Source        sendingsource.Source
	Via           string
	// DedupID keys the Event of a return an observation made; "" for one a person made.
	DedupID    string
	ObservedAt time.Time
}

// PublishTelegramReturn records telegram.resubscribed for the Contact c, read under contactlock,
// of a user whose opt-out a lift deleted. Run it inside the bus transaction s is bound to.
func (m *Module) PublishTelegramReturn(ctx context.Context, s *scoped.Scoped, c *ent.Contact, r TelegramReturn) error {
	automationID, _ := r.Source.AutomationID()
	topicID, _ := r.Source.TopicID()
	return m.bus.PublishIn(ctx, s, &contactevents.TelegramResubscribed{
		WorkspaceID: s.WorkspaceID(), ContactID: c.ID, Email: lo.FromPtr(c.Email).String(), Destination: r.Destination, IntegrationID: r.IntegrationID,
		Source: r.Source.Kind(), AutomationID: automationID, TopicID: topicID, Via: r.Via, DedupID: r.DedupID, ObservedAt: r.ObservedAt,
	})
}
