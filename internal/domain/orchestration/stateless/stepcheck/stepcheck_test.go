package stepcheck_test

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/getsphericon/sphericon/internal/kernel/i18n"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/orchestration/stateless/stepcheck"
	"github.com/getsphericon/sphericon/internal/kernel/bounds/automationversionbounds"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep/steptest"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/datetrigger"
	"github.com/getsphericon/sphericon/internal/vocabulary/ruleaction"
	"github.com/getsphericon/sphericon/libs/calendar/localcalendar"
)

func step(name string, p automationstep.Payload) automationstep.Step {
	return automationstep.Step{ID: steptest.ID(name), Payload: p}
}

// found is what a rule found wrong with a Step, as values: the name of the Step is its id's.
type found struct {
	step automationstep.ID
	at   string
	why  string
}

func foundIn(t *testing.T, err error) found {
	t.Helper()
	wrong, ok := errors.AsType[*stepcheck.StepError](err)
	require.True(t, ok, "a rule found a Step wrong")
	why := ""
	if wrong.Why != nil {
		why = wrong.Why.In(i18n.English)
	}
	return found{step: wrong.Step.ID, at: wrong.At, why: why}
}

// nothingOwned accepts every message and every Wait for event.
// contract are the contract's bounds of a version's Steps, as automations hands them in.
var contract = stepcheck.Bounds{
	WaitSecondsMin:      automationversionbounds.WaitSecondsMin,
	TagMinLength:        automationversionbounds.TagStepTagMinLength,
	BranchPathsMin:      automationversionbounds.BranchPathsMinItems,
	BranchPathsMax:      automationversionbounds.BranchPathsMaxItems,
	SplitPathsMin:       automationversionbounds.SplitPathsMinItems,
	SplitPathsMax:       automationversionbounds.SplitPathsMaxItems,
	ConversionWindowMin: automationversionbounds.SplitConversionWindowMin,
	ConversionWindowMax: automationversionbounds.SplitConversionWindowMax,
	WeightMin:           automationversionbounds.SplitWeightMin,
	NameMaxLength:       automationversionbounds.StepNameMaxLength,
	NamePattern:         automationversionbounds.StepNamePattern,
}

func nothingOwned() stepcheck.Owned {
	return stepcheck.Owned{
		Message:      func(*automationstep.Step) error { return nil },
		WaitForEvent: func(*automationstep.Step, automationstep.WaitForEvent) error { return nil },
	}
}

// tested is a Condition with one test, whose content no rule of the package reads.
func tested() conditiontree.Branch {
	return conditiontree.Branch{Entries: []json.RawMessage{json.RawMessage(`{"kind":"tag"}`)}}
}

// branch is a Branch of n listed paths, each with a Condition that tests something.
func branch(n int) automationstep.Branch {
	return automationstep.Branch{Paths: slices.Repeat([]automationstep.BranchPath{{Condition: tested()}}, n)}
}

func split(window int, weights ...int) automationstep.Split {
	return automationstep.Split{
		ConversionWindowDays: window,
		Paths:                lo.Map(weights, func(w, _ int) automationstep.SplitPath { return automationstep.SplitPath{Weight: w} }),
	}
}

func until(kind datetrigger.FieldKind, key string, recurrence localcalendar.Recurrence, offset int, localTime string) automationstep.WaitUntil {
	return automationstep.WaitUntil{Until: automationstep.OnDate{Date: datetrigger.Date{
		Field: datetrigger.Field{Kind: kind, Key: key}, Recurrence: recurrence, OffsetDays: offset, LocalTime: localTime,
	}}}
}

func copying(source conditiontree.Source, name, key string) automationstep.SetField {
	return automationstep.SetField{Field: "plan", Value: ruleaction.Value{Kind: ruleaction.Property, Source: source, Name: name, Key: key}}
}

func TestEachTakesAStepInsideItsBounds(t *testing.T) {
	for name, p := range map[string]automationstep.Payload{
		"the shortest wait":                automationstep.Wait{},
		"a branch of one listed path":      branch(1),
		"a branch of nine listed paths":    branch(9),
		"a split of two paths":             split(1, 99, 1),
		"a split of ten paths":             split(30, 10, 10, 10, 10, 10, 10, 10, 10, 10, 10),
		"a yearly birthday":                until(datetrigger.Birthday, "", localcalendar.Yearly, -7, "10:00"),
		"a custom date once":               until(datetrigger.CustomField, "renews_at", localcalendar.Once, 0, "10:00"),
		"a time of every day":              automationstep.WaitUntil{Until: automationstep.TimeOfDay{LocalTime: "09:30"}},
		"a tag":                            automationstep.ApplyTag{Tag: " vip "},
		"a tag of one character":           automationstep.ApplyTag{Tag: " é "},
		"an http step":                     automationstep.HTTP{Name: "shop_2"},
		"an enroll step":                   automationstep.Enroll{AutomationID: 1},
		"a property of the trigger":        copying(conditiontree.SourceTrigger, "", "plan"),
		"a property of an awaited event":   copying(conditiontree.SourceAwaited, "paid", "plan"),
		"a notify is the shell's to check": automationstep.Notify{},
		"an end":                           automationstep.End{},
	} {
		t.Run(name, func(t *testing.T) {
			err := stepcheck.Each(automationstep.Root(step("s", p)), contract, nothingOwned())

			assert.NoError(t, err)
		})
	}
}

// A rule names the Step, why, and the field of the Step it is about, none for a rule about the whole
// of it.
func TestEachNamesTheFieldOfTheStepThatIsWrong(t *testing.T) {
	for name, c := range map[string]struct {
		payload automationstep.Payload
		at      string
		why     string
	}{
		"no kind":                       {nil, "", "the step has no known kind"},
		"a wait of less than no time":   {automationstep.Wait{Seconds: -1}, "seconds", "a wait lasts at least 0 seconds"},
		"a blank tag":                   {automationstep.RemoveTag{Tag: "  "}, "tag", "a tag step needs a tag name"},
		"an enroll naming nothing":      {automationstep.Enroll{}, "automationId", "an enroll step names the automation to enroll in"},
		"a branch with only otherwise":  {branch(0), "", "a branch has 1 to 9 paths besides otherwise, this one has 0"},
		"a branch of ten listed paths":  {branch(10), "", "a branch has 1 to 9 paths besides otherwise, this one has 10"},
		"a split of one path":           {split(7, 100), "", "a split has 2 to 10 paths, this one has 1"},
		"a split of eleven paths":       {split(7, 10, 10, 10, 10, 10, 10, 10, 10, 10, 5, 5), "", "a split has 2 to 10 paths, this one has 11"},
		"a split with no window":        {split(0, 50, 50), "conversionWindowDays", "the conversion window is 0 days, and a split's is 1 to 30"},
		"a split window too long":       {split(31, 50, 50), "conversionWindowDays", "the conversion window is 31 days, and a split's is 1 to 30"},
		"a weight of nothing":           {split(7, 100, 0), "paths[1].weight", "path 2: a weight is at least 1, this one is 0"},
		"weights under the whole":       {split(7, 50, 49), "", "the weights of a split sum to 100, these sum to 99"},
		"weights over the whole":        {split(7, 50, 51), "", "the weights of a split sum to 100, these sum to 101"},
		"a set field naming no field":   {automationstep.SetField{}, "field", "a set field step names the custom field it sets"},
		"a set field value of no kind":  {automationstep.SetField{Field: "plan"}, "value.kind", `unknown set field value ""`},
		"a copy from nowhere":           {copying("", "", "k"), "value.subject", "a set field step copies a property of the event the enrollment began with an awaited event or an http step's response"},
		"a copy from an unnamed answer": {copying(conditiontree.SourceHttp, "", "k"), "value.subject.name", "a set field step copying from a wait for event or an http step names it"},
		"a copied property with no key": {copying(conditiontree.SourceTrigger, "", ""), "value.key", "a set field step needs the property's key"},
	} {
		t.Run(name, func(t *testing.T) {
			err := stepcheck.Each(automationstep.Root(step("s", c.payload)), contract, nothingOwned())

			got := foundIn(t, err)
			assert.Equal(t, found{step: steptest.ID("s"), at: c.at, why: c.why}, got)
		})
	}
}

// What a Record opt-out may name is ruleaction's to say; the Step is refused with its answer.
func TestEachFindsAnOptOutOfNoChannelWrong(t *testing.T) {
	err := stepcheck.Each(automationstep.Root(step("s", automationstep.OptOut{})), contract, nothingOwned())

	got := foundIn(t, err)
	assert.Empty(t, got.at)
	assert.NotEmpty(t, got.why)
}

// A date no version can store is refused with the reason, in the Wait until's moment.
func TestEachRefusesAMomentThatNeverComes(t *testing.T) {
	for name, c := range map[string]struct {
		until automationstep.WaitUntil
		says  string
	}{
		"nothing":                   {automationstep.WaitUntil{}, "a wait until needs the moment it waits for"},
		"a birthday once":           {until(datetrigger.Birthday, "", localcalendar.Once, 0, "10:00"), "a birthday is always past, so it is only yearly"},
		"a custom date with no key": {until(datetrigger.CustomField, "", localcalendar.Yearly, 0, "10:00"), "the custom field has no key"},
		"a date field nobody knows": {until("anniversary", "", localcalendar.Yearly, 0, "10:00"), `"anniversary" is not a date field`},
	} {
		t.Run(name, func(t *testing.T) {
			err := stepcheck.Each(automationstep.Root(step("s", c.until)), contract, nothingOwned())

			got := foundIn(t, err)
			assert.Equal(t, found{step: steptest.ID("s"), at: "until"}, got)
			assert.ErrorContains(t, err, c.says)
		})
	}
}

// A Branch path with no test is wrong in that path's Condition.
func TestEachFindsABranchPathWithNoCondition(t *testing.T) {
	b := branch(2)
	b.Paths[1].Condition = conditiontree.Branch{}

	err := stepcheck.Each(automationstep.Root(step("fork", b)), contract, nothingOwned())

	got := foundIn(t, err)
	assert.Equal(t, found{step: steptest.ID("fork"), at: "paths[1].condition", why: "path 2 has no condition"}, got)
}

// A bound of the contract is the kernel's own refusal, on its field within the part of the Step.
func TestEachKeepsTheKernelsRefusalOfABound(t *testing.T) {
	for name, c := range map[string]struct {
		payload automationstep.Payload
		refusal error
		at      string
		field   string
	}{
		"a date beyond a year":           {until(datetrigger.Birthday, "", localcalendar.Yearly, 366, "10:00"), validation.ErrOutOfRange, "until", "offsetDays"},
		"a date's malformed time":        {until(datetrigger.Birthday, "", localcalendar.Yearly, 0, "9:00"), validation.ErrPatternMismatch, "until", "localTime"},
		"a time of day that is no time":  {automationstep.WaitUntil{Until: automationstep.TimeOfDay{LocalTime: "25:00"}}, validation.ErrPatternMismatch, "until", "localTime"},
		"a name later steps cannot read": {automationstep.HTTP{Name: "My shop"}, validation.ErrPatternMismatch, "", "name"},
	} {
		t.Run(name, func(t *testing.T) {
			err := stepcheck.Each(automationstep.Root(step("s", c.payload)), contract, nothingOwned())

			require.ErrorIs(t, err, c.refusal)
			got := foundIn(t, err)
			assert.Equal(t, found{step: steptest.ID("s"), at: c.at}, got)
			bound, ok := errors.AsType[*validation.RefusalError](err)
			require.True(t, ok)
			assert.Equal(t, c.field, bound.Field())
		})
	}
}

func TestANameLongerThanTheContractsIsRefusedOnItsField(t *testing.T) {
	st := step("s", automationstep.HTTP{})

	longest := stepcheck.Name(&st, contract, strings.Repeat("a", 64))
	tooLong := stepcheck.Name(&st, contract, strings.Repeat("a", 65))

	require.NoError(t, longest)
	bound, ok := errors.AsType[*validation.RefusalError](tooLong)
	require.True(t, ok)
	assert.Equal(t, "name", bound.Field())
}

// The bound counts the Steps of every path, and refuses the first one over it.
func TestEachBoundsTheStepsOverAllPaths(t *testing.T) {
	waits := func(n int) []automationstep.Step {
		return slices.Repeat([]automationstep.Step{step("w", automationstep.Wait{Seconds: 1})}, n)
	}
	// The fork is one Step more than its paths hold.
	fork := func(listed, otherwise int) automationstep.Step {
		b := branch(1)
		b.Paths[0].Steps = waits(listed)
		b.Otherwise = automationstep.Root(waits(otherwise)...)
		return step("fork", b)
	}
	last := step("last", automationstep.End{})

	full := stepcheck.Each(automationstep.Root(fork(49, 49), last), contract, nothingOwned())
	over := stepcheck.Each(automationstep.Root(fork(50, 49), last), contract, nothingOwned())

	require.NoError(t, full)
	got := foundIn(t, over)
	assert.Equal(t, found{step: steptest.ID("last"), why: "a version has at most 100 steps over all its paths"}, got)
}

// A Step inside a fork is reached before the Step after the fork, which is wrong too.
func TestEachFindsTheFirstWrongStepInTheWalkersOrder(t *testing.T) {
	b := branch(1)
	b.Otherwise = automationstep.Root(step("inner", automationstep.Wait{Seconds: -1}))

	err := stepcheck.Each(automationstep.Root(step("fork", b), step("after", automationstep.ApplyTag{})), contract, nothingOwned())

	got := foundIn(t, err)
	assert.Equal(t, steptest.ID("inner"), got.step)
}

// What another module says of a Step's message or of a Wait for event is returned as it is, in the
// Step's turn: a Step before it that is wrong is refused first.
func TestEachTakesTheOwnersAnswerInTheStepsTurn(t *testing.T) {
	message, wait := errors.New("the message"), errors.New("the wait")
	owned := stepcheck.Owned{
		Message:      func(*automationstep.Step) error { return message },
		WaitForEvent: func(*automationstep.Step, automationstep.WaitForEvent) error { return wait },
	}
	email := step("email", automationstep.Email{})
	waiting := step("waiting", automationstep.WaitForEvent{})
	wrong := step("wrong", automationstep.Wait{Seconds: -1})

	emailFirst := stepcheck.Each(automationstep.Root(email, waiting, wrong), contract, owned)
	waitFirst := stepcheck.Each(automationstep.Root(waiting, email, wrong), contract, owned)
	wrongFirst := stepcheck.Each(automationstep.Root(wrong, email, waiting), contract, owned)

	assert.Equal(t, message, emailFirst)
	assert.Equal(t, wait, waitFirst)
	got := foundIn(t, wrongFirst)
	assert.Equal(t, steptest.ID("wrong"), got.step)
}

func TestEndsRefusesAStepAfterAnEndOfItsOwnPath(t *testing.T) {
	b := branch(1)
	b.Paths[0].Steps = []automationstep.Step{step("end", automationstep.End{})}
	fork, after := step("fork", b), step("after", automationstep.Wait{Seconds: 1})

	aroundTheFork := stepcheck.Ends(automationstep.Root(fork, after))
	afterTheEnd := stepcheck.Ends(automationstep.Root(step("end", automationstep.End{}), after))

	require.NoError(t, aroundTheFork, "an End finishes the path that holds it")
	got := foundIn(t, afterTheEnd)
	assert.Equal(t, found{step: steptest.ID("after"), why: "it comes after an end step, which finishes its path"}, got)
}

func TestNamesRefusesTheSecondStepOfOneName(t *testing.T) {
	steps := automationstep.Root(
		step("hook", automationstep.HTTP{Name: "paid"}),
		step("wait", automationstep.WaitForEvent{Name: "paid"}),
	)

	err := stepcheck.Names(steps)
	apart := stepcheck.Names(automationstep.Root(step("hook", automationstep.HTTP{Name: "paid"}), step("wait", automationstep.WaitForEvent{Name: "refunded"})))

	require.NoError(t, apart)
	got := foundIn(t, err)
	assert.Equal(t, found{step: steptest.ID("wait"), at: "name", why: `the name "paid" is step ` + steptest.ID("hook").String() + "'s"}, got)
}

func TestUnknownPathsIsNeededExactlyWhenOneCanBeTaken(t *testing.T) {
	withUnknown := branch(1)
	withUnknown.Unknown = new(automationstep.Root())
	onMessage := automationstep.WaitForEvent{Awaits: automationstep.AwaitedMessage{}}
	onMessageWithUnknown := onMessage
	onMessageWithUnknown.Unknown = new(automationstep.Root())
	for name, c := range map[string]struct {
		payload      automationstep.Payload
		canBeUnknown bool
		says         string
	}{
		"a branch that needs one and has none":        {branch(1), true, "needs an unknown path"},
		"a branch that has one it never takes":        {withUnknown, false, "it takes no unknown path"},
		"a wait for an open or a click that has none": {onMessage, false, "a wait for an open or a click needs an unknown path"},
	} {
		t.Run(name, func(t *testing.T) {
			err := stepcheck.UnknownPaths(automationstep.Root(step("s", c.payload)), func([]conditiontree.Branch) bool { return c.canBeUnknown })

			got := foundIn(t, err)
			assert.Equal(t, steptest.ID("s"), got.step)
			assert.Contains(t, got.why, c.says)
		})
	}
	for name, c := range map[string]struct {
		payload      automationstep.Payload
		canBeUnknown bool
	}{
		"a branch that needs one and has it":    {withUnknown, true},
		"a branch that needs none":              {branch(1), false},
		"a wait for an open or a click with it": {onMessageWithUnknown, false},
		"a wait for an event":                   {automationstep.WaitForEvent{Awaits: automationstep.AwaitedEvent{}}, true},
	} {
		t.Run(name, func(t *testing.T) {
			err := stepcheck.UnknownPaths(automationstep.Root(step("s", c.payload)), func([]conditiontree.Branch) bool { return c.canBeUnknown })

			assert.NoError(t, err)
		})
	}
}

// awaitedNone and respondedNone read no test of an awaited Event and of a response in a Condition.
func awaitedNone(conditiontree.Group) []stepcheck.AwaitedReference { return nil }

func respondedNone(conditiontree.Group) []string { return nil }

// readers are the Steps that read what an earlier Step kept, before a Step of the name they read:
// a "paid" Wait for event, an "opened" one on an open, and a "shop" HTTP step come before them, a
// "later" of either kind after.
func readers(reader automationstep.Payload) automationstep.Path {
	return automationstep.Root(
		step("wait", automationstep.WaitForEvent{Name: "paid", Awaits: automationstep.AwaitedEvent{}}),
		step("open", automationstep.WaitForEvent{Name: "opened", Awaits: automationstep.AwaitedMessage{}}),
		step("hook", automationstep.HTTP{Name: "shop"}),
		step("reader", reader),
		step("later wait", automationstep.WaitForEvent{Name: "later", Awaits: automationstep.AwaitedEvent{}}),
		step("later hook", automationstep.HTTP{Name: "later"}),
	)
}

func TestAwaitedTestsRefusesAnEventTheStepCannotRead(t *testing.T) {
	onEvent := automationstep.WaitForEvent{Name: "reader", Awaits: automationstep.AwaitedEvent{Condition: &conditiontree.WaitForEvent{}}}
	const notBefore, keepsNone = ", which is no wait for event before ", "a wait for an open or a click, which keeps no event"
	for name, c := range map[string]struct {
		reader automationstep.Payload
		names  string
		at     string
		why    string
	}{
		"a branch, of a later wait":      {branch(2), "later", "paths[0].condition.name", `path 1: the awaited event test names "later"` + notBefore + "the branch"},
		"a branch, of a wait on an open": {branch(2), "opened", "paths[0].condition.name", `path 1: the awaited event test names "opened", ` + keepsNone},
		"a branch, of an http step":      {branch(2), "shop", "paths[0].condition.name", `path 1: the awaited event test names "shop"` + notBefore + "the branch"},
		"a wait, of itself":              {onEvent, "reader", "awaits.condition.name", `the condition: the awaited event test names "reader"` + notBefore + "it"},
		"a wait, of a wait on an open":   {onEvent, "opened", "awaits.condition.name", `the condition: the awaited event test names "opened", ` + keepsNone},
		"a set field, of a later wait":   {copying(conditiontree.SourceAwaited, "later", "plan"), "", "", `the awaited event the set field step copies from names "later"` + notBefore + "it"},
		"a set field, of an open":        {copying(conditiontree.SourceAwaited, "opened", "plan"), "", "", `the awaited event the set field step copies from names "opened", ` + keepsNone},
		"a set field, of a later http":   {copying(conditiontree.SourceHttp, "later", "plan"), "", "", `the set field step copies from "later", which is no http step before it`},
		"a set field, of a wait's body":  {copying(conditiontree.SourceHttp, "paid", "plan"), "", "", `the set field step copies from "paid", which is no http step before it`},
	} {
		t.Run(name, func(t *testing.T) {
			// The first test can be read, so the refusal is of the second.
			awaited := func(conditiontree.Group) []stepcheck.AwaitedReference {
				return []stepcheck.AwaitedReference{{Name: "paid", Field: "first"}, {Name: c.names, Field: "name"}}
			}

			err := stepcheck.AwaitedTests(readers(c.reader), awaited, respondedNone)

			got := foundIn(t, err)
			assert.Equal(t, found{step: steptest.ID("reader"), at: c.at, why: c.why}, got)
		})
	}
}

func TestAwaitedTestsRefusesAResponseTheBranchCannotRead(t *testing.T) {
	for _, name := range []string{"later", "paid"} {
		t.Run(name, func(t *testing.T) {
			responded := func(conditiontree.Group) []string { return []string{"shop", name} }

			err := stepcheck.AwaitedTests(readers(branch(1)), awaitedNone, responded)

			got := foundIn(t, err)
			assert.Equal(t, found{
				step: steptest.ID("reader"), at: "paths[0].condition",
				why: `path 1: the http response test names "` + name + `", which is no http step before the branch`,
			}, got)
		})
	}
}

func TestAwaitedTestsTakesWhatAnEarlierStepKept(t *testing.T) {
	paid := func(conditiontree.Group) []stepcheck.AwaitedReference {
		return []stepcheck.AwaitedReference{{Name: "paid", Field: "name"}}
	}
	shop := func(conditiontree.Group) []string { return []string{"shop"} }
	for name, reader := range map[string]automationstep.Payload{
		"a branch":                       branch(2),
		"a wait with a condition":        automationstep.WaitForEvent{Name: "reader", Awaits: automationstep.AwaitedEvent{Condition: &conditiontree.WaitForEvent{}}},
		"a set field of an event":        copying(conditiontree.SourceAwaited, "paid", "plan"),
		"a set field of a response":      copying(conditiontree.SourceHttp, "shop", "plan"),
		"a set field of the trigger":     copying(conditiontree.SourceTrigger, "", "plan"),
		"a set field that copies none":   automationstep.SetField{Field: "plan", Value: ruleaction.Value{Kind: ruleaction.Clear, Source: conditiontree.SourceHttp, Name: "gone"}},
		"a step that reads nothing kept": automationstep.End{},
	} {
		t.Run(name, func(t *testing.T) {
			err := stepcheck.AwaitedTests(readers(reader), paid, shop)

			assert.NoError(t, err)
		})
	}
}

// reading gives every Condition one test, of the engagement with the message of the Step named.
func reading(name string, e conditiontree.Engagement) func(conditiontree.Branch) []automationstep.AwaitedMessage {
	return func(conditiontree.Branch) []automationstep.AwaitedMessage {
		return []automationstep.AwaitedMessage{{Step: steptest.ID(name), Engagement: e}}
	}
}

// A Branch and a Wait for event read only the message of a send Step that can come before them, an
// open only an email's.
func TestMessagesRefusesAMessageTheStepCannotRead(t *testing.T) {
	version := func(reader automationstep.Payload) automationstep.Path {
		return automationstep.Root(
			step("email", automationstep.Email{}), step("sms", automationstep.SMS{}), step("tag", automationstep.ApplyTag{Tag: "vip"}),
			step("reader", reader), step("later", automationstep.Email{}),
		)
	}
	for name, c := range map[string]struct {
		named      string
		engagement conditiontree.Engagement
		says       string
	}{
		"a later step":              {"later", conditiontree.MessageClicked, "which is no send step before"},
		"a step it does not hold":   {"gone", conditiontree.MessageClicked, "which is no send step before"},
		"the reader itself":         {"reader", conditiontree.MessageClicked, "which is no send step before"},
		"a step that sends nothing": {"tag", conditiontree.MessageClicked, "(apply_tag), which sends no message"},
		"an open of an sms":         {"sms", conditiontree.MessageOpened, "only an email step's message is opened"},
	} {
		t.Run(name, func(t *testing.T) {
			byBranch := version(branch(1))
			byWait := version(automationstep.WaitForEvent{Awaits: automationstep.AwaitedMessage{Step: steptest.ID(c.named), Engagement: c.engagement}})

			branchErr := stepcheck.Messages(byBranch, reading(c.named, c.engagement))
			waitErr := stepcheck.Messages(byWait, reading(c.named, c.engagement))

			byBranchFound := foundIn(t, branchErr)
			assert.Equal(t, "paths[0].condition", byBranchFound.at)
			assert.Contains(t, byBranchFound.why, "path 1: ")
			assert.Contains(t, byBranchFound.why, c.says)
			byWaitFound := foundIn(t, waitErr)
			assert.Equal(t, steptest.ID("reader"), byWaitFound.step)
			assert.Empty(t, byWaitFound.at)
			assert.Contains(t, byWaitFound.why, c.says)
		})
	}
	for name, c := range map[string]struct {
		named      string
		engagement conditiontree.Engagement
	}{
		"an open of an email": {"email", conditiontree.MessageOpened},
		"a click in an sms":   {"sms", conditiontree.MessageClicked},
	} {
		t.Run(name, func(t *testing.T) {
			branchErr := stepcheck.Messages(version(branch(1)), reading(c.named, c.engagement))
			waitErr := stepcheck.Messages(version(automationstep.WaitForEvent{Awaits: automationstep.AwaitedMessage{Step: steptest.ID(c.named), Engagement: c.engagement}}), reading(c.named, c.engagement))

			require.NoError(t, branchErr)
			assert.NoError(t, waitErr)
		})
	}
}
