package server_test

import (
	externalapi "github.com/getsphericon/sphericon/gen/external"
)

// applyTagAction is an apply_tag Action of a Rule as an /api request writes it.
func applyTagAction(tag string) externalapi.RuleActionInput {
	return externalapi.RuleActionInput{OneOf: externalapi.NewApplyTagActionInputRuleActionInputSum(
		externalapi.ApplyTagActionInput{Type: externalapi.ApplyTagActionInputTypeApplyTag, Tag: tag})}
}
