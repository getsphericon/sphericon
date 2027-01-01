package onsiteforms

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/onsiteform"
	"github.com/getsphericon/sphericon/ent/onsiteformversion"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/confirmations"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/contacts/visitors"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/stateless/botcheck"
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
	"github.com/getsphericon/sphericon/internal/vocabulary/createdvia"
	"github.com/getsphericon/sphericon/internal/vocabulary/definitionstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/onsiteformdef"
)

const completionWindow = time.Hour

var (
	ErrAnswers          = errors.New("onsiteforms: answers do not fit the displayed version")
	ErrSubmissionClosed = errors.New("onsiteforms: the displayed version is closed to submissions")
	// ErrEmailDomainNoMail is an address whose domain cannot receive mail (ADR 0117).
	ErrEmailDomainNoMail = validation.RefuseField(fieldname.Email, "onsiteforms: the email's domain does not accept mail", i18n.ErrorsEmailDomainNoMail)
)

// EmailTypoError asks the visitor to review the address before the filling is accepted.
type EmailTypoError struct {
	SuggestedEmail string
}

func (*EmailTypoError) Error() string { return "onsiteforms: email address needs review" }

type Submission struct {
	Filling

	Proof         Proof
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

func (m *Submissions) Accept(ctx context.Context, s *scoped.Scoped, in Submission) error {
	in.FillingID = strings.TrimSpace(in.FillingID)
	if in.Device == "" {
		in.Device = onsiteformdef.FigureDeviceUnknown
	}
	issued, proven := m.verifyProof(s, in.Filling, in.Proof)
	if !proven {
		return ErrProof
	}
	// The proof comes first: it is refused, while a caught submit is answered as anyone's (ADR 0315).
	caught := botcheck.Caught(in.Honeypot, m.now().Sub(issued))
	filling := submittedFilling{module: m, input: in, admission: m.contacts.EmailAdmission(ctx, in.Email)}
	return m.bus.WithinWorkspaceLockTx(ctx, s, func(l *scoped.WorkspaceLocked) error {
		now := m.now()
		form, version, err := submissionVersion(ctx, l.Scope(), in.ID, in.Version, now)
		if err != nil {
			return err
		}
		if caught {
			return m.recordSpamIn(ctx, l.Scope(), filling, version.Content, figureBucket{form: form.ID, version: version.ID, device: in.Device})
		}
		ev := &orchestrationevents.OnsiteFormSubmitted{
			WorkspaceID: s.WorkspaceID(),
			DedupID:     events.DedupKey("onsite_form", s.WorkspaceID(), in.FillingID),
			Properties:  formProperties(form, version, onsiteformdef.StepCapture, in.Device),
			OccurredAt:  now,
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
			// Keep the submit and its Orders on the same day if the Workspace later changes zones.
			day, err := dayOf(ctx, l.Scope(), now)
			if err != nil {
				return false, err
			}
			ev.Properties["reportDay"] = day
			err = (figureBucket{form: form.ID, version: version.ID, device: in.Device}).recordDayIn(ctx, l.Scope(), day, figures)
			return err == nil, err
		})
	})
}

// formProperties are the Event properties naming the displayed version, its step and the device.
func formProperties(form *ent.OnsiteForm, version *ent.OnsiteFormVersion, step onsiteformdef.Step, device onsiteformdef.FigureDevice) map[string]any {
	return map[string]any{
		"formId": convert.ID[string](form.ID), "formName": form.Name,
		"versionId": convert.ID[string](version.ID), "version": version.Version,
		"step": string(step), "device": string(device),
	}
}

// recordSpamIn counts a caught filling once in the daily figures and writes nothing else. Its answers
// are refused as anyone's are, so the response tells a bot nothing of the checks.
func (m *Submissions) recordSpamIn(ctx context.Context, s *scoped.Scoped, filling submittedFilling, content onsiteformdef.Content, bucket figureBucket) error {
	if _, err := filling.checkIn(content); err != nil {
		return err
	}
	// The solved proof of one filling can be sent again at no cost, so the filling counts once.
	first, err := m.bus.ClaimReceiptIn(ctx, s, "onsite_form.spam", filling.input.FillingID)
	if err != nil || !first {
		return err
	}
	return bucket.recordIn(ctx, s, m.now(), Figures{Spam: 1})
}

type submittedFilling struct {
	module    *Submissions
	input     Submission
	admission contacts.EmailAdmission
}

// checkedFilling is the answers of a filling as the displayed version takes them.
type checkedFilling struct {
	answers onsiteformdef.Answers
	// firstName, visitorID and email are empty when the filling gives none.
	firstName, visitorID, email string
}

// checkIn reads whether the answers fit the displayed version and its checks, and writes nothing.
func (f submittedFilling) checkIn(content onsiteformdef.Content) (checkedFilling, error) {
	in := f.input
	answers, err := content.Answers()
	if err != nil {
		return checkedFilling{}, err
	}
	checked := checkedFilling{answers: answers, firstName: strings.TrimSpace(lo.FromPtr(in.FirstName))}
	if err := validation.MaxLength(fieldname.FirstName, checked.firstName, onsiteformsbounds.FirstNameMaxLength); err != nil {
		return checkedFilling{}, err
	}
	if in.VisitorID != "" {
		if checked.visitorID, err = visitors.VisitorID(in.VisitorID); err != nil {
			return checkedFilling{}, err
		}
	}
	if (!answers.FirstName && in.FirstName != nil) || (in.Permission != nil && answers.PermissionStatement == "") ||
		(!answers.Email && in.Email != "") {
		return checkedFilling{}, ErrAnswers
	}
	if !answers.Email {
		return checked, nil
	}
	email, err := validation.ParseEmail(fieldname.Email, in.Email)
	if err != nil {
		return checkedFilling{}, err
	}
	checked.email = email.String()
	if in.ReviewedEmail != in.Email {
		if suggestion := addresscheck.SuggestEmail(in.Email); suggestion != "" {
			// Returning an error rolls back the receipt reservation so the same filling can retry.
			return checkedFilling{}, &EmailTypoError{SuggestedEmail: suggestion}
		}
	}
	// A refusal rolls back the receipt reservation too, so the filling can retry with another address.
	// Unlike the intake, a form refuses a held address as a new one: its visitor is anonymous.
	if f.admission.TakesNoMail() {
		return checkedFilling{}, ErrEmailDomainNoMail
	}
	return checked, nil
}

func (f submittedFilling) recordIn(ctx context.Context, s *scoped.Scoped, content onsiteformdef.Content, ev *orchestrationevents.OnsiteFormSubmitted, figures *Figures) error {
	m, in := f.module, f.input
	checked, err := f.checkIn(content)
	if err != nil {
		return err
	}
	in.VisitorID = checked.visitorID
	answers, firstName := checked.answers, checked.firstName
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
	input := contacts.UpsertInput{Email: new(checked.email), Claimed: true}
	if firstName != "" {
		input.FirstName = patch.Set(firstName)
		ev.Properties["firstName"] = firstName
	}
	res, err := m.contacts.UpsertIn(ctx, s, createdvia.OnsiteForm, input)
	if err != nil {
		return err
	}
	ev.ContactID, ev.Email = res.Contact.ID, checked.email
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
		ContactID: ev.ContactID, Destination: checked.email, WorkspaceID: s.WorkspaceID(),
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

func (m *SubmissionConfirmations) observeIn(ctx context.Context, s *scoped.Scoped, target linktarget.Confirmation, at time.Time) error {
	ask, err := m.consent.ObserveForm(ctx, s, target, at)
	if err != nil || !ask {
		return err
	}
	setUp, err := m.requests.AskByFormIn(ctx, s, target)
	if err != nil || setUp {
		return err
	}
	return m.consent.GrantFormPermission(ctx, s, target, at)
}

// submissionVersion keeps a formerly visible version eligible briefly while its open displays finish.
func submissionVersion(ctx context.Context, s *scoped.Scoped, id, version int64, now time.Time) (*ent.OnsiteForm, *ent.OnsiteFormVersion, error) {
	form, row, err := publishedVersion(ctx, s, id, version, onsiteformversion.FieldVersion, onsiteformversion.FieldContent,
		onsiteformversion.FieldPublicationState, onsiteformversion.FieldCompletionDeadline)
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

// publishedVersion reads the form and, of its published version, the columns the caller names.
func publishedVersion(ctx context.Context, s *scoped.Scoped, id, version int64, columns ...string) (*ent.OnsiteForm, *ent.OnsiteFormVersion, error) {
	form, err := s.OnsiteForm().QueryWithArchived().Where(onsiteform.ID(id)).Only(ctx)
	if err != nil {
		return nil, nil, db.NotFoundAs(err, ErrNotFound)
	}
	row, err := s.OnsiteFormVersion().Query().Where(
		onsiteformversion.ID(version), onsiteformversion.OnsiteFormID(id), onsiteformversion.PublishedAtNotNil(),
	).Select(columns...).Only(ctx)
	if err != nil {
		return nil, nil, db.NotFoundAs(err, ErrNotFound)
	}
	return form, row, nil
}
