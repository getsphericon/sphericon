package automations

import (
	"context"
	"errors"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/segment"
	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/domain/contacts/segments"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
)

var errSegmentReadRequired = validation.Denied("automations: selecting a Segment requires Segment read access", i18n.ErrorsTokenScopeRequired)

// SegmentTrigger enrolls on an observed crossing into a Segment (ADR 0316, amending ADR 0303). It
// names the Segment and no copy of it. A draft follows the Segment's latest version, so its Version
// is nil; the live version holds the one Publish pinned. Only the module fills Version.
type SegmentTrigger struct {
	SegmentID     int64
	Version       *int64
	AuthorizeRead func() error
}

// withTriggerSegment loads the Segment a Segment entry Trigger names, as its live reference: its id,
// current name and archive time, which a response shows beside the Trigger (ADR 0316).
func withTriggerSegment(q *ent.AutomationVersionQuery) {
	q.WithTriggerSegment(segments.SelectRef)
}

// chooseSegment checks a draft write that names a Segment: the writer may read Segments, and a
// Segment not chosen before is one of the Workspace's that is not archived. The draft follows the
// latest version, whatever the base version pinned.
func (m *Module) chooseSegment(ctx context.Context, s *ent.Scoped, previous Trigger, selected SegmentTrigger) (SegmentTrigger, error) {
	if selected.AuthorizeRead == nil {
		return SegmentTrigger{}, errSegmentReadRequired
	}
	if err := selected.AuthorizeRead(); err != nil {
		return SegmentTrigger{}, err
	}
	id := selected.SegmentID
	if previous, ok := previous.(SegmentTrigger); ok && previous.SegmentID == id {
		return SegmentTrigger{SegmentID: id}, nil
	}
	exists, err := s.Segment().Query().Where(segment.ID(id)).Exist(ctx)
	if err != nil {
		return SegmentTrigger{}, err
	}
	if !exists {
		return SegmentTrigger{}, ErrInvalidTrigger.Reason(validation.Nested(fieldname.Trigger, fieldname.SegmentID), "the Segment is unavailable in this Workspace", "")
	}
	return SegmentTrigger{SegmentID: id}, nil
}

// pinnedCondition is the Condition of a version's Segment entry Trigger: the pinned version's, or the
// latest one's while it follows the Segment (a draft).
func pinnedCondition(ctx context.Context, s *ent.Scoped, v *ent.AutomationVersion) (conditiontree.Segment, error) {
	return segments.NewVersions().ConditionOf(ctx, s, *v.TriggerSegmentID, v.TriggerSegmentVersion)
}

// pinSegment pins the Segment's latest version on the version a Publish made live, and the version
// it observes from then on.
func pinSegment(ctx context.Context, l *ent.WorkspaceLocked, version *ent.AutomationVersion) error {
	latest, err := l.Scope().Segment().QueryWithArchived().Where(segment.ID(*version.TriggerSegmentID)).Select(segment.FieldVersion).Only(ctx)
	if err != nil {
		return err
	}
	if err := l.AutomationVersion().UpdateOneID(version.ID).SetTriggerSegmentVersion(latest.Version).Exec(ctx); err != nil {
		return err
	}
	version.TriggerSegmentVersion = &latest.Version
	return nil
}

// samePin reports whether two live versions observe the same version of the same Segment.
func samePin(a, b *ent.AutomationVersion) bool {
	return a.TriggerSegmentID != nil && b.TriggerSegmentID != nil && *a.TriggerSegmentID == *b.TriggerSegmentID &&
		a.TriggerSegmentVersion != nil && b.TriggerSegmentVersion != nil && *a.TriggerSegmentVersion == *b.TriggerSegmentVersion
}

func (m *Module) checkSegment(ctx context.Context, s *ent.Scoped, cond conditiontree.Segment) error {
	if _, err := condition.ObserveSegmentEntry(cond); err != nil {
		return segmentConditionError(err)
	}
	_, err := m.conditions.Compile(ctx, s, cond)
	return segmentConditionError(err)
}

func segmentConditionError(err error) error {
	path := validation.Nested(fieldname.Trigger, fieldname.Condition)
	if fields, ok := errors.AsType[*validation.FieldsError](err); ok {
		return fields.Under(path)
	}
	if errors.Is(err, condition.ErrInvalid) {
		return ErrInvalidTrigger.On(path).With(err.Error())
	}
	return err
}

// refuseArchivedSegment refuses a Publish of a Segment entry Trigger whose Segment is archived when the
// Publish would pin a new version of it: an archived Segment takes no new use (ADR 0326, amending
// ADR 0316). A Publish that keeps the version the live version already pins passes, so a live
// Automation keeps its Segment through an archive.
func refuseArchivedSegment(ctx context.Context, s *ent.Scoped, live, version *ent.AutomationVersion) error {
	latest, err := s.Segment().QueryWithArchived().Where(segment.ID(*version.TriggerSegmentID)).
		Select(segment.FieldVersion, segment.FieldArchivedAt).Only(ctx)
	if err != nil {
		return err
	}
	if latest.ArchivedAt == nil {
		return nil
	}
	if live != nil && live.TriggerSegmentID != nil && *live.TriggerSegmentID == *version.TriggerSegmentID &&
		live.TriggerSegmentVersion != nil && *live.TriggerSegmentVersion == latest.Version {
		return nil
	}
	return ErrInvalidTrigger.Reason(validation.Nested(fieldname.Trigger, fieldname.SegmentID), "the Segment is archived", "")
}
