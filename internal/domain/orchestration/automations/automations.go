// Package automations is the one place an Automation's definition is stored,
// validated and its lifecycle changed (ADR 0016). /site and /api handlers stay thin
// adapters over it. internal/vocabulary/automationstep owns the stored Step format and its reader,
// shared by authoring, live-use checks and execution. The definition (Trigger, exit and goal events and
// steps, each send step with its own Integration, ADR 0081) lives in versions (ADR 0049): an edit
// writes the draft, Publish makes it live (ADR 0065). StepExecution walks the Enrollments through
// their steps (ADR 0112).
package automations

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"entgo.io/ent/dialect/sql"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automation"
	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/ent/automationversion"
	"github.com/getsphericon/sphericon/ent/customfield"
	"github.com/getsphericon/sphericon/ent/onsiteform"
	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/domain/contacts/tags"
	"github.com/getsphericon/sphericon/internal/domain/contacts/topics"
	"github.com/getsphericon/sphericon/internal/domain/content/brandkits"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations/enrollmenttarget"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/liveuse"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/messagesenders"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/notifies"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/versioneddefinition"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/knownhosts"
	"github.com/getsphericon/sphericon/internal/domain/sending/linkclick"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/orchestrationevents"
	"github.com/getsphericon/sphericon/internal/kernel/bounds/automationversionbounds"
	"github.com/getsphericon/sphericon/internal/kernel/emailrender"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/jsonvalue"
	"github.com/getsphericon/sphericon/internal/kernel/optional"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/datetrigger"
	"github.com/getsphericon/sphericon/internal/vocabulary/eventmatcher"
	"github.com/getsphericon/sphericon/internal/vocabulary/fieldpath"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
	"github.com/getsphericon/sphericon/libs/calendar/localcalendar"
	"github.com/getsphericon/sphericon/libs/email-editor/emailblocks"
)

// Domain errors. Callers match with errors.Is.
var (
	// ErrNotFound: no such Automation in this Workspace.
	ErrNotFound = validation.NotFound("automations: automation not found", i18n.ErrorsAutomationNotFound)
	// ErrArchived: the Automation is archived, and an archived Automation is read-only until it is
	// unarchived (ADR 0100): no edit, Publish, Revert or Deactivate.
	ErrArchived = validation.Conflict("automations: automation is archived", i18n.ErrorsAutomationArchived).Coded(validation.CodeArchived)
	// ErrEnrollmentNotFound: no such Enrollment of the Automation in this Workspace.
	ErrEnrollmentNotFound = validation.NotFound("automations: enrollment not found", i18n.ErrorsEnrollmentNotFound)
	// ErrInvalidStep: a step has an unknown type, a negative wait, or a tag step
	// without a tag name, an email step whose content cannot render, or an SMS step whose text
	// takes more segments than the provider sends.
	ErrInvalidStep = validation.Refuse("automations: invalid step", i18n.ErrorsAutomationStepInvalid)
	// ErrInvalidTrigger: the trigger is an infrastructure Event (a send or a delivery notice)
	// that no Automation may start from (ADR 0053).
	ErrInvalidTrigger = validation.Refuse("automations: invalid trigger", i18n.ErrorsAutomationTriggerInvalid)
	// ErrInvalidExitEvent: an exit event's action is empty or an infrastructure Event, or its filter
	// does not read as an Event filter or names a Tag or Custom field the Workspace lacks.
	ErrInvalidExitEvent = validation.Refuse("automations: invalid exit event", i18n.ErrorsAutomationExitEventInvalid)
	// ErrInvalidGoalEvent: the goal event's action is empty or an infrastructure Event, or its filter
	// does not read as an Event filter or names a Tag or Custom field the Workspace lacks.
	ErrInvalidGoalEvent = validation.Refuse("automations: invalid goal event", i18n.ErrorsAutomationGoalEventInvalid)
	// ErrIntegrationNotFound: the Integration does not exist in this Workspace or is archived.
	ErrIntegrationNotFound = validation.Refuse("automations: integration not found", i18n.ErrorsAutomationIntegrationNotFound)

	// ErrNothingToPublish: the Automation has neither a draft nor a live version.
	ErrNothingToPublish = validation.Conflict("automations: nothing to publish", i18n.ErrorsAutomationNothingToPublish)
	// ErrNothingToRevert: the Automation has no draft above a live version. A never-published
	// Automation's draft is its whole definition, so it is not reverted either.
	ErrNothingToRevert = validation.Conflict("automations: nothing to revert", i18n.ErrorsAutomationNothingToRevert)
	// ErrRevisionChanged is an edit, Publish or Revert made on a revision the Automation has moved past
	// (ADR 0119): someone changed it since the editor read it. Nothing is written.
	ErrRevisionChanged = validation.Conflict("automations: automation changed since it was read", i18n.ErrorsAutomationRevisionChanged).Coded(validation.CodeRevisionChanged)
	// ErrUnknownSender: an event filter of an Automation names a Broadcast or an Automation the Workspace
	// does not have (ADR 0153), an unknown reference. The message names the test's path and the id.
	ErrUnknownSender = validation.InvalidReference("automations: unknown sender", i18n.ErrorsAutomationSenderUnknown)

	// ErrNoVersion: the Automation has no live version: it was never published, so nobody can
	// be enrolled in it.
	ErrNoVersion = validation.Conflict("automations: automation has no live version", i18n.ErrorsAutomationNoVersion)
	// ErrInactive: the Automation a Rule enrolls into is inactive or archived by the time the
	// Enrollment is made, so it enrolls nobody (StepExecution.EnrollOnRule).
	ErrInactive = validation.Conflict("automations: automation is not active", i18n.ErrorsAutomationInactive)
	// ErrDateTriggerEnrolledInto: a version with a date Trigger cannot go live while an active Rule
	// or Automation enrolls into the Automation (ADR 0126). The message names them.
	ErrDateTriggerEnrolledInto = validation.Conflict("automations: a rule enrolls into the automation", i18n.ErrorsAutomationDateTriggerEnrolledInto)
	// ErrUnverifiedFrom: a send step sends from a From on no verified Sending domain, its
	// Integration's (ADR 0233). A Publish is refused with it; the message names the Integration and
	// its From, and the console links to Domains.
	ErrUnverifiedFrom = validation.Conflict("automations: a send step sends from an unverified from", i18n.ErrorsUnverifiedFrom).Coded(validation.CodeUnverifiedFrom)

	// errEventWithoutTime: an Event handed to OnEvent without when it occurred.
	errEventWithoutTime = errors.New("automations: the Event has no occurred_at")

	// errFiringOfAnotherContact: a skipped entry names a Firing that belongs to another Contact than
	// the entry's (ADR 0250), a caller's bug.
	errFiringOfAnotherContact = errors.New("automations: the Firing belongs to another Contact than the skipped entry's")
)

// StoredSteps are the steps as a version stores them, each payload in its stored form
// (automationstep.Payload.Stored).
func StoredSteps(p automationstep.Path) automationstep.Path {
	return automationstep.Rewrite(p, func(_ int, st *automationstep.Step) automationstep.Step {
		return automationstep.Step{ID: st.ID, Payload: st.Payload.Stored()}
	})
}

// refuse is ErrInvalidStep naming the Step by its id and kind (ADR 0122), and why. The save places
// it at the Step's location in the request (placeStep), where it says why alone.
func refuse(st *automationstep.Step, why string) error { return refuseAt(st, "", why) }

// refuseAt is refuse for a rule about one field of the Step: the refusal is reported against that
// field (`seconds`, `paths[1].weight`) below the Step's location in the request, where a client
// shows it under the field's input.
func refuseAt(st *automationstep.Step, at, why string) error {
	return &stepRefusalError{step: st.ID, detail: fmt.Sprintf("step %s (%s): %s", st.ID, st.Kind(), why), why: why, at: at}
}

// pathField is the field of the Step the key of its i-th path is, `paths[1].weight`.
func pathField(i int, key string) string {
	return validation.Nested(fieldpath.Index(fieldname.Paths, i), key)
}

// stepRefusalError is ErrInvalidStep of one Step, which its detail names by its id and kind, reported
// against the request field at the Step's location once the save placed it ("" before). A bound of
// the contract a part of the Step breaks is the kernel's refusal instead (bound, refuseStep), in its
// one form, reported against the part's field within the Step's (boundAt).
type stepRefusalError struct {
	step  automationstep.ID
	field string
	// at is the field of the Step the refusal is about, "" for the Step as a whole.
	at     string
	detail string
	// why is the detail without the Step's name: what a refusal placed at the Step says, beside the
	// Step it is shown with.
	why     string
	bound   *validation.RefusalError
	boundAt string
	// content is the refusal of an email step's content (refuseContent): every reason under its
	// path in the Step, each named as the Step's.
	content *validation.FieldsError
}

// Error names the Step by its id and kind wherever the refusal is placed, for the logs.
func (e *stepRefusalError) Error() string {
	if e.content == nil && e.bound == nil {
		return ErrInvalidStep.With(e.detail).Error()
	}
	return e.refusal().Error()
}

// Unwrap is the refusal, and ErrInvalidStep for the refusal of a step's content, which is the
// fields the content refused.
func (e *stepRefusalError) Unwrap() []error {
	if e.content != nil {
		return []error{e.refusal(), ErrInvalidStep}
	}
	return []error{e.refusal()}
}

func (e *stepRefusalError) refusal() error {
	switch {
	case e.content != nil:
		return e.contentRefusal()
	case e.bound != nil && e.field == "":
		return e.bound
	case e.bound != nil:
		return e.bound.On(validation.Nested(e.field, e.boundAt))
	case e.field == "":
		return ErrInvalidStep.With(e.detail)
	}
	field := e.field
	if e.at != "" {
		field = validation.Nested(field, e.at)
	}
	return ErrInvalidStep.Reason(field, e.why, validation.Message(ErrInvalidStep.With(e.detail)))
}

// contentRefusal is the refusal of the step's content, each field at its path within the Step's
// location in the request, where it says its reason alone; unplaced, each reason after the Step's
// name.
func (e *stepRefusalError) contentRefusal() *validation.FieldsError {
	named := &validation.FieldsError{}
	for _, f := range e.content.Fields {
		named.Add(f.Name, f.Label, lo.Map(f.Messages, func(reason string, _ int) string { return e.detail + ": " + reason })...)
	}
	if e.field == "" {
		return named
	}
	placed := e.content.Under(e.field)
	placed.Summary = named.Detail()
	return placed
}

// refuseContent is the refusal of an email step's content (emailrender.Build): every field it
// refused, at its path in the Step (`doc[0].props.level`, `style.accentColor`), each reason naming
// the Step by its id and kind.
func refuseContent(st *automationstep.Step, refused *validation.FieldsError) error {
	return &stepRefusalError{step: st.ID, detail: fmt.Sprintf("step %s (%s)", st.ID, st.Kind()), content: refused}
}

// stepsField is the json name of the request field that writes a version's steps.
const stepsField = fieldname.Steps

// boundRefusal is the bound of the contract the kernel refused in err (validation.Range, Pattern),
// reported against the field it checked, which a save places under the request field of the part
// that holds it.
func boundRefusal(err error) (*validation.RefusalError, bool) {
	refused, ok := errors.AsType[*validation.RefusalError](err)
	return refused, ok && refused.Field() != ""
}

// refusePart refuses a part of the Step st for err: a bound of the contract in the kernel's form,
// under the field of the Step that holds the part (within, "" for the Step's own fields), or else
// ErrInvalidStep naming the Step and why.
func refusePart(st *automationstep.Step, within string, err error) error {
	bound, ok := boundRefusal(err)
	if !ok {
		return refuse(st, validation.Message(err))
	}
	at := bound.Field()
	if within != "" {
		at = validation.Nested(within, at)
	}
	return &stepRefusalError{step: st.ID, bound: bound, boundAt: at}
}

// placeStep places a refusal of one of the steps a save writes at the Step's location in the
// request (`steps.steps[1]`), where a client shows it beside the Step; any other error is as it is.
func placeStep(err error, steps automationstep.Path) error {
	refused, ok := errors.AsType[*stepRefusalError](err)
	if !ok {
		return err
	}
	at, ok := automationstep.Locations(steps)[refused.step]
	if !ok {
		return err
	}
	placed := *refused
	placed.field = validation.Nested(stepsField, at)
	return &placed
}

// MaxStepsPerVersion bounds a version's tree (ADR 0122, ADR 0124): its Steps over all paths. The
// paths of one fork are the contract's (automationversionbounds.BranchPaths, automationversionbounds.SplitPaths); nesting has no bound
// of its own.
const MaxStepsPerVersion = 100

// validate checks each step on its own, at any depth of the tree, and the tree's bounds; the steps
// carry their ids (identify). linkLength is the length of the Workspace's short tracked links, what
// an SMS step's links count as.
func validate(steps automationstep.Path, linkLength int) error {
	for pos, st := range automationstep.All(steps) {
		if pos >= MaxStepsPerVersion {
			return refuse(st, fmt.Sprintf("a version has at most %d steps over all its paths", MaxStepsPerVersion))
		}
		if err := validateStep(st, linkLength); err != nil {
			return err
		}
	}
	return nil
}

// validateStep checks the Step st on its own, by its kind; linkLength is as validate's.
func validateStep(st *automationstep.Step, linkLength int) error {
	switch s := st.Payload.(type) {
	case automationstep.Email, automationstep.Telegram, automationstep.SMS:
		// A send step's message is held to its content's own rules (ADR 0078), as a Broadcast's
		// is; that it has something to send is Publish's to check (CheckWritten).
		content, err := SendStep{Step: *st}.Content()
		if err != nil {
			return err
		}
		if parts := outboundmessages.Parts(content.Check(linkLength)); len(parts) > 0 {
			return refusePart(st, "", parts[0].Err)
		}
	case automationstep.HTTP:
		if err := validateStepName(st, s.Name); err != nil {
			return err
		}
	case automationstep.Wait:
		if s.Seconds < automationversionbounds.WaitSecondsMin {
			return refuseAt(st, fieldname.Seconds, fmt.Sprintf("a wait lasts at least %d seconds", automationversionbounds.WaitSecondsMin))
		}
	case automationstep.WaitUntil:
		if err := checkUntil(s.Until); err != nil {
			return refusePart(st, fieldname.Until, err)
		}
	case automationstep.Tagging:
		if utf8.RuneCountInString(strings.TrimSpace(s.TagName())) < automationversionbounds.TagStepTagMinLength {
			return refuseAt(st, fieldname.Tag, "a tag step needs a tag name")
		}
	case automationstep.Enroll:
		if s.AutomationID < 1 {
			return refuseAt(st, fieldname.AutomationID, "an enroll step names the automation to enroll in")
		}
	case automationstep.SetField:
		if err := validateSetField(st, s); err != nil {
			return err
		}
	case automationstep.Notify:
		// Its Members and text are checked against the Workspace (checkEffects).
	case automationstep.OptOut:
		if err := validateOptOut(st, s); err != nil {
			return err
		}
	case automationstep.End:
	case automationstep.Branch:
		if err := validateBranch(st, s); err != nil {
			return err
		}
	case automationstep.Split:
		if err := validateSplit(st, s); err != nil {
			return err
		}
	case automationstep.WaitForEvent:
		if err := validateWaitForEvent(st, s); err != nil {
			return err
		}
	default:
		return refuse(st, "the step has no known kind")
	}
	return nil
}

// checkUntil refuses a Wait until's moment out of its bounds (decision 6 of #1613): a malformed
// local time, an unknown or a repeated weekday, each named; and a date the date Trigger's rules
// that need no catalogue refuse (dateProblem). Whether its Custom field is in the catalogue is
// checkDateFields'.
func checkUntil(u automationstep.Until) error {
	switch u := u.(type) {
	case automationstep.TimeOfDay:
		_, err := validation.ParseTimeOfDay(u.LocalTime, u.Weekdays)
		return err
	case automationstep.OnDate:
		return dateProblem(u.Date)
	case nil:
		return errors.New("a wait until needs the moment it waits for")
	}
	return nil
}

// dateProblem is why the date a date Trigger or a Wait until names cannot be stored (ADR 0126), by
// the rules that need no catalogue: its schedule out of the calendar's bounds
// (validation.ParseSchedule, a bound of the contract in the kernel's form), a field of no known
// kind or a Custom field without a key, and `once` on the birthday, which is always past (decision
// 5 of #1613). Nil when it can.
func dateProblem(d datetrigger.Date) error {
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

// validateBranch checks the shape of a Branch (ADR 0124): the contract's count of listed paths
// besides otherwise (automationversionbounds.BranchPaths), and a Condition that tests something on each path.
// Whether each Condition names what the Workspace holds is checkBranches'.
func validateBranch(st *automationstep.Step, b automationstep.Branch) error {
	if n := len(b.Paths); n < automationversionbounds.BranchPathsMinItems || n > automationversionbounds.BranchPathsMaxItems {
		return refuse(st, fmt.Sprintf("a branch has %d to %d paths besides otherwise, this one has %d",
			automationversionbounds.BranchPathsMinItems, automationversionbounds.BranchPathsMaxItems, n))
	}
	for i, p := range b.Paths {
		if !p.Condition.Tests() {
			return refuseAt(st, pathField(i, fieldname.Condition), fmt.Sprintf("path %d has no condition", i+1))
		}
	}
	return nil
}

// NeedsUnknownPath reports whether a Branch whose listed paths hold these Conditions needs an
// unknown path (ADR 0124): it does when one of them can be unknown for a Contact
// (condition.CanBeUnknown: an engagement count, ADR 0123, or a test of the Enrollment's own message,
// ADR 0122). Publish arms a Branch by it, and the editor asks it of the Conditions being edited.
func NeedsUnknownPath(conditions []conditiontree.Branch) bool {
	return slices.ContainsFunc(conditions, func(c conditiontree.Branch) bool { return condition.CanBeUnknown(c.Group) })
}

// checkUnknownPaths refuses, naming it, a Branch of the tree whose Conditions can be unknown for a
// Contact (NeedsUnknownPath) and that has no unknown path, and
// a Branch whose Conditions cannot be unknown and that has one (ADR 0124); and a Wait for event on
// an open or a click without its unknown path. A save keeps either, so the author can build the
// Step up; Publish arms it.
func checkUnknownPaths(steps automationstep.Path) error {
	for _, st := range automationstep.All(steps) {
		if w, ok := st.Payload.(automationstep.WaitForEvent); ok {
			if _, onMessage := w.Message(); onMessage && w.Unknown == nil {
				return refuse(st, "a wait for an open or a click needs an unknown path, taken when the app cannot know whether one happened")
			}
			continue
		}
		b, ok := st.Payload.(automationstep.Branch)
		if !ok {
			continue
		}
		needs := NeedsUnknownPath(b.Conditions())
		switch {
		case needs && b.Unknown == nil:
			return refuse(st, "a branch whose conditions count an open or a click, or test a message of the enrollment, needs an unknown path, taken when one is unknown for the contact")
		case !needs && b.Unknown != nil:
			return refuse(st, "a branch whose conditions count no open or click and test no message of the enrollment is never unknown, so it takes no unknown path")
		}
	}
	return nil
}

// checkStepMessages refuses, naming the Branch and its path, a test of the Enrollment's own message
// (ADR 0122), and, naming it, a Wait for event on an open or a click (ADR 0124), that names a Step
// which is not a send Step that can come before the Branch or the wait (automationstep.Before):
// one after it, in its own paths, in another path of a fork it stands in, or one the version does
// not hold, so a send Step either names cannot be removed; and either of an open of a message that
// is no email, the one Channel whose opens are tracked. A click is tracked on every Channel. The
// steps carry their ids (identify).
func checkStepMessages(steps automationstep.Path) error {
	for _, st := range automationstep.All(steps) {
		before := func() map[automationstep.ID]*automationstep.Step {
			passed := automationstep.Before(steps, st.ID)
			return lo.KeyBy(passed, func(s *automationstep.Step) automationstep.ID { return s.ID })
		}
		switch p := st.Payload.(type) {
		case automationstep.Branch:
			passed := before()
			for i, path := range p.Paths {
				for _, test := range condition.StepMessageTests(path.Condition.Group) {
					refusal := messageRefusal{names: "the message test names step", before: "the branch"}
					if why := refusal.problem(passed[test.Step], test.Step, test.Engagement); why != "" {
						return refuseAt(st, pathField(i, fieldname.Condition), fmt.Sprintf("path %d: %s", i+1, why))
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
				return refuse(st, why)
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

// identify gives the path and each step without an id one, keeping the ids sent; a malformed id
// or one used twice in the version refuses the save, naming the Step or the path (ADR 0122).
func identify(steps automationstep.Path) (automationstep.Path, error) {
	out, err := automationstep.Identify(steps, automationstep.NewID)
	if bad, ok := errors.AsType[*automationstep.BadIDError](err); ok {
		return automationstep.Path{}, ErrInvalidStep.With(bad.Detail)
	}
	return out, err
}

// checkEnds refuses a Step that follows an End in its path, naming it by its id and kind: an End
// finishes its path (ADR 0124), so the Step would never run. The steps carry their ids (identify).
func checkEnds(steps automationstep.Path) error {
	if st, after := automationstep.AfterEnd(steps); after {
		return refuse(st, "it comes after an end step, which finishes its path")
	}
	return nil
}

// SendStep is a send step of a version: the Step, named by its id, and what it sends through.
type SendStep struct {
	Step automationstep.Step
}

// Channel is the Channel the step sends on.
func (s SendStep) Channel() channels.Channel {
	ch, _ := s.Step.Kind().Channel()
	return ch
}

// Content is the step's Message content, its Channel's own shape (ADR 0078). A new send step kind
// adds its case here beside Kind.Channel.
func (s SendStep) Content() (outboundmessages.Content, error) {
	switch p := s.Step.Payload.(type) {
	case automationstep.Email:
		return outboundmessages.EmailContent{Subject: p.Subject, Body: p.Body}, nil
	case automationstep.Telegram:
		return outboundmessages.TelegramContent{
			Text: p.Text, ImageURL: p.ImageURL, Buttons: p.Buttons,
			NoLinkPreview:     p.LinkPreview != nil && !*p.LinkPreview,
			UnsubscribeButton: p.UnsubscribeButton,
		}, nil
	case automationstep.SMS:
		return outboundmessages.SMSContent{Text: p.Text, NoLinkTracking: !p.TracksLinks()}, nil
	default:
		return nil, fmt.Errorf("automations: step type %q has no message content", s.Step.Kind())
	}
}

// sendSteps are the send steps of the version, in step order.
func sendSteps(v *ent.AutomationVersion) []SendStep {
	var out []SendStep
	for _, st := range automationstep.All(v.Steps) {
		if _, sends := st.Kind().Channel(); sends {
			out = append(out, SendStep{Step: *st})
		}
	}
	return out
}

// Module is the automations module.
type Module struct {
	cipher *secrets.Cipher
	bus    *events.Bus
	// kits gives the style an email step written without one takes (build).
	kits     *brandkits.Module
	out      *outboundmessages.Module
	clicks   *linkclick.Module
	rules    *rules.Module
	revenues *orders.Revenues
	// tags and people read the Tag and Custom field catalogues an Event filter names (checkNamed).
	tags   *tags.Module
	people *contacts.Module
	// topics reads the Topic an Automation is given (checkAssignable).
	topics *topics.Module
	// notify checks a Notify step's Members and text and whether the Instance can mail it (checkEffects).
	notify *notifies.Module
	// conditions checks a Branch path's Condition (checkBranches).
	conditions *condition.Module
	// senders answers for the Broadcasts and Automations an Event filter or a Branch path's event
	// test names (checkNamed, checkBranches).
	senders *messagesenders.Module
	// hosts confirms the hosts a Publish approves, and marks those of a review new (ADR 0132).
	hosts *knownhosts.Module
	life  *versioneddefinition.Lifecycle[ent.Automation, ent.AutomationVersion, edit, definition]
	// now is the Instance clock a report's period ends by, an activation is dated by and an
	// Enrollment's exit is.
	now func() time.Time
}

// New builds the automations module. It holds no client: every call takes the
// Workspace's scoped client (ADR 0017). The cipher seals an HTTP step's secrets; the bus
// opens the transaction of each move of the definition (internal/domain/orchestration/versioneddefinition)
// and records an Enrollment's exit in the transaction Exit is given; out is Outbound send, whose Send route Publish asks whether the
// Automation's email steps can send; clicks counts the Link clicks of its report; enrollers reads
// the Rules that enroll Contacts in an Automation, which hold it against its Archive; people is the
// contacts module, whose Custom field catalogue an Event filter or a Set field names; notify is the
// Notify a Notify step is checked by; hosts is the Known hosts a
// Publish confirms and a review reads (ADR 0132); revenues reads what its Automations earned; now
// is the Instance clock.
func New(cipher *secrets.Cipher, bus *events.Bus, out *outboundmessages.Module, clicks *linkclick.Module, enrollers *rules.Module, people *contacts.Module, notify *notifies.Module, hosts *knownhosts.Module, revenues *orders.Revenues, now func() time.Time) *Module {
	m := &Module{cipher: cipher, bus: bus, kits: brandkits.New(), out: out, clicks: clicks, rules: enrollers, people: people, notify: notify, now: now,
		revenues: revenues, tags: tags.New(), topics: topics.New(now), conditions: condition.New(now), senders: messagesenders.New(),
		hosts: hosts}
	m.life = versioneddefinition.New(bus, versioned{m: m}, approvalOf(m), versioneddefinition.Errors{
		NotFound:         ErrNotFound,
		Archived:         ErrArchived,
		NothingToPublish: ErrNothingToPublish,
		NothingToRevert:  ErrNothingToRevert,
		RevisionChanged:  ErrRevisionChanged,
	}, now)
	return m
}

// dateFieldProblem says why the Workspace's catalogue cannot hold the date d names: a Custom
// field it lacks, or holds with another type than datetime, whose date would never come. Empty
// when it can, and for the birthday, which every Contact has.
func (m *Module) dateFieldProblem(ctx context.Context, s *ent.Scoped, d datetrigger.Date) (string, error) {
	if d.Field.Kind != datetrigger.CustomField {
		return "", nil
	}
	field, err := m.people.CustomFieldByKey(ctx, s, d.Field.Key)
	if err != nil {
		return "", err
	}
	if field == nil {
		return fmt.Sprintf("the Workspace has no Custom field %q", d.Field.Key), nil
	}
	if field.Type != customfield.TypeDatetime {
		return fmt.Sprintf("the Custom field %q is a %s, not a datetime", d.Field.Key, field.Type), nil
	}
	return "", nil
}

// checkDateFields refuses a Wait until on a date whose Custom field the Workspace's catalogue cannot
// hold (dateFieldProblem), naming the Step.
func (m *Module) checkDateFields(ctx context.Context, s *ent.Scoped, steps automationstep.Path) error {
	for st, d := range automationstep.OnDates(steps) {
		problem, err := m.dateFieldProblem(ctx, s, d.Date)
		if err != nil {
			return err
		}
		if problem != "" {
			return refuseAt(st, validation.Nested(fieldname.Until, fieldname.Field), problem)
		}
	}
	return nil
}

// build renders every email step's content to its body, in the same save (emailrender.Build, ADR
// 0218). A step written without a style keeps the one the step stored holds (stored, the steps of
// the version the save is laid over), as a Template or a Broadcast keeps its own; a new step takes
// the Workspace's Brand kit's, which it stores. An invalid document, style or preview text refuses
// the whole save, naming the step by its id and kind with every reason. A step with no document has
// nothing written, and an empty body. The steps carry their ids (identify).
func (m *Module) build(ctx context.Context, s *ent.Scoped, steps, stored automationstep.Path) (automationstep.Path, error) {
	held := map[automationstep.ID]*emailblocks.Style{}
	for _, st := range automationstep.All(stored) {
		if e, ok := st.Payload.(automationstep.Email); ok {
			held[st.ID] = e.Style
		}
	}
	// The Brand kit is read once, and only when a step takes its style.
	kitStyle := sync.OnceValues(func() (emailblocks.Style, error) { return m.kits.StyleOr(ctx, s, nil) })
	return automationstep.Map(steps, func(_ int, st *automationstep.Step) (automationstep.Step, error) {
		if sp, isSplit := st.Payload.(automationstep.Split); isSplit && sp.ConversionWindowDays == 0 {
			// A Split saved with no Conversion window gets the contract's default (ADR 0192): the module
			// applies it, so every driver that leaves it out meets it once.
			sp.ConversionWindowDays = automationversionbounds.SplitConversionWindowDefault
			return automationstep.Step{ID: st.ID, Payload: sp}, nil
		}
		e, ok := st.Payload.(automationstep.Email)
		if !ok {
			return *st, nil
		}
		var style emailblocks.Style
		if own := lo.CoalesceOrEmpty(e.Style, held[st.ID]); own != nil {
			style = *own
		} else {
			var err error
			if style, err = kitStyle(); err != nil {
				return automationstep.Step{}, err
			}
		}
		e.Style = &style
		body, err := emailrender.Build(emailrender.Written{Subject: &e.Subject, PreviewText: e.PreviewText, Style: style, Doc: e.Doc})
		if refused, ok := errors.AsType[*validation.FieldsError](err); ok {
			return automationstep.Step{}, refuseContent(st, refused)
		}
		switch {
		case errors.Is(err, emailrender.ErrInvalidContent):
			return automationstep.Step{}, refuse(st, validation.Message(err))
		case err != nil:
			return automationstep.Step{}, err
		}
		e.Body = body
		return automationstep.Step{ID: st.ID, Payload: e}, nil
	})
}

// validateSplit checks the shape of a Split (ADR 0124): the contract's count of paths
// (automationversionbounds.SplitPaths), its Conversion window (automationversionbounds.SplitConversionWindow, ADR 0192) and least
// weight (automationversionbounds.SplitWeight), and the weights summing to 100.
func validateSplit(st *automationstep.Step, sp automationstep.Split) error {
	if n := len(sp.Paths); n < automationversionbounds.SplitPathsMinItems || n > automationversionbounds.SplitPathsMaxItems {
		return refuse(st, fmt.Sprintf("a split has %d to %d paths, this one has %d", automationversionbounds.SplitPathsMinItems, automationversionbounds.SplitPathsMaxItems, n))
	}
	if d := sp.ConversionWindowDays; d < automationversionbounds.SplitConversionWindowMin || d > automationversionbounds.SplitConversionWindowMax {
		return refuseAt(st, fieldname.ConversionWindowDays, fmt.Sprintf("the conversion window is %d days, and a split's is %d to %d", d, automationversionbounds.SplitConversionWindowMin, automationversionbounds.SplitConversionWindowMax))
	}
	sum := 0
	for i, p := range sp.Paths {
		if p.Weight < automationversionbounds.SplitWeightMin {
			return refuseAt(st, pathField(i, fieldname.Weight), fmt.Sprintf("path %d: a weight is at least %d, this one is %d", i+1, automationversionbounds.SplitWeightMin, p.Weight))
		}
		sum += p.Weight
	}
	if sum != splitWhole {
		return refuse(st, fmt.Sprintf("the weights of a split sum to %d, these sum to %d", splitWhole, sum))
	}
	return nil
}

// splitWhole is what a Split's weights sum to: each is a percentage of the Contacts that reach it.
const splitWhole = 100

// checkBranches checks the Condition of each path of each Branch of the tree as a Rule's is
// checked (condition.Module.CheckBranch), bounded as a Rule's: it reads as a Branch path's tree,
// and names only the Custom fields the Workspace holds, by tests their types take. A refusal names
// the Branch and the path. A Condition whose event test's filter names a Broadcast or an Automation
// the Workspace does not have (messagesenders) is ErrUnknownSender (ADR 0153).
func (m *Module) checkBranches(ctx context.Context, s *ent.Scoped, steps automationstep.Path) error {
	for _, st := range automationstep.All(steps) {
		b, ok := st.Payload.(automationstep.Branch)
		if !ok {
			continue
		}
		for i, p := range b.Paths {
			at := fmt.Sprintf("path %d: ", i+1)
			check := func() error { return m.conditions.CheckBranch(ctx, s, p.Condition) }
			refusal := func(why string) error { return refuseAt(st, pathField(i, fieldname.Condition), why) }
			if err := m.checkCondition(ctx, s, st, p.Condition.Group, check, refusal, at, at); err != nil {
				return err
			}
		}
	}
	return nil
}

// checkCondition checks the Condition g of the Step st with check, the condition module's check
// of its place, bounded as a Rule's (rules.MaxConditionNodes). A refusal of its size starts with
// sizeAt, any other with at, both worded by refusal; one of a Broadcast or Automation the Workspace
// does not have (messagesenders) is ErrUnknownSender (ADR 0153).
func (m *Module) checkCondition(ctx context.Context, s *ent.Scoped, st *automationstep.Step, g conditiontree.Group, check func() error, refusal func(why string) error, sizeAt, at string) error {
	if size := g.Size(); size > rules.MaxConditionNodes {
		return refusal(fmt.Sprintf("%sa condition has at most %d groups and tests, this one has %d", sizeAt, rules.MaxConditionNodes, size))
	}
	err := check()
	if errors.Is(err, condition.ErrInvalid) {
		return refusal(at + err.Error())
	}
	if err != nil {
		return err
	}
	unknown, err := m.senders.Unknown(ctx, s, condition.NamedSenders(g))
	if err != nil {
		return err
	}
	if unknown != nil {
		return ErrUnknownSender.With(fmt.Sprintf("step %s (%s): %s%s", st.ID, st.Kind(), at, unknown.Missing()))
	}
	return nil
}

// validateSelection checks the structural choice independently of its property filter.
func validateSelection(m eventmatcher.Matcher, use systemevent.Use) (field, problem string) {
	if m.Action == "" {
		return fieldname.Action, "the event is empty"
	}
	if m.Selection().Valid(use) && !(use == systemevent.UseStart && m.Action == systemevent.MessageUndelivered && len(m.Channels) == 0) {
		return "", ""
	}
	// The selection is refused: what follows names the field and the reason.
	capability, system := systemevent.ForAction(m.Action)
	switch m.Kind {
	case "", eventmatcher.SelectionSystem:
		if system {
			if use == systemevent.UseStart && m.Action == systemevent.MessageUndelivered && len(m.Channels) == 0 {
				return fieldname.Channels, "select SMS for a delivery Trigger"
			}
			if !capability.Allows(use, m.Channels) {
				if len(m.Channels) > 0 || slices.ContainsFunc(capability.ApplicableChannels(), func(channel channels.Channel) bool {
					return capability.Allows(use, []channels.Channel{channel})
				}) {
					return fieldname.Channels, "the selected Channels do not all allow this action"
				}
				return fieldname.Action, "this System action does not permit this Automation use"
			}
			return "", ""
		}
		if m.Kind == eventmatcher.SelectionSystem {
			return fieldname.Action, "the System action is unknown"
		}
	case eventmatcher.SelectionInstanceActivity:
		if !systemevent.IsInstanceActivity(m.Action) {
			return fieldname.Action, "the Instance activity action is unknown"
		}
		if len(m.Channels) > 0 {
			return fieldname.Channels, "an Instance activity action takes no Channels"
		}
		return "", ""
	case eventmatcher.SelectionCustomer:
	default:
		return fieldname.Kind, "choose a System or customer action"
	}
	if m.Kind == "" && systemevent.IsInstanceActivity(m.Action) {
		return "", ""
	}
	if systemevent.ReservedAction(m.Action) {
		return fieldname.Action, "the event name belongs to the system"
	}
	if len(m.Channels) > 0 {
		return fieldname.Channels, "a customer action takes no Channels"
	}
	return "", ""
}

func validateStartMatcher(m eventmatcher.Matcher) error {
	return validateMatcher(m, systemevent.UseStart, fieldname.Trigger, ErrInvalidTrigger)
}

func validateMatcher(m eventmatcher.Matcher, use systemevent.Use, at string, refusal *validation.RefusalError) error {
	if field, problem := validateSelection(m, use); problem != "" {
		return refusal.Reason(validation.Nested(validation.Nested(at, fieldname.Selection), field), problem, "")
	}
	if m.Filter == nil {
		return nil
	}
	at = validation.Nested(at, fieldname.Filter)
	if size := m.Filter.Size(); size > rules.MaxConditionNodes {
		return refusal.Reason(at, fmt.Sprintf("a filter has at most %d groups and tests, this one has %d", rules.MaxConditionNodes, size), "")
	}
	_, err := compileSelectedFilter(m, *m.Filter)
	if fields, ok := errors.AsType[*validation.FieldsError](err); ok {
		return errors.Join(fields.Under(at), refusal)
	}
	if err != nil {
		return refusal.Reason(at, "the filter: "+err.Error(), "")
	}
	return nil
}

// validateEvents checks each Event matcher of the definition: its Trigger, its
// exit events and its goal event. They may share an action (ADR 0133): an Enrollment's triggering
// Event never ends it, and an Event matching the goal and an exit reaches the goal.
func validateEvents(def definition) error {
	switch t := def.trigger.(type) {
	case EventTrigger:
		if err := validateStartMatcher(t.Matcher); err != nil {
			return err
		}
	case DateTrigger, SegmentTrigger:
	}
	for i, e := range def.exits {
		if e.CoversAutomationEmail && e.Action != systemevent.EmailUnsubscribed {
			return ErrInvalidExitEvent.Reason(validation.Nested(fieldpath.Index(fieldname.ExitEvents, i), fieldname.CoversAutomationEmail),
				"only email.unsubscribed can be limited to opt-outs that cover this automation's email", "")
		}
		if err := validateMatcher(e, systemevent.UseExit, fieldpath.Index(fieldname.ExitEvents, i), ErrInvalidExitEvent); err != nil {
			return err
		}
	}
	if def.goal == nil {
		return nil
	}
	return validateMatcher(*def.goal, systemevent.UseGoal, fieldname.GoalEvent, ErrInvalidGoalEvent)
}

// refuseFilter is the refusal, worded by base, of the filter of the Event matcher at the request
// field at (`trigger`, `exitEvents[1]`, `goalEvent`): what checkNamed words.
func refuseFilter(base *validation.RefusalError, at string) func(why string) error {
	return func(why string) error { return base.Reason(validation.Nested(at, fieldname.Filter), why, "") }
}

// Trigger enrolls a Contact through an Event, a date occurrence, or observed Segment entry.
// A type switch that misses a kind fails gochecksumtype.
//
//sumtype:decl
type Trigger interface {
	trigger()
}

// EventTrigger enrolls a Contact on each Event the matcher matches.
type EventTrigger struct {
	Matcher eventmatcher.Matcher
}

// DateTrigger enrolls a Contact on each occurrence of a date it holds.
type DateTrigger struct {
	Date datetrigger.Date
}

func (EventTrigger) trigger()   {}
func (DateTrigger) trigger()    {}
func (SegmentTrigger) trigger() {}

// normalizeTrigger turns a Trigger into its stored form: an Event matcher's action trimmed, and a
// date's Custom field key.
func normalizeTrigger(t Trigger) Trigger {
	switch t := t.(type) {
	case EventTrigger:
		return EventTrigger{Matcher: normalizeMatcher(t.Matcher)}
	case DateTrigger:
		t.Date.Field.Key = strings.TrimSpace(t.Date.Field.Key)
		return t
	case SegmentTrigger:
		return t
	}
	return t
}

// sameTrigger reports whether two Triggers enroll alike: the same matcher, or the same date.
func sameTrigger(a, b Trigger) bool {
	switch a := a.(type) {
	case EventTrigger:
		b, ok := b.(EventTrigger)
		return ok && sameMatcher(a.Matcher, b.Matcher)
	case DateTrigger:
		b, ok := b.(DateTrigger)
		return ok && a.Date == b.Date
	case SegmentTrigger:
		b, ok := b.(SegmentTrigger)
		return ok && jsonvalue.Same(a.Snapshot, b.Snapshot)
	}
	return false
}

// triggerColumns are the Event and date Trigger columns of a version. A Segment uses
// its reviewed snapshot column.
func triggerColumns(t Trigger) (action string, selectedChannels []channels.Channel, filter *conditiontree.EventFilter, date *datetrigger.Date) {
	switch t := t.(type) {
	case EventTrigger:
		return t.Matcher.Action, t.Matcher.Channels, t.Matcher.Filter, nil
	case DateTrigger:
		return "", nil, nil, &t.Date
	case SegmentTrigger:
		return "", nil, nil, nil
	}
	return "", nil, nil, nil
}

// errDateTriggerEntry is the refusal of an Entry policy, a cooldown or an Enrollment key given with
// a date Trigger, which has none (ADR 0126).
const errDateTriggerEntry = "a date trigger takes no entry policy, cooldown or enrollment key"

// checkDate refuses a date Trigger whose date cannot be stored (dateProblem), or whose Custom field
// the Workspace's catalogue cannot hold (dateFieldProblem): such a Trigger would never fire. A Wait
// until's date form is held to the same checks (checkUntil, checkDateFields).
func (m *Module) checkDate(ctx context.Context, s *ent.Scoped, d datetrigger.Date) error {
	if err := dateProblem(d); err != nil {
		if bound, ok := boundRefusal(err); ok {
			return bound.On(validation.Nested(fieldname.Trigger, bound.Field()))
		}
		return errDateTriggerRefused.With(err.Error())
	}
	problem, err := m.dateFieldProblem(ctx, s, d)
	if err != nil {
		return err
	}
	if problem != "" {
		return ErrInvalidTrigger.Reason(validation.Nested(fieldname.Trigger, fieldname.Field), problem, "")
	}
	return nil
}

// errDateTriggerRefused is ErrInvalidTrigger of a date Trigger, reported against the request's
// `trigger`, where a client shows it beside the Trigger.
var errDateTriggerRefused = ErrInvalidTrigger.On(fieldname.Trigger)

// normalizeMatcher turns an Event matcher into its stored form: its action trimmed.
func normalizeMatcher(m eventmatcher.Matcher) eventmatcher.Matcher {
	m.Action = strings.TrimSpace(m.Action)
	m.Channels = slices.Clone(m.Channels)
	slices.Sort(m.Channels)
	m.Channels = slices.Compact(m.Channels)
	return m
}

// normalizeExits turns a list of exit events into its stored form: each normalized, the first
// equivalent matcher kept, never nil.
func normalizeExits(exits []eventmatcher.Matcher) []eventmatcher.Matcher {
	out := []eventmatcher.Matcher{}
	for _, e := range exits {
		e = normalizeMatcher(e)
		if !slices.ContainsFunc(out, func(kept eventmatcher.Matcher) bool { return sameMatcher(kept, e) }) {
			out = append(out, e)
		}
	}
	return out
}

// normalizeGoal turns a goal event into its stored form: normalized, nil for none.
func normalizeGoal(goal *eventmatcher.Matcher) *eventmatcher.Matcher {
	if goal == nil {
		return nil
	}
	g := normalizeMatcher(*goal)
	return &g
}

// Entry is how a version's Event Trigger enrolls (ADR 0127, ADR 0165): Policy, `once` (the
// default, empty) or `again`; CooldownHours, under `again` the least time in whole hours from the
// beginning of a Contact's previous Enrollment to the next, nil for the default and at least one;
// and Key, the Enrollment key, the name of a property of the triggering Event by whose value a
// Contact may have several active Enrollments, nil or blank for none.
type Entry struct {
	Policy        automationversion.EntryPolicy
	CooldownHours *int
	Key           *string
}

// given reports whether the Entry sets anything, which only an Event Trigger takes.
func (e Entry) given() bool {
	return e.Policy != "" || e.CooldownHours != nil || e.Key != nil
}

// secondsPerHour turns a cooldown written in hours into the seconds a version stores it in.
const secondsPerHour = 3600

// defaultEntry is the Entry settings a version stores with no Entry given: `once`, the default
// cooldown and no Enrollment key. A date Trigger stores them.
var defaultEntry = entrySettings{
	policy: automationversion.EntryPolicyOnce, cooldown: automationversionbounds.TriggerCooldownHoursDefault * secondsPerHour,
}

// normalizeEntry turns an Entry into its stored form, the defaults filled in, and refuses a
// cooldown out of its bounds (automationversionbounds.EntryCooldownHours). The Enrollment key is trimmed, and a
// blank one is none (ADR 0206): any other text is a property name, as a filter's keys are.
func normalizeEntry(e Entry) (entrySettings, error) {
	policy := cmp.Or(e.Policy, automationversion.EntryPolicyOnce)
	if err := automationversion.EntryPolicyValidator(policy); err != nil {
		return entrySettings{}, ErrInvalidTrigger.Reason(validation.Nested(fieldname.Trigger, fieldname.EntryPolicy), fmt.Sprintf("%q is not an entry policy", policy), "")
	}
	hours := automationversionbounds.TriggerCooldownHoursDefault
	if e.CooldownHours != nil {
		hours = *e.CooldownHours
	}
	if err := validation.Range(fieldname.CooldownHours, hours, automationversionbounds.EntryCooldownHoursMin, automationversionbounds.EntryCooldownHoursMax); err != nil {
		if bound, ok := boundRefusal(err); ok {
			return entrySettings{}, bound.On(validation.Nested(fieldname.Trigger, bound.Field()))
		}
		return entrySettings{}, err
	}
	var key *string
	if e.Key != nil && strings.TrimSpace(*e.Key) != "" {
		key = new(strings.TrimSpace(*e.Key))
	}
	return entrySettings{policy: policy, cooldown: hours * secondsPerHour, key: key}, nil
}

// CooldownHours is the cooldown of the version in whole hours, as a write gives it: one stored in
// seconds that is no whole number of hours reads as the next whole hour.
func CooldownHours(v *ent.AutomationVersion) int {
	return (v.CooldownSeconds + secondsPerHour - 1) / secondsPerHour
}

// entrySettings is an Entry as a version stores it: the policy, the cooldown in seconds and the
// Enrollment key, nil for none.
type entrySettings struct {
	policy   automationversion.EntryPolicy
	cooldown int
	key      *string
}

// sameMatcher compares the action, exit scope and filter by value (ADR 0169).
func sameMatcher(a, b eventmatcher.Matcher) bool {
	return a.Action == b.Action && slices.Equal(a.Channels, b.Channels) && a.CoversAutomationEmail == b.CoversAutomationEmail && jsonvalue.Same(a.Filter, b.Filter)
}

// CreateInput is the data for a new Automation. It is always created inactive: publishing is a
// separate, send-class operation (ADR 0065).
type CreateInput struct {
	Name string
	// TopicID is the Topic the Automation belongs to (ADR 0276), nil for none.
	TopicID    *int64
	PublicName *string
	// Trigger is what enrolls a Contact: an Event matcher (ADR 0133) or a date (ADR 0126).
	Trigger Trigger
	// Entry is an Event Trigger's Entry policy; its zero value is the defaults, and a date Trigger
	// takes no other.
	Entry Entry
	// ExitEvents end an active Enrollment early and GoalEvent ends it as having reached its goal,
	// each an Event matcher (ADR 0133); nil is none.
	ExitEvents []eventmatcher.Matcher
	GoalEvent  *eventmatcher.Matcher
	// Steps are the root path; nil is none.
	Steps *automationstep.Path
}

// UpdateInput changes an Automation; nil fields are left alone. The name is the Automation's own;
// the Public name is too. The rest is the definition, written to the draft (ADR 0065).
type UpdateInput struct {
	// Revision is the one the edit was made on (ADR 0119); nil names none, and the last write wins
	// (ADR 0205).
	Revision *int64
	Name     *string
	// Topic is the Topic the Automation belongs to (ADR 0276): outside the versions, so it is written
	// at once; a clear removes it. It is fixed once the Automation has sent (ErrTopicFixed).
	Topic      patch.Field[int64]
	PublicName patch.Field[string]
	// Trigger replaces the Trigger, its filter with it; nil leaves it alone.
	Trigger Trigger
	// Entry replaces the Trigger's Entry policy, which a request writes with the Trigger; nil
	// leaves it alone.
	Entry *Entry
	// ExitEvents replaces the exit events; nil leaves them alone.
	ExitEvents *[]eventmatcher.Matcher
	// GoalEvent sets the goal event, and a clear removes it.
	GoalEvent patch.Field[eventmatcher.Matcher]
	// Steps replaces the root path; nil leaves it alone.
	Steps *automationstep.Path
}

// Get returns one Automation of the Workspace, archived or not: an archived Automation is
// still addressable (viewed, unarchived, its Enrollments listed).
func (m *Module) Get(ctx context.Context, s *ent.Scoped, id int64) (*ent.Automation, error) {
	a, err := s.Automation().QueryWithArchived().Where(automation.ID(id)).WithLiveAndDraftVersions().WithOccurrenceCursor().Only(ctx)
	return a, db.NotFoundAs(err, ErrNotFound)
}

// ByIDs returns the Workspace's Automations of the ids, archived or not, keyed by id, each with its
// id and name only: an id the Workspace has no Automation of is not a key.
func (m *Module) ByIDs(ctx context.Context, s *ent.Scoped, ids []int64) (map[int64]*ent.Automation, error) {
	if len(ids) == 0 {
		return map[int64]*ent.Automation{}, nil
	}
	found, err := s.Automation().QueryWithArchived().Where(automation.IDIn(ids...)).
		Select(automation.FieldID, automation.FieldName).All(ctx)
	if err != nil {
		return nil, fmt.Errorf("look up automations: %w", err)
	}
	return lo.KeyBy(found, func(a *ent.Automation) int64 { return a.ID }), nil
}

// Create stores a new inactive Automation whose first version is its draft: nothing is live until
// it is published (ADR 0065).
func (m *Module) Create(ctx context.Context, s *ent.Scoped, in CreateInput) (*ent.Automation, error) {
	name, err := validation.Name(in.Name)
	if err != nil {
		return nil, err
	}
	in.Name = name
	publicName, err := normalizePublicName(in.PublicName)
	if err != nil {
		return nil, err
	}
	var steps automationstep.Path
	if in.Steps != nil {
		if steps, err = identify(*in.Steps); err != nil {
			return nil, err
		}
	}
	owner := func(ctx context.Context, ts *ent.Scoped) (int64, error) {
		if in.TopicID != nil {
			if err := m.checkAssignable(ctx, ts, *in.TopicID); err != nil {
				return 0, err
			}
		}
		a, err := ts.Automation().Create().SetName(in.Name).SetNillableTopicID(in.TopicID).SetNillablePublicName(publicName).SetActivityState(automation.ActivityStateInactive).Save(ctx)
		if err != nil {
			return 0, err
		}
		userID, err := events.UserOf(ts.Actor())
		if err != nil {
			return 0, err
		}
		err = m.bus.PublishIn(ctx, ts, &orchestrationevents.AutomationCreated{
			WorkspaceID: ts.WorkspaceID(), AutomationID: a.ID, UserID: userID, OccurredAt: a.CreatedAt,
		})
		return a.ID, err
	}
	e := edit{trigger: in.Trigger, entry: &in.Entry, exits: &in.ExitEvents, goal: patch.FromPtr(in.GoalEvent)}
	if in.Steps != nil {
		e.steps = &steps
	}
	return m.life.Create(ctx, s, owner, e)
}

// Update renames the Automation and writes its definition to the draft (ADR 0065,
// internal/domain/orchestration/versioneddefinition): the fields left out keep the draft's, or the live version's when
// there is no draft. The live version is never rewritten: the first edit above it creates the
// draft, the next ones rewrite the draft in place. A definition equal to the draft's (or, with no
// draft, the live version's) stores nothing. An edit of the Trigger, exit or goal events checks
// each matcher (validateEvents); they may share an action. The activity state is untouched. An archived Automation is read-only: ErrArchived.
func (m *Module) Update(ctx context.Context, s *ent.Scoped, id int64, in UpdateInput) (*ent.Automation, error) {
	name, err := validation.NameOpt(in.Name)
	if err != nil {
		return nil, err
	}
	in.Name = name
	e := edit{trigger: in.Trigger, entry: in.Entry, exits: in.ExitEvents, goal: in.GoalEvent}
	if in.Steps != nil {
		identified, err := identify(*in.Steps)
		if err != nil {
			return nil, err
		}
		e.steps = &identified
	}
	publicName, err := normalizePublicName(in.PublicName.Ptr())
	if err != nil {
		return nil, err
	}
	input := versioneddefinition.EditInput[ent.Automation, ent.AutomationVersion, edit]{
		Revision: in.Revision, Name: in.Name, Edit: e,
		Within: func(ctx context.Context, l *ent.WorkspaceLocked) error { return m.writeTopic(ctx, l, id, in.Topic) },
	}
	if in.PublicName.Changes() {
		input.Owner = func(st ent.VersionState[ent.Automation, ent.AutomationVersion]) (*ent.Automation, error) {
			if publicName == nil && st.Live != nil && len(sendSteps(st.Live)) != 0 {
				return nil, errPublicNameLive
			}
			if lo.FromPtr(st.Row.PublicName) == lo.FromPtr(publicName) {
				return nil, nil
			}
			owner := *st.Row
			owner.PublicName = publicName
			return &owner, nil
		}
	}
	a, err := m.life.Edit(ctx, s, id, input)
	if err != nil {
		return nil, err
	}
	return a, loadSegmentObservation(ctx, s, a)
}

// edit is a change of an Automation's definition; nil fields keep the base's. The steps carry their
// ids (identify), so that every refusal of the save names its Step; their documents are rendered as
// they are merged over the base's (mergeSteps).
type edit struct {
	trigger Trigger
	entry   *Entry
	exits   *[]eventmatcher.Matcher
	goal    patch.Field[eventmatcher.Matcher]
	steps   *automationstep.Path
}

// definition is the content of an Automation version as stored: its Trigger with its Entry policy,
// cooldown in seconds and Enrollment key, the Event matchers that end an Enrollment early (exits) and the one that
// ends it as having reached its goal (nil for none), and its sealed steps, each send step naming its
// Integration.
type definition struct {
	trigger Trigger
	entry   entrySettings
	exits   []eventmatcher.Matcher
	goal    *eventmatcher.Matcher
	steps   automationstep.Path
}

// versioned is the Automation's part of the lifecycle (versioneddefinition.Definition).
type versioned struct{ m *Module }

func (versioned) Store(s *ent.Scoped) ent.VersionedStore[ent.Automation, ent.AutomationVersion] {
	return s.Automation().VersionedStore()
}

// Merge lays the edit over the base version (nil for a new Automation) and validates what it
// changes: the Trigger, exit and goal events (validateEvents, and the definitions their filters
// name, checkNamed), and the steps, each send step's Integration kept (not archived). An HTTP step that names one of the
// base's steps by ID keeps the secrets it does not resend.
func (v versioned) Merge(ctx context.Context, l *ent.WorkspaceLocked, base *ent.AutomationVersion, e edit) (definition, error) {
	ts := l.Scope()
	def := definition{
		// A new definition starts as an Event Trigger with no action, which validateEvents refuses
		// unless the edit gives a Trigger.
		trigger: EventTrigger{}, entry: defaultEntry,
		exits: []eventmatcher.Matcher{}, steps: automationstep.Path{ID: automationstep.NewID(), Steps: []automationstep.Step{}},
	}
	var stored automationstep.Path
	if base != nil {
		def, stored = definitionOf(base), base.Steps
	}
	if e.trigger != nil {
		if selected, ok := e.trigger.(SegmentTrigger); ok {
			reviewed, err := v.m.reviewSegment(ctx, ts, def.trigger, selected)
			if err != nil {
				return definition{}, err
			}
			def.trigger = reviewed
		} else {
			def.trigger = normalizeTrigger(e.trigger)
		}
	}
	switch def.trigger.(type) {
	case DateTrigger:
		// A date Trigger has no Entry policy, cooldown or Enrollment key: it stores the defaults.
		if e.entry != nil && e.entry.given() {
			return definition{}, errDateTriggerRefused.With(errDateTriggerEntry)
		}
		def.entry = defaultEntry
	case EventTrigger, SegmentTrigger:
		if e.entry != nil {
			if _, segment := def.trigger.(SegmentTrigger); segment && e.entry.Key != nil {
				return definition{}, ErrInvalidTrigger.Reason(validation.Nested(fieldname.Trigger, fieldname.EnrollmentKey), "a Segment trigger takes no enrollment key", "")
			}
			settings, err := normalizeEntry(*e.entry)
			if err != nil {
				return definition{}, err
			}
			def.entry = settings
		}
	}
	if e.exits != nil {
		// Checked as the request lists them, repeats included, so that a refusal names the exit it is
		// about by its place there; the repeats go after the checks.
		def.exits = lo.Map(*e.exits, func(exit eventmatcher.Matcher, _ int) eventmatcher.Matcher { return normalizeMatcher(exit) })
	}
	def.goal = normalizeGoal(e.goal.Over(def.goal))
	if e.trigger != nil || e.exits != nil || e.goal.Changes() {
		if err := validateEvents(def); err != nil {
			return definition{}, err
		}
	}
	if e.trigger != nil {
		if err := v.m.checkTrigger(ctx, ts, def.trigger); err != nil {
			return definition{}, err
		}
	}
	if e.exits != nil {
		for i, exit := range def.exits {
			if err := v.m.checkNamed(ctx, ts, exit, "", refuseFilter(ErrInvalidExitEvent, fieldpath.Index(fieldname.ExitEvents, i))); err != nil {
				return definition{}, err
			}
		}
		def.exits = normalizeExits(def.exits)
	}
	if e.goal.Changes() && def.goal != nil {
		if err := v.m.checkNamed(ctx, ts, *def.goal, "", refuseFilter(ErrInvalidGoalEvent, fieldname.GoalEvent)); err != nil {
			return definition{}, err
		}
	}
	return v.mergeTree(ctx, ts, base, e, def, stored)
}

// mergeTree lays the steps the edit writes over def (mergeSteps), each Wait for event and HTTP step keeping the
// name its Step id holds in the Automation (checkStepNamesHeld), and checks, once the steps, the
// exits or the goal changed, that no Wait for event awaits what an exit or the goal ends the
// Enrollment on with no filter (checkAwaitedEndings). A refusal of a Step is placed at its location
// in the request.
func (v versioned) mergeTree(ctx context.Context, ts *ent.Scoped, base *ent.AutomationVersion, e edit, def definition, stored automationstep.Path) (definition, error) {
	place := func(err error) error {
		if e.steps == nil {
			return err
		}
		return placeStep(err, *e.steps)
	}
	if e.steps != nil {
		steps, err := v.mergeSteps(ctx, ts, *e.steps, stored)
		if err != nil {
			return definition{}, place(err)
		}
		self := int64(0)
		if base != nil {
			self = base.AutomationID
			if err := checkStepNamesHeld(ctx, ts, base.AutomationID, steps); err != nil {
				return definition{}, place(err)
			}
		}
		if err := checkEnrollTargets(ctx, ts, self, steps, false); err != nil {
			return definition{}, place(err)
		}
		def.steps = steps
	}
	if e.steps != nil || e.exits != nil || e.goal.Changes() {
		if err := checkAwaitedEndings(def); err != nil {
			return definition{}, place(err)
		}
	}
	return def, nil
}

// checkEnrollTargets refuses an Enroll step (ADR 0125) that names the Automation self, the one being
// saved (0 for a new one), an Automation the Workspace does not have, or one whose live version has a
// date Trigger (ADR 0126: only its occurrences enroll into it; its draft is not read). A save takes an
// archived one, which is the Workspace's own; publish refuses it, since it enrolls nobody. Archive
// and Publish read under the Workspace lock, so neither slips past the other, and neither does the
// target's own Publish of a date Trigger, which reads the Enroll steps under it (refuseEnrollers).
func checkEnrollTargets(ctx context.Context, ts *ent.Scoped, self int64, steps automationstep.Path, publish bool) error {
	named := enrollTargets(steps)
	if len(named) == 0 {
		return nil
	}
	found, err := ts.Automation().QueryWithArchived().Where(automation.IDIn(lo.Keys(named)...)).WithLiveAndDraftVersions().All(ctx)
	if err != nil {
		return err
	}
	held := lo.KeyBy(found, func(a *ent.Automation) int64 { return a.ID })
	for id, st := range named {
		target, ok := held[id]
		if !ok {
			return refuseAt(st, fieldname.AutomationID, fmt.Sprintf("automation %d not found", id))
		}
		reason := enrollmenttarget.Unavailable(target, self)
		if !publish && reason == enrollmenttarget.Archived {
			// A draft can keep an archived reference, subject to the same Trigger restrictions.
			reason = enrollmenttarget.TriggerReason(target)
		}
		switch reason {
		case enrollmenttarget.Self:
			return refuseAt(st, fieldname.AutomationID, "an enroll step cannot enroll the Contact in its own automation")
		case enrollmenttarget.Archived:
			return refuseAt(st, fieldname.AutomationID, fmt.Sprintf("automation %d is archived", id))
		case enrollmenttarget.SegmentEntry:
			return refuseAt(st, fieldname.AutomationID, fmt.Sprintf("automation %q starts on Segment entry, and an enroll step cannot enroll the Contact in it", target.Name))
		case enrollmenttarget.DateTrigger:
			return refuseAt(st, fieldname.AutomationID, fmt.Sprintf("automation %q starts on a date, and an enroll step cannot enroll the Contact in it", target.Name))
		}
	}
	return nil
}

// enrollTargets are the Automations the Enroll steps of the tree name, each with the first Step
// that names it.
func enrollTargets(steps automationstep.Path) map[int64]*automationstep.Step {
	named := map[int64]*automationstep.Step{}
	for _, st := range automationstep.All(steps) {
		if e, ok := st.Payload.(automationstep.Enroll); ok {
			if _, seen := named[e.AutomationID]; !seen {
				named[e.AutomationID] = st
			}
		}
	}
	return named
}

// automationsEnrollingInto returns the active Automations whose live version has an Enroll step
// naming the Automation, in id order: Live use of it beside the Rules (ActiveEnrollingInto), which
// refuses its Archive (ADR 0125). A draft enrolls nobody until it is published, and an inactive
// Automation enrolls nobody, so neither holds it. It reads under the Workspace lock, as the Rules are.
func (m *Module) automationsEnrollingInto(ctx context.Context, l *ent.WorkspaceLocked, automationID int64) ([]*ent.Automation, error) {
	active, err := l.Automation().Query().
		Where(automation.ActivityStateEQ(automation.ActivityStateActive), automation.HasLiveVersion()).
		WithLiveVersion().
		Order(ent.Asc(automation.FieldID)).
		All(ctx)
	if err != nil {
		return nil, err
	}
	return lo.Filter(active, func(a *ent.Automation, _ int) bool {
		_, names := enrollTargets(a.LiveVersion().Steps)[automationID]
		return names
	}), nil
}

// mergeSteps renders the email steps an edit writes over the stored ones (build: a step written
// without a style keeps its own), validates the steps, each send step's Integration kept (not
// archived), and seals them over the stored ones: an HTTP step that names one of them by ID keeps
// the secrets it does not resend. The steps carry their ids (identify).
func (v versioned) mergeSteps(ctx context.Context, ts *ent.Scoped, steps, stored automationstep.Path) (automationstep.Path, error) {
	steps, err := v.m.build(ctx, ts, steps, stored)
	if err != nil {
		return automationstep.Path{}, err
	}
	linkLength, err := v.m.out.ShortLinkLength(ctx, ts)
	if err != nil {
		return automationstep.Path{}, err
	}
	if err := validate(steps, linkLength); err != nil {
		return automationstep.Path{}, err
	}
	if err := checkEnds(steps); err != nil {
		return automationstep.Path{}, err
	}
	if err := checkStepNames(steps); err != nil {
		return automationstep.Path{}, err
	}
	if err := checkStepMessages(steps); err != nil {
		return automationstep.Path{}, err
	}
	if err := checkAwaitedTests(steps); err != nil {
		return automationstep.Path{}, err
	}
	if err := v.m.checkBranches(ctx, ts, steps); err != nil {
		return automationstep.Path{}, err
	}
	if err := v.m.checkWaits(ctx, ts, steps); err != nil {
		return automationstep.Path{}, err
	}
	if err := v.m.checkDateFields(ctx, ts, steps); err != nil {
		return automationstep.Path{}, err
	}
	if err := v.m.checkEffects(ctx, ts, steps, false); err != nil {
		return automationstep.Path{}, err
	}
	// Each Integration the steps name is checked once, however many steps send through it; one that
	// is missing is refused on the first Step that names it.
	checked := map[int64]bool{}
	for _, st := range automationstep.All(steps) {
		id := st.Integration()
		if id == nil || checked[*id] {
			continue
		}
		checked[*id] = true
		if err := checkIntegration(ctx, ts, id); errors.Is(err, ErrIntegrationNotFound) {
			return automationstep.Path{}, &stepRefusalError{step: st.ID, bound: ErrIntegrationNotFound, boundAt: fieldname.IntegrationID}
		} else if err != nil {
			return automationstep.Path{}, err
		}
	}
	sealed, err := v.m.sealSteps(steps, stored)
	if err != nil {
		return automationstep.Path{}, err
	}
	return StoredSteps(sealed), nil
}

// TriggerOf returns the version's Segment, date or Event Trigger.
func TriggerOf(v *ent.AutomationVersion) Trigger {
	if v.TriggerSegment != nil {
		return SegmentTrigger{Snapshot: *v.TriggerSegment}
	}
	if v.TriggerDate != nil {
		return DateTrigger{Date: *v.TriggerDate}
	}
	return EventTrigger{Matcher: eventMatcherOf(v)}
}

// eventMatcherOf is the Event matcher of the version's action and filter columns, which date and Segment
// Triggers leave empty, so no Event matches them.
func eventMatcherOf(v *ent.AutomationVersion) eventmatcher.Matcher {
	selectedChannels := v.TriggerChannels
	if len(v.TriggerChannelSnapshot) > 0 {
		selectedChannels = v.TriggerChannelSnapshot
	}
	matcher := eventmatcher.Matcher{Action: v.TriggerAction, Channels: selectedChannels, Filter: v.TriggerFilter}
	matcher.Kind = matcher.Selection().Kind
	return matcher
}

// checkTrigger refuses a Trigger whose catalogue references do not hold: an Event matcher's filter
// (checkNamed), or a date's Custom field (checkDate).
func (m *Module) checkTrigger(ctx context.Context, s *ent.Scoped, t Trigger) error {
	switch t := t.(type) {
	case EventTrigger:
		return m.checkNamed(ctx, s, t.Matcher, "", refuseFilter(ErrInvalidTrigger, fieldname.Trigger))
	case DateTrigger:
		return m.checkDate(ctx, s, t.Date)
	case SegmentTrigger:
		return m.checkSegment(ctx, s, t.Snapshot.Condition)
	}
	return nil
}

// ExitsOf is the version's exit events, the Event matchers that end an Enrollment on it early;
// never nil.
func ExitsOf(v *ent.AutomationVersion) []eventmatcher.Matcher {
	return normalizeExits(v.Exits)
}

// definitionOf is the definition a version holds.
func definitionOf(v *ent.AutomationVersion) definition {
	return definition{
		trigger: TriggerOf(v),
		entry:   entrySettings{policy: v.EntryPolicy, cooldown: v.CooldownSeconds, key: v.EnrollmentKey},
		exits:   ExitsOf(v), goal: v.Goal, steps: v.Steps,
	}
}

// Equal compares the matchers' filters and the steps by value (ADR 0169): a document spelled with
// its keys in another order is the same document.
func (versioned) Equal(v *ent.AutomationVersion, def definition) bool {
	held := definitionOf(v)
	return sameTrigger(held.trigger, def.trigger) &&
		held.entry.policy == def.entry.policy && held.entry.cooldown == def.entry.cooldown && optional.Equal(held.entry.key, def.entry.key) &&
		slices.EqualFunc(held.exits, def.exits, sameMatcher) &&
		optional.EqualFunc(held.goal, def.goal, sameMatcher) &&
		jsonvalue.Same(held.steps, def.steps)
}

func (versioned) Write(ctx context.Context, l *ent.WorkspaceLocked, id int64, number int, draft *ent.AutomationVersion, def definition) (int64, error) {
	if draft != nil {
		return draft.ID, rewriteDraft(ctx, l, draft.ID, def)
	}
	action, selectedChannels, filter, date := triggerColumns(def.trigger)
	create := l.AutomationVersion().Create().
		SetAutomationID(id).
		SetVersion(number).
		SetPublicationState(automationversion.PublicationStateDraft).
		SetTriggerAction(action).
		SetTriggerChannels(selectedChannels).
		SetEntryPolicy(def.entry.policy).
		SetCooldownSeconds(def.entry.cooldown).
		SetNillableEnrollmentKey(def.entry.key).
		SetExits(def.exits).
		SetSteps(def.steps)
	if filter != nil {
		create.SetTriggerFilter(filter)
	}
	if date != nil {
		create.SetTriggerDate(date)
	}
	if segment, ok := def.trigger.(SegmentTrigger); ok {
		create.SetTriggerSegment(&segment.Snapshot)
	}
	if def.goal != nil {
		create.SetGoal(def.goal)
	}
	created, err := create.Save(ctx)
	if err != nil {
		return 0, err
	}
	return created.ID, nil
}

// rewriteDraft replaces the definition of the draft in place, under the Workspace lock: nothing
// ever stands on a draft.
func rewriteDraft(ctx context.Context, l *ent.WorkspaceLocked, draftID int64, def definition) error {
	action, selectedChannels, filter, date := triggerColumns(def.trigger)
	upd := l.AutomationVersion().UpdateOneID(draftID).
		SetTriggerAction(action).
		SetTriggerChannels(selectedChannels).
		SetEntryPolicy(def.entry.policy).
		SetCooldownSeconds(def.entry.cooldown).
		SetExits(def.exits).
		SetSteps(def.steps)
	if date == nil {
		upd.ClearTriggerDate()
	} else {
		upd.SetTriggerDate(date)
	}
	if segment, ok := def.trigger.(SegmentTrigger); ok {
		upd.SetTriggerSegment(&segment.Snapshot)
	} else {
		upd.ClearTriggerSegment()
	}
	if def.entry.key == nil {
		upd.ClearEnrollmentKey()
	} else {
		upd.SetEnrollmentKey(*def.entry.key)
	}
	if def.goal == nil {
		upd.ClearGoal()
	} else {
		upd.SetGoal(def.goal)
	}
	if filter == nil {
		upd.ClearTriggerFilter()
	} else {
		upd.SetTriggerFilter(filter)
	}
	return upd.Exec(ctx)
}

// Publishable checks the Trigger, exit and goal events of the version going live again, and the
// Integration of each of its send steps must still be kept. Publish arms every send step (ADR
// 0081), so the version is refused with outboundmessages.ErrRouteHeld while the Send route of any of them,
// on the step's Channel through the Integration it names (or that Channel's default), cannot send:
// an edit may name such an Integration, only Publish is refused, and a route that stops sending
// after it holds the sends at that step instead. A send step whose message, as written, has nothing
// to send or is over its Channel's limit is refused too (CheckWritten), and so is an email step
// while the Workspace has no postal
// address for its footer (outboundmessages.ErrPostalAddressRequired, ADR 0156), or while the From
// of its Integration is on no verified Sending domain (ErrUnverifiedFrom, ADR 0233). A Branch needs an
// unknown path exactly when its Conditions can be unknown (checkUnknownPaths).
func (v versioned) Publishable(ctx context.Context, l *ent.WorkspaceLocked, owner *ent.Automation, version *ent.AutomationVersion) error {
	ts := l.Scope()
	if err := v.m.refuseOfArchivedTopic(ctx, ts, owner); err != nil {
		return err
	}
	if err := validateEvents(definitionOf(version)); err != nil {
		return err
	}
	if err := v.m.checkTrigger(ctx, ts, TriggerOf(version)); err != nil {
		return err
	}
	for i, exit := range version.Exits {
		if err := v.m.checkNamed(ctx, ts, exit, "", refuseFilter(ErrInvalidExitEvent, fieldpath.Index(fieldname.ExitEvents, i))); err != nil {
			return err
		}
	}
	if version.Goal != nil {
		if err := v.m.checkNamed(ctx, ts, *version.Goal, "", refuseFilter(ErrInvalidGoalEvent, fieldname.GoalEvent)); err != nil {
			return err
		}
	}
	for st, wait := range automationstep.WaitsForEvents(version.Steps) {
		if err := validateWaitForEvent(st, *wait); err != nil {
			return placeStep(err, version.Steps)
		}
	}
	if err := v.m.checkWaits(ctx, ts, version.Steps); err != nil {
		return placeStep(err, version.Steps)
	}
	if _, ok := TriggerOf(version).(DateTrigger); ok {
		if err := v.m.refuseEnrollers(ctx, l, version.AutomationID); err != nil {
			return err
		}
	}
	if err := checkUnknownPaths(version.Steps); err != nil {
		return err
	}
	if err := checkEnrollTargets(ctx, ts, version.AutomationID, version.Steps, true); err != nil {
		return err
	}
	if err := v.m.checkEffects(ctx, ts, version.Steps, true); err != nil {
		return err
	}
	sends := sendSteps(version)
	if len(sends) != 0 && owner.PublicName == nil {
		return errPublicNameRequired
	}
	if err := v.checkSMSUnsubscribe(ctx, ts, version.Steps, sends); err != nil {
		return err
	}
	for i := range sends {
		st := &sends[i]
		content, err := st.Content()
		if err != nil {
			return err
		}
		if err := content.CheckWritten(); err != nil {
			return refuse(&st.Step, err.Error())
		}
	}
	type routeKey struct {
		ch          channels.Channel
		integration int64
	}
	asked := map[routeKey]bool{}
	for i := range sends {
		st := &sends[i]
		key := routeKey{st.Channel(), lo.FromPtr(st.Step.Integration())}
		if asked[key] {
			continue
		}
		asked[key] = true
		if err := checkIntegration(ctx, ts, st.Step.Integration()); err != nil {
			return err
		}
		if err := v.m.out.Armable(ctx, ts, st.Channel(), st.Step.Integration()); err != nil {
			return err
		}
		if err := v.requireVerifiedFrom(ctx, ts, st); err != nil {
			return err
		}
	}
	return nil
}

// checkSMSUnsubscribe reports each missing tag, even when several Steps use the same route.
func (v versioned) checkSMSUnsubscribe(ctx context.Context, s *ent.Scoped, steps automationstep.Path, sends []SendStep) error {
	var refusals validation.FieldsError
	var reasons []string
	var locations map[automationstep.ID]string
	for _, send := range sends {
		sms, ok := send.Step.Payload.(automationstep.SMS)
		if !ok {
			continue
		}
		err := v.m.out.CheckSMSUnsubscribe(ctx, s, sms.IntegrationID, sms.Text)
		if err == nil {
			continue
		}
		if !errors.Is(err, outboundmessages.ErrSMSUnsubscribeRequired) {
			return err
		}
		if locations == nil {
			locations = automationstep.Locations(steps)
		}
		at := validation.Nested(stepsField, locations[send.Step.ID])
		reason := validation.Message(err)
		refusals.Add(validation.Nested(at, fieldname.Text), i18n.ID{}, reason)
		reasons = append(reasons, validation.Message(refuse(&send.Step, reason)))
	}
	if len(reasons) == 0 {
		return nil
	}
	refusals.Summary = strings.Join(reasons, "\n")
	return &refusals
}

// requireVerifiedFrom refuses a send step whose From, its Integration's since a step has none of
// its own, is on no verified Sending domain (ErrUnverifiedFrom, ADR 0233). The send's own gate
// answers it, so the start and the send cannot drift; a step through a Test inbox is never
// refused, and an active Automation whose From later leaves the verified domains is still held at
// send time.
func (v versioned) requireVerifiedFrom(ctx context.Context, ts *ent.Scoped, st *SendStep) error {
	content, err := st.Content()
	if err != nil {
		return err
	}
	err = v.m.out.RequireVerifiedFrom(ctx, ts, content, st.Step.Integration())
	if unverified, ok := errors.AsType[*outboundmessages.UnverifiedFromError](err); ok {
		return ErrUnverifiedFrom.With(fmt.Sprintf("%s sends from %s", unverified.Integration, unverified.Address))
	}
	return err
}

// refuseEnrollers refuses to publish a date Trigger on the Automation while an active Rule or an
// active Automation enrolls into it through its live version (decision 4 of #1613, decision 8 of
// #1773): an Enrollment no occurrence made would count against no occurrence. They are read as the
// Archive refusal reads them, under the Workspace lock, so a Rule's or an Enroll step's Publish,
// which refuses a date-triggered Automation under the same lock, cannot slip past it.
func (m *Module) refuseEnrollers(ctx context.Context, l *ent.WorkspaceLocked, automationID int64) error {
	enrollingRules, err := m.rules.ActiveEnrollingInto(ctx, l, automationID)
	if err != nil {
		return err
	}
	enrollingAutomations, err := m.automationsEnrollingInto(ctx, l, automationID)
	if err != nil {
		return err
	}
	var named []string
	if len(enrollingRules) > 0 {
		named = append(named, "the active rules "+strings.Join(lo.Map(enrollingRules, func(r *ent.Rule, _ int) string { return fmt.Sprintf("%q", r.Name) }), ", "))
	}
	if len(enrollingAutomations) > 0 {
		named = append(named, "the active automations "+strings.Join(lo.Map(enrollingAutomations, func(a *ent.Automation, _ int) string { return fmt.Sprintf("%q", a.Name) }), ", "))
	}
	if len(named) == 0 {
		return nil
	}
	return ErrDateTriggerEnrolledInto.With("enrolled into by " + strings.Join(named, " and "))
}

// Published publishes the successful Publish (orchestrationevents.AutomationPublished). For a date Trigger,
// the scheduler's active span and watermark start at this Publish (ADR 0126, decision 1 of #1613).
func (v versioned) Published(ctx context.Context, l *ent.WorkspaceLocked, version, previous *ent.AutomationVersion, wasActive bool) error {
	update := l.AutomationVersion().UpdateOneID(version.ID)
	if len(version.TriggerChannels) == 0 && len(version.TriggerChannelSnapshot) == 0 {
		update.SetTriggerChannelSnapshot(selectedChannels(eventMatcherOf(version)))
	}
	if len(version.Exits) > 0 {
		update.SetExits(lo.Map(version.Exits, func(m eventmatcher.Matcher, _ int) eventmatcher.Matcher {
			return freezeMatcher(m)
		}))
	}
	if version.Goal != nil {
		update.SetGoal(new(freezeMatcher(*version.Goal)))
	}
	update.SetSteps(automationstep.Rewrite(version.Steps, func(_ int, step *automationstep.Step) automationstep.Step {
		st := *step
		if wait, ok := st.Payload.(automationstep.WaitForEvent); ok {
			if awaits, onEvent := wait.Awaits.(automationstep.AwaitedEvent); onEvent {
				awaits.Matchers = lo.Map(awaits.Matchers, func(m eventmatcher.Matcher, _ int) eventmatcher.Matcher {
					return freezeMatcher(m)
				})
				wait.Awaits = awaits
				st.Payload = wait
			}
		}
		return st
	}))
	if err := update.Exec(ctx); err != nil {
		return err
	}

	s := l.Scope()
	now := v.m.now()
	if err := v.m.prepareSegmentObservation(ctx, s, version, previous, wasActive, now); err != nil {
		return err
	}
	if _, date := TriggerOf(version).(DateTrigger); date {
		if err := resetCursor(ctx, s, version.AutomationID, now); err != nil {
			return err
		}
	}
	userID, err := events.UserOf(s.Actor())
	if err != nil {
		return err
	}
	hasEmail := slices.ContainsFunc(sendSteps(version), func(step SendStep) bool {
		switch step.Channel() {
		case channels.Email:
			return true
		case channels.SMS, channels.Telegram:
		}
		return false
	})
	if hasEmail {
		if err := v.m.out.RecordMarketingArmedIn(ctx, l, channels.Email); err != nil {
			return err
		}
	}
	return v.m.bus.PublishIn(ctx, s, &orchestrationevents.AutomationPublished{
		WorkspaceID: s.WorkspaceID(), AutomationID: version.AutomationID, WasActive: wasActive,
		UserID: userID, OccurredAt: now,
	})
}

// activeSendersQuery is the Workspace's active, kept Automations that have a live version. The
// Needs attention read takes all of them; the Automation list narrows the query to its page.
func activeSendersQuery(s *ent.Scoped) *ent.AutomationQuery {
	return s.Automation().Query().
		Where(automation.ActivityStateEQ(automation.ActivityStateActive), automation.HasLiveVersion())
}

// activeSenders returns the Automations of q whose live version has a send step, each with its live
// version loaded, in id order: the ones that send through a Send route whenever a run reaches such
// a step. A draft sends nothing until it is published.
func (m *Module) activeSenders(ctx context.Context, q *ent.AutomationQuery) ([]*ent.Automation, error) {
	active, err := q.
		WithLiveVersion().
		Order(ent.Asc(automation.FieldID)).
		All(ctx)
	if err != nil {
		return nil, err
	}
	senders := active[:0]
	for _, a := range active {
		if len(sendSteps(a.LiveVersion())) > 0 {
			senders = append(senders, a)
		}
	}
	return senders, nil
}

// Archivable refuses to archive an Automation while it is Live use (ADR 0099): an active Rule
// enrolls Contacts in it through its live version, or it has active Enrollments. The *liveuse.Error
// names them. A Rule that is not active does not hold it: its Publish refuses an archived
// Automation.
func (v versioned) Archivable(ctx context.Context, l *ent.WorkspaceLocked, a *ent.Automation) error {
	enrolling, err := v.m.rules.ActiveEnrollingInto(ctx, l, a.ID)
	if err != nil {
		return err
	}
	enrollers, err := v.m.automationsEnrollingInto(ctx, l, a.ID)
	if err != nil {
		return err
	}
	if users := slices.Concat(liveuse.Rules(enrolling), liveuse.Automations(enrollers)); len(users) > 0 {
		return &liveuse.Error{What: liveuse.SubjectAutomation, Users: users}
	}
	// Order removal of the cursor after any Enrollment already admitting a crossing under
	// the Automation's share lock. The archival move takes this same row lock.
	owner := l.Automation().Query().Where(automation.ID(a.ID)).
		ForUpdate(func(opts *sql.LockOptions) { opts.Strength = sql.LockNoKeyUpdate })
	if _, err := owner.OnlyID(ctx); err != nil {
		return err
	}
	active, err := l.AutomationRun().Query().
		Where(automationrun.AutomationID(a.ID), automationrun.ProgressStateEQ(automationrun.ProgressStateActive)).
		Count(ctx)
	if err != nil {
		return err
	}
	if active > 0 {
		return &liveuse.Error{What: liveuse.SubjectAutomation, Users: []liveuse.User{liveuse.Enrollments(a.ID, a.Name, active)}}
	}
	return clearSegmentObservation(ctx, l.Scope(), a.ID)
}

// checkIntegration refuses an Integration that is missing or archived, the rule a Broadcast
// save applies too (integrations.Routes.Kept). A live version whose step already points at one
// keeps it as history.
func checkIntegration(ctx context.Context, s *ent.Scoped, id *int64) error {
	if id == nil {
		return nil
	}
	ok, err := integrations.NewRoutes().Kept(ctx, s, *id)
	if err != nil {
		return err
	}
	if !ok {
		return ErrIntegrationNotFound
	}
	return nil
}

// checkNamed refuses, with the refusal it words, an Event matcher whose filter names a Tag or Custom field the
// Workspace's catalogue lacks (condition.NamedDefinitions, ADR 0133): such a filter would never
// match. A Tag is named as the Event carries it, by its stored name, so another spelling of it is
// refused too. The catalogues are their owners' (tags, contacts). A filter that names a Broadcast
// or an Automation the Workspace does not have, archived ones being its own (messagesenders), is
// ErrUnknownSender (ADR 0153), its message after at, where the matcher stands ("" for none of the
// Steps).
func (m *Module) checkNamed(ctx context.Context, s *ent.Scoped, matcher eventmatcher.Matcher, at string, refusal func(why string) error) error {
	if matcher.Filter == nil {
		return nil
	}
	unknown, err := m.senders.Unknown(ctx, s, condition.FilterSenders(*matcher.Filter))
	if err != nil {
		return err
	}
	if unknown != nil {
		return ErrUnknownSender.With(at + "the filter: " + unknown.Missing())
	}
	named := condition.NamedDefinitions(matcher.Action, *matcher.Filter)
	for _, name := range named.Tags {
		ok, err := m.tags.Stored(ctx, s, name)
		if err != nil {
			return err
		}
		if !ok {
			return refusal(fmt.Sprintf("the filter names the Tag %q, which the Workspace does not have", name))
		}
	}
	for _, key := range named.CustomFields {
		ok, err := m.people.HasCustomField(ctx, s, key)
		if err != nil {
			return err
		}
		if !ok {
			return refusal(fmt.Sprintf("the filter names the Custom field %q, which the Workspace does not have", key))
		}
	}
	for _, form := range named.Forms {
		id, err := strconv.ParseInt(form, 10, 64)
		if err != nil || id <= 0 || strconv.FormatInt(id, 10) != form {
			return refusal("formId must be the id of an On-site form in this Workspace")
		}
		ok, err := s.OnsiteForm().Query().Where(onsiteform.ID(id)).Exist(ctx)
		if err != nil {
			return err
		}
		if !ok {
			return refusal(fmt.Sprintf("the filter names the On-site form %q, which the Workspace does not have", form))
		}
	}
	return nil
}

// Archive puts an Automation aside (ADR 0100, internal/domain/orchestration/versioneddefinition): it leaves the lists
// and enrolls nobody, and its Enrollments stay. An Automation is archived, never deleted, a
// never-published one too. Archive also makes the Automation inactive, so Unarchive never re-arms
// it without a Publish. An Automation with active Enrollments, or one an active Rule enrolls
// Contacts in, is refused with a *liveuse.Error naming them. Archiving an archived Automation
// changes nothing. It returns the Automation.
func (m *Module) Archive(ctx context.Context, s *ent.Scoped, id int64) (*ent.Automation, error) {
	return m.life.Archive(ctx, s, id)
}

// Unarchive brings an archived Automation back to the lists, inactive: only Publish makes it
// enroll again. Unarchiving one that is not archived changes nothing. It returns the Automation.
func (m *Module) Unarchive(ctx context.Context, s *ent.Scoped, id int64) (*ent.Automation, error) {
	return m.life.Unarchive(ctx, s, id)
}

// Publish makes the draft live and the Automation active (internal/domain/orchestration/versioneddefinition): new
// Enrollments begin on the draft's definition, and the old live version stays as history; the
// Enrollments already on it finish there. With no draft it makes an inactive live version active
// again and leaves an active one as it is; with neither it is refused. The Trigger, exit and goal
// events of the version going live are checked again, and the Integration of each send step must
// still be kept and its Send route able to send (outboundmessages.ErrRouteHeld). Publish is send-class (ADR
// 0065): the surfaces gate it by the publish scope. An archived Automation is unarchived before it
// is published: ErrArchived.
func (m *Module) Publish(ctx context.Context, s *ent.Scoped, id, revision int64) (*ent.Automation, error) {
	a, err := m.life.Publish(ctx, s, id, revision)
	if err != nil {
		return nil, err
	}
	return a, loadSegmentObservation(ctx, s, a)
}

// Revert drops the draft: the live version is again the Automation's latest. It is refused
// unless there is a draft above a live version, since a never-published Automation's draft is
// its whole definition. Revert is authoring. An archived Automation is read-only: ErrArchived.
func (m *Module) Revert(ctx context.Context, s *ent.Scoped, id int64, revision *int64) (*ent.Automation, error) {
	a, err := m.life.Revert(ctx, s, id, revision)
	if err != nil {
		return nil, err
	}
	return a, loadSegmentObservation(ctx, s, a)
}

// Deactivated is what Deactivate did: the inactive Automation and how many Enrollments it ended.
type Deactivated struct {
	Automation *ent.Automation
	// Ended counts the Enrollments that were active and are now exited.
	Ended int
}

// Deactivate makes the Automation inactive and ends the Enrollments in flight (ADR 0212): it stops
// new Enrollments, and every active Enrollment moves to exited at the Instance clock's now, in the
// transaction of the deactivation, as an exit does (endActive), so no waiting step of theirs sends;
// a message already claimed goes out. A completed, goal reached, exited or failed Enrollment is left
// as it ended. Deactivating an inactive Automation ends the Enrollments still active, if any. Its
// live version and draft stay. It is authoring: it can only stop sending, never start it. An
// archived Automation is read-only: ErrArchived.
func (m *Module) Deactivate(ctx context.Context, s *ent.Scoped, id int64) (Deactivated, error) {
	var ended int
	a, err := m.life.DeactivateThen(ctx, s, id, func(ctx context.Context, ts *ent.Scoped, _ events.Publisher) (err error) {
		if err := clearSegmentObservation(ctx, ts, id); err != nil {
			return err
		}
		ended, err = endActive(ctx, ts, m.bus, id, m.now())
		return err
	})
	if err != nil {
		return Deactivated{}, err
	}
	return Deactivated{Automation: a, Ended: ended}, nil
}
