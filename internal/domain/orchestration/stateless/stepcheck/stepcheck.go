// Package stepcheck holds what the steps of an Automation's version are held to whatever the
// Workspace holds (ADR 0312): the bound of the tree, the shape of each Step (a Branch's paths, a
// Split's weights, a wait's length, a date), and how the Steps of one tree refer to each other. It
// decides from its arguments alone: what other modules know of a Step's message or of a Condition
// comes in as a function the shell (automations) binds, the contract's bounds of a Step come in as
// Bounds, which the shell, the owner of AutomationVersion, fills (ADR 0264), and what the Workspace
// holds is the shell's to check.
//
// Each check stops at the first Step that breaks it, in the walker's order (automationstep.All), and
// answers with a StepError: the Step, the field of it the rule is about, and why. The shell words the
// refusal and places it in the request.
package stepcheck

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/datetrigger"
	"github.com/getsphericon/sphericon/internal/vocabulary/fieldpath"
	"github.com/getsphericon/sphericon/internal/vocabulary/ruleaction"
	"github.com/getsphericon/sphericon/libs/calendar/localcalendar"
)

// StepError is what a rule finds wrong with a Step: an answer for the shell, which refuses the Step
// with it.
type StepError struct {
	Step *automationstep.Step
	// At is the field of the Step the rule is about (`seconds`, `paths[1].weight`), "" for the Step
	// as a whole.
	At string
	// Why is the reason, without the Step's name; empty when Err holds it.
	Why string
	// Err is the kernel's own refusal of the part of the Step at At (a bound of the contract, a date),
	// which names the field within that part it is about, if any.
	Err error
}

func (e *StepError) Error() string {
	why := e.Why
	if e.Err != nil {
		why = e.Err.Error()
	}
	return fmt.Sprintf("stepcheck: step %s (%s): %s", e.Step.ID, e.Step.Kind(), why)
}

func (e *StepError) Unwrap() error { return e.Err }

// wrong is the Step st breaking a rule about its field at, "" for the Step as a whole.
func wrong(st *automationstep.Step, at, why string) error {
	return &StepError{Step: st, At: at, Why: why}
}

// broken is the Step st holding, in its field at, a part the kernel refuses with err.
func broken(st *automationstep.Step, at string, err error) error {
	return &StepError{Step: st, At: at, Err: err}
}

// PathField is the field of a fork the key of its i-th path is, `paths[1].weight`.
func PathField(i int, key string) string {
	return validation.Nested(fieldpath.Index(fieldname.Paths, i), key)
}

// MaxSteps bounds a version's tree (ADR 0122, ADR 0124): its Steps over all paths. The
// paths of one fork are the contract's (Bounds); nesting has no bound of its own.
const MaxSteps = 100

// Bounds are the contract's bounds of a version's Steps (automationversionbounds), which the shell,
// their owner, hands in: the least length of a Wait and of a tag name, the counts of a Branch's and
// a Split's paths, a Split's Conversion window and least weight, and a Step name's form.
type Bounds struct {
	WaitSecondsMin                           int
	TagMinLength                             int
	BranchPathsMin, BranchPathsMax           int
	SplitPathsMin, SplitPathsMax             int
	ConversionWindowMin, ConversionWindowMax int
	WeightMin                                int
	NameMaxLength                            int
	NamePattern                              string
}

// Owned are the checks of what other modules own in a Step. The shell binds each to its module; its
// error is returned as it is. Each is called only for a Step it is about, when the walk reaches it.
type Owned struct {
	// Message checks the message of a send Step by its Channel's content rules (ADR 0078).
	Message func(st *automationstep.Step) error
	// WaitForEvent checks a Wait for event, whose matchers' filters the Conditions compile.
	WaitForEvent func(st *automationstep.Step, w automationstep.WaitForEvent) error
}

// Each checks each step on its own, at any depth of the tree, and the tree's bounds, and refuses the
// first that fails in the walker's order; the steps carry their ids.
func Each(steps automationstep.Path, b Bounds, owned Owned) error {
	for pos, st := range automationstep.All(steps) {
		if pos >= MaxSteps {
			return wrong(st, "", fmt.Sprintf("a version has at most %d steps over all its paths", MaxSteps))
		}
		if err := checkStep(st, b, owned); err != nil {
			return err
		}
	}
	return nil
}

// checkStep checks the Step st on its own, by its kind.
func checkStep(st *automationstep.Step, b Bounds, owned Owned) error {
	switch s := st.Payload.(type) {
	case automationstep.Email, automationstep.Telegram, automationstep.SMS:
		// That it has something to send is Publish's to check.
		if err := owned.Message(st); err != nil {
			return err
		}
	case automationstep.HTTP:
		if err := Name(st, b, s.Name); err != nil {
			return err
		}
	case automationstep.Wait:
		if s.Seconds < b.WaitSecondsMin {
			return wrong(st, fieldname.Seconds, fmt.Sprintf("a wait lasts at least %d seconds", b.WaitSecondsMin))
		}
	case automationstep.WaitUntil:
		if err := checkUntil(s.Until); err != nil {
			return broken(st, fieldname.Until, err)
		}
	case automationstep.Tagging:
		if utf8.RuneCountInString(strings.TrimSpace(s.TagName())) < b.TagMinLength {
			return wrong(st, fieldname.Tag, "a tag step needs a tag name")
		}
	case automationstep.Enroll:
		if s.AutomationID < 1 {
			return wrong(st, fieldname.AutomationID, "an enroll step names the automation to enroll in")
		}
	case automationstep.SetField:
		if err := checkSetField(st, s); err != nil {
			return err
		}
	case automationstep.Notify:
		// Its Members and text are checked against the Workspace by the shell.
	case automationstep.OptOut:
		if err := checkOptOut(st, s); err != nil {
			return err
		}
	case automationstep.End:
	case automationstep.Branch:
		if err := checkBranch(st, b, s); err != nil {
			return err
		}
	case automationstep.Split:
		if err := checkSplit(st, b, s); err != nil {
			return err
		}
	case automationstep.WaitForEvent:
		if err := owned.WaitForEvent(st, s); err != nil {
			return err
		}
	default:
		return wrong(st, "", "the step has no known kind")
	}
	return nil
}

// checkUntil refuses a Wait until's moment out of its bounds (decision 6 of #1613): a malformed
// local time, an unknown or a repeated weekday, each named; and a date the date Trigger's rules
// that need no catalogue refuse (Date). Whether its Custom field is in the catalogue is the
// shell's to check.
func checkUntil(u automationstep.Until) error {
	switch u := u.(type) {
	case automationstep.TimeOfDay:
		_, err := validation.ParseTimeOfDay(u.LocalTime, u.Weekdays)
		return err
	case automationstep.OnDate:
		return Date(u.Date)
	case nil:
		return errors.New("a wait until needs the moment it waits for")
	}
	return nil
}

// Date is why the date a date Trigger or a Wait until names cannot be stored (ADR 0126), by
// the rules that need no catalogue: its schedule out of the calendar's bounds
// (validation.ParseSchedule, a bound of the contract in the kernel's form), a field of no known
// kind or a Custom field without a key, and `once` on the birthday, which is always past (decision
// 5 of #1613). Nil when it can.
func Date(d datetrigger.Date) error {
	if _, err := validation.ParseSchedule(d.Recurrence, d.OffsetDays, d.LocalTime); err != nil {
		return err
	}
	switch d.Field.Kind {
	case datetrigger.Birthday:
		if d.Recurrence == localcalendar.Once {
			return errors.New("a birthday is always past, so it is only yearly")
		}
		return nil
	case datetrigger.CustomField:
		if d.Field.Key == "" {
			return errors.New("the custom field has no key")
		}
		return nil
	}
	return fmt.Errorf("%q is not a date field", d.Field.Kind)
}

// checkBranch checks the shape of a Branch (ADR 0124): the contract's count of listed paths
// besides otherwise (Bounds), and a Condition that tests something on each path.
// Whether each Condition names what the Workspace holds is the shell's to check.
func checkBranch(st *automationstep.Step, b Bounds, br automationstep.Branch) error {
	if n := len(br.Paths); n < b.BranchPathsMin || n > b.BranchPathsMax {
		return wrong(st, "", fmt.Sprintf("a branch has %d to %d paths besides otherwise, this one has %d",
			b.BranchPathsMin, b.BranchPathsMax, n))
	}
	for i, p := range br.Paths {
		if !p.Condition.Tests() {
			return wrong(st, PathField(i, fieldname.Condition), fmt.Sprintf("path %d has no condition", i+1))
		}
	}
	return nil
}

// checkSplit checks the shape of a Split (ADR 0124): the contract's count of paths
// (Bounds), its Conversion window (ADR 0192) and least weight, and the weights summing to 100.
func checkSplit(st *automationstep.Step, b Bounds, sp automationstep.Split) error {
	if n := len(sp.Paths); n < b.SplitPathsMin || n > b.SplitPathsMax {
		return wrong(st, "", fmt.Sprintf("a split has %d to %d paths, this one has %d", b.SplitPathsMin, b.SplitPathsMax, n))
	}
	if d := sp.ConversionWindowDays; d < b.ConversionWindowMin || d > b.ConversionWindowMax {
		return wrong(st, fieldname.ConversionWindowDays, fmt.Sprintf("the conversion window is %d days, and a split's is %d to %d", d, b.ConversionWindowMin, b.ConversionWindowMax))
	}
	sum := 0
	for i, p := range sp.Paths {
		if p.Weight < b.WeightMin {
			return wrong(st, PathField(i, fieldname.Weight), fmt.Sprintf("path %d: a weight is at least %d, this one is %d", i+1, b.WeightMin, p.Weight))
		}
		sum += p.Weight
	}
	if sum != splitWhole {
		return wrong(st, "", fmt.Sprintf("the weights of a split sum to %d, these sum to %d", splitWhole, sum))
	}
	return nil
}

// splitWhole is what a Split's weights sum to: each is a percentage of the Contacts that reach it.
const splitWhole = 100

// Ends refuses a Step that follows an End in its path, naming it by its id and kind: an End
// finishes its path (ADR 0124), so the Step would never run. The steps carry their ids.
func Ends(steps automationstep.Path) error {
	if st, after := automationstep.AfterEnd(steps); after {
		return wrong(st, "", "it comes after an end step, which finishes its path")
	}
	return nil
}

// Name checks the name of a Wait for event or an HTTP step on its own: within the
// contract's bounds (Bounds), the form later Steps read it by (ADR 0136, ADR 0161).
func Name(st *automationstep.Step, b Bounds, name string) error {
	for _, err := range []error{
		validation.MaxLength(fieldname.Name, name, b.NameMaxLength),
		validation.Pattern(fieldname.Name, name, b.NamePattern),
	} {
		if err != nil {
			return broken(st, "", err)
		}
	}
	return nil
}

// Names refuses, naming the second, two named Steps of the tree with one name, Wait for
// events and HTTP steps alike (ADR 0136, ADR 0161): a name means one Step of the Automation.
func Names(steps automationstep.Path) error {
	named := map[string]automationstep.ID{}
	for st, n := range automationstep.NamedSteps(steps) {
		name := n.StepName()
		if held, ok := named[name]; ok {
			return wrong(st, fieldname.Name, fmt.Sprintf("the name %q is step %s's", name, held))
		}
		named[name] = st.ID
	}
	return nil
}

// UnknownPaths refuses, naming it, a Branch of the tree whose Conditions can be unknown for a
// Contact (canBeUnknown, which reads the Conditions of its listed paths) and that has no unknown path, and
// a Branch whose Conditions cannot be unknown and that has one (ADR 0124); and a Wait for event on
// an open or a click without its unknown path. A save keeps either, so the author can build the
// Step up; Publish arms it.
func UnknownPaths(steps automationstep.Path, canBeUnknown func([]conditiontree.Branch) bool) error {
	for _, st := range automationstep.All(steps) {
		if w, ok := st.Payload.(automationstep.WaitForEvent); ok {
			if _, onMessage := w.Message(); onMessage && w.Unknown == nil {
				return wrong(st, "", "a wait for an open or a click needs an unknown path, taken when the app cannot know whether one happened")
			}
			continue
		}
		b, ok := st.Payload.(automationstep.Branch)
		if !ok {
			continue
		}
		needs := canBeUnknown(b.Conditions())
		switch {
		case needs && b.Unknown == nil:
			return wrong(st, "", "a branch whose conditions count an open or a click, or test a message of the enrollment, needs an unknown path, taken when one is unknown for the contact")
		case !needs && b.Unknown != nil:
			return wrong(st, "", "a branch whose conditions count no open or click and test no message of the enrollment is never unknown, so it takes no unknown path")
		}
	}
	return nil
}

// Messages refuses, naming the Branch and its path, a test of the Enrollment's own message
// (ADR 0122), and, naming it, a Wait for event on an open or a click (ADR 0124), that names a Step
// which is not a send Step that can come before the Branch or the wait (automationstep.Before):
// one after it, in its own paths, in another path of a fork it stands in, or one the version does
// not hold, so a send Step either names cannot be removed; and either of an open of a message that
// is no email, the one Channel whose opens are tracked. A click is tracked on every Channel. The
// steps carry their ids. tests gives the message tests a Condition holds, in its order.
func Messages(steps automationstep.Path, tests func(conditiontree.Branch) []automationstep.AwaitedMessage) error {
	for _, st := range automationstep.All(steps) {
		before := func() map[automationstep.ID]*automationstep.Step {
			passed := automationstep.Before(steps, st.ID)
			return lo.KeyBy(passed, func(s *automationstep.Step) automationstep.ID { return s.ID })
		}
		switch p := st.Payload.(type) {
		case automationstep.Branch:
			passed := before()
			for i, path := range p.Paths {
				for _, test := range tests(path.Condition) {
					refusal := messageRefusal{names: "the message test names step", before: "the branch"}
					if why := refusal.problem(passed[test.Step], test.Step, test.Engagement); why != "" {
						return wrong(st, PathField(i, fieldname.Condition), fmt.Sprintf("path %d: %s", i+1, why))
					}
				}
			}
		case automationstep.WaitForEvent:
			m, ok := p.Message()
			if !ok {
				continue
			}
			refusal := messageRefusal{names: "it waits for the message of step", before: "it"}
			if why := refusal.problem(before()[m.Step], m.Step, m.Engagement); why != "" {
				return wrong(st, "", why)
			}
		}
	}
	return nil
}

// messageRefusal is how the refusal of a Step that reads the message of a send Step before it words
// that send Step (names) and the Step itself (before).
type messageRefusal struct {
	names, before string
}

// problem is why the reader cannot read the open or click (e) of the message of the Step named,
// which is sent, one of the Steps before the reader (nil for none of them); "" when it can.
func (r messageRefusal) problem(sent *automationstep.Step, named automationstep.ID, e conditiontree.Engagement) string {
	if sent == nil {
		return fmt.Sprintf("%s %s, which is no send step before %s", r.names, named, r.before)
	}
	ch, sends := sent.Kind().Channel()
	if !sends {
		return fmt.Sprintf("%s %s (%s), which sends no message", r.names, sent.ID, sent.Kind())
	}
	switch e {
	case conditiontree.MessageOpened:
		if ch != channels.Email {
			return fmt.Sprintf("only an email step's message is opened, step %s sends %s", sent.ID, ch)
		}
	case conditiontree.MessageClicked:
	}
	return ""
}

// checkSetField checks a Set field on its own: it names a field, and its value is a literal, a
// clear or a property of the Event the Enrollment began with, of the one a Wait for event arrived on
// or of an HTTP step's response body, the last two of which must name their step (that one
// comes before is AwaitedTests' to check).
func checkSetField(st *automationstep.Step, s automationstep.SetField) error {
	if s.Field == "" {
		return wrong(st, fieldname.Field, "a set field step names the custom field it sets")
	}
	switch s.Value.Kind {
	case ruleaction.Literal, ruleaction.Clear:
	case ruleaction.Property:
		switch s.Value.Source {
		case conditiontree.SourceTrigger:
		case conditiontree.SourceAwaited, conditiontree.SourceHttp:
			if s.Value.Name == "" {
				return wrong(st, validation.Nested(validation.Nested(fieldname.Value, fieldname.Subject), fieldname.Name), "a set field step copying from a wait for event or an http step names it")
			}
		default:
			return wrong(st, validation.Nested(fieldname.Value, fieldname.Subject), "a set field step copies a property of the event the enrollment began with an awaited event or an http step's response")
		}
		if s.Value.Key == "" {
			return wrong(st, validation.Nested(fieldname.Value, fieldname.Key), "a set field step needs the property's key")
		}
	default:
		return wrong(st, validation.Nested(fieldname.Value, fieldname.Kind), fmt.Sprintf("unknown set field value %q", s.Value.Kind))
	}
	return nil
}

// checkOptOut checks a Record opt-out on its own, by the one check a Rule's Action has
// (ruleaction.OptOutMember.Problem, ADR 0277). That an Automation it names is the Workspace's is
// the shell's to check.
func checkOptOut(st *automationstep.Step, s automationstep.OptOut) error {
	if _, why := ruleaction.OptOutMember(s).Problem(); why != "" {
		return wrong(st, "", why)
	}
	return nil
}

// AwaitedReference is the name a test of the awaited Event reads, and the field of its Condition
// naming it.
type AwaitedReference struct {
	Name, Field string
}

// AwaitedTests refuses, naming the Step, a Branch path's or a Wait for event's Condition with a
// test of the awaited Event that names no Wait for event that can come before the Step holding it
// (ADR 0136), by the rule a Branch's test of an earlier message follows (automationstep.Before): a
// later one, the Wait for event itself, one of a path the Enrollment did not take, or none of the
// version, whose test would always fail. So is one that names a Wait for event on an open or a
// click, which keeps no copy for it to test, a Set field that copies from such a Step, and a Branch
// path's test of an HTTP step's response that names no HTTP step that can come before the Branch
// (ADR 0161). awaited gives the tests of the awaited Event a Condition holds, responses the names of
// the HTTP steps its tests of a response read.
func AwaitedTests(steps automationstep.Path, awaited func(conditiontree.Group) []AwaitedReference, responses func(conditiontree.Group) []string) error {
	for _, st := range automationstep.All(steps) {
		switch p := st.Payload.(type) {
		case automationstep.Branch:
			for i, path := range p.Paths {
				at := PathField(i, fieldname.Condition)
				if field, why := awaitedProblem(steps, st.ID, awaited(path.Condition.Group), "the branch"); why != "" {
					return wrong(st, validation.Nested(at, field), fmt.Sprintf("path %d: %s", i+1, why))
				}
				if why := responseProblem(steps, st.ID, responses(path.Condition.Group)); why != "" {
					return wrong(st, at, fmt.Sprintf("path %d: %s", i+1, why))
				}
			}
		case automationstep.SetField:
			if p.Value.Kind != ruleaction.Property {
				continue
			}
			switch p.Value.Source {
			case conditiontree.SourceAwaited:
				if why := awaitedNameProblem(awaitedStepsBefore(steps, st.ID), p.Value.Name, "the awaited event the set field step copies from", "it"); why != "" {
					return wrong(st, "", why)
				}
			case conditiontree.SourceHttp:
				if !httpBefore(steps, st.ID, p.Value.Name) {
					return wrong(st, "", fmt.Sprintf("the set field step copies from %q, which is no http step before it", p.Value.Name))
				}
			case conditiontree.SourceTrigger:
			}
		case automationstep.WaitForEvent:
			cond := p.Condition()
			if cond == nil {
				continue
			}
			if field, why := awaitedProblem(steps, st.ID, awaited(cond.Group), "it"); why != "" {
				at := validation.Nested(fieldname.Awaits, fieldname.Condition)
				return wrong(st, validation.Nested(at, field), "the condition: "+why)
			}
		}
	}
	return nil
}

// awaitedProblem is why the first of the tests of the awaited Event refs that cannot read a copy, at
// the Step at in steps (named before in the refusal), cannot: the name it reads is held by no Wait
// for event that can come before the Step, or by one on an open or a click, which keeps none; ""
// when every test can.
func awaitedProblem(steps automationstep.Path, at automationstep.ID, refs []AwaitedReference, before string) (field, why string) {
	if len(refs) == 0 {
		return "", ""
	}
	keeps := awaitedStepsBefore(steps, at)
	for _, ref := range refs {
		if why := awaitedNameProblem(keeps, ref.Name, "the awaited event test", before); why != "" {
			return ref.Field, why
		}
	}
	return "", ""
}

// awaitedStepsBefore records which earlier waits keep a copy when they arrive.
func awaitedStepsBefore(steps automationstep.Path, at automationstep.ID) map[string]bool {
	keeps := map[string]bool{}
	for _, st := range automationstep.Before(steps, at) {
		if w, ok := st.Payload.(automationstep.WaitForEvent); ok {
			_, onMessage := w.Message()
			keeps[w.Name] = !onMessage
		}
	}
	return keeps
}

// awaitedNameProblem is the refusal of a reference to a wait that cannot supply a copy.
func awaitedNameProblem(keeps map[string]bool, name, what, before string) string {
	onEvent, found := keeps[name]
	switch {
	case !found:
		return fmt.Sprintf("%s names %q, which is no wait for event before %s", what, name, before)
	case !onEvent:
		return fmt.Sprintf("%s names %q, a wait for an open or a click, which keeps no event", what, name)
	}
	return ""
}

// httpBefore reports whether an HTTP step named name can come before the Step at in steps.
func httpBefore(steps automationstep.Path, at automationstep.ID, name string) bool {
	return lo.ContainsBy(automationstep.Before(steps, at), func(st *automationstep.Step) bool {
		h, ok := st.Payload.(automationstep.HTTP)
		return ok && h.Name == name
	})
}

// responseProblem is why the first of the HTTP steps named, whose responses a Condition of the
// Branch at in steps tests, cannot be read: no HTTP step of that name can come before the Branch
// (ADR 0161); "" when every one can.
func responseProblem(steps automationstep.Path, at automationstep.ID, named []string) string {
	for _, name := range named {
		if !httpBefore(steps, at, name) {
			return fmt.Sprintf("the http response test names %q, which is no http step before the branch", name)
		}
	}
	return ""
}
