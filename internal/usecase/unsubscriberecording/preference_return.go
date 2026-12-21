package unsubscriberecording

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"
	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/domain/sending/preferenceactions"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/destinationproof"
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
		return u.actions.ReturnFromEverything(ctx, s, preferenceactions.LinkInput{Link: link, Target: target, Proof: proof})
	}
	if !unsubscribes.SupportsSourceReturn(target.Channel) || source.IsZero() {
		return unsubscribes.ErrPreferenceSourceUnavailable
	}
	at := u.now()
	return u.bus.WithinScopedTx(ctx, events.Ingest(s), func(sc *ent.Scoped, _ events.Publisher) error {
		if err := liveWorkspace(ctx, sc); err != nil {
			return err
		}
		holder, err := u.unsubs.PreferenceContact(ctx, sc, target)
		if err != nil {
			return err
		}
		if holder == 0 {
			return destinationproof.ErrPreferenceLinkInvalid
		}
		consent, err := u.consent.ReadDestination(ctx, sc, target.Channel, target.Destination)
		if err != nil {
			return err
		}
		sources, err := u.sources(ctx, sc, target, consent.OptOuts)
		if err != nil {
			return err
		}
		offered := make([]sendingsource.Source, 0, len(sources))
		for _, choice := range sources {
			if !choice.Covered {
				offered = append(offered, choice.Source)
			}
		}
		return u.unsubs.LiftFromPreference(ctx, sc, unsubscribes.PreferenceReturn{
			Key:     unsubscribes.Key{Channel: target.Channel, Destination: target.Destination, Source: source},
			Offered: offered, ContactID: holder, At: at,
			ResolveIntegration: func(ctx context.Context, tx *ent.Scoped) (int64, error) {
				return u.out.PreferenceBot(ctx, tx, target, link)
			},
		}, proof)
	})
}
