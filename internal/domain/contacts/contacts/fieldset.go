package contacts

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"reflect"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/customfield"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/ruleaction"
)

// The single-field writer (ADR 0125): what a Set field of a Rule or an Automation does. It gives
// one Custom field of the Contact a value or clears it, in the way the batch upsert writes a Custom
// field (written: the Contact's dates kept, each change recorded as contact.field_changed), and
// leaves the rest to the callers it serves: it never creates a Custom field (declared-by-use is
// ingest's, ADR 0006) and never writes a core attribute, since a key the catalogue has no field of
// is refused, and a core attribute is no field of it.

// ErrFieldWriteUnknown means a Set field of a Rule or an Automation names a key the Workspace's
// catalogue has no Custom field of: it never creates one, and a core attribute is no field of it.
var ErrFieldWriteUnknown = validation.RefuseField(fieldname.Field, "contacts: a field write names no custom field", i18n.ErrorsCustomFieldWriteUnknown)

// CheckFieldWrite is the one check of a Set field against the Workspace's catalogue, at a save and
// at Publish: field is the Custom field of the write's key, nil when the catalogue has none
// (CustomFieldsByKey). It refuses a write of a key the catalogue lacks (ErrFieldWriteUnknown) and a
// literal the field's type does not read (ErrCustomFieldType, TypeReads); a property is read when
// the write runs.
func CheckFieldWrite(field *ent.CustomField, w ruleaction.SetFieldMember) error {
	if field == nil {
		return ErrFieldWriteUnknown.Args(map[string]any{"Field": w.Field})
	}
	if w.Value.Kind == ruleaction.Literal && !TypeReads(field.Type, w.Value.Literal) {
		return refuseType(w.Field, field.Type)
	}
	return nil
}

// FieldValue is a Custom field of the catalogue by its key, and the value a write gives it.
type FieldValue struct {
	Key   string
	Value any
}

// ErrNoSuchProperty means a Set field copies a property its source lacks: no data arrived, so the
// write is skipped, never failed.
var ErrNoSuchProperty = errors.New("contacts: the source of a field write lacks the property")

// FieldWrite is a Set field to do and the properties its property value copies from.
type FieldWrite struct {
	// Set is what to write.
	Set ruleaction.SetFieldMember
	// Source is the Event the Rule fired on, the Event the Enrollment began with, or an earlier
	// step's kept copy; nil when the write copies nothing.
	Source map[string]any
}

// WriteField does what the Set field says in a transaction of its own (WriteFieldIn).
func (m *Module) WriteField(ctx context.Context, s *ent.Scoped, contactID int64, w FieldWrite) error {
	return m.bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped, _ events.Publisher) error {
		return m.WriteFieldIn(ctx, ts, contactID, w)
	})
}

// WriteFieldIn does what the Set field w says inside the transaction s is bound to, as a Rule's
// Action and an Automation's Step both do it: a literal is written as saved, a clear removes the
// value, and a property is the value of w's key in source (the Event the Rule fired on, the Event
// the Enrollment began with, an earlier step's kept copy). A source with no such key is
// ErrNoSuchProperty, and the writes refuse as SetFieldIn does.
func (m *Module) WriteFieldIn(ctx context.Context, s *ent.Scoped, contactID int64, write FieldWrite) error {
	value, err := write.Value()
	if err != nil {
		return err
	}
	if value == nil {
		return m.ClearFieldIn(ctx, s, contactID, write.Set.Field)
	}
	return m.SetFieldIn(ctx, s, contactID, FieldValue{Key: write.Set.Field, Value: *value})
}

// Value resolves the field value. A nil pointer means clear, and a missing property is an error.
func (w FieldWrite) Value() (*any, error) {
	switch w.Set.Value.Kind {
	case ruleaction.Clear:
		return nil, nil
	case ruleaction.Literal:
		return &w.Set.Value.Literal, nil
	case ruleaction.Property:
		value, ok := w.Source[w.Set.Value.Key]
		if !ok {
			return nil, ErrNoSuchProperty
		}
		return &value, nil
	}
	return nil, fmt.Errorf("contacts: a field write of the unknown kind %q", w.Set.Value.Kind)
}

// FieldWriteSkip is the reason a write that failed with err is skipped for, as a Step record and a
// Firing's result keep it, and false for any other error, which is a failure.
func FieldWriteSkip(err error) (automationstep.SkipReason, bool) {
	switch {
	case errors.Is(err, ErrNoSuchProperty):
		return automationstep.SkipNoProperty, true
	case errors.Is(err, ErrCustomFieldType):
		return automationstep.SkipTypeMismatch, true
	case errors.Is(err, ErrCustomFieldNotFound):
		return automationstep.SkipNoField, true
	}
	return "", false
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
	if err := m.checkFieldValue(ctx, s, key, value); err != nil {
		return err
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
	_, err = m.written(ctx, s, contact.SourceInstance, before, q.Save, true)
	return err
}

// refuseType is ErrCustomFieldType naming the field and its type.
func refuseType(key string, t customfield.Type) error {
	return ErrCustomFieldType.
		Args(map[string]any{"Field": key, "Type": string(t)}).
		On(validation.Nested(fieldname.CustomFields, key))
}

// PreviewFieldWrite resolves the value and the same catalogue checks as a live write.
func (m *Module) PreviewFieldWrite(ctx context.Context, s *ent.Scoped, write FieldWrite) (*any, error) {
	value, err := write.Value()
	if err != nil {
		return nil, err
	}
	if err := m.checkFieldValue(ctx, s, write.Set.Field, value); err != nil {
		return nil, err
	}
	return value, nil
}

func (m *Module) checkFieldValue(ctx context.Context, s *ent.Scoped, key string, value *any) error {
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
	return nil
}
