package scopegen

import (
	"fmt"
	"maps"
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
