package testhelper

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/vocabulary/eventmatcher"
)

// RuleMatchers creates the Event selections used by a Rule scenario.
func RuleMatchers(actions ...string) []eventmatcher.Matcher {
	out := make([]eventmatcher.Matcher, len(actions))
	for i, action := range actions {
		m := eventmatcher.Matcher{Action: action}
		m.Kind = m.Selection().Kind
		out[i] = m
	}
	return out
}

// RuleTriggerInputs creates a surface's request DTOs from the named actions of a scenario.
func RuleTriggerInputs[T any, P interface {
	*T
	json.Unmarshaler
}](tb testing.TB, actions ...string) []T {
	tb.Helper()
	out := make([]T, len(actions))
	for i, matcher := range RuleMatchers(actions...) {
		buf, err := json.Marshal(map[string]any{"selection": matcher.Selection()})
		require.NoError(tb, err)
		require.NoError(tb, P(&out[i]).UnmarshalJSON(buf))
	}
	return out
}

// RuleTriggerActions reads the names a surface returned in its Trigger events.
func RuleTriggerActions[T any](tb testing.TB, triggers []T) []string {
	tb.Helper()
	b, err := json.Marshal(triggers)
	require.NoError(tb, err)
	var result []struct {
		Selection eventmatcher.Selection `json:"selection"`
	}
	require.NoError(tb, json.Unmarshal(b, &result))
	actions := make([]string, len(result))
	for i, t := range result {
		actions[i] = t.Selection.Action
	}
	return actions
}
