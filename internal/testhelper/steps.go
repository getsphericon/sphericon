package testhelper

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/getsphericon/sphericon/internal/vocabulary/channels"

	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
	"github.com/getsphericon/sphericon/internal/vocabulary/eventmatcher"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// SitePath is a root path of Steps for a site API write, with no id: the server gives it one. Each
// Step is a member of the Step union (siteapi.WaitStepInput, siteapi.EmailStepInput, …) or a
// ready siteapi.AutomationStepInput, so a test writes only the fields it is about.
func SitePath(steps ...any) siteapi.AutomationPathInput {
	out := make([]siteapi.AutomationStepInput, len(steps))
	for i, st := range steps {
		out[i] = SiteStep(st)
	}
	return siteapi.AutomationPathInput{Steps: out}
}

// SitePathEdit is SitePath as the steps of a site API write that may leave them out.
func SitePathEdit(steps ...any) siteapi.OptAutomationPathInput {
	return siteapi.NewOptAutomationPathInput(SitePath(steps...))
}

// SiteStep is one member of the site API's Step union as the union.
func SiteStep(st any) siteapi.AutomationStepInput {
	switch v := st.(type) {
	case siteapi.AutomationStepInput:
		return v
	case siteapi.EmailStepInput:
		return siteapi.AutomationStepInput{OneOf: siteapi.NewEmailStepInputAutomationStepInputSum(v)}
	case siteapi.TelegramStepInput:
		return siteapi.AutomationStepInput{OneOf: siteapi.NewTelegramStepInputAutomationStepInputSum(v)}
	case siteapi.SMSStepInput:
		return siteapi.AutomationStepInput{OneOf: siteapi.NewSMSStepInputAutomationStepInputSum(v)}
	case siteapi.WhatsAppStepInput:
		return siteapi.AutomationStepInput{OneOf: siteapi.NewWhatsAppStepInputAutomationStepInputSum(v)}
	case siteapi.WaitStepInput:
		return siteapi.AutomationStepInput{OneOf: siteapi.NewWaitStepInputAutomationStepInputSum(v)}
	case siteapi.WaitUntilStepInput:
		return siteapi.AutomationStepInput{OneOf: siteapi.NewWaitUntilStepInputAutomationStepInputSum(v)}
	case siteapi.ApplyTagStepInput:
		return siteapi.AutomationStepInput{OneOf: siteapi.NewApplyTagStepInputAutomationStepInputSum(v)}
	case siteapi.RemoveTagStepInput:
		return siteapi.AutomationStepInput{OneOf: siteapi.NewRemoveTagStepInputAutomationStepInputSum(v)}
	case siteapi.HTTPStepInput:
		return siteapi.AutomationStepInput{OneOf: siteapi.NewHTTPStepInputAutomationStepInputSum(v)}
	case siteapi.EnrollStepInput:
		return siteapi.AutomationStepInput{OneOf: siteapi.NewEnrollStepInputAutomationStepInputSum(v)}
	case siteapi.SetFieldStepInput:
		return siteapi.AutomationStepInput{OneOf: siteapi.NewSetFieldStepInputAutomationStepInputSum(v)}
	case siteapi.NotifyStepInput:
		return siteapi.AutomationStepInput{OneOf: siteapi.NewNotifyStepInputAutomationStepInputSum(v)}
	case siteapi.EndStepInput:
		return siteapi.AutomationStepInput{OneOf: siteapi.NewEndStepInputAutomationStepInputSum(v)}
	case siteapi.BranchStepInput:
		return siteapi.AutomationStepInput{OneOf: siteapi.NewBranchStepInputAutomationStepInputSum(v)}
	case siteapi.SplitStepInput:
		return siteapi.AutomationStepInput{OneOf: siteapi.NewSplitStepInputAutomationStepInputSum(v)}
	case siteapi.WaitForEventStepInput:
		return siteapi.AutomationStepInput{OneOf: siteapi.NewWaitForEventStepInputAutomationStepInputSum(v)}
	default:
		panic(fmt.Sprintf("testhelper: %T is not a site Step", st))
	}
}

// ExternalPath is SitePath for the external API.
func ExternalPath(steps ...any) externalapi.AutomationPathInput {
	out := make([]externalapi.AutomationStepInput, len(steps))
	for i, st := range steps {
		out[i] = ExternalStep(st)
	}
	return externalapi.AutomationPathInput{Steps: out}
}

// ExternalPathEdit is ExternalPath as the steps of an external API write that may leave them out.
func ExternalPathEdit(steps ...any) externalapi.OptAutomationPathInput {
	return externalapi.NewOptAutomationPathInput(ExternalPath(steps...))
}

// ExternalStep is SiteStep for the external API.
func ExternalStep(st any) externalapi.AutomationStepInput {
	switch v := st.(type) {
	case externalapi.AutomationStepInput:
		return v
	case externalapi.EmailStepInput:
		return externalapi.AutomationStepInput{OneOf: externalapi.NewEmailStepInputAutomationStepInputSum(v)}
	case externalapi.TelegramStepInput:
		return externalapi.AutomationStepInput{OneOf: externalapi.NewTelegramStepInputAutomationStepInputSum(v)}
	case externalapi.SMSStepInput:
		return externalapi.AutomationStepInput{OneOf: externalapi.NewSMSStepInputAutomationStepInputSum(v)}
	case externalapi.WhatsAppStepInput:
		return externalapi.AutomationStepInput{OneOf: externalapi.NewWhatsAppStepInputAutomationStepInputSum(v)}
	case externalapi.WaitStepInput:
		return externalapi.AutomationStepInput{OneOf: externalapi.NewWaitStepInputAutomationStepInputSum(v)}
	case externalapi.WaitUntilStepInput:
		return externalapi.AutomationStepInput{OneOf: externalapi.NewWaitUntilStepInputAutomationStepInputSum(v)}
	case externalapi.ApplyTagStepInput:
		return externalapi.AutomationStepInput{OneOf: externalapi.NewApplyTagStepInputAutomationStepInputSum(v)}
	case externalapi.RemoveTagStepInput:
		return externalapi.AutomationStepInput{OneOf: externalapi.NewRemoveTagStepInputAutomationStepInputSum(v)}
	case externalapi.HTTPStepInput:
		return externalapi.AutomationStepInput{OneOf: externalapi.NewHTTPStepInputAutomationStepInputSum(v)}
	case externalapi.EnrollStepInput:
		return externalapi.AutomationStepInput{OneOf: externalapi.NewEnrollStepInputAutomationStepInputSum(v)}
	case externalapi.SetFieldStepInput:
		return externalapi.AutomationStepInput{OneOf: externalapi.NewSetFieldStepInputAutomationStepInputSum(v)}
	case externalapi.NotifyStepInput:
		return externalapi.AutomationStepInput{OneOf: externalapi.NewNotifyStepInputAutomationStepInputSum(v)}
	case externalapi.EndStepInput:
		return externalapi.AutomationStepInput{OneOf: externalapi.NewEndStepInputAutomationStepInputSum(v)}
	case externalapi.BranchStepInput:
		return externalapi.AutomationStepInput{OneOf: externalapi.NewBranchStepInputAutomationStepInputSum(v)}
	case externalapi.SplitStepInput:
		return externalapi.AutomationStepInput{OneOf: externalapi.NewSplitStepInputAutomationStepInputSum(v)}
	case externalapi.WaitForEventStepInput:
		return externalapi.AutomationStepInput{OneOf: externalapi.NewWaitForEventStepInputAutomationStepInputSum(v)}
	default:
		panic(fmt.Sprintf("testhelper: %T is not an external Step", st))
	}
}

// selectionFor uses the open customer arm for a disallowed System action that a refusal test
// deliberately sends. The typed client cannot write that action through the closed System arm.
func selectionFor(action string, use systemevent.Use) eventmatcher.Selection {
	matcher := eventmatcher.Matcher{Action: action}
	if c, ok := systemevent.ForAction(action); ok {
		available := c.Allows(use, nil)
		for _, channel := range c.ApplicableChannels() {
			available = available || c.Allows(use, []channels.Channel{channel})
		}
		if !available {
			matcher.Kind = eventmatcher.SelectionCustomer
		}
	}
	return matcher.Selection()
}

// SiteTrigger is a site API Trigger on the Event action, with the filter given or none.
func SiteTrigger(action string, filter ...siteapi.EventFilterInput) siteapi.AutomationTriggerInput {
	selection, err := convert.Document[siteapi.AutomationStartSelectionInput](selectionFor(action, systemevent.UseStart))
	if err != nil {
		panic(err)
	}
	ev := siteapi.EventTriggerInput{Kind: siteapi.EventTriggerInputKindEvent, Selection: selection}
	if len(filter) > 0 {
		ev.Filter = siteapi.NewOptEventFilterInput(filter[0])
	}
	return siteapi.AutomationTriggerInput{OneOf: siteapi.NewEventTriggerInputAutomationTriggerInputSum(ev)}
}

// ExternalTrigger is SiteTrigger for the /api surface.
func ExternalTrigger(action string, filter ...externalapi.EventFilterInput) externalapi.AutomationTriggerInput {
	selection, err := convert.Document[externalapi.AutomationStartSelectionInput](selectionFor(action, systemevent.UseStart))
	if err != nil {
		panic(err)
	}
	ev := externalapi.EventTriggerInput{Kind: externalapi.EventTriggerInputKindEvent, Selection: selection}
	if len(filter) > 0 {
		ev.Filter = externalapi.NewOptEventFilterInput(filter[0])
	}
	return externalapi.AutomationTriggerInput{OneOf: externalapi.NewEventTriggerInputAutomationTriggerInputSum(ev)}
}

// SiteMatcher is an exit or goal event for a site API write: the action, and the filter when one is
// given (ADR 0133).
func SiteMatcher(action string, filter ...siteapi.EventFilterInput) siteapi.EventMatcherInput {
	selection, err := convert.Document[siteapi.AutomationGoalSelectionInput](selectionFor(action, systemevent.UseGoal))
	if err != nil {
		panic(err)
	}
	m := siteapi.EventMatcherInput{Selection: selection}
	if len(filter) > 0 {
		m.Filter = siteapi.NewOptEventFilterInput(filter[0])
	}
	return m
}

// ExternalMatcher is SiteMatcher for the external API.
func ExternalMatcher(action string, filter ...externalapi.EventFilterInput) externalapi.EventMatcherInput {
	selection, err := convert.Document[externalapi.AutomationGoalSelectionInput](selectionFor(action, systemevent.UseGoal))
	if err != nil {
		panic(err)
	}
	m := externalapi.EventMatcherInput{Selection: selection}
	if len(filter) > 0 {
		m.Filter = externalapi.NewOptEventFilterInput(filter[0])
	}
	return m
}

// JSONOfEach is the JSON array of the values, each encoded by its own MarshalJSON: a list of
// contract values read back, to compare with what was written.
func JSONOfEach[T any, PT interface {
	*T
	json.Marshaler
}](tb testing.TB, values []T) string {
	tb.Helper()
	raw := make([]json.RawMessage, len(values))
	for i := range values {
		raw[i] = json.RawMessage(JSONOf(tb, PT(&values[i])))
	}
	out, err := json.Marshal(raw)
	require.NoError(tb, err)
	return string(out)
}

// decodeInput is a request type T of a surface read from its JSON doc, failing the test on what T
// does not admit.
func decodeInput[T any, PT interface {
	*T
	json.Unmarshaler
}](tb testing.TB, doc string, msgAndArgs ...any) T {
	tb.Helper()
	var v T
	require.NoError(tb, PT(&v).UnmarshalJSON([]byte(doc)), msgAndArgs...)
	return v
}

// ExternalBranch is a Branch of the external API as its JSON writes it, so a test reads as the
// tree it saves.
func ExternalBranch(tb testing.TB, doc string) externalapi.BranchStepInput {
	tb.Helper()
	return decodeInput[externalapi.BranchStepInput](tb, doc)
}

// SiteBranch is ExternalBranch for the site API.
func SiteBranch(tb testing.TB, doc string) siteapi.BranchStepInput {
	tb.Helper()
	return decodeInput[siteapi.BranchStepInput](tb, doc)
}

// ExternalSplit is a Split of the external API as its JSON writes it, so a test reads as the tree
// it saves.
func ExternalSplit(tb testing.TB, doc string) externalapi.SplitStepInput {
	tb.Helper()
	return decodeInput[externalapi.SplitStepInput](tb, doc)
}

// SiteSplit is ExternalSplit for the site API.
func SiteSplit(tb testing.TB, doc string) siteapi.SplitStepInput {
	tb.Helper()
	return decodeInput[siteapi.SplitStepInput](tb, doc)
}

// ExternalWaitUntil is a Wait until of the external API as its JSON writes it, so a test reads as
// the Step it saves.
func ExternalWaitUntil(tb testing.TB, doc string) externalapi.WaitUntilStepInput {
	tb.Helper()
	return decodeInput[externalapi.WaitUntilStepInput](tb, doc)
}

// SiteWaitUntil is ExternalWaitUntil for the site API.
func SiteWaitUntil(tb testing.TB, doc string) siteapi.WaitUntilStepInput {
	tb.Helper()
	return decodeInput[siteapi.WaitUntilStepInput](tb, doc)
}

// ExternalWaitForEvent is a Wait for event of the external API as its JSON writes it, so a test
// reads as the Step it saves.
func ExternalWaitForEvent(tb testing.TB, doc string) externalapi.WaitForEventStepInput {
	tb.Helper()
	return decodeInput[externalapi.WaitForEventStepInput](tb, doc)
}

// SiteWaitForEvent is ExternalWaitForEvent for the site API.
func SiteWaitForEvent(tb testing.TB, doc string) siteapi.WaitForEventStepInput {
	tb.Helper()
	return decodeInput[siteapi.WaitForEventStepInput](tb, doc)
}

// SiteExitMatcher builds an exit event for an Automation write.
func SiteExitMatcher(action string, filter ...siteapi.EventFilterInput) siteapi.AutomationExitMatcherInput {
	m := SiteMatcher(action, filter...)
	selection, err := convert.Document[siteapi.AutomationExitSelectionInput](selectionFor(action, systemevent.UseExit))
	if err != nil {
		panic(err)
	}
	return siteapi.AutomationExitMatcherInput{Selection: selection, Filter: m.Filter}
}

// ExternalExitMatcher builds an exit event for an Automation write.
func ExternalExitMatcher(action string, filter ...externalapi.EventFilterInput) externalapi.AutomationExitMatcherInput {
	m := ExternalMatcher(action, filter...)
	selection, err := convert.Document[externalapi.AutomationExitSelectionInput](selectionFor(action, systemevent.UseExit))
	if err != nil {
		panic(err)
	}
	return externalapi.AutomationExitMatcherInput{Selection: selection, Filter: m.Filter}
}
