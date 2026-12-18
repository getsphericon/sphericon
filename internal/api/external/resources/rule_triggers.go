package resources

import (
	"encoding/json"

	"github.com/getsphericon/sphericon/ent"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/eventmatcher"
)

func ruleTriggersIn(in []externalapi.RuleTriggerEventInput) ([]eventmatcher.Matcher, error) {
	out := make([]eventmatcher.Matcher, len(in))
	for i := range in {
		b, err := in[i].Selection.MarshalJSON()
		if err != nil {
			return nil, err
		}
		var choice eventmatcher.Selection
		if err := json.Unmarshal(b, &choice); err != nil {
			return nil, err
		}
		filter, err := condition.FromOptionalDTO[conditiontree.EventFilter](in[i].Filter)
		if err != nil {
			return nil, err
		}
		out[i] = eventmatcher.Matcher{Kind: choice.Kind, Action: choice.Action, Channels: choice.Channels, Filter: filter}
	}
	return out, nil
}

func ruleTriggersSetIn(in []externalapi.RuleTriggerEventInput) (*[]eventmatcher.Matcher, error) {
	if in == nil {
		return nil, nil
	}
	out, err := ruleTriggersIn(in)
	return &out, err
}

func ruleTriggerEvents(v *ent.RuleVersion) ([]externalapi.RuleTriggerEvent, error) {
	matchers := rules.TriggerMatchers(v)
	out := make([]externalapi.RuleTriggerEvent, len(matchers))
	for i := range matchers {
		t := matchers[i]
		selection, err := convert.Document[externalapi.RuleEventSelection](t.Selection())
		if err != nil {
			return nil, err
		}
		filter, err := eventFilter(t.Filter)
		if err != nil {
			return nil, err
		}
		out[i] = externalapi.RuleTriggerEvent{Selection: selection, Filter: filter}
	}
	return out, nil
}
