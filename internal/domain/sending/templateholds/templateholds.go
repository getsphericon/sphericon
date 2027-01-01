// Package templateholds keeps the sources held for their WhatsApp template (ADR 0079, hold reason
// template_unavailable): a Broadcast, or one send Step of an Automation. Outbound send records a hold
// when Meta refuses the template and asks it before each send; the source's own module lifts it when
// the author picks another template.
package templateholds

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/templatehold"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/templatestanding"
)

var _ = db.Declare(
	db.Fault("template_holds_workspace_id_broadcast_id", "a hold is written with ON CONFLICT (Record)"),
	db.Fault("template_holds_workspace_id_automation_id_step_id", "a hold is written with ON CONFLICT (Record)"),
)

// Source is what a template hold holds: a Broadcast, or the Step of an Automation. The zero Source
// is held by nothing.
type Source struct {
	BroadcastID  int64
	AutomationID int64
	StepID       automationstep.ID
}

func (src Source) where() []predicate.TemplateHold {
	if src.BroadcastID != 0 {
		return []predicate.TemplateHold{templatehold.BroadcastID(src.BroadcastID)}
	}
	return []predicate.TemplateHold{templatehold.AutomationID(src.AutomationID), templatehold.StepID(src.StepID)}
}

// Template is a template on the number it is sent through.
type Template struct {
	IntegrationID  int64
	Name, Language string
}

// Holds reports whether h holds a source that names the template t.
func Holds(h *ent.TemplateHold, t Template) bool {
	return h.IntegrationID == t.IntegrationID && h.TemplateName == t.Name && h.TemplateLanguage == t.Language
}

// StandingOf is what the source held by h waits for.
func StandingOf(h *ent.TemplateHold) templatestanding.Standing {
	if h.StoppedAt != nil {
		return templatestanding.Replace
	}
	return templatestanding.Waiting
}

// Module reads and writes the holds. It keeps no state.
type Module struct{}

// New builds the module.
func New() *Module { return &Module{} }

// Of is the hold of the source, nil when it has none.
func (*Module) Of(ctx context.Context, s *scoped.Scoped, src Source) (*ent.TemplateHold, error) {
	h, err := s.TemplateHold().Query().Where(src.where()...).Only(ctx)
	if ent.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("templateholds: read the hold: %w", err)
	}
	return h, nil
}

// OfBroadcasts is the holds of the Broadcasts ids, by Broadcast.
func (*Module) OfBroadcasts(ctx context.Context, s *scoped.Scoped, ids []int64) (map[int64]*ent.TemplateHold, error) {
	out := map[int64]*ent.TemplateHold{}
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := s.TemplateHold().Query().Where(templatehold.BroadcastIDIn(ids...)).All(ctx)
	if err != nil {
		return nil, fmt.Errorf("templateholds: read the holds of broadcasts: %w", err)
	}
	for _, h := range rows {
		out[*h.BroadcastID] = h
	}
	return out, nil
}

// OfAutomations is the holds of the Steps of the Automations ids.
func (*Module) OfAutomations(ctx context.Context, s *scoped.Scoped, ids []int64) ([]*ent.TemplateHold, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	rows, err := s.TemplateHold().Query().Where(templatehold.AutomationIDIn(ids...)).All(ctx)
	if err != nil {
		return nil, fmt.Errorf("templateholds: read the holds of automations: %w", err)
	}
	return rows, nil
}

// RecordInput is a refusal of a source's template: the template and when its next message is retried.
type RecordInput struct {
	Template Template
	RetryAt  time.Time
}

// Record holds the source for the template. A source already held for it keeps its hold, to be
// retried at in.RetryAt; a hold of another template is replaced.
func (*Module) Record(ctx context.Context, s *scoped.Scoped, src Source, in RecordInput) error {
	t := in.Template
	other := templatehold.Or(
		templatehold.IntegrationIDNEQ(t.IntegrationID), templatehold.TemplateNameNEQ(t.Name), templatehold.TemplateLanguageNEQ(t.Language))
	if _, err := s.TemplateHold().Delete().Where(append(src.where(), other)...).Exec(ctx); err != nil {
		return fmt.Errorf("templateholds: drop the hold of another template: %w", err)
	}
	create := s.TemplateHold().Create().
		SetIntegrationID(t.IntegrationID).SetTemplateName(t.Name).SetTemplateLanguage(t.Language).SetRetryAt(in.RetryAt)
	conflict := []string{templatehold.FieldWorkspaceID, templatehold.FieldBroadcastID}
	if src.BroadcastID != 0 {
		create.SetBroadcastID(src.BroadcastID)
	} else {
		create.SetAutomationID(src.AutomationID).SetStepID(src.StepID)
		conflict = []string{templatehold.FieldWorkspaceID, templatehold.FieldAutomationID, templatehold.FieldStepID}
	}
	if err := create.OnConflictColumns(conflict...).
		Update(func(u *scoped.TemplateHoldScopedUpsert) { u.UpdateRetryAt().UpdateUpdatedAt() }).
		Exec(ctx); err != nil {
		return fmt.Errorf("templateholds: hold the source: %w", err)
	}
	return nil
}

// Claim takes the retry of h, which is due, putting the next one off to until. It is false when
// another send took it first, so one message is retried at a time.
func (*Module) Claim(ctx context.Context, s *scoped.Scoped, h *ent.TemplateHold, until time.Time) (bool, error) {
	n, err := s.TemplateHold().Update().
		Where(templatehold.ID(h.ID), templatehold.RetryAt(h.RetryAt), templatehold.StoppedAtIsNil()).
		SetRetryAt(until).
		Save(ctx)
	if err != nil {
		return false, fmt.Errorf("templateholds: claim the retry: %w", err)
	}
	return n == 1, nil
}

// GiveBack makes the retry of h due again: the message that claimed it said nothing of the template.
func (*Module) GiveBack(ctx context.Context, s *scoped.Scoped, h *ent.TemplateHold) error {
	if err := s.TemplateHold().Update().Where(templatehold.ID(h.ID)).SetRetryAt(h.RetryAt).Exec(ctx); err != nil {
		return fmt.Errorf("templateholds: give the retry back: %w", err)
	}
	return nil
}

// Stop records that Meta withdrew the template of h for good.
func (*Module) Stop(ctx context.Context, s *scoped.Scoped, h *ent.TemplateHold, at time.Time) error {
	err := lifecycle.Latch(ctx, func(ctx context.Context) (bool, error) {
		n, err := s.TemplateHold().Update().Where(templatehold.ID(h.ID), templatehold.StoppedAtIsNil()).SetStoppedAt(at).Save(ctx)
		return n == 1, err
	})
	if err != nil && !errors.Is(err, lifecycle.ErrInvalidTransition) {
		return fmt.Errorf("templateholds: stop the retries: %w", err)
	}
	return nil
}

// Lift removes the hold of the source, if it has one.
func (*Module) Lift(ctx context.Context, s *scoped.Scoped, src Source) error {
	if _, err := s.TemplateHold().Delete().Where(src.where()...).Exec(ctx); err != nil {
		return fmt.Errorf("templateholds: lift the hold: %w", err)
	}
	return nil
}
