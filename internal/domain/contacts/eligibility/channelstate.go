package eligibility

import (
	"strconv"

	"entgo.io/ent/dialect/sql"
	"github.com/samber/lo"

	entbinding "github.com/getsphericon/sphericon/ent/binding"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/kernel/channels"
	"github.com/getsphericon/sphericon/internal/kernel/sendingsource"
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

// EmailOptedOutOf narrows a Contact query to the Contacts whose email address has a standing
// opt-out of exactly the Sending source src: its kind, and its Automation on `automation`. It is the
// test of the consent stores the State reads, so an opt-out of `everything` is not one of
// `broadcasts` or of an Automation; the State finds that one. An archived Automation's opt-outs
// stand, and are found by its id. A Contact without an address is never kept.
func EmailOptedOutOf(src sendingsource.Source) predicate.Contact {
	return func(s *sql.Selector) {
		r := ref{
			workspace:   func(b *sql.Builder) { b.WriteString(s.C(contact.FieldWorkspaceID)) },
			destination: func(b *sql.Builder) { b.WriteString(s.C(contact.FieldEmail)) },
		}
		s.Where(sql.Exists(match(r, unsubscribes, channels.Email, fromSource(src))))
	}
}

// stateLabel names the State a layer blocks with, in the CASE of the State.
func stateLabel(l layer) string { return string(l.state) }

// rankLabel names the rank of the State a layer blocks with, in the CASE that orders a Contact's
// Bindings: a single digit, so the labels order as their ranks.
func rankLabel(l layer) string { return strconv.Itoa(rank(l.state)) }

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
			bestBinding(s, "state")(b)
			b.WriteString(", ").Arg(string(StateNone)).WriteString(")")
		}
	}
	return func(b *sql.Builder) { b.Arg(string(StateNone)) }
}

// destinationState writes the State of the Contact's own Destination in column on channel, and
// StateNone when the column is NULL.
func destinationState(s *sql.Selector, column string, channel channels.Channel) func(*sql.Builder) {
	return func(b *sql.Builder) {
		r := ref{
			workspace:   func(b *sql.Builder) { b.WriteString(s.C(contact.FieldWorkspaceID)) },
			destination: func(b *sql.Builder) { b.WriteString(s.C(column)) },
		}
		b.WriteString("CASE WHEN ").WriteString(s.C(column)).WriteString(" IS NULL THEN ").Arg(string(StateNone)).WriteString(" ELSE ")
		firstBlocking(b, layers(r, channel, broadcastMode), stateLabel, string(StateMayReceive))
		b.WriteString(" END")
	}
}

// bestBinding writes a scalar subquery of column ("state", or the Binding's destination) of the
// Telegram Binding of the Contact the row of s is that fares best: the first of the best rank, in
// the order the Bindings were made, as an Audience keeps a Contact with one eligible Binding
// however many it has. It is NULL for a Contact without a Binding.
func bestBinding(s *sql.Selector, column string) func(*sql.Builder) {
	return func(b *sql.Builder) {
		t := sql.Table(entbinding.Table)
		r := ref{
			workspace:   func(b *sql.Builder) { b.WriteString(t.C(entbinding.FieldWorkspaceID)) },
			destination: func(b *sql.Builder) { b.WriteString(t.C(entbinding.FieldDestination)) },
		}
		ls := layers(r, channels.Telegram, broadcastMode)
		bindings := sql.Dialect(s.Dialect()).Select(t.C(entbinding.FieldID), t.C(entbinding.FieldDestination)).From(t)
		// raw sql: the State and its rank are CASEs over the layers' correlated EXISTS subqueries,
		// selected as columns; ent has no conditional expression.
		bindings.AppendSelectExprAs(sql.ExprFunc(func(b *sql.Builder) {
			firstBlocking(b, ls, stateLabel, string(StateMayReceive))
		}), "state")
		// raw sql: the rank, as the State above.
		bindings.AppendSelectExprAs(sql.ExprFunc(func(b *sql.Builder) {
			firstBlocking(b, ls, rankLabel, strconv.Itoa(rank(StateMayReceive)))
		}), "rank")
		bindings.Where(sql.And(
			sql.ColumnsEQ(t.C(entbinding.FieldContactID), s.C(contact.FieldID)),
			sql.EQ(t.C(entbinding.FieldChannel), entbinding.ChannelTelegram.String()),
		))
		best := bindings.As("best")
		pick := sql.Dialect(s.Dialect()).Select(best.C(column)).From(best).
			OrderBy(best.C("rank"), best.C(entbinding.FieldID)).Limit(1)
		b.Wrap(func(b *sql.Builder) { b.Join(pick) })
	}
}

// rank orders States from the best for a Contact to the worst: the Binding a Contact's Telegram
// state reads is the first of the best rank.
func rank(st State) int {
	switch st {
	case StateMayReceive:
		return 0
	case StateNeedsConfirmation:
		return 1
	case StateOptedOut:
		return 2
	case StateSuppressed:
		return 3
	case StateNone:
	}
	return 4
}
