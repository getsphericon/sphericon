package condition

import (
	"context"
	"errors"
	"fmt"

	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
)

// RuleHeld is whether one Rule Condition holds (RulesHold): Err is a compile that failed on storage,
// for which Held means nothing.
type RuleHeld struct {
	Held bool
	Err  error
}

// RulesHoldInput is what RulesHold reads: the Contact, the Rule Conditions, and the properties of the
// Event that fired the Rules.
type RulesHoldInput struct {
	ContactID  int64
	Conditions []conditiontree.Rule
	Properties map[string]any
}

// RulesHold reads whether each Rule Condition of in holds for its Contact on its live
// data, as RulePredicate compiles it, a NULL reading as no match: every Condition in one statement,
// one snapshot of the Contact, compiled with one compiler, which reads the Workspace's catalogue
// once. The Event's properties are bound once. Each Condition is
// read on its own: one that does not compile holds for nobody (held[i] false, as retrying cannot
// fix it), one whose compile fails on storage is errs[i] and is not read, and the others are read
// either way. err is a failure of the statement, which reads none. A Contact that is gone holds
// none.
func (m *Module) RulesHold(ctx context.Context, s *scoped.Scoped, in RulesHoldInput) ([]RuleHeld, error) {
	conds := in.Conditions
	out := make([]RuleHeld, len(conds))
	if len(conds) == 0 {
		return out, nil
	}
	trigger, err := propertiesDocument(in.Properties)
	if err != nil {
		return nil, fmt.Errorf("encode the triggering Event's properties: %w", err)
	}
	read := &compiler{s: s, now: m.now(), trigger: trigger}
	var preds []judged
	var at []int
	for i, g := range conds {
		p, err := ruleGroup(ctx, read, g)
		switch {
		case err == nil:
			preds, at = append(preds, judged{held: p}), append(at, i)
		case errors.Is(err, errStorage):
			out[i].Err = err
		}
	}
	if len(preds) == 0 {
		return out, nil
	}
	truths, err := readTruths(ctx, s, in.ContactID, preds)
	if err != nil {
		return nil, fmt.Errorf("%w: read the Rules' Conditions: %w", errStorage, err)
	}
	if len(truths) == 0 {
		return out, nil
	}
	for k, i := range at {
		out[i].Held = truths[k] == conditiontree.TruthTrue
	}
	return out, nil
}

// ruleGroup compiles the Rule Condition g with read.
func ruleGroup(ctx context.Context, read *compiler, g conditiontree.Rule) (predicate.Contact, error) {
	tree, err := decode(g.Group, rulePlace)
	if err != nil {
		return nil, err
	}
	return read.group(ctx, tree)
}
