package providercatalog

import (
	"maps"
	"slices"

	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// Fields are the fields of a Provider's schema as a request gives them: the secrets, which the schema
// marks `writeOnly`, apart from the rest, so that the contract can tell a credential from a plain
// setting. What is checked, sent to the Provider and stored is one set of values (Schema.Join).
type Fields struct {
	Values  map[string]string
	Secrets map[string]string
}

// Join makes the one set of values the schema checks. A secret given among the values, or any other
// field among the secrets, is refused where it was given: the contract says which is which.
func (s *Schema) Join(in Fields) (map[string]string, *validation.FieldsError) {
	form := &validation.FieldsError{}
	for _, name := range slices.Sorted(maps.Keys(in.Values)) {
		if s.IsSecret(name) {
			form.Add(validation.Nested(fieldname.Values, name), i18n.ID{}, i18n.Msg(i18n.ErrorsProviderSettingSecret, s.field(name)))
		}
	}
	for _, name := range slices.Sorted(maps.Keys(in.Secrets)) {
		if _, declared := s.Properties[name]; !declared {
			form.Add(validation.Nested(fieldname.Secrets, name), i18n.ID{}, i18n.Msg(i18n.ErrorsProviderSettingNotOffered, s.field(name)))
		} else if !s.IsSecret(name) {
			form.Add(validation.Nested(fieldname.Secrets, name), i18n.ID{}, i18n.Msg(i18n.ErrorsProviderSettingNotSecret, s.field(name)))
		}
	}
	if len(form.Fields) != 0 {
		return nil, form
	}
	return in.joined(), nil
}

// Blank reports whether no field has a value.
func (f Fields) Blank() bool {
	for _, value := range f.joined() {
		if value != "" {
			return false
		}
	}
	return true
}

func (f Fields) joined() map[string]string {
	values := make(map[string]string, len(f.Values)+len(f.Secrets))
	maps.Copy(values, f.Values)
	maps.Copy(values, f.Secrets)
	return values
}

// Split is Join undone.
func (s *Schema) Split(values map[string]string) Fields {
	fields := Fields{Values: map[string]string{}, Secrets: map[string]string{}}
	for name, value := range values {
		if s.IsSecret(name) {
			fields.Secrets[name] = value
		} else {
			fields.Values[name] = value
		}
	}
	return fields
}

// Place names each refused field of the schema as a request gives it: `secrets.<property>` or
// `values.<property>`. A refusal of the whole, such as of a rule over several fields, is on `values`.
func (s *Schema) Place(form *validation.FieldsError) *validation.FieldsError {
	placed := &validation.FieldsError{Fields: slices.Clone(form.Fields), Summary: form.Summary}
	for i, field := range placed.Fields {
		if field.Name == "" {
			placed.Fields[i].Name = fieldname.Values
		} else {
			placed.Fields[i].Name = s.At(field.Name)
		}
	}
	return placed
}

// At is where a request gives the field name.
func (s *Schema) At(name string) string {
	if s.IsSecret(name) {
		return validation.Nested(fieldname.Secrets, name)
	}
	return validation.Nested(fieldname.Values, name)
}
