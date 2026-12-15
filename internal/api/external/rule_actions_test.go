package external_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
)

// applyTagAction is an apply_tag Action of a Rule as a request writes it.
func applyTagAction(tag string) externalapi.RuleActionInput {
	return externalapi.RuleActionInput{OneOf: externalapi.NewApplyTagActionInputRuleActionInputSum(
		externalapi.ApplyTagActionInput{Type: externalapi.ApplyTagActionInputTypeApplyTag, Tag: tag})}
}

// applyTagOf is the Tag of a Rule's apply_tag Action as the API reads it.
func applyTagOf(t *testing.T, a externalapi.RuleAction) string {
	t.Helper()
	tag, ok := a.OneOf.GetApplyTagAction()
	require.True(t, ok, "an apply_tag Action, by its type")
	return tag.Tag
}
