package scopegen

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
)

// SystemEventProperties is every property of each System event, from the site contract's history variants:
// the core contract names only those matching and Erasure read. A Warehouse feed makes its views from it
// (ADR 0417).
var SystemEventProperties = Table{
	Spec: siteSpec, Out: "internal/vocabulary/systemevent/properties_gen.go", Package: systemEventPackage,
	Var: "properties", Type: "map[string][]Property", Rows: systemEventPropertyRows,
}

func systemEventPropertyRows(doc Document) ([]string, error) {
	schemas, err := readEventSchemas(doc.Raw)
	if err != nil {
		return nil, err
	}
	variants := schemas["SystemHistoryEvent"].Discriminator.Mapping
	var rows []string
	for _, action := range schemas["SystemEventAction"].Enum {
		variant := schemas.resolve(variants[action])
		if len(variant.Properties) == 0 {
			return nil, fmt.Errorf("%s: no history variant", action)
		}
		keys := schemas.fields(&variant)
		fields := make([]string, 0, len(keys))
		for _, key := range slices.Sorted(maps.Keys(keys)) {
			kind, err := schemas.propertyType(keys[key])
			if err != nil {
				return nil, fmt.Errorf("%s: property %q: %w", action, key, err)
			}
			address, err := schemas.contactAddress(key, keys[key])
			if err != nil {
				return nil, fmt.Errorf("%s: %w", action, err)
			}
			if address {
				kind += ", ContactAddress: true"
			}
			fields = append(fields, fmt.Sprintf("{Key: %q, Type: %s}", key, kind))
		}
		rows = append(rows, fmt.Sprintf("%s: {%s}", valueName(action), strings.Join(fields, ", ")))
	}
	return rows, nil
}

// propertyType is the constant of systemevent.PropertyType for a property. A type it has none for fails the
// generation, so that no property is read as something it is not.
func (s eventSchemas) propertyType(field eventSchema) (string, error) {
	switch kind := s.filterKind(field); {
	case kind == "integer":
		return "PropertyInteger", nil
	case kind == "number":
		return "PropertyNumber", nil
	case kind == "boolean":
		return "PropertyBoolean", nil
	case kind == "array" && field.Items != nil && s.filterKind(*field.Items) == "object":
		return "PropertyObjects", nil
	// A string, alone or beside other scalars: text shows a number and a boolean as they are written.
	case slices.Contains(strings.Split(kind, "|"), "string"):
		return "PropertyText", nil
	default:
		return "", fmt.Errorf("unsupported type %q", kind)
	}
}

// addressName is what the name of a property holding an address or a phone says.
var addressName = regexp.MustCompile(`(?i)address|destination|e-?mail|phone|recipient`)

// contactAddress is the property's @contactAddress mark. A text property that is named like an address
// and lacks the mark fails the generation, so that a new one is not sent by being forgotten. So does an
// address inside a list of objects, which no reader of the mark would see.
func (s eventSchemas) contactAddress(key string, field eventSchema) (bool, error) {
	if field.Items != nil {
		item := *field.Items
		if item.Ref != "" {
			item = s.resolve(item.Ref)
		}
		for nested := range item.Properties {
			found, err := s.contactAddress(nested, item.Properties[nested])
			if found || err != nil {
				return false, fmt.Errorf("property %q: an address inside a list is not supported: %q", key, nested)
			}
		}
	}
	if !field.Address && addressName.MatchString(key) && slices.Contains(strings.Split(s.filterKind(field), "|"), "string") {
		return false, fmt.Errorf("property %q is named like an address or a phone: mark it @contactAddress", key)
	}
	return field.Address, nil
}
