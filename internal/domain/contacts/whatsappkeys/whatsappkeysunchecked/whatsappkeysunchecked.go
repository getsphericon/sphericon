// Package whatsappkeysunchecked holds the WhatsApp user id part of a Contact's Erasure. It is a step
// of a Contact's Erasure (ADR 0021), which harms a live Contact when it runs alone: the use case
// internal/usecase/contacterasure runs it in the Erasure's transaction, and only a use case may
// import this one (ADR 0110).
package whatsappkeysunchecked

import (
	"context"
	"fmt"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/unsubscribe"
	"github.com/getsphericon/sphericon/ent/whatsappuserkey"
	"github.com/getsphericon/sphericon/internal/domain/contacts/stateless/waitingobservation"
	"github.com/getsphericon/sphericon/internal/kernel/destkey"
	"github.com/getsphericon/sphericon/internal/kernel/phone"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// Module holds the WhatsApp user id step of a Contact's Erasure. It holds nothing: every call takes
// the scope of the Erasure's transaction.
type Module struct{}

// New builds the module.
func New() *Module { return &Module{} }

// Erase deletes the user id keys of number, unless a WhatsApp opt-out of it stands: then they stay
// by the number's hash, so a later stop under an id and a send to the number still meet (ADR 0155).
// The observations of a key go with it.
func (m *Module) Erase(ctx context.Context, s *scoped.Scoped, number string) error {
	keys := destkey.Keys(channels.WhatsApp, number)
	stands, err := s.Unsubscribe().Query().
		Where(unsubscribe.ChannelEQ(channels.WhatsApp), unsubscribe.DestinationIn(keys...)).
		Exist(ctx)
	if err != nil {
		return fmt.Errorf("find the number's whatsapp opt-out: %w", err)
	}
	if !stands {
		if _, err := s.WhatsAppUserKey().Delete().Where(whatsappuserkey.DestinationIn(keys...)).Exec(ctx); err != nil {
			return fmt.Errorf("delete the whatsapp user id keys: %w", err)
		}
		return nil
	}
	err = s.WhatsAppUserKey().Update().Where(whatsappuserkey.Destination(number)).SetDestination(phone.Erased(number)).Exec(ctx)
	if err != nil {
		return fmt.Errorf("hash the whatsapp user id keys: %w", err)
	}
	return nil
}

// NumbersOfContact is the numbers of the keys the Contact's changes of identifiers made, for Erase to
// take with the Contact's own. A key with no number is kept while an opt-out waits under it for one
// (ADR 0155), and deleted when none does.
func (m *Module) NumbersOfContact(ctx context.Context, s *scoped.Scoped, contactID int64) ([]string, error) {
	if contactID == 0 {
		return nil, nil
	}
	rows, err := s.WhatsAppUserKey().Query().Where(whatsappuserkey.ContactID(contactID)).All(ctx)
	if err != nil {
		return nil, fmt.Errorf("read the whatsapp user id keys of the contact: %w", err)
	}
	var numbers []string
	for _, row := range rows {
		switch {
		case row.Destination != nil && !phone.IsHash(*row.Destination):
			numbers = append(numbers, *row.Destination)
		case row.Destination == nil && !waitingobservation.OptOutWaits(row.Waiting):
			if err := s.WhatsAppUserKey().DeleteOneID(row.ID).Exec(ctx); err != nil {
				return nil, fmt.Errorf("delete the whatsapp user id key: %w", err)
			}
		}
	}
	return numbers, nil
}
