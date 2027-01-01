package contactmerge

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/unsubscribe"
	"github.com/getsphericon/sphericon/internal/domain/contacts/engagementtracking"
	"github.com/getsphericon/sphericon/internal/domain/contacts/stateless/consentorder"
	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/destkey"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/provenance"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/unsubscribevia"
)

// Refusal identifies a copied refusal without exposing either Destination.
type Refusal struct{ Channel, Scope, SourceID string }

type copyRefusal struct {
	channel channels.Channel
	to      string
	source  sendingsource.Source
}

func (u *UseCase) destinations(ctx context.Context, s *scoped.Scoped, p *plan) error {
	p.dropped = make(map[channels.Channel]string)
	a, b := p.pair.Survivor, p.pair.Other
	if a.SubjectID != nil && b.SubjectID != nil {
		p.preview.DroppedKeys = append(p.preview.DroppedKeys, "subject_id")
	}
	if a.Email != nil && b.Email != nil {
		p.preview.DroppedKeys = append(p.preview.DroppedKeys, "email")
		if err := u.refusals(ctx, s, p, channels.Email, addresses{a.Email.String(), b.Email.String(), p.pair.TakeEmail}); err != nil {
			return err
		}
	}
	if a.Phone != nil && b.Phone != nil {
		p.preview.DroppedKeys = append(p.preview.DroppedKeys, "phone")
		for _, ch := range []channels.Channel{channels.SMS, channels.WhatsApp} {
			if err := u.refusals(ctx, s, p, ch, addresses{*a.Phone, *b.Phone, p.pair.TakePhone}); err != nil {
				return err
			}
		}
	}
	return nil
}

type addresses struct {
	kept, dropped string
	takeOther     bool
}

func (u *UseCase) refusals(ctx context.Context, s *scoped.Scoped, p *plan, ch channels.Channel, pair addresses) error {
	if pair.takeOther {
		pair.kept, pair.dropped = pair.dropped, pair.kept
	}
	p.dropped[ch] = pair.dropped
	rows, err := s.Unsubscribe().Query().Where(unsubscribe.ChannelEQ(ch), unsubscribe.DestinationIn(destkey.Keys(ch, pair.dropped)...)).Order(ent.Asc(unsubscribe.FieldID)).All(ctx)
	if err != nil {
		return err
	}
	for _, row := range rows {
		src, err := unsubscribes.SourceOf(row)
		if err != nil {
			return err
		}
		kept, err := u.owners.OptOuts.Get(ctx, s, unsubscribes.Key{Channel: ch, Destination: pair.kept, Source: src})
		if err == nil && !kept.ReturnedByCapture && (kept.Via == nil || *kept.Via != unsubscribevia.API) {
			continue
		}
		if err != nil && !ent.IsNotFound(err) {
			return err
		}
		ref := Refusal{Channel: string(ch), Scope: string(src.Kind())}
		if id, ok := src.AutomationID(); ok {
			ref.SourceID = events.PublicID(id)
		} else if id, ok := src.TopicID(); ok {
			ref.SourceID = events.PublicID(id)
		}
		p.preview.Refusals = append(p.preview.Refusals, ref)
		p.copies = append(p.copies, copyRefusal{ch, pair.kept, src})
	}
	refused, err := u.owners.Tracking.Refused(ctx, s, ch, pair.dropped)
	if err != nil || !refused {
		return err
	}
	refused, err = u.owners.Tracking.Refused(ctx, s, ch, pair.kept)
	if err != nil || refused {
		return err
	}
	p.preview.Refusals = append(p.preview.Refusals, Refusal{Channel: string(ch), Scope: "tracking"})
	p.copies = append(p.copies, copyRefusal{channel: ch, to: pair.kept})
	return nil
}

func (u *UseCase) copyRefusals(ctx context.Context, s *scoped.Scoped, p *plan) error {
	for _, r := range p.copies {
		if r.source.IsZero() {
			recorded, err := u.owners.Tracking.RecordIn(ctx, s, engagementtracking.RecordInput{Channel: r.channel, Destination: r.to, State: engagementtracking.Denied, Provenance: provenance.Merge})
			if err != nil {
				return err
			}
			if recorded.Outcome != engagementtracking.Applied {
				return ErrChanged
			}
			// The merge emits no tracking event, so perform the refusal's reach-back here.
			which := outboundmessages.OfDestination(r.channel, r.to)
			var after int64
			for {
				batch, err := u.reachBack.Withdraw(ctx, s, which, after)
				if err != nil {
					return err
				}
				if !batch.More {
					break
				}
				after = batch.Last
			}
			continue
		}
		change, err := u.owners.OptOuts.Add(ctx, s, unsubscribes.OptOut{Channel: r.channel, Destination: r.to, Source: r.source, ContactID: p.pair.Survivor.ID, Via: unsubscribevia.Merge, At: consentorder.At(u.now())})
		if err != nil {
			return err
		}
		if change.Superseded {
			return ErrChanged
		}
	}
	return nil
}
