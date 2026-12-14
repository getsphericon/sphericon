package contacts

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"slices"

	entsql "entgo.io/ent/dialect/sql"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/customfield"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/localcalendar"
)

// ErrReservedKey means a Custom field was given the key of a core attribute or an alias key.
var ErrReservedKey = validation.Refuse("contacts: a custom field key names a contact attribute", i18n.ErrorsCustomFieldKeyReserved)

// ErrCustomFieldType means a Contact intake row gave a Custom field the Workspace has a value its
// type does not read (TypeReads, ADR 0138): the refusal names the field and its type.
var ErrCustomFieldType = validation.RefuseField(fieldname.CustomFields, "contacts: a custom field value is not of the field's type", i18n.ErrorsCustomFieldTypeMismatch)

// checkFieldTypes refuses a value of kv whose Custom field the Workspace has and whose type does not
// read it (ErrCustomFieldType, naming the first such field by key). A key the Workspace has no field
// of is declared by its use (EnsureCustomFields), typed from its value.
func checkFieldTypes(ctx context.Context, s *ent.Scoped, kv map[string]any) error {
	defined, err := fieldTypes(ctx, s, kv)
	if err != nil {
		return err
	}
	return refuseFieldTypes(kv, defined)
}

// fieldTypes are the types of the Custom fields the Workspace has of kv's keys, by key.
func fieldTypes(ctx context.Context, s *ent.Scoped, kv map[string]any) (map[string]customfield.Type, error) {
	if len(kv) == 0 {
		return nil, nil
	}
	var rows []struct {
		Key  string           `sql:"key"`
		Type customfield.Type `sql:"type"`
	}
	err := s.CustomField().Query().Where(customfield.KeyIn(lo.Keys(kv)...)).
		Select(customfield.FieldKey, customfield.FieldType).
		Scan(ctx, &rows)
	if err != nil {
		return nil, fmt.Errorf("read custom fields: %w", err)
	}
	out := make(map[string]customfield.Type, len(rows))
	for _, r := range rows {
		out[r.Key] = r.Type
	}
	return out, nil
}

// refuseFieldTypes is checkFieldTypes over the types the Workspace has (fieldTypes).
func refuseFieldTypes(kv map[string]any, defined map[string]customfield.Type) error {
	for _, key := range slices.Sorted(maps.Keys(defined)) {
		if t := defined[key]; !TypeReads(t, kv[key]) {
			return ErrCustomFieldType.
				Args(map[string]any{"Field": key, "Type": string(t)}).
				On(validation.Nested(fieldname.CustomFields, key))
		}
	}
	return nil
}

// EnsureCustomFields implements declared-by-use Custom fields (ADR 0006): for each
// key in the incoming attribute map it auto-creates a typed CustomField definition
// (idempotent upsert on (workspace_id, key)) and returns the values to merge into a
// Contact's custom_fields. There is no schemaless "trait" — every attribute is a
// first-class, typed, renameable definition from the first sight.
//
// Type is inferred from the value's JSON shape on first sight (inferFieldType). A later value of a
// conflicting type does NOT retype or reject (declared-by-use must not break ingest): the stored
// value keeps its own JSON type, the definition's type is left as-is, and a Condition leaf of the
// field's type is false on it. A person changes the type (the use case
// internal/usecase/customfieldretyping). A key that names a core attribute or an alias key is
// refused (ADR 0072).
func (m *Module) EnsureCustomFields(ctx context.Context, s *ent.Scoped, kv map[string]any) (map[string]any, error) {
	defined, err := fieldTypes(ctx, s, kv)
	if err != nil {
		return nil, err
	}
	return ensureFields(ctx, s, kv, defined)
}

// ensureFields is EnsureCustomFields over the types the Workspace has of kv's keys (fieldTypes):
// only the keys not defined yet are inserted, so an ingest of known keys reads once and writes
// nothing, rather than an insert per key that only conflicts.
func ensureFields(ctx context.Context, s *ent.Scoped, kv map[string]any, defined map[string]customfield.Type) (map[string]any, error) {
	if len(kv) == 0 {
		return nil, nil
	}
	keys := lo.Without(lo.Keys(kv), "")
	if slices.ContainsFunc(keys, func(k string) bool { return reservedKeys[k] }) {
		return nil, ErrReservedKey
	}
	out := make(map[string]any, len(keys))
	for _, key := range keys {
		val := kv[key]
		out[key] = val
		if _, known := defined[key]; known {
			continue
		}
		// DO NOTHING, not Ignore: an insert is the audited create of the definition under
		// a User or API token (ADR 0022); a conflict (a concurrent first use) writes nothing.
		err := s.CustomField().Create().
			SetKey(key).
			SetName(key).
			SetType(inferFieldType(val)).
			OnConflictColumns(customfield.FieldWorkspaceID, customfield.FieldKey).
			DoNothing().
			Exec(ctx)
		_, err = db.Inserted(err)
		if err != nil {
			return nil, err
		}
	}
	return out, nil
}

// withTraits is in with its Traits split into Core and CustomFields. A trait of a Custom field the
// Workspace has not defined is kept only for ServerContent (ADR 0258): the rest of an Identify's
// traits is dropped, as an invalid value of a core attribute is (ADR 0072).
func (m *Module) withTraits(ctx context.Context, s *ent.Scoped, in UpsertInput) (UpsertInput, error) {
	if in.Traits == nil {
		return in, nil
	}
	core, fields := FromTraits(in.Traits)
	in.Traits = nil
	in.Core = core
	if !in.ServerContent {
		var err error
		if fields, err = definedFields(ctx, s, fields); err != nil {
			return in, err
		}
	}
	in.CustomFields = lo.Assign(in.CustomFields, fields)
	return in, nil
}

// definedFields is the part of kv whose keys are defined Custom fields.
func definedFields(ctx context.Context, s *ent.Scoped, kv map[string]any) (map[string]any, error) {
	if len(kv) == 0 {
		return nil, nil
	}
	var defined []string
	if err := s.CustomField().Query().Where(customfield.KeyIn(lo.Keys(kv)...)).Select(customfield.FieldKey).Scan(ctx, &defined); err != nil {
		return nil, err
	}
	return lo.PickByKeys(kv, defined), nil
}

// Domain errors of a Custom field's edit. Callers match with errors.Is.
var (
	// ErrCustomFieldNotFound means no such Custom field in this Workspace.
	ErrCustomFieldNotFound = validation.NotFound("contacts: custom field not found", i18n.ErrorsCustomFieldNotFound)
	// ErrCustomFieldRevisionChanged: the edit was made on a revision the Custom field has moved past
	// (ADR 0119): someone wrote it since the client read it. Nothing is written.
	ErrCustomFieldRevisionChanged = validation.Conflict("contacts: custom field changed since it was read", i18n.ErrorsCustomFieldRevisionChanged).Coded(validation.CodeRevisionChanged)
)

// CustomFieldUpdateInput is an edit of a Custom field: its display name and its type. The key never
// changes: Contacts' values and Condition leaves address the field by it.
type CustomFieldUpdateInput struct {
	// Revision is the Custom field's revision the edit was made on (ADR 0119); nil names none, and
	// the last write wins (ADR 0205).
	Revision *int64
	Name     patch.Field[string]
	// Type is a value of the contract's enum, which is ent's: a type a field cannot have is refused
	// at the edge and never reaches the module.
	Type patch.Field[string]
}

// CustomField returns the Custom field with the given id, ErrCustomFieldNotFound when the Workspace
// has none.
func (m *Module) CustomField(ctx context.Context, s *ent.Scoped, id int64) (*ent.CustomField, error) {
	field, err := s.CustomField().Get(ctx, id)
	return field, db.NotFoundAs(err, ErrCustomFieldNotFound)
}

// CustomFieldsPage returns one page of the Workspace's Custom fields read by cursor (ADR 0222),
// newest first with the id as the tiebreaker. A cursor no page handed out is
// pagination.ErrBadCursor.
func (m *Module) CustomFieldsPage(ctx context.Context, s *ent.Scoped, p pagination.NewestParams) (pagination.NewestPage[*ent.CustomField], error) {
	return pagination.ReadNewest(ctx, s.CustomField().Query(), p, func(r *ent.CustomField) pagination.Newest { return pagination.NewestOf(r.CreatedAt, r.ID) })
}

// CustomFields returns the Workspace's whole Custom field catalogue, ascending by key. The site's
// Workspace settings read it whole; the external API reads CustomFieldsPage.
func (m *Module) CustomFields(ctx context.Context, s *ent.Scoped) ([]*ent.CustomField, error) {
	return s.CustomField().Query().Order(ent.Asc(customfield.FieldKey)).All(ctx)
}

// HasCustomField reports whether the Workspace's Custom field catalogue has a field of the key.
func (m *Module) HasCustomField(ctx context.Context, s *ent.Scoped, key string) (bool, error) {
	ok, err := s.CustomField().Query().Where(customfield.Key(key)).Exist(ctx)
	if err != nil {
		return false, fmt.Errorf("look up custom field %q: %w", key, err)
	}
	return ok, nil
}

// CustomFieldByKey returns the Workspace's Custom field of the key, nil when its catalogue has
// none.
func (m *Module) CustomFieldByKey(ctx context.Context, s *ent.Scoped, key string) (*ent.CustomField, error) {
	field, err := s.CustomField().Query().Where(customfield.Key(key)).Only(ctx)
	if ent.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("look up custom field %q: %w", key, err)
	}
	return field, nil
}

// CustomFieldsByKey returns the Workspace's Custom fields of the keys, keyed by key: a key the
// catalogue has no field of is not a key.
func (m *Module) CustomFieldsByKey(ctx context.Context, s *ent.Scoped, keys []string) (map[string]*ent.CustomField, error) {
	byKey := map[string]*ent.CustomField{}
	if len(keys) == 0 {
		return byKey, nil
	}
	fields, err := s.CustomField().Query().Where(customfield.KeyIn(keys...)).All(ctx)
	if err != nil {
		return nil, fmt.Errorf("look up custom fields by key: %w", err)
	}
	for _, f := range fields {
		byKey[f.Key] = f
	}
	return byKey, nil
}

// inferFieldType maps a JSON-decoded value to a CustomField type. Numbers decode to
// float64 (encoding/json) or json.Number; booleans to bool; a string in one of the ISO forms of a
// date is a datetime (localcalendar.IsISODate); everything else (other strings, objects, arrays,
// null) is treated as a string definition.
func inferFieldType(v any) customfield.Type {
	switch val := v.(type) {
	case bool:
		return customfield.TypeBool
	case float64, float32, int, int64, json.Number:
		return customfield.TypeNumber
	case string:
		if localcalendar.IsISODate(val) {
			return customfield.TypeDatetime
		}
		return customfield.TypeString
	default:
		return customfield.TypeString
	}
}

// TypeReads reports whether a Custom field of type t reads value, the one type check of a Custom
// field's value (ADR 0125): strict JSON types, no coercion. A number field reads a JSON number, a
// boolean field a JSON boolean, a string field a JSON string, and a datetime field a string in an
// ISO form ingest reads as a datetime (localcalendar.IsISODate). An object, a list and null are
// read by no type, and "42" is no number.
func TypeReads(t customfield.Type, value any) bool {
	switch t {
	case customfield.TypeNumber:
		switch value.(type) {
		case float64, float32, int, int64, json.Number:
			return true
		}
	case customfield.TypeBool:
		_, ok := value.(bool)
		return ok
	case customfield.TypeString:
		_, ok := value.(string)
		return ok
	case customfield.TypeDatetime:
		s, ok := value.(string)
		return ok && localcalendar.IsISODate(s)
	}
	return false
}

// jsonTypesRead is the one table of what a Custom field of each type reads: the JSON type
// (jsonb_typeof, jsonpath's type()) of its value. A datetime field reads a string, of which only
// those in an ISO form (TypeReads).
var jsonTypesRead = map[customfield.Type]string{
	customfield.TypeNumber:   "number",
	customfield.TypeBool:     "boolean",
	customfield.TypeString:   "string",
	customfield.TypeDatetime: "string",
}

// ReadJSONType is the JSON type of the value a Custom field of type t reads (TypeReads), false for
// a type the table does not list.
func ReadJSONType(t customfield.Type) (string, bool) {
	kind, ok := jsonTypesRead[t]
	return kind, ok
}

// UnreadCount is how many of the Workspace's Contacts hold a stored value for the field that a
// Custom field of type t does not read (TypeReads, ADR 0247): what a retype to t leaves out of
// the field's tests. A missing key and a JSON null are no value, and are not counted.
func (m *Module) UnreadCount(ctx context.Context, s *ent.Scoped, id int64, t customfield.Type) (UnreadCount, error) {
	field, err := m.CustomField(ctx, s, id)
	if err != nil {
		return UnreadCount{}, err
	}
	n, err := unreadCount(ctx, s, field, t)
	return UnreadCount{Count: n}, err
}

// UnreadCount is the answer of Module.UnreadCount.
type UnreadCount struct {
	// Count is the Contacts whose stored value the candidate type does not read.
	Count int
}

func unreadCount(ctx context.Context, s *ent.Scoped, field *ent.CustomField, t customfield.Type) (int, error) {
	read, ok := ReadJSONType(t)
	if !ok {
		return 0, fmt.Errorf("count unread values of %q: no type %q", field.Key, t)
	}
	// The JSON type of the field's value: NULL for a missing key, "null" for a JSON null.
	typed := func(sel *entsql.Selector, b *entsql.Builder) {
		b.WriteString("jsonb_typeof(").WriteString(sel.C(contact.FieldCustomFields)).WriteString(" -> ").Arg(field.Key).WriteString("::text)")
	}
	other := func(types ...string) predicate.Contact {
		return func(sel *entsql.Selector) {
			// raw sql: ent has no predicate for the JSON type of a key of a JSON column
			sel.Where(entsql.P(func(b *entsql.Builder) {
				typed(sel, b)
				b.WriteString(" NOT IN (")
				for i, typ := range types {
					if i > 0 {
						b.WriteString(", ")
					}
					b.Arg(typ)
				}
				b.WriteString(")")
			}))
		}
	}
	unread, err := s.Contact().Query().Where(other(read, "null")).Count(ctx)
	if err != nil {
		return 0, fmt.Errorf("count values of %q that %s does not read: %w", field.Key, t, err)
	}
	switch t {
	case customfield.TypeNumber, customfield.TypeBool, customfield.TypeString:
		return unread, nil
	case customfield.TypeDatetime:
	}
	// A datetime reads a string in an ISO form, which only the Go reading tells apart: the strings
	// are counted by distinct value.
	var stringValues []struct {
		Value string `sql:"value"`
		Count int    `sql:"count"`
	}
	err = s.Contact().Query().Where(func(sel *entsql.Selector) {
		// raw sql: ent has no predicate for the JSON type of a key of a JSON column
		sel.Where(entsql.P(func(b *entsql.Builder) {
			typed(sel, b)
			b.WriteString(" = ").Arg("string")
		}))
	}).Modify(func(sel *entsql.Selector) {
		// raw sql: the text of a key of a JSON column, grouped
		sel.Select(entsql.As(entsql.Count("*"), "count")).
			AppendSelectExprAs(entsql.ExprFunc(func(b *entsql.Builder) {
				b.WriteString(sel.C(contact.FieldCustomFields)).WriteString(" ->> ").Arg(field.Key)
			}), "value").
			GroupBy("value")
	}).Scan(ctx, &stringValues)
	if err != nil {
		return 0, fmt.Errorf("count strings of %q that are no date: %w", field.Key, err)
	}
	for _, row := range stringValues {
		if !localcalendar.IsISODate(row.Value) {
			unread += row.Count
		}
	}
	return unread, nil
}
