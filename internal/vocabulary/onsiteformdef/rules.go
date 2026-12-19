package onsiteformdef

import (
	"encoding/json"
	"fmt"

	"github.com/getsphericon/sphericon/internal/vocabulary/closedset"
)

// Each enum below is read from the stored document through its own list (the contract's order, in rules_gen.go): a value outside it is
// refused when the document is read, so no mapping to the contract meets one. A rule left out of
// the document reads empty, which every enum accepts as "not narrowed".

// decodeMember reads a stored JSON string into dst as a member of members, or empty.
func decodeMember[T ~string](members []T, data []byte, dst *T) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	if s == "" {
		*dst = ""
		return nil
	}
	member, ok := closedset.Parse(s, members)
	if !ok {
		return fmt.Errorf("onsiteformdef: %q is no %T", s, *dst)
	}
	*dst = member
	return nil
}

// UnmarshalJSON reads a stored Device, refusing one outside the set.
func (v *Device) UnmarshalJSON(data []byte) error { return decodeMember(Devices, data, v) }

// UnmarshalJSON reads a stored Visit, refusing one outside the set.
func (v *Visit) UnmarshalJSON(data []byte) error { return decodeMember(Visits, data, v) }

// UnmarshalJSON reads a stored Priority, refusing one outside the set.
func (v *Priority) UnmarshalJSON(data []byte) error { return decodeMember(Priorities, data, v) }

// UnmarshalJSON reads a stored CloseFrequency, refusing one outside the set.
func (v *CloseFrequency) UnmarshalJSON(data []byte) error {
	return decodeMember(CloseFrequencies, data, v)
}

// UnmarshalJSON reads a stored URLMatch, refusing one outside the set.
func (v *URLMatch) UnmarshalJSON(data []byte) error { return decodeMember(URLMatches, data, v) }
