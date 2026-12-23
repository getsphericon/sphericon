package resources

import (
	"github.com/getsphericon/sphericon/ent"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
	"github.com/getsphericon/sphericon/internal/vocabulary/eventmatcher"
)

func ruleTriggersIn(in []siteapi.RuleTriggerEventInput) ([]eventmatcher.Matcher, error) {
	out := make([]eventmatcher.Matcher, len(in))
	for i := range in {
		m, err := eventMatcherIn(&in[i].Selection, in[i].Filter)
		if err != nil {
			return nil, err
		}
		out[i] = m
	}
	return out, nil
}

func ruleTriggersSetIn(in []siteapi.RuleTriggerEventInput) (*[]eventmatcher.Matcher, error) {
	out, err := ruleTriggersIn(in)
	return &out, err
}

func ruleTriggerEvents(v *ent.RuleVersion) ([]siteapi.RuleTriggerEvent, error) {
	matchers := rules.TriggerMatchers(v)
	out := make([]siteapi.RuleTriggerEvent, len(matchers))
	for i := range matchers {
		t := matchers[i]
		selection, err := convert.Document[siteapi.RuleEventSelection](t.Selection())
		if err != nil {
			return nil, err
		}
		filter, err := eventFilter(t.Filter)
		if err != nil {
			return nil, err
		}
		out[i] = siteapi.RuleTriggerEvent{Selection: selection, Filter: filter}
	}
	return out, nil
}
