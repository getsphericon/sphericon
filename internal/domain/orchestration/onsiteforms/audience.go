package onsiteforms

import (
	"context"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/onsiteformversion"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/visitor"
	"github.com/getsphericon/sphericon/internal/domain/contacts/segments"
	"github.com/getsphericon/sphericon/internal/domain/contacts/visitors"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/onsiteformdef"
)

// EligibleForms answers for the live versions the browser saw. It only reads an existing Visitor.
func (m *Module) EligibleForms(ctx context.Context, s *scoped.Scoped, visitorID string, versionIDs []int64) ([]int64, error) {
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
	members, err := m.members(ctx, s, versions, person)
	if err != nil {
		return nil, err
	}
	for _, version := range versions {
		if admits(version, members, person) {
			ids = append(ids, version.OnsiteFormID)
		}
	}
	return ids, nil
}

// admits reports whether the version shows to person, 0 for an anonymous Visitor. members is whether
// they are a member of each Segment version the audiences name; one it lacks admits nobody.
func admits(version *ent.OnsiteFormVersion, members map[segments.Pin]bool, person int64) bool {
	switch version.Audience {
	case onsiteformdef.Everyone:
		return true
	case onsiteformdef.Anonymous:
		return person == 0
	case onsiteformdef.Known:
		return person != 0
	case onsiteformdef.InSegment, onsiteformdef.NotInSegment:
		member, ok := members[segments.PinOf(version.SegmentID, version.SegmentVersion)]
		return ok && member == (version.Audience == onsiteformdef.InSegment)
	default:
		return false
	}
}

// members reads whether person is a member of each Segment version the audiences name, in one
// statement for the request. An anonymous Visitor is a member of none. A pinned Condition that no
// longer compiles (it names a Tag deleted since) is left out: its form shows to nobody, and the site's
// other forms still answer (ADR 0316).
func (m *Module) members(ctx context.Context, s *scoped.Scoped, versions []*ent.OnsiteFormVersion, person int64) (map[segments.Pin]bool, error) {
	pinned, err := pinnedConditions(ctx, s, versions)
	if err != nil {
		return nil, err
	}
	if person == 0 {
		return lo.MapValues(pinned, func(conditiontree.Segment, segments.Pin) bool { return false }), nil
	}
	pins := lo.Keys(pinned)
	memberships, err := m.segments.Memberships(ctx, s, person, lo.Map(pins, func(p segments.Pin, _ int) conditiontree.Segment { return pinned[p] }))
	if err != nil {
		return nil, err
	}
	members := make(map[segments.Pin]bool, len(pins))
	for i, p := range pins {
		if !memberships[i].Invalid {
			members[p] = memberships[i].Member
		}
	}
	return members, nil
}

// pinnedConditions reads the Condition of every Segment version the audiences name, one query for
// the request. A pin whose version is missing is left out, and its audience admits nobody.
func pinnedConditions(ctx context.Context, s *scoped.Scoped, versions []*ent.OnsiteFormVersion) (map[segments.Pin]conditiontree.Segment, error) {
	var pins []segments.Pin
	for _, v := range versions {
		if p := segments.PinOf(v.SegmentID, v.SegmentVersion); v.Audience.UsesSegment() && p != (segments.Pin{}) {
			pins = append(pins, p)
		}
	}
	return segments.NewVersions().PinnedConditions(ctx, s, lo.Uniq(pins))
}

func audienceContact(ctx context.Context, s *scoped.Scoped, visitorID string) (int64, error) {
	ref := visitors.Ref{VisitorID: visitorID}
	row, err := s.Visitor().Query().Where(ref.Match()...).Select(visitor.FieldContactID).Only(ctx)
	if err != nil || row.ContactID == nil {
		return 0, err
	}
	return s.Contact().Query().Where(contact.ID(*row.ContactID)).OnlyID(ctx)
}
