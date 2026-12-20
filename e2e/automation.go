//go:build e2e

package e2e

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
	"github.com/getsphericon/sphericon/internal/vocabulary/eventmatcher"
)

// kindKey is the key that names the type of a tagged JSON object (a condition, a schedule).
const kindKey = "kind"

// Automation is what a scenario chooses about an Automation: one email step, no waits.
type Automation struct {
	TriggerEvent string
	Subject      string
	// Text is the paragraph of the step's document of Email blocks; merge tags are allowed. The
	// server renders the body from the document (ADR 0218).
	Text string
	// PreviewText is the line an inbox shows after the subject; "" for none.
	PreviewText string
	// Topic is the Topic the Automation belongs to (ADR 0276); "" for none.
	Topic externalapi.EntityId
}

// PublishAutomation creates an Automation with a single email step (no wait steps, so
// the email goes out as soon as a Contact is enrolled) and publishes it. It returns the
// Automation's id.
func (w *Workspace) PublishAutomation(a Automation) externalapi.EntityId {
	w.t.Helper()
	in := &externalapi.CreateAutomationInput{
		Trigger: eventTrigger(a.TriggerEvent),
		Steps: rootPath(externalapi.AutomationStepInput{OneOf: externalapi.NewEmailStepInputAutomationStepInputSum(
			w.previewedStepInput(a.Subject, a.PreviewText, a.Text),
		)}),
	}
	if a.Topic != "" {
		in.TopicId = externalapi.NewOptNilEntityId(a.Topic)
	}
	return w.publishAutomation("email", in)
}

// publishAutomation creates the Automation, named after its kind, and publishes it: creation
// always stores an inactive Automation, publishing is a separate step. It requires the Automation
// active and returns its id.
func (w *Workspace) publishAutomation(kind string, in *externalapi.CreateAutomationInput) externalapi.EntityId {
	w.t.Helper()
	ctx := w.t.Context()
	in.Name = externalapi.Name("e2e " + kind + " automation " + uniq())
	in.PublicName = externalapi.NewOptName("Your account updates")
	res, err := w.api.AutomationsCreate(ctx, in, externalapi.AutomationsCreateParams{})
	created := ok[externalapi.AutomationResourceHeaders](w.t, "create "+kind+" automation", res, err)
	// Publishing is conditional on the ETag the Automation was created with (ADR 0222).
	published, err := w.api.AutomationsPublish(ctx, externalapi.AutomationsPublishParams{AutomationId: created.Response.ID, IfMatch: created.ETag})
	got := ok[externalapi.AutomationsGetOKHeaders](w.t, "publish "+kind+" automation", published, err).Response
	require.Equal(w.t, externalapi.AutomationActivityStateActive, got.ActivityState)
	return got.ID
}

func eventSelection[T any, PT interface {
	*T
	json.Unmarshaler
}](action string) T {
	selection, err := convert.Document[T, PT](eventmatcher.Matcher{Action: action}.Selection())
	if err != nil {
		panic(err)
	}
	return selection
}

// eventTrigger is the Trigger on the Event action, with no filter.
func eventTrigger(action string) externalapi.AutomationTriggerInput {
	selection := eventSelection[externalapi.AutomationStartSelectionInput](action)
	return externalapi.AutomationTriggerInput{OneOf: externalapi.NewEventTriggerInputAutomationTriggerInputSum(
		externalapi.EventTriggerInput{Kind: externalapi.EventTriggerInputKindEvent, Selection: selection},
	)}
}

// EffectsAutomation is what a scenario chooses about an Automation of three Steps: a Set field that
// copies an Event property into a Custom field, an Enroll in a second Automation, and a Notify of the
// Workspace's owner (ADR 0125).
type EffectsAutomation struct {
	TriggerEvent string
	// Field is the Custom field's key and Property the Event property it copies.
	Field, Property string
	// Next is the Automation the Contact is enrolled in.
	Next externalapi.EntityId
	// NoticeText is the text of the owner's Notice.
	NoticeText string
}

// PublishEffectsAutomation creates the Automation of a, with the Steps in the order of its fields, and
// publishes it. It returns its id.
func (w *Workspace) PublishEffectsAutomation(a EffectsAutomation) externalapi.EntityId {
	w.t.Helper()
	copied := externalapi.NewSetFieldStepPropertyInputSetFieldStepValueInputSum(externalapi.SetFieldStepPropertyInput{
		Kind: externalapi.SetFieldStepPropertyInputKindProperty, Key: a.Property,
		Subject: externalapi.StepPropertySourceInput{OneOf: externalapi.NewTriggerSourceInputStepPropertySourceInputSum(
			externalapi.TriggerSourceInput{Kind: externalapi.TriggerSourceInputKindTrigger})},
	})
	return w.publishAutomation("effects", &externalapi.CreateAutomationInput{
		Trigger: eventTrigger(a.TriggerEvent),
		Steps: rootPath(
			externalapi.AutomationStepInput{OneOf: externalapi.NewSetFieldStepInputAutomationStepInputSum(externalapi.SetFieldStepInput{
				Type: externalapi.SetFieldStepInputTypeSetField, Field: a.Field, Value: externalapi.SetFieldStepValueInput{OneOf: copied},
			})},
			externalapi.AutomationStepInput{OneOf: externalapi.NewEnrollStepInputAutomationStepInputSum(
				externalapi.EnrollStepInput{Type: externalapi.EnrollStepInputTypeEnroll, AutomationId: a.Next})},
			externalapi.AutomationStepInput{OneOf: externalapi.NewNotifyStepInputAutomationStepInputSum(externalapi.NotifyStepInput{
				Type: externalapi.NotifyStepInputTypeNotify, MembershipIds: []externalapi.EntityId{w.ownerMembershipID()}, Text: a.NoticeText})},
		),
	})
}

// ownerMembershipID is the Membership of the User who created the Workspace.
func (w *Workspace) ownerMembershipID() externalapi.EntityId {
	w.t.Helper()
	members, err := w.site.SiteMembershipsList(w.t.Context(), siteapi.SiteMembershipsListParams{WorkspaceId: w.workspaceID})
	require.NoError(w.t, err)
	for i := range members {
		if string(members[i].Email) == w.OwnerEmail {
			return externalapi.EntityId(members[i].ID)
		}
	}
	require.FailNow(w.t, "the owner is no member of the Workspace")
	return ""
}

// NoticeSubject is the subject of the Notice a Notify step of the Automation sends the owner, as the
// System sender words it.
func (w *Workspace) NoticeSubject(automation externalapi.EntityId) string {
	w.t.Helper()
	got, err := w.api.AutomationsGet(w.t.Context(), externalapi.AutomationsGetParams{AutomationId: automation})
	require.NoError(w.t, err)
	return fmt.Sprintf("%s: the automation %q has news for you", w.Name, got.Response.Name)
}

// ContactLink is the link a Notice gives to the Contact's page in the app.
func (w *Workspace) ContactLink(contact externalapi.EntityId) string {
	return fmt.Sprintf("%s/workspaces/%s/contacts/%s", w.env.BaseURL, w.workspaceID, contact)
}

// ImportContactWithField upserts a Contact with a Custom field value: the first value of a new key
// puts the field in the Workspace's catalogue. It returns the Contact's id.
func (w *Workspace) ImportContactWithField(email, key, value string) externalapi.EntityId {
	w.t.Helper()
	raw, err := json.Marshal(value)
	require.NoError(w.t, err)
	return w.upsertContacts(externalapi.UpsertContactInput{
		Email:        externalapi.NewOptNilEmailAddress(externalapi.EmailAddress(email)),
		CustomFields: externalapi.NewOptNilJsonObject(externalapi.JsonObject{key: raw}),
	})[0].ContactId.Value
}

// ContactField is what the Contact's Custom field holds, read through the API as the JSON text of its
// value; "" when it holds none.
func (w *Workspace) ContactField(contact externalapi.EntityId, key string) string {
	w.t.Helper()
	got, err := w.api.ContactsGet(w.t.Context(), externalapi.ContactsGetParams{ContactId: contact})
	require.NoError(w.t, err)
	return string(got.Response.CustomFields.Value[key])
}

// HTTPAutomation is what a scenario chooses about an Automation that calls a Hook and then
// sends one email.
type HTTPAutomation struct {
	TriggerEvent string
	Hook         *Hook
	// Body is the Liquid JSON body of the HTTP step.
	Body string
	// Subject and the text of the email step that follows the HTTP step.
	Subject   string
	EmailText string
}

// PublishHTTPAutomation creates an Automation whose first step POSTs to the Hook (signed
// when the Hook has a secret) and whose second step is an email, and publishes it.
func (w *Workspace) PublishHTTPAutomation(a HTTPAutomation) {
	w.t.Helper()
	httpStep := externalapi.HttpStepInput{
		Name: "hook",
		URL:  externalapi.NewOptString(a.Hook.URL),
		Body: a.Body,
	}
	if a.Hook.Secret != "" {
		httpStep.Secret = externalapi.NewOptString(a.Hook.Secret)
	}
	w.publishAutomation("http", &externalapi.CreateAutomationInput{
		Trigger: eventTrigger(a.TriggerEvent),
		Steps: rootPath(
			externalapi.AutomationStepInput{OneOf: externalapi.NewHttpStepInputAutomationStepInputSum(httpStep)},
			w.emailStep(a.Subject, a.EmailText),
		),
	})
}

// KeyedAutomation is what a scenario chooses about an Automation keyed by an Event property (ADR
// 0165): one email step, then a month's wait that keeps each Enrollment active, ended early by the
// exit event.
type KeyedAutomation struct {
	TriggerEvent string
	// Key is the property of the trigger event each Enrollment runs for, one per value.
	Key       string
	ExitEvent string
	// Subject may name the Enrollment's event (`{{ event.properties.order_id }}`).
	Subject string
}

// PublishKeyedAutomation creates the keyed Automation and publishes it. It returns its id.
func (w *Workspace) PublishKeyedAutomation(a KeyedAutomation) externalapi.EntityId {
	w.t.Helper()
	return w.publishAutomation("keyed", &externalapi.CreateAutomationInput{
		Trigger: externalapi.AutomationTriggerInput{OneOf: externalapi.NewEventTriggerInputAutomationTriggerInputSum(externalapi.EventTriggerInput{
			Kind: externalapi.EventTriggerInputKindEvent, Selection: eventSelection[externalapi.AutomationStartSelectionInput](a.TriggerEvent), EnrollmentKey: externalapi.NewOptString(a.Key),
		})},
		ExitEvents: []externalapi.AutomationExitMatcherInput{{Selection: eventSelection[externalapi.AutomationExitSelectionInput](a.ExitEvent)}},
		Steps: rootPath(
			w.emailStep(a.Subject, "Thank you for your order"),
			externalapi.AutomationStepInput{OneOf: externalapi.NewWaitStepInputAutomationStepInputSum(externalapi.WaitStepInput{
				Type: externalapi.WaitStepInputTypeWait, Seconds: 30 * 24 * 3600,
			})},
		),
	})
}

// EnrollmentsByKey is the status of each Enrollment of the Automation, by its key value, read
// through the public API.
func (w *Workspace) EnrollmentsByKey(automationID externalapi.EntityId) map[string]externalapi.EnrollmentProgressState {
	w.t.Helper()
	listed, err := w.api.EnrollmentsList(w.t.Context(), externalapi.EnrollmentsListParams{AutomationId: automationID})
	require.NoError(w.t, err, "list enrollments")
	byKey := map[string]externalapi.EnrollmentProgressState{}
	for i := range listed.Items {
		byKey[listed.Items[i].KeyValue.Or("")] = listed.Items[i].ProgressState
	}
	return byKey
}

// rootPath is a version's Steps as a write sends them: the root path, its id and theirs left to
// the server.
func rootPath(steps ...externalapi.AutomationStepInput) externalapi.OptAutomationPathInput {
	return externalapi.NewOptAutomationPathInput(externalapi.AutomationPathInput{Steps: steps})
}

// emailStep is an email step of the subject and a document of one paragraph of text, as a member
// of the Step union.
func (w *Workspace) emailStep(subject, text string) externalapi.AutomationStepInput {
	return externalapi.AutomationStepInput{OneOf: externalapi.NewEmailStepInputAutomationStepInputSum(w.emailStepInput(subject, text))}
}

// emailStepInput is an email step of the subject and a document of one paragraph of text.
func (w *Workspace) emailStepInput(subject, text string) externalapi.EmailStepInput {
	return w.previewedStepInput(subject, "", text)
}

// previewedStepInput is an email step of the subject, the preview text and a document of Email
// blocks of one paragraph of text (ADR 0218), in the Brand kit's style, which a step written
// without one takes.
func (w *Workspace) previewedStepInput(subject, previewText, text string) externalapi.EmailStepInput {
	w.t.Helper()
	block, err := json.Marshal(map[string]any{
		"type":    "paragraph",
		"content": []any{map[string]any{"type": "text", "text": text, "styles": map[string]any{}}},
	})
	require.NoError(w.t, err)
	var doc []externalapi.EmailBlock
	require.NoError(w.t, json.Unmarshal([]byte("["+string(block)+"]"), &doc), "the document is an array of blocks")
	return externalapi.EmailStepInput{
		Subject: subject, PreviewText: externalapi.NewOptPreviewText(externalapi.PreviewText(previewText)),
		Doc: externalapi.NewOptNilEmailBlockArray(doc),
	}
}

// RecordEvent records an event for the Contact with the given email through the
// public API. Ingest is accept-then-process: observe the effect with Inbox.Wait.
func (w *Workspace) RecordEvent(email, action string) {
	w.t.Helper()
	w.recordEvent(email, action, externalapi.OptNilJsonObject{})
}

// RecordEventWith records an event with the properties for the Contact with the given email
// through the public API, each property a string. Ingest is accept-then-process: observe the effect
// with Inbox.Wait.
func (w *Workspace) RecordEventWith(email, action string, properties map[string]string) {
	w.t.Helper()
	props := externalapi.JsonObject{}
	for key, value := range properties {
		raw, err := json.Marshal(value)
		require.NoError(w.t, err)
		props[key] = raw
	}
	w.recordEvent(email, action, externalapi.NewOptNilJsonObject(props))
}

// recordEvent records the event, with its properties if any, for the Contact with the email.
func (w *Workspace) recordEvent(email, action string, properties externalapi.OptNilJsonObject) {
	w.t.Helper()
	recorded, err := w.api.EventsCreate(w.t.Context(), &externalapi.RecordEventsInput{
		Events: []externalapi.EventInput{{
			SubjectId:  "subject-" + email,
			Action:     action,
			Email:      externalapi.NewOptNilEmailAddress(externalapi.EmailAddress(email)),
			Properties: properties,
		}},
	}, externalapi.EventsCreateParams{})
	require.NoError(w.t, err, "record event")
	for i := range recorded.Results {
		r := &recorded.Results[i]
		require.True(w.t, r.Error.IsNull(), "record event: %+v", r.Error.Value)
	}
}

// OpenMail opens a tracked email the way a mail client does: it loads the open pixel from the
// email's HTML, and requires success. The open is recorded asynchronously, so a scenario observes
// its effect (an Automation's email) with Inbox.Wait.
func (w *Workspace) OpenMail(msg Message) {
	w.t.Helper()
	pixel := msg.Image("/e/o/")
	require.NotEmpty(w.t, pixel, "the email %q carries an open pixel", msg.Subject)
	status, _ := w.browse(http.DefaultClient, pixel)
	require.Equal(w.t, http.StatusOK, status, "open pixel %s", pixel)
}

// BranchAutomation is what a scenario chooses about an Automation that sends each Enrollment down a
// path by a property of the Event that began it (ADR 0124): a Branch whose one path holds when the
// property Key equals Value and sends PathSubject, whose otherwise sends OtherwiseSubject, and an
// email after the Branch, AfterSubject, that both paths' Contacts receive.
type BranchAutomation struct {
	TriggerEvent     string
	Key, Value       string
	PathSubject      string
	OtherwiseSubject string
	AfterSubject     string
}

// PublishBranchAutomation creates the Automation with its Branch through the public API and
// publishes it.
func (w *Workspace) PublishBranchAutomation(a BranchAutomation) {
	w.t.Helper()
	leaf, err := json.Marshal(map[string]any{
		kindKey: "group", "combinator": "and", "entries": []any{map[string]any{
			kindKey: "property", "of": map[string]any{kindKey: "trigger"}, "key": a.Key,
			"test": map[string]any{kindKey: "text", "operator": "eq", "value": a.Value},
		}},
	})
	require.NoError(w.t, err)
	cond := conditionOf[externalapi.BranchConditionInput](w.t, string(leaf))
	branch := externalapi.BranchStepInput{
		Type: externalapi.BranchStepInputTypeBranch,
		Paths: []externalapi.BranchPathInput{{
			Condition: cond,
			Steps:     []externalapi.PathStepInput{{OneOf: externalapi.NewEmailStepInputPathStepInputSum(w.emailStepInput(a.PathSubject, a.PathSubject))}},
		}},
		Otherwise: externalapi.AutomationPathInput{Steps: []externalapi.AutomationStepInput{w.emailStep(a.OtherwiseSubject, a.OtherwiseSubject)}},
	}
	w.publishAutomation("branch", &externalapi.CreateAutomationInput{
		Trigger: eventTrigger(a.TriggerEvent),
		Steps: rootPath(
			externalapi.AutomationStepInput{OneOf: externalapi.NewBranchStepInputAutomationStepInputSum(branch)},
			w.emailStep(a.AfterSubject, a.AfterSubject),
		),
	})
}

// WaitForEventAutomation is what a scenario chooses about an Automation that waits for an Event
// after it enrolls a Contact (ADR 0124): a Wait for event named Name on Awaited for Timeout, whose
// arrived path sends ArrivedSubject with the text ArrivedText, which may print the awaited Event as
// `{{ awaited.<Name>.properties.<key> }}` (ADR 0136), and whose timed out path sends
// TimedOutSubject, then an email after it, AfterSubject, that both paths' Contacts receive.
type WaitForEventAutomation struct {
	TriggerEvent    string
	Name            string
	Awaited         string
	Timeout         time.Duration
	ArrivedSubject  string
	ArrivedText     string
	TimedOutSubject string
	AfterSubject    string
}

// PublishWaitForEventAutomation creates the Automation with its Wait for event through the public
// API and publishes it. It returns its id.
func (w *Workspace) PublishWaitForEventAutomation(a WaitForEventAutomation) externalapi.EntityId {
	w.t.Helper()
	wait := externalapi.WaitForEventStepInput{
		Type:           externalapi.WaitForEventStepInputTypeWaitForEvent,
		Name:           externalapi.StepName(a.Name),
		TimeoutSeconds: narrow.Int32(int64(a.Timeout / time.Second)),
		Awaits: externalapi.WaitForEventAwaitsInput{OneOf: externalapi.NewAwaitedEventInputWaitForEventAwaitsInputSum(
			externalapi.AwaitedEventInput{Kind: externalapi.AwaitedEventInputKindEvent, Matchers: []externalapi.WaitEventMatcherInput{{Selection: eventSelection[externalapi.AutomationWaitSelectionInput](a.Awaited)}}},
		)},
		Arrived:  externalapi.AutomationPathInput{Steps: []externalapi.AutomationStepInput{w.emailStep(a.ArrivedSubject, a.ArrivedText)}},
		TimedOut: externalapi.AutomationPathInput{Steps: []externalapi.AutomationStepInput{w.emailStep(a.TimedOutSubject, a.TimedOutSubject)}},
	}
	return w.publishAutomation("wait for event", &externalapi.CreateAutomationInput{
		Trigger: eventTrigger(a.TriggerEvent),
		Steps: rootPath(
			externalapi.AutomationStepInput{OneOf: externalapi.NewWaitForEventStepInputAutomationStepInputSum(wait)},
			w.emailStep(a.AfterSubject, a.AfterSubject),
		),
	})
}

// WaitingContacts are the Contacts whose active Enrollment in the Automation stands on a Step that
// holds it until a moment (a wait, or a Wait for event until its timeout), read through the public
// API in the order it lists them.
func (w *Workspace) WaitingContacts(automationID externalapi.EntityId) []externalapi.EntityId {
	w.t.Helper()
	listed, err := w.api.EnrollmentsList(w.t.Context(), externalapi.EnrollmentsListParams{
		AutomationId: automationID, ProgressState: externalapi.NewOptEnrollmentProgressState(externalapi.EnrollmentProgressStateActive),
	})
	require.NoError(w.t, err, "list enrollments")
	var waiting []externalapi.EntityId
	for i := range listed.Items {
		if listed.Items[i].ResumeAt.Set {
			waiting = append(waiting, listed.Items[i].ContactId)
		}
	}
	return waiting
}
