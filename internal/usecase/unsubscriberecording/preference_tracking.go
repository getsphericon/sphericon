package unsubscriberecording

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/engagementtracking"
	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/destinationproof"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
)

// PreferenceTracking is the public Engagement tracking consent and how a grant can proceed.
type PreferenceTracking struct {
	State       engagementtracking.Reading
	Effective   engagementtracking.Decision
	Grant       Widening
	GrantReason *WideningReason
}

func (u *UseCase) preferenceTracking(ctx context.Context, s *ent.Scoped, target linktarget.Unsubscribe, proof destinationproof.Proof, held bool, widening Widening, reason *WideningReason) (*PreferenceTracking, error) {
	consent, err := u.tracking.Of(ctx, s, target.Channel, target.Destination)
	if err != nil {
		return nil, err
	}
	result := &PreferenceTracking{State: consent.State, Effective: consent.Effective, Grant: WideningUnavailable}
	if held {
		if proof.Matches(s.WorkspaceID(), target.Channel, target.Destination) {
			result.Grant = WideningDirect
		} else {
			result.Grant, result.GrantReason = widening, reason
		}
	}
	return result, nil
}

// refuseTracking records the person's refusal from a live Preference page link of any age.
func (u *UseCase) refuseTracking(ctx context.Context, s *ent.Scoped, link messagetoken.UnsubLink) error {
	target := link.Target()
	if target.WorkspaceID != s.WorkspaceID() {
		return errPreferenceLinkInvalid
	}
	return u.bus.WithinScopedTx(ctx, events.Ingest(s), func(sc *ent.Scoped, _ events.Publisher) error {
		if err := liveWorkspace(ctx, sc); err != nil {
			return err
		}
		_, err := u.tracking.RecordIn(ctx, sc, engagementtracking.RecordInput{
			Channel: target.Channel, Destination: target.Destination, State: engagementtracking.Denied, Provenance: engagementtracking.Page,
		})
		return err
	})
}

// grantTracking records the person's grant from a recent message or a fresh Preference page link.
func (u *UseCase) grantTracking(ctx context.Context, s *ent.Scoped, link messagetoken.UnsubLink) error {
	target, proof, err := u.verifyPreference(ctx, s, link)
	if err != nil {
		return err
	}
	return u.bus.WithinScopedTx(ctx, events.Ingest(s), func(sc *ent.Scoped, _ events.Publisher) error {
		if err := liveWorkspace(ctx, sc); err != nil {
			return err
		}
		return u.tracking.GrantFromPageIn(ctx, sc, engagementtracking.PageGrantInput{
			Channel: target.Channel, Destination: target.Destination,
		}, proof)
	})
}
