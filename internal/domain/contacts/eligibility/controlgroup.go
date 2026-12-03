package eligibility

import (
	"entgo.io/ent/dialect/sql"

	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/controlgroupperiod"
	"github.com/getsphericon/sphericon/ent/predicate"
)

// The Control group (ADR 0163) is drawn, never listed: a Contact is in a period's group when the
// first 32 bits of md5("<salt>:<contact id>"), taken mod 10000, fall under the period's share × 100.
// drawn writes that once, and the layer of Send-eligibility (inOpenControlGroup) and the report's
// split of a period (ControlGroupOf) both read it, so the send and the measure cannot drift. md5 is
// a function of every Postgres the Instance supports, and its value never changes between them.

// inOpenControlGroup is true when the Workspace r names has an open Control group period whose salt
// and share draw the Contact r names. It is an EXISTS on the period table, which holds at most one
// open row per Workspace, so a Workspace whose group is off costs an index probe.
func inOpenControlGroup(r ref) *sql.Predicate {
	p := sql.Table(controlgroupperiod.Table)
	sub := sql.Select(p.C(controlgroupperiod.FieldID)).From(p)
	return sql.Exists(sub.Where(sql.And(
		// raw sql: correlates the subquery with the outer query's workspace column (or a bound
		// value), a correlation ent predicates cannot name.
		sql.P(func(b *sql.Builder) {
			b.WriteString(p.C(controlgroupperiod.FieldWorkspaceID)).WriteString(" = ")
			r.workspace(b)
		}),
		sql.IsNull(p.C(controlgroupperiod.FieldEndedAt)),
		drawn(
			func(b *sql.Builder) { b.WriteString(p.C(controlgroupperiod.FieldSalt)) },
			func(b *sql.Builder) { b.WriteString(p.C(controlgroupperiod.FieldShare)) },
			r.contact,
		),
	)))
}

// ControlGroupOf narrows a Contact query to the Contacts a Control group period of salt and share
// draws, whether or not the period is open: the report splits each period's Contacts by it.
func ControlGroupOf(salt string, share int) predicate.Contact {
	return func(s *sql.Selector) { s.Where(Drawn(salt, share, s.C(contact.FieldID))) }
}

// Drawn is whether a Control group period of salt and share draws the Contact whose id the column
// contactColumn holds, a column of any table: what a statement that splits rows by side selects.
func Drawn(salt string, share int, contactColumn string) *sql.Predicate {
	return drawn(
		func(b *sql.Builder) { b.Arg(salt) },
		func(b *sql.Builder) { b.Arg(share) },
		func(b *sql.Builder) { b.Ident(contactColumn) },
	)
}

// drawn is true when the period of salt and share draws the Contact contactID names.
func drawn(salt, share, contactID func(*sql.Builder)) *sql.Predicate {
	// raw sql: md5, a cast of its hex to a bit string and a modulo, which ent has no expression for.
	return sql.P(func(b *sql.Builder) {
		b.WriteString("('x' || substr(md5(CAST(")
		salt(b)
		b.WriteString(" AS text) || ':' || CAST(CAST(")
		contactID(b)
		b.WriteString(" AS bigint) AS text)), 1, 8))::bit(32)::bigint % 10000 < CAST(")
		share(b)
		b.WriteString(" AS integer) * 100")
	})
}
