package providercatalog

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"

	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/maypok86/otter/v2"
	"github.com/samber/lo"
	"github.com/santhosh-tekuri/jsonschema/v6"
	"github.com/santhosh-tekuri/jsonschema/v6/kind"

	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// SchemaProblem is why the app cannot take a setup schema, a closed set the frontend words itself.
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
// frontend draws from it is the schema itself (ADR 0066), which the catalog entry carries as JSON.
type Schema struct {
	Identity []string `json:"x-identity"`
	// SenderName names the property that supplies the email From display name.
	SenderName string `json:"x-sender-name"`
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
	ProviderID providers.ID
	// Version is the settings version the manifest writes and VersionsRead those it reads, the
	// written one among them (ADR 0349).
	Version      uint32
	VersionsRead []uint32
	Account      *Schema
	DataSource   *integrationv1.DataSourceDefinition
	// ConnectsAccount is a Provider whose account is connected and checked (connectsAccount).
	ConnectsAccount bool
	AccountFree     bool
	// Keyed is an account whose settings hold a client ID and a secret of its own, for which the Provider
	// issues the tokens its operations take (ADR 0401).
	Keyed             bool
	SMS               *Schema
	DeliveryCallbacks bool
	// SenderCallbacksByAccount is a Provider that sends some callbacks of its senders only to the
	// account's one address, which the Connection's endpoint hands to the sender (ADR 0309).
	SenderCallbacksByAccount bool
	// AccountCapabilities are the Provider's Capabilities an account's check answers for.
	AccountCapabilities []integrationv1.Capability
	// WarehouseFeedAlone is a Provider whose accounts are for a Warehouse feed only (WarehouseFeedAlone).
	WarehouseFeedAlone bool
	// DisplayName is the Provider's name as its manifest gives it, which a refusal names.
	DisplayName string
	// HookSetup is the adapter's capability to register a sender's hook URL at the Provider and
	// release it (ADR 0319): its own hook setup, or the callback setup of an SMS Provider.
	HookSetup bool
	// RequestHeaders are the headers of a callback the manifest declares its adapter reads.
	RequestHeaders []string
	// SendersPerAccount is how many senders one account takes: an account of a Provider that takes one
	// is the sender itself, so no other account of the Provider, in any Workspace, has its identity.
	SendersPerAccount SendersPerAccount
}

// Reads says the adapter takes settings saved in version: such an account is served as it is.
func (s Setup) Reads(version uint32) bool { return slices.Contains(s.VersionsRead, version) }

func (s Setup) compatibleSMS() bool {
	if s.Account == nil || s.SMS == nil || len(s.SMS.Identity) != 1 {
		return false
	}
	for name := range s.Account.Properties {
		field := s.Account.Properties[name]
		if field.Options != nil || (field.CallbackOnly && !field.Callback) {
			return false
		}
	}
	identity := s.SMS.Identity[0]
	from, ok := s.SMS.Properties[identity]
	return ok && !from.WriteOnly && slices.Contains(s.SMS.Required, identity) && s.compatibleSenderOptions(identity, from)
}

// The route config and its form hold non-secret settings. An address chosen from the Provider's options may stand
// only beside the fields those options depend on; one typed by hand may stand beside any static field.
func (s Setup) compatibleSenderOptions(identity string, from Field) bool {
	if from.Options == nil {
		for name := range s.SMS.Properties {
			field := s.SMS.Properties[name]
			if field.WriteOnly || field.Options != nil {
				return false
			}
		}
		return true
	}
	if len(s.SMS.Properties) != len(from.Options.DependsOn)+1 {
		return false
	}
	seen := make(map[string]bool, len(from.Options.DependsOn))
	for _, name := range from.Options.DependsOn {
		field, exists := s.SMS.Properties[name]
		if name == identity || seen[name] || !exists || field.WriteOnly || field.Options != nil || !slices.Contains(s.SMS.Required, name) {
			return false
		}
		seen[name] = true
	}
	return true
}

// JoinAccount is Schema.Join of a Connection's authorization.
func (s Setup) JoinAccount(in Fields) (map[string]string, error) {
	if s.Account == nil {
		return in.joined(), nil
	}
	values, refusal := s.Account.Join(in)
	if refusal != nil {
		return nil, refusal.Under(fieldname.Authorization)
	}
	return values, nil
}

// ValidateAccount checks a Connection's authorization; a refusal names its fields under
// `authorization`, where the request holds them (Schema.Place).
func (s Setup) ValidateAccount(values map[string]string) error {
	if s.AccountFree {
		if len(values) != 0 {
			return ErrSetupUnsupported
		}
		return nil
	}
	if !s.ConnectsAccount && values["signatureSecret"] != "" && !s.DeliveryCallbacks {
		return ErrSetupUnsupported
	}
	err := s.Account.Validate(values)
	if form, ok := errors.AsType[*validation.FieldsError](err); ok {
		return s.Account.Place(form).Under(fieldname.Authorization)
	}
	return err
}

var fieldIdentifier = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9]{0,63}$`)

// schemaResource names the schema's document. It is absolute: the compiler resolves a relative name
// against the working directory, which it asks the system for each time.
const schemaResource = "manifest:///schema.json"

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

// parseSenderSchema is parseUseSchema for the schema a sender of a Channel is made with: the address
// it is shown by (`x-identity`) is no secret.
func parseSenderSchema(raw string) (*Schema, error) {
	schema, err := parseUseSchema(raw)
	if err != nil || schema == nil {
		return schema, err
	}
	for _, name := range schema.Identity {
		if schema.IsSecret(name) {
			return nil, schemaProblem(ProblemDoesNotCompile, name, errors.New("x-identity must name a visible property"))
		}
	}
	return schema, nil
}

// schemaKey is a schema as parseSchemaOf takes it.
type schemaKey struct {
	raw      string
	noFields bool
}

// maxSchemas is how many compiled schemas are kept, several times what the built-in Providers have.
const maxSchemas = 1024

// schemas are the compiled schemas by their text: the catalog reads every manifest on each request
// and each refresh, and a manifest changes only with its adapter. A kept Schema is shared, so it is
// only read.
var schemas = otter.Must(&otter.Options[schemaKey, *Schema]{MaximumSize: maxSchemas})

// parseTopicSchema is parseUseSchema for the parameters of a topic, none of which is a secret: the
// contract carries them as plain values.
func parseTopicSchema(raw string) (*Schema, error) {
	schema, err := parseUseSchema(raw)
	if err != nil || schema == nil {
		return schema, err
	}
	for _, name := range slices.Sorted(maps.Keys(schema.Properties)) {
		if schema.IsSecret(name) {
			return nil, schemaProblem(ProblemDoesNotCompile, name, errors.New("a topic parameter must not be writeOnly"))
		}
	}
	return schema, nil
}

func parseSchemaOf(raw string, noFields bool) (*Schema, error) {
	if raw == "" {
		return nil, nil
	}
	key := schemaKey{raw: raw, noFields: noFields}
	if schema, ok := schemas.GetIfPresent(key); ok {
		return schema, nil
	}
	schema, err := compileSchema(raw, noFields)
	if err != nil {
		return nil, err
	}
	schemas.Set(key, schema)
	return schema, nil
}

func compileSchema(raw string, noFields bool) (*Schema, error) {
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
	// The frontend's validator asserts `format`, and the server answers the same (ADR 0307).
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
	if schema.SenderName != "" {
		if property, ok := schema.Properties[schema.SenderName]; !ok || property.WriteOnly {
			return nil, schemaProblem(ProblemDoesNotCompile, schema.SenderName, errors.New("x-sender-name must name a visible property"))
		}
	}
	for name, property := range schema.Properties {
		if property.Options == nil {
			continue
		}
		for _, dependency := range property.Options.DependsOn {
			field, ok := schema.Properties[dependency]
			if dependency == name || !ok || field.WriteOnly {
				return nil, schemaProblem(ProblemDoesNotCompile, name, errors.New("invalid option dependency"))
			}
		}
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

// SelectedOptions names the fields whose selected values require an exact lookup.
func (s *Schema) SelectedOptions(values map[string]string) []string {
	var selected []string
	for _, name := range slices.Sorted(maps.Keys(values)) {
		if values[name] != "" && s.Properties[name].Options != nil {
			selected = append(selected, name)
		}
	}
	return selected
}

// ValidateDependencies checks the supplied values for the selected source. Other sender fields
// can be blank while the Member is choosing an option, and never reach the Provider in this call.
func (s *Schema) ValidateDependencies(values map[string]string, selectedField string) (map[string]string, *validation.FieldsError) {
	source := s.Properties[selectedField].Options
	form := &validation.FieldsError{}
	dependencies := make(map[string]string, len(source.DependsOn))
	for _, name := range slices.Sorted(maps.Keys(values)) {
		if !slices.Contains(source.DependsOn, name) || name == selectedField || s.Properties[name].WriteOnly {
			message := i18n.ErrorsProviderSettingNotOffered
			if name == selectedField {
				message = i18n.ErrorsProviderSettingLookedUp
			}
			form.Add(name, i18n.ID{}, i18n.Msg(message, s.field(name)))
		}
	}
	for _, name := range source.DependsOn {
		value := strings.TrimSpace(values[name])
		if value == "" {
			form.Add(name, i18n.ID{}, i18n.Msg(i18n.ErrorsIntegrationFieldRequired, nil))
			continue
		}
		dependencies[name] = value
	}
	if invalid, ok := errors.AsType[*validation.FieldsError](s.Validate(dependencies)); ok {
		for _, failure := range invalid.Fields {
			if dependencies[failure.Name] != "" {
				form.Add(failure.Name, failure.Label, failure.Messages...)
			}
		}
	}
	if len(form.Fields) != 0 {
		return nil, form
	}
	return dependencies, nil
}

// Known are the values of the properties the schema names. Stored settings are judged by them: a
// release of the same settings version may have saved an optional field this one does not name, which
// is no fault and is kept (ADR 0349). What a Member submits is validated whole.
func (s *Schema) Known(values map[string]string) map[string]string {
	known := maps.Clone(values)
	maps.DeleteFunc(known, func(name, _ string) bool { _, declared := s.Properties[name]; return !declared })
	return known
}

// Unknown are the values Known leaves out.
func (s *Schema) Unknown(values map[string]string) map[string]string {
	unknown := maps.Clone(values)
	maps.DeleteFunc(unknown, func(name, _ string) bool { _, declared := s.Properties[name]; return declared })
	return unknown
}

// Validate checks a complete set of settings and names each refused field without its value.
func (s *Schema) Validate(values map[string]string) error {
	refused := map[string][]i18n.Text{}
	instance := make(map[string]any, len(values))
	for name, value := range values {
		if _, exists := s.Properties[name]; !exists {
			refused[name] = append(refused[name], i18n.Msg(i18n.ErrorsProviderSettingNotOffered, s.field(name)))
			continue
		}
		// A blank value is a value not given, as the frontend's form leaves it out.
		if strings.TrimSpace(value) != "" {
			instance[name] = value
		}
	}
	err := s.compiled.Validate(instance)
	if invalid, ok := errors.AsType[*jsonschema.ValidationError](err); ok {
		s.collectRefusals(invalid, refused)
	} else if err != nil {
		return invalidSetup()
	}
	if len(refused) == 0 {
		return nil
	}
	// A refusal of the whole is reported under the empty name, which Under places at its parent.
	form := &validation.FieldsError{}
	for _, name := range slices.Sorted(maps.Keys(refused)) {
		form.Add(name, i18n.ID{}, lo.UniqBy(refused[name], func(t i18n.Text) string { return t.In(i18n.English) })...)
	}
	return form
}

// Refuse refuses the setting name with the message id, worded with the setting's title: a refusal
// at that field, where a request gives it (Schema.Place), for a rule the schema cannot state.
func (s *Schema) Refuse(name string, id i18n.ID) *validation.FieldsError {
	form := &validation.FieldsError{}
	form.Add(s.At(name), i18n.ID{}, i18n.Msg(id, s.field(name)))
	return form
}

// field is the arguments a message about the property name is worded with.
func (s *Schema) field(name string) map[string]any { return map[string]any{"Field": s.TitleOf(name)} }

// TitleOf is the title of the property name, or its key where the manifest gives none.
func (s *Schema) TitleOf(name string) string { return cmp.Or(s.Properties[name].Title, name) }

// collectRefusals words each leaf of the validator's errors for the field it is at, from its kind
// alone: the validator's own text names the value, which an error never carries. A leaf at no field
// refuses the settings as a whole, whatever its kind.
func (s *Schema) collectRefusals(err *jsonschema.ValidationError, refused map[string][]i18n.Text) {
	if len(err.Causes) > 0 {
		for _, cause := range err.Causes {
			s.collectRefusals(cause, refused)
		}
		return
	}
	if missing, ok := err.ErrorKind.(*kind.Required); ok {
		for _, name := range missing.Missing {
			refused[name] = append(refused[name], i18n.Msg(i18n.ErrorsIntegrationFieldRequired, nil))
		}
		return
	}
	if len(err.InstanceLocation) == 0 {
		refused[""] = append(refused[""], i18n.Msg(i18n.ErrorsProviderSettingsDoNotFit, nil))
		return
	}
	name := err.InstanceLocation[0]
	args := s.field(name)
	var message i18n.Text
	switch k := err.ErrorKind.(type) {
	case *kind.MinLength:
		args["Min"] = k.Want
		message = i18n.Msg(i18n.ErrorsTooShort, args)
	case *kind.MaxLength:
		args["Max"] = k.Want
		message = i18n.Msg(i18n.ErrorsTooLong, args)
	case *kind.Pattern:
		message = i18n.Msg(i18n.ErrorsPatternMismatch, args)
	case *kind.Format:
		args["Format"] = k.Want
		message = i18n.Msg(i18n.ErrorsProviderSettingFormat, args)
	case *kind.Const, *kind.Enum:
		message = i18n.Msg(i18n.ErrorsProviderSettingNotOffered, args)
	default:
		message = i18n.Msg(i18n.ErrorsProviderSettingInvalid, args)
	}
	refused[name] = append(refused[name], message)
}

func invalidSetup() error {
	return validation.Refuse("invalid provider settings", i18n.ErrorsProviderSettingsInvalid)
}

// ValidateOperationParameters validates the settings of a declared Data source operation.
func ValidateOperationParameters(raw string, values map[string]string) error {
	schema, err := parseUseSchema(raw)
	if err != nil {
		return ErrSetupUnsupported
	}
	if schema == nil {
		if len(values) != 0 {
			return ErrSetupUnsupported
		}
		return nil
	}
	for _, field := range schema.Properties {
		if field.WriteOnly || field.CallbackOnly {
			return ErrSetupUnsupported
		}
	}
	if err := schema.Validate(values); err != nil {
		if form, ok := errors.AsType[*validation.FieldsError](err); ok {
			return form.Under(fieldname.Parameters)
		}
		return err
	}
	return nil
}
