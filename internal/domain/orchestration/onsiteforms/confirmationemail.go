package onsiteforms

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/onsiteform"
	"github.com/getsphericon/sphericon/ent/onsiteformversion"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingdomains"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/onsiteformdef"
)

// While marketing email goes only to a Verified address, a live form that asks for an email sends the
// confirmation email, so the Workspace has that email set up, on a Sending domain that is verified now (ADR
// 0428): from any other the send is held. A Publish and the switch of the rule each refuse to break this, both
// under the Workspace lock. A confirmation email once set up is changed and never cleared, and its Sending
// domain is not deleted under such a form (the Removal check). The domain can still lose its verification, and
// Needs attention shows the held sends.
var (
	// ErrConfirmationEmailRequired refuses to publish a form that asks for an email.
	ErrConfirmationEmailRequired = validation.Conflict("onsiteforms: a form that asks for an email needs the confirmation email",
		i18n.ErrorsOnsiteFormConfirmationEmailRequired).Coded(validation.CodeConfirmationEmailRequired)
	// ErrLiveFormAsksForEmail refuses to turn the verified address rule on, naming such a live form.
	ErrLiveFormAsksForEmail = validation.Conflict("onsiteforms: a live form that asks for an email needs the confirmation email",
		i18n.ErrorsOnsiteFormLiveAsksForEmail).Coded(validation.CodeConfirmationEmailRequired)
	// ErrConfirmationDomainNotVerified and ErrLiveFormDomainNotVerified are the two refusals above for a
	// confirmation email set up on a domain that is no verified Sending domain now, which they name.
	ErrConfirmationDomainNotVerified = validation.Conflict("onsiteforms: the confirmation email's domain is not verified",
		i18n.ErrorsOnsiteFormConfirmationDomainNotVerified).Coded(validation.CodeConfirmationEmailRequired)
	ErrLiveFormDomainNotVerified = validation.Conflict("onsiteforms: a live form asks for an email and the confirmation email's domain is not verified",
		i18n.ErrorsOnsiteFormLiveAsksForEmailDomainNotVerified).Coded(validation.CodeConfirmationEmailRequired)
)

// confirmationSender is whether the confirmation email of a Workspace can go out now.
type confirmationSender struct {
	setUp, verified bool
	// domain is that of the From; "" while the email is not set up.
	domain string
}

// readConfirmationSender reads it by the check of the Sending domain that every send makes.
func readConfirmationSender(ctx context.Context, s *scoped.Scoped, ws *ent.Workspace) (confirmationSender, error) {
	if !workspaces.HasConfirmationEmail(ws) {
		return confirmationSender{}, nil
	}
	from := *ws.ConfirmationFromEmail
	verified, err := sendingdomains.NewVerification().HasFrom(ctx, s, from)
	return confirmationSender{setUp: true, verified: verified, domain: from.Domain()}, err
}

// requireConfirmationEmail refuses with ErrConfirmationEmailRequired a version that asks for an email
// while the Workspace holds marketing email to a Verified address and has no confirmation email set up, and
// with ErrConfirmationDomainNotVerified while that email cannot go out from its domain.
func requireConfirmationEmail(ctx context.Context, l *scoped.WorkspaceLocked, version *ent.OnsiteFormVersion) error {
	answers, err := version.Content.Answers()
	if err != nil || !answers.Email {
		return err
	}
	ws, err := l.Scope().Workspace(ctx)
	if err != nil {
		return err
	}
	if !ws.RequireVerifiedAddress {
		return nil
	}
	sender, err := readConfirmationSender(ctx, l.Scope(), ws)
	if err != nil || sender.verified {
		return err
	}
	if !sender.setUp {
		return ErrConfirmationEmailRequired
	}
	return ErrConfirmationDomainNotVerified.Args(map[string]any{"Domain": sender.domain})
}

// CheckVerifiedAddressRule refuses with ErrLiveFormAsksForEmail to turn the verified address rule on
// while a live form asks for an email and the Workspace has no confirmation email set up, and with
// ErrLiveFormDomainNotVerified while that email cannot go out from its domain.
func (*Module) CheckVerifiedAddressRule(ctx context.Context, l *scoped.WorkspaceLocked) error {
	ws, err := l.Scope().Workspace(ctx)
	if err != nil {
		return err
	}
	sender, err := readConfirmationSender(ctx, l.Scope(), ws)
	if err != nil || sender.verified {
		return err
	}
	forms, err := NewLiveForms().AskingForEmail(ctx, l)
	if err != nil || len(forms) == 0 {
		return err
	}
	form := forms[0].Name
	if !sender.setUp {
		return ErrLiveFormAsksForEmail.Args(map[string]any{"Form": form})
	}
	return ErrLiveFormDomainNotVerified.Args(map[string]any{"Form": form, "Domain": sender.domain})
}

// LiveForms reads the live forms for the checks of what they depend on.
type LiveForms struct{}

// NewLiveForms builds the reader.
func NewLiveForms() *LiveForms { return &LiveForms{} }

// AskingForEmail returns the Workspace's live forms that ask for an email, in id order, each with its id and
// name.
func (*LiveForms) AskingForEmail(ctx context.Context, l *scoped.WorkspaceLocked) ([]*ent.OnsiteForm, error) {
	versions, err := liveVersions(l.Scope()).Select(onsiteformversion.FieldOnsiteFormID, onsiteformversion.FieldContent).
		WithOnsiteForm(func(q *ent.OnsiteFormQuery) { q.Select(onsiteform.FieldID, onsiteform.FieldName) }).
		Order(onsiteformversion.ByOnsiteFormID()).All(ctx)
	if err != nil {
		return nil, err
	}
	var forms []*ent.OnsiteForm
	for _, version := range versions {
		answers, err := version.Content.Answers()
		if err != nil {
			return nil, err
		}
		if answers.Email {
			forms = append(forms, version.Edges.OnsiteForm)
		}
	}
	return forms, nil
}

// AfterSubmit is what follows a submit of a version that asks for an email (ADR 0428).
type AfterSubmit struct {
	// ConfirmationEmail is the Workspace's switch: while it is on, every submit asks for the confirmation
	// email, which a Suppression or a limit can still hold back. An address that opted out of everything
	// is asked with the switch off too.
	ConfirmationEmail bool
	// CheckInbox is whether the success step holds a "check your inbox" block, which shows only while the
	// switch is on.
	CheckInbox bool
}

func afterSubmit(ctx context.Context, s *scoped.Scoped, content onsiteformdef.Content) (*AfterSubmit, error) {
	answers, err := content.Answers()
	if err != nil || !answers.Email {
		return nil, err
	}
	checksInbox, err := content.ChecksInbox()
	if err != nil {
		return nil, err
	}
	ws, err := s.Workspace(ctx)
	if err != nil {
		return nil, err
	}
	return &AfterSubmit{ConfirmationEmail: ws.RequireVerifiedAddress, CheckInbox: checksInbox}, nil
}
