package automations

import (
	"context"
	"errors"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/segment"
	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/segmenttrigger"
)

var errSegmentReadRequired = validation.Denied("automations: selecting a Segment requires Segment read access", i18n.ErrorsTokenScopeRequired)

// SegmentTrigger enrolls on an observed crossing into the reviewed audience. A draft write
// supplies the source id and whether to refresh. Only the module fills the reviewed copy.
type SegmentTrigger struct {
	Snapshot      segmenttrigger.Snapshot
	Refresh       bool
	AuthorizeRead func() error
}

func (m *Module) reviewSegment(ctx context.Context, s *ent.Scoped, previous Trigger, selected SegmentTrigger) (SegmentTrigger, error) {
	if selected.AuthorizeRead == nil {
		return SegmentTrigger{}, errSegmentReadRequired
	}
	if err := selected.AuthorizeRead(); err != nil {
		return SegmentTrigger{}, err
	}
	id := selected.Snapshot.SegmentID
	if previous, ok := previous.(SegmentTrigger); ok && previous.Snapshot.SegmentID == id && !selected.Refresh {
		return previous, nil
	}
	source, err := s.Segment().Query().Where(segment.ID(id)).Only(ctx)
	if ent.IsNotFound(err) {
		return SegmentTrigger{}, ErrInvalidTrigger.Reason(validation.Nested(fieldname.Trigger, fieldname.SegmentID), "the Segment is unavailable in this Workspace", "")
	}
	if err != nil {
		return SegmentTrigger{}, err
	}
	return SegmentTrigger{Snapshot: segmenttrigger.Snapshot{
		SegmentID: source.ID, Name: source.Name, Revision: source.Revision, Condition: source.Condition,
	}}, nil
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
