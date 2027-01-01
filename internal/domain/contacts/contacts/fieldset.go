package contacts

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/stateless/fieldvalue"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/intakemetrics"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/customfieldtype"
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
func (m *Module) WriteField(ctx context.Context, s *scoped.Scoped, contactID int64, w FieldWrite) error {
	return m.bus.WithinScopedTx(ctx, s, func(ts *scoped.Scoped) error {
		return m.WriteFieldIn(ctx, ts, contactID, w)
	})
}

// WriteFieldIn does what the Set field w says inside the transaction s is bound to, as a Rule's
// Action and an Automation's Step both do it: a literal is written as saved, a clear removes the
// value, and a property is the value of w's key in source (the Event the Rule fired on, the Event
// the Enrollment began with, an earlier step's kept copy). A source with no such key is
// ErrNoSuchProperty, and the writes refuse as writeField does.
func (m *Module) WriteFieldIn(ctx context.Context, s *scoped.Scoped, contactID int64, write FieldWrite) error {
	value, err := write.Value()
	if err != nil {
		return err
	}
	return m.writeField(ctx, s, contactID, write.Set.Field, value)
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

// writeField gives the Contact's Custom field of the key the value, or clears it for nil, inside
// the transaction s is bound to, which the module's bus opened. The Contact is locked first (as
// ApplyTagIn locks it), so two writes of it are ordered. It refuses a key the Workspace's catalogue
// has no field of (ErrCustomFieldNotFound) and a value the field's type does not read
// (ErrCustomFieldType, TypeReads), and it records contact.field_changed, with the cause the context
// carries, only when the value changes: the same value again writes and records nothing, as does
// clearing a field the Contact holds no value of, and a cleared value is recorded without one. The
// write is the actor's of s; a write through no Agent connection carries no send-lock mark
// (keepDates).
func (m *Module) writeField(ctx context.Context, s *scoped.Scoped, contactID int64, key string, value *any) error {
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
	if fieldvalue.Same(before.CustomFields[key], fields[key]) {
		return nil
	}
	q := s.Contact().UpdateOneID(contactID).SetCustomFields(fields)
	_, err = (contactWrite{module: m, origin: intakemetrics.OriginInstance, record: true}).save(ctx, s, before, q.Save, Core{})
	return err
}

// editedFields is stored, a Contact's Custom fields, with the values a Member changed in it (ADR
// 0415). An edit declares no field and coerces no value: it refuses a key the Workspace's catalogue
// has no field of (ErrFieldWriteUnknown) and a value the field's type does not read
// (ErrCustomFieldType), each at its key. A text is trimmed, and nil or a blank one clears the value.
// A value equal to the stored one is no edit and is kept unchecked, so a Contact sent back as it was
// read is taken also when a retype left it a value its field no longer reads.
func editedFields(ctx context.Context, s *scoped.Scoped, stored, edits map[string]any) (map[string]any, error) {
	changed := lo.OmitBy(edits, func(key string, value any) bool { return fieldvalue.Same(stored[key], value) })
	defined, err := fieldTypes(ctx, s, changed)
	if err != nil {
		return nil, err
	}
	fields := lo.Assign(stored)
	for _, key := range slices.Sorted(maps.Keys(changed)) {
		t, known := defined[key]
		if !known {
			return nil, ErrFieldWriteUnknown.Args(map[string]any{"Field": key}).On(validation.Nested(fieldname.CustomFields, key))
		}
		value := changed[key]
		if text, ok := value.(string); ok {
			value = lo.Ternary[any](strings.TrimSpace(text) == "", nil, strings.TrimSpace(text))
		}
		if value == nil {
			delete(fields, key)
			continue
		}
		if !TypeReads(t, value) {
			return nil, refuseType(key, t)
		}
		fields[key] = value
	}
	return fields, nil
}

// GivePhone gives the Contact the number, in E.164, that a person showed is theirs by texting its
// Start token from it (ADR 0088), inside the transaction s is bound to. It writes nothing where the
// Contact has a phone already or is gone, or another Contact holds the number: the number stays
// there.
func (m *Module) GivePhone(ctx context.Context, s *scoped.Scoped, contactID int64, number string) error {
	locked, err := m.locks.Lock(ctx, s, contactID)
	if ent.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("lock contact: %w", err)
	}
	before := locked.Contact()
	if before.Phone != nil {
		return nil
	}
	q := s.Contact().UpdateOneID(contactID).SetPhone(number)
	_, err = (contactWrite{module: m, origin: intakemetrics.OriginInstance, record: true}).save(ctx, s, before, q.Save, Core{})
	if errors.Is(err, ErrPhoneTaken) {
		return nil
	}
	return err
}

// refuseType is ErrCustomFieldType naming the field and its type.
func refuseType(key string, t customfieldtype.Type) error {
	return ErrCustomFieldType.
		Args(map[string]any{"Field": key, "Type": string(t)}).
		On(validation.Nested(fieldname.CustomFields, key))
}

// PreviewFieldWrite resolves the value and the same catalogue checks as a live write.
func (m *Module) PreviewFieldWrite(ctx context.Context, s *scoped.Scoped, write FieldWrite) (*any, error) {
	value, err := write.Value()
	if err != nil {
		return nil, err
	}
	if err := m.checkFieldValue(ctx, s, write.Set.Field, value); err != nil {
		return nil, err
	}
	return value, nil
}

func (m *Module) checkFieldValue(ctx context.Context, s *scoped.Scoped, key string, value *any) error {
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
