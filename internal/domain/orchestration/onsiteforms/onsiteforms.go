// Package onsiteforms owns the draft and publication lifecycle of On-site forms.
package onsiteforms

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/getsphericon/sphericon/internal/vocabulary/definitionstate"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/onsiteformversion"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/domain/contacts/segments"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/versioneddefinition"
	"github.com/getsphericon/sphericon/internal/domain/sending/knownhosts"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/bounds/onsiteformsbounds"
	"github.com/getsphericon/sphericon/internal/kernel/contenthosts"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/optional"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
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
	bus      *events.Bus
	revenues *orders.Revenues
	life     *versioneddefinition.Lifecycle[ent.OnsiteForm, ent.OnsiteFormVersion, Definition, Definition]
	segments *segments.Module
	cipher   *secrets.Cipher
	now      func() time.Time
}

func New(bus *events.Bus, hosts *knownhosts.Module, segmentStore *segments.Module, revenues *orders.Revenues, cipher *secrets.Cipher, now func() time.Time) *Module {
	approval := versioneddefinition.NewApproval[ent.OnsiteForm, ent.OnsiteFormVersion](
		func(s *scoped.Scoped) versioneddefinition.Authors { return s.OnsiteFormAuthor() },
		formHosts, hosts, now,
	)
	life := versioneddefinition.New(bus, versioned{now: now, segments: segmentStore}, approval, versioneddefinition.Errors{
		NotFound:         ErrNotFound,
		Archived:         errArchived,
		NothingToPublish: errNothingToPublish,
		NothingToRevert:  errNothingToRevert,
		RevisionChanged:  errRevisionChanged,
	}, now)
	return &Module{bus: bus, revenues: revenues, life: life, segments: segmentStore, cipher: cipher, now: now}
}

func formHosts(_, version *ent.OnsiteFormVersion) ([]contenthosts.Host, error) {
	links, images, err := version.Content.TargetHosts()
	if err != nil {
		return nil, err
	}
	refs := make([]contenthosts.Ref, 0, len(links)+len(images))
	for _, host := range links {
		refs = append(refs, contenthosts.Ref{Host: host, Use: contenthosts.Link})
	}
	for _, host := range images {
		refs = append(refs, contenthosts.Ref{Host: host, Use: contenthosts.Image})
	}
	return contenthosts.List(refs), nil
}

type CreateInput struct {
	Name       string
	Format     onsiteformdef.Format
	Definition Definition
}

func (m *Module) Create(ctx context.Context, s *scoped.Scoped, input CreateInput) (*ent.OnsiteForm, error) {
	name, err := validation.Name(input.Name)
	if err != nil {
		return nil, err
	}
	create := func(ctx context.Context, ts *scoped.Scoped) (int64, error) {
		form, err := ts.OnsiteForm().Create().SetName(name).SetFormat(input.Format).SetActivityState(definitionstate.ActivityStateInactive).Save(ctx)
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

func (m *Module) Update(ctx context.Context, s *scoped.Scoped, id int64, input UpdateInput) (*ent.OnsiteForm, error) {
	name, err := validation.Name(input.Name)
	if err != nil {
		return nil, err
	}
	return m.life.Edit(ctx, s, id, versioneddefinition.EditInput[ent.OnsiteForm, ent.OnsiteFormVersion, Definition]{Name: &name, Edit: input.Definition})
}

func (m *Module) Publish(ctx context.Context, s *scoped.Scoped, id, revision int64) (*ent.OnsiteForm, error) {
	return m.life.Publish(ctx, s, id, revision)
}

// Review is what a Publish would approve and what then follows a submit.
type Review struct {
	versioneddefinition.Review

	// AfterSubmit is nil for a version that asks for no email.
	AfterSubmit *AfterSubmit
}

// Review reads the Authors, hosts and Revision of the saved version a Publish would approve.
func (m *Module) Review(ctx context.Context, s *scoped.Scoped, id int64) (Review, error) {
	result, err := m.life.Review(ctx, s, id)
	if err != nil {
		return Review{}, err
	}
	after, err := afterSubmit(ctx, s, result.Version.Content)
	return Review{Review: result.Review, AfterSubmit: after}, err
}

// Revert drops the saved draft and its pending approvals while leaving the live version in place.
func (m *Module) Revert(ctx context.Context, s *scoped.Scoped, id, revision int64) (*ent.OnsiteForm, error) {
	return m.life.Revert(ctx, s, id, &revision)
}

func (m *Module) Deactivate(ctx context.Context, s *scoped.Scoped, id int64) (*ent.OnsiteForm, error) {
	return m.life.Deactivate(ctx, s, id)
}

func (m *Module) Archive(ctx context.Context, s *scoped.Scoped, id int64) (*ent.OnsiteForm, error) {
	return m.life.Archive(ctx, s, id)
}

func (m *Module) Unarchive(ctx context.Context, s *scoped.Scoped, id int64) (*ent.OnsiteForm, error) {
	return m.life.Unarchive(ctx, s, id)
}

type versioned struct {
	now      func() time.Time
	segments *segments.Module
}

func (versioned) Store(s *scoped.Scoped) scoped.VersionedStore[ent.OnsiteForm, ent.OnsiteFormVersion] {
	return s.OnsiteForm().VersionedStore()
}

func (v versioned) Merge(ctx context.Context, l *scoped.WorkspaceLocked, _ *ent.OnsiteFormVersion, in Definition) (Definition, error) {
	if err := validation.Range(fieldname.Definition+"."+fieldname.DelaySeconds, int(in.DisplayRules.DelaySeconds), onsiteformsbounds.DelaySecondsMin, onsiteformsbounds.DelaySecondsMax); err != nil {
		return Definition{}, err
	}
	if in.Audience.UsesSegment() != (in.SegmentID != nil) {
		return Definition{}, validation.RefuseField(fieldname.Definition+"."+fieldname.SegmentID, "onsiteforms: segmentId is required only for Segment audiences", i18n.ErrorsSegmentInvalid)
	}
	if in.SegmentID != nil {
		// The key to the Segment within the Workspace is the fault behind this refusal: a Segment of another
		// Workspace or a missing one is refused at its field, not at Publish (ADR 0316).
		if _, err := v.segments.Get(ctx, l.Scope(), *in.SegmentID); err != nil {
			if errors.Is(err, segments.ErrNotFound) {
				return Definition{}, validation.RefuseField(fieldname.Definition+"."+fieldname.SegmentID, "onsiteforms: segment not found", i18n.ErrorsSegmentNotFound)
			}
			return Definition{}, err
		}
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
	return v.Content.Equal(def.Content) && v.DisplayRules == def.DisplayRules && v.Audience == def.Audience && optional.Equal(v.SegmentID, def.SegmentID)
}

func (versioned) Write(ctx context.Context, l *scoped.WorkspaceLocked, id int64, number int, draft *ent.OnsiteFormVersion, def Definition) (int64, error) {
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
		SetPublicationState(definitionstate.PublicationStateDraft).
		SetContent(def.Content).SetDisplayRules(def.DisplayRules).SetAudience(def.Audience).SetNillableSegmentID(def.SegmentID).Save(ctx)
	if err != nil {
		return 0, err
	}
	return v.ID, nil
}

// issueMessages words each reason a form's document is refused for.
var issueMessages = map[onsiteformdef.Reason]i18n.ID{
	onsiteformdef.ReasonDocument:     i18n.ErrorsOnsiteFormDocument,
	onsiteformdef.ReasonBlock:        i18n.ErrorsOnsiteFormBlock,
	onsiteformdef.ReasonBlockIDs:     i18n.ErrorsOnsiteFormBlockIds,
	onsiteformdef.ReasonPlainText:    i18n.ErrorsOnsiteFormPlainText,
	onsiteformdef.ReasonURL:          i18n.ErrorsOnsiteFormUrl,
	onsiteformdef.ReasonOnce:         i18n.ErrorsOnsiteFormOnce,
	onsiteformdef.ReasonEmailField:   i18n.ErrorsOnsiteFormEmailField,
	onsiteformdef.ReasonSubmitButton: i18n.ErrorsOnsiteFormSubmitButton,
	onsiteformdef.ReasonSuccess:      i18n.ErrorsOnsiteFormSuccess,
}

func (versioned) Publishable(ctx context.Context, l *scoped.WorkspaceLocked, form *ent.OnsiteForm, version *ent.OnsiteFormVersion) error {
	issue, err := version.Content.Check(form.Format.RequiresSignup())
	if err != nil {
		return err
	}
	// An embedded form with no placement would never show on any page.
	if issue == nil && form.Format == onsiteformdef.FormatEmbedded && strings.TrimSpace(version.DisplayRules.Placement) == "" {
		return validation.RefuseField(fieldname.Definition+"."+fieldname.Placement, "onsiteforms: an embedded form needs a placement", i18n.ErrorsOnsiteFormPlacement)
	}
	if issue == nil {
		return requireConfirmationEmail(ctx, l, version)
	}
	field := fieldname.Definition + "." + fieldname.Content + issue.Path
	return validation.RefuseField(field, "onsiteforms: invalid document", issueMessages[issue.Reason])
}

func (versioned) Archivable(ctx context.Context, l *scoped.WorkspaceLocked, form *ent.OnsiteForm) error {
	// Revoke every grace period in the archive transaction so a restore cannot reopen one.
	_, err := l.OnsiteFormVersion().Update().
		Where(onsiteformversion.OnsiteFormID(form.ID), onsiteformversion.CompletionDeadlineNotNil()).
		ClearCompletionDeadline().Save(ctx)
	return err
}

func (v versioned) Published(ctx context.Context, l *scoped.WorkspaceLocked, version, previousLive *ent.OnsiteFormVersion, wasActive bool) error {
	now := v.now()
	if wasActive && previousLive != nil && previousLive.ID != version.ID {
		if err := l.OnsiteFormVersion().UpdateOneID(previousLive.ID).SetCompletionDeadline(now.Add(completionWindow)).Exec(ctx); err != nil {
			return err
		}
	}
	write := l.OnsiteFormVersion().UpdateOneID(version.ID).SetPublishedAt(now).ClearCompletionDeadline()
	// A draft pins the Segment's latest version when it is published, so publishing again adopts
	// it (ADR 0316); reactivating a version that was published keeps the pin it has.
	if version.PublishedAt == nil && version.SegmentID != nil {
		segment, err := v.segments.Get(ctx, l.Scope(), *version.SegmentID)
		if err != nil {
			return err
		}
		if err := segments.RefuseArchived(segment); err != nil {
			return err
		}
		write.SetSegmentVersion(segment.Version)
	}
	return write.Exec(ctx)
}

func (v versioned) Deactivated(ctx context.Context, l *scoped.WorkspaceLocked, liveID int64) error {
	return l.OnsiteFormVersion().UpdateOneID(liveID).SetCompletionDeadline(v.now().Add(completionWindow)).Exec(ctx)
}

var _ = db.Declare(
	db.Fault(authortable.UnapprovedIndex("OnsiteForm"), authortable.UnapprovedFault),
	db.Fault("onsite_form_versions_workspace_id_onsite_form_id_version", "the shared lifecycle numbers versions under the Workspace lock"),
	db.Fault("onsite_form_versions_one_live", "the shared lifecycle demotes the old live version before promoting a draft"),
	db.Fault("onsite_form_versions_one_draft", "the shared lifecycle creates a draft only if the form has none"),
)
