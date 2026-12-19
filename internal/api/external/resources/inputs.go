package resources

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/go-faster/jx"
	"github.com/samber/lo"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/problem"
	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/domain/contacts/confirmations"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/contacts/engagementtracking"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventrecording"
	"github.com/getsphericon/sphericon/internal/domain/contacts/segments"
	"github.com/getsphericon/sphericon/internal/domain/contacts/topics"
	"github.com/getsphericon/sphericon/internal/domain/content/emailtemplates"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/insights/auditlog"
	"github.com/getsphericon/sphericon/internal/domain/insights/dataexport"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/webhookendpoints"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingdomains"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/usecase/contacterasure"
	"github.com/getsphericon/sphericon/internal/usecase/segmentpreview"
	"github.com/getsphericon/sphericon/internal/usecase/unsubscriberecording"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/customerimportmode"
	"github.com/getsphericon/sphericon/internal/vocabulary/customfieldtype"
	"github.com/getsphericon/sphericon/internal/vocabulary/datetrigger"
	"github.com/getsphericon/sphericon/internal/vocabulary/entrypolicy"
	"github.com/getsphericon/sphericon/internal/vocabulary/eventmatcher"
	"github.com/getsphericon/sphericon/internal/vocabulary/httpspec"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
	"github.com/getsphericon/sphericon/internal/vocabulary/ruleaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/runstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/segmenttrigger"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/telegram"
	"github.com/getsphericon/sphericon/internal/vocabulary/templatepurpose"
	"github.com/getsphericon/sphericon/internal/vocabulary/trackingconsent"
	"github.com/getsphericon/sphericon/internal/vocabulary/visitornamespace"
	"github.com/getsphericon/sphericon/libs/calendar/localcalendar"
	"github.com/getsphericon/sphericon/libs/email-editor/emailblocks"
)

// Inputs maps request bodies onto the modules' inputs: the input direction of the contract, so a
// handler only hands the module what the request says. An update becomes the module's patch
// (internal/kernel/patch): an absent key keeps, an explicit null clears, a value sets. The extends below
// bind the generated option types of this surface to the shared conversions of internal/kernel/convert.
//
// goverter:converter
// goverter:annotate:unmapped
// goverter:name InputsImpl
// goverter:output:file ./inputs_gen.go
// goverter:matchIgnoreCase
// goverter:enum:unknown @panic
// goverter:useZeroValueOnPointerInconsistency
// goverter:extend EntityID
// goverter:extend providerIDIn
// goverter:extend EntityKey
// goverter:extend broadcastChannelPtrIn
// goverter:extend stringPatch
// goverter:extend namePatch
// goverter:extend dateFieldIn
// goverter:extend dateOffsetDaysIn
// goverter:extend namePtrIn
// goverter:extend nilStringPatch
// goverter:extend inboundPtrIn
// goverter:extend inboundPatch
// goverter:extend nilEmailPatch
// goverter:extend nilTimeZonePatch
// goverter:extend nilCountryPatch
// goverter:extend nilLocalePatch
// goverter:extend nilContactCityPatch
// goverter:extend nilImageURLPatch
// goverter:extend nilDatePatch
// goverter:extend nilEntityIDPatch
// goverter:extend boolPatch
// goverter:extend maxPerSecondPatch
// goverter:extend maxPerDayPatch
// goverter:extend buttonsPtrIn
// goverter:extend buttonsPatch
// goverter:extend stringIn
// goverter:extend limitIn
// goverter:extend emailIn
// goverter:extend signingSecretIn
// goverter:extend stringPtrIn
// goverter:extend emailPtrIn
// goverter:extend entityIDPtrIn
// goverter:extend nilStringPtrIn
// goverter:extend nilEmailPtrIn
// goverter:extend nilTimeZonePtrIn
// goverter:extend nilCountryPtrIn
// goverter:extend nilLocalePtrIn
// goverter:extend nilContactCityPtrIn
// goverter:extend nilClientEventIDIn
// goverter:extend nilImageURLPtrIn
// goverter:extend nilDatePtrIn
// goverter:extend nilEntityIDPtrIn
// goverter:extend boolIn
// goverter:extend boolPtrIn
// goverter:extend int32ToInt
// goverter:extend entityIDIn
// goverter:extend maxPerSecondPtrIn
// goverter:extend maxPerDayPtrIn
// goverter:extend integrationCreateConfigIn
// goverter:extend integrationConfigPatch
// goverter:extend timestampIn
// goverter:extend optTimestampIn
// goverter:extend timestampPtrIn
// goverter:extend automationPathPtrIn
// goverter:extend automationStepsIn
// goverter:extend stepIDIn
// goverter:extend ruleActionsPtrIn
// goverter:extend ruleActionsIn
// goverter:extend nilObjectIn
// goverter:extend nilObjectPatch
// goverter:extend customFieldTypePatch
// goverter:extend consentIn
// goverter:extend messageStyleIn
// goverter:extend engagementTrackingIn
// goverter:extend engagementTrackingObservationIn
// goverter:extend timeIn
// goverter:extend enrollmentProgressStateIn
type Inputs interface {
	// goverter:enum:transform value
	EnrollmentProgressState(source externalapi.EnrollmentProgressState) runstate.ProgressState

	// goverter:enum:transform value
	PreviewWaitOutcome(source externalapi.PreviewWaitOutcome) automations.WaitOutcome

	// goverter:enum:transform value
	CustomerImportMode(source externalapi.CustomerImportMode) customerimportmode.Mode
	CustomerImportSettings(source *externalapi.SetCustomerImportInput) connections.CustomerImportSettings

	// goverter:map ProviderId ProviderID
	ConnectionCreate(input *externalapi.CreateConnectionInput) connections.CreateInput
	// goverter:map Dependencies.Value Dependencies
	ConnectionOptions(input *externalapi.ConnectionOptionsInput) connections.SenderOptionsInput

	// goverter:map Authorization.Value Authorization
	ConnectionUpdate(input *externalapi.UpdateConnectionInput) connections.UpdateInput
	// goverter:ignore Origin
	OrderSubscription(source *externalapi.SetOrderSubscriptionInput) connections.OrderSubscriptionInput

	// goverter:map SendingSource Source | sendingSourceIn
	// goverter:map Channel | consentChannelIn
	// goverter:ignore Via
	OptOut(source *externalapi.CreateUnsubscribeInput) (unsubscriberecording.OptOutInput, error)
	// goverter:enum:transform value
	SendingSourceKindIn(source externalapi.SendingSourceKind) sendingsource.Kind
	// goverter:enum:transform value
	IntegrationChannelIn(source externalapi.IntegrationChannel) channels.Channel
	// goverter:enum:transform value
	ChannelStateChannelIn(source externalapi.ChannelStateChannel) channels.Channel

	// A Template's content, from which the server renders its body (ADR 0218); a create without a
	// style takes the Brand kit's (messageStyleIn).
	// goverter:map Doc | blocksIn
	// goverter:map PreviewText | previewTextIn
	TemplateCreate(source *externalapi.CreateTemplateInput) emailtemplates.CreateInput
	// goverter:map Doc | blocksPatch
	// goverter:map Style | stylePatch
	// goverter:map PreviewText | previewTextPatch
	// goverter:map Revision | ifMatchRevisionPtr
	// goverter:context ifMatch
	TemplateUpdate(source *externalapi.UpdateTemplateInput, ifMatch string) (emailtemplates.UpdateInput, error)
	// A lint takes the email's document (ADR 0218) and a style, nil when the request names none.
	// goverter:map Doc | blocksIn
	// goverter:map PreviewText | previewTextIn
	EmailLint(source *externalapi.LintEmailInput) emailtemplates.LintInput
	// goverter:enum:transform value
	TemplatePurpose(source externalapi.TemplatePurpose) templatepurpose.Purpose
	// goverter:useEmptyOnNil:slice
	TemplatePurposes(source []externalapi.TemplatePurpose) []templatepurpose.Purpose
	MessageStyleIn(source externalapi.MessageStyleInput) emailblocks.Style

	// The content of each Channel's create and update. An email one is rendered from its document,
	// style and preview text (ADR 0218); a create without a style takes the Brand kit's.
	// goverter:map Doc | blocksIn
	// goverter:map PreviewText | previewTextIn
	EmailBroadcastContentIn(source externalapi.EmailBroadcastContentInput) broadcasts.EmailContentInput
	// goverter:map Doc | blocksPatch
	// goverter:map Style | stylePatch
	// goverter:map PreviewText | previewTextPatch
	EmailBroadcastContentPatch(source externalapi.EmailBroadcastContentInput) broadcasts.EmailContentPatch
	TelegramBroadcastContentIn(source externalapi.TelegramBroadcastContentInput) broadcasts.TelegramContentInput
	TelegramBroadcastContentPatch(source externalapi.TelegramBroadcastContentInput) broadcasts.TelegramContentPatch
	SmsBroadcastContentIn(source externalapi.SmsBroadcastContentInput) broadcasts.SMSContentInput
	SmsBroadcastContentPatch(source externalapi.SmsBroadcastContentInput) broadcasts.SMSContentPatch
	// A Broadcast of each Channel: its content is that Channel's, an omitted one the Channel's
	// defaults on create and the stored content on update (ADR 0119). The Revision of an update is
	// the request's If-Match (ifMatch), as problem.RevisionOf reads it.
	// goverter:map Content | emailCreateContent
	EmailBroadcastCreate(source externalapi.CreateEmailBroadcastInput) broadcasts.CreateInput
	// goverter:map SegmentId SegmentID | entityIDPatch
	// goverter:map Content | emailContentPatch
	// goverter:map Revision | ifMatchRevisionPtr
	// goverter:context ifMatch
	EmailBroadcastUpdate(source externalapi.UpdateEmailBroadcastInput, ifMatch string) (broadcasts.UpdateInput, error)
	// goverter:map Content | smsCreateContent
	SmsBroadcastCreate(source externalapi.CreateSmsBroadcastInput) broadcasts.CreateInput
	// goverter:map SegmentId SegmentID | entityIDPatch
	// goverter:map Content | smsContentPatch
	// goverter:map Revision | ifMatchRevisionPtr
	// goverter:context ifMatch
	SmsBroadcastUpdate(source externalapi.UpdateSmsBroadcastInput, ifMatch string) (broadcasts.UpdateInput, error)
	// goverter:map Content | telegramCreateContent
	TelegramBroadcastCreate(source externalapi.CreateTelegramBroadcastInput) broadcasts.CreateInput
	// goverter:map SegmentId SegmentID | entityIDPatch
	// goverter:map Content | telegramContentPatch
	// goverter:map Revision | ifMatchRevisionPtr
	// goverter:context ifMatch
	TelegramBroadcastUpdate(source externalapi.UpdateTelegramBroadcastInput, ifMatch string) (broadcasts.UpdateInput, error)
	// The list's filter: the API lists every send state and name, the newest first (the zero Order).
	// goverter:map Channel Channels | broadcastChannelsIn
	// goverter:ignore Search SendStates Order
	BroadcastsListFilter(source externalapi.BroadcastsListParams) broadcasts.ListFilter
	// goverter:map Purpose Purposes
	// goverter:ignore Search
	TemplatesListFilter(source externalapi.TemplatesListParams) emailtemplates.ListFilter
	// The lists of Automations and Segments: the kept ones, or the archived ones.
	// goverter:ignore Search States SendsEmail Sort Direction
	AutomationsListFilter(source externalapi.AutomationsListParams) automations.ListFilter
	// goverter:ignore Search
	SegmentsListFilter(source externalapi.SegmentsListParams) segments.ListFilter
	// goverter:ignore Search
	TopicsListFilter(source externalapi.TopicsListParams) topics.ListFilter
	// The Audit log's query: an absent bound is unbounded and an absent filter matches every entry.
	// goverter:map . Filter
	AuditQuery(source externalapi.AuditEntriesListParams) auditlog.Query
	// goverter:map ActorKind | auditActorKindIn
	// goverter:map Action | auditActionIn
	// goverter:map From | optTimestampIn
	// goverter:map To | optTimestampIn
	AuditFilter(source externalapi.AuditEntriesListParams) events.AuditFilter
	// An Erasure names exactly one identifier, which the use case checks.
	// goverter:map ID ContactID
	// goverter:map VisitorNamespace | visitorNamespaceIn
	// goverter:ignore UserID
	ContactErasureIdentifier(source *externalapi.ContactErasureInput) contacterasure.Identifier
	// goverter:map TemplateId TemplateID
	// goverter:map Variables | transactionalVariablesIn
	TransactionalRequest(source *externalapi.SendTransactionalEmailInput) outboundmessages.TransactionalRequest
	// goverter:map Revision | ifMatchRevision
	// goverter:context ifMatch
	// goverter:map Schedule | scheduleIn
	BroadcastSchedule(source *externalapi.ScheduleBroadcastInput, ifMatch string) (broadcasts.ScheduleInput, error)
	// goverter:map Revision | ifMatchRevision
	// goverter:context ifMatch
	BroadcastSetSegment(source *externalapi.SetBroadcastSegmentInput, ifMatch string) (broadcasts.SetSegmentInput, error)
	// goverter:map AutomationId AutomationID
	// goverter:ignore Search WithFailure
	EnrollmentsFilter(source externalapi.EnrollmentsListParams) automations.EnrollmentsFilter
	// goverter:map RuleId RuleID
	// goverter:ignore Event Search
	FiringsFilter(source externalapi.RuleFiringsListParams) rules.FiringsFilter
	// goverter:map AutomationId AutomationID
	// goverter:map ContactId ContactID | entityIDIn
	SkippedEntriesFilter(source externalapi.SkippedEntriesListParams) automations.SkippedEntriesFilter
	// A page of the Contact list, read newest first after its cursor (ADR 0222).
	ContactsPage(source externalapi.ContactsListParams) contacts.PageInput
	// The Contact a Data export names by its id or its email.
	ContactExport(source *externalapi.ContactExportInput) dataexport.OpenInput

	// goverter:map EventTypes | webhookEventTypesIn
	// goverter:ignore AuthorizeSuppressions Guard
	WebhookCreate(source *externalapi.CreateWebhookInput) webhookendpoints.CreateInput
	// The sample of a webhook test. The caller's authority over Suppression events is the request's,
	// which the handler assigns.
	// goverter:map EventType | WebhookEventType
	// goverter:ignore AuthorizeSuppressions
	WebhookTest(source *externalapi.TestWebhookInput) webhookendpoints.TestSendInput
	// goverter:map Revision | ifMatchRevisionPtr
	// goverter:context ifMatch
	// goverter:map EventTypes | webhookEventTypesPatch
	// goverter:ignore AuthorizeSuppressions Guard
	WebhookUpdate(source *externalapi.UpdateWebhookInput, ifMatch string) (webhookendpoints.UpdateInput, error)

	// goverter:map DkimSelector Selector
	// goverter:map DefaultReplyTo | nilEmailPtrIn
	SendingDomainCreate(source *externalapi.CreateSendingDomainInput) sendingdomains.CreateInput
	// goverter:map DkimSelector Selector
	// goverter:map DefaultReplyTo | nilEmailPatch
	SendingDomainUpdate(source *externalapi.UpdateSendingDomainInput) sendingdomains.UpdateInput

	// /api tags a Contact through its own operations, so its bodies carry no tags.
	// goverter:map . Attributes
	// goverter:ignore Tags
	ContactCreate(source *externalapi.CreateContactInput) contacts.CreateInput
	ContactAttributes(source externalapi.CreateContactInput) contacts.Attributes
	// goverter:ignore Tags Origin
	// goverter:map Revision | ifMatchRevisionPtr
	// goverter:map . Core
	// goverter:context ifMatch
	ContactUpdate(source *externalapi.UpdateContactInput, ifMatch string) (contacts.UpdateInput, error)

	// goverter:map Revision | ifMatchRevisionPtr
	// goverter:context ifMatch
	CustomFieldUpdate(source *externalapi.UpdateCustomFieldInput, ifMatch string) (contacts.CustomFieldUpdateInput, error)
	// goverter:enum:map CustomFieldTypeString String
	// goverter:enum:map CustomFieldTypeNumber Number
	// goverter:enum:map CustomFieldTypeBool Bool
	// goverter:enum:map CustomFieldTypeDatetime Datetime
	CustomFieldType(source externalapi.CustomFieldType) customfieldtype.Type
	// The API asserts a Contact with the API token's authority; only the tracker sends the browser's
	// guesses, and only the tracker claims (ADR 0171). The customer's server vouches for the keys
	// it sends, so they replace those of a Contact found by its subjectId (ADR 0265).
	// goverter:map . Core
	// goverter:map . VouchedKeys | theAPIVouches
	// goverter:ignore GuessedTimeZone GuessedLocale Claimed Traits ServerOnly
	ContactUpsert(source externalapi.UpsertContactInput) contacts.UpsertInput
	// An import row: the Contact it asserts, the Tags it adds and the email, SMS and Engagement
	// tracking consent it carries.
	// goverter:map . UpsertInput
	ContactIntake(source externalapi.UpsertContactInput) contacts.IntakeInput
	ContactIntakes(source []externalapi.UpsertContactInput) []contacts.IntakeInput

	IntegrationCreate(source *externalapi.CreateIntegrationInput) (integrations.CreateInput, error)
	// goverter:map Revision | ifMatchRevisionPtr
	// goverter:context ifMatch
	IntegrationUpdate(source *externalapi.UpdateIntegrationInput, ifMatch string) (integrations.UpdateInput, error)

	// goverter:map Condition | createSegmentCondition
	SegmentCreate(source *externalapi.CreateSegmentInput) (segments.CreateInput, error)
	// goverter:map Condition | segmentConditionPatch
	// goverter:map Revision | ifMatchRevisionPtr
	// goverter:context ifMatch
	SegmentUpdate(source *externalapi.UpdateSegmentInput, ifMatch string) (segments.UpdateInput, error)
	// goverter:map Condition | segmentConditionIn
	SegmentPreview(source *externalapi.PreviewSegmentInput) (segmentpreview.Input, error)

	TopicCreate(source *externalapi.CreateTopicInput) topics.CreateInput
	// goverter:map Revision | ifMatchRevisionPtr
	// goverter:context ifMatch
	TopicUpdate(source *externalapi.UpdateTopicInput, ifMatch string) (topics.UpdateInput, error)

	// A Step of a fork's path as a Step of the root's union: the two unions have the same arms, so
	// an arm one of them lacks fails generation (pathStepsIn).
	// goverter:skipCopySameType
	PathStepInputSum(source externalapi.PathStepInputSum) externalapi.AutomationStepInputSum
	// goverter:enum:transform value
	PathStepInputType(source externalapi.PathStepInputSumType) externalapi.AutomationStepInputSumType
	// A Step of a Split's path as a Step of the root's union, as PathStepInputSum (splitPathStepsIn).
	// goverter:skipCopySameType
	SplitPathStepInputSum(source externalapi.SplitPathStepInputSum) externalapi.AutomationStepInputSum
	// goverter:enum:transform value
	SplitPathStepInputType(source externalapi.SplitPathStepInputSumType) externalapi.AutomationStepInputSumType
	// A version's root path; each Step is picked by automationStepIn.
	AutomationPath(source externalapi.AutomationPathInput) (automationstep.Path, error)
	// The arms of a Step, which automationStepIn picks; the Step's id is the arm's, which it
	// takes. The body is the save's own: the module renders it from the step's content (ADR 0218).
	// A step without a style takes the Brand kit's (messageStyleIn).
	// goverter:ignore Body
	// goverter:map Doc | nilBlocksIn
	// goverter:map Style | messageStyleIn
	// goverter:map PreviewText | previewTextIn
	EmailStepIn(source externalapi.EmailStepInput) automationstep.Email
	TelegramStepIn(source externalapi.TelegramStepInput) automationstep.Telegram
	SmsStepIn(source externalapi.SmsStepInput) automationstep.SMS
	WaitStepIn(source externalapi.WaitStepInput) automationstep.Wait
	// goverter:map Until | waitUntilMomentIn
	WaitUntilStepIn(source externalapi.WaitUntilStepInput) (automationstep.WaitUntil, error)
	WaitUntilTimeOfDayIn(source externalapi.WaitUntilTimeOfDayInput) automationstep.TimeOfDay
	// goverter:enum:transform value
	WeekdayIn(source externalapi.Weekday) localcalendar.Weekday
	// goverter:enum:transform value
	MessageEngagementIn(source externalapi.MessageEngagement) conditiontree.Engagement
	ApplyTagStepIn(source externalapi.ApplyTagStepInput) automationstep.ApplyTag
	RemoveTagStepIn(source externalapi.RemoveTagStepInput) automationstep.RemoveTag
	EnrollStepIn(source externalapi.EnrollStepInput) automationstep.Enroll
	// goverter:map . Call
	HttpStepIn(source externalapi.HttpStepInput) automationstep.HTTP
	TelegramButton(source externalapi.TelegramButtonInput) telegram.Button
	// goverter:map Trigger | automationTriggerIn
	// goverter:map Trigger Entry | automationEntryIn
	// goverter:map ExitEvents | automationExitsIn
	// goverter:map GoalEvent | automationGoalIn
	AutomationCreate(source *externalapi.CreateAutomationInput) (automations.CreateInput, error)
	// goverter:map Trigger | automationTriggerPtrIn
	// goverter:map Trigger Entry | automationEntryPtrIn
	// goverter:map ExitEvents | automationExitsPtrIn
	// goverter:map GoalEvent | automationGoalPatch
	// goverter:map PublicName | nilNamePatch
	// goverter:map Revision | ifMatchRevisionPtr
	// goverter:map TopicId Topic
	// goverter:context ifMatch
	AutomationUpdate(source *externalapi.UpdateAutomationInput, ifMatch string) (automations.UpdateInput, error)

	// The call of an http Action: its URL, headers, body and signing secret.
	HttpActionCall(source externalapi.HttpActionInput) httpspec.Call
	// goverter:map Condition | ruleConditionIn
	// goverter:map TriggerEvents | ruleTriggersIn
	RuleCreate(source *externalapi.CreateRuleInput) (rules.CreateInput, error)
	// goverter:map Condition | ruleConditionIn
	// goverter:map Revision | ifMatchRevisionPtr
	// goverter:context ifMatch
	// goverter:map TriggerEvents | ruleTriggersSetIn
	RuleUpdate(source *externalapi.UpdateRuleInput, ifMatch string) (rules.UpdateInput, error)

	ApiTokenCreate(source *externalapi.CreateApiTokenInput) apitokens.Input

	// Backfill is the batch's flag, not an Event's: it is passed along and holds for each Event.
	// goverter:context backfill
	// goverter:map Properties | eventPropertiesIn
	// goverter:map Backfill | backfillIn
	// The door is the external API's, nil (eventrecording.Door).
	// goverter:ignore Door
	Event(source externalapi.EventInput, backfill bool) (eventrecording.Input, error)
	// goverter:context backfill
	Events(source []externalapi.EventInput, backfill bool) ([]eventrecording.Input, error)

	// Enums: goverter checks each member, matched by value (tools/goverter); a member with no
	// counterpart is mapped with enum:map.
	// The contract names a period "7d", the module counts its days: each member is mapped.
	// goverter:enum:map AutomationReportPeriod7d ReportPeriod7Days
	// goverter:enum:map AutomationReportPeriod14d ReportPeriod14Days
	// goverter:enum:map AutomationReportPeriod30d ReportPeriod30Days
	// goverter:enum:map AutomationReportPeriod90d ReportPeriod90Days
	AutomationReportPeriod(source externalapi.AutomationReportPeriod) automations.ReportPeriod
	// The report's period and the version whose Splits it reads, the live one when the request names none.
	// goverter:map Period.Value Period
	// goverter:map Version | reportVersionIn
	AutomationReportInput(source externalapi.AutomationsReportParams) automations.ReportInput
	// goverter:enum:transform value
	BroadcastChannel(source externalapi.BroadcastChannel) channels.Channel
	// goverter:enum:transform value
	EntryPolicy(source externalapi.EntryPolicy) entrypolicy.Policy
	// goverter:enum:transform value
	DateRecurrence(source externalapi.DateRecurrence) localcalendar.Recurrence
	// A date Trigger and a Wait until on a date take the same occurrence of a date (ADR 0126).
	DateTriggerIn(source externalapi.DateTriggerInput) datetrigger.Date
	WaitUntilDateIn(source externalapi.WaitUntilDateInput) datetrigger.Date
	// goverter:enum:transform value
	SuppressionChannel(source externalapi.SuppressionChannel) channels.Channel
	// goverter:enum:transform value
	ConsentChannel(source externalapi.ConsentChannel) channels.Channel

	// The consent a customer collected, with its evidence: a Confirmation's body.
	// goverter:map . Evidence
	Confirmation(source *externalapi.CreateConfirmationInput) confirmations.ConfirmInput
	// The evidence of consent a batch item carries, with when it was given.
	ConsentEvidence(source externalapi.ImportedConsentEvidence) confirmations.Evidence
	// An Engagement tracking observation: the provenance is the surface's, imported on /api, which
	// the handler assigns.
	// goverter:ignore Provenance
	EngagementTracking(source *externalapi.RecordEngagementTrackingInput) engagementtracking.RecordInput
	// goverter:enum:transform value
	EngagementTrackingChannel(source externalapi.EngagementTrackingChannel) channels.Channel
	// goverter:enum:transform value
	EngagementTrackingState(source externalapi.EngagementTrackingState) trackingconsent.State
	// The Engagement tracking consent a batch item carries.
	ContactEngagementTracking(source externalapi.ContactEngagementTrackingInput) engagementtracking.ContactObservations
	EngagementTrackingObservation(source externalapi.EngagementTrackingObservationInput) engagementtracking.Observation
	// Where an email Broadcast's Test send goes. OnlyTo is the handler's to set (ADR 0132).
	// goverter:ignore OnlyTo
	EmailTestAddress(source *externalapi.TestSendEmailBroadcastInput) outboundmessages.EmailTestAddress
	// Where an SMS Broadcast's Test send goes. EmailOnly is the handler's to set (ADR 0132).
	// goverter:ignore EmailOnly
	SMSTestAddress(source *externalapi.TestSendSmsBroadcastInput) outboundmessages.SMSTestAddress
}

// consentIn is the email or SMS consent a batch item carries, nil when it carries none.
func consentIn(c Inputs, o externalapi.OptImportedConsentEvidence) *confirmations.Evidence {
	return convert.PtrVia(o, c.ConsentEvidence)
}

// sendingSourceIn is the Sending source a request names, the zero Source when it names none (the
// Channel's default), or validation.ErrSendingSourceInvalid for an `automation` or `topic` source
// without its Automation or Topic or another kind with one.
func sendingSourceIn(c Inputs, o externalapi.OptSendingSourceInput) (sendingsource.Source, error) {
	v, ok := o.Get()
	if !ok {
		return sendingsource.Source{}, nil
	}
	return validation.SendingSourceOf(c.SendingSourceKindIn(v.Kind), entityIDPtrIn(v.AutomationId), entityIDPtrIn(v.TopicId))
}

// engagementTrackingIn is the Engagement tracking consent a batch item carries, none when it
// carries none.
func engagementTrackingIn(c Inputs, o externalapi.OptContactEngagementTrackingInput) engagementtracking.ContactObservations {
	v, ok := o.Get()
	if !ok {
		return engagementtracking.ContactObservations{}
	}
	return c.ContactEngagementTracking(v)
}

// engagementTrackingObservationIn is the observation of one Destination a batch item carries, nil
// when it carries none.
func engagementTrackingObservationIn(c Inputs, o externalapi.OptEngagementTrackingObservationInput) *engagementtracking.Observation {
	return convert.PtrVia(o, c.EngagementTrackingObservation)
}

// goverter:context backfill
func backfillIn(backfill bool) bool { return backfill }

// ifMatchRevisionPtr is the Revision an update names in its If-Match (ADR 0222), or the 400 that
// refuses one that is no ETag of this API.
//
// goverter:context ifMatch
func ifMatchRevisionPtr(ifMatch string) (*int64, error) {
	revision, err := problem.RevisionOf(ifMatch)
	if err != nil {
		return nil, err
	}
	return &revision, nil
}

// ifMatchRevision is ifMatchRevisionPtr for an operation whose input holds the Revision by value.
//
// goverter:context ifMatch
func ifMatchRevision(ifMatch string) (int64, error) { return problem.RevisionOf(ifMatch) }

func nilNamePatch(o externalapi.OptNilName) patch.Field[string] { return convert.StringPatch(o) }
func stringPatch(o externalapi.OptString) patch.Field[string]   { return convert.Patch(o) }
func namePatch(o externalapi.OptName) patch.Field[string]       { return convert.StringPatch(o) }
func namePtrIn(o externalapi.OptName) *string                   { return (*string)(o.Ptr()) }

// customFieldTypePatch is a Custom field's new type through the enum's method.
func customFieldTypePatch(c Inputs, o externalapi.OptCustomFieldType) patch.Field[customfieldtype.Type] {
	v, ok := o.Get()
	if !ok {
		return patch.Keep[customfieldtype.Type]()
	}
	return patch.Set(c.CustomFieldType(v))
}
func nilStringPatch(o externalapi.OptNilString) patch.Field[string] { return convert.Patch(o) }
func nilEmailPatch(o externalapi.OptNilEmailAddress) patch.Field[string] {
	return convert.StringPatch(o)
}
func nilTimeZonePatch(o externalapi.OptNilTimeZoneName) patch.Field[string] {
	return convert.StringPatch(o)
}
func nilCountryPatch(o externalapi.OptNilCountryCode) patch.Field[string] {
	return convert.StringPatch(o)
}
func nilLocalePatch(o externalapi.OptNilLocaleTag) patch.Field[string] {
	return convert.StringPatch(o)
}
func nilContactCityPatch(o externalapi.OptNilContactCity) patch.Field[string] {
	return convert.StringPatch(o)
}
func nilImageURLPatch(o externalapi.OptNilImageUrl) patch.Field[string] {
	return convert.StringPatch(o)
}
func nilDatePatch(o externalapi.OptNilDate) patch.Field[time.Time]        { return convert.Patch(o) }
func nilEntityIDPatch(o externalapi.OptNilEntityId) patch.Field[int64]    { return convert.KeyPatch(o) }
func entityIDPatch(o externalapi.OptEntityId) patch.Field[int64]          { return convert.KeyPatch(o) }
func boolPatch(o externalapi.OptBool) patch.Field[bool]                   { return convert.Patch(o) }
func maxPerSecondPatch(o externalapi.OptNilMaxPerSecond) patch.Field[int] { return convert.IntPatch(o) }
func maxPerDayPatch(o externalapi.OptNilMaxPerDay) patch.Field[int]       { return convert.IntPatch(o) }
func stringIn(o externalapi.OptString) string                             { return o.Or("") }

// limitIn is the most items a page of a list read by cursor holds, 0 (the module's default) when
// the request leaves it out.
func limitIn(o externalapi.OptInt32) int                          { return int(o.Or(0)) }
func emailIn(o externalapi.OptEmailAddress) string                { return string(o.Or("")) }
func signingSecretIn(o externalapi.OptSigningSecret) string       { return string(o.Or("")) }
func stringPtrIn(o externalapi.OptString) *string                 { return o.Ptr() }
func emailPtrIn(o externalapi.OptEmailAddress) *string            { return (*string)(o.Ptr()) }
func entityIDPtrIn(o externalapi.OptEntityId) *int64              { return convert.KeyPtr[externalapi.EntityId](o) }
func nilStringPtrIn(o externalapi.OptNilString) *string           { return o.Ptr() }
func nilEmailPtrIn(o externalapi.OptNilEmailAddress) *string      { return (*string)(o.Ptr()) }
func nilTimeZonePtrIn(o externalapi.OptNilTimeZoneName) *string   { return (*string)(o.Ptr()) }
func nilCountryPtrIn(o externalapi.OptNilCountryCode) *string     { return (*string)(o.Ptr()) }
func nilLocalePtrIn(o externalapi.OptNilLocaleTag) *string        { return (*string)(o.Ptr()) }
func nilImageURLPtrIn(o externalapi.OptNilImageUrl) *string       { return (*string)(o.Ptr()) }
func nilContactCityPtrIn(o externalapi.OptNilContactCity) *string { return (*string)(o.Ptr()) }
func nilClientEventIDIn(o externalapi.OptNilClientEventId) string { return string(o.Or("")) }
func nilDatePtrIn(o externalapi.OptNilDate) *time.Time            { return o.Ptr() }
func nilEntityIDPtrIn(o externalapi.OptNilEntityId) *int64 {
	return convert.KeyPtr[externalapi.EntityId](o)
}

// enrollmentProgressStateIn is the progress state the Enrollment list is narrowed to: empty for every one.
func enrollmentProgressStateIn(c Inputs, o externalapi.OptEnrollmentProgressState) runstate.ProgressState {
	v, ok := o.Get()
	if !ok {
		return ""
	}
	return c.EnrollmentProgressState(v)
}

func boolIn(o externalapi.OptBool) bool                       { return o.Or(false) }
func boolPtrIn(o externalapi.OptBool) *bool                   { return o.Ptr() }
func int32ToInt(v int32) int                                  { return int(v) }
func entityIDIn(o externalapi.OptEntityId) int64              { return convert.OptKey[externalapi.EntityId](o) }
func maxPerSecondPtrIn(o externalapi.OptNilMaxPerSecond) *int { return intPtr(o) }
func maxPerDayPtrIn(o externalapi.OptNilMaxPerDay) *int       { return intPtr(o) }

// timeIn is a required time as the module takes it.
func timeIn(v externalapi.Timestamp) time.Time { return time.Time(v) }

// optTimestampIn is a moment a query may leave out: the zero time, which is unbounded, when absent.
func optTimestampIn(o externalapi.OptTimestamp) time.Time {
	return time.Time(o.Or(externalapi.Timestamp{}))
}

func auditActorKindIn(o externalapi.OptAuditActorKind) string { return string(o.Or("")) }

func auditActionIn(o externalapi.OptAuditAction) string { return string(o.Or("")) }

// transactionalVariablesIn is the per-call variables of a Transactional send, as the module decodes them.
func transactionalVariablesIn(o externalapi.OptJsonObject) map[string]json.RawMessage {
	return lo.MapValues(o.Or(nil), func(v jx.Raw, _ string) json.RawMessage { return json.RawMessage(v) })
}

// timestampIn is a moment the request may leave out: the zero time when absent.
func timestampIn(o externalapi.OptNilTimestamp) time.Time {
	v, _ := o.Get()
	return time.Time(v)
}

// buttonsPtrIn is the link buttons a Telegram Broadcast's update replaces: an omitted list (nil)
// keeps the stored ones, an empty list removes them.
func buttonsPtrIn(c Inputs, list []externalapi.TelegramButtonInput) *[]telegram.Button {
	if list == nil {
		return nil
	}
	out := make([]telegram.Button, len(list))
	for i, b := range list {
		out[i] = c.TelegramButton(b)
	}
	return &out
}

func buttonsPatch(c Inputs, list []externalapi.TelegramButtonInput) patch.Field[[]telegram.Button] {
	return patch.FromPtr(buttonsPtrIn(c, list))
}

func timestampPtrIn(o externalapi.OptNilTimestamp) *time.Time {
	return convert.PtrVia(o, timeIn)
}

// automationPathPtrIn is the root path a write replaces the steps with: omitted (nil) keeps the
// stored ones.
func automationPathPtrIn(c Inputs, o externalapi.OptAutomationPathInput) (*automationstep.Path, error) {
	in, ok := o.Get()
	if !ok {
		return nil, nil
	}
	out, err := c.AutomationPath(in)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// stepIDIn is the id a Step or a path is written with, the zero id when the request leaves it to
// the server.
func stepIDIn(o externalapi.OptStepId) automationstep.ID {
	return automationstep.ID(o.Or(externalapi.StepId{}))
}

// stepsIn maps a path's Steps onto the module's, each by automationStepIn, and arm reads the union
// of the path the Steps are on as the root's.
func stepsIn[T any](c Inputs, in []T, arm func(T) externalapi.AutomationStepInputSum) ([]automationstep.Step, error) {
	out := make([]automationstep.Step, len(in))
	for i := range in {
		sum := arm(in[i])
		st, err := automationStepIn(c, &sum)
		if err != nil {
			return nil, err
		}
		out[i] = st
	}
	return out, nil
}

// automationStepsIn maps the Steps of the root path onto the module's.
func automationStepsIn(c Inputs, in []externalapi.AutomationStepInput) ([]automationstep.Step, error) {
	return stepsIn(c, in, func(s externalapi.AutomationStepInput) externalapi.AutomationStepInputSum { return s.OneOf })
}

// pathStepsIn maps the Steps of a fork's path onto the module's: the contract's union of a fork's
// path has the arms of the root's, so each is read as one of those (automationStepIn).
func pathStepsIn(c Inputs, in []externalapi.PathStepInput) ([]automationstep.Step, error) {
	return stepsIn(c, in, func(s externalapi.PathStepInput) externalapi.AutomationStepInputSum {
		return c.PathStepInputSum(s.OneOf)
	})
}

// splitPathStepsIn maps the Steps of a Split's path onto the module's: the contract's union of a
// Split's path has the arms of the root's, so each is read as one of those (automationStepIn).
func splitPathStepsIn(c Inputs, in []externalapi.SplitPathStepInput) ([]automationstep.Step, error) {
	return stepsIn(c, in, func(s externalapi.SplitPathStepInput) externalapi.AutomationStepInputSum {
		return c.SplitPathStepInputSum(s.OneOf)
	})
}

// automationStepIn maps a Step of the union onto its kind's payload, with the id its arm carries;
// a oneOf is beyond goverter, so only the switch is written here.
func automationStepIn(c Inputs, s *externalapi.AutomationStepInputSum) (automationstep.Step, error) {
	switch s.Type {
	case externalapi.EmailStepInputAutomationStepInputSum:
		return automationstep.Step{ID: stepIDIn(s.EmailStepInput.ID), Payload: c.EmailStepIn(s.EmailStepInput)}, nil
	case externalapi.TelegramStepInputAutomationStepInputSum:
		return automationstep.Step{ID: stepIDIn(s.TelegramStepInput.ID), Payload: c.TelegramStepIn(s.TelegramStepInput)}, nil
	case externalapi.SmsStepInputAutomationStepInputSum:
		return automationstep.Step{ID: stepIDIn(s.SmsStepInput.ID), Payload: c.SmsStepIn(s.SmsStepInput)}, nil
	case externalapi.WaitStepInputAutomationStepInputSum:
		return automationstep.Step{ID: stepIDIn(s.WaitStepInput.ID), Payload: c.WaitStepIn(s.WaitStepInput)}, nil
	case externalapi.WaitUntilStepInputAutomationStepInputSum:
		w, err := c.WaitUntilStepIn(s.WaitUntilStepInput)
		return automationstep.Step{ID: stepIDIn(s.WaitUntilStepInput.ID), Payload: w}, err
	case externalapi.ApplyTagStepInputAutomationStepInputSum:
		return automationstep.Step{ID: stepIDIn(s.ApplyTagStepInput.ID), Payload: c.ApplyTagStepIn(s.ApplyTagStepInput)}, nil
	case externalapi.RemoveTagStepInputAutomationStepInputSum:
		return automationstep.Step{ID: stepIDIn(s.RemoveTagStepInput.ID), Payload: c.RemoveTagStepIn(s.RemoveTagStepInput)}, nil
	case externalapi.HttpStepInputAutomationStepInputSum:
		return automationstep.Step{ID: stepIDIn(s.HttpStepInput.ID), Payload: c.HttpStepIn(s.HttpStepInput)}, nil
	case externalapi.EnrollStepInputAutomationStepInputSum:
		return automationstep.Step{ID: stepIDIn(s.EnrollStepInput.ID), Payload: c.EnrollStepIn(s.EnrollStepInput)}, nil
	case externalapi.SetFieldStepInputAutomationStepInputSum:
		return setFieldStepIn(s.SetFieldStepInput), nil
	case externalapi.NotifyStepInputAutomationStepInputSum:
		return notifyStepIn(s.NotifyStepInput), nil
	case externalapi.RecordOptOutStepInputAutomationStepInputSum:
		return optOutStepIn(c, s.RecordOptOutStepInput), nil
	case externalapi.EndStepInputAutomationStepInputSum:
		return automationstep.Step{ID: stepIDIn(s.EndStepInput.ID), Payload: automationstep.End{}}, nil
	case externalapi.BranchStepInputAutomationStepInputSum:
		return branchStepIn(c, &s.BranchStepInput)
	case externalapi.SplitStepInputAutomationStepInputSum:
		return splitStepIn(c, &s.SplitStepInput)
	case externalapi.WaitForEventStepInputAutomationStepInputSum:
		return waitForEventStepIn(c, &s.WaitForEventStepInput)
	default:
		return automationstep.Step{}, nil // the save refuses a Step of no kind
	}
}

// waitUntilMomentIn maps a Wait until's moment onto its form's: a oneOf is beyond goverter, so only
// the switch is written here.
func waitUntilMomentIn(c Inputs, in externalapi.WaitUntilMomentInput) (automationstep.Until, error) {
	switch in.OneOf.Type {
	case externalapi.WaitUntilTimeOfDayInputWaitUntilMomentInputSum:
		return c.WaitUntilTimeOfDayIn(in.OneOf.WaitUntilTimeOfDayInput), nil
	case externalapi.WaitUntilDateInputWaitUntilMomentInputSum:
		return automationstep.OnDate{Date: c.WaitUntilDateIn(in.OneOf.WaitUntilDateInput)}, nil
	default:
		return nil, fmt.Errorf("the moment of form %q has no form of a wait until", in.OneOf.Type)
	}
}

// branchStepIn maps a Branch: each listed path with its Condition (the contract's typed tree is
// the stored shape, ADR 0169) and its Steps, its otherwise and its unknown path.
func branchStepIn(c Inputs, in *externalapi.BranchStepInput) (automationstep.Step, error) {
	b := automationstep.Branch{Paths: make([]automationstep.BranchPath, len(in.Paths))}
	for i := range in.Paths {
		p := &in.Paths[i]
		cond, err := condition.FromDTO[conditiontree.Branch](&p.Condition)
		if err != nil {
			return automationstep.Step{}, err
		}
		steps, err := pathStepsIn(c, p.Steps)
		if err != nil {
			return automationstep.Step{}, err
		}
		b.Paths[i] = automationstep.BranchPath{ID: stepIDIn(p.ID), Condition: cond, Steps: steps}
	}
	otherwise, err := c.AutomationPath(in.Otherwise)
	if err != nil {
		return automationstep.Step{}, err
	}
	b.Otherwise = otherwise
	if u, ok := in.Unknown.Get(); ok {
		unknown, err := c.AutomationPath(u)
		if err != nil {
			return automationstep.Step{}, err
		}
		b.Unknown = &unknown
	}
	return automationstep.Step{ID: stepIDIn(in.ID), Payload: b}, nil
}

// splitStepIn maps a Split: each path with its weight and its Steps. The save checks the weights.
func splitStepIn(c Inputs, in *externalapi.SplitStepInput) (automationstep.Step, error) {
	sp := automationstep.Split{
		ConversionWindowDays: int(in.ConversionWindowDays.Or(0)), // 0: none given, which the module defaults,
		Paths:                make([]automationstep.SplitPath, len(in.Paths)),
	}
	for i := range in.Paths {
		p := &in.Paths[i]
		steps, err := splitPathStepsIn(c, p.Steps)
		if err != nil {
			return automationstep.Step{}, err
		}
		sp.Paths[i] = automationstep.SplitPath{ID: stepIDIn(p.ID), Weight: int(p.Weight), Steps: steps}
	}
	return automationstep.Step{ID: stepIDIn(in.ID), Payload: sp}, nil
}

// waitForEventStepIn maps a Wait for event: its name, its timeout, what it awaits and its paths.
// The save checks them.
func waitForEventStepIn(c Inputs, in *externalapi.WaitForEventStepInput) (automationstep.Step, error) {
	awaits, err := waitForEventAwaitsIn(c, in.Awaits)
	if err != nil {
		return automationstep.Step{}, err
	}
	arrived, err := c.AutomationPath(in.Arrived)
	if err != nil {
		return automationstep.Step{}, err
	}
	timedOut, err := c.AutomationPath(in.TimedOut)
	if err != nil {
		return automationstep.Step{}, err
	}
	w := automationstep.WaitForEvent{
		Name: string(in.Name), TimeoutSeconds: int(in.TimeoutSeconds), Awaits: awaits, Arrived: arrived, TimedOut: timedOut,
	}
	if u, ok := in.Unknown.Get(); ok {
		unknown, err := c.AutomationPath(u)
		if err != nil {
			return automationstep.Step{}, err
		}
		w.Unknown = &unknown
	}
	return automationstep.Step{ID: stepIDIn(in.ID), Payload: w}, nil
}

// waitForEventAwaitsIn maps what a Wait for event waits for onto its kind's: a oneOf is beyond
// goverter, so only the switch is written here.
func waitForEventAwaitsIn(c Inputs, in externalapi.WaitForEventAwaitsInput) (automationstep.Awaits, error) {
	switch in.OneOf.Type {
	case externalapi.AwaitedEventInputWaitForEventAwaitsInputSum:
		return awaitedEventIn(in.OneOf.AwaitedEventInput)
	case externalapi.AwaitedMessageInputWaitForEventAwaitsInputSum:
		m := in.OneOf.AwaitedMessageInput
		return automationstep.AwaitedMessage{Step: automationstep.ID(m.Step), Engagement: c.MessageEngagementIn(m.Engagement)}, nil
	default:
		return nil, fmt.Errorf("what a wait for event awaits has no kind %q", in.OneOf.Type)
	}
}

// awaitedEventIn maps a Wait for event's Event matchers and its Condition (the contract's typed
// tree is the stored shape, ADR 0169). The save checks them.
func awaitedEventIn(in externalapi.AwaitedEventInput) (automationstep.Awaits, error) {
	matchers := make([]eventmatcher.Matcher, len(in.Matchers))
	for i := range in.Matchers {
		m := &in.Matchers[i]
		matcher, err := eventMatcherIn(&m.Selection, m.Filter)
		if err != nil {
			return nil, err
		}
		matchers[i] = matcher
	}
	cond, err := condition.FromOptionalDTO[conditiontree.WaitForEvent](in.Condition)
	if err != nil {
		return nil, err
	}
	return automationstep.AwaitedEvent{Matchers: matchers, Condition: cond}, nil
}

// ruleActionsPtrIn is the Actions an update replaces: omitted (nil) keeps the stored ones.
func ruleActionsPtrIn(c Inputs, actions []externalapi.RuleActionInput) *[]ruleaction.Action {
	if actions == nil {
		return nil
	}
	out := ruleActionsIn(c, actions)
	return &out
}

// ruleActionsIn maps a Rule's Actions, each by the member of the union its `type` selects.
func ruleActionsIn(c Inputs, in []externalapi.RuleActionInput) []ruleaction.Action {
	if in == nil {
		return nil
	}
	out := make([]ruleaction.Action, len(in))
	for i := range in {
		out[i] = ruleActionIn(c, &in[i].OneOf)
	}
	return out
}

func ruleActionIn(c Inputs, a *externalapi.RuleActionInputSum) ruleaction.Action {
	switch a.Type {
	case externalapi.ApplyTagActionInputRuleActionInputSum:
		return ruleaction.Action{Type: ruleaction.ApplyTag, Tag: a.ApplyTagActionInput.Tag}
	case externalapi.RemoveTagActionInputRuleActionInputSum:
		return ruleaction.Action{Type: ruleaction.RemoveTag, Tag: a.RemoveTagActionInput.Tag}
	case externalapi.EnrollActionInputRuleActionInputSum:
		return ruleaction.Action{Type: ruleaction.Enroll, AutomationID: convert.Key(a.EnrollActionInput.AutomationId)}
	case externalapi.HttpActionInputRuleActionInputSum:
		h := a.HttpActionInput
		return ruleaction.Action{Type: ruleaction.HTTP, ID: stringIn(h.ID), Call: c.HttpActionCall(h)}
	case externalapi.NotifyActionInputRuleActionInputSum:
		n := a.NotifyActionInput
		return ruleaction.Action{Type: ruleaction.Notify, MembershipIDs: convert.Keys(n.MembershipIds), Text: n.Text}
	case externalapi.SetFieldActionInputRuleActionInputSum:
		f := a.SetFieldActionInput
		return ruleaction.Action{Type: ruleaction.SetField, Field: f.Field, Value: setFieldValueIn(f.Value)}
	case externalapi.RecordOptOutActionInputRuleActionInputSum:
		o := a.RecordOptOutActionInput
		// A kind and an Automation or a Topic that do not go together name no source (the zero Source),
		// which the rules module refuses, naming the field.
		source, err := validation.SendingSourceOf(c.SendingSourceKindIn(o.SendingSource.Kind), entityIDPtrIn(o.SendingSource.AutomationId), entityIDPtrIn(o.SendingSource.TopicId))
		if err != nil {
			source = sendingsource.Source{}
		}
		return ruleaction.Action{Type: ruleaction.RecordOptOut, Channel: c.ChannelStateChannelIn(o.Channel), SendingSource: source}
	}
	panic(fmt.Sprintf("unexpected rule action type: %v", a.Type))
}

// setFieldValueIn is what a Set field writes, by the member of the union its `kind` selects. A
// subject is the Event the Rule fired on, the only one the contract takes of a Rule.
func setFieldValueIn(v externalapi.SetFieldValueInput) ruleaction.Value {
	switch v.OneOf.Type {
	case externalapi.SetFieldLiteralInputSetFieldValueInputSum:
		return ruleaction.Value{Kind: ruleaction.Literal, Literal: convert.RawValue(v.OneOf.SetFieldLiteralInput.Value)}
	case externalapi.SetFieldClearInputSetFieldValueInputSum:
		return ruleaction.Value{Kind: ruleaction.Clear}
	case externalapi.SetFieldPropertyInputSetFieldValueInputSum:
		p := v.OneOf.SetFieldPropertyInput
		return ruleaction.Value{Kind: ruleaction.Property, Source: ruleSourceIn(p.Subject), Key: p.Key}
	}
	panic(fmt.Sprintf("unexpected set field value kind: %v", v.OneOf.Type))
}

// ruleSourceIn is whose properties a Rule reads, by the member of the union its `kind` selects: the
// Event it fired on, the one subject the contract takes of a Rule.
func ruleSourceIn(s externalapi.RulePropertySourceInput) conditiontree.Source {
	if s.OneOf.Type == externalapi.TriggerSourceInputRulePropertySourceInputSum {
		return conditiontree.SourceTrigger
	}
	panic(fmt.Sprintf("unexpected rule property source: %v", s.OneOf.Type))
}

// segmentConditionIn is a Segment's Condition the request may leave out; nil when it is absent.
func segmentConditionIn(o externalapi.OptSegmentConditionInput) (*conditiontree.Segment, error) {
	return condition.FromOptionalDTO[conditiontree.Segment](o)
}

// automationTriggerIn is the Trigger a write gives, by its kind: an Event matcher, its filter the
// stored Condition of the place (ADR 0169), or a date (ADR 0126). A oneOf is beyond goverter, so the
// switch is written here; a Trigger of no kind is no matcher, which the save refuses.
func automationTriggerIn(c Inputs, t externalapi.AutomationTriggerInput) (automations.Trigger, error) {
	switch t.OneOf.Type {
	case externalapi.EventTriggerInputAutomationTriggerInputSum:
		ev := t.OneOf.EventTriggerInput
		filter, err := condition.FromOptionalDTO[conditiontree.EventFilter](ev.Filter)
		if err != nil {
			return nil, err
		}
		matcher := eventmatcher.Matcher{Filter: filter}
		switch ev.Selection.OneOf.Type {
		case externalapi.AutomationStartSystemSelectionInputAutomationStartSelectionInputSum:
			selection := ev.Selection.OneOf.AutomationStartSystemSelectionInput
			matcher.Kind, matcher.Action = eventmatcher.SelectionSystem, string(selection.Action)
			matcher.Channels = lo.Map(selection.Channels, func(channel externalapi.ChannelStateChannel, _ int) channels.Channel {
				return c.ChannelStateChannelIn(channel)
			})
		case externalapi.InstanceActivityEventSelectionInputAutomationStartSelectionInputSum:
			matcher.Kind, matcher.Action = eventmatcher.SelectionInstanceActivity, string(ev.Selection.OneOf.InstanceActivityEventSelectionInput.Action)
		case externalapi.CustomerEventSelectionInputAutomationStartSelectionInputSum:
			matcher.Kind, matcher.Action = eventmatcher.SelectionCustomer, ev.Selection.OneOf.CustomerEventSelectionInput.Action
		}
		return automations.EventTrigger{Matcher: matcher}, nil
	case externalapi.SegmentTriggerInputAutomationTriggerInputSum:
		seg := t.OneOf.SegmentTriggerInput
		refresh, _ := seg.Refresh.Get()
		return automations.SegmentTrigger{
			Snapshot: segmenttrigger.Snapshot{SegmentID: EntityKey(seg.SegmentId)}, Refresh: refresh,
		}, nil
	case externalapi.DateTriggerInputAutomationTriggerInputSum:
		return automations.DateTrigger{Date: c.DateTriggerIn(t.OneOf.DateTriggerInput)}, nil
	}
	// A Trigger of no kind is an Event Trigger with no action, which the save refuses.
	return automations.EventTrigger{}, nil
}

// dateFieldIn is the date field a date Trigger names, by its kind: the birthday, or a Custom field by
// its key. A field of no kind names none, which the save refuses.
func dateFieldIn(f externalapi.DateFieldInput) datetrigger.Field {
	switch f.OneOf.Type {
	case externalapi.BirthdayDateFieldInputDateFieldInputSum:
		return datetrigger.Field{Kind: datetrigger.Birthday}
	case externalapi.CustomFieldDateFieldInputDateFieldInputSum:
		return datetrigger.Field{Kind: datetrigger.CustomField, Key: f.OneOf.CustomFieldDateFieldInput.Key}
	}
	return datetrigger.Field{}
}

// dateOffsetDaysIn is a date's offset in days, which the save holds to its bound.
func dateOffsetDaysIn(days externalapi.DateOffsetDays) int { return int(days) }

// automationEntryIn is the Entry policy and the Enrollment key a write gives with its Trigger, an
// Event Trigger's: an omitted field is left to the module's default, which for the key is none.
func automationEntryIn(c Inputs, t externalapi.AutomationTriggerInput) automations.Entry {
	if t.OneOf.Type == externalapi.SegmentTriggerInputAutomationTriggerInputSum {
		seg := t.OneOf.SegmentTriggerInput
		var e automations.Entry
		if policy, ok := seg.EntryPolicy.Get(); ok {
			e.Policy = c.EntryPolicy(policy)
		}
		if hours, ok := seg.CooldownHours.Get(); ok {
			e.CooldownHours = new(int(hours))
		}
		return e
	}
	if t.OneOf.Type != externalapi.EventTriggerInputAutomationTriggerInputSum {
		return automations.Entry{}
	}
	ev := t.OneOf.EventTriggerInput
	var e automations.Entry
	if policy, ok := ev.EntryPolicy.Get(); ok {
		e.Policy = c.EntryPolicy(policy)
	}
	if hours, ok := ev.CooldownHours.Get(); ok {
		e.CooldownHours = new(int(hours))
	}
	if key, ok := ev.EnrollmentKey.Get(); ok {
		e.Key = &key
	}
	return e
}

// automationEntryPtrIn is the Entry policy an update replaces with its Trigger: omitted (nil) with
// the Trigger keeps the stored one.
func automationEntryPtrIn(c Inputs, o externalapi.OptAutomationTriggerInput) *automations.Entry {
	t, ok := o.Get()
	if !ok {
		return nil
	}
	return new(automationEntryIn(c, t))
}

// eventMatcherIn is an exit or goal event a write gives: an Event matcher, its filter the stored
// Condition of the Event filter's place (ADR 0133, ADR 0169).
func eventMatcherIn(inputSelection json.Marshaler, input externalapi.OptEventFilterInput) (eventmatcher.Matcher, error) {
	filter, err := condition.FromOptionalDTO[conditiontree.EventFilter](input)
	if err != nil {
		return eventmatcher.Matcher{}, err
	}
	raw, err := inputSelection.MarshalJSON()
	if err != nil {
		return eventmatcher.Matcher{}, err
	}
	var selection eventmatcher.Selection
	if err := json.Unmarshal(raw, &selection); err != nil {
		return eventmatcher.Matcher{}, err
	}
	return eventmatcher.Matcher{Kind: selection.Kind, Action: selection.Action, Channels: selection.Channels, Filter: filter}, nil
}

// automationExitsIn is the exit events a write gives; nil when it gives none.
func automationExitsIn(exits []externalapi.AutomationExitMatcherInput) ([]eventmatcher.Matcher, error) {
	if exits == nil {
		return nil, nil
	}
	out := make([]eventmatcher.Matcher, len(exits))
	for i := range exits {
		e := &exits[i]
		m, err := eventMatcherIn(&e.Selection, e.Filter)
		if err != nil {
			return nil, err
		}
		m.CoversAutomationEmail = e.CoversAutomationEmail.Or(false)
		out[i] = m
	}
	return out, nil
}

// automationExitsPtrIn is the exit events an update replaces: an omitted list (nil) keeps the
// stored ones, an empty list removes them.
func automationExitsPtrIn(exits []externalapi.AutomationExitMatcherInput) (*[]eventmatcher.Matcher, error) {
	out, err := automationExitsIn(exits)
	if err != nil || out == nil {
		return nil, err
	}
	return &out, nil
}

// automationGoalIn is the goal event a write gives; nil for null or omitted, which is none.
func automationGoalIn(o externalapi.OptNilEventMatcherInput) (*eventmatcher.Matcher, error) {
	g, ok := o.Get()
	if !ok {
		return nil, nil
	}
	m, err := eventMatcherIn(&g.Selection, g.Filter)
	if err != nil {
		return nil, err
	}
	return &m, nil
}

// automationGoalPatch is the goal event an update writes: omitted keeps it, null removes it.
func automationGoalPatch(o externalapi.OptNilEventMatcherInput) (patch.Field[eventmatcher.Matcher], error) {
	g, err := automationGoalIn(o)
	if err != nil {
		return patch.Keep[eventmatcher.Matcher](), err
	}
	if g == nil {
		return patch.Of(eventmatcher.Matcher{}, o.IsSet(), true), nil
	}
	return patch.Set(*g), nil
}

// automationTriggerPtrIn is the Trigger an update replaces: omitted (nil) keeps the stored one.
func automationTriggerPtrIn(c Inputs, o externalapi.OptAutomationTriggerInput) (automations.Trigger, error) {
	t, ok := o.Get()
	if !ok {
		return nil, nil
	}
	return automationTriggerIn(c, t)
}

// ruleConditionIn is a Rule's Condition the request may leave out; nil when it is absent.
func ruleConditionIn(o externalapi.OptRuleConditionInput) (*conditiontree.Rule, error) {
	return condition.FromOptionalDTO[conditiontree.Rule](o)
}

// eventPropertiesIn is an Event's properties with their numbers as sent (convert.NumberMap).
func eventPropertiesIn(o externalapi.OptNilJsonObject) map[string]any {
	return convert.NumberMap(o.Or(nil))
}

// blocksIn and blocksPatch are a message's document of Email blocks (ADR 0218): absent (nil, as
// the generated client reads an absent array) writes none, and an update keeps the stored one.
func blocksIn(doc []externalapi.EmailBlock) json.RawMessage {
	return convert.BlocksJSON(doc, doc != nil)
}

func blocksPatch(doc []externalapi.EmailBlock) patch.Field[json.RawMessage] {
	if doc == nil {
		return patch.Keep[json.RawMessage]()
	}
	return patch.Set(convert.BlocksJSON(doc, true))
}

// stylePatch is the style of an update: absent, the stored one stays.
func stylePatch(c Inputs, o externalapi.OptMessageStyleInput) patch.Field[emailblocks.Style] {
	return patch.FromPtr(messageStyleIn(c, o))
}

// previewTextIn and previewTextPatch are a message's preview text: absent, a create has none and an
// update keeps the stored one.
func previewTextIn(o externalapi.OptPreviewText) string { return string(o.Or("")) }

func previewTextPatch(o externalapi.OptPreviewText) patch.Field[string] {
	return convert.StringPatch(o)
}

// nilBlocksIn is an email step's document of Email blocks (ADR 0218): null, as absent, is a step
// with nothing written.
func nilBlocksIn(o externalapi.OptNilEmailBlockArray) json.RawMessage {
	return convert.BlocksJSON(o.Value, o.Set && !o.Null)
}

// messageStyleIn is a message's style, nil when the request names none: the Brand kit's then.
func messageStyleIn(c Inputs, o externalapi.OptMessageStyleInput) *emailblocks.Style {
	return convert.PtrVia(o, c.MessageStyleIn)
}

// nilObjectIn is an opaque object of a write as plain values; nil when absent or null.
func nilObjectIn(o externalapi.OptNilJsonObject) map[string]any { return convert.RawMap(o.Or(nil)) }

// nilObjectPatch is an opaque object of an update: an absent key keeps, an
// explicit null clears.
func nilObjectPatch(o externalapi.OptNilJsonObject) patch.Field[map[string]any] {
	return convert.MapPatch(o)
}

func intPtr[T ~int32](o interface{ Get() (T, bool) }) *int {
	return convert.PtrVia(o, func(v T) int { return int(v) })
}

// emailCreateContent is the content of a new email Broadcast (ADR 0210): an omitted one takes
// email's defaults.
func emailCreateContent(c Inputs, o externalapi.OptEmailBroadcastContentInput) broadcasts.ContentInput {
	return c.EmailBroadcastContentIn(o.Or(externalapi.EmailBroadcastContentInput{}))
}

// emailContentPatch is the content of an email Broadcast's update: absent keeps the content.
func emailContentPatch(c Inputs, o externalapi.OptEmailBroadcastContentInput) broadcasts.ContentPatch {
	in, ok := o.Get()
	if !ok {
		return nil
	}
	return c.EmailBroadcastContentPatch(in)
}

// smsCreateContent is the content of a new SMS Broadcast (ADR 0210): an omitted one takes SMS's
// defaults.
func smsCreateContent(c Inputs, o externalapi.OptSmsBroadcastContentInput) broadcasts.ContentInput {
	return c.SmsBroadcastContentIn(o.Or(externalapi.SmsBroadcastContentInput{}))
}

// smsContentPatch is the content of an SMS Broadcast's update: absent keeps the content.
func smsContentPatch(c Inputs, o externalapi.OptSmsBroadcastContentInput) broadcasts.ContentPatch {
	in, ok := o.Get()
	if !ok {
		return nil
	}
	return c.SmsBroadcastContentPatch(in)
}

// telegramCreateContent is the content of a new Telegram Broadcast (ADR 0210): an omitted one takes
// Telegram's defaults.
func telegramCreateContent(c Inputs, o externalapi.OptTelegramBroadcastContentInput) broadcasts.ContentInput {
	return c.TelegramBroadcastContentIn(o.Or(externalapi.TelegramBroadcastContentInput{}))
}

// telegramContentPatch is the content of a Telegram Broadcast's update: absent keeps the content.
func telegramContentPatch(c Inputs, o externalapi.OptTelegramBroadcastContentInput) broadcasts.ContentPatch {
	in, ok := o.Get()
	if !ok {
		return nil
	}
	return c.TelegramBroadcastContentPatch(in)
}

// BroadcastCreate is the domain's create input of a Broadcast's body, whatever its Channel.
func BroadcastCreate(c Inputs, in *externalapi.CreateBroadcastInput) broadcasts.CreateInput {
	switch sum := in.OneOf; sum.Type {
	case externalapi.CreateSmsBroadcastInputCreateBroadcastInputSum:
		return c.SmsBroadcastCreate(sum.CreateSmsBroadcastInput)
	case externalapi.CreateTelegramBroadcastInputCreateBroadcastInputSum:
		return c.TelegramBroadcastCreate(sum.CreateTelegramBroadcastInput)
	case externalapi.CreateEmailBroadcastInputCreateBroadcastInputSum:
	}
	return c.EmailBroadcastCreate(in.OneOf.CreateEmailBroadcastInput)
}

// BroadcastUpdate is the domain's update of a Broadcast's body, whatever its Channel, on the Revision
// the request's If-Match names, and the Channel the body names.
func BroadcastUpdate(c Inputs, in *externalapi.UpdateBroadcastInput, ifMatch string) (broadcasts.UpdateInput, channels.Channel, error) {
	switch sum := in.OneOf; sum.Type {
	case externalapi.UpdateSmsBroadcastInputUpdateBroadcastInputSum:
		out, err := c.SmsBroadcastUpdate(sum.UpdateSmsBroadcastInput, ifMatch)
		return out, channels.SMS, err
	case externalapi.UpdateTelegramBroadcastInputUpdateBroadcastInputSum:
		out, err := c.TelegramBroadcastUpdate(sum.UpdateTelegramBroadcastInput, ifMatch)
		return out, channels.Telegram, err
	case externalapi.UpdateEmailBroadcastInputUpdateBroadcastInputSum:
	}
	out, err := c.EmailBroadcastUpdate(in.OneOf.UpdateEmailBroadcastInput, ifMatch)
	return out, channels.Email, err
}

// consentChannelIn is the Channel of an opt-out: the contract's default, `email`, is set on the
// decoded request (ogen), so an omitted Channel arrives as that.
func consentChannelIn(c Inputs, o externalapi.OptConsentChannel) channels.Channel {
	return c.ConsentChannel(o.Value)
}

// broadcastChannelPtrIn is the Channel a Segment preview is narrowed to: nil for every Channel.
func broadcastChannelPtrIn(c Inputs, o externalapi.OptBroadcastChannel) *channels.Channel {
	return convert.PtrVia(o, c.BroadcastChannel)
}

// broadcastChannelsIn is the Channels a list is narrowed to: none for every Channel.
// visitorNamespaceIn is whose id an Erasure's visitor id is: empty when the request names none, which
// the use case reads as the tracker's.
func visitorNamespaceIn(o externalapi.OptString) visitornamespace.Namespace {
	return visitornamespace.Namespace(o.Or(""))
}

func broadcastChannelsIn(c Inputs, o externalapi.OptBroadcastChannel) []channels.Channel {
	v, ok := o.Get()
	if !ok {
		return nil
	}
	return []channels.Channel{c.BroadcastChannel(v)}
}

// errUnknownProvider: a config whose kind the contract does not know, which the decoder never
// lets through.
var errUnknownProvider = errors.New("unsupported provider")

// integrationConfigIn maps the typed config union of an update onto the module's provider-neutral
// input; a oneOf is beyond goverter, so only the switch is written here.
func integrationConfigIn(c Inputs, in externalapi.IntegrationConfigInput) (integrations.ConfigInput, error) {
	switch in.OneOf.Type {
	case externalapi.ConnectedSmsConfigInputIntegrationConfigInputSum:
		cfg := in.OneOf.ConnectedSmsConfigInput
		return integrations.ConfigInput{SMS: &integrations.SMSConfig{ConnectionID: convert.Key(cfg.ConnectionId), Settings: cfg.Settings}}, nil
	case externalapi.ConnectedSesConfigInputIntegrationConfigInputSum:
		cfg := in.OneOf.ConnectedSesConfigInput
		return integrations.ConfigInput{SES: &integrations.SESConfig{
			ConnectionID: convert.Key(cfg.ConnectionId), From: string(cfg.From), FromName: cfg.FromName,
			ConfigurationSet: string(cfg.ConfigurationSet.Or("")),
		}}, nil
	case externalapi.ConnectedSmtpConfigInputIntegrationConfigInputSum:
		cfg := in.OneOf.ConnectedSmtpConfigInput
		return integrations.ConfigInput{SMTP: &integrations.SMTPConfig{ConnectionID: convert.Key(cfg.ConnectionId), From: string(cfg.From), FromName: cfg.FromName}}, nil
	case externalapi.GenericConfigInputIntegrationConfigInputSum:
		return genericConfigIn(c, in.OneOf.GenericConfigInput), nil
	case externalapi.ConnectedTelegramConfigInputIntegrationConfigInputSum:
		cfg := in.OneOf.ConnectedTelegramConfigInput
		return integrations.ConfigInput{Telegram: &integrations.TelegramConfig{ConnectionID: convert.Key(cfg.ConnectionId)}}, nil
	}
	return integrations.ConfigInput{}, errUnknownProvider
}

// integrationCreateConfigIn is integrationConfigIn for a create, whose union is a type of its own.
func integrationCreateConfigIn(c Inputs, in externalapi.CreateIntegrationConfigInput) (integrations.ConfigInput, error) {
	switch in.OneOf.Type {
	case externalapi.ConnectedSmsConfigInputCreateIntegrationConfigInputSum:
		cfg := in.OneOf.ConnectedSmsConfigInput
		return integrations.ConfigInput{SMS: &integrations.SMSConfig{ConnectionID: convert.Key(cfg.ConnectionId), Settings: cfg.Settings}}, nil
	case externalapi.ConnectedSesConfigInputCreateIntegrationConfigInputSum:
		cfg := in.OneOf.ConnectedSesConfigInput
		return integrations.ConfigInput{SES: &integrations.SESConfig{
			ConnectionID: convert.Key(cfg.ConnectionId), From: string(cfg.From), FromName: cfg.FromName,
			ConfigurationSet: string(cfg.ConfigurationSet.Or("")),
		}}, nil
	case externalapi.ConnectedSmtpConfigInputCreateIntegrationConfigInputSum:
		cfg := in.OneOf.ConnectedSmtpConfigInput
		return integrations.ConfigInput{SMTP: &integrations.SMTPConfig{ConnectionID: convert.Key(cfg.ConnectionId), From: string(cfg.From), FromName: cfg.FromName}}, nil
	case externalapi.GenericConfigInputCreateIntegrationConfigInputSum:
		return genericConfigIn(c, in.OneOf.GenericConfigInput), nil
	case externalapi.ConnectedTelegramConfigInputCreateIntegrationConfigInputSum:
		cfg := in.OneOf.ConnectedTelegramConfigInput
		return integrations.ConfigInput{Telegram: &integrations.TelegramConfig{ConnectionID: convert.Key(cfg.ConnectionId)}}, nil
	}
	return integrations.ConfigInput{}, errUnknownProvider
}

// genericConfigIn maps a sender of any Provider: its Channel, its Connection if it has one and the
// values the Provider's use schema checks.
func genericConfigIn(c Inputs, cfg externalapi.GenericConfigInput) integrations.ConfigInput {
	var connection *int64
	if id, ok := cfg.ConnectionId.Get(); ok {
		connection = new(convert.Key(id))
	}
	return integrations.ConfigInput{Generic: &integrations.GenericConfig{
		ProviderID: providers.ID(cfg.ProviderId), ConnectionID: connection,
		Channel: c.IntegrationChannelIn(cfg.Channel), Values: cfg.Values,
	}}
}

func integrationConfigPatch(c Inputs, o externalapi.OptIntegrationConfigInput) (patch.Field[integrations.ConfigInput], error) {
	v, ok := o.Get()
	if !ok {
		return patch.Keep[integrations.ConfigInput](), nil
	}
	cfg, err := integrationConfigIn(c, v)
	if err != nil {
		return patch.Field[integrations.ConfigInput]{}, err
	}
	return patch.Set(cfg), nil
}

func createSegmentCondition(g externalapi.SegmentConditionInput) (*conditiontree.Segment, error) {
	def, err := condition.FromDTO[conditiontree.Segment](&g)
	if err != nil {
		return nil, err
	}
	return &def, nil
}

func segmentConditionPatch(o externalapi.OptSegmentConditionInput) (patch.Field[conditiontree.Segment], error) {
	def, err := condition.FromOptionalDTO[conditiontree.Segment](o)
	if err != nil {
		return patch.Field[conditiontree.Segment]{}, err
	}
	return patch.FromPtr(def), nil
}

// reportVersionIn is the version number a report names, nil for the live version.
func reportVersionIn(o externalapi.OptInt32) *int {
	v, named := o.Get()
	if !named {
		return nil
	}
	return new(int(v))
}

// theAPIVouches is true: goverter has no constant for a field, and a write through the API is the
// customer's server asserting the keys (ADR 0265).
func theAPIVouches(externalapi.UpsertContactInput) bool { return true }

// PreviewAutomation translates the scoped Contact and the author's sample data.
func PreviewAutomation(c Inputs, req *externalapi.PathPreviewInput) automations.PathPreviewInput {
	return automations.PathPreviewInput{
		ContactID: EntityKey(req.ContactId),
		Draft:     req.Version == externalapi.PathPreviewVersionDraft,
		WaitOutcomes: lo.MapValues(req.WaitOutcomes.Or(nil), func(v externalapi.PreviewWaitOutcome, _ string) automations.WaitOutcome {
			return c.PreviewWaitOutcome(v)
		}),
		HTTPSamples:     lo.MapValues(req.HttpSamples.Or(nil), func(v externalapi.JsonObject, _ string) map[string]any { return convert.NumberMap(v) }),
		EventProperties: convert.NumberMap(req.EventProperties.Or(nil)),
	}
}

// providerIDIn is the adapter id a contract's plain string names (the catalog's set is open, so the
// contract carries no enum).
func providerIDIn(v string) providers.ID { return providers.ID(v) }
