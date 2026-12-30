// Package fieldtags says which merge tag names each Custom field of a Contact, by the field's key.
package fieldtags

import (
	"slices"
	"strings"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/libs/liquid"
)

// Of is the Custom fields by key as the merge tags Liquid reads. It reads `{{ stripe.custom.name }}`
// as a property of a property, so a key with dots, as every imported one has, becomes nested maps and
// the tag written with the field's key renders its value. The rules of a key:
//
//   - When one key is the beginning of another (`plan` and `plan.name`), the shorter one keeps its
//     value, an object included, and the longer one has no tag: `{{ plan.name }}` renders what the
//     value of `plan` has under that name, nothing for a text. The order of the map never decides.
//   - The beginning of a key that is no key itself (`stripe`) is a map to a template, as `event` is.
//   - An empty part (`a..b`, `a.`) is a part like any other, and so is one Liquid cannot read after
//     a dot (a leading digit, a space). A tag names both in brackets: `{{ a[""].b }}`,
//     `{{ stripe.custom["2fa"] }}`. A variable of an email takes no brackets (ADR 0391), so it names
//     neither. A first part Liquid cannot read as a name is out of a tag's reach, as such a key
//     without dots is.
//   - A key longer than a tag may be has no tag: nothing could name it, and a render would still
//     pay for a map per part and walk them as deep as the key goes (ADR 0174).
//
// The maps are its own: fields and the values in it are read and never written.
func Of(fields map[string]any) map[string]any {
	type field struct {
		parts []string
		value any
	}
	sorted := make([]field, 0, len(fields))
	for key, value := range fields {
		if len(key) <= liquid.MaxTagBytes {
			sorted = append(sorted, field{strings.Split(key, "."), value})
		}
	}
	// In the order of their parts, the keys another one begins come right after it.
	slices.SortFunc(sorted, func(a, b field) int { return slices.Compare(a.parts, b.parts) })
	tags := make(map[string]any, len(sorted))
	var bound []string
	for _, f := range sorted {
		if bound != nil && lo.HasPrefix(f.parts, bound) {
			continue
		}
		bound = f.parts
		group, last := tags, len(f.parts)-1
		for _, part := range f.parts[:last] {
			// A map found here was made here: a field with a value of this name would begin the key.
			next, ok := group[part].(map[string]any)
			if !ok {
				next = map[string]any{}
				group[part] = next
			}
			group = next
		}
		group[f.parts[last]] = f.value
	}
	return tags
}
