package onsiteforms

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/onsiteformversion"
	"github.com/getsphericon/sphericon/ent/visitor"
	"github.com/getsphericon/sphericon/internal/domain/contacts/visitors"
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
		Select(onsiteformversion.FieldOnsiteFormID, onsiteformversion.FieldAudience, onsiteformversion.FieldAudienceCondition).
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
	for _, version := range versions {
		admitted, err := m.admits(ctx, s, version, person)
		if err != nil {
			return nil, err
		}
		if admitted {
			ids = append(ids, version.OnsiteFormID)
		}
	}
	return ids, nil
}

func (m *Module) admits(ctx context.Context, s *ent.Scoped, version *ent.OnsiteFormVersion, person int64) (bool, error) {
	switch version.Audience {
	case onsiteformdef.Everyone:
		return true, nil
	case onsiteformdef.Anonymous:
		return person == 0, nil
	case onsiteformdef.Known:
		return person != 0, nil
	case onsiteformdef.InSegment, onsiteformdef.NotInSegment:
		if version.AudienceCondition == nil {
			return false, nil
		}
		if person == 0 {
			return version.Audience == onsiteformdef.NotInSegment, nil
		}
		predicate, err := m.segments.MatchingCondition(ctx, s, *version.AudienceCondition)
		if err != nil {
			return false, err
		}
		member, err := s.Contact().Query().Where(contact.ID(person), predicate).Exist(ctx)
		return member == (version.Audience == onsiteformdef.InSegment), err
	default:
		return false, nil
	}
}

func audienceContact(ctx context.Context, s *ent.Scoped, visitorID string) (int64, error) {
	ref := visitors.Ref{VisitorID: visitorID}
	row, err := s.Visitor().Query().Where(ref.Match()...).Select(visitor.FieldContactID).Only(ctx)
	if err != nil || row.ContactID == nil {
		return 0, err
	}
	return s.Contact().Query().Where(contact.ID(*row.ContactID)).OnlyID(ctx)
}
