package automationstep

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// tagged writes v as one object: v's own fields with each of tags beside them, keyed by name. The
// stored sum types (a Step's payload, a Wait until's moment, what a Wait for event awaits) are
// written so, their tag beside the fields of the kind it names.
func tagged(v any, tags map[string]any) ([]byte, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(b, &fields); err != nil {
		return nil, err
	}
	if fields == nil {
		fields = map[string]json.RawMessage{}
	}
	for key, tag := range tags {
		if fields[key], err = json.Marshal(tag); err != nil {
			return nil, err
		}
	}
	return json.Marshal(fields)
}

// untagged reads an object written by tagged: the tag under key picks its decoder, which reads
// the rest of the fields. A tag nobody knows is an error, named as what of key.
func untagged[K ~string, V any](fields map[string]json.RawMessage, what, key string, decoders map[K]func([]byte) (V, error)) (V, error) {
	var zero V
	var tag K
	if err := json.Unmarshal(fields[key], &tag); err != nil {
		return zero, fmt.Errorf("%s %s: %w", what, key, err)
	}
	decode, ok := decoders[tag]
	if !ok {
		return zero, fmt.Errorf("%s %s %q is unknown", what, key, tag)
	}
	delete(fields, key)
	rest, err := json.Marshal(fields)
	if err != nil {
		return zero, err
	}
	v, err := decode(rest)
	if err != nil {
		return zero, fmt.Errorf("%s %s: %w", what, tag, err)
	}
	return v, nil
}

// decodeClosed decodes b into v, refusing a field v does not hold.
func decodeClosed(b []byte, v any) error {
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	return d.Decode(v)
}
