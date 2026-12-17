package onsiteforms

import (
	"context"
	"errors"
	"strings"
	"time"

	altcha "github.com/altcha-org/altcha-lib-go"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/onsiteform"
	"github.com/getsphericon/sphericon/ent/onsiteformversion"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/contacts/engagementtracking"
	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"
	"github.com/getsphericon/sphericon/internal/domain/contacts/visitors"
	"github.com/getsphericon/sphericon/internal/domain/sending/confirmationrequests"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/orchestrationevents"
	"github.com/getsphericon/sphericon/internal/kernel/bounds/onsiteformsbounds"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/onsiteformdef"
)

const completionWindow = time.Hour

var (
	ErrAnswers          = errors.New("onsiteforms: answers do not fit the displayed version")
	ErrSubmissionClosed = errors.New("onsiteforms: the displayed version is closed to submissions")
)

type Submission struct {
	Filling

	Proof      altcha.Payload
	VisitorID  string
	Email      string
	FirstName  string
	Permission bool
}

type Submissions struct {
	bus           *events.Bus
	contacts      *contacts.Module
	visitors      *visitors.Module
	tracking      *engagementtracking.Module
	now           func() time.Time
	proofSecret   string
	unsubs        *unsubscribes.Module
	confirmations *confirmationrequests.Module
}

func NewSubmissions(bus *events.Bus, people *contacts.Module, visitorStore *visitors.Module, tracking *engagementtracking.Module, unsubs *unsubscribes.Module, confirmations *confirmationrequests.Module, proofSecret string, now func() time.Time) *Submissions {
	return &Submissions{bus: bus, contacts: people, visitors: visitorStore, tracking: tracking, unsubs: unsubs, confirmations: confirmations, now: now, proofSecret: proofSecret}
}

func (m *Submissions) Accept(ctx context.Context, s *ent.Scoped, in Submission) error {
	in.FillingID = strings.TrimSpace(in.FillingID)
	if !m.verifyProof(s, in.Filling, in.Proof) {
		return ErrProof
	}
	return m.bus.WithinWorkspaceLockTx(ctx, s, func(l *ent.WorkspaceLocked, _ events.Publisher) error {
		version, err := submissionVersion(ctx, l.Scope(), in.ID, in.Version, m.now())
		if err != nil {
			return err
		}
		ev := &orchestrationevents.OnsiteFormSubmitted{
			WorkspaceID: s.WorkspaceID(),
			DedupID:     events.DedupKey("onsite_form", s.WorkspaceID(), in.FillingID),
			Properties:  map[string]any{"formId": convert.ID[string](in.ID), "versionId": convert.ID[string](in.Version)},
		}
		return m.bus.ReserveAndPublishIn(ctx, l.Scope(), ev, func(ctx context.Context, available bool) (bool, error) {
			if !available {
				return false, nil
			}
			err := m.recordFillingIn(ctx, l.Scope(), version.Content, in, ev)
			return err == nil, err
		})
	})
}

func (m *Submissions) recordFillingIn(ctx context.Context, s *ent.Scoped, content onsiteformdef.Content, in Submission, ev *orchestrationevents.OnsiteFormSubmitted) error {
	in.FirstName = strings.TrimSpace(in.FirstName)
	if err := validation.MaxLength(fieldname.FirstName, in.FirstName, onsiteformsbounds.FirstNameMaxLength); err != nil {
		return err
	}
	if in.VisitorID != "" {
		id, err := visitors.VisitorID(in.VisitorID)
		if err != nil {
			return err
		}
		in.VisitorID = id
	}
	if (!content.FirstName && in.FirstName != "") || (in.Permission && content.PermissionStatement == "") ||
		(!content.Email && in.Email != "") {
		return ErrAnswers
	}
	if content.PermissionStatement != "" {
		ev.Properties["permission"] = in.Permission
		ev.Properties["permissionStatement"] = content.PermissionStatement
	}
	if !content.Email {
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
	input := contacts.UpsertInput{Email: new(email.String()), Claimed: true}
	if in.FirstName != "" {
		input.FirstName = patch.Set(in.FirstName)
		ev.Properties["firstName"] = in.FirstName
	}
	res, err := m.contacts.UpsertIn(ctx, s, contact.SourceOnsiteForm, input)
	if err != nil {
		return err
	}
	ev.ContactID, ev.Email = res.Contact.ID, email.String()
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
	return m.recordEmailConsent(ctx, s, ev.ContactID, email.String(), in.Permission)
}

func (m *Submissions) recordEmailConsent(ctx context.Context, s *ent.Scoped, contactID int64, email string, engagementConsent bool) error {
	ws, err := s.Workspace(ctx)
	if err != nil {
		return err
	}
	optedOut, err := m.unsubs.OptedOutOfEverything(ctx, s, channels.Email, email)
	if err != nil {
		return err
	}
	if ws.RequireConfirmedOptIn || optedOut {
		target := linktarget.Confirmation{ContactID: contactID, Destination: email, WorkspaceID: ws.ID}
		if engagementConsent {
			target.FormEngagementConsentAt = m.now().Unix()
		}
		return m.confirmations.AskByFormIn(ctx, s, target)
	}
	if !engagementConsent {
		return nil
	}
	_, err = m.tracking.RecordIn(ctx, s, engagementtracking.RecordInput{
		Channel: channels.Email, Destination: email,
		State: engagementtracking.Granted, Provenance: engagementtracking.OnsiteForm,
	})
	if errors.Is(err, engagementtracking.ErrRefusalStands) {
		return nil
	}
	return err
}

// submissionVersion keeps a formerly visible version eligible briefly while its open displays finish.
func submissionVersion(ctx context.Context, s *ent.Scoped, id, version int64, now time.Time) (*ent.OnsiteFormVersion, error) {
	form, err := s.OnsiteForm().QueryWithArchived().Where(onsiteform.ID(id)).Only(ctx)
	if err != nil {
		return nil, db.NotFoundAs(err, ErrNotFound)
	}
	row, err := s.OnsiteFormVersion().Query().Where(
		onsiteformversion.ID(version), onsiteformversion.OnsiteFormID(id), onsiteformversion.PublishedAtNotNil(),
	).Only(ctx)
	if err != nil {
		return nil, db.NotFoundAs(err, ErrNotFound)
	}
	if form.ArchivedAt != nil {
		return nil, ErrSubmissionClosed
	}
	if row.PublicationState == onsiteformversion.PublicationStateLive && form.ActivityState == onsiteform.ActivityStateActive {
		return row, nil
	}
	if row.CompletionDeadline != nil && now.Before(*row.CompletionDeadline) {
		return row, nil
	}
	return nil, ErrSubmissionClosed
}
