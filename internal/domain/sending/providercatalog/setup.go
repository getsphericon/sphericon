package providercatalog

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/samber/lo"
	"github.com/santhosh-tekuri/jsonschema/v6"
	"github.com/santhosh-tekuri/jsonschema/v6/kind"

	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// Schema is a manifest's setup schema: standard JSON Schema 2020-12, compiled for the values it
// checks, and the vendor annotations the server acts on, read from the same document. What the
// console draws from it is the schema itself (ADR 0066), which the catalog entry carries as JSON.
type Schema struct {
	CallbackHeaders []string         `json:"x-callback-headers"`
	Identity        []string         `json:"x-identity"`
	Properties      map[string]Field `json:"properties"`
	Required        []string         `json:"required"`
	compiled        *jsonschema.Schema
}

// Field is the part of a property the server acts on beyond its validation.
type Field struct {
	Callback     bool          `json:"x-callback"`
	CallbackOnly bool          `json:"x-callback-only"`
	WriteOnly    bool          `json:"writeOnly"`
	Options      *OptionSource `json:"x-options"`
}

type OptionSource struct {
	Exclusive bool     `json:"exclusive"`
	Source    string   `json:"source"`
	DependsOn []string `json:"dependsOn"`
}

type Setup struct {
	ProviderID        providers.ID
	Version           uint32
	Account           *Schema
	SMS               *Schema
	DeliveryCallbacks bool
}

func (s Setup) compatibleSMS() bool {
	if s.Account == nil || s.SMS == nil {
		return false
	}
	for name := range s.Account.Properties {
		field := s.Account.Properties[name]
		if field.Options != nil || (field.CallbackOnly && !field.Callback) {
			return false
		}
	}
	from, ok := s.SMS.Properties["from"]
	return ok && !from.WriteOnly && slices.Contains(s.SMS.Required, "from") && s.compatibleSenderOptions(from)
}

// The sender can depend on static, non-secret settings. Only those fields
// have a representation in the route config and its form.
func (s Setup) compatibleSenderOptions(from Field) bool {
	if from.Options == nil {
		return len(s.SMS.Properties) == 1
	}
	if len(s.SMS.Properties) != len(from.Options.DependsOn)+1 {
		return false
	}
	seen := make(map[string]bool, len(from.Options.DependsOn))
	for _, name := range from.Options.DependsOn {
		field, exists := s.SMS.Properties[name]
		if seen[name] || !exists || field.WriteOnly || field.Options != nil || !slices.Contains(s.SMS.Required, name) {
			return false
		}
		seen[name] = true
	}
	return true
}

// ValidateAccount checks a Connection's authorization; a refusal names its fields under
// `authorization`, where the request holds them.
func (s Setup) ValidateAccount(values map[string]string) error {
	if values["signatureSecret"] != "" && !s.DeliveryCallbacks {
		return errSetupUnsupported
	}
	err := s.Account.Validate(values)
	if form, ok := errors.AsType[*validation.FieldsError](err); ok {
		return form.Under(fieldname.Authorization)
	}
	return err
}

var fieldIdentifier = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9]{0,63}$`)

const schemaResource = "schema.json"

// noLoader refuses every reference outside the schema's own document: a manifest comes from an
// operator's adapter and never makes the server read a file or a URL.
type noLoader struct{}

func (noLoader) Load(url string) (any, error) {
	return nil, fmt.Errorf("reference %q is outside the schema", url)
}

// parseSchema compiles raw as JSON Schema 2020-12 and holds it to the app's own rules, which are
// narrower than JSON Schema where storage and the executors need it: the root is an object that
// takes no property it does not declare, and every property is a string, since settings travel as
// strings. An empty raw is no schema (nil, nil).
func parseSchema(raw string) (*Schema, error) {
	if raw == "" {
		return nil, nil
	}
	if len(raw) > 32<<10 {
		return nil, errors.New("schema too large")
	}
	doc, err := jsonschema.UnmarshalJSON(strings.NewReader(raw))
	if err != nil {
		return nil, err
	}
	compiler := jsonschema.NewCompiler()
	compiler.DefaultDraft(jsonschema.Draft2020)
	compiler.UseLoader(noLoader{})
	if err := compiler.AddResource(schemaResource, doc); err != nil {
		return nil, err
	}
	compiled, err := compiler.Compile(schemaResource)
	if err != nil {
		return nil, err
	}
	if err := checkAppRules(compiled); err != nil {
		return nil, err
	}
	schema := Schema{compiled: compiled}
	if err := json.Unmarshal([]byte(raw), &schema); err != nil {
		return nil, err
	}
	return &schema, nil
}

func checkAppRules(root *jsonschema.Schema) error {
	if root.Types == nil || !slices.Equal(root.Types.ToStrings(), []string{"object"}) || len(root.Properties) == 0 {
		return errors.New("the root is not an object with properties")
	}
	if open, _ := root.AdditionalProperties.(bool); open {
		return errors.New("the root takes undeclared properties")
	}
	for name, property := range root.Properties {
		if !fieldIdentifier.MatchString(name) || name == "constructor" || name == "prototype" {
			return fmt.Errorf("property %q is not a plain identifier", name)
		}
		if property.Types == nil || !slices.Equal(property.Types.ToStrings(), []string{"string"}) {
			return fmt.Errorf("property %q is not a string", name)
		}
	}
	for _, name := range root.Required {
		if _, exists := root.Properties[name]; !exists {
			return fmt.Errorf("required %q is not a property", name)
		}
	}
	return nil
}

// Validate checks a complete set of settings. A refusal is a *validation.FieldsError naming each
// field it concerns; it never carries a value.
func (s *Schema) Validate(values map[string]string) error {
	return s.validate(values, "")
}

// ValidateDependencies checks just the settings required for a lookup: selectedField, the one
// looked up, is left out of what is required and must not be given.
func (s *Schema) ValidateDependencies(values map[string]string, selectedField string) error {
	if _, exists := values[selectedField]; exists {
		return invalidSetup()
	}
	return s.validate(values, selectedField)
}

func (s *Schema) validate(values map[string]string, ignoredRequired string) error {
	refused := map[string][]string{}
	instance := make(map[string]any, len(values))
	for name, value := range values {
		if _, exists := s.Properties[name]; !exists {
			refused[name] = append(refused[name], i18n.T(i18n.ErrorsProviderSettingNotOffered, map[string]any{"Field": name}))
			continue
		}
		instance[name] = value
	}
	for _, name := range s.Required {
		if name != ignoredRequired && strings.TrimSpace(values[name]) == "" {
			refused[name] = []string{i18n.T(i18n.ErrorsIntegrationFieldRequired, nil)}
		}
	}
	err := s.compiled.Validate(instance)
	if invalid, ok := errors.AsType[*jsonschema.ValidationError](err); ok {
		collectRefusals(invalid, refused, ignoredRequired)
	} else if err != nil {
		return invalidSetup()
	}
	if len(refused) == 0 {
		return nil
	}
	names := slices.Sorted(maps.Keys(refused))
	form := &validation.FieldsError{}
	for _, name := range names {
		form.Add(name, i18n.ID{}, lo.Uniq(refused[name])...)
	}
	return form
}

// collectRefusals words each leaf of the validator's errors for the field it is at, from its kind
// alone: the validator's own text names the value, which an error never carries. A field already
// refused as blank keeps that one message.
func collectRefusals(err *jsonschema.ValidationError, refused map[string][]string, ignoredRequired string) {
	if len(err.Causes) > 0 {
		for _, cause := range err.Causes {
			collectRefusals(cause, refused, ignoredRequired)
		}
		return
	}
	if missing, ok := err.ErrorKind.(*kind.Required); ok {
		for _, name := range missing.Missing {
			if _, blank := refused[name]; !blank && name != ignoredRequired {
				refused[name] = []string{i18n.T(i18n.ErrorsIntegrationFieldRequired, nil)}
			}
		}
		return
	}
	if len(err.InstanceLocation) == 0 {
		return
	}
	name := err.InstanceLocation[0]
	if len(refused[name]) > 0 && refused[name][0] == i18n.T(i18n.ErrorsIntegrationFieldRequired, nil) {
		return
	}
	field := map[string]any{"Field": name}
	var message string
	switch k := err.ErrorKind.(type) {
	case *kind.MinLength:
		field["Min"] = k.Want
		message = i18n.T(i18n.ErrorsTooShort, field)
	case *kind.MaxLength:
		field["Max"] = k.Want
		message = i18n.T(i18n.ErrorsTooLong, field)
	case *kind.Pattern:
		message = i18n.T(i18n.ErrorsPatternMismatch, field)
	default:
		message = i18n.T(i18n.ErrorsProviderSettingNotOffered, field)
	}
	refused[name] = append(refused[name], message)
}

func invalidSetup() error {
	return validation.Unprocessable("invalid provider settings", i18n.ErrorsProviderSettingsInvalid)
}
