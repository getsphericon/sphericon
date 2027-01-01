package automations

import (
	"context"
	"fmt"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automation"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/templateholds"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/templatestanding"
)

// StepTemplateHold is a send Step held for its WhatsApp template (ADR 0079) and where it stands.
type StepTemplateHold struct {
	Step     automationstep.ID
	Standing templatestanding.Standing
}

// sourceTemplate is what the WhatsApp step st of the Automation id sends, for the template hold, and
// false for a step of another Channel.
func sourceTemplate(id int64, st SendStep) (outboundmessages.SourceTemplate, bool, error) {
	p, ok := st.Step.Payload.(automationstep.WhatsApp)
	if !ok {
		return outboundmessages.SourceTemplate{}, false, nil
	}
	content, err := st.Content()
	if err != nil {
		return outboundmessages.SourceTemplate{}, false, err
	}
	return outboundmessages.SourceTemplate{
		Source: templateholds.Source{AutomationID: id, StepID: st.Step.ID}, Content: content, IntegrationID: p.IntegrationID,
	}, true, nil
}

// templateStanding is where the step st of the Automation id stands among holds, "" when it is not
// held for its template.
func templateStanding(ctx context.Context, s *scoped.Scoped, out *outboundmessages.Module, id int64, st SendStep, holds []*ent.TemplateHold) (templatestanding.Standing, error) {
	of, ok, err := sourceTemplate(id, st)
	if err != nil || !ok {
		return "", err
	}
	return out.TemplateHoldOf(ctx, s, of, holds)
}

// templateHeldSteps are the send Steps of the live version of the active Automation a held for their
// templates, in step order.
func (m *Module) templateHeldSteps(ctx context.Context, s *scoped.Scoped, a *ent.Automation) ([]StepTemplateHold, error) {
	if !active(a) || a.LiveVersion() == nil {
		return nil, nil
	}
	holds, err := m.out.AutomationTemplateHolds(ctx, s, []int64{a.ID})
	if err != nil || len(holds) == 0 {
		return nil, err
	}
	var held []StepTemplateHold
	for _, st := range sendSteps(a.LiveVersion()) {
		standing, err := templateStanding(ctx, s, m.out, a.ID, st, holds)
		if err != nil {
			return nil, err
		}
		if standing != "" {
			held = append(held, StepTemplateHold{Step: st.Step.ID, Standing: standing})
		}
	}
	return held, nil
}

// replacedStep is the step an Enrollment sends in place of st, the step of the version it began on:
// when st is held for its template and the live version's step of the same id names another, the live
// one, so that picking another template lifts the hold for the Enrollments already waiting on it
// (ADR 0079); they keep the rest of their version (ADR 0049). Otherwise st itself.
func (m *StepExecution) replacedStep(ctx context.Context, s *scoped.Scoped, automationID int64, st SendStep) (SendStep, error) {
	of, ok, err := sourceTemplate(automationID, st)
	if err != nil || !ok {
		return st, err
	}
	holds, err := m.out.AutomationTemplateHolds(ctx, s, []int64{automationID})
	if err != nil || len(holds) == 0 {
		return st, err
	}
	standing, err := m.out.TemplateHoldOf(ctx, s, of, holds)
	if err != nil || standing == "" {
		return st, err
	}
	a, err := s.Automation().Query().Where(automation.ID(automationID)).WithLiveVersion().Only(ctx)
	if err != nil {
		return st, err
	}
	if a.LiveVersion() == nil {
		return st, nil
	}
	live, found := lo.Find(sendSteps(a.LiveVersion()), func(l SendStep) bool { return l.Step.ID == st.Step.ID })
	if !found {
		return st, nil
	}
	replacement, ok, err := sourceTemplate(automationID, live)
	if err != nil || !ok {
		return st, err
	}
	still, err := m.out.TemplateHoldOf(ctx, s, replacement, holds)
	if err != nil || still != "" {
		return st, err
	}
	return live, nil
}

// liftPublished drops the holds of the templates a Publish has just read from Meta as ones that can
// be sent.
func (m *Module) liftPublished(ctx context.Context, s *scoped.Scoped, checked []outboundmessages.SourceTemplate) error {
	for _, of := range checked {
		if err := m.out.LiftTemplateHold(ctx, s, of); err != nil {
			return err
		}
	}
	return nil
}

// RefusedTemplateSubscriber holds the send Step of an active Automation for a template Meta refused
// in a later status, as the refusal of a send holds it.
func RefusedTemplateSubscriber() events.Subscriber {
	return events.Subscriber{
		Wants: func(_ events.Envelope, ev events.DomainEvent) bool {
			e, ok := ev.(*sendingevents.WhatsAppTemplateRefused)
			return ok && e.AutomationID != 0
		},
		Handle: func(ctx context.Context, s *scoped.Scoped, _ events.Envelope, ev events.DomainEvent) error {
			e, ok := ev.(*sendingevents.WhatsAppTemplateRefused)
			if !ok {
				return nil
			}
			a, err := s.Automation().Query().Where(automation.ID(e.AutomationID)).WithLiveVersion().Only(ctx)
			if ent.IsNotFound(err) {
				return nil
			}
			if err != nil {
				return fmt.Errorf("read automation %d for its refused template: %w", e.AutomationID, err)
			}
			if !active(a) || a.LiveVersion() == nil {
				return nil
			}
			live, found := lo.Find(sendSteps(a.LiveVersion()), func(l SendStep) bool { return l.Step.ID == e.StepID })
			if !found {
				return nil
			}
			of, ok, err := sourceTemplate(a.ID, live)
			if err != nil || !ok {
				return err
			}
			hold, ok := outboundmessages.ReportedHold(of, e)
			if !ok {
				return nil
			}
			return templateholds.New().Record(ctx, s, of.Source, hold)
		},
	}
}
