package jobs

import (
	"context"

	"github.com/riverqueue/river"

	"github.com/getsphericon/sphericon/internal/domain/identity/staffmembers"
)

// DeliverStaffInvitationWorker mails a Staff invitation through the System sender and moves the
// delivery state on the invitation's row (staffmembers.Module.DeliverInvitation). A send the
// provider refuses for good, or a sender that is not configured, is a refusal that ends the job (RefusalsEnd): the failure shows
// on the invitation, and the Instance's operator retries it from the job queue once it is repaired.
type DeliverStaffInvitationWorker struct {
	river.WorkerDefaults[staffmembers.DeliverInvitationArgs]

	staff *staffmembers.Module
}

// NewDeliverStaffInvitationWorker is the worker that delivers the invitations of staff.
func NewDeliverStaffInvitationWorker(staff *staffmembers.Module) *DeliverStaffInvitationWorker {
	return &DeliverStaffInvitationWorker{staff: staff}
}

func (w *DeliverStaffInvitationWorker) Work(ctx context.Context, job *river.Job[staffmembers.DeliverInvitationArgs]) error {
	return w.staff.DeliverInvitation(ctx, job.Args)
}
