package jobs

import (
	"context"
	"errors"
	"log/slog"

	"github.com/riverqueue/river"

	"github.com/getsphericon/sphericon/internal/domain/identity/staffmembers"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
)

// DeliverStaffInvitationWorker mails a Staff invitation through the System sender and moves the
// delivery state on the invitation's row (staffmembers.Module.DeliverInvitation). A send the
// provider refuses for good, or a sender that is not configured, ends the job: the failure shows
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
	err := w.staff.DeliverInvitation(ctx, job.Args)
	if errors.Is(err, messaging.ErrMessageRefused) || errors.Is(err, messaging.ErrSenderConfiguration) {
		slog.ErrorContext(ctx, "Staff invitation email could not be delivered",
			slog.Int64("job_id", job.ID), slog.Int64("invitation_id", job.Args.InvitationID), slog.Any("error", err))
		return river.JobCancel(err)
	}
	return err
}
