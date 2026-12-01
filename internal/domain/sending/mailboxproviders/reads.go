package mailboxproviders

import (
	"entgo.io/ent/dialect/sql"

	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/recipientdomain"
)

// The reads by Mailbox provider (ADR 0185) join an Event or an Outbound message to the record of its
// recipient domain when they are made, never through a provider stamped on the row, so a domain the
// job looks up later is counted from then on. Each is a predicate a reader adds to its own Event
// query, or the split of the messages (Split), scoped to its Workspace as every read of Events and
// messages is; the records it joins belong to no Workspace.

// Reporting selects the Events whose recipient domain is recorded at a provider that reports
// complaints (ReportsComplaints): the mail the Complaint rate counts, on both sides.
func Reporting() predicate.Event {
	return atRecord(func(t *sql.SelectTable) *sql.Predicate {
		return sql.In(t.C(recipientdomain.FieldProvider), toAny(reporting())...)
	})
}

// AtProvider selects the Events whose recipient domain is recorded at p.
func AtProvider(p Provider) predicate.Event {
	return atRecord(func(t *sql.SelectTable) *sql.Predicate {
		return sql.EQ(t.C(recipientdomain.FieldProvider), p)
	})
}

// NotLookedUp selects the Events whose recipient domain is at no provider yet: it has no record,
// or the job has not had an answer for it, or the Event names no domain (an Erasure cleared its
// address). With AtProvider of each of Providers it partitions the Events: each Event is selected
// by exactly one of them, so rows read with them sum to the total.
func NotLookedUp() predicate.Event {
	return func(s *sql.Selector) {
		answered := recordExists(s, func(t *sql.SelectTable) *sql.Predicate {
			return sql.NotNull(t.C(recipientdomain.FieldProvider))
		})
		s.Where(sql.Not(answered))
	}
}

// atRecord selects the Events whose recipient domain has a record that where selects.
func atRecord(where func(t *sql.SelectTable) *sql.Predicate) predicate.Event {
	return func(s *sql.Selector) {
		s.Where(recordExists(s, where))
	}
}

// recordExists is the EXISTS of a record of the recipient domain of the Event s selects that where
// selects.
func recordExists(s *sql.Selector, where func(t *sql.SelectTable) *sql.Predicate) *sql.Predicate {
	b := sql.Dialect(s.Dialect())
	t := b.Table(recipientdomain.Table)
	domain := t.C(recipientdomain.FieldDomain)
	email := s.C(event.FieldEmail)
	sub := b.Select(t.C(recipientdomain.FieldID)).From(t).Where(sql.And(
		isDomainOf(domain, email),
		where(t),
	))
	return sql.Exists(sub)
}

// joinProvider joins the Outbound messages sel selects to the record of their recipient domain,
// keeping a message whose domain has none, and returns the column of the record's provider: NULL
// for a domain not yet looked up, and for a message without an address (an Erasure cleared it).
// The reads that group messages by provider (Split) group by that column.
func joinProvider(sel *sql.Selector) string {
	t := sql.Dialect(sel.Dialect()).Table(recipientdomain.Table).As("recipient_domain")
	domain := t.C(recipientdomain.FieldDomain)
	destination := sel.C(outboundmessage.FieldDestination)
	sel.LeftJoin(t).OnP(isDomainOf(domain, destination))
	return t.C(recipientdomain.FieldProvider)
}

// isDomainOf is the predicate that the record's domain column is the domain part of the address
// in address (recipientDomain): how every read joins a record to an Event or a message.
func isDomainOf(domain, address string) *sql.Predicate {
	// raw sql: the domain part of the address (split_part), which ent has no function for.
	return sql.P(func(pb *sql.Builder) {
		pb.WriteString(domain).WriteOp(sql.OpEQ).WriteString(recipientDomain(address))
	})
}

// recipientDomain is the SQL of the domain part of the address in column: the text after its "@"
// (an empty text without one), as the records store it.
func recipientDomain(column string) string {
	// raw sql: split_part has no ent builder.
	return "split_part(" + column + ", '@', 2)"
}

func toAny(providers []Provider) []any {
	out := make([]any, len(providers))
	for i, p := range providers {
		out[i] = p
	}
	return out
}
