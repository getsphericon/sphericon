package onsiteforms

import (
	"context"
	"errors"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/onsiteformversion"
	"github.com/getsphericon/sphericon/ent/visitor"
	"github.com/getsphericon/sphericon/internal/domain/contacts/segments"
	"github.com/getsphericon/sphericon/internal/domain/contacts/visitors"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/onsiteformdef"
)

// EligibleForms answers for the live versions the browser saw. It only reads an existing Visitor.
func (m *Module) EligibleForms(ctx context.Context, s *ent.Scoped, visitorID string, versionIDs []int64) ([]int64, error) {
	ids := []int64{}
	if len(versionIDs) == 0 {
		return ids, nil
	}
	versions, err := liveVersions(s).
		Where(onsiteformversion.IDIn(versionIDs...), onsiteformversion.AudienceNEQ(onsiteformdef.Everyone)).
		Select(onsiteformversion.FieldOnsiteFormID, onsiteformversion.FieldAudience, onsiteformversion.FieldSegmentID, onsiteformversion.FieldSegmentVersion).
		Order(onsiteformversion.ByOnsiteFormID()).All(ctx)
	if err != nil || len(versions) == 0 {
		return ids, err
	}

	visitorID, err = visitors.VisitorID(visitorID)
	if err != nil {
		return nil, err
	}
	person, err := audienceContact(ctx, s, visitorID)
	if err != nil && !ent.IsNotFound(err) {
		return nil, err
	}
	pinned, err := pinnedConditions(ctx, s, versions)
	if err != nil {
		return nil, err
	}
	for _, version := range versions {
		admitted, err := m.admits(ctx, s, version, pinned, person)
		if err != nil {
			return nil, err
		}
		if admitted {
			ids = append(ids, version.OnsiteFormID)
		}
	}
	return ids, nil
}

func (m *Module) admits(ctx context.Context, s *ent.Scoped, version *ent.OnsiteFormVersion, pinned map[segments.Pin]conditiontree.Segment, person int64) (bool, error) {
	switch version.Audience {
	case onsiteformdef.Everyone:
		return true, nil
	case onsiteformdef.Anonymous:
		return person == 0, nil
	case onsiteformdef.Known:
		return person != 0, nil
	case onsiteformdef.InSegment, onsiteformdef.NotInSegment:
		cond, ok := pinned[pinOf(version)]
		if !ok {
			return false, nil
		}
		if person == 0 {
			return version.Audience == onsiteformdef.NotInSegment, nil
		}
		predicate, err := m.segments.MatchingCondition(ctx, s, cond)
		if _, fields := errors.AsType[*validation.FieldsError](err); fields || errors.Is(err, segments.ErrInvalidCondition) {
			// The pinned Condition no longer compiles (it names a Tag deleted since): the form shows to
			// nobody, and the site's other forms still answer (ADR 0316).
			return false, nil
		}
		if err != nil {
			return false, err
		}
		member, err := s.Contact().Query().Where(contact.ID(person), predicate).Exist(ctx)
		return member == (version.Audience == onsiteformdef.InSegment), err
	default:
		return false, nil
	}
}

func pinOf(v *ent.OnsiteFormVersion) segments.Pin {
	if v.SegmentID == nil || v.SegmentVersion == nil {
		return segments.Pin{}
	}
	return segments.Pin{SegmentID: *v.SegmentID, Number: *v.SegmentVersion}
}

// pinnedConditions reads the Condition of every Segment version the audiences name, one query for
// the request. A pin whose version is missing is left out, and its audience admits nobody.
func pinnedConditions(ctx context.Context, s *ent.Scoped, versions []*ent.OnsiteFormVersion) (map[segments.Pin]conditiontree.Segment, error) {
	var pins []segments.Pin
	for _, v := range versions {
		if p := pinOf(v); v.Audience.UsesSegment() && p != (segments.Pin{}) {
			pins = append(pins, p)
		}
	}
	return segments.NewVersions().PinnedConditions(ctx, s, lo.Uniq(pins))
}

func audienceContact(ctx context.Context, s *ent.Scoped, visitorID string) (int64, error) {
	ref := visitors.Ref{VisitorID: visitorID}
	row, err := s.Visitor().Query().Where(ref.Match()...).Select(visitor.FieldContactID).Only(ctx)
	if err != nil || row.ContactID == nil {
		return 0, err
	}
	return s.Contact().Query().Where(contact.ID(*row.ContactID)).OnlyID(ctx)
}
