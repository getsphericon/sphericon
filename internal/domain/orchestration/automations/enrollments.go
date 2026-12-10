package automations

import (
	"context"
	"strconv"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/ent/automationsteprecord"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

// EnrollmentsFilter names the Automation whose Enrollments are listed and, optionally, the one
// status they are in (empty for all).
type EnrollmentsFilter struct {
	WithFailure  bool
	AutomationID int64
	Status       string
	Search       string
}

// Enrollments returns one page of an Automation's Enrollments, newest first, optionally only those
// in one status, each read with what KeptEvents reads. ErrNotFound when the Workspace has no such
// Automation.
func (m *Module) Enrollments(ctx context.Context, s *ent.Scoped, p pagination.Params, f EnrollmentsFilter) (pagination.Page[*ent.AutomationRun], error) {
	q, err := m.enrollmentsQuery(ctx, s, f)
	if err != nil {
		return pagination.Page[*ent.AutomationRun]{}, err
	}
	return pagination.List(ctx, p, q.Order(ent.Desc(automationrun.FieldID)))
}

// EnrollmentsPage is Enrollments read by cursor (ADR 0222): one page of an Automation's Enrollments,
// newest first with the id as the tiebreaker. A cursor no page handed out is
// pagination.ErrBadCursor.
func (m *Module) EnrollmentsPage(ctx context.Context, s *ent.Scoped, p pagination.NewestParams, f EnrollmentsFilter) (pagination.NewestPage[*ent.AutomationRun], error) {
	after, limit, err := p.Window()
	if err != nil {
		return pagination.NewestPage[*ent.AutomationRun]{}, err
	}
	q, err := m.enrollmentsQuery(ctx, s, f)
	if err != nil {
		return pagination.NewestPage[*ent.AutomationRun]{}, err
	}
	rows, err := q.
		Where(predicate.AutomationRun(after.Before())).
		Order(automationrun.OrderOption(pagination.NewestFirst)).
		Limit(limit + 1).
		All(ctx)
	if err != nil {
		return pagination.NewestPage[*ent.AutomationRun]{}, err
	}
	return pagination.NewestPageOf(rows, limit, func(r *ent.AutomationRun) pagination.Newest { return pagination.NewestOf(r.CreatedAt, r.ID) }), nil
}

// enrollmentsQuery is the Enrollments f lets through. ErrNotFound when the Workspace has no such
// Automation.
func (m *Module) enrollmentsQuery(ctx context.Context, s *ent.Scoped, f EnrollmentsFilter) (*ent.AutomationRunQuery, error) {
	if _, err := s.Automation().Get(ctx, f.AutomationID); err != nil {
		return nil, db.NotFoundAs(err, ErrNotFound)
	}
	q := withKept(s.AutomationRun().Query().Where(automationrun.AutomationID(f.AutomationID)))
	if f.Status != "" {
		q = q.Where(automationrun.StatusEQ(automationrun.Status(f.Status)))
	}
	if f.WithFailure {
		q.Where(automationrun.FailureKindNotNil())
	}
	if f.Search != "" {
		contactID, err := strconv.ParseInt(f.Search, 10, 64)
		if err != nil {
			contactID = 0
		}
		q.Where(automationrun.ContactID(contactID))
	}
	return q, nil
}

// Enrollment returns one Enrollment of an Automation, read with what KeptEvents reads.
// ErrEnrollmentNotFound when the Workspace has no such Automation, or the Automation no such
// Enrollment.
func (m *Module) Enrollment(ctx context.Context, s *ent.Scoped, automationID, id int64) (*ent.AutomationRun, error) {
	r, err := withKept(s.AutomationRun().Query().
		Where(automationrun.ID(id), automationrun.AutomationID(automationID))).Only(ctx)
	return r, db.NotFoundAs(err, ErrEnrollmentNotFound)
}

// StepRecords returns what an Enrollment of an Automation kept of each Step it reached (ADR
// 0124), in the order it reached them. ErrEnrollmentNotFound when the Workspace has no such
// Automation, or the Automation no such Enrollment.
func (m *Module) StepRecords(ctx context.Context, s *ent.Scoped, automationID, enrollmentID int64) ([]*ent.AutomationStepRecord, error) {
	if _, err := m.Enrollment(ctx, s, automationID, enrollmentID); err != nil {
		return nil, err
	}
	return s.AutomationStepRecord().Query().
		Where(automationsteprecord.RunID(enrollmentID)).
		Order(ent.Asc(automationsteprecord.FieldReachedAt), ent.Asc(automationsteprecord.FieldID)).
		All(ctx)
}
