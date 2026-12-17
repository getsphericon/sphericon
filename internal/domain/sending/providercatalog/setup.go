package providercatalog

import (
	"encoding/json"
	"io"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// Schema is the supported subset of JSON Schema used by account and use setup.
// Field names are simple identifiers so they can safely identify form controls.
type Schema struct {
	CallbackHeaders      []string             `json:"x-callback-headers"`
	Identity             []string             `json:"x-identity"`
	Type                 string               `json:"type"`
	Title                string               `json:"title"`
	Description          string               `json:"description"`
	AdditionalProperties bool                 `json:"additionalProperties"`
	Properties           map[string]Field     `json:"properties"`
	Required             []string             `json:"required"`
	Translations         map[string]FieldText `json:"x-i18n"`
}

type Field struct {
	Callback     bool     `json:"x-callback"`
	CallbackOnly bool     `json:"x-callback-only"`
	Type         string   `json:"type"`
	Title        string   `json:"title"`
	Description  string   `json:"description"`
	WriteOnly    bool     `json:"writeOnly"`
	MinLength    int      `json:"minLength"`
	MaxLength    int      `json:"maxLength"`
	Pattern      string   `json:"pattern"`
	Default      string   `json:"default"`
	Enum         []string `json:"enum"`
	// Examples are known values of a field that takes any other too.
	Examples []string `json:"examples"`
	// Labels names the values of Enum and Examples for a person.
	Labels       map[string]string    `json:"x-labels"`
	Translations map[string]FieldText `json:"x-i18n"`
	Options      *OptionSource        `json:"x-options"`
	pattern      *regexp.Regexp
}

type OptionSource struct {
	Exclusive bool     `json:"exclusive"`
	Source    string   `json:"source"`
	DependsOn []string `json:"dependsOn"`
}

type FieldText struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

type Setup struct {
	ProviderID        string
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

// compatibleVonage checks the fields the installed app can send to the executor.
func (s Setup) compatibleVonage() bool {
	if s.Account == nil || s.SMS == nil {
		return false
	}
	from, exists := s.SMS.Properties["from"]
	if !s.compatibleSenderOptions(from) {
		return false
	}
	for name := range s.Account.Properties {
		if s.Account.Properties[name].Options != nil {
			return false
		}
	}
	return exists && !from.WriteOnly && slices.Contains(s.SMS.Required, "from") &&
		s.Account.Properties["apiKey"].WriteOnly && slices.Contains(s.Account.Required, "apiKey") &&
		s.Account.Properties["apiSecret"].WriteOnly && slices.Contains(s.Account.Required, "apiSecret") &&
		(s.Account.Properties["signatureSecret"].Type == "" || s.Account.Properties["signatureSecret"].WriteOnly)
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

func (s Setup) ValidateAccount(values map[string]string) error {
	if values["signatureSecret"] != "" && !s.DeliveryCallbacks {
		return errSetupUnsupported
	}
	return s.Account.Validate(values)
}

var fieldIdentifier = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9]{0,63}$`)

func parseSchema(raw string) *Schema {
	if len(raw) > 32<<10 {
		return nil
	}
	reader := json.NewDecoder(strings.NewReader(raw))
	reader.DisallowUnknownFields()
	var schema Schema
	if reader.Decode(&schema) != nil || reader.Decode(new(any)) != io.EOF ||
		schema.Type != "object" || schema.AdditionalProperties || len(schema.Properties) == 0 {
		return nil
	}
	for _, name := range schema.Required {
		if _, exists := schema.Properties[name]; !exists {
			return nil
		}
	}
	for name := range schema.Properties {
		field := schema.Properties[name]
		if !fieldIdentifier.MatchString(name) || name == "constructor" || name == "prototype" ||
			field.Type != "string" ||
			field.MinLength < 0 || field.MaxLength < 0 || (field.MaxLength != 0 && field.MinLength > field.MaxLength) ||
			(field.WriteOnly && len(field.Enum) != 0) {
			return nil
		}
		if field.Options != nil && (!fieldIdentifier.MatchString(field.Options.Source) || field.WriteOnly || len(field.Enum) != 0) {
			return nil
		}
		pattern, err := regexp.Compile(field.Pattern)
		if err != nil {
			return nil
		}
		field.pattern = pattern
		schema.Properties[name] = field
	}
	return &schema
}

// Validate checks a complete set of settings without exposing values in errors.
func (s *Schema) Validate(values map[string]string) error {
	return s.validate(values, "")
}

// ValidateDependencies checks just the settings required for a lookup.
func (s *Schema) ValidateDependencies(values map[string]string, selectedField string) error {
	if _, exists := values[selectedField]; exists {
		return invalidSetup()
	}
	return s.validate(values, selectedField)
}

func (s *Schema) validate(values map[string]string, ignoredRequired string) error {
	for name, value := range values {
		field, exists := s.Properties[name]
		length := utf8.RuneCountInString(value)
		if !exists || length < field.MinLength || (field.MaxLength != 0 && length > field.MaxLength) ||
			!field.pattern.MatchString(value) || (len(field.Enum) != 0 && !slices.Contains(field.Enum, value)) {
			return invalidSetup()
		}
	}
	for _, name := range s.Required {
		if name != ignoredRequired && strings.TrimSpace(values[name]) == "" {
			return invalidSetup()
		}
	}
	return nil
}

func invalidSetup() error {
	return validation.Unprocessable("invalid provider settings", i18n.ErrorsProviderSettingsInvalid)
}
