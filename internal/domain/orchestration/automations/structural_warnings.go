package automations

import (
	"slices"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/entrypolicy"
	"github.com/getsphericon/sphericon/internal/vocabulary/eventmatcher"
)

// The shopping Events before an order, as the RudderStack E-Commerce Events spec names them
// (the order Events are in package orders).
const (
	actionProductViewed   = "Product Viewed"
	actionProductAdded    = "Product Added"
	actionCartViewed      = "Cart Viewed"
	actionCartUpdated     = "Cart Updated"
	actionCheckoutStarted = "Checkout Started"
)

// StructuralWarning identifies advice about an Automation setting or Step.
type StructuralWarning struct {
	Code    WarningCode
	Setting WarningSetting
	StepID  *automationstep.ID
}

// StructuralWarnings derives editorial advice from the exact Automation version it is given.
func StructuralWarnings(v *ent.AutomationVersion) []StructuralWarning {
	def := definitionOf(v)
	trigger, ok := def.trigger.(EventTrigger)
	if !ok {
		return nil
	}

	var warnings []StructuralWarning
	switch trigger.Matcher.Action {
	case actionProductViewed, actionProductAdded, actionCartViewed, actionCartUpdated, actionCheckoutStarted:
		if !slices.ContainsFunc(def.exits, coversCompletedOrder) && (def.goal == nil || !coversCompletedOrder(*def.goal)) {
			warnings = append(warnings, StructuralWarning{Code: WarningPurchaseEndingMissing, Setting: SettingExitEvents})
		}
		for _, id := range sendsBeforeWait(def.steps) {
			warnings = append(warnings, StructuralWarning{Code: WarningSendBeforeWait, StepID: &id})
		}
	case orders.ActionCompleted:
		if entryCanSkipLaterOrder(def.entry) && len(sendsBeforeWait(def.steps)) > 0 {
			warnings = append(warnings, StructuralWarning{Code: WarningRepeatOrderSkipped, Setting: SettingEntryPolicy})
		}
	}
	return warnings
}

// entryCanSkipLaterOrder reports whether once or a cooldown can apply across distinct Orders.
// Only the order_id key scopes these checks to each Order (ADR 0165).
func entryCanSkipLaterOrder(entry entrySettings) bool {
	if entry.key != nil && *entry.key == orders.OrderIDProperty {
		return false
	}
	return entry.policy == entrypolicy.Once ||
		(entry.policy == entrypolicy.Again && entry.cooldown > 0)
}

// coversCompletedOrder uses the required text properties of a reported Order Completed Event (orders.Parse); the
// tracker's, which reports no Order (ADR 0355), may lack them.
// A filter on a property whose value can vary does not establish that every completed Order matches.
func coversCompletedOrder(m eventmatcher.Matcher) bool {
	return m.Action == orders.ActionCompleted &&
		(m.Filter == nil || condition.FilterCoversNonemptyTextProperties(*m.Filter, orders.OrderIDProperty, orders.CurrencyProperty))
}

// sendsBeforeWait lists each send Step reachable from the Trigger along a path without a Wait.
func sendsBeforeWait(path automationstep.Path) []automationstep.ID {
	var ids []automationstep.ID
	walkBeforeWait(path, func(step *automationstep.Step) {
		if _, ok := step.Payload.(automationstep.Sending); ok {
			ids = append(ids, step.ID)
		}
	})
	return ids
}

// walkBeforeWait visits Steps that can be reached without a Wait. It reports whether at least one
// route reaches the end of this path without waiting or ending the Enrollment.
func walkBeforeWait(path automationstep.Path, visit func(*automationstep.Step)) bool {
	for step := range automationstep.Own(path) {
		kind := step.Kind()
		if kind == automationstep.KindWait || kind == automationstep.KindEnd {
			return false
		}
		visit(step)
		forks := automationstep.Forks(step)
		if len(forks) == 0 {
			continue
		}
		rejoins := false
		for _, fork := range forks {
			if walkBeforeWait(fork, visit) {
				rejoins = true
			}
		}
		if !rejoins {
			return false
		}
	}
	return true
}
