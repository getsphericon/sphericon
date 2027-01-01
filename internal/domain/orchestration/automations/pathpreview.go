package automations

import (
	"context"
	"maps"
	"net/http"
	"net/url"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/stateless/arrival"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/httpcall"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/datetrigger"
	"github.com/getsphericon/sphericon/internal/vocabulary/ruleaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/tagname"
	"github.com/getsphericon/sphericon/libs/calendar/localcalendar"
)

// WaitOutcome is what the author assumes of a Wait for event in a preview: that the awaited event
// arrives, or that the wait times out.
type WaitOutcome string

const (
	WaitArrived  WaitOutcome = "arrived"
	WaitTimedOut WaitOutcome = "timed_out"
)

// PathPreviewInput selects the version and supplies the assumptions only the author can make.
type PathPreviewInput struct {
	ContactID    int64
	Draft        bool
	WaitOutcomes map[string]WaitOutcome
	HTTPSamples  map[string]map[string]any
	// AwaitedSamples are the properties of the Event each Wait for event assumed to arrive keeps, by the
	// Step's name.
	AwaitedSamples  map[string]map[string]any
	EventProperties map[string]any
}

type PathPreviewResult struct {
	Steps          []PathPreviewStep
	NextOccurrence *time.Time
	KeyValue       *string
}

type PathPreviewStep struct {
	StepID             automationstep.ID
	Kind               automationstep.Kind
	ReachedAt          time.Time
	DueAt              *time.Time
	WentOn             *automationstep.WentOn
	PathID             *automationstep.ID
	BranchOutcomes     map[string]conditiontree.Truth
	HTTPHost           *string
	Send               *outboundmessages.PreviewSend
	TargetAutomationID *int64
	EntryVerdict       *EntryVerdict
	Field              *string
	FieldValue         map[string]any
	RecipientIDs       []int64
	Notification       *string
	// EffectReason is why an Enroll, Set field or Notify step would be skipped.
	EffectReason *automationstep.SkipReason
}

// EntryVerdict is what an Enroll step did with the entry into its target: enrolled the Contact, or
// skipped the entry for the step's skip reason.
type EntryVerdict string

const (
	EntryEnrolled EntryVerdict = "enrolled"
	EntrySkipped  EntryVerdict = "skipped"
)

// PathPreview walks the version using the same Branch, Split, and wait decisions as Step
// execution. The run-shaped value supplies render bindings and is never persisted.
func (m *Module) PathPreview(ctx context.Context, s *scoped.Scoped, automationID int64, in PathPreviewInput) (PathPreviewResult, error) {
	a, err := m.Get(ctx, s, automationID)
	if err != nil {
		return PathPreviewResult{}, err
	}
	v := a.LiveVersion()
	if in.Draft {
		v = a.DraftVersion()
	}
	if v == nil {
		return PathPreviewResult{}, ErrNoVersion
	}
	if trigger, event := TriggerOf(v).(EventTrigger); event {
		if err := validateStartMatcher(trigger.Matcher); err != nil {
			return PathPreviewResult{}, err
		}
	}
	c, err := s.Contact().Get(ctx, in.ContactID)
	if err != nil {
		return PathPreviewResult{}, db.NotFoundAs(err, ErrContactNotFound)
	}
	calendar, err := calendarOf(ctx, s, c)
	if err != nil {
		return PathPreviewResult{}, err
	}
	last, err := s.AutomationRun().Query().
		Where(automationrun.AutomationID(a.ID), automationrun.ContactID(c.ID)).
		Order(ent.Desc(automationrun.FieldOrdinal)).Select(automationrun.FieldOrdinal).First(ctx)
	if err != nil && !ent.IsNotFound(err) {
		return PathPreviewResult{}, err
	}
	ordinal := 1
	if last != nil {
		ordinal = last.Ordinal + 1
	}
	now := m.now()
	props := events.BoundedProperties(in.EventProperties)
	key, err := previewKey(ctx, s, c.ID, v.EnrollmentKey, in.EventProperties)
	if err != nil {
		return PathPreviewResult{}, err
	}
	out := PathPreviewResult{KeyValue: key}
	var occurrence *datetrigger.StoredOccurrence
	if v.TriggerDate != nil {
		next, err := previewOccurrence(*v.TriggerDate, calendar, now)
		if err != nil {
			return PathPreviewResult{}, err
		}
		if next != nil {
			out.NextOccurrence = &next.At
			occurrence = new(datetrigger.Stored(v.TriggerDate.Occurrence(next.Year)))
		}
		props = nil
	}
	run := ent.AutomationRun{
		ContactID: c.ID, AutomationID: a.ID, VersionID: v.ID, Ordinal: ordinal,
		EventProperties: props, EventAction: new(v.TriggerAction), KeyValue: out.KeyValue, Occurrence: occurrence,
	}
	walk := previewWalk{
		counts: outboundmessages.PreviewCounts{},
		input:  in, automation: a, contact: c, calendar: calendar, run: &run, version: v.Version,
		at: now, kept: outboundmessages.Kept{Awaited: map[string]outboundmessages.AwaitedEvent{}, HTTP: map[string]outboundmessages.KeptResponse{}},
		awaited: map[string]map[string]any{}, http: map[string]map[string]any{}, messages: map[automationstep.ID]condition.SentMessage{},
		projected: condition.ProjectedContact{Tags: map[string]bool{}},
	}
	index := automationstep.NewIndex(v.Steps)
	for st, ok := automationstep.First(v.Steps); ok; {
		step, err := m.previewStep(ctx, s, &walk, st)
		if err != nil {
			return PathPreviewResult{}, err
		}
		out.Steps = append(out.Steps, step)
		switch {
		case st.Kind() == automationstep.KindEnd || (step.Send != nil && step.Send.StopsPath):
			return out, nil
		case step.PathID != nil:
			st, ok = index.Enter(*step.PathID)
		default:
			st, ok = index.Next(st.ID)
		}
	}
	return out, nil
}

type previewWalk struct {
	counts     outboundmessages.PreviewCounts
	input      PathPreviewInput
	automation *ent.Automation
	contact    *ent.Contact
	calendar   automationstep.Contact
	run        *ent.AutomationRun
	version    int
	at         time.Time
	kept       outboundmessages.Kept
	awaited    map[string]map[string]any
	http       map[string]map[string]any
	messages   map[automationstep.ID]condition.SentMessage
	projected  condition.ProjectedContact
	optOuts    []ruleaction.OptOutMember
}

func (m *Module) previewStep(ctx context.Context, s *scoped.Scoped, walk *previewWalk, st *automationstep.Step) (PathPreviewStep, error) {
	out := PathPreviewStep{StepID: st.ID, Kind: st.Kind(), ReachedAt: walk.at}
	due, err := arrival.Arrive(st, walk.at, arrival.Facts{
		Contact: func() (automationstep.Contact, error) { return walk.calendar, nil },
		Message: awaitedBy(st, func(awaited automationstep.AwaitedMessage) (arrival.Heard, error) {
			message := walk.messages[awaited.Step]
			return arrival.Heard{Tracked: message.Tracked}, nil
		}),
	})
	if err != nil {
		return out, err
	}
	out.DueAt, out.WentOn = arrival.RecordedDue(due), arrival.WentOn(due)
	switch p := st.Payload.(type) {
	case automationstep.Branch:
		truths, err := m.conditions.Outcomes(ctx, s, condition.OutcomesInput{
			ContactID: walk.contact.ID, Conditions: p.Conditions(), Properties: walk.run.EventProperties, Awaited: walk.awaited, HTTP: walk.http,
			Messages: walk.messages, Projected: &walk.projected,
		})
		if err != nil {
			return out, err
		}
		taken := chosen(p, truths)
		out.PathID, out.BranchOutcomes = &taken.id, branchOutcomes(taken.outcomes)
	case automationstep.Split:
		out.PathID = new(p.At(automationstep.Draw(walk.contact.ID, st.ID, splitRound(walk.run))))
	case automationstep.WaitForEvent:
		out.PathID = arrival.DecidedPath(due)
		if out.PathID == nil {
			walk.assumeWait(st.ID, p, &out)
		}
	case automationstep.Wait, automationstep.WaitUntil:
		if out.DueAt != nil {
			walk.at = *out.DueAt
		}
	case automationstep.HTTP:
		opened, err := httpcall.Open(m.cipher, p.Call)
		if err != nil {
			return out, err
		}
		u, err := url.Parse(opened.URL)
		if err != nil {
			return out, err
		}
		out.HTTPHost = new(u.Hostname())
		if body, ok := walk.input.HTTPSamples[p.Name]; ok {
			body = events.BoundedProperties(body)
			walk.http[p.Name] = body
			walk.kept.HTTP[p.Name] = outboundmessages.KeptResponse{Status: http.StatusOK, Body: body}
		}
	case automationstep.Sending:
		content, err := (SendStep{Step: *st}).Content()
		if err != nil {
			return out, err
		}
		req := (messageStep{automation: walk.automation, run: walk.run, version: walk.version, step: st, contact: walk.contact}).request(walk.kept, content, outboundmessages.Waited{})
		message, err := m.out.PreviewAutomationStep(ctx, s, outboundmessages.PreviewAutomationStepInput{
			Request: req, At: walk.at, OptOuts: walk.optOuts, Counts: walk.counts,
		})
		if err != nil {
			return out, err
		}
		out.Send = &message
		walk.messages[st.ID] = condition.SentMessage{Tracked: message.Tracked}
		if message.DeferredUntil != nil {
			walk.at = *message.DeferredUntil
		}
	case automationstep.ApplyTag:
		walk.projected.Tags[tagname.Key(p.Tag)] = true
	case automationstep.RemoveTag:
		walk.projected.Tags[tagname.Key(p.Tag)] = false
	case automationstep.OptOut:
		walk.optOuts = append(walk.optOuts, ruleaction.OptOutMember(p))
	case automationstep.SetField:
		out.Field = &p.Field
		out.FieldValue, out.EffectReason, err = m.checks.previewField(ctx, s, p, walk)
		if err != nil {
			return out, err
		}
	case automationstep.Enroll:
		out.TargetAutomationID = &p.AutomationID
		skip, err := m.previewEntry(ctx, s, walk, p.AutomationID)
		if err != nil {
			return out, err
		}
		out.EntryVerdict, out.EffectReason = new(EntryEnrolled), skip
		if skip != nil {
			out.EntryVerdict = new(EntrySkipped)
		}
	case automationstep.Notify:
		notify, err := m.checks.previewNotify(ctx, s, walk, p)
		if err != nil {
			return out, err
		}
		out.RecipientIDs, out.Notification = notify.RecipientIDs, notify.Text
		if !notify.Queued() {
			out.EffectReason = new(notify.StepReason())
		}
	case automationstep.End:
	}
	return out, nil
}

// assumeWait goes down the path the author assumed of a Wait for event, the timeout's when they assumed
// nothing. One on an Event assumed to arrive keeps the author's sample of it, an Event of the first
// action it awaits, and nothing without a sample.
func (walk *previewWalk) assumeWait(stepID automationstep.ID, wait automationstep.WaitForEvent, out *PathPreviewStep) {
	switch walk.input.WaitOutcomes[stepID.String()] {
	case WaitArrived:
		out.PathID = &wait.Arrived.ID
		if awaited, ok := wait.Message(); ok {
			message := walk.messages[awaited.Step]
			switch awaited.Engagement {
			case conditiontree.MessageOpened:
				message.Opened = true
			case conditiontree.MessageClicked:
				message.Clicked = true
			}
			walk.messages[awaited.Step] = message
		} else if props, ok := walk.input.AwaitedSamples[wait.Name]; ok {
			props = events.BoundedProperties(props)
			walk.awaited[wait.Name] = props
			walk.kept.Awaited[wait.Name] = outboundmessages.AwaitedEvent{Action: wait.Actions()[0], Properties: props}
		}
		return
	case WaitTimedOut:
		// The timeout's path, taken after the switch as for no assumption.
	}
	out.PathID = &wait.TimedOut.ID
	if out.DueAt != nil {
		walk.at = *out.DueAt
	}
}

func (m *DefinitionChecks) previewField(ctx context.Context, s *scoped.Scoped, p automationstep.SetField, walk *previewWalk) (fieldValue map[string]any, skip *automationstep.SkipReason, err error) {
	props := walk.run.EventProperties
	switch p.Value.Source {
	case conditiontree.SourceHttp:
		props = walk.http[p.Value.Name]
	case conditiontree.SourceAwaited:
		props = walk.awaited[p.Value.Name]
	case conditiontree.SourceTrigger, "":
	}
	write := contacts.FieldWrite{Set: ruleaction.SetFieldMember(p), Source: props}
	value, err := m.people.PreviewFieldWrite(ctx, s, write)
	if reason, skipped := rules.FieldWriteSkip(err); skipped {
		return nil, new(reason), nil
	}
	if err != nil {
		return nil, nil, err
	}
	if walk.projected.Fields == nil {
		walk.projected.Fields = maps.Clone(walk.contact.CustomFields)
		if walk.projected.Fields == nil {
			walk.projected.Fields = map[string]any{}
		}
		walk.contact.CustomFields = walk.projected.Fields
	}
	var written any
	if value == nil {
		delete(walk.projected.Fields, p.Field)
	} else {
		written = *value
		walk.projected.Fields[p.Field] = written
	}
	walk.calendar.Dates = contacts.DatesOf(walk.contact)
	return map[string]any{"value": written}, nil, nil
}

// previewEntry is the reason an Enroll step would skip the entry into target, nil when it would enroll.
func (m *Module) previewEntry(ctx context.Context, s *scoped.Scoped, walk *previewWalk, target int64) (*automationstep.SkipReason, error) {
	a, err := m.Get(ctx, s, target)
	if err != nil {
		return nil, err
	}
	reason := enrollmentTargetSkip(a)
	if reason != "" {
		return &reason, nil
	}
	v := a.LiveVersion()
	key, err := previewKey(ctx, s, walk.contact.ID, v.EnrollmentKey, walk.run.EventProperties)
	if err != nil {
		return nil, err
	}
	o := origin{
		Cause: noCause{}, OccurredAt: walk.at, Chain: []int64{walk.automation.ID}, KeyValue: key,
	}
	verdict, err := judgeEntry(ctx, s, v, walk.contact.ID, o)
	if err != nil || verdict.reason == "" {
		return nil, err
	}
	if err := checkEnrollStepSkip(verdict.reason); err != nil {
		return nil, err
	}
	return &verdict.reason, nil
}

func previewOccurrence(d datetrigger.Date, cal automationstep.Contact, now time.Time) (*localcalendar.Occurrence, error) {
	schedule, err := d.Schedule()
	if err != nil {
		return nil, err
	}
	date, ok := d.Field.Of(cal.Dates, cal.Workspace)
	if !ok {
		return nil, nil
	}
	next, ok := schedule.Next(date, now, cal.Zone)
	if !ok {
		return nil, nil
	}
	return &next, nil
}
