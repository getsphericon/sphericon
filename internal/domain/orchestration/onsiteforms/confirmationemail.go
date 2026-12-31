package onsiteforms

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/onsiteform"
	"github.com/getsphericon/sphericon/ent/onsiteformversion"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// While marketing email goes only to a Verified address, a live form that asks for an email sends the
// confirmation email, so the Workspace has that email set up (ADR 0428). A Publish and the switch of the
// rule each refuse to break this, both under the Workspace lock. A confirmation email once set up is
// changed and never cleared, so nothing else can.
var (
	// ErrConfirmationEmailRequired refuses to publish a form that asks for an email.
	ErrConfirmationEmailRequired = validation.Conflict("onsiteforms: a form that asks for an email needs the confirmation email",
		i18n.ErrorsOnsiteFormConfirmationEmailRequired).Coded(validation.CodeConfirmationEmailRequired)
	// ErrLiveFormAsksForEmail refuses to turn the verified address rule on, naming such a live form.
	ErrLiveFormAsksForEmail = validation.Conflict("onsiteforms: a live form that asks for an email needs the confirmation email",
		i18n.ErrorsOnsiteFormLiveAsksForEmail).Coded(validation.CodeConfirmationEmailRequired)
)

// requireConfirmationEmail refuses with ErrConfirmationEmailRequired a version that asks for an email
// while the Workspace holds marketing email to a Verified address and has no confirmation email set up.
func requireConfirmationEmail(ctx context.Context, l *ent.WorkspaceLocked, version *ent.OnsiteFormVersion) error {
	answers, err := version.Content.Answers()
	if err != nil || !answers.Email {
		return err
	}
	ws, err := l.Scope().Workspace(ctx)
	if err != nil {
		return err
	}
	if ws.RequireVerifiedAddress && !workspaces.HasConfirmationEmail(ws) {
		return ErrConfirmationEmailRequired
	}
	return nil
}

// CheckVerifiedAddressRule refuses with ErrLiveFormAsksForEmail to turn the verified address rule on
// while a live form asks for an email and the Workspace has no confirmation email set up.
func (*Module) CheckVerifiedAddressRule(ctx context.Context, l *ent.WorkspaceLocked) error {
	ws, err := l.Scope().Workspace(ctx)
	if err != nil || workspaces.HasConfirmationEmail(ws) {
		return err
	}
	versions, err := liveVersions(l.Scope()).Select(onsiteformversion.FieldOnsiteFormID, onsiteformversion.FieldContent).
		WithOnsiteForm(func(q *ent.OnsiteFormQuery) { q.Select(onsiteform.FieldName) }).
		Order(onsiteformversion.ByOnsiteFormID()).All(ctx)
	if err != nil {
		return err
	}
	for _, version := range versions {
		answers, err := version.Content.Answers()
		if err != nil {
			return err
		}
		if answers.Email {
			return ErrLiveFormAsksForEmail.Args(map[string]any{"Form": version.Edges.OnsiteForm.Name})
		}
	}
	return nil
}
