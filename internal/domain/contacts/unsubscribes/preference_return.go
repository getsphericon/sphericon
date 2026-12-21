package unsubscribes

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactlock"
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

// preferenceReturn is a checked Destination's return to one source, in the page's transaction.
// Offered contains sources the person may return to without first returning to a wider source.
type preferenceReturn struct {
	Key       Key
	Offered   []sendingsource.Source
	ContactID int64
	// ResolveIntegration reads the Telegram bot only after the lift and Contact lock.
	ResolveIntegration func(context.Context, *ent.Scoped) (int64, error)
	At                 time.Time
}

// liftFromPreference lifts one offered source opt-out and records its return in the same transaction.
func (m *Module) liftFromPreference(ctx context.Context, s *ent.Scoped, in preferenceReturn, proof destinationproof.Proof) error {
	if err := proof.Require(s.WorkspaceID(), in.Key.Channel, in.Key.Destination); err != nil {
		return err
	}
	if !SupportsSourceReturn(in.Key.Channel) || in.Key.Source.IsZero() ||
		in.Key.Source == sendingsource.Everything() || !slices.Contains(in.Offered, in.Key.Source) {
		return ErrPreferenceSourceUnavailable
	}
	if in.ContactID == 0 {
		return errPreferenceHolderMissing
	}
	lifted, err := m.liftSource(ctx, s, liftSourceInput{Key: in.Key, At: consentorder.At(in.At)}, proof)
	if err != nil || !lifted {
		return err
	}
	switch in.Key.Channel {
	case channels.Email:
		return m.PublishEmailReturn(ctx, s, EmailReturn{
			ContactID: in.ContactID, Email: in.Key.Destination, Source: in.Key.Source, Via: events.ResubscribedViaPage, ObservedAt: in.At,
		})
	case channels.Telegram:
		return m.publishTelegramPreferenceReturn(ctx, s, in)
	case channels.SMS:
	}
	return ErrPreferenceSourceUnavailable
}

func (m *Module) publishTelegramPreferenceReturn(ctx context.Context, s *ent.Scoped, in preferenceReturn) error {
	locked, err := contactlock.New().Lock(ctx, s, in.ContactID)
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
func (m *Module) PublishTelegramReturn(ctx context.Context, s *ent.Scoped, c *ent.Contact, r TelegramReturn) error {
	automationID, _ := r.Source.AutomationID()
	topicID, _ := r.Source.TopicID()
	return m.bus.PublishIn(ctx, s, &contactevents.TelegramResubscribed{
		WorkspaceID: s.WorkspaceID(), ContactID: c.ID, Email: lo.FromPtr(c.Email).String(), Destination: r.Destination, IntegrationID: r.IntegrationID,
		Source: r.Source.Kind(), AutomationID: automationID, TopicID: topicID, Via: r.Via, DedupID: r.DedupID, ObservedAt: r.ObservedAt,
	})
}
