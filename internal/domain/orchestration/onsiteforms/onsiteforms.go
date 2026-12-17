// Package onsiteforms owns the draft and publication lifecycle of On-site forms.
package onsiteforms

import (
	"context"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/onsiteform"
	"github.com/getsphericon/sphericon/ent/onsiteformversion"
	"github.com/getsphericon/sphericon/internal/domain/contacts/segments"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/versioneddefinition"
	"github.com/getsphericon/sphericon/internal/domain/sending/knownhosts"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/bounds/onsiteformsbounds"
	"github.com/getsphericon/sphericon/internal/kernel/contenthosts"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/authortable"
	"github.com/getsphericon/sphericon/internal/vocabulary/onsiteformdef"
)

var (
	ErrNotFound         = validation.NotFound("onsiteforms: form not found", i18n.ErrorsOnsiteFormNotFound)
	errArchived         = validation.Conflict("onsiteforms: form archived", i18n.ErrorsOnsiteFormArchived)
	errNothingToPublish = validation.Conflict("onsiteforms: no version to publish", i18n.ErrorsOnsiteFormNothingToPublish)
	errNothingToRevert  = validation.Conflict("onsiteforms: no draft to revert", i18n.ErrorsOnsiteFormNothingToRevert)
	errRevisionChanged  = validation.Conflict("onsiteforms: revision changed", i18n.ErrorsOnsiteFormRevisionChanged).Coded(validation.CodeRevisionChanged)
)

// Definition is the body of a form version.
type Definition struct {
	Content      onsiteformdef.Content
	DisplayRules onsiteformdef.Rules
	Audience     onsiteformdef.Audience
	SegmentID    *int64
}

// Module stores drafts and publishes immutable versions of On-site forms.
type Module struct {
	life     *versioneddefinition.Lifecycle[ent.OnsiteForm, ent.OnsiteFormVersion, Definition, Definition]
	segments *segments.Module
}

func New(bus *events.Bus, hosts *knownhosts.Module, segmentStore *segments.Module, now func() time.Time) *Module {
	approval := versioneddefinition.NewApproval[ent.OnsiteForm, ent.OnsiteFormVersion](
		func(s *ent.Scoped) versioneddefinition.Authors { return s.OnsiteFormAuthor() },
		// Plain-text popups cannot reference external hosts.
		func(_, _ *ent.OnsiteFormVersion) ([]contenthosts.Host, error) { return nil, nil }, hosts, now,
	)
	life := versioneddefinition.New(bus, versioned{now: now, segments: segmentStore}, approval, versioneddefinition.Errors{
		NotFound:         ErrNotFound,
		Archived:         errArchived,
		NothingToPublish: errNothingToPublish,
		NothingToRevert:  errNothingToRevert,
		RevisionChanged:  errRevisionChanged,
	}, now)
	return &Module{life: life, segments: segmentStore}
}

type CreateInput struct {
	Name       string
	Format     onsiteform.Format
	Definition Definition
}

func (m *Module) Create(ctx context.Context, s *ent.Scoped, input CreateInput) (*ent.OnsiteForm, error) {
	name, err := validation.Name(input.Name)
	if err != nil {
		return nil, err
	}
	create := func(ctx context.Context, ts *ent.Scoped) (int64, error) {
		form, err := ts.OnsiteForm().Create().SetName(name).SetFormat(input.Format).SetActivityState(onsiteform.ActivityStateInactive).Save(ctx)
		if err != nil {
			return 0, err
		}
		return form.ID, nil
	}
	return m.life.Create(ctx, s, create, input.Definition)
}

// UpdateInput replaces the name and the next draft.
type UpdateInput struct {
	Name       string
	Definition Definition
}

func (m *Module) Update(ctx context.Context, s *ent.Scoped, id int64, input UpdateInput) (*ent.OnsiteForm, error) {
	name, err := validation.Name(input.Name)
	if err != nil {
		return nil, err
	}
	return m.life.Edit(ctx, s, id, versioneddefinition.EditInput[ent.OnsiteForm, ent.OnsiteFormVersion, Definition]{Name: &name, Edit: input.Definition})
}

func (m *Module) Publish(ctx context.Context, s *ent.Scoped, id, revision int64) (*ent.OnsiteForm, error) {
	return m.life.Publish(ctx, s, id, revision)
}

func (m *Module) Deactivate(ctx context.Context, s *ent.Scoped, id int64) (*ent.OnsiteForm, error) {
	return m.life.Deactivate(ctx, s, id)
}

func (m *Module) Archive(ctx context.Context, s *ent.Scoped, id int64) (*ent.OnsiteForm, error) {
	return m.life.Archive(ctx, s, id)
}

func (m *Module) Unarchive(ctx context.Context, s *ent.Scoped, id int64) (*ent.OnsiteForm, error) {
	return m.life.Unarchive(ctx, s, id)
}

type versioned struct {
	now      func() time.Time
	segments *segments.Module
}

func (versioned) Store(s *ent.Scoped) ent.VersionedStore[ent.OnsiteForm, ent.OnsiteFormVersion] {
	return s.OnsiteForm().VersionedStore()
}

func (versioned) Merge(ctx context.Context, l *ent.WorkspaceLocked, _ *ent.OnsiteFormVersion, in Definition) (Definition, error) {
	if err := validation.Length(fieldname.Definition+"."+fieldname.Title, in.Content.Title, onsiteformsbounds.TitleMinLength, onsiteformsbounds.TitleMaxLength); err != nil {
		return Definition{}, err
	}
	if err := validation.MaxLength(fieldname.Definition+"."+fieldname.Description, in.Content.Description, onsiteformsbounds.DescriptionMaxLength); err != nil {
		return Definition{}, err
	}
	if err := validation.Range(fieldname.Definition+"."+fieldname.DelaySeconds, int(in.DisplayRules.DelaySeconds), onsiteformsbounds.DelaySecondsMin, onsiteformsbounds.DelaySecondsMax); err != nil {
		return Definition{}, err
	}
	if in.Audience.UsesSegment() != (in.SegmentID != nil) {
		return Definition{}, validation.RefuseField(fieldname.Definition+"."+fieldname.SegmentID, "onsiteforms: segmentId is required only for Segment audiences", i18n.ErrorsSegmentInvalid)
	}
	if err := validation.MaxLength(fieldname.Definition+"."+fieldname.PermissionStatement, in.Content.PermissionStatement, onsiteformsbounds.PermissionStatementMaxLength); err != nil {
		return Definition{}, err
	}
	if !in.Content.Email && (in.Content.FirstName || in.Content.PermissionStatement != "") {
		return Definition{}, validation.RefuseField(fieldname.Email, "onsiteforms: an email field is required for the first name and permission fields", i18n.ErrorsEmailRequired)
	}
	if err := validation.Range(fieldname.Definition+"."+fieldname.ScrollPercent, int(in.DisplayRules.ScrollPercent), onsiteformsbounds.ScrollPercentMin, onsiteformsbounds.ScrollPercentMax); err != nil {
		return Definition{}, err
	}
	if err := validation.Min(fieldname.Definition+"."+fieldname.MinPages, int(in.DisplayRules.MinPages), onsiteformsbounds.MinPagesMin); err != nil {
		return Definition{}, err
	}
	// Zero is the omitted value. The published rule then uses the default.
	if days := in.DisplayRules.CloseFrequencyDays; days != 0 {
		if err := validation.Min(fieldname.Definition+"."+fieldname.CloseFrequencyDays, int(days), onsiteformsbounds.CloseFrequencyDaysMin); err != nil {
			return Definition{}, err
		}
	}
	if schedule := in.DisplayRules.Schedule; schedule != (onsiteformdef.Schedule{}) {
		zone, err := formScheduleZone(ctx, l.Scope())
		if err != nil {
			return Definition{}, err
		}
		if _, _, err := formScheduleTimes(schedule, zone); err != nil {
			return Definition{}, err
		}
	}
	return in, nil
}

func (versioned) Equal(v *ent.OnsiteFormVersion, def Definition) bool {
	return v.Content == def.Content && v.DisplayRules == def.DisplayRules && v.Audience == def.Audience && sameSegment(v.SegmentID, def.SegmentID)
}

func sameSegment(a, b *int64) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

func (versioned) Write(ctx context.Context, l *ent.WorkspaceLocked, id int64, number int, draft *ent.OnsiteFormVersion, def Definition) (int64, error) {
	if draft != nil {
		write := l.OnsiteFormVersion().UpdateOneID(draft.ID).
			SetContent(def.Content).SetDisplayRules(def.DisplayRules).SetAudience(def.Audience)
		if def.SegmentID == nil {
			write.ClearSegmentID()
		} else {
			write.SetSegmentID(*def.SegmentID)
		}
		return draft.ID, write.Exec(ctx)
	}
	v, err := l.OnsiteFormVersion().Create().SetOnsiteFormID(id).SetVersion(number).
		SetPublicationState(onsiteformversion.PublicationStateDraft).
		SetContent(def.Content).SetDisplayRules(def.DisplayRules).SetAudience(def.Audience).SetNillableSegmentID(def.SegmentID).Save(ctx)
	if err != nil {
		return 0, err
	}
	return v.ID, nil
}

func (versioned) Publishable(context.Context, *ent.WorkspaceLocked, *ent.OnsiteForm, *ent.OnsiteFormVersion) error {
	return nil
}

func (versioned) Archivable(ctx context.Context, l *ent.WorkspaceLocked, form *ent.OnsiteForm) error {
	// Revoke every grace period in the archive transaction so a restore cannot reopen one.
	_, err := l.OnsiteFormVersion().Update().
		Where(onsiteformversion.OnsiteFormID(form.ID), onsiteformversion.CompletionDeadlineNotNil()).
		ClearCompletionDeadline().Save(ctx)
	return err
}

func (v versioned) Published(ctx context.Context, l *ent.WorkspaceLocked, version, previousLive *ent.OnsiteFormVersion, wasActive bool) error {
	now := v.now()
	if wasActive && previousLive != nil && previousLive.ID != version.ID {
		if err := l.OnsiteFormVersion().UpdateOneID(previousLive.ID).SetCompletionDeadline(now.Add(completionWindow)).Exec(ctx); err != nil {
			return err
		}
	}
	write := l.OnsiteFormVersion().UpdateOneID(version.ID).SetPublishedAt(now).ClearCompletionDeadline()
	// Reactivation keeps the Condition of the previously approved version.
	if version.PublishedAt == nil && version.SegmentID != nil {
		segment, err := v.segments.Get(ctx, l.Scope(), *version.SegmentID)
		if err != nil {
			return err
		}
		if err := segments.RefuseArchived(segment); err != nil {
			return err
		}
		write.SetAudienceCondition(&segment.Condition)
	}
	return write.Exec(ctx)
}

func (v versioned) Deactivated(ctx context.Context, l *ent.WorkspaceLocked, liveID int64) error {
	return l.OnsiteFormVersion().UpdateOneID(liveID).SetCompletionDeadline(v.now().Add(completionWindow)).Exec(ctx)
}

var _ = db.Declare(
	db.Fault(authortable.UnapprovedIndex("OnsiteForm"), authortable.UnapprovedFault),
	db.Fault("onsite_form_versions_workspace_id_onsite_form_id_version", "the shared lifecycle numbers versions under the Workspace lock"),
	db.Fault("onsite_form_versions_one_live", "the shared lifecycle demotes the old live version before promoting a draft"),
	db.Fault("onsite_form_versions_one_draft", "the shared lifecycle creates a draft only if the form has none"),
)
