// Package exactjson holds the type of a JSON column whose numbers are read with the digits they are
// stored with.
package exactjson

import (
	"bytes"
	"encoding/json"
)

// Object is a JSON object whose numbers, at any depth, are read as the json.Number they are written as.
// ent reads a column of a plain map[string]any with every number a float64, which rounds an id above
// 2^53 and an amount of many digits.
type Object map[string]any

// UnmarshalJSON decodes the object, each number as a json.Number.
func (o *Object) UnmarshalJSON(data []byte) error {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	return decoder.Decode((*map[string]any)(o))
}
