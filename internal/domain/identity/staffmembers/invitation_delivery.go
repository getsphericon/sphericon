package staffmembers

import (
	"context"
	"errors"
	"fmt"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/staffinvitation"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/staffinvitationdelivery"
)

// InvitationLink identifies a specific issue of an invitation without disclosing its activation link.
type InvitationLink struct {
	ID         int64
	Generation string
}

type invitationDeliveryTrigger string

const (
	rotateInvitation invitationDeliveryTrigger = "rotate"
	queueInvitation  invitationDeliveryTrigger = "queue"
	sendInvitation   invitationDeliveryTrigger = "send"
	failInvitation   invitationDeliveryTrigger = "fail"
)

// moveInvitationDelivery owns the delivery transitions for the current generation. A failure
// may repeat on another attempt, and rotation starts a new generation from any previous state.
func moveInvitationDelivery(ctx context.Context, tx *ent.Client, row *ent.StaffInvitation, trigger invitationDeliveryTrigger, set func(*ent.StaffInvitationUpdateOne)) (*ent.StaffInvitation, error) {
	var result *ent.StaffInvitation
	storage := lifecycle.Storage[staffinvitationdelivery.State]{
		Write: func(ctx context.Context, from, to staffinvitationdelivery.State) (bool, error) {
			update := tx.StaffInvitation.UpdateOneID(row.ID).
				Where(staffinvitation.DeliveryStateEQ(from), staffinvitation.TokenHash(row.TokenHash)).
				SetDeliveryState(to)
			set(update)
			var err error
			result, err = update.Save(ctx)
			if ent.IsNotFound(err) {
				return false, nil
			}
			return err == nil, err
		},
	}
	machine, rewrite := lifecycle.Loaded(row.DeliveryState, storage.Write)
	machine.Configure(staffinvitationdelivery.Copy).
		InternalTransition(rotateInvitation, rewrite).
		Permit(queueInvitation, staffinvitationdelivery.Queued)
	machine.Configure(staffinvitationdelivery.Queued).
		Permit(rotateInvitation, staffinvitationdelivery.Copy).
		Permit(sendInvitation, staffinvitationdelivery.Sent).
		Permit(failInvitation, staffinvitationdelivery.Failed)
	machine.Configure(staffinvitationdelivery.Sent).
		Permit(rotateInvitation, staffinvitationdelivery.Copy)
	machine.Configure(staffinvitationdelivery.Failed).
		Permit(rotateInvitation, staffinvitationdelivery.Copy).
		Permit(sendInvitation, staffinvitationdelivery.Sent).
		InternalTransition(failInvitation, rewrite)
	err := machine.FireCtx(ctx, trigger)
	return result, err
}

// DeliverInvitationArgs is the job that mails one issue of a Staff invitation through the System
// sender. Staff is a system of its own: its invitation is no Notice of the app. The job names the
// invitation and its generation only, never the link or the address, and no Workspace: the job
// runner works it (internal/jobs).
type DeliverInvitationArgs struct {
	InvitationID int64  `json:"invitationId"`
	Generation   string `json:"generation"`
}

// Kind is the job's kind in the queue.
func (DeliverInvitationArgs) Kind() string { return "staff_invitation_deliver" }

// DeliverInvitation mails the current link to its fixed recipient through the System sender and
// records the outcome on the invitation's row. The row lock orders dispatch with reissue,
// cancellation and consumption without taking the Staff access lock. A failed attempt commits its
// status before returning the error for the queue to handle. A reissue or a cancellation since the
// job was queued makes it do nothing.
func (m *Module) DeliverInvitation(ctx context.Context, args DeliverInvitationArgs) error {
	var deliveryErr error
	err := m.accessBus.WithinTx(ctx, func(tx *ent.Client, _ events.Publisher) error {
		row, err := tx.StaffInvitation.Query().Where(
			staffinvitation.ID(args.InvitationID),
			staffinvitation.TokenHash(args.Generation),
			staffinvitation.ActivationURLEncryptedNotNil(),
			staffinvitation.DeliveryStateIn(staffinvitationdelivery.Queued, staffinvitationdelivery.Failed),
		).ForUpdate().Only(ctx)
		if ent.IsNotFound(err) {
			return nil
		}
		if err != nil {
			return err
		}
		clearLink := func(update *ent.StaffInvitationUpdateOne) { update.ClearActivationURLEncrypted() }
		if !m.now().Before(row.ExpiresAt) {
			_, err := moveInvitationDelivery(ctx, tx, row, failInvitation, clearLink)
			return err
		}
		activationURL, err := m.cipher.Decrypt(row.ActivationURLEncrypted)
		if err != nil {
			deliveryErr = errors.New("staff invitation delivery: could not open the sealed activation link")
		} else {
			deliveryErr = m.mailInvitation(ctx, row.Email.String(), string(activationURL))
		}
		if deliveryErr != nil {
			_, err := moveInvitationDelivery(ctx, tx, row, failInvitation, func(*ent.StaffInvitationUpdateOne) {})
			return err
		}
		_, err = moveInvitationDelivery(ctx, tx, row, sendInvitation, clearLink)
		return err
	})
	if err != nil {
		return err
	}
	return deliveryErr
}

// errInvitationUndeliverable is a delivery the System sender refuses for good, or a sender that is
// not configured: a refusal, so the job ends (the job runner cancels a refusal) and the failure shows
// on the invitation. It wraps the sender's word.
var errInvitationUndeliverable = validation.Unavailable("staff invitation delivery: the System sender refused it", i18n.ErrorsStaffInvitationUndeliverable)

// mailInvitation mails the link through the System sender. Provider errors can echo the body, so
// only their delivery classification is kept.
func (m *Module) mailInvitation(ctx context.Context, recipient, link string) error {
	if m.invitationSender == nil {
		return fmt.Errorf("%w: %w", errInvitationUndeliverable, messaging.ErrSenderConfiguration)
	}
	_, err := m.invitationSender.Send(ctx, messaging.EmailMessage{
		Unsigned: true,
		To:       recipient,
		Subject:  i18n.T(i18n.EmailStaffInvitationSubject, nil),
		Text:     i18n.T(i18n.EmailStaffInvitationBody, map[string]any{"Link": link}),
	})
	switch {
	case err == nil:
		return nil
	case errors.Is(err, messaging.ErrMessageRefused):
		return fmt.Errorf("%w: %w", errInvitationUndeliverable, messaging.ErrMessageRefused)
	case errors.Is(err, messaging.ErrRefused), errors.Is(err, messaging.ErrSenderConfiguration):
		return fmt.Errorf("%w: %w", errInvitationUndeliverable, messaging.ErrSenderConfiguration)
	default:
		return errors.New("staff invitation delivery failed at the System sender")
	}
}
