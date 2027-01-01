// Package suppressionsunchecked holds the Suppression part of a Contact's Erasure. It is a step of
// a Contact's Erasure (ADR 0021), which harms a live Contact when it runs alone: the use case
// internal/usecase/contacterasure runs each owner's step in its order, in the one transaction of
// the Erasure, and builds its Module; only a use case may import this one (ADR 0110). The
// suppressions module does not import it.
package suppressionsunchecked

import (
	"context"

	"entgo.io/ent/dialect/sql"

	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	entsuppression "github.com/getsphericon/sphericon/ent/suppression"
	"github.com/getsphericon/sphericon/internal/kernel/phone"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// Module is the Suppression step of a Contact's Erasure.
type Module struct{}

// New builds the Suppression step of a Contact's Erasure.
func New() *Module { return &Module{} }

// EraseContact is the Suppression part of the Contact's Erasure: its lifted rows are
// deleted, since a lifted one refuses nothing any more. Its active rows stay, because they are
// keyed by destination and keep refusing the address; they lose the Contact reference when the
// Contact row goes, whose foreign key sets it null. On sms and whatsapp a number leaves only its hash
// (ADR 0021): the rows of the Contact's phone, number ("" when it has none), count as its own,
// and an active one keeps refusing by phone.Hash of the number. A hashed one already standing (a
// person erased before with the number) makes it redundant.
func (m *Module) EraseContact(ctx context.Context, s *scoped.Scoped, contactID int64, number string) error {
	mine := entsuppression.ContactID(contactID)
	if number != "" {
		mine = entsuppression.Or(mine, entsuppression.And(
			entsuppression.ChannelIn(channels.PhoneKeyed()...), entsuppression.DestinationEQ(number)))
	}
	if _, err := s.Suppression().Delete().Where(mine, entsuppression.LiftedAtNotNil()).Exec(ctx); err != nil {
		return err
	}
	return hashNumbers(ctx, s, mine)
}

// hashNumbers rekeys the active sms and whatsapp Suppressions mine matches by the hash of their number, in two
// statements: one whose hash stands already, active (a person erased before with the number), goes,
// since that one refuses the number; the rest take the hash.
func hashNumbers(ctx context.Context, s *scoped.Scoped, mine predicate.Suppression) error {
	active := []predicate.Suppression{mine, entsuppression.ChannelIn(channels.PhoneKeyed()...), entsuppression.LiftedAtIsNil()}
	twin := func(sel *sql.Selector) {
		t := sql.Table(entsuppression.Table).As("twin")
		sel.Where(sql.Exists(sql.Select(t.C(entsuppression.FieldID)).From(t).Where(sql.And(
			sql.ColumnsEQ(t.C(entsuppression.FieldWorkspaceID), sel.C(entsuppression.FieldWorkspaceID)),
			sql.ColumnsEQ(t.C(entsuppression.FieldChannel), sel.C(entsuppression.FieldChannel)),
			sql.IsNull(t.C(entsuppression.FieldLiftedAt)),
			phone.HashedIn(t.C(entsuppression.FieldDestination), sel.C(entsuppression.FieldDestination)),
		))))
	}
	if _, err := s.Suppression().Delete().Where(append(active, twin)...).Exec(ctx); err != nil {
		return err
	}
	return s.Suppression().Update().Where(active...).Modify(func(a *scoped.ScopedAssign) {
		a.Set(entsuppression.FieldDestination, phone.HashSQL(func(b *sql.Builder) { b.Ident(entsuppression.FieldDestination) }))
	}).Exec(ctx)
}
