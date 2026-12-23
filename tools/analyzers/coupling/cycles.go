package coupling

import (
	"cmp"
	"maps"
	"slices"
)

// Cycle is a dependency both ways that the imports show one way only: Owner imports Reader, and
// Reader reads tables that Owner owns.
type Cycle struct {
	Owner, Reader Module
	// Direct is whether Owner imports Reader itself, not through other modules.
	Direct bool
	// Entities are the entities read, and Places the lines that read them.
	Entities, Places []string
}

// HiddenCycles finds the cycles of the code, by owner and reader. owners names the package that owns
// each entity's table.
func HiddenCycles(c Code, owners map[string]string) []Cycle {
	reached := map[Module]map[Module]bool{}
	var cycles []Cycle
	for reader, reads := range c.reads {
		byOwner := map[Module][]read{}
		for _, r := range reads {
			if owner := ModuleOf(owners[r.entity]); owner != "" && owner != reader {
				byOwner[owner] = append(byOwner[owner], r)
			}
		}
		for owner, foreign := range byOwner {
			if reached[owner] == nil {
				reached[owner] = reach(c.imports, owner)
			}
			if !reached[owner][reader] {
				continue
			}
			names, places := map[string]bool{}, map[place]bool{}
			for _, r := range foreign {
				names[r.entity], places[r.place] = true, true
			}
			lines := make([]string, 0, len(places))
			for _, at := range slices.SortedFunc(maps.Keys(places), place.compare) {
				lines = append(lines, at.String())
			}
			cycles = append(cycles, Cycle{
				Owner: owner, Reader: reader, Direct: c.imports[owner][reader],
				Entities: slices.Sorted(maps.Keys(names)), Places: lines,
			})
		}
	}
	slices.SortFunc(cycles, func(a, b Cycle) int {
		return cmp.Or(cmp.Compare(a.Owner, b.Owner), cmp.Compare(a.Reader, b.Reader))
	})
	return cycles
}

// reach is every module from imports, directly or through others.
func reach(imports map[Module]map[Module]bool, from Module) map[Module]bool {
	seen := map[Module]bool{}
	next := []Module{from}
	for len(next) > 0 {
		m := next[len(next)-1]
		next = next[:len(next)-1]
		for to := range imports[m] {
			if !seen[to] {
				seen[to] = true
				next = append(next, to)
			}
		}
	}
	return seen
}
