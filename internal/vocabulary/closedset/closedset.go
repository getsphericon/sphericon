// Package closedset lists the members of a closed enum (rule 19 of docs/standards/review-rules.md)
// from the one table the enum keeps of them: an Order, a map literal keyed by the enum that the
// closedenum analyzer checks names every member. A member added to the enum without its place there
// fails the lint, so the lists read from it (an ent enum column's values, a report's counts) never
// miss one.
package closedset

import (
	"cmp"
	"maps"
	"slices"
)

// Order is every member of a closed enum with its place in the order the enum lists them: the
// order of an ent enum column's values, of a report's counts. The
// places are distinct; members that shared one would follow each other by value.
type Order[T ~string] map[T]int

// Members is every member, in order.
func (o Order[T]) Members() []T {
	return slices.SortedFunc(maps.Keys(o), func(a, b T) int { return cmp.Or(cmp.Compare(o[a], o[b]), cmp.Compare(a, b)) })
}

// Values is every member as a string, in order, as an ent enum column typed with the enum takes
// them.
func (o Order[T]) Values() []string {
	members := o.Members()
	values := make([]string, len(members))
	for i, m := range members {
		values[i] = string(m)
	}
	return values
}

// Has reports whether m is a member: one a stored or signed value may name.
func (o Order[T]) Has(m T) bool {
	_, ok := o[m]
	return ok
}

// Count is how many of something one member counts: the sends Skipped for a reason, the ones
// waiting for a cause.
type Count[T ~string] struct {
	Member T
	Count  int
}

// Counts lists the count by holds of every member, in the order of members: a member by lacks
// reads zero, so a report names every member whatever its rows hold.
func Counts[T ~string](members []T, by map[T]int) []Count[T] {
	counts := make([]Count[T], len(members))
	for i, m := range members {
		counts[i] = Count[T]{Member: m, Count: by[m]}
	}
	return counts
}

// Parse reads s as one of members, the one place a string becomes a member of a closed enum: ok is
// false for a value outside the set, which a conversion `T(s)` would pass as a member.
func Parse[T ~string](s string, members []T) (T, bool) {
	if i := slices.Index(members, T(s)); i >= 0 {
		return members[i], true
	}
	var none T
	return none, false
}

// Parse reads s as a member of the Order's enum, as Parse does: ok is false for a value outside it.
func (o Order[T]) Parse(s string) (T, bool) {
	if member := T(s); o.Has(member) {
		return member, true
	}
	var none T
	return none, false
}

// Listed is m when it is a member of the Order's enum and nil otherwise: how a read gives a stored
// value, since no row is carried over when a value changes (ADR 0200).
func (o Order[T]) Listed(m *T) *T {
	if m == nil || !o.Has(*m) {
		return nil
	}
	return m
}

// ParseValid reads s as a member of an ent enum, which lists its members through its Validator:
// ok is false for a value the Validator refuses.
func ParseValid[T ~string](s string, validate func(T) error) (T, bool) {
	member := T(s)
	return member, validate(member) == nil
}
