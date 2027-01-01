package testhelper

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
)

// ConditionInput builds a Condition of a surface's request type C (siteapi.SegmentConditionInput,
// externalapi.RuleConditionInput, …) from its JSON, so a test reads as the tree it sends instead of
// the nested generated union. A kind the place does not admit, or a key a leaf does not declare,
// fails the test here; a value outside an enum decodes, and is the server's to refuse.
func ConditionInput[C any, PC interface {
	*C
	json.Unmarshaler
}](tb testing.TB, def string) C {
	tb.Helper()
	return decodeInput[C, PC](tb, def, "the Condition is a tree of its place")
}

// SegmentCondition is a Segment's Condition a test writes as JSON, the value the modules take and
// the columns hold (ADR 0169). It is read through the contract's closed type first, so a kind a
// Segment does not admit, or a key a leaf does not declare, fails the test.
func SegmentCondition(tb testing.TB, def string) conditiontree.Segment {
	tb.Helper()
	ConditionInput[siteapi.SegmentConditionInput](tb, def)
	var g conditiontree.Segment
	require.NoError(tb, json.Unmarshal([]byte(def), &g))
	return g
}

// RuleCondition is SegmentCondition for a Rule's Condition.
func RuleCondition(tb testing.TB, def string) conditiontree.Rule {
	tb.Helper()
	ConditionInput[siteapi.RuleConditionInput](tb, def)
	var g conditiontree.Rule
	require.NoError(tb, json.Unmarshal([]byte(def), &g))
	return g
}

// GroupOf is a Condition's group of entries as JSON, for a Condition whose leaves carry a test's values: each
// entry is the JSON of a leaf (JSONOf of its contract type) or of another group.
func GroupOf(tb testing.TB, combinator conditiontree.Combinator, entries ...string) string {
	tb.Helper()
	group := conditiontree.Group{Kind: conditiontree.KindGroup, Combinator: combinator, Entries: make([]json.RawMessage, len(entries))}
	for i, entry := range entries {
		group.Entries[i] = json.RawMessage(entry)
	}
	return Document(tb, group)
}

// Document is v as JSON, so a test compares a stored document with assert.JSONEq: jsonb keeps
// neither key order nor spacing (ADR 0169).
func Document(tb testing.TB, v any) string {
	tb.Helper()
	b, err := json.Marshal(v)
	require.NoError(tb, err)
	return string(b)
}

// NestedCondition is a Condition as JSON holding leaf at entries[1].entries[1], behind a valid leaf at
// each depth: where a refusal of the leaf names its place.
func NestedCondition(tb testing.TB, leaf string) map[string]any {
	tb.Helper()
	const valid = `{"kind":"tag","name":"vip","operator":"has"}`
	var condition map[string]any
	require.NoError(tb, json.Unmarshal([]byte(GroupOf(tb, conditiontree.And, valid, GroupOf(tb, conditiontree.Or, valid, leaf))), &condition))
	return condition
}
