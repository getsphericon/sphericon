package condition

import (
	"slices"

	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
)

// FilterCoversNonemptyTextProperties reports whether the filter's outcome is known to be true given
// only that the listed keys are present as nonempty strings. Tests of other facts are unresolved.
func FilterCoversNonemptyTextProperties(filter conditiontree.EventFilter, required ...string) bool {
	group, err := decodeFilter(filter.Group)
	return err == nil && filterTruth(group, required) == conditiontree.TruthTrue
}

// filterTruth applies the group operators to the truths established by the known Event properties.
// Unknown here means the result can depend on the Event's properties.
func filterTruth(group filterGroup, required []string) conditiontree.Truth {
	result := conditiontree.TruthTrue
	if len(group.entries) > 0 {
		result = conditiontree.TruthFalse
		decisive := conditiontree.TruthTrue
		if group.combinator == conditiontree.And {
			result, decisive = decisive, result
		}
		for _, entry := range group.entries {
			truth := truthOfFilterNode(entry, required)
			if truth == decisive {
				result = decisive
				break
			}
			if truth == conditiontree.TruthUnknown {
				result = truth
			}
		}
	}
	if group.not {
		if result == conditiontree.TruthTrue {
			return conditiontree.TruthFalse
		}
		if result == conditiontree.TruthFalse {
			return conditiontree.TruthTrue
		}
	}
	return result
}

func truthOfFilterNode(node filterNode, required []string) conditiontree.Truth {
	switch n := node.(type) {
	case filterGroup:
		return filterTruth(n, required)
	case filterLeaf:
		if !slices.Contains(required, n.key) {
			return conditiontree.TruthUnknown
		}
		switch t := n.test.(type) {
		case presenceTest:
			if t.set {
				return conditiontree.TruthTrue
			}
			return conditiontree.TruthFalse
		case textTest:
			if t.value == "" {
				return t.meaning.emptyOnNonempty
			}
		case numberTest:
			return conditiontree.TruthFalse
		}
	case sentByLeaf:
	}
	return conditiontree.TruthUnknown
}
