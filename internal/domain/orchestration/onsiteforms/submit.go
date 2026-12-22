package onsiteforms

import (
	"context"
	"errors"
	"strings"
	"time"

	altcha "github.com/altcha-org/altcha-lib-go"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/onsiteform"
	"github.com/getsphericon/sphericon/ent/onsiteformversion"
	"github.com/getsphericon/sphericon/internal/domain/contacts/confirmations"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/contacts/visitors"
	"github.com/getsphericon/sphericon/internal/domain/sending/confirmationrequests"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/orchestrationevents"
	"github.com/getsphericon/sphericon/internal/kernel/addresscheck"
	"github.com/getsphericon/sphericon/internal/kernel/bounds/onsiteformsbounds"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/contactsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/definitionstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/onsiteformdef"
)

const completionWindow = time.Hour

var (
	ErrAnswers          = errors.New("onsiteforms: answers do not fit the displayed version")
	ErrSubmissionClosed = errors.New("onsiteforms: the displayed version is closed to submissions")
	// ErrEmailDomainNoMail is an address new to the Workspace whose domain cannot receive mail (ADR 0117).
	ErrEmailDomainNoMail = validation.RefuseField(fieldname.Email, "onsiteforms: the email's domain does not accept mail", i18n.ErrorsEmailDomainNoMail)
)

// EmailTypoError asks the visitor to review the address before the filling is accepted.
type EmailTypoError struct {
	SuggestedEmail string
}

func (*EmailTypoError) Error() string { return "onsiteforms: email address needs review" }

type Submission struct {
	Filling

	Proof         altcha.Payload
	VisitorID     string
	Email         string
	ReviewedEmail string
	FirstName     *string
	Permission    *bool
	Device        onsiteformdef.FigureDevice
	Context       ResponseContext
	// Honeypot is the value of the hidden field a person never sees.
	Honeypot string
}

type Submissions struct {
	bus           *events.Bus
	contacts      *contacts.Module
	visitors      *visitors.Module
	now           func() time.Time
	proofSecret   string
	confirmations *SubmissionConfirmations
}

func NewSubmissions(bus *events.Bus, people *contacts.Module, visitorStore *visitors.Module, requests *SubmissionConfirmations, proofSecret string, now func() time.Time) *Submissions {
	return &Submissions{bus: bus, contacts: people, visitors: visitorStore, confirmations: requests, now: now, proofSecret: proofSecret}
}

func (m *Submissions) Accept(ctx context.Context, s *ent.Scoped, in Submission) error {
	in.FillingID = strings.TrimSpace(in.FillingID)
	if in.Device == "" {
		in.Device = onsiteformdef.FigureDeviceUnknown
	}
	issued, proven := m.verifyProof(s, in.Filling, in.Proof)
	if !proven {
		return ErrProof
	}
	// The proof comes first: it is refused, while a caught submit is answered as accepted (ADR 0315).
	if caughtAsBot(in, m.now().Sub(issued)) {
		return m.recordSpam(ctx, s, in)
	}
	filling := submittedFilling{module: m, input: in, admission: m.contacts.EmailAdmission(ctx, in.Email)}
	return m.bus.WithinWorkspaceLockTx(ctx, s, func(l *ent.WorkspaceLocked, _ events.Publisher) error {
		now := m.now()
		form, version, err := submissionVersion(ctx, l.Scope(), in.ID, in.Version, now)
		if err != nil {
			return err
		}
		ev := &orchestrationevents.OnsiteFormSubmitted{
			WorkspaceID: s.WorkspaceID(),
			DedupID:     events.DedupKey("onsite_form", s.WorkspaceID(), in.FillingID),
			Properties: map[string]any{
				"formId": convert.ID[string](form.ID), "formName": form.Name,
				"versionId": convert.ID[string](version.ID), "version": version.Version,
				"step": "capture", "device": string(in.Device),
			},
			OccurredAt: now,
		}
		return m.bus.ReserveAndPublishIn(ctx, l.Scope(), ev, func(ctx context.Context, available bool) (bool, error) {
			if !available {
				return false, nil
			}
			var figures Figures
			figures.Submits = 1
			if err := filling.recordIn(ctx, l.Scope(), version.Content, ev, &figures); err != nil {
				return false, err
			}
			if ev.VisitorID != "" {
				if err := in.Context.addTo(ev.Properties); err != nil {
					return false, err
				}
			}
			err := (figureBucket{form: form.ID, version: version.ID, device: in.Device}).recordIn(ctx, l.Scope(), now, figures)
			return err == nil, err
		})
	})
}

// caughtAsBot is the bot checks of a Form submit whose proof holds, sent `after` its form was shown.
func caughtAsBot(in Submission, after time.Duration) bool {
	return in.Honeypot != "" || after < minFillTime
}

// recordSpam counts a caught filling once in the daily figures and writes nothing else. A closed
// version is refused as to anyone, so the answer tells a bot nothing.
func (m *Submissions) recordSpam(ctx context.Context, s *ent.Scoped, in Submission) error {
	return m.bus.WithinWorkspaceLockTx(ctx, s, func(l *ent.WorkspaceLocked, _ events.Publisher) error {
		now := m.now()
		form, version, err := submissionVersion(ctx, l.Scope(), in.ID, in.Version, now)
		if err != nil {
			return err
		}
		// The solved proof of one filling can be sent again at no cost, so the filling counts once.
		first, err := m.bus.ClaimReceiptIn(ctx, l.Scope(), "onsite_form.spam", in.FillingID)
		if err != nil || !first {
			return err
		}
		return (figureBucket{form: form.ID, version: version.ID, device: in.Device}).recordIn(ctx, l.Scope(), now, Figures{Spam: 1})
	})
}

type submittedFilling struct {
	module    *Submissions
	input     Submission
	admission contacts.EmailAdmission
}

func (f submittedFilling) recordIn(ctx context.Context, s *ent.Scoped, content onsiteformdef.Content, ev *orchestrationevents.OnsiteFormSubmitted, figures *Figures) error {
	m, in := f.module, f.input
	answers, err := content.Answers()
	if err != nil {
		return err
	}
	firstName := strings.TrimSpace(lo.FromPtr(in.FirstName))
	if err := validation.MaxLength(fieldname.FirstName, firstName, onsiteformsbounds.FirstNameMaxLength); err != nil {
		return err
	}
	if in.VisitorID != "" {
		id, err := visitors.VisitorID(in.VisitorID)
		if err != nil {
			return err
		}
		in.VisitorID = id
	}
	if (!answers.FirstName && in.FirstName != nil) || (in.Permission != nil && answers.PermissionStatement == "") ||
		(!answers.Email && in.Email != "") {
		return ErrAnswers
	}
	if answers.PermissionStatement != "" {
		ev.Properties["permission"] = lo.FromPtr(in.Permission)
		ev.Properties["permissionStatement"] = answers.PermissionStatement
	}
	if !answers.Email {
		if in.VisitorID != "" {
			who, err := m.visitors.SeeIn(ctx, s, visitors.Ref{VisitorID: in.VisitorID})
			if err != nil {
				return err
			}
			ev.VisitorID, ev.ContactID = in.VisitorID, who.ContactID
		}
		return nil
	}
	email, err := validation.ParseEmail(fieldname.Email, in.Email)
	if err != nil {
		return err
	}
	if in.ReviewedEmail != in.Email {
		if suggestion := addresscheck.SuggestEmail(in.Email); suggestion != "" {
			// Returning an error rolls back the receipt reservation so the same filling can retry.
			return &EmailTypoError{SuggestedEmail: suggestion}
		}
	}
	// A refusal rolls back the receipt reservation too, so the filling can retry with another address.
	err = m.contacts.AdmitEmailIn(ctx, s, f.admission)
	if errors.Is(err, contacts.ErrEmailDomainNoMail) {
		return ErrEmailDomainNoMail
	}
	if err != nil {
		return err
	}
	input := contacts.UpsertInput{Email: new(email.String()), Claimed: true}
	if firstName != "" {
		input.FirstName = patch.Set(firstName)
		ev.Properties["firstName"] = firstName
	}
	res, err := m.contacts.UpsertIn(ctx, s, contactsource.OnsiteForm, input)
	if err != nil {
		return err
	}
	ev.ContactID, ev.Email = res.Contact.ID, email.String()
	ev.Properties["contactCreated"] = res.Created
	if res.Created {
		figures.NewContacts = 1
	}
	if in.VisitorID != "" {
		vis, err := m.visitors.BindIn(ctx, s, visitors.BindInput{
			Visitor: visitors.Ref{VisitorID: in.VisitorID}, ContactID: ev.ContactID, Claimed: true,
		})
		if err != nil {
			return err
		}
		if vis.ContactID == nil || *vis.ContactID == ev.ContactID {
			ev.VisitorID = vis.VisitorID
		}
	}
	target := linktarget.Confirmation{
		ContactID: ev.ContactID, Destination: email.String(), WorkspaceID: s.WorkspaceID(),
		Form: &linktarget.ConfirmationForm{ID: in.ID, VersionID: in.Version, Device: string(in.Device), Filling: ev.DedupID, FilledAt: ev.OccurredAt.Unix()},
	}
	if lo.FromPtr(in.Permission) {
		target.FormEngagementConsentAt = ev.OccurredAt.Unix()
	}
	return m.confirmations.observeIn(ctx, s, target, ev.OccurredAt)
}

// SubmissionConfirmations observes the address from a filling and requests confirmation when required.
type SubmissionConfirmations struct {
	consent  *confirmations.Module
	requests *confirmationrequests.Module
}

func NewSubmissionConfirmations(consent *confirmations.Module, requests *confirmationrequests.Module) *SubmissionConfirmations {
	return &SubmissionConfirmations{consent: consent, requests: requests}
}

func (m *SubmissionConfirmations) observeIn(ctx context.Context, s *ent.Scoped, target linktarget.Confirmation, at time.Time) error {
	ask, err := m.consent.ObserveForm(ctx, s, target, at)
	if err != nil || !ask {
		return err
	}
	return m.requests.AskByFormIn(ctx, s, target)
}

// submissionVersion keeps a formerly visible version eligible briefly while its open displays finish.
func submissionVersion(ctx context.Context, s *ent.Scoped, id, version int64, now time.Time) (*ent.OnsiteForm, *ent.OnsiteFormVersion, error) {
	form, row, err := publishedVersion(ctx, s, id, version)
	if err != nil {
		return nil, nil, err
	}
	if form.ArchivedAt != nil {
		return nil, nil, ErrSubmissionClosed
	}
	if row.PublicationState == definitionstate.PublicationStateLive && form.ActivityState == definitionstate.ActivityStateActive {
		return form, row, nil
	}
	if row.CompletionDeadline != nil && now.Before(*row.CompletionDeadline) {
		return form, row, nil
	}
	return nil, nil, ErrSubmissionClosed
}

func publishedVersion(ctx context.Context, s *ent.Scoped, id, version int64) (*ent.OnsiteForm, *ent.OnsiteFormVersion, error) {
	form, err := s.OnsiteForm().QueryWithArchived().Where(onsiteform.ID(id)).Only(ctx)
	if err != nil {
		return nil, nil, db.NotFoundAs(err, ErrNotFound)
	}
	row, err := s.OnsiteFormVersion().Query().Where(
		onsiteformversion.ID(version), onsiteformversion.OnsiteFormID(id), onsiteformversion.PublishedAtNotNil(),
	).Only(ctx)
	if err != nil {
		return nil, nil, db.NotFoundAs(err, ErrNotFound)
	}
	return form, row, nil
}
