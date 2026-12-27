// Package destkey is how a row keyed by a Destination holds it (ADR 0021): on sms by the number or,
// once the Contact whose phone it was is erased, by the number's hash (phone.Hash), so a refusal
// kept for an erased person holds when the number comes back; on the other Channels by the
// Destination itself. The opt-outs, the Suppressions, the Confirmations and the Engagement tracking
// consent of a Destination are all matched by it.
package destkey

import (
	"entgo.io/ent/dialect/sql"

	"github.com/getsphericon/sphericon/internal/kernel/phone"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// Keys are the stored forms a row keyed by destination on channel may hold it in: on sms the
// number and its hash, else the Destination alone.
func Keys(channel channels.Channel, destination string) []string {
	switch channel {
	case channels.SMS, channels.WhatsApp:
		return []string{destination, phone.Hash(destination)}
	case channels.Email, channels.Telegram:
		// Kept by the Destination alone.
	}
	return []string{destination}
}

// Match is Keys in SQL: whether the key column holds the Destination that destination renders on
// channel (a column of an outer query, or a bound value), on sms as it is or as its hash
// (phone.KeyedBy). column names the key column; both are rendered when the query is built, so
// they are quoted in its dialect.
func Match(channel channels.Channel, column func() string, destination func(*sql.Builder)) *sql.Predicate {
	switch channel {
	case channels.SMS, channels.WhatsApp:
		return phone.KeyedBy(column, destination)
	case channels.Email, channels.Telegram:
		// Match the stored Destination directly.
	}
	// raw sql: the destination side is a correlation or a rendered value, which ent's column
	// predicates cannot name.
	return sql.P(func(b *sql.Builder) {
		b.WriteString(column()).WriteString(" = ")
		destination(b)
	})
}
