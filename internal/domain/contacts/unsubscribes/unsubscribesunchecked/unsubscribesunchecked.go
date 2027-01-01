// Package unsubscribesunchecked holds the phone opt-out part of a Contact's Erasure. It is a step of
// a Contact's Erasure (ADR 0021), which harms a live Contact when it runs alone: the use case
// internal/usecase/contacterasure runs each owner's step in its order, in the one transaction of
// the Erasure, and builds its Module; only a use case may import this one (ADR 0110). The
// unsubscribes module does not import it.
package unsubscribesunchecked

import (
	"context"
	"fmt"

	"entgo.io/ent/dialect/sql"

	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/unsubscribe"
	"github.com/getsphericon/sphericon/internal/kernel/phone"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// Module is the phone opt-out step of a Contact's Erasure.
type Module struct{}

// New builds the phone opt-out step of a Contact's Erasure.
func New() *Module { return &Module{} }

// ErasePhone is the phone opt-out part of a Contact's Erasure (ADR 0021), run inside the Erasure's
// transaction (s comes from it): the opt-outs of the Contact on sms and whatsapp and
// those of its number keep refusing the number, but keyed by its hash (phone.Hash) instead of the
// number. A hashed opt-out of the same scope that already stands (a person erased before with the
// number) makes the number's own redundant, so that one goes. number is "" for a Contact with no
// phone. Run it before the Contact row goes, whose foreign key clears the opt-outs' Contact
// reference.
func (m *Module) ErasePhone(ctx context.Context, s *scoped.Scoped, contactID int64, number string) error {
	match := []predicate.Unsubscribe{unsubscribe.ContactID(contactID)}
	if number != "" {
		match = append(match, unsubscribe.DestinationEQ(number))
	}
	mine := []predicate.Unsubscribe{unsubscribe.ChannelIn(channels.PhoneKeyed()...), unsubscribe.Or(match...)}
	twin := func(sel *sql.Selector) {
		t := sql.Table(unsubscribe.Table).As("twin")
		sel.Where(sql.Exists(sql.Select(t.C(unsubscribe.FieldID)).From(t).Where(sql.And(
			sql.ColumnsEQ(t.C(unsubscribe.FieldWorkspaceID), sel.C(unsubscribe.FieldWorkspaceID)),
			sql.ColumnsEQ(t.C(unsubscribe.FieldChannel), sel.C(unsubscribe.FieldChannel)),
			sql.ColumnsEQ(t.C(unsubscribe.FieldSendingSource), sel.C(unsubscribe.FieldSendingSource)),
			sameOrNone(t, sel, unsubscribe.FieldAutomationID),
			sameOrNone(t, sel, unsubscribe.FieldTopicID),
			phone.HashedIn(t.C(unsubscribe.FieldDestination), sel.C(unsubscribe.FieldDestination)),
		))))
	}
	if _, err := s.Unsubscribe().Delete().Where(append(mine, twin)...).Exec(ctx); err != nil {
		return fmt.Errorf("drop phone opt-outs a hashed one makes redundant: %w", err)
	}
	err := s.Unsubscribe().Update().Where(mine...).Modify(func(a *scoped.ScopedAssign) {
		a.Set(unsubscribe.FieldDestination, phone.HashSQL(func(b *sql.Builder) { b.Ident(unsubscribe.FieldDestination) }))
	}).Exec(ctx)
	if err != nil {
		return fmt.Errorf("hash phone opt-outs: %w", err)
	}
	return nil
}

// sameOrNone says the rows of twin and sel hold the same value in column, or none on both.
func sameOrNone(twin *sql.SelectTable, sel *sql.Selector, column string) *sql.Predicate {
	// raw sql: a null-safe comparison of two columns ent predicates cannot name.
	return sql.P(func(b *sql.Builder) {
		b.WriteString(twin.C(column)).WriteString(" IS NOT DISTINCT FROM ").WriteString(sel.C(column))
	})
}
