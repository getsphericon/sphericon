package scopegen

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
)

// Enum is the Decls of a file that declares a string enum of the contract in a core package, so the
// package reads the contract's vocabulary without importing a surface's generated code (ADR 0061).
type Enum struct {
	// Schema is the component schema of the enum.
	Schema string
	// Doc is the comment over the type, or over the constants when there is no type, one line per
	// element.
	Doc []string
	// Type is the Go type; each value is the constant Prefix+valueName, in the contract's order. With
	// no Type the constants are untyped, for a vocabulary whose values share their fields with values
	// outside it (a System event's action and a customer's own), and the list is a []string.
	Type, Prefix string
	// List, when set, also declares a slice of every value under that name, commented by ListDoc.
	List    string
	ListDoc []string
}

// Decls renders the type, its constants and the list.
func (e Enum) Decls(doc Document) (string, error) {
	values, err := enumValues(doc, e.Schema)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	writeDoc(&b, e.Doc)
	listType := "string"
	if e.Type != "" {
		listType = e.Type
		fmt.Fprintf(&b, "type %s string\n\n", e.Type)
	} else if len(e.Doc) > 0 {
		b.WriteString("//\n")
	}
	fmt.Fprintf(&b, "// The values of the contract's %s enum, in its order.\nconst (\n", e.Schema)
	idents := make([]string, len(values))
	for i, v := range values {
		idents[i] = e.Prefix + enumName(v)
		fmt.Fprintf(&b, "\t%s %s = %q\n", idents[i], e.Type, v)
	}
	b.WriteString(")\n")
	if e.List != "" {
		b.WriteString("\n")
		writeLiteral(&b, e.ListDoc, e.List, "[]"+listType, idents)
	}
	return b.String(), nil
}

// kindType is the Go type of the enums that say what kind of thing their package is about.
const kindType = "Kind"

// FormObservations keeps the form document and report vocabulary aligned with Collect.
var FormObservations = Table{
	Spec: "openapi/collect.openapi.json", Out: "internal/vocabulary/onsiteformdef/observations_gen.go", Package: "onsiteformdef",
	Decls: joined(
		Enum{Schema: "OnsiteFormObservationKind", Type: "ObservationKind", Prefix: "Observation"},
	),
}

// OnsiteFormRules keeps the enums of an On-site form's rules, which the stored document reads, on
// the contract's.
var OnsiteFormRules = Table{
	Spec: siteSpec, Out: "internal/vocabulary/onsiteformdef/rules_gen.go", Package: "onsiteformdef",
	Decls: joined(
		Enum{Schema: "SiteOnsiteFormDevice", Type: "Device", Prefix: "Device", List: "Devices", Doc: []string{"Device is the kind of device a form is shown on, when its rules narrow it.", "The Rules of a form leave it empty for every device."}, ListDoc: []string{"Devices is every Device, in the contract's order."}},
		Enum{Schema: "FormVisitKind", Type: "Visit", Prefix: "Visit", List: "Visits", Doc: []string{"Visit is whether a form is shown to a new visitor or to a returning one.", "The Rules of a form leave it empty for every visitor."}, ListDoc: []string{"Visits is every Visit, in the contract's order."}},
		Enum{Schema: "SiteOnsiteFormPriority", Type: "Priority", Prefix: "Priority", List: "Priorities", Doc: []string{"Priority is which of the forms that match a page is shown first."}, ListDoc: []string{"Priorities is every Priority, in the contract's order."}},
		Enum{Schema: "SiteOnsiteFormCloseFrequency", Type: "CloseFrequency", Prefix: "Close", List: "CloseFrequencies", Doc: []string{"CloseFrequency is when a form a visitor closed is shown again."}, ListDoc: []string{"CloseFrequencies is every CloseFrequency, in the contract's order."}},
		Enum{Schema: "SiteOnsiteFormURLMatch", Type: "URLMatch", Prefix: "Match", List: "URLMatches", Doc: []string{"URLMatch is how a URLRule compares the page URL with its value."}, ListDoc: []string{"URLMatches is every URLMatch, in the contract's order."}},
	),
}

// AutomationWarnings keeps the diagnostics and their editor settings on the contract.
var AutomationWarnings = Table{
	Spec: siteSpec, Out: "internal/domain/orchestration/automations/warnings_gen.go", Package: "automations",
	Decls: joined(
		Enum{Schema: "AutomationStructuralWarningCode", Type: "WarningCode", Prefix: "Warning"},
		Enum{Schema: "AutomationWarningSetting", Type: "WarningSetting", Prefix: "Setting"},
	),
}

// AttentionReportKinds and AttentionWebhookKinds keep the report and events tied to their public contract.
var AttentionReportKinds = Table{
	Spec: externalSpec, Out: "internal/usecase/needsattentionreport/kinds_gen.go", Package: "needsattentionreport",
	Decls: Enum{Schema: "AttentionKind", Type: kindType, Prefix: "Kind", Doc: []string{"Kind is what a report item is about."}}.Decls,
}

var AttentionWebhookKinds = Table{
	Spec: externalSpec, Out: "internal/infra/events/orchestrationevents/attention_kinds_gen.go", Package: "orchestrationevents",
	Decls: joined(
		Enum{Schema: "AttentionWebhookKind", Type: "AttentionKind", Prefix: "Attention", List: "AttentionKinds", ListDoc: []string{"AttentionKinds is every AttentionKind, in the contract's order."}},
		Enum{Schema: "AttentionWebhookObjectType", Type: "AttentionObjectType", Prefix: "AttentionObject", List: "AttentionObjectTypes", ListDoc: []string{"AttentionObjectTypes is every AttentionObjectType, in the contract's order."}},
	),
}

// ChangeSourceKinds is what made the change a webhook delivery tells of, which a request is marked with
// (ADR 0421).
var ChangeSourceKinds = Table{
	Spec: externalSpec, Out: "internal/vocabulary/changesource/kinds_gen.go", Package: "changesource",
	Decls: Enum{
		Schema: "WebhookChangeSourceKind",
		Doc:    []string{"Kind is what made a change."},
		Type:   kindType,
	}.Decls,
}

// ErasureKinds are the kinds the contact.erased event and its webhook payload carry.
var ErasureKinds = Table{
	Spec: externalSpec, Out: "internal/infra/events/contactevents/erasure_kinds_gen.go", Package: "contactevents",
	Decls: joined(
		Enum{Schema: "ErasureIdentifierKind", Type: "IdentifierKind", Prefix: "IdentifiedBy", Doc: []string{"IdentifierKind is what an Erasure request identified the person by; user_id is the Instance", "erasing the Internal Contact of a deleted User."}},
		Enum{Schema: "ErasureRequesterKind", Type: "RequesterKind", Prefix: "RequestedBy", Doc: []string{"RequesterKind is who asked for an Erasure: a User (Site) or an API token (External, MCP)."}},
	),
}

// OperationEffects is the vocabulary used for MCP tool hints and the send lock (ADR 0182).
var OperationEffects = Table{
	Spec:    externalSpec,
	Out:     "internal/mcpserver/effect_gen.go",
	Package: "mcpserver",
	Decls: Enum{
		Schema: "Effect",
		Type:   "effect",
		Prefix: "effect",
	}.Decls,
}

// SystemEventActions is the actions of the System events in the kernel package systemevent, from
// the contract's SystemEventAction enum: the bus types of the events recorded as System events and
// the actions their Event rows carry. They are untyped, as an Event's action is a string that may
// be a customer's own.
var SystemEventActions = Table{
	Spec:    coreSpec,
	Out:     "internal/vocabulary/systemevent/actions_gen.go",
	Package: systemEventPackage,
	Decls: Enum{
		Schema: "SystemEventAction",
		Doc: []string{
			"The actions of the System events: what sphericon itself records, never a customer, each also",
			"the bus type of the event that records it (TestEverySystemEventIsTheContracts).",
		},
		List:    "Actions",
		ListDoc: []string{"Actions is every System event action, in the contract's order."},
	}.Decls,
}

// ReservedActionPrefixes is the namespaces of an Event's action that belong to the system, from the
// contract's ReservedActionPrefix enum, which the frontend reads too. Untyped, like the actions they
// prefix.
var ReservedActionPrefixes = Table{
	Spec:    coreSpec,
	Out:     "internal/vocabulary/systemevent/reserved_gen.go",
	Package: systemEventPackage,
	Decls: Enum{
		Schema:  "ReservedActionPrefix",
		Prefix:  "ReservedPrefix",
		List:    "ReservedPrefixes",
		ListDoc: []string{"ReservedPrefixes is every namespace a customer's action may not start with, in the contract's order."},
	}.Decls,
}

// InstanceActivityActions is the actions of the Events the Instance records about its own Users and Workspaces.
var InstanceActivityActions = Table{
	Spec:    siteSpec,
	Out:     "internal/vocabulary/systemevent/instance_activity_gen.go",
	Package: systemEventPackage,
	Decls: Enum{
		Schema:  "InstanceActivityAction",
		Type:    "ActivityKind",
		Doc:     []string{"ActivityKind is the action of an Event the Instance records in its Activity Workspace (ADR 0225, ADR 0231)."},
		List:    "ActivityKinds",
		ListDoc: []string{"ActivityKinds is every action recorded by the Instance activity projection."},
	}.Decls,
}

// WebhookOperationalActions names the events delivered only by explicit subscription.
var WebhookOperationalActions = Table{
	Spec: externalSpec, Out: "internal/vocabulary/systemevent/webhook_operational_gen.go", Package: systemEventPackage,
	Decls: Enum{
		Schema:  "WebhookOperationalAction",
		List:    "OperationalWebhookActions",
		ListDoc: []string{"OperationalWebhookActions names every explicit webhook subscription."},
	}.Decls,
}

// AuditActions is the actions of a Workspace's Audit log in the vocabulary package auditaction, from
// the contract's AuditAction enum (ADR 0331).
var AuditActions = Table{
	Spec:    coreSpec,
	Out:     "internal/vocabulary/auditaction/actions_gen.go",
	Package: "auditaction",
	Decls: Enum{
		Schema:  "AuditAction",
		Doc:     []string{"Action is what an Audit entry says was done, as `<entity>.<verb>`."},
		Type:    "Action",
		List:    "Actions",
		ListDoc: []string{"Actions is every Action, in the contract's order."},
	}.Decls,
}

// ProblemCodes is the codes a refusal may carry in the kernel package validation, from the
// contract's ProblemCode enum: a module marks a refusal with one (RefusalError.Coded) so the client
// tells it from the other answers of its status, and the problem package copies it to the answer.
// The whole enum is the vocabulary, migrations_pending included, which the development server's
// schema guard answers with and no refusal carries.
var ProblemCodes = Table{
	Spec:    coreSpec,
	Out:     "internal/kernel/validation/codes_gen.go",
	Package: "validation",
	Decls: Enum{
		Schema: "ProblemCode",
		Doc: []string{
			"Code is why a refusal was made beyond its kind, which a client branches on: a value of the",
			"contract's ProblemCode enum, the answer's `code`.",
		},
		Type:    "Code",
		Prefix:  "Code",
		List:    "Codes",
		ListDoc: []string{"Codes is every Code, in the contract's order."},
	}.Decls,
}

// Weekdays is the days of the week a local time of day counts on, from the contract's Weekday
// enum, so the local calendar reads them from the contract (ADR 0126).
var Weekdays = Table{
	Spec:    siteSpec,
	Out:     "libs/calendar/localcalendar/weekday_gen.go",
	Package: "localcalendar",
	Decls: Enum{
		Schema:  "Weekday",
		Doc:     []string{"Weekday is a day of the week by its ISO name in lower case."},
		Type:    "Weekday",
		List:    "Weekdays",
		ListDoc: []string{"Weekdays is every Weekday, Monday first, in the contract's order."},
	}.Decls,
}

// DateRecurrences is how often a date comes, from the contract's DateRecurrence enum, so the local
// calendar reads its recurrences from the contract (ADR 0126).
var DateRecurrences = Table{
	Spec:    siteSpec,
	Out:     "libs/calendar/localcalendar/recurrence_gen.go",
	Package: "localcalendar",
	Decls: Enum{
		Schema: "DateRecurrence",
		Doc: []string{
			"Recurrence is how often a date comes: Yearly on each anniversary, from the year after the date's",
			"own (a sign-up anniversary starts in year one), or Once on the date itself.",
		},
		Type:    "Recurrence",
		List:    "Recurrences",
		ListDoc: []string{"Recurrences is every Recurrence, in the contract's order."},
	}.Decls,
}

// DateFieldKinds is the kinds of date a Contact holds, the discriminators of the contract's
// DateField union, so a date Trigger and a Wait until store the contract's kinds (ADR 0126).
var DateFieldKinds = Table{
	Spec:    siteSpec,
	Out:     "internal/vocabulary/datetrigger/fieldkind_gen.go",
	Package: "datetrigger",
	Decls: Discriminators{
		Doc: []string{
			"FieldKind is the kind of date a Contact holds: its Birthday, a calendar date already, or a",
			"datetime CustomField of the Workspace, named by its key.",
		},
		Type: "FieldKind",
		Unions: []Union{
			{Schema: "DateField", List: "FieldKinds", Doc: []string{"FieldKinds is every FieldKind, in the contract's order."}},
		},
	}.Decls,
}

// WaitUntilForms is the forms of a Wait until's moment, the discriminators of the contract's
// WaitUntilMoment union, which a stored Wait until keeps its moment under (ADR 0126).
var WaitUntilForms = Table{
	Spec:    siteSpec,
	Out:     "internal/vocabulary/automationstep/form_gen.go",
	Package: "automationstep",
	Decls: Discriminators{
		Doc:    []string{"Form is the form of a Wait until's moment: the `form` it is stored and shown under."},
		Type:   "Form",
		Prefix: "Form",
		Unions: []Union{
			{Schema: "WaitUntilMoment", List: "Forms", Doc: []string{"Forms is every Form, in the contract's order."}},
		},
	}.Decls,
}

// AwaitsKinds is the kinds of what a Wait for event waits for, the discriminators of the
// contract's WaitForEventAwaits union, which a stored Wait for event keeps under `kind` (ADR 0124).
var AwaitsKinds = Table{
	Spec:    siteSpec,
	Out:     "internal/vocabulary/automationstep/awaits_gen.go",
	Package: "automationstep",
	Decls: Discriminators{
		Doc:    []string{"AwaitsKind is what a Wait for event waits for: the `kind` it is stored and shown under."},
		Type:   "AwaitsKind",
		Prefix: "Awaits",
		Unions: []Union{
			{Schema: "WaitForEventAwaits", List: "AwaitsKinds", Doc: []string{"AwaitsKinds is every AwaitsKind, in the contract's order."}},
		},
	}.Decls,
}

// ConditionCombinators is how a condition Group joins its entries, from the
// contract's ConditionCombinator enum.
var ConditionCombinators = Table{
	Spec:    siteSpec,
	Out:     "internal/vocabulary/conditiontree/combinator_gen.go",
	Package: conditionTreePackage,
	Decls: Enum{
		Schema:  "ConditionCombinator",
		Doc:     []string{"Combinator is how a Group joins its entries: And, every entry matches; Or, any entry does."},
		Type:    "Combinator",
		List:    "Combinators",
		ListDoc: []string{"Combinators is every Combinator, in the contract's order."},
	}.Decls,
}

// conditionTreePackage is the kernel package the Condition's generated vocabulary is in.
const conditionTreePackage = "conditiontree"

// systemEventPackage is the kernel package of the System events' vocabulary, which five tables write into.
const systemEventPackage = "systemevent"

// ConditionAttributes is the text attributes of a Contact an attribute leaf of a Condition tests,
// from the contract's ContactAttribute enum.
var ConditionAttributes = Table{
	Spec:    siteSpec,
	Out:     "internal/vocabulary/conditiontree/attribute_gen.go",
	Package: conditionTreePackage,
	Decls: Enum{
		Schema:  "ContactAttribute",
		Doc:     []string{"Attribute is a text attribute of a Contact that an attribute leaf tests."},
		Type:    "Attribute",
		Prefix:  "Attribute",
		List:    "Attributes",
		ListDoc: []string{"Attributes is every Attribute an attribute leaf may test, in the contract's order."},
	}.Decls,
}

// ConditionLineKeys is the keys of a line of an Order a line filter tests, from the contract's
// LineKey enum, so the Orders module keeps the keys the filter admits (ADR 0162).
var ConditionLineKeys = Table{
	Spec:    siteSpec,
	Out:     "internal/vocabulary/conditiontree/line_key_gen.go",
	Package: conditionTreePackage,
	Decls: Enum{
		Schema:  "LineKey",
		Doc:     []string{"LineKey is a key of a line of an Order, which a line filter tests."},
		Type:    "LineKey",
		Prefix:  "LineKey",
		List:    "LineKeys",
		ListDoc: []string{"LineKeys is every LineKey a line keeps, in the contract's order."},
	}.Decls,
}

// ConditionOperators is how each test and leaf of a Condition compares, from the contract's
// operator enums, and the Channel a consent leaf reads, so the module that decodes a Condition
// reads them from the contract.
var ConditionOperators = Table{
	Spec:    siteSpec,
	Out:     "internal/vocabulary/conditiontree/operators_gen.go",
	Package: conditionTreePackage,
	Decls: joined(
		operatorEnum("TextOperator", "Text", "how a text test compares the value with its own"),
		operatorEnum("NumberOperator", "Number", "how a number test compares the value with its own"),
		operatorEnum("BooleanPropertyOperator", "Boolean", "whether a boolean Event property must be true or false"),
		operatorEnum("MomentOperator", "Moment", "which side of its day a moment test asks for"),
		operatorEnum("PresenceOperator", "Presence", "whether a presence test asks for a value set or not"),
		operatorEnum("StateOperator", "State", "how a test of a Contact's Engagement tracking consent compares it with a state"),
		operatorEnum("HasOperator", "", "whether a Tag leaf asks the Contact to have the Tag"),
		operatorEnum("ChannelStateOperator", "", "whether a channelState leaf asks the Contact's Channel state to be one of its states or none of them"),
		operatorEnum("EventCountOperator", "", "how an event leaf bounds the count of the Contact's Events"),
		Enum{
			Schema:  "SourceDetail",
			Doc:     []string{"SourceDetail is what a Source says beside its kind, which a sourceDetail leaf tests."},
			Type:    "SourceDetail",
			Prefix:  "Detail",
			List:    "SourceDetails",
			ListDoc: []string{"SourceDetails is every SourceDetail, in the contract's order."},
		},
		Enum{
			Schema:  "MessageSender",
			Doc:     []string{"Sender is what sends the message a message's System event is about, which a sentBy leaf names."},
			Type:    "Sender",
			Prefix:  "Sender",
			List:    "Senders",
			ListDoc: []string{"Senders is every Sender, in the contract's order."},
		},
		Enum{
			Schema:  "EngagementTrackingChannel",
			Doc:     []string{"TrackingChannel is the Channel whose Engagement tracking consent an engagementTracking leaf tests."},
			Type:    "TrackingChannel",
			Prefix:  "Tracking",
			List:    "TrackingChannels",
			ListDoc: []string{"TrackingChannels is every TrackingChannel, in the contract's order."},
		},
		Enum{
			Schema:  "ChannelStateChannel",
			Doc:     []string{"StateChannel is the Channel whose Channel state a channelState leaf tests."},
			Type:    "StateChannel",
			Prefix:  "State",
			List:    "StateChannels",
			ListDoc: []string{"StateChannels is every StateChannel, in the contract's order."},
		},
		Enum{
			Schema:  "ChannelState",
			Doc:     []string{"ChannelState is a Destination's standing on its Channel as a Broadcast meets it, which a channelState leaf compares with."},
			Type:    "ChannelState",
			Prefix:  "ChannelState",
			List:    "ChannelStates",
			ListDoc: []string{"ChannelStates is every ChannelState, in the contract's order."},
		},
		Enum{
			Schema:  "MessageEngagement",
			Doc:     []string{"Engagement is what a stepMessage leaf asks of the message a send Step sent to the Enrollment: opened or clicked."},
			Type:    "Engagement",
			Prefix:  "Message",
			List:    "Engagements",
			ListDoc: []string{"Engagements is every Engagement, in the contract's order."},
		},
	),
}

// operatorEnum is the Enum of the contract's operator enum schema, typed by its name, with its list.
func operatorEnum(schema, prefix, what string) Enum {
	return Enum{
		Schema:  schema,
		Doc:     []string{schema + " is " + what + "."},
		Type:    schema,
		Prefix:  prefix,
		List:    schema + "s",
		ListDoc: []string{schema + "s is every " + schema + ", in the contract's order."},
	}
}

// ConditionKinds is the kinds of a Condition's entries, tests and sources, from the
// discriminators of the contract's unions, and which of them each place and each leaf admits: the
// union of the entries of a place, of the tests of a leaf, of the sources of a property test.
var ConditionKinds = Table{
	Spec:    siteSpec,
	Out:     "internal/vocabulary/conditiontree/kinds_gen.go",
	Package: conditionTreePackage,
	Decls: joined(
		Discriminators{
			Doc:    []string{"Kind is the kind of an entry of a Condition's group: a nested group or a leaf."},
			Type:   kindType,
			Prefix: "Kind",
			Unions: []Union{
				{Schema: "SegmentConditionNode", List: "SegmentKinds", Doc: []string{"SegmentKinds is every Kind a Segment's Condition admits."}},
				{Schema: "RuleConditionNode", List: "RuleKinds", Doc: []string{"RuleKinds is every Kind a Rule's Condition admits."}},
				{Schema: "BranchConditionNode", List: "BranchKinds", Doc: []string{"BranchKinds is every Kind a Branch path's Condition admits."}},
				{Schema: "WaitForEventConditionNode", List: "WaitForEventKinds", Doc: []string{
					"WaitForEventKinds is every Kind a Wait for event's Condition admits.",
				}},
				{Schema: "EventFilterNode", List: "EventFilterKinds", Doc: []string{"EventFilterKinds is every Kind an Event filter admits."}},
				{Schema: "LineFilterNode", List: "LineFilterKinds", Doc: []string{"LineFilterKinds is every Kind a line filter admits."}},
				{Schema: "ElementFilterNode", List: "ElementFilterKinds", Doc: []string{"ElementFilterKinds is every Kind a list element filter admits."}},
			},
		},
		Discriminators{
			Doc:    []string{"TestKind is the kind of a leaf's test: what it asks of the value the leaf reads."},
			Type:   "TestKind",
			Prefix: "Test",
			Unions: []Union{
				{Schema: "AttributeTest", List: "AttributeTests", Doc: []string{"AttributeTests is every TestKind an attribute leaf takes."}},
				{Schema: "BirthdayTest", List: "BirthdayTests", Doc: []string{"BirthdayTests is every TestKind a birthday leaf takes."}},
				{Schema: "CustomFieldTest", List: "CustomFieldTests", Doc: []string{
					"CustomFieldTests is every TestKind a Custom field leaf takes, whichever its field's type.",
				}},
				{Schema: "PropertyTest", List: "PropertyTests", Doc: []string{"PropertyTests is every scalar TestKind a property leaf takes."}},
				{Schema: "EventPropertyTest", List: "EventPropertyTests", Doc: []string{"EventPropertyTests is every TestKind a test of an Event property takes."}},
				{Schema: "SourceKindTest", List: "SourceKindTests", Doc: []string{"SourceKindTests is every TestKind a source leaf takes."}},
				{Schema: "EngagementTrackingTest", List: "EngagementTrackingTests", Doc: []string{
					"EngagementTrackingTests is every TestKind an engagementTracking leaf takes.",
				}},
			},
		},
		Discriminators{
			Doc:    []string{"OrderMeasure is what an order leaf's test measures."},
			Type:   "OrderMeasure",
			Prefix: "Measure",
			Unions: []Union{
				{Schema: "OrderTest", List: "OrderMeasures", Doc: []string{"OrderMeasures is every OrderMeasure an order leaf takes."}},
			},
		},
		Discriminators{
			Doc:    []string{"Source is whose properties a property leaf reads."},
			Type:   "Source",
			Prefix: "Source",
			Unions: []Union{
				{Schema: "RulePropertySource", List: "RuleSources", Doc: []string{"RuleSources is every Source a Rule's property leaf reads."}},
				{Schema: "BranchPropertySource", List: "BranchSources", Doc: []string{"BranchSources is every Source a Branch path's property leaf reads."}},
				{Schema: "StepPropertySource", List: "StepSources", Doc: []string{"StepSources is every Source a Set field Step copies a property of."}},
				{Schema: "WaitForEventPropertySource", List: "WaitForEventSources", Doc: []string{
					"WaitForEventSources is every Source a Wait for event's property leaf reads.",
				}},
			},
		},
	),
}

// Discriminators is the Decls of the discriminator values of the contract's unions: a type, a
// constant per value of any of the unions (in the order the unions first name them) and, per union,
// the list of the values it admits, so a core package checks what a place admits by the contract.
type Discriminators struct {
	// Doc is the comment over the type, one line per element.
	Doc []string
	// Type is the Go type; each value is the constant Prefix+valueName.
	Type, Prefix string
	// Unions are the unions read, each listed under its List.
	Unions []Union
}

// Union is a discriminated union of the contract and the list of the values it admits.
type Union struct {
	// Schema is the component schema of the union, List the slice declared, Doc its comment.
	Schema, List string
	Doc          []string
}

// unionSchema is a component schema as a discriminated union: its members in order and the
// discriminator's value of each.
type unionSchema struct {
	OneOf []struct {
		Ref string `json:"$ref"`
	} `json:"oneOf"`
	Discriminator *struct {
		Mapping map[string]string `json:"mapping"`
	} `json:"discriminator"`
}

// values are the discriminator's values of the union's members, in the order of oneOf.
func (u unionSchema) values() ([]string, error) {
	if u.Discriminator == nil || len(u.OneOf) == 0 {
		return nil, nil
	}
	byRef := make(map[string]string, len(u.Discriminator.Mapping))
	for value, ref := range u.Discriminator.Mapping {
		byRef[ref] = value
	}
	out := make([]string, 0, len(u.OneOf))
	for _, member := range u.OneOf {
		value, ok := byRef[member.Ref]
		if !ok {
			return nil, fmt.Errorf("the member %s has no discriminator value", member.Ref)
		}
		out = append(out, value)
	}
	return out, nil
}

// Decls renders the type, its constants and a list per union.
func (d Discriminators) Decls(doc Document) (string, error) {
	schemas, err := componentSchemas[unionSchema](doc.Raw)
	if err != nil {
		return "", err
	}
	var all []string
	lists := make([][]string, len(d.Unions))
	for i, u := range d.Unions {
		values, err := schemas[u.Schema].values()
		if err != nil {
			return "", fmt.Errorf("%s: %w", u.Schema, err)
		}
		if len(values) == 0 {
			return "", fmt.Errorf("the document has no %s discriminated union", u.Schema)
		}
		lists[i] = make([]string, len(values))
		for j, v := range values {
			lists[i][j] = d.Prefix + valueName(v)
			if !slices.Contains(all, v) {
				all = append(all, v)
			}
		}
	}
	var b strings.Builder
	writeDoc(&b, d.Doc)
	fmt.Fprintf(&b, "type %s string\n\n", d.Type)
	b.WriteString("// The discriminator values of the contract's unions, in the order they first name them.\nconst (\n")
	for _, v := range all {
		fmt.Fprintf(&b, "\t%s%s %s = %q\n", d.Prefix, valueName(v), d.Type, v)
	}
	b.WriteString(")\n")
	for i, u := range d.Unions {
		b.WriteString("\n")
		writeLiteral(&b, u.Doc, u.List, "[]"+d.Type, lists[i])
	}
	return b.String(), nil
}

// Permissions is the Permission vocabulary in memberships (ADR 0061): the type a Role's table and
// every generated access table name, from the contract's Permission enum.
var Permissions = Table{
	Spec:    siteSpec,
	Out:     "internal/domain/identity/memberships/permissions_gen.go",
	Package: "memberships",
	Decls: Enum{
		Schema: "Permission",
		Doc: []string{
			"Permission is a named action in a Workspace that a Role allows (GLOSSARY \"Permission\",",
			"ADR 0061), written `resource:verb`: a value of the contract's Permission enum.",
		},
		Type:   "Permission",
		Prefix: "Perm",
	}.Decls,
}

// StaffPermissions is the vocabulary of grants to Instance Staff (ADR 0226).
var StaffPermissions = Table{
	Spec:    "openapi/staff.openapi.json",
	Out:     "internal/vocabulary/staffpermission/permissions_gen.go",
	Package: "staffpermission",
	Decls: Enum{
		Schema:  "StaffPermission",
		Doc:     []string{"Permission grants an action on a resource type across the Instance."},
		Type:    "Permission",
		List:    "permissions",
		ListDoc: []string{"permissions is the complete vocabulary, in the contract's order."},
	}.Decls,
}

// TokenScopes is the API token scope vocabulary in apitokens: what a token may be minted with and
// the type the external API's scope table names, from the contract's ApiTokenScope enum.
var TokenScopes = Table{
	Spec:    externalSpec,
	Out:     "internal/domain/identity/apitokens/scopes_gen.go",
	Package: "apitokens",
	Decls: Enum{
		Schema: "ApiTokenScope",
		Doc: []string{
			"Scope is what an API token may do in the external API: a value of the contract's",
			"ApiTokenScope enum, written `resource:verb`.",
		},
		Type:    "Scope",
		Prefix:  "Scope",
		List:    "Scopes",
		ListDoc: []string{"Scopes is the whole vocabulary: a token is minted with scopes from it only."},
	}.Decls,
}

// OrganizationTokenScopes is the Organization token scope vocabulary in organizationtokens, from
// the contract's OrganizationTokenScope enum (ADR 0412).
var OrganizationTokenScopes = Table{
	Spec:    externalSpec,
	Out:     "internal/domain/identity/organizationtokens/scopes_gen.go",
	Package: "organizationtokens",
	Decls: Enum{
		Schema: "OrganizationTokenScope",
		Doc: []string{
			"Scope is what an Organization token may do: a value of the contract's",
			"OrganizationTokenScope enum, written `resource:verb`. It is none of a Workspace's scopes.",
		},
		Type:    "Scope",
		Prefix:  "Scope",
		List:    "Scopes",
		ListDoc: []string{"Scopes is the whole vocabulary: a token is made with scopes from it only."},
	}.Decls,
}

// UserScopes is the vocabulary of the scopes a User may give a credential of their own (ADR 0061),
// in the kernel package tokenscope: what an OAuth client is granted by default (GrantableScope),
// what needs the User's explicit opt-in (SendScope, SetupScope), and their union a Personal token
// is minted from (PersonalScope). A core package reads it from there and never from the /ui
// surface's generated code.
var UserScopes = Table{
	Spec:    siteSpec,
	Out:     "internal/kernel/tokenscope/user_scopes_gen.go",
	Package: "tokenscope",
	Decls: joined(
		Enum{
			Schema:  "GrantableScope",
			Doc:     []string{"GrantableScope is a scope an OAuth client is granted without any extra opt-in."},
			Type:    "GrantableScope",
			Prefix:  "GrantableScope",
			List:    "GrantableScopes",
			ListDoc: []string{"GrantableScopes is every GrantableScope, in the contract's order."},
		},
		Enum{
			Schema:  "SendScope",
			Doc:     []string{"SendScope is a send-class scope (ADR 0016): granted only on the User's explicit opt-in."},
			Type:    "SendScope",
			Prefix:  "SendScope",
			List:    "SendScopes",
			ListDoc: []string{"SendScopes is every SendScope, in the contract's order."},
		},
		Enum{
			Schema: "SetupScope",
			Doc: []string{
				"SetupScope is a scope that changes how the Workspace sends (ADR 0016): granted only on an",
				"opt-in of its own.",
			},
			Type:    "SetupScope",
			Prefix:  "SetupScope",
			List:    "SetupScopes",
			ListDoc: []string{"SetupScopes is every SetupScope, in the contract's order."},
		},
		Enum{
			Schema: "PersonalScope",
			Doc: []string{
				"PersonalScope is a scope a User may give a credential of their own: an Agent connection by",
				"consenting, a Personal token by minting it (ADR 0061).",
			},
			Type:    "PersonalScope",
			Prefix:  "PersonalScope",
			List:    "PersonalScopes",
			ListDoc: []string{"PersonalScopes is every PersonalScope, in the contract's order."},
		},
	),
}

// declarer renders declarations from a document: an Enum or a set of Discriminators.
type declarer interface {
	Decls(doc Document) (string, error)
}

// joined is the Decls of a file that declares the declarations of several parts of one document,
// in the order given.
func joined[D declarer](parts ...D) func(Document) (string, error) {
	return func(doc Document) (string, error) {
		decls := make([]string, 0, len(parts))
		for _, p := range parts {
			d, err := p.Decls(doc)
			if err != nil {
				return "", err
			}
			decls = append(decls, d)
		}
		return strings.Join(decls, "\n"), nil
	}
}

// statusExtension is the extension on the ProblemCode enum that gives each code its HTTP status.
const statusExtension = "x-statuses"

// statusRule is one row of statusExtension: a code, its status and whether it is the generic code
// of that status.
type statusRule struct {
	Code    string `json:"code"`
	Status  int    `json:"status"`
	Generic bool   `json:"generic"`
}

// ProblemStatuses is the generic code of each HTTP status, in the problem package, from the
// `x-statuses` the contract's ProblemCode enum declares (`@problemStatuses`, `@status`): the code a
// problem answers with when no refusal names one. A code of the list that is not the generic code of
// its status is the contract's alone. A code outside the enum, a status that is no error status or
// a status with two generic codes fails generation.
var ProblemStatuses = Table{
	Spec:    coreSpec,
	Out:     "internal/api/problem/response/status_gen.go",
	Package: "response",
	Imports: []string{`"github.com/getsphericon/sphericon/internal/kernel/validation"`},
	Doc: []string{
		"statusCodes is the generic code of each HTTP status, as the contract declares it on the",
		"ProblemCode enum (`@status`).",
	},
	Var:  "statusCodes",
	Type: "map[int]validation.Code",
	Rows: statusRows("validation.Code", valueName),
}

// CollectStatuses maps the local generic responses advertised to trackers.
var CollectStatuses = Table{
	Spec:    "openapi/collect.openapi.json",
	Out:     "internal/api/collect/collecterror/status_gen.go",
	Package: "collecterror",
	Imports: []string{`collectapi "github.com/getsphericon/sphericon/gen/collect"`},
	Var:     "statusCodes",
	Type:    "map[int]collectapi.ProblemCode",
	Rows:    statusRows("collectapi.ProblemCode", OgenName),
}

func statusRows(prefix string, name func(string) string) func(Document) ([]string, error) {
	return func(doc Document) ([]string, error) {
		schemas, err := componentSchemas[enumSchema](doc.Raw)
		if err != nil {
			return nil, err
		}
		values, err := requiredValues(schemas, "ProblemCode")
		if err != nil {
			return nil, err
		}
		enum := schemas["ProblemCode"]
		if enum.Statuses == nil {
			return nil, fmt.Errorf("ProblemCode declares no %s: give each code its status with @status in TypeSpec", statusExtension)
		}
		generic := map[int]string{}
		var rows []string
		for _, rule := range *enum.Statuses {
			if !slices.Contains(values, rule.Code) {
				return nil, fmt.Errorf("ProblemCode %s lists %q, which is no ProblemCode", statusExtension, rule.Code)
			}
			if rule.Status < 400 || rule.Status > 599 {
				return nil, fmt.Errorf("ProblemCode %s gives %q the status %d, which is no error status", statusExtension, rule.Code, rule.Status)
			}
			if !rule.Generic {
				continue
			}
			if other, ok := generic[rule.Status]; ok {
				return nil, fmt.Errorf("ProblemCode %s: status %d has two generic codes: %s and %s", statusExtension, rule.Status, other, rule.Code)
			}
			generic[rule.Status] = rule.Code
			rows = append(rows, fmt.Sprintf("%d: %s%s", rule.Status, prefix, name(rule.Code)))
		}
		return rows, nil
	}
}

// APIVersions is the versions of the external API in the kernel package apiversion, from the
// contract's ApiVersion enum, the one place a version is stated (ADR 0222), and the name of the
// header that carries it, which the service names in `x-version-header`. Its values are dates, no
// Go names, so the file holds them as Version strings: the list, oldest first, and the current
// version, the latest, which a new credential pins.
var APIVersions = Table{
	Spec:    externalSpec,
	Out:     "internal/vocabulary/apiversion/versions_gen.go",
	Package: "apiversion",
	Decls: func(doc Document) (string, error) {
		values, err := enumValues(doc, "ApiVersion")
		if err != nil {
			return "", err
		}
		var root struct {
			Header string `json:"x-version-header"`
		}
		if err := json.Unmarshal(doc.Raw, &root); err != nil {
			return "", err
		}
		if root.Header == "" {
			return "", errors.New("the document names no x-version-header")
		}
		var b strings.Builder
		fmt.Fprintf(&b, "// Header is the request header that names a version and the response header that says the version\n// an answer was made at, as the contract's `x-version-header` names it.\nconst Header = %q\n\n", root.Header)
		b.WriteString("// Versions is every version of the external API, as the contract's ApiVersion enum lists them, oldest first.\nvar Versions = []Version{\n")
		for _, v := range values {
			fmt.Fprintf(&b, "\t%q,\n", v)
		}
		b.WriteString("}\n\n// Current is the latest version: what a new credential pins.\nvar Current = Versions[len(Versions)-1]\n")
		return b.String(), nil
	},
}

// TrackingOutcomes is the Live Events vocabulary used when settling a tracking attempt.
var TrackingOutcomes = Table{
	Spec: siteSpec, Out: "internal/infra/trackingattempts/outcomes_gen.go", Package: "trackingattempts",
	Decls: Enum{Schema: "SiteTrackingOutcome", Prefix: "Outcome"}.Decls,
}

// enumName is the Go name of an enum value: its words, at a colon too, the way goName writes a
// field's, so `api_token` is `APIToken` and `visitor_id` is `VisitorID`.
func enumName(v string) string { return goName(strings.ReplaceAll(v, ":", "_")) }
