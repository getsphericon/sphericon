package broadcasts

import (
	"context"
	"errors"
	"fmt"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/templateholds"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/templatestanding"
	"github.com/getsphericon/sphericon/internal/vocabulary/whatsappmessage"
)

// ErrNotHeldForTemplate refuses another template for a Broadcast that is not sending and held for its
// template (ADR 0079). Its content is otherwise fixed once it leaves draft.
var ErrNotHeldForTemplate = validation.Conflict("broadcasts: broadcast is not held for its template", i18n.ErrorsBroadcastNotHeldForTemplate)

// ReplaceTemplateInput is the content that names another template, and the revision of what the
// person picking it was shown (ADR 0119).
type ReplaceTemplateInput struct {
	Revision int64
	Content  outboundmessages.WhatsAppContent
}

// ReplaceTemplate writes the content of a WhatsApp Broadcast held for its template and lifts the
// hold, so its remaining Recipients are sent the new one. The template is checked as Schedule checks
// it, before the Workspace's lock, since the check calls Meta. The content is approved and audited
// as a Send of it is.
func (m *Module) ReplaceTemplate(ctx context.Context, s *scoped.Scoped, id int64, in ReplaceTemplateInput) (*ent.Broadcast, error) {
	b, err := m.Get(ctx, s, id)
	if err != nil {
		return nil, err
	}
	if err := refuseNotHeldForTemplate(b); err != nil {
		return nil, err
	}
	if err := checkContent(variantAt, in.Content, 0); err != nil {
		return nil, err
	}
	if err := m.checkReplacement(ctx, s, b, in.Content); err != nil {
		return nil, err
	}
	// Which Variants are written asks Meta too, so it is read before the lock.
	read, err := getWithVariants(ctx, s, id)
	if err != nil {
		return nil, err
	}
	targets, err := m.replacedVariants(ctx, s, read)
	if err != nil {
		return nil, err
	}
	err = m.bus.WithinOneEntryTx(ctx, s, func(ts *scoped.Scoped) (*scoped.AuditChange, error) {
		change, err := m.writeReplacement(ctx, ts, id, targets, in)
		if err != nil {
			return nil, err
		}
		return change, m.bus.EnqueueIn(ctx, ts, SendArgs{WorkspaceID: ts.WorkspaceID(), BroadcastID: id, Resume: true}, nil)
	})
	if err != nil {
		return nil, err
	}
	return m.Get(ctx, s, id)
}

// checkReplacement is Schedule's check of the template on the new content. A route that cannot send
// is left to the send, which holds the Broadcast for it.
func (m *Module) checkReplacement(ctx context.Context, s *scoped.Scoped, b *ent.Broadcast, content outboundmessages.WhatsAppContent) error {
	route, err := m.out.Route(ctx, s, b.Channel, b.IntegrationID)
	if err != nil {
		return err
	}
	if err := route.Armable(); err != nil {
		return err
	}
	_, err = m.out.CheckWhatsAppTemplate(ctx, s, b.IntegrationID, content)
	if refusal, ok := errors.AsType[*validation.RefusalError](err); ok {
		return refusal.On(fieldname.Content)
	}
	return err
}

// writeReplacement writes the content, lifts both records of the hold and approves what was written.
// It answers the change of the content, for the Audit entry.
func (m *Module) writeReplacement(ctx context.Context, s *scoped.Scoped, id int64, targets []*ent.BroadcastVariant, in ReplaceTemplateInput) (*scoped.AuditChange, error) {
	cur, err := getWithVariants(ctx, s, id)
	if err != nil {
		return nil, db.NotFoundAs(err, ErrNotFound)
	}
	before, err := variantsOf(cur)
	if err != nil {
		return nil, err
	}
	_, err = s.Broadcast().EditAt(id, &in.Revision).
		Where(broadcast.SendStateEQ(sendstate.Sending), broadcast.HoldReasonEQ(holdreason.TemplateUnavailable)).
		Refusing(ErrNotFound, ErrRevisionChanged, refuseNotHeldForTemplate).
		ClearHoldReason().
		SetUpdatedAt(m.now()).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	written := whatsappmessage.Content(in.Content)
	for _, v := range targets {
		if err := s.BroadcastVariant().UpdateOneID(v.ID).SetWhatsappContent(&written).Exec(ctx); err != nil {
			return nil, fmt.Errorf("write the content of broadcast %d: %w", id, err)
		}
	}
	if err := m.out.LiftBroadcastTemplateHold(ctx, s, id); err != nil {
		return nil, err
	}
	if err := m.approve(ctx, s, id); err != nil {
		return nil, err
	}
	replaced, err := getWithVariants(ctx, s, id)
	if err != nil {
		return nil, err
	}
	hosts, err := hostsOf(replaced)
	if err != nil {
		return nil, err
	}
	if err := m.hosts.Confirm(ctx, s, hosts); err != nil {
		return nil, err
	}
	return contentChange(replaced, editedVariants{before: before, after: replaced.Edges.Variants}), nil
}

// replacedVariants are the Variants of b another template is written to: the only one, or those of a
// Split test whose template Meta no longer offers, all of them when it offers each.
func (m *Module) replacedVariants(ctx context.Context, s *scoped.Scoped, b *ent.Broadcast) ([]*ent.BroadcastVariant, error) {
	variants, err := variantsOf(b)
	if err != nil || len(variants) == 1 {
		return variants, err
	}
	var refused []*ent.BroadcastVariant
	for _, v := range variants {
		_, err := m.out.CheckWhatsAppTemplate(ctx, s, b.IntegrationID, outboundmessages.WhatsAppContent(lo.FromPtr(v.WhatsappContent)))
		if _, ok := errors.AsType[*validation.RefusalError](err); ok {
			refused = append(refused, v)
			continue
		}
		if err != nil {
			return nil, err
		}
	}
	if len(refused) == 0 {
		return variants, nil
	}
	return refused, nil
}

func refuseNotHeldForTemplate(b *ent.Broadcast) error {
	if b.SendState != sendstate.Sending || b.HoldReason == nil || *b.HoldReason != holdreason.TemplateUnavailable {
		return ErrNotHeldForTemplate
	}
	return nil
}

// TemplateHolds is where each of the Broadcasts bs that is held for its template stands, by
// Broadcast: the others have no key. A read of them only when one is held.
func (m *Module) TemplateHolds(ctx context.Context, s *scoped.Scoped, bs ...*ent.Broadcast) (map[int64]templatestanding.Standing, error) {
	var held []int64
	for _, b := range bs {
		if b.HoldReason != nil && *b.HoldReason == holdreason.TemplateUnavailable {
			held = append(held, b.ID)
		}
	}
	if len(held) == 0 {
		return nil, nil
	}
	return m.out.BroadcastTemplateHolds(ctx, s, held)
}

// RefusedTemplateSubscriber holds a Broadcast that is still sending for a template Meta refused in a
// later status, as the refusal of a send holds it.
func RefusedTemplateSubscriber() events.Subscriber {
	return events.Subscriber{
		Wants: func(_ events.Envelope, ev events.DomainEvent) bool {
			e, ok := ev.(*sendingevents.WhatsAppTemplateRefused)
			return ok && e.BroadcastID != 0
		},
		Handle: func(ctx context.Context, s *scoped.Scoped, _ events.Envelope, ev events.DomainEvent) error {
			e, ok := ev.(*sendingevents.WhatsAppTemplateRefused)
			if !ok {
				return nil
			}
			b, err := getWithVariants(ctx, s, e.BroadcastID)
			if ent.IsNotFound(err) {
				return nil
			}
			if err != nil {
				return fmt.Errorf("read broadcast %d for its refused template: %w", e.BroadcastID, err)
			}
			variants, err := variantsOf(b)
			if err != nil || b.SendState != sendstate.Sending {
				return err
			}
			source := templateholds.Source{BroadcastID: b.ID}
			for _, v := range variants {
				if v.WhatsappContent == nil {
					continue
				}
				hold, ok := outboundmessages.ReportedHold(outboundmessages.SourceTemplate{
					Source:  source,
					Content: outboundmessages.WhatsAppContent(*v.WhatsappContent), IntegrationID: b.IntegrationID,
				}, e)
				if ok {
					return templateholds.New().Record(ctx, s, source, hold)
				}
			}
			return nil
		},
	}
}
