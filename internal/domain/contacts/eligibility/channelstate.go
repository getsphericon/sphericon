package eligibility

import (
	"strconv"

	"entgo.io/ent/dialect/sql"
	"github.com/samber/lo"

	entbinding "github.com/getsphericon/sphericon/ent/binding"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/vocabulary/bindingchannel"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

// StateIn narrows a Contact query to the Contacts whose State on channel is one of states (ADR
// 0213): the State ChannelStates reads, from the one expression both select, so a Segment, a list
// filter and the batch read never disagree. A Contact without a Destination on the Channel is
// StateNone; on Telegram a Contact's State is that of its Binding that fares best. The predicate is
// never NULL, so its negation (contact.Not) keeps exactly the Contacts it leaves out. No states keep
// nobody.
func StateIn(channel channels.Channel, states ...State) predicate.Contact {
	return func(s *sql.Selector) {
		if len(states) == 0 {
			s.Where(sql.False())
			return
		}
		// raw sql: the State is a CASE over the layers' correlated EXISTS subqueries (stateOf), an
		// expression ent's IN cannot take in place of a column.
		s.Where(sql.P(func(b *sql.Builder) {
			stateOf(s, channel)(b)
			b.WriteString(" IN (").Args(lo.ToAnySlice(states)...).WriteString(")")
		}))
	}
}

// EmailOptedOutOf keeps the Contacts whose email address has an opt-out of exactly the Sending source
// src standing (ADR 0213): the Contacts list's filter by what an address left, an opt-out of another
// source, of everything included, not keeping a Contact. It is no Channel state, which an opt-out of
// one source does not change.
func EmailOptedOutOf(src sendingsource.Source) predicate.Contact {
	return func(s *sql.Selector) {
		s.Where(sql.Exists(match(contactRef(s), unsubscribeStore, channels.Email, fromSource(src))))
	}
}

// stateLabel names the State a layer blocks with, in the CASE of the State.
func stateLabel(l layer) string { return string(l.state) }

// stateOf writes the State of the Contact the row of s is, on channel, for a Broadcast: never
// NULL, StateNone without a Destination. The Control group, a layer of the Contact, names no State,
// so the ref names no Contact and the layers leave it out.
func stateOf(s *sql.Selector, channel channels.Channel) func(*sql.Builder) {
	switch channel {
	case channels.Email:
		return destinationState(s, contact.FieldEmail, channels.Email)
	case channels.SMS:
		return destinationState(s, contact.FieldPhone, channels.SMS)
	case channels.Telegram:
		return func(b *sql.Builder) {
			b.WriteString("COALESCE(")
			bestBinding(s)(b)
			b.WriteString(", ").Arg(string(StateNone)).WriteString(")")
		}
	case channels.WhatsApp:
		// No WhatsApp state is read for a Contact yet (contactRow.byChannel).
		return func(b *sql.Builder) { b.Arg(string(StateNone)) }
	}
	return func(b *sql.Builder) { b.Arg(string(StateNone)) }
}

// destinationState writes the State of the Contact's own Destination in column on channel, and
// StateNone when the column is NULL.
func destinationState(s *sql.Selector, column string, channel channels.Channel) func(*sql.Builder) {
	return func(b *sql.Builder) {
		r := contactRef(s)
		r.contact = nil
		r.destination = func(b *sql.Builder) { b.WriteString(s.C(column)) }
		b.WriteString("CASE WHEN ").WriteString(s.C(column)).WriteString(" IS NULL THEN ").Arg(string(StateNone)).WriteString(" ELSE ")
		firstBlocking(b, layers(r, channel, broadcastMode), stateLabel, string(StateMayReceive))
		b.WriteString(" END")
	}
}

// bestBinding writes a scalar subquery of the State of the Telegram Binding of the Contact the row
// of s is that fares best: the first of the best rank, in the order the Bindings were made, as an
// Audience keeps a Contact with one eligible Binding however many it has. It is NULL for a Contact
// without a Binding.
func bestBinding(s *sql.Selector) func(*sql.Builder) {
	return func(b *sql.Builder) {
		best := bindingStates(s.Dialect(), func(t *sql.SelectTable) *sql.Predicate {
			// The Workspace leads the index, so each Contact costs one descent.
			return sql.And(
				sql.ColumnsEQ(t.C(entbinding.FieldWorkspaceID), s.C(contact.FieldWorkspaceID)),
				sql.ColumnsEQ(t.C(entbinding.FieldContactID), s.C(contact.FieldID)),
			)
		}).As("best")
		pick := sql.Dialect(s.Dialect()).Select(best.C(bindingStateColumn)).From(best).
			OrderExprFunc(byRank(best.C(bindingStateColumn))).OrderBy(best.C(entbinding.FieldID)).Limit(1)
		b.Wrap(func(b *sql.Builder) { b.Join(pick) })
	}
}

// bindingStateColumn is the column bindingStates selects each Binding's State as.
const bindingStateColumn = "state"

// bindingStates selects the Telegram Bindings where narrows to, each with its id, Contact, Telegram
// user and State (bindingStateColumn): the layers' CASE, evaluated once a Binding.
func bindingStates(dialect string, where func(t *sql.SelectTable) *sql.Predicate) *sql.Selector {
	t := sql.Table(entbinding.Table)
	r := ref{
		workspace:   func(b *sql.Builder) { b.WriteString(t.C(entbinding.FieldWorkspaceID)) },
		destination: func(b *sql.Builder) { b.WriteString(t.C(entbinding.FieldDestination)) },
	}
	ls := layers(r, channels.Telegram, broadcastMode)
	sel := sql.Dialect(dialect).
		Select(t.C(entbinding.FieldID), t.C(entbinding.FieldContactID), t.C(entbinding.FieldDestination)).From(t)
	// raw sql: the State is a CASE over the layers' correlated EXISTS subqueries, selected as a
	// column; ent has no conditional expression.
	sel.AppendSelectExprAs(sql.ExprFunc(func(b *sql.Builder) {
		firstBlocking(b, ls, stateLabel, string(StateMayReceive))
	}), bindingStateColumn)
	return sel.Where(sql.And(
		sql.EQ(t.C(entbinding.FieldChannel), string(bindingchannel.Telegram)),
		where(t),
	))
}

// bindingStatesBestFirst is the States a Telegram Binding can have, from the best for a Contact to the
// worst: the Binding a Contact's Telegram state reads is the first of the best place. A Channel of
// Bindings asks for no Confirmation and its layers name no Contact, so a Binding is never in
// StateNeedsConfirmation or StateNone.
var bindingStatesBestFirst = []State{StateMayReceive, StateOptedOut, StateSuppressed}

// byRank writes the place of the State in column among bindingStatesBestFirst, the order a Contact's
// Bindings fare in: a CASE over the State's label, so the layers are not evaluated again. The labels
// are the package's own constants, written as literals ([a-z_] alone).
func byRank(column string) func(*sql.Builder) {
	return func(b *sql.Builder) {
		// raw sql: a CASE over the label; ent has no conditional expression.
		b.WriteString("CASE ").WriteString(column)
		for i, st := range bindingStatesBestFirst {
			b.WriteString(" WHEN '" + string(st) + "' THEN " + strconv.Itoa(i))
		}
		b.WriteString(" END")
	}
}
