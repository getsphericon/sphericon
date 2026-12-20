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

// SchemaProblem is why the app cannot take a setup schema, a closed set the console words itself.
type SchemaProblem string

const (
	ProblemDoesNotCompile       SchemaProblem = "doesNotCompile"
	ProblemTooLarge             SchemaProblem = "tooLarge"
	ProblemRootNotObject        SchemaProblem = "rootNotObject"
	ProblemRootNotClosed        SchemaProblem = "rootNotClosed"
	ProblemPropertyNotString    SchemaProblem = "propertyNotString"
	ProblemPropertyNameNotPlain SchemaProblem = "propertyNameNotPlain"
	ProblemRequiredNotDeclared  SchemaProblem = "requiredNotDeclared"
)

// Unsupported is the problem a setup schema has and the property it concerns, empty when it concerns
// the schema as a whole. It is the contract's reason; the validator's own text, which can name a
// value, stays in the log (cause).
type Unsupported struct {
	Problem  SchemaProblem
	Property string
}

// schemaError is an Unsupported as an error, with the validator's own text.
type schemaError struct {
	reason Unsupported
	cause  error
}

func schemaProblem(problem SchemaProblem, property string, cause error) error {
	return &schemaError{reason: Unsupported{Problem: problem, Property: property}, cause: cause}
}

func (u *schemaError) Error() string {
	text := "setup schema unsupported: " + string(u.reason.Problem)
	if u.reason.Property != "" {
		text += " at " + u.reason.Property
	}
	if u.cause != nil {
		text += ": " + u.cause.Error()
	}
	return text
}

func (u *schemaError) Unwrap() error { return u.cause }

// Schema is a manifest's setup schema: standard JSON Schema 2020-12, compiled for the values it
// checks, and the vendor annotations the server acts on, read from the same document. What the
// console draws from it is the schema itself (ADR 0066), which the catalog entry carries as JSON.
type Schema struct {
	CallbackHeaders []string `json:"x-callback-headers"`
	Identity        []string `json:"x-identity"`
	// Checked are the properties the Provider can check against the account: a sender that sets
	// one is checked when it is saved (ADR 0319).
	Checked    []string         `json:"x-checked"`
	Properties map[string]Field `json:"properties"`
	Required   []string         `json:"required"`
	compiled   *jsonschema.Schema
}

// Field is the part of a property the server acts on beyond its validation.
type Field struct {
	Title        string `json:"title"`
	Callback     bool   `json:"x-callback"`
	CallbackOnly bool   `json:"x-callback-only"`
	WriteOnly    bool   `json:"writeOnly"`
	// ReadOnly is a field the person never types: the Provider reports its value for the account
	// (a bot's username), and the sender takes it from there.
	ReadOnly bool          `json:"readOnly"`
	Options  *OptionSource `json:"x-options"`
	// IdentityUntil, on a field the schema's `x-identity` names, makes the part of the value before
	// its first occurrence the field's identity: a bot token's id before the colon names the bot,
	// whatever secret follows it.
	IdentityUntil string `json:"x-identity-until"`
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
	// DisplayName is the Provider's name as its manifest gives it, which a refusal names.
	DisplayName string
	// CallbackSetup is the adapter's capability to point a sender's callbacks at a URL and read
	// where they point (ADR 0308).
	CallbackSetup bool
	// HookSetup is the adapter's capability to register a sender's hook URL at the Provider and
	// release it (ADR 0319): its own hook setup, or the callback setup of an SMS Provider.
	HookSetup bool
	// SendersPerAccount is how many senders one account takes: an account of a Provider that takes one
	// is the sender itself, so no other account of the Provider, in any Workspace, has its identity.
	SendersPerAccount SendersPerAccount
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
	from, ok := s.SMS.Properties[providers.SenderSetting]
	return ok && !from.WriteOnly && slices.Contains(s.SMS.Required, providers.SenderSetting) && s.compatibleSenderOptions(from)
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
		return ErrSetupUnsupported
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
func parseSchema(raw string) (*Schema, error) { return parseSchemaOf(raw, false) }

// parseUseSchema is parseSchema for the schema of a sender, which may describe no field: a sender
// that takes nothing beyond its account.
func parseUseSchema(raw string) (*Schema, error) { return parseSchemaOf(raw, true) }

func parseSchemaOf(raw string, noFields bool) (*Schema, error) {
	if raw == "" {
		return nil, nil
	}
	if len(raw) > 32<<10 {
		return nil, schemaProblem(ProblemTooLarge, "", nil)
	}
	doc, err := jsonschema.UnmarshalJSON(strings.NewReader(raw))
	if err != nil {
		return nil, schemaProblem(ProblemDoesNotCompile, "", err)
	}
	compiler := jsonschema.NewCompiler()
	compiler.DefaultDraft(jsonschema.Draft2020)
	compiler.UseLoader(noLoader{})
	// The console's validator asserts `format`, and the server answers the same (ADR 0307).
	compiler.AssertFormat()
	if err := compiler.AddResource(schemaResource, doc); err != nil {
		return nil, schemaProblem(ProblemDoesNotCompile, "", err)
	}
	compiled, err := compiler.Compile(schemaResource)
	if err != nil {
		return nil, schemaProblem(ProblemDoesNotCompile, "", err)
	}
	if err := checkAppRules(compiled, noFields); err != nil {
		return nil, err
	}
	schema := Schema{compiled: compiled}
	if err := json.Unmarshal([]byte(raw), &schema); err != nil {
		return nil, schemaProblem(ProblemDoesNotCompile, "", err)
	}
	return &schema, nil
}

func checkAppRules(root *jsonschema.Schema, noFields bool) error {
	if root.Types == nil || !slices.Equal(root.Types.ToStrings(), []string{"object"}) || (len(root.Properties) == 0 && !noFields) {
		return schemaProblem(ProblemRootNotObject, "", nil)
	}
	if open, _ := root.AdditionalProperties.(bool); open {
		return schemaProblem(ProblemRootNotClosed, "", nil)
	}
	for _, name := range slices.Sorted(maps.Keys(root.Properties)) {
		property := root.Properties[name]
		if !fieldIdentifier.MatchString(name) || name == "constructor" || name == "prototype" {
			return schemaProblem(ProblemPropertyNameNotPlain, name, nil)
		}
		if property.Types == nil || !slices.Equal(property.Types.ToStrings(), []string{"string"}) {
			return schemaProblem(ProblemPropertyNotString, name, nil)
		}
	}
	for _, name := range root.Required {
		if _, exists := root.Properties[name]; !exists {
			return schemaProblem(ProblemRequiredNotDeclared, name, nil)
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
		return s.Refuse(selectedField, i18n.ErrorsProviderSettingLookedUp)
	}
	return s.validate(values, selectedField)
}

func (s *Schema) validate(values map[string]string, ignoredRequired string) error {
	refused := map[string][]string{}
	instance := make(map[string]any, len(values))
	for name, value := range values {
		if _, exists := s.Properties[name]; !exists {
			refused[name] = append(refused[name], i18n.T(i18n.ErrorsProviderSettingNotOffered, s.field(name)))
			continue
		}
		// A blank value is a value not given, as the console's form leaves it out.
		if strings.TrimSpace(value) != "" {
			instance[name] = value
		}
	}
	err := s.compiled.Validate(instance)
	if invalid, ok := errors.AsType[*jsonschema.ValidationError](err); ok {
		s.collectRefusals(invalid, refused, ignoredRequired)
	} else if err != nil {
		return invalidSetup()
	}
	if len(refused) == 0 {
		return nil
	}
	// A refusal of the whole is reported under the empty name, which Under places at its parent.
	form := &validation.FieldsError{}
	for _, name := range slices.Sorted(maps.Keys(refused)) {
		form.Add(name, i18n.ID{}, lo.Uniq(refused[name])...)
	}
	return form
}

// Refuse refuses the setting name with the message id, worded with the setting's title: a refusal
// at that field, for a rule the schema cannot state.
func (s *Schema) Refuse(name string, id i18n.ID) *validation.FieldsError {
	form := &validation.FieldsError{}
	form.Add(name, i18n.ID{}, i18n.T(id, s.field(name)))
	return form
}

// field is the arguments a message about the property name is worded with: its title, or its key
// where the manifest gives none.
func (s *Schema) field(name string) map[string]any {
	label := s.Properties[name].Title
	if label == "" {
		label = name
	}
	return map[string]any{"Field": label}
}

// collectRefusals words each leaf of the validator's errors for the field it is at, from its kind
// alone: the validator's own text names the value, which an error never carries. A leaf at no field
// refuses the settings as a whole, whatever its kind.
func (s *Schema) collectRefusals(err *jsonschema.ValidationError, refused map[string][]string, ignoredRequired string) {
	if len(err.Causes) > 0 {
		for _, cause := range err.Causes {
			s.collectRefusals(cause, refused, ignoredRequired)
		}
		return
	}
	if missing, ok := err.ErrorKind.(*kind.Required); ok {
		for _, name := range missing.Missing {
			if name != ignoredRequired {
				refused[name] = append(refused[name], i18n.T(i18n.ErrorsIntegrationFieldRequired, nil))
			}
		}
		return
	}
	if len(err.InstanceLocation) == 0 {
		refused[""] = append(refused[""], i18n.T(i18n.ErrorsProviderSettingsDoNotFit, nil))
		return
	}
	name := err.InstanceLocation[0]
	args := s.field(name)
	var message string
	switch k := err.ErrorKind.(type) {
	case *kind.MinLength:
		args["Min"] = k.Want
		message = i18n.T(i18n.ErrorsTooShort, args)
	case *kind.MaxLength:
		args["Max"] = k.Want
		message = i18n.T(i18n.ErrorsTooLong, args)
	case *kind.Pattern:
		message = i18n.T(i18n.ErrorsPatternMismatch, args)
	case *kind.Format:
		args["Format"] = k.Want
		message = i18n.T(i18n.ErrorsProviderSettingFormat, args)
	case *kind.Const, *kind.Enum:
		message = i18n.T(i18n.ErrorsProviderSettingNotOffered, args)
	default:
		message = i18n.T(i18n.ErrorsProviderSettingInvalid, args)
	}
	refused[name] = append(refused[name], message)
}

func invalidSetup() error {
	return validation.Refuse("invalid provider settings", i18n.ErrorsProviderSettingsInvalid)
}
