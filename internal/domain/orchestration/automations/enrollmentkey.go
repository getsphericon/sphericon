package automations

import (
	"context"
	"database/sql"
	"encoding/json"

	entsql "entgo.io/ent/dialect/sql"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/predicate"
)

// The Enrollment key (ADR 0165): a version may name a property of its Trigger Event, `order_id`,
// and its Enrollments are then one per value of it. An Event's value of the key is the property's
// string form as Postgres reads it (properties ->> key): a string as it is, a number, a boolean, an
// object or a list as its JSON text, and a JSON null as no value. It is read in one place, Postgres,
// so the value an Enrollment keeps and the value an exit or goal Event carries are written alike:
// a number decoded into Go would print otherwise.

// keyText writes the Event's value of the key in a statement over the events table: its
// properties' member key as text, NULL when it has none.
func keyText(sel *entsql.Selector, key string) func(b *entsql.Builder) {
	return func(b *entsql.Builder) {
		writeKeyText(b, key, func(b *entsql.Builder) { b.Ident(sel.C(event.FieldProperties)) })
	}
}

// keyValueOf is the value of the key the Event stored with sourceID carries, read from its whole
// stored properties (an Event weighing more than a Rule sees still has its key); nil when it
// carries none, or no such Event is stored (an Erasure removed it, or none began the entry).
func keyValueOf(ctx context.Context, s *ent.Scoped, sourceID, key string) (*string, error) {
	if sourceID == "" {
		return nil, nil
	}
	var rows []struct {
		Value sql.NullString `sql:"value"`
	}
	err := s.Event().Query().
		Where(event.SourceID(sourceID)).
		Modify(func(sel *entsql.Selector) {
			// raw sql: ent has no expression for a JSON member read as text (->>).
			sel.Select().AppendSelectExprAs(entsql.ExprFunc(keyText(sel, key)), "value")
		}).
		Scan(ctx, &rows)
	if err != nil || len(rows) == 0 || !rows[0].Value.Valid {
		return nil, err
	}
	return &rows[0].Value.String, nil
}

// keyOf is the value of the key an entry carries: the one the stored Event it began on holds, or,
// for an Enroll step's entry (ADR 0125), the one the copied `event` of the enrolling Enrollment holds.
func keyOf(ctx context.Context, s *ent.Scoped, o origin, key string) (*string, error) {
	if o.BegunOnRunID == 0 {
		return keyValueOf(ctx, s, o.BegunOnSourceID, key)
	}
	var rows []struct {
		Value sql.NullString `sql:"value"`
	}
	err := s.AutomationRun().Query().
		Where(automationrun.ID(o.BegunOnRunID)).
		Modify(func(sel *entsql.Selector) {
			// raw sql: ent has no expression for a JSON member read as text (->>).
			sel.Select().AppendSelectExprAs(entsql.ExprFunc(func(b *entsql.Builder) {
				writeKeyText(b, key, func(b *entsql.Builder) { b.Ident(sel.C(automationrun.FieldEventProperties)) })
			}), "value")
		}).
		Scan(ctx, &rows)
	if err != nil || len(rows) == 0 || !rows[0].Value.Valid {
		return nil, err
	}
	return &rows[0].Value.String, nil
}

// ofKey is the predicate that a stored Event may act on the Enrollment whose key value is value: it
// carries the key with that value, or does not carry the key, and then acts on every Enrollment of
// the Contact in the Automation (ADR 0165).
func ofKey(key, value string) predicate.Event {
	return func(sel *entsql.Selector) {
		member := keyText(sel, key)
		// raw sql: ent has no expression for a JSON member read as text (->>), and its sqljson
		// comparisons compare JSON values, not the text form an Enrollment keeps.
		sel.Where(entsql.P(func(b *entsql.Builder) {
			b.WriteString("(")
			member(b)
			b.WriteString(" IS NULL OR ")
			member(b)
			b.WriteString(" = ").Arg(value).WriteString(")")
		}))
	}
}

// endsKey is whether the Event stored with sourceID may end the Enrollment: an Enrollment of a
// keyed version only when the Event carries none of the key or the Enrollment's value (ADR 0165),
// any other always. values caches the Event's value of each key name read, so one Event is read
// once per key however many Enrollments it is asked about.
func endsKey(ctx context.Context, s *ent.Scoped, run *ent.AutomationRun, sourceID string, values map[string]*string) (bool, error) {
	key := run.Edges.Version.EnrollmentKey
	if key == nil || run.KeyValue == nil {
		return true, nil
	}
	value, read := values[*key]
	if !read {
		readValue, err := keyValueOf(ctx, s, sourceID, *key)
		if err != nil {
			return false, err
		}
		value = readValue
		values[*key] = value
	}
	return value == nil || *value == *run.KeyValue, nil
}

// previewKey reads a sample Event's key in the same PostgreSQL text form as a stored Event.
func previewKey(ctx context.Context, s *ent.Scoped, contactID int64, key *string, properties map[string]any) (*string, error) {
	if key == nil || properties[*key] == nil {
		return nil, nil
	}
	raw, err := json.Marshal(properties)
	if err != nil {
		return nil, err
	}
	var rows []struct {
		Value sql.NullString `sql:"value"`
	}
	err = s.Contact().Query().Where(contact.ID(contactID)).Modify(func(sel *entsql.Selector) {
		// raw sql: read the sample JSON member with the same operator as an Event's stored properties.
		sel.Select().AppendSelectExprAs(entsql.ExprFunc(func(b *entsql.Builder) {
			writeKeyText(b, *key, func(b *entsql.Builder) { b.Arg(string(raw)).WriteString("::jsonb") })
		}), "value")
	}).Scan(ctx, &rows)
	if err != nil || len(rows) == 0 || !rows[0].Value.Valid {
		return nil, err
	}
	return &rows[0].Value.String, nil
}

func writeKeyText(b *entsql.Builder, key string, document func(*entsql.Builder)) {
	b.WriteString("(")
	document(b)
	b.WriteString(" ->> ").Arg(key).WriteString(")")
}
