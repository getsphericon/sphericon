package contacts

import (
	"context"
	"maps"
	"reflect"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/customfield"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// The single-field writer (ADR 0125): what a Set field of a Rule or an Automation does. It gives
// one Custom field of the Contact a value or clears it, in the way the batch upsert writes a Custom
// field (written: the Contact's dates kept, each change recorded as contact.field_changed), and
// leaves the rest to the callers it serves: it never creates a Custom field (declared-by-use is
// ingest's, ADR 0006) and never writes a core attribute, since a key the catalogue has no field of
// is refused, and a core attribute is no field of it.

// FieldValue is a Custom field of the catalogue by its key, and the value a write gives it.
type FieldValue struct {
	Key   string
	Value any
}

// SetField writes the Custom field on the Contact in a transaction of its own (SetFieldIn).
func (m *Module) SetField(ctx context.Context, s *ent.Scoped, contactID int64, field FieldValue) error {
	return m.bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped, _ events.Publisher) error {
		return m.SetFieldIn(ctx, ts, contactID, field)
	})
}

// ClearField removes the Custom field of the key from the Contact in a transaction of its own
// (ClearFieldIn).
func (m *Module) ClearField(ctx context.Context, s *ent.Scoped, contactID int64, key string) error {
	return m.bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped, _ events.Publisher) error {
		return m.ClearFieldIn(ctx, ts, contactID, key)
	})
}

// SetFieldIn gives the Contact's Custom field the value, inside the transaction s is
// bound to, which the module's bus opened. The Contact is locked first (as ApplyTagIn locks it), so
// two writes of it are ordered. It refuses a key the Workspace's catalogue has no field of
// (ErrCustomFieldNotFound) and a value the field's type does not read (ErrCustomFieldType, TypeReads),
// and it records contact.field_changed, with the cause the context carries, only when the value
// changes: the same value again writes and records nothing. The write is the actor's of s; a
// write through no Agent connection carries no send-lock mark (keepDates).
func (m *Module) SetFieldIn(ctx context.Context, s *ent.Scoped, contactID int64, field FieldValue) error {
	return m.writeField(ctx, s, contactID, field.Key, &field.Value)
}

// ClearFieldIn removes the Contact's Custom field of the key, as SetFieldIn writes one: a key the
// catalogue has no field of is refused, a field the Contact holds no value of changes and records
// nothing, and a cleared value is recorded without one.
func (m *Module) ClearFieldIn(ctx context.Context, s *ent.Scoped, contactID int64, key string) error {
	return m.writeField(ctx, s, contactID, key, nil)
}

// writeField is SetFieldIn for the value it points to, and ClearFieldIn for nil.
func (m *Module) writeField(ctx context.Context, s *ent.Scoped, contactID int64, key string, value *any) error {
	locked, err := m.locks.Lock(ctx, s, contactID)
	if err != nil {
		return db.NotFoundAs(err, ErrNotFound)
	}
	field, err := m.CustomFieldByKey(ctx, s, key)
	if err != nil {
		return err
	}
	if field == nil {
		return ErrCustomFieldNotFound.On(validation.Nested(fieldname.CustomFields, key))
	}
	if value != nil && !TypeReads(field.Type, *value) {
		return refuseType(key, field.Type)
	}
	before := locked.Contact()
	fields := maps.Clone(before.CustomFields)
	if fields == nil {
		fields = map[string]any{}
	}
	if value == nil {
		delete(fields, key)
	} else {
		fields[key] = *value
	}
	if reflect.DeepEqual(storedValue(before.CustomFields[key]), storedValue(fields[key])) {
		return nil
	}
	q := s.Contact().UpdateOneID(contactID).SetCustomFields(fields)
	_, err = m.written(ctx, s, before, q.Save, true)
	return err
}

// refuseType is ErrCustomFieldType naming the field and its type.
func refuseType(key string, t customfield.Type) error {
	return ErrCustomFieldType.
		Args(map[string]any{"Field": key, "Type": string(t)}).
		On(validation.Nested(fieldname.CustomFields, key))
}
