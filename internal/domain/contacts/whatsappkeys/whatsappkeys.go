// Package whatsappkeys keeps the second key of a WhatsApp Destination, the person's WhatsApp user
// id (ADR 0155): which number an id stands for, learned from every webhook that carries both, and
// the Consent observations that wait under an id whose number is not known. It and its Erasure step
// (whatsappkeysunchecked) are the one place a WhatsAppUserKey row is written, and each function runs
// inside the transaction s is bound to. A caller applies the observations handed back to it: what an
// observation does to consent is channelstop's.
package whatsappkeys

import (
	"context"
	"fmt"
	"slices"

	entsql "entgo.io/ent/dialect/sql"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/whatsappuserkey"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactlock"
	"github.com/getsphericon/sphericon/internal/domain/contacts/stateless/waitingobservation"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/phone"
	"github.com/getsphericon/sphericon/internal/vocabulary/whatsappobservation"
)

// The unique constraint of the key's table: one row per user id, which hold inserts ON CONFLICT DO
// NOTHING before it locks it.
var _ = db.Declare(
	db.Fault("whatsapp_user_keys_ws_user", "hold inserts ON CONFLICT (workspace_id, whatsapp_user_id) DO NOTHING"),
)

// Module keeps the WhatsApp user id keys. It holds nothing but the Contact row lock: every call
// takes the scope whose transaction it runs in.
type Module struct{ locks *contactlock.Module }

// New builds the module.
func New() *Module { return &Module{locks: contactlock.New()} }

// Due is an observation that waited and now applies to Destination: a number in E.164 or, for an
// erased person, its hash.
type Due struct {
	Destination string
	Observation whatsappobservation.Waiting
}

// Learn keeps that userID stands for number, in E.164, as a webhook that carries both says, and
// returns the observations that waited for it, the earliest first. A key an Erasure left as the
// number's hash keeps the hash while no Contact has the number.
func (m *Module) Learn(ctx context.Context, s *scoped.Scoped, userID, number string) ([]Due, error) {
	// Most webhooks say what is known already: nothing waits under a key that has its number.
	known, err := m.Destination(ctx, s, userID)
	if err != nil || known == number {
		return nil, err
	}
	row, err := hold(ctx, s, userID)
	if err != nil {
		return nil, err
	}
	destination := number
	if row.Destination != nil && *row.Destination == phone.Hash(number) {
		_, err := m.locks.Reference(ctx, s, contact.Phone(number))
		switch {
		case ent.IsNotFound(err):
			destination = *row.Destination
		case err != nil:
			return nil, fmt.Errorf("find the number's contact: %w", err)
		}
	}
	update := s.WhatsAppUserKey().UpdateOneID(row.ID).SetDestination(destination).ClearWaiting()
	if err := update.Exec(ctx); err != nil {
		return nil, fmt.Errorf("key the whatsapp user id: %w", err)
	}
	return due(destination, row.Waiting), nil
}

// Destination is the number userID stands for, or its hash, "" when it is not known.
func (m *Module) Destination(ctx context.Context, s *scoped.Scoped, userID string) (string, error) {
	row, err := s.WhatsAppUserKey().Query().Where(whatsappuserkey.WhatsappUserID(userID)).Only(ctx)
	if ent.IsNotFound(err) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("read the whatsapp user id key: %w", err)
	}
	if row.Destination == nil {
		return "", nil
	}
	return *row.Destination, nil
}

// Observe is Destination for an observation that came with the id alone: where the number is not
// known, the observation is kept to wait for it and "" is returned. Of each kind the latest waits,
// which is all the order of ADR 0154 applies.
func (m *Module) Observe(ctx context.Context, s *scoped.Scoped, userID string, o whatsappobservation.Waiting) (string, error) {
	row, err := hold(ctx, s, userID)
	if err != nil {
		return "", err
	}
	if row.Destination != nil {
		return *row.Destination, nil
	}
	if err := s.WhatsAppUserKey().UpdateOneID(row.ID).SetWaiting(waitingobservation.Merge(row.Waiting, o)).Exec(ctx); err != nil {
		return "", fmt.Errorf("keep the observation waiting: %w", err)
	}
	return "", nil
}

// ChangeInput is a change of a person's identifiers, as WhatsApp announces it: another number, or
// only another user id.
type ChangeInput struct {
	PreviousUserID, UserID string
	// Number is the number the person had before, in E.164, "" when WhatsApp did not tell it.
	Number string
	// NewNumber is the number the person has now, in E.164, "" when WhatsApp did not tell it.
	NewNumber string
}

// Change is what a change of identifiers did.
type Change struct {
	// Previous is the Destination the person had before, "" when it is not known.
	Previous string
	// Due are the observations that waited and apply now.
	Due []Due
}

// Change moves the key of a person to their new user id: the previous id's ends, and the new one is
// keyed to the new number where WhatsApp told it. An observation that waited under the previous id
// applies to the number the person had, or follows them to the new id when that number is not known.
func (m *Module) Change(ctx context.Context, s *scoped.Scoped, in ChangeInput) (Change, error) {
	out := Change{Previous: in.Number}
	var waiting []whatsappobservation.Waiting
	if in.PreviousUserID != "" && in.PreviousUserID != in.UserID {
		row, err := hold(ctx, s, in.PreviousUserID)
		if err != nil {
			return Change{}, err
		}
		if row.Destination != nil && (in.Number == "" || *row.Destination == phone.Hash(in.Number)) {
			out.Previous = *row.Destination
		}
		waiting = row.Waiting
		if err := s.WhatsAppUserKey().DeleteOneID(row.ID).Exec(ctx); err != nil {
			return Change{}, fmt.Errorf("end the previous whatsapp user id's key: %w", err)
		}
	}
	if out.Previous != "" {
		out.Due = due(out.Previous, waiting)
		waiting = nil
	}
	if in.UserID == "" {
		return out, nil
	}
	if in.NewNumber != "" {
		learned, err := m.Learn(ctx, s, in.UserID, in.NewNumber)
		if err != nil {
			return Change{}, err
		}
		out.Due = append(out.Due, learned...)
	}
	if err := m.tie(ctx, s, in.UserID, out.Previous); err != nil {
		return Change{}, err
	}
	for i := range waiting {
		destination, err := m.Observe(ctx, s, in.UserID, waiting[i])
		if err != nil {
			return Change{}, err
		}
		if destination != "" {
			out.Due = append(out.Due, Due{Destination: destination, Observation: waiting[i]})
		}
	}
	return out, nil
}

// tie records on the key of userID, the new id of a change of identifiers, the Contact of previous,
// the number the person had.
func (m *Module) tie(ctx context.Context, s *scoped.Scoped, userID, previous string) error {
	if previous == "" || phone.IsHash(previous) {
		return nil
	}
	c, err := m.locks.Reference(ctx, s, contact.Phone(previous))
	if ent.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("find the previous number's contact: %w", err)
	}
	row, err := hold(ctx, s, userID)
	if err != nil {
		return err
	}
	if err := s.WhatsAppUserKey().UpdateOneID(row.ID).SetContactID(c.ID).Exec(ctx); err != nil {
		return fmt.Errorf("keep the contact of the whatsapp user id key: %w", err)
	}
	return nil
}

// hold locks the row of userID to the end of the transaction, making it if there is none.
func hold(ctx context.Context, s *scoped.Scoped, userID string) (*ent.WhatsAppUserKey, error) {
	err := s.WhatsAppUserKey().Create().SetWhatsappUserID(userID).
		OnConflictColumns(whatsappuserkey.FieldWorkspaceID, whatsappuserkey.FieldWhatsappUserID).
		DoNothing().
		Exec(ctx)
	if _, err := db.Inserted(err); err != nil {
		return nil, fmt.Errorf("make the whatsapp user id key: %w", err)
	}
	q := s.WhatsAppUserKey().Query().Where(whatsappuserkey.WhatsappUserID(userID))
	q.Modify(func(sel *entsql.Selector) { sel.For(entsql.LockNoKeyUpdate) })
	row, err := q.Only(ctx)
	if err != nil {
		return nil, fmt.Errorf("lock the whatsapp user id key: %w", err)
	}
	return row, nil
}

func due(destination string, waiting []whatsappobservation.Waiting) []Due {
	slices.SortStableFunc(waiting, func(a, b whatsappobservation.Waiting) int { return a.At.Compare(b.At) })
	return lo.Map(waiting, func(o whatsappobservation.Waiting, _ int) Due {
		return Due{Destination: destination, Observation: o}
	})
}
