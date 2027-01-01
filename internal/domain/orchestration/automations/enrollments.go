package automations

import (
	"context"
	"strconv"

	"github.com/getsphericon/sphericon/internal/vocabulary/runstate"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

// EnrollmentsFilter names the Automation whose Enrollments are listed and, optionally, the one
// progress state they are in (empty for all).
type EnrollmentsFilter struct {
	WithFailure   bool
	AutomationID  int64
	ProgressState runstate.ProgressState
	Search        string
}

// Enrollments returns one page of an Automation's Enrollments, newest first, optionally only those
// in one status, each read with what KeptEvents reads. ErrNotFound when the Workspace has no such
// Automation.
func (m *Module) Enrollments(ctx context.Context, s *scoped.Scoped, p pagination.Params, f EnrollmentsFilter) (pagination.Page[*ent.AutomationRun], error) {
	q, err := m.enrollmentsQuery(ctx, s, f)
	if err != nil {
		return pagination.Page[*ent.AutomationRun]{}, err
	}
	return pagination.List(ctx, p, q.Order(ent.Desc(automationrun.FieldID)))
}

// enrollmentsQuery is the Enrollments f lets through. ErrNotFound when the Workspace has no such
// Automation.
func (m *Module) enrollmentsQuery(ctx context.Context, s *scoped.Scoped, f EnrollmentsFilter) (*ent.AutomationRunQuery, error) {
	_, err := s.Automation().Get(ctx, f.AutomationID)
	if err != nil {
		return nil, db.NotFoundAs(err, ErrNotFound)
	}
	q := withTimeline(s.AutomationRun().Query().Where(automationrun.AutomationID(f.AutomationID)))
	if f.ProgressState != "" {
		q = q.Where(automationrun.ProgressStateEQ(f.ProgressState))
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

// ContactEnrollments returns one page of a Contact's Enrollments in every Automation, newest first,
// each with its Automation, archived or not. The caller has read the Contact.
func (m *Module) ContactEnrollments(ctx context.Context, s *scoped.Scoped, contactID int64, p pagination.Params) (pagination.Page[*ent.AutomationRun], error) {
	return pagination.List(ctx, p, s.AutomationRun().Query().
		Where(automationrun.ContactID(contactID)).
		WithAutomation().
		Order(ent.Desc(automationrun.FieldID)))
}

// Enrollment returns one Enrollment, read with what KeptEvents reads. ErrEnrollmentNotFound when
// the Workspace has no such Enrollment.
func (m *Module) Enrollment(ctx context.Context, s *scoped.Scoped, id int64) (*ent.AutomationRun, error) {
	r, err := withTimeline(s.AutomationRun().Query().Where(automationrun.ID(id))).Only(ctx)
	return r, db.NotFoundAs(err, ErrEnrollmentNotFound)
}
