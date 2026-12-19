package automations

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automation"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations/enrollmenttarget"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

type EnrollmentTargetFilter struct {
	SourceAutomationID int64
	Search             string
}

// EnrollmentTargets applies the Enroll trigger rules to the kept Automations before counting
// and paging. A Segment Trigger on a draft counts only until a live version exists, and a
// date Trigger counts only on a live version.
func (m *Module) EnrollmentTargets(ctx context.Context, s *ent.Scoped, p pagination.Params, filter EnrollmentTargetFilter) (pagination.Page[*ent.Automation], error) {
	q := s.Automation().Query().Where(enrollmenttarget.EligibleTrigger())
	if filter.SourceAutomationID != 0 {
		q.Where(automation.IDNEQ(filter.SourceAutomationID))
	}
	if filter.Search != "" {
		q.Where(automation.NameContainsFold(filter.Search))
	}
	q.Order(automation.ByName(), automation.ByID())
	return pagination.List(ctx, p, q)
}

// SavedEnrollmentTarget reads the name and current eligibility of the saved Automation.
type SavedEnrollmentTarget struct {
	ID                int64
	Name              string
	UnavailableReason enrollmenttarget.Reason
}

// GetEnrollmentTarget resolves a saved ID independently of the suggestions and includes archived
// references. A saved draft may keep an archived target, which still cannot be published.
func (m *Module) GetEnrollmentTarget(ctx context.Context, s *ent.Scoped, sourceID, targetID int64) (SavedEnrollmentTarget, error) {
	a, err := s.Automation().QueryWithArchived().Where(automation.ID(targetID)).WithLiveAndDraftVersions().Only(ctx)
	if err != nil {
		return SavedEnrollmentTarget{}, db.NotFoundAs(err, ErrNotFound)
	}
	return SavedEnrollmentTarget{
		ID: a.ID, Name: a.Name, UnavailableReason: enrollmenttarget.Unavailable(a, sourceID),
	}, nil
}
