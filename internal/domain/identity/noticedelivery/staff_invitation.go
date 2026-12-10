package noticedelivery

import (
	"context"
	"errors"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/identity/staffmembers"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
)

// ScheduleStaffInvitation publishes the Notice request in the invitation transaction.
func ScheduleStaffInvitation(bus *events.Bus) staffmembers.InvitationDelivery {
	return func(ctx context.Context, tx *ent.Client, invitation *ent.StaffInvitation) error {
		return bus.PublishIn(ctx, tx, &events.StaffInvitationIssued{InvitationID: invitation.ID, Generation: invitation.TokenHash})
	}
}

// StaffInvitationDelivery opens and sends a Staff invitation only while its link is current.
type StaffInvitationDelivery struct {
	staff  *staffmembers.Module
	sender messaging.EmailSender
}

func NewStaffInvitationDelivery(staff *staffmembers.Module, sender messaging.EmailSender) *StaffInvitationDelivery {
	return &StaffInvitationDelivery{staff: staff, sender: sender}
}

func (d *StaffInvitationDelivery) Send(ctx context.Context, issued *events.StaffInvitationIssued) error {
	return d.staff.DeliverInvitation(ctx, staffmembers.InvitationLink{ID: issued.InvitationID, Generation: issued.Generation},
		func(ctx context.Context, recipient, link string) error {
			if d.sender == nil {
				return messaging.ErrSenderConfiguration
			}
			_, err := d.sender.Send(ctx, messaging.EmailMessage{
				Unsigned: true,
				To:       recipient,
				Subject:  i18n.T(i18n.EmailStaffInvitationSubject, nil),
				Text:     i18n.T(i18n.EmailStaffInvitationBody, map[string]any{"Link": link}),
			})
			// Provider errors can echo the body. Preserve only their delivery classification.
			switch {
			case err == nil:
				return nil
			case errors.Is(err, messaging.ErrMessageRefused):
				return messaging.ErrMessageRefused
			case errors.Is(err, messaging.ErrRefused), errors.Is(err, messaging.ErrSenderConfiguration):
				return messaging.ErrSenderConfiguration
			default:
				return errors.New("staff invitation delivery failed at the System sender")
			}
		})
}
