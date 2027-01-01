package eventlogpage

import (
	"cmp"
	"context"
	"slices"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/scoped"
)

const (
	// propertiesSample is how many of an action's last Events PropertiesOf reads.
	propertiesSample = 50
	// maxExamples is how many of a property's values are its examples.
	maxExamples = 5
	// minExampleEvents is how many of the read Events share a value that is an example: a value of
	// one Event tells an id or a person apart, and says nothing of the values the property takes.
	minExampleEvents = 2
	// maxExampleRunes is the longest text that is an example.
	maxExampleRunes = 100
)

// PropertyType is what a property's value is, in the words of the tests a Condition has for it.
//
// It is a closed enum (rule 19 of REVIEW.md): the kinds of a JSON value.
type PropertyType string

const (
	PropertyText    PropertyType = "text"
	PropertyNumber  PropertyType = "number"
	PropertyBoolean PropertyType = "boolean"
	PropertyList    PropertyType = "list"
	PropertyObject  PropertyType = "object"
	PropertyNull    PropertyType = "null"
)

// Property is a top-level property of an action's last Events: the types its values had and its
// Examples, each the most frequent first, and how many of the Events have it. An example is a
// string, a float64 or a bool.
type Property struct {
	Key      string
	Types    []PropertyType
	Events   int
	Examples []any
}

// Properties are the properties of an action's last Events, the most frequent first, and how many
// Events they are drawn from.
type Properties struct {
	SampledEvents int
	Items         []Property
}

// PropertiesOf reads the top-level properties of the Workspace's last Events of the action (the
// propertiesSample latest by occurred_at, which the action's index serves). Properties have no
// catalogue (ADR 0153), so this is a hint drawn from what was recorded, never a check.
func PropertiesOf(ctx context.Context, s *scoped.Scoped, action string) (Properties, error) {
	recent, err := s.Event().Query().
		Where(event.Action(action)).
		Order(ent.Desc(event.FieldOccurredAt), ent.Desc(event.FieldID)).
		Limit(propertiesSample).
		Select(event.FieldProperties).
		All(ctx)
	if err != nil {
		return Properties{}, err
	}
	values := map[string][]any{}
	for _, e := range recent {
		for key, value := range e.Properties {
			values[key] = append(values[key], value)
		}
	}
	items := lo.MapToSlice(values, propertyOf)
	slices.SortFunc(items, func(a, b Property) int {
		return cmp.Or(cmp.Compare(b.Events, a.Events), cmp.Compare(a.Key, b.Key))
	})
	return Properties{SampledEvents: len(recent), Items: items}, nil
}

// propertyOf is the property of the key, whose values are in the order of their Events.
func propertyOf(key string, values []any) Property {
	shared := lo.Filter(byFrequency(lo.Filter(values, isExample)), func(v counted[any], _ int) bool { return v.count >= minExampleEvents })
	return Property{
		Key:      key,
		Types:    valuesOf(byFrequency(lo.Map(values, func(v any, _ int) PropertyType { return typeOf(v) }))),
		Events:   len(values),
		Examples: valuesOf(lo.Slice(shared, 0, maxExamples)),
	}
}

// typeOf is the type of a value of a decoded JSON object.
func typeOf(value any) PropertyType {
	switch value.(type) {
	case string:
		return PropertyText
	case bool:
		return PropertyBoolean
	case []any:
		return PropertyList
	case map[string]any:
		return PropertyObject
	case nil:
		return PropertyNull
	default:
		return PropertyNumber
	}
}

// isExample says whether a value is short enough to be shown as an example, and comparable.
func isExample(value any, _ int) bool {
	switch v := value.(type) {
	case string:
		return len([]rune(v)) <= maxExampleRunes
	case float64, bool:
		return true
	}
	return false
}

// counted is a value with how many times it occurs.
type counted[T comparable] struct {
	value T
	count int
}

// byFrequency is the distinct values, the most frequent first and, of two as frequent, the one that
// occurs first.
func byFrequency[T comparable](values []T) []counted[T] {
	counts := lo.CountValues(values)
	distinct := lo.Map(lo.Uniq(values), func(v T, _ int) counted[T] { return counted[T]{value: v, count: counts[v]} })
	slices.SortStableFunc(distinct, func(a, b counted[T]) int { return cmp.Compare(b.count, a.count) })
	return distinct
}

func valuesOf[T comparable](all []counted[T]) []T {
	return lo.Map(all, func(c counted[T], _ int) T { return c.value })
}
