package staffmembers

import (
	"context"
	"errors"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/staffinvitation"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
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
	storage := lifecycle.Storage[staffinvitation.DeliveryStatus]{
		Write: func(ctx context.Context, from, to staffinvitation.DeliveryStatus) (bool, error) {
			update := tx.StaffInvitation.UpdateOneID(row.ID).
				Where(staffinvitation.DeliveryStatusEQ(from), staffinvitation.TokenHash(row.TokenHash)).
				SetDeliveryStatus(to)
			set(update)
			var err error
			result, err = update.Save(ctx)
			if ent.IsNotFound(err) {
				return false, nil
			}
			return err == nil, err
		},
	}
	machine, rewrite := lifecycle.Loaded(row.DeliveryStatus, storage.Write)
	machine.Configure(staffinvitation.DeliveryStatusCopy).
		InternalTransition(rotateInvitation, rewrite).
		Permit(queueInvitation, staffinvitation.DeliveryStatusQueued)
	machine.Configure(staffinvitation.DeliveryStatusQueued).
		Permit(rotateInvitation, staffinvitation.DeliveryStatusCopy).
		Permit(sendInvitation, staffinvitation.DeliveryStatusSent).
		Permit(failInvitation, staffinvitation.DeliveryStatusFailed)
	machine.Configure(staffinvitation.DeliveryStatusSent).
		Permit(rotateInvitation, staffinvitation.DeliveryStatusCopy)
	machine.Configure(staffinvitation.DeliveryStatusFailed).
		Permit(rotateInvitation, staffinvitation.DeliveryStatusCopy).
		Permit(sendInvitation, staffinvitation.DeliveryStatusSent).
		InternalTransition(failInvitation, rewrite)
	err := machine.FireCtx(ctx, trigger)
	return result, err
}

// DeliverInvitation sends the current link to its fixed recipient and records the outcome. The row
// lock orders dispatch with reissue, cancellation and consumption without taking the Staff access
// lock. A failed attempt commits its status before returning the error for the queue to handle.
func (m *Module) DeliverInvitation(ctx context.Context, link InvitationLink, send func(ctx context.Context, recipient, activationURL string) error) error {
	var deliveryErr error
	err := m.accessBus.WithinTx(ctx, func(tx *ent.Client, _ events.Publisher) error {
		row, err := tx.StaffInvitation.Query().Where(
			staffinvitation.ID(link.ID),
			staffinvitation.TokenHash(link.Generation),
			staffinvitation.ActivationURLEncryptedNotNil(),
			staffinvitation.DeliveryStatusIn(staffinvitation.DeliveryStatusQueued, staffinvitation.DeliveryStatusFailed),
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
			deliveryErr = send(ctx, row.Email, string(activationURL))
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
