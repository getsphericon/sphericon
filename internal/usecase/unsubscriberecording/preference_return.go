package unsubscriberecording

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/channelstop"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactlock"
	"github.com/getsphericon/sphericon/internal/domain/contacts/stateless/consentorder"
	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"
	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

// returnPreference lifts a listed source opt-out for the Destination's current holder.
func (u *UseCase) returnPreference(ctx context.Context, s *ent.Scoped, link messagetoken.UnsubLink, source sendingsource.Source) error {
	target, proof, err := u.verifyPreference(ctx, s, link)
	if err != nil {
		return err
	}
	if err := proof.Require(s.WorkspaceID(), target.Channel, target.Destination); err != nil {
		return err
	}
	if source == sendingsource.Everything() {
		switch target.Channel {
		case channels.Email:
			return u.confirmations.ReturnFromEverything(ctx, s, target.Destination, proof)
		case channels.SMS, channels.Telegram:
			return errPreferenceSourceUnavailable
		}
	}
	if !unsubscribes.SupportsSourceReturn(target.Channel) || source.IsZero() {
		return errPreferenceSourceUnavailable
	}
	at := u.now()
	return u.bus.WithinScopedTx(ctx, events.Ingest(s), func(sc *ent.Scoped, _ events.Publisher) error {
		if err := liveWorkspace(ctx, sc); err != nil {
			return err
		}
		holder, err := preferenceContact(ctx, sc, target)
		if err != nil {
			return err
		}
		if holder == 0 {
			return errPreferenceLinkInvalid
		}
		consent, err := u.consent.ReadDestination(ctx, sc, target.Channel, target.Destination)
		if err != nil {
			return err
		}
		sources, err := u.sources(ctx, sc, target, consent.OptOuts)
		if err != nil {
			return err
		}
		if !slices.ContainsFunc(sources, func(choice PreferenceSource) bool { return choice.Source == source && !choice.Covered }) {
			return errPreferenceSourceUnavailable
		}
		key := unsubscribes.Key{Channel: target.Channel, Destination: target.Destination, Source: source}
		lifted, err := u.unsubs.LiftSource(ctx, sc, unsubscribes.LiftSourceInput{Key: key, At: consentorder.At(at)}, proof)
		if err != nil || !lifted {
			return err
		}
		return u.publishPreferenceReturn(ctx, sc, target, link, source, holder, at)
	})
}

func (u *UseCase) publishPreferenceReturn(ctx context.Context, s *ent.Scoped, target linktarget.Unsubscribe, link messagetoken.UnsubLink, src sendingsource.Source, holder int64, at time.Time) error {
	switch target.Channel {
	case channels.Email:
		return u.unsubs.PublishEmailReturn(ctx, s, unsubscribes.EmailReturn{
			ContactID: holder, Email: target.Destination, Source: src, Via: events.ResubscribedViaPage, ObservedAt: at,
		})
	case channels.Telegram:
		return u.publishTelegramPreferenceReturn(ctx, s, target, link, src, holder, at)
	case channels.SMS:
		return errPreferenceSourceUnavailable
	}
	return errPreferenceSourceUnavailable
}

func (u *UseCase) publishTelegramPreferenceReturn(ctx context.Context, s *ent.Scoped, target linktarget.Unsubscribe, link messagetoken.UnsubLink, src sendingsource.Source, holder int64, at time.Time) error {
	locked, err := contactlock.New().Lock(ctx, s, holder)
	if err != nil {
		return fmt.Errorf("lock the preference return's Telegram contact: %w", err)
	}
	integrationID, err := u.preferenceBot(ctx, s, target, link)
	if err != nil {
		return err
	}
	return u.stops.PublishTelegramReturn(ctx, s, locked.Contact(), channelstop.TelegramReturn{
		Destination: target.Destination, IntegrationID: integrationID, Source: src, Via: events.ResubscribedViaPage, ObservedAt: at,
	})
}
