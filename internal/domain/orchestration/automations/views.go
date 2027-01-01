package automations

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/versioneddefinition"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/kernel/emailrender"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
)

// StepWarnings are the lint warnings of one email step (ADR 0040): advice for the author, which
// never block a save or Publish.
type StepWarnings struct {
	Step     automationstep.ID
	Warnings []emailrender.Finding
}

// EditorView is an Automation as its editor shows it: the row and the lint warnings of each email
// step of the version Publish arms. The Automation is a field, not embedded: an embedded entity
// would promote its client's operations onto this value.
type EditorView struct {
	Automation *ent.Automation
	Warnings   []StepWarnings
	// TemplateHolds are the send Steps of the live version held for their templates (ADR 0079).
	TemplateHolds []StepTemplateHold
}

// Views are the Module's reads and saves answered with the lint of the email steps: the lint reads
// the Brand kit and renders each step, which the row alone does not, so only a surface whose
// contract shows the warnings calls Views, and one that shows the Automation calls the Module.
type Views struct {
	m *Module
}

// NewViews builds the views over the reads and saves of m.
func NewViews(m *Module) *Views {
	return &Views{m: m}
}

// Get returns one Automation of the Workspace with the warnings of its steps.
func (v *Views) Get(ctx context.Context, s *scoped.Scoped, id int64) (EditorView, error) {
	a, err := v.m.Get(ctx, s, id)
	if err != nil {
		return EditorView{}, err
	}
	return v.linted(ctx, s, a)
}

// Create stores an Automation (Module.Create) and returns it with the warnings of its steps.
func (v *Views) Create(ctx context.Context, s *scoped.Scoped, in CreateInput) (EditorView, error) {
	a, err := v.m.Create(ctx, s, in)
	if err != nil {
		return EditorView{}, err
	}
	return v.linted(ctx, s, a)
}

// Update applies an edit (Module.Update) and returns the Automation with the warnings of its steps.
func (v *Views) Update(ctx context.Context, s *scoped.Scoped, id int64, in UpdateInput) (EditorView, error) {
	a, err := v.m.Update(ctx, s, id, in)
	if err != nil {
		return EditorView{}, err
	}
	return v.linted(ctx, s, a)
}

// linted lints each email step of the draft, else the live version, at any depth of its tree: the
// version Publish arms. A step's body is stored rendered from its document, so it is linted as it
// goes out through its Integration (Outbound send's EmailLinter); a step that cannot render was
// refused by the save.
func (v *Views) linted(ctx context.Context, s *scoped.Scoped, a *ent.Automation) (EditorView, error) {
	out := EditorView{Automation: a}
	held, err := v.m.templateHeldSteps(ctx, s, a)
	if err != nil {
		return EditorView{}, err
	}
	out.TemplateHolds = held
	version := versioneddefinition.Base(a)
	if version == nil {
		return out, nil
	}
	linter := outboundmessages.NewEmailLinter(v.m.out, s)
	for _, st := range sendSteps(version) {
		content, err := st.Content()
		if err != nil {
			return EditorView{}, err
		}
		// A step has no From of its own: it goes out with its Integration's default (ADR 0188).
		email, ok := content.(outboundmessages.EmailContent)
		if !ok {
			continue
		}
		report, err := linter.Lint(ctx, email, st.Step.Integration())
		if err != nil {
			return EditorView{}, err
		}
		if len(report.Warnings) > 0 {
			out.Warnings = append(out.Warnings, StepWarnings{Step: st.Step.ID, Warnings: report.Warnings})
		}
	}
	return out, nil
}
