package systemevent

// PropertyType is what the contract says a property of a System event holds.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md).
type PropertyType string

const (
	// PropertyText is a string, and a value that is a string, a number or a boolean.
	PropertyText    PropertyType = "text"
	PropertyInteger PropertyType = "integer"
	PropertyNumber  PropertyType = "number"
	PropertyBoolean PropertyType = "boolean"
	// PropertyObjects is a list of objects.
	PropertyObjects PropertyType = "objects"
)

// Property is one property the contract declares for a System action's Events, by its key in them.
type Property struct {
	Key  string
	Type PropertyType
}

// PropertiesOf are the properties the contract declares for the action's Events, by key.
func PropertiesOf(action string) []Property { return properties[action] }
