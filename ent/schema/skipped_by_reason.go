package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/field"

	"github.com/getsphericon/sphericon/internal/kernel/skipreason"
)

// skippedByReason is a count column skipped_<reason> per Skipped reason (ADR 0178), in the order of
// skipreason's closed list, so a new reason gets its column; immutable for a figure frozen once.
func skippedByReason(immutable bool) []ent.Field {
	fields := make([]ent.Field, 0, len(skipreason.All()))
	for _, r := range skipreason.All() {
		f := field.Int("skipped_" + string(r)).NonNegative().Default(0)
		if immutable {
			f.Immutable()
		}
		fields = append(fields, f)
	}
	return fields
}
