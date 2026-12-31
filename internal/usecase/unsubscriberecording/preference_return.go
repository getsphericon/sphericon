package unsubscriberecording

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/domain/sending/preferenceactions"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

// returnPreference lifts a listed source opt-out for the Destination's current holder.
func (u *PreferencePage) returnPreference(ctx context.Context, s *ent.Scoped, link messagetoken.UnsubLink, source sendingsource.Source) error {
	target, proof, err := u.verifyPreference(ctx, s, link)
	if err != nil {
		return err
	}
	if err := proof.Require(s.WorkspaceID(), target.Channel, target.Destination); err != nil {
		return err
	}
	return u.actions.Return(ctx, s, preferenceactions.LinkInput{Link: link, Target: target, Proof: proof}, preferenceactions.ReturnChoice{
		Source: source,
		Offered: func(ctx context.Context, sc *ent.Scoped) ([]sendingsource.Source, error) {
			return u.offeredReturns(ctx, sc, target)
		},
	})
}

func (u *PreferencePage) offeredReturns(ctx context.Context, s *ent.Scoped, target linktarget.Unsubscribe) ([]sendingsource.Source, error) {
	consent, err := u.consent.ReadDestination(ctx, s, target.Channel, target.Destination)
	if err != nil {
		return nil, err
	}
	sources, err := u.sources(ctx, s, target, consent.OptOuts)
	if err != nil {
		return nil, err
	}
	offered := make([]sendingsource.Source, 0, len(sources))
	for _, choice := range sources {
		if target.Channel == channels.WhatsApp && choice.Source == sendingsource.Everything() && choice.State == OptedOut {
			return nil, nil
		}
		if !choice.Covered {
			offered = append(offered, choice.Source)
		}
	}
	return offered, nil
}
