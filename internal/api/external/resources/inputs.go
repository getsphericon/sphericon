package resources

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/go-faster/jx"
	"github.com/samber/lo"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/problem/response"
	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/domain/contacts/confirmations"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/contacts/engagementtracking"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventrecording"
	"github.com/getsphericon/sphericon/internal/domain/contacts/segments"
	"github.com/getsphericon/sphericon/internal/domain/contacts/topics"
	"github.com/getsphericon/sphericon/internal/domain/content/emailtemplates"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/identity/invitations"
	"github.com/getsphericon/sphericon/internal/domain/identity/organizationpeople"
	"github.com/getsphericon/sphericon/internal/domain/insights/dataexport"
	"github.com/getsphericon/sphericon/internal/domain/insights/warehousefeeds"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/series"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/webhookendpoints"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/workspaceresults"
	"github.com/getsphericon/sphericon/internal/domain/sending/adspend"
	"github.com/getsphericon/sphericon/internal/domain/sending/adspendreadings"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingdomains"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/eventlogpage"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/kernel/reportday"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/usecase/analyticsreport"
	"github.com/getsphericon/sphericon/internal/usecase/imageupload"
	"github.com/getsphericon/sphericon/internal/usecase/organizationprovisioning"
	"github.com/getsphericon/sphericon/internal/usecase/segmentpreview"
	"github.com/getsphericon/sphericon/internal/usecase/teammembers"
	"github.com/getsphericon/sphericon/internal/usecase/unsubscriberecording"
	"github.com/getsphericon/sphericon/internal/usecase/workspaceview"
	"github.com/getsphericon/sphericon/internal/vocabulary/adspendorigin"
	"github.com/getsphericon/sphericon/internal/vocabulary/adspendoverlap"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/customerimportmode"
	"github.com/getsphericon/sphericon/internal/vocabulary/customfieldtype"
	"github.com/getsphericon/sphericon/internal/vocabulary/datetrigger"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailverifiedvia"
	"github.com/getsphericon/sphericon/internal/vocabulary/entrypolicy"
	"github.com/getsphericon/sphericon/internal/vocabulary/eventmatcher"
	"github.com/getsphericon/sphericon/internal/vocabulary/httpspec"
	"github.com/getsphericon/sphericon/internal/vocabulary/memberrole"
	"github.com/getsphericon/sphericon/internal/vocabulary/messagekind"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
	"github.com/getsphericon/sphericon/internal/vocabulary/ruleaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/runstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/seriesdef"
	"github.com/getsphericon/sphericon/internal/vocabulary/telegram"
	"github.com/getsphericon/sphericon/internal/vocabulary/templatepurpose"
	"github.com/getsphericon/sphericon/internal/vocabulary/trackingconsent"
	"github.com/getsphericon/sphericon/internal/vocabulary/warehousefeedstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/webhookattemptoutcome"
	"github.com/getsphericon/sphericon/internal/vocabulary/whatsappmessage"
	"github.com/getsphericon/sphericon/internal/vocabulary/winnermetric"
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
// goverter:extend seriesMaxItemsIn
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
// goverter:extend nilContactNamePatch
// goverter:extend nilContactCityPatch
// goverter:extend nilImageURLPatch
// goverter:extend nilDatePatch
// goverter:extend nilEntityIDPatch
// goverter:extend boolPatch
// goverter:extend serverVerifiedIn
// goverter:extend maxPerSecondPatch
// goverter:extend maxPerDayPatch
// goverter:extend buttonsPtrIn
// goverter:extend buttonsPatch
// goverter:extend stringIn
// goverter:extend emailIn
// goverter:extend signingSecretIn
// goverter:extend stringPtrIn
// goverter:extend entityIDPtrIn
// goverter:extend nilStringPtrIn
// goverter:extend nilEmailPtrIn
// goverter:extend nilTimeZonePtrIn
// goverter:extend nilCountryPtrIn
// goverter:extend nilLocalePtrIn
// goverter:extend nilContactNamePtrIn
// goverter:extend nilContactCityPtrIn
// goverter:extend nilClientEventIDIn
// goverter:extend nilImageURLPtrIn
// goverter:extend nilDatePtrIn
// goverter:extend nilEntityIDPtrIn
// goverter:extend boolIn
// goverter:extend boolPtrIn
// goverter:extend whatsAppVariablePtrIn
// goverter:extend whatsAppMediaPtrIn
// goverter:extend splitShareIn
// goverter:extend splitMetricIn
// goverter:extend splitHoursIn
// goverter:extend int32ToInt
// goverter:extend entityIDIn
// goverter:extend integrationCreateConfigIn
// goverter:extend firstSenderConfigIn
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
	// A review's planned start is one instant (ADR 0272), none when the request names none.
	// goverter:map . Planned | plannedStartIn
	BroadcastReview(at externalapi.OptTimestamp) broadcasts.ReviewInput
	// goverter:enum:transform value
	EnrollmentProgressState(source externalapi.EnrollmentProgressState) runstate.ProgressState

	// goverter:enum:transform value
	PreviewWaitOutcome(source externalapi.PreviewWaitOutcome) automations.WaitOutcome

	// goverter:enum:transform value
	CustomerImportMode(source externalapi.CustomerImportMode) customerimportmode.Mode
	// goverter:map PageToken.Value PageToken
	CustomerPreview(source *externalapi.CustomerImportPageInput) connections.CustomerPreviewInput

	// goverter:map Values.Value Values
	// goverter:map Secrets Secrets | providerSecrets
	ConnectionAuthorization(input externalapi.ConnectionAuthorizationInput) providercatalog.Fields

	ConnectionCreate(input *externalapi.CreateConnectionInput) connections.CreateInput

	// ConnectionID comes from the path.
	// goverter:ignore ConnectionID
	WarehouseFeedTurnOn(source *externalapi.TurnOnWarehouseFeedInput) warehousefeeds.TurnOnInput
	// goverter:enum:transform value
	WarehouseFeedInterval(source externalapi.WarehouseFeedInterval) warehousefeedstate.Interval
	// goverter:enum:transform value
	WarehouseFeedTable(source externalapi.WarehouseFeedTableName) warehousefeedstate.Table
	// goverter:enum:transform value
	AdSpendOverlapChoice(source externalapi.AdSpendOverlapChoice) adspendoverlap.Choice
	// goverter:enum:transform value
	AdSpendOrigin(source externalapi.AdSpendOrigin) adspendorigin.Origin
	SettleAdSpendOverlap(source *externalapi.SettleAdSpendOverlapInput) adspendreadings.SettleOverlapInput
	// goverter:map AccountID.Value AccountID
	AdSpendPlace(source externalapi.AdSpendPlace) adspendoverlap.Place

	// The first sender's Inbound adapter is set after the account exists, with `PUT /integrations/{id}`.
	// goverter:ignore Inbound
	FirstSenderCreate(source externalapi.FirstSenderInput) (integrations.CreateInput, error)
	// goverter:map Dependencies.Value Dependencies
	ConnectionOptions(input *externalapi.ConnectionOptionsInput) connections.SenderOptionsInput

	// goverter:map Authorization.Value Authorization
	// goverter:map Revision | ifMatchRevisionPtr
	// A person vouches for the subscribers in the frontend (ADR 0428): the API only reads it.
	// goverter:ignore VouchForSubscribers
	// goverter:context ifMatch
	ConnectionUpdate(input *externalapi.UpdateConnectionInput, ifMatch string) (connections.UpdateInput, error)

	// goverter:map SendingSource Source | sendingSourceIn
	// goverter:map Channel | consentChannelIn
	// goverter:ignore Via
	OptOut(source *externalapi.CreateUnsubscribeInput) (unsubscriberecording.OptOutInput, error)
	// goverter:enum:transform value
	SendingSourceKindIn(source externalapi.SendingSourceKind) sendingsource.Kind
	// goverter:enum:transform value
	ContactAliasKeyIn(source externalapi.ContactAliasKey) contacts.AliasKey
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

	// The content of each Channel's Variant, on create and update. An email one is rendered from its
	// document, style and preview text (ADR 0218); a create without a style takes the Brand kit's. The
	// From address is the Broadcast's, beside its Variants, so the functions that call these set it.
	// goverter:ignore FromEmail
	// goverter:map Doc | blocksIn
	// goverter:map PreviewText | previewTextIn
	EmailBroadcastVariantIn(source externalapi.EmailBroadcastVariantInput) broadcasts.EmailContentInput
	// goverter:ignore FromEmail
	// goverter:map Doc | blocksPatch
	// goverter:map Style | stylePatch
	// goverter:map PreviewText | previewTextPatch
	EmailBroadcastVariantPatch(source externalapi.UpdateEmailBroadcastVariantInput) broadcasts.EmailContentPatch
	TelegramBroadcastVariantIn(source externalapi.TelegramBroadcastVariantInput) broadcasts.TelegramContentInput
	TelegramBroadcastVariantPatch(source externalapi.UpdateTelegramBroadcastVariantInput) broadcasts.TelegramContentPatch
	SmsBroadcastVariantIn(source externalapi.SMSBroadcastVariantInput) broadcasts.SMSContentInput
	SmsBroadcastVariantPatch(source externalapi.UpdateSMSBroadcastVariantInput) broadcasts.SMSContentPatch
	// A Broadcast of each Channel: its content is that Channel's, an omitted one the Channel's
	// defaults on create and the stored content on update (ADR 0119). The Revision of an update is
	// the request's If-Match (ifMatch), as response.RevisionOf reads it.
	// goverter:map . Content | emailCreateContent
	// goverter:map . MoreContent | emailMoreContent
	// goverter:map . Split
	EmailBroadcastCreate(source externalapi.CreateEmailBroadcastInput) broadcasts.CreateInput
	// goverter:map SegmentID SegmentID | entityIDPatch
	// goverter:map Revision | ifMatchRevisionPtr
	// goverter:context ifMatch
	// goverter:map FromEmail Content | emailContentPatch
	// goverter:map Variants Variants | emailVariants
	// goverter:map . Split
	EmailBroadcastUpdate(source externalapi.UpdateEmailBroadcastInput, ifMatch string) (broadcasts.UpdateInput, error)
	// goverter:map . Content | smsCreateContent
	// goverter:map . MoreContent | smsMoreContent
	// goverter:map . Split
	SmsBroadcastCreate(source externalapi.CreateSMSBroadcastInput) broadcasts.CreateInput
	// goverter:map SegmentID SegmentID | entityIDPatch
	// goverter:map Revision | ifMatchRevisionPtr
	// goverter:context ifMatch
	// The Broadcast's own content is email's From address alone, so this Channel's edit has none: its Variants
	// carry theirs.
	// goverter:ignore Content
	// goverter:map Variants Variants | smsVariants
	// goverter:map . Split
	SmsBroadcastUpdate(source externalapi.UpdateSMSBroadcastInput, ifMatch string) (broadcasts.UpdateInput, error)
	// goverter:map . Content | whatsAppCreateContent
	// goverter:map . MoreContent | whatsAppMoreContent
	// goverter:map . Split
	WhatsAppBroadcastCreate(source externalapi.CreateWhatsAppBroadcastInput) broadcasts.CreateInput
	// goverter:map SegmentID SegmentID | entityIDPatch
	// goverter:map Revision | ifMatchRevisionPtr
	// goverter:context ifMatch
	// The Broadcast's own content is email's From address alone, so this Channel's edit has none: its Variants
	// carry theirs.
	// goverter:ignore Content
	// goverter:map Variants Variants | whatsAppVariants
	// goverter:map . Split
	WhatsAppBroadcastUpdate(source externalapi.UpdateWhatsAppBroadcastInput, ifMatch string) (broadcasts.UpdateInput, error)
	// goverter:map . Content | telegramCreateContent
	// goverter:map . MoreContent | telegramMoreContent
	// goverter:map . Split
	TelegramBroadcastCreate(source externalapi.CreateTelegramBroadcastInput) broadcasts.CreateInput
	// goverter:map SegmentID SegmentID | entityIDPatch
	// goverter:map Revision | ifMatchRevisionPtr
	// goverter:context ifMatch
	// The Broadcast's own content is email's From address alone, so this Channel's edit has none: its Variants
	// carry theirs.
	// goverter:ignore Content
	// goverter:map Variants Variants | telegramVariants
	// goverter:map . Split
	TelegramBroadcastUpdate(source externalapi.UpdateTelegramBroadcastInput, ifMatch string) (broadcasts.UpdateInput, error)
	// goverter:map Weekdays | weekdaysIn
	// goverter:map DayOfMonth | dayOfMonthIn
	BroadcastSeriesSchedule(source externalapi.BroadcastSeriesScheduleInput) seriesdef.Schedule
	// goverter:enum:transform value
	BroadcastSeriesRecurrence(source externalapi.BroadcastSeriesRecurrence) seriesdef.Recurrence
	// goverter:map Channel Channels | broadcastChannelsIn
	// goverter:map . Page | seriesPageIn
	// goverter:ignore Search
	BroadcastSeriesList(source externalapi.BroadcastSeriesListParams) series.ListInput
	// goverter:map . Content | emailSeriesContentIn
	// goverter:map . Refs
	// goverter:map FeedURL | seriesFeedURLIn
	EmailBroadcastSeriesDefinition(source externalapi.EmailBroadcastSeriesDefinitionInput) series.Definition
	// goverter:map . Channel | emailSeriesCreateChannel
	EmailBroadcastSeriesCreate(source *externalapi.CreateEmailBroadcastSeriesInput) series.CreateInput
	// goverter:map Definition | emailSeriesDefinitionPtr
	// goverter:map Revision | ifMatchRevisionPtr
	// goverter:context ifMatch
	EmailBroadcastSeriesUpdate(source *externalapi.UpdateEmailBroadcastSeriesInput, ifMatch string) (series.UpdateInput, error)
	// goverter:map . Content | smsSeriesContentIn
	// goverter:map . Refs
	// goverter:map FeedURL | seriesFeedURLIn
	SmsBroadcastSeriesDefinition(source externalapi.SMSBroadcastSeriesDefinitionInput) series.Definition
	// goverter:map . Channel | smsSeriesCreateChannel
	SmsBroadcastSeriesCreate(source *externalapi.CreateSMSBroadcastSeriesInput) series.CreateInput
	// goverter:map Definition | smsSeriesDefinitionPtr
	// goverter:map Revision | ifMatchRevisionPtr
	// goverter:context ifMatch
	SmsBroadcastSeriesUpdate(source *externalapi.UpdateSMSBroadcastSeriesInput, ifMatch string) (series.UpdateInput, error)
	// goverter:map . Content | whatsAppSeriesContentIn
	// goverter:map . Refs
	// goverter:map FeedURL | seriesFeedURLIn
	WhatsAppBroadcastSeriesDefinition(source externalapi.WhatsAppBroadcastSeriesDefinitionInput) series.Definition
	// goverter:map . Channel | whatsAppSeriesCreateChannel
	WhatsAppBroadcastSeriesCreate(source *externalapi.CreateWhatsAppBroadcastSeriesInput) series.CreateInput
	// goverter:map Definition | whatsAppSeriesDefinitionPtr
	// goverter:map Revision | ifMatchRevisionPtr
	// goverter:context ifMatch
	WhatsAppBroadcastSeriesUpdate(source *externalapi.UpdateWhatsAppBroadcastSeriesInput, ifMatch string) (series.UpdateInput, error)
	// goverter:map . Content | telegramSeriesContentIn
	// goverter:map . Refs
	// goverter:map FeedURL | seriesFeedURLIn
	TelegramBroadcastSeriesDefinition(source externalapi.TelegramBroadcastSeriesDefinitionInput) series.Definition
	// goverter:map . Channel | telegramSeriesCreateChannel
	TelegramBroadcastSeriesCreate(source *externalapi.CreateTelegramBroadcastSeriesInput) series.CreateInput
	// goverter:map Definition | telegramSeriesDefinitionPtr
	// goverter:map Revision | ifMatchRevisionPtr
	// goverter:context ifMatch
	TelegramBroadcastSeriesUpdate(source *externalapi.UpdateTelegramBroadcastSeriesInput, ifMatch string) (series.UpdateInput, error)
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
	// goverter:ignore Search Sort Direction
	SegmentsListFilter(source externalapi.SegmentsListParams) segments.ListFilter
	// goverter:ignore Search
	TopicsListFilter(source externalapi.TopicsListParams) topics.ListFilter
	// goverter:map OccurredAfter | optTimestampIn
	// goverter:map OccurredBefore | optTimestampIn
	EventsLogFilter(source externalapi.EventsListParams) eventlogpage.LogFilter
	// goverter:map SegmentID | entityIDPtrIn
	// goverter:map . Filter
	// goverter:ignore Page
	ContactsListInput(source externalapi.ContactsListParams) segments.ContactsListInput
	// goverter:map Tag Tags | contactTagsIn
	// goverter:map CreatedAfter | optTimestampIn
	// goverter:map UpdatedAfter | optTimestampIn
	// goverter:ignore Search Countries Channel States LeftTopicIDs
	ContactsListFilter(source externalapi.ContactsListParams) contacts.Filter
	// goverter:map Kind Kinds | messageKindsIn
	// goverter:map DeliveryState DeliveryStates | messageDeliveryStatesIn
	// goverter:ignore Search Channels ContactID
	// goverter:map CreatedAfter | optTimestampIn
	// goverter:map CreatedBefore | optTimestampIn
	MessagesListFilter(source externalapi.MessagesListParams) outboundmessages.ListFilter
	// goverter:enum:transform value
	MessageKind(source externalapi.MessageKind) messagekind.Kind
	// goverter:enum:transform value
	MessageDeliveryState(source externalapi.MessageDeliveryState) outboundmessages.DeliveryState
	// An API token is no Member, so the Image names no uploader.
	// goverter:map Data File | fileIn
	// goverter:ignore MembershipID
	ImageUpload(source externalapi.ImagesCreateReq) imageupload.Input
	// goverter:enum:transform value
	AuditActionIn(source externalapi.AuditAction) auditaction.Action
	// The Audit log's filter: an absent bound is unbounded and an absent filter matches every entry.
	// goverter:map ActorKind | auditActorKindIn
	// goverter:map Action | auditActionIn
	// goverter:map From | optTimestampIn
	// goverter:map To | optTimestampIn
	AuditFilter(source externalapi.AuditEntriesListParams) events.AuditFilter
	// The page is the request's page and page size, which the handler sets.
	// goverter:ignore Page
	// goverter:map Outcome | webhookAttemptOutcomePtrIn
	WebhookAttemptsInput(source externalapi.WebhookAttemptsListParams) webhookendpoints.AttemptsInput
	// goverter:enum:transform value
	WebhookAttemptOutcomeIn(source externalapi.WebhookAttemptOutcome) webhookattemptoutcome.Outcome

	// The Contact a Data export names by its id.
	// goverter:map ContactID ID | entityKeyPtrIn
	// goverter:ignore Email
	ContactDataExport(source externalapi.ContactDataExportsCreateParams) dataexport.OpenInput
	// The Contact a Data export names by the email address it holds.
	// goverter:map Email | emailAddressPtrIn
	// goverter:ignore ID
	PrivacyDataExport(source *externalapi.PrivacyRequestInput) dataexport.OpenInput
	// goverter:map Variables | transactionalVariablesIn
	// goverter:map ReplyTo | optEmailPtrIn
	TransactionalRequest(source *externalapi.SendTransactionalEmailInput) outboundmessages.TransactionalRequest
	// goverter:map Revision | ifMatchRevision
	// goverter:context ifMatch
	// goverter:map Schedule | scheduleIn
	BroadcastSchedule(source *externalapi.ScheduleBroadcastInput, ifMatch string) (broadcasts.ScheduleInput, error)
	// goverter:map Revision | ifMatchRevision
	// goverter:context ifMatch
	BroadcastSetSegment(source *externalapi.SetBroadcastSegmentInput, ifMatch string) (broadcasts.SetSegmentInput, error)
	// goverter:ignore Search WithFailure
	EnrollmentsFilter(source externalapi.EnrollmentsListParams) automations.EnrollmentsFilter
	// goverter:ignore Event Search
	FiringsFilter(source externalapi.RuleFiringsListParams) rules.FiringsFilter
	// goverter:map ContactID ContactID | entityIDIn
	SkippedEntriesFilter(source externalapi.SkippedEntriesListParams) automations.SkippedEntriesFilter

	// goverter:map EventTypes | webhookEventTypesIn
	// goverter:ignore Authority Guard
	WebhookCreate(source *externalapi.CreateWebhookInput) webhookendpoints.CreateInput
	// The sample of a webhook test. The caller's authority over what it receives is the request's,
	// which the handler assigns.
	// goverter:map EventType | WebhookEventType
	// goverter:ignore Authority
	WebhookTest(source *externalapi.TestWebhookInput) webhookendpoints.TestSendInput
	// goverter:map Revision | ifMatchRevisionPtr
	// goverter:context ifMatch
	// goverter:map EventTypes | webhookEventTypesPatch
	// goverter:map ExcludedAPITokenIds ExcludedAPITokenIDs | entityIDsPatch
	// goverter:ignore Authority Guard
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
	// goverter:ignore Tags Origin CustomFieldEdits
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
	// goverter:ignore GuessedTimeZone GuessedLocale Claimed Traits ServerOnly LeavesOutBadPhone PhoneNotText userID
	ContactUpsert(source externalapi.UpsertContactInput) contacts.UpsertInput
	// An import row: the Contact it asserts, the Tags it adds and the email, SMS and Engagement
	// tracking consent it carries.
	// goverter:map . UpsertInput
	// goverter:map WhatsappConsent WhatsAppConsent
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
	// goverter:ignore Sample
	SegmentPreview(source *externalapi.PreviewSegmentInput) (segmentpreview.Input, error)

	TopicCreate(source *externalapi.CreateTopicInput) topics.CreateInput

	// goverter:map From | adSpendDayPtrIn
	// goverter:map To | adSpendDayPtrIn
	// goverter:ignore Search Origins
	AdSpendListFilter(source externalapi.AdSpendListParams) adspend.ListFilter
	// goverter:map AccountID | adPlatformIDIn
	// goverter:map CampaignID | adPlatformIDIn
	// goverter:map CampaignName | adCampaignNameIn
	// goverter:map Spend | adSpendAmountIn
	// goverter:map Impressions | adSpendCountIn
	// goverter:map Clicks | adSpendCountIn
	// goverter:map Day | adSpendDayIn
	AdSpendRow(source externalapi.AdSpendInput) adspend.Row
	AdSpendRows(source []externalapi.AdSpendInput) []adspend.Row
	// goverter:map Matcher | resultMatcherIn
	WorkspaceResultCreate(source *externalapi.CreateWorkspaceResultInput) (workspaceresults.CreateInput, error)
	// goverter:map Matcher | resultMatcherPatch
	// goverter:map Revision | ifMatchRevisionPtr
	// goverter:context ifMatch
	WorkspaceResultUpdate(source *externalapi.UpdateWorkspaceResultInput, ifMatch string) (workspaceresults.UpdateInput, error)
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
	SmsStepIn(source externalapi.SMSStepInput) automationstep.SMS
	// goverter:map Content | whatsAppStepContentIn
	WhatsAppStepIn(source externalapi.WhatsAppStepInput) automationstep.WhatsApp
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
	HttpStepIn(source externalapi.HTTPStepInput) automationstep.HTTP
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
	// goverter:map TopicID Topic
	// goverter:context ifMatch
	AutomationUpdate(source *externalapi.UpdateAutomationInput, ifMatch string) (automations.UpdateInput, error)

	// The call of an http Action: its URL, headers, body and signing secret.
	HttpActionCall(source externalapi.HTTPActionInput) httpspec.Call
	// goverter:map Condition | ruleConditionIn
	// goverter:map TriggerEvents | ruleTriggersIn
	RuleCreate(source *externalapi.CreateRuleInput) (rules.CreateInput, error)
	// goverter:map Condition | ruleConditionIn
	// goverter:map Revision | ifMatchRevisionPtr
	// goverter:context ifMatch
	// goverter:map TriggerEvents | ruleTriggersSetIn
	RuleUpdate(source *externalapi.UpdateRuleInput, ifMatch string) (rules.UpdateInput, error)

	ApiTokenCreate(source *externalapi.CreateAPITokenInput) apitokens.Input
	// The page of the People list is the request's page and page size, which the handler sets.
	// goverter:ignore Page Search
	OrganizationPeopleList(source externalapi.OrganizationPeopleListParams) organizationpeople.ListInput
	// What an Organization token invites, and a Role change it makes (ADR 0412); the path names the
	// Workspace and the Membership.
	OrganizationInvitations(source *externalapi.CreateOrganizationInvitationsInput) invitations.OrganizationInviteInput
	// goverter:ignore WorkspaceID MembershipID
	OrganizationRoleChange(source *externalapi.UpdateOrganizationMembershipInput) teammembers.OrganizationRoleChangeInput
	// goverter:enum:transform value
	InvitedRole(source externalapi.OrganizationGrantedRole) memberrole.Invited
	// goverter:enum:transform value
	ChangedRole(source externalapi.OrganizationGrantedRole) memberrole.Role
	// A Workspace an Organization token creates (ADR 0412); who made the token is its credential's.
	// goverter:ignore MadeByID
	// goverter:map OwnerEmail | optEmailPtrIn
	// goverter:map APIToken | optAPITokenIn
	OrganizationWorkspaceCreate(source *externalapi.CreateOrganizationWorkspaceInput) organizationprovisioning.Input
	// Its rename, on the Revision of the request's If-Match; the path names the Workspace.
	// goverter:ignore WorkspaceID
	// goverter:map Revision | ifMatchRevisionPtr
	// goverter:context ifMatch
	OrganizationWorkspaceRename(source *externalapi.UpdateOrganizationWorkspaceInput, ifMatch string) (workspaceview.RenameOfOrganizationInput, error)

	// Backfill is the batch's flag, not an Event's: it is passed along and holds for each Event.
	// goverter:context backfill
	// goverter:map SubjectID | nilTextIn
	// goverter:map Properties | eventPropertiesIn
	// goverter:map Backfill | backfillIn
	// The door is the external API's, nil (eventrecording.Door).
	// goverter:ignore Door
	Event(source externalapi.EventInput, backfill bool) (eventrecording.Input, error)
	// goverter:context backfill
	Events(source []externalapi.EventInput, backfill bool) ([]eventrecording.Input, error)

	// Enums: goverter checks each member, matched by value (tools/goverter); a member with no
	// counterpart is mapped with enum:map.
	// goverter:enum:transform value
	AnalyticsInterval(source externalapi.AnalyticsInterval) reportday.Interval
	// The period of a report is its two dates, each of them optional (ADR 0370).
	// goverter:map . Period | analyticsPeriodIn
	// goverter:map Interval | analyticsIntervalIn
	AnalyticsResultsInput(source externalapi.AnalyticsOverviewGetParams) analyticsreport.ResultsInput
	// The report's period and the version whose Splits it reads, the live one when the request names none.
	// goverter:map . Period | automationReportPeriodIn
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

	// Only the store import can attest to an existing subscription.
	// goverter:ignore kind
	ConfirmationEvidence(source externalapi.CreateConfirmationInput) confirmations.Evidence
	// The consent a customer collected, with its evidence: a Confirmation's body.
	// goverter:map . Evidence
	Confirmation(source *externalapi.CreateConfirmationInput) confirmations.ConfirmInput
	// The evidence of consent a batch item carries, with when it was given.
	// goverter:ignore kind
	ConsentEvidence(source externalapi.ImportedConsentEvidence) confirmations.Evidence
	// An Engagement tracking observation: the provenance is the surface's, imported on /api, which
	// the handler assigns, and so is the state, a grant or a refusal by the operation.
	// goverter:ignore Provenance
	// goverter:ignore State
	// Captured is what a mailed link says, never an observation of the server's.
	// goverter:ignore Captured
	EngagementTracking(source *externalapi.RecordEngagementTrackingInput) engagementtracking.RecordInput
	// goverter:enum:transform value
	EngagementTrackingChannel(source externalapi.EngagementTrackingChannel) channels.Channel
	// goverter:enum:transform value
	EngagementTrackingState(source externalapi.EngagementTrackingState) trackingconsent.State
	// The Engagement tracking consent a batch item carries.
	// goverter:map Whatsapp WhatsApp
	ContactEngagementTracking(source externalapi.ContactEngagementTrackingInput) engagementtracking.ContactObservations
	EngagementTrackingObservation(source externalapi.EngagementTrackingObservationInput) engagementtracking.Observation
	// Where an email Broadcast's Test send goes. OnlyTo is the handler's to set (ADR 0132).
	// goverter:ignore OnlyTo
	EmailTestAddress(source *externalapi.TestSendEmailBroadcastInput) outboundmessages.EmailTestAddress
	// A WhatsApp message's content: a template and a Liquid expression for each value it takes.
	WhatsAppContent(source externalapi.WhatsAppContent) outboundmessages.WhatsAppContent
	WhatsAppVariable(source externalapi.WhatsAppVariable) outboundmessages.WhatsAppVariable
	WhatsAppHeaderMedia(source externalapi.WhatsAppHeaderMedia) outboundmessages.WhatsAppMedia
	// goverter:enum:transform value
	WhatsAppMediaKind(source externalapi.WhatsAppMediaKind) messaging.WhatsAppMediaKind
	// The Test send of a WhatsApp message. The Integration is the path's and EmailOnly the handler's
	// to set (ADR 0132).
	// goverter:ignore IntegrationID
	// goverter:ignore EmailOnly
	SendWhatsAppTest(source *externalapi.TestSendWhatsAppInput) outboundmessages.SendWhatsAppTestInput
	// Where an SMS Broadcast's Test send goes. EmailOnly is the handler's to set (ADR 0132).
	// goverter:ignore EmailOnly
	SMSTestAddress(source *externalapi.TestSendSMSBroadcastInput) outboundmessages.SMSTestAddress
}

// consentIn is the email, SMS or WhatsApp consent a batch item carries, nil when it carries none.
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
	return requiredSendingSourceIn(c, v)
}

// requiredSendingSourceIn is the Sending source a request must name: its kind and, for an
// Automation or a Topic, its id; a kind and an id that do not go together are refused.
func requiredSendingSourceIn(c Inputs, v externalapi.SendingSourceInput) (sendingsource.Source, error) {
	return validation.SendingSourceOf(c.SendingSourceKindIn(v.Kind), entityIDPtrIn(v.AutomationID), entityIDPtrIn(v.TopicID))
}

// sendingSourceOrNoneIn is requiredSendingSourceIn for a write whose module refuses the zero Source,
// naming the field or the Step: a refused source is that one, which names none.
func sendingSourceOrNoneIn(c Inputs, v externalapi.SendingSourceInput) sendingsource.Source {
	source, err := requiredSendingSourceIn(c, v)
	if err != nil {
		return sendingsource.Source{}
	}
	return source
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
	revision, err := response.RevisionOf(ifMatch)
	if err != nil {
		return nil, err
	}
	return &revision, nil
}

// ifMatchRevision is ifMatchRevisionPtr for an operation whose input holds the Revision by value.
//
// goverter:context ifMatch
func ifMatchRevision(ifMatch string) (int64, error) { return response.RevisionOf(ifMatch) }

// optAPITokenIn is the API token a new Workspace is asked for, nil for none.
func optAPITokenIn(c Inputs, o externalapi.OptCreateAPITokenInput) *apitokens.Input {
	v, ok := o.Get()
	if !ok {
		return nil
	}
	return new(c.ApiTokenCreate(&v))
}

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
func nilContactNamePatch(o externalapi.OptNilContactName) patch.Field[string] {
	return convert.StringPatch(o)
}
func nilContactCityPatch(o externalapi.OptNilContactCity) patch.Field[string] {
	return convert.StringPatch(o)
}
func nilImageURLPatch(o externalapi.OptNilImageURL) patch.Field[string] {
	return convert.StringPatch(o)
}
func nilDatePatch(o externalapi.OptNilDate) patch.Field[time.Time]        { return convert.Patch(o) }
func nilEntityIDPatch(o externalapi.OptNilEntityID) patch.Field[int64]    { return convert.KeyPatch(o) }
func entityIDPatch(o externalapi.OptEntityID) patch.Field[int64]          { return convert.KeyPatch(o) }
func boolPatch(o externalapi.OptBool) patch.Field[bool]                   { return convert.Patch(o) }
func maxPerSecondPatch(o externalapi.OptNilMaxPerSecond) patch.Field[int] { return convert.IntPatch(o) }
func maxPerDayPatch(o externalapi.OptNilMaxPerDay) patch.Field[int]       { return convert.IntPatch(o) }
func stringIn(o externalapi.OptString) string                             { return o.Or("") }

func emailIn(o externalapi.OptEmailAddress) string               { return string(o.Or("")) }
func signingSecretIn(o externalapi.OptSigningSecret) string      { return string(o.Or("")) }
func stringPtrIn(o externalapi.OptString) *string                { return o.Ptr() }
func adSpendDayPtrIn(o externalapi.OptDate) *time.Time           { return o.Ptr() }
func adPlatformIDIn(o externalapi.OptNilAdPlatformID) string     { return string(o.Or("")) }
func adCampaignNameIn(o externalapi.OptNilAdCampaignName) string { return string(o.Or("")) }
func adSpendCountIn(o externalapi.OptNilAdSpendCount) *int64     { return (*int64)(o.Ptr()) }

// adSpendDayIn is a calendar day, midnight UTC of it as it was decoded.
func adSpendDayIn(t time.Time) time.Time { return t }

// adSpendAmountIn is an amount as it was written: the module reads it in its currency.
func adSpendAmountIn(a externalapi.MoneyAmount) json.Number { return json.Number(a) }

func entityKeyPtrIn(id externalapi.EntityID) *int64 {
	key := convert.Key(id)
	return &key
}
func emailAddressPtrIn(e externalapi.EmailAddress) *string {
	address := string(e)
	return &address
}

// entityIDsPatch is a list of ids an update may send: an absent one keeps, an empty one clears.
func entityIDsPatch(ids []externalapi.EntityID) patch.Field[[]int64] {
	return convert.ListPatch(convert.Keys(ids))
}

func entityIDPtrIn(o externalapi.OptEntityID) *int64              { return convert.KeyPtr[externalapi.EntityID](o) }
func nilStringPtrIn(o externalapi.OptNilString) *string           { return o.Ptr() }
func optEmailPtrIn(o externalapi.OptEmailAddress) *string         { return (*string)(o.Ptr()) }
func nilEmailPtrIn(o externalapi.OptNilEmailAddress) *string      { return (*string)(o.Ptr()) }
func nilTimeZonePtrIn(o externalapi.OptNilTimeZoneName) *string   { return (*string)(o.Ptr()) }
func nilCountryPtrIn(o externalapi.OptNilCountryCode) *string     { return (*string)(o.Ptr()) }
func nilLocalePtrIn(o externalapi.OptNilLocaleTag) *string        { return (*string)(o.Ptr()) }
func nilImageURLPtrIn(o externalapi.OptNilImageURL) *string       { return (*string)(o.Ptr()) }
func nilContactNamePtrIn(o externalapi.OptNilContactName) *string { return (*string)(o.Ptr()) }
func nilContactCityPtrIn(o externalapi.OptNilContactCity) *string { return (*string)(o.Ptr()) }
func nilTextIn(o externalapi.OptNilString) string                 { return o.Or("") }
func nilClientEventIDIn(o externalapi.OptNilClientEventID) string { return string(o.Or("")) }
func nilDatePtrIn(o externalapi.OptNilDate) *time.Time            { return o.Ptr() }
func nilEntityIDPtrIn(o externalapi.OptNilEntityID) *int64 {
	return convert.KeyPtr[externalapi.EntityID](o)
}

// enrollmentProgressStateIn is the progress state the Enrollment list is narrowed to: empty for every one.
func enrollmentProgressStateIn(c Inputs, o externalapi.OptEnrollmentProgressState) runstate.ProgressState {
	return convert.Via(o, c.EnrollmentProgressState)
}

func boolIn(o externalapi.OptBool) bool          { return o.Or(false) }
func boolPtrIn(o externalapi.OptBool) *bool      { return o.Ptr() }
func int32ToInt(v int32) int                     { return int(v) }
func entityIDIn(o externalapi.OptEntityID) int64 { return convert.OptKey[externalapi.EntityID](o) }

// fileIn is the uploaded file, read as it arrives.
func fileIn(r io.Reader) io.Reader { return r }

// contactTagsIn is the one Tag a list of Contacts is narrowed to, as the filter takes several.
func contactTagsIn(o externalapi.OptString) []string {
	name, ok := o.Get()
	if !ok {
		return nil
	}
	return []string{name}
}

// messageKindsIn is the kinds a list of messages is narrowed to: none keeps every one.
func messageKindsIn(c Inputs, o externalapi.OptMessageKind) []messagekind.Kind {
	return convert.Via(o, func(kind externalapi.MessageKind) []messagekind.Kind {
		return []messagekind.Kind{c.MessageKind(kind)}
	})
}

// messageDeliveryStatesIn is the delivery states a list of messages is narrowed to: none keeps every
// one.
func messageDeliveryStatesIn(c Inputs, o externalapi.OptMessageDeliveryState) []outboundmessages.DeliveryState {
	return convert.Via(o, func(state externalapi.MessageDeliveryState) []outboundmessages.DeliveryState {
		return []outboundmessages.DeliveryState{c.MessageDeliveryState(state)}
	})
}

// timeIn is a required time as the module takes it.
func timeIn(v externalapi.Timestamp) time.Time { return time.Time(v) }

// plannedStartIn is the start a review is asked about, nil when `at` is absent.
func plannedStartIn(at externalapi.OptTimestamp) broadcasts.Schedule {
	if v, ok := at.Get(); ok {
		return broadcasts.Moment{At: time.Time(v)}
	}
	return nil
}

// optTimestampIn is a moment a query may leave out: the zero time, which is unbounded, when absent.
func optTimestampIn(o externalapi.OptTimestamp) time.Time {
	return time.Time(o.Or(externalapi.Timestamp{}))
}

func auditActorKindIn(o externalapi.OptAuditActorKind) string { return string(o.Or("")) }

func auditActionIn(c Inputs, o externalapi.OptAuditAction) auditaction.Action {
	if !o.Set {
		return ""
	}
	return c.AuditActionIn(o.Value)
}

// transactionalVariablesIn is the per-call variables of a Transactional send, as the module decodes them.
func transactionalVariablesIn(o externalapi.OptJSONObject) map[string]json.RawMessage {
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
	return new(lo.Map(list, func(b externalapi.TelegramButtonInput, _ int) telegram.Button { return c.TelegramButton(b) }))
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
func stepIDIn(o externalapi.OptStepID) automationstep.ID {
	return automationstep.ID(o.Or(externalapi.StepID{}))
}

// stepsIn maps a path's Steps onto the module's, each by automationStepIn, and arm reads the union
// of the path the Steps are on as the root's.
func stepsIn[T any](c Inputs, in []T, arm func(T) externalapi.AutomationStepInputSum) ([]automationstep.Step, error) {
	return lo.MapErr(in, func(s T, _ int) (automationstep.Step, error) {
		sum := arm(s)
		return automationStepIn(c, &sum)
	})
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
	case externalapi.SMSStepInputAutomationStepInputSum:
		return automationstep.Step{ID: stepIDIn(s.SMSStepInput.ID), Payload: c.SmsStepIn(s.SMSStepInput)}, nil
	case externalapi.WhatsAppStepInputAutomationStepInputSum:
		return automationstep.Step{ID: stepIDIn(s.WhatsAppStepInput.ID), Payload: c.WhatsAppStepIn(s.WhatsAppStepInput)}, nil
	case externalapi.WaitStepInputAutomationStepInputSum:
		return automationstep.Step{ID: stepIDIn(s.WaitStepInput.ID), Payload: c.WaitStepIn(s.WaitStepInput)}, nil
	case externalapi.WaitUntilStepInputAutomationStepInputSum:
		w, err := c.WaitUntilStepIn(s.WaitUntilStepInput)
		return automationstep.Step{ID: stepIDIn(s.WaitUntilStepInput.ID), Payload: w}, err
	case externalapi.ApplyTagStepInputAutomationStepInputSum:
		return automationstep.Step{ID: stepIDIn(s.ApplyTagStepInput.ID), Payload: c.ApplyTagStepIn(s.ApplyTagStepInput)}, nil
	case externalapi.RemoveTagStepInputAutomationStepInputSum:
		return automationstep.Step{ID: stepIDIn(s.RemoveTagStepInput.ID), Payload: c.RemoveTagStepIn(s.RemoveTagStepInput)}, nil
	case externalapi.HTTPStepInputAutomationStepInputSum:
		return automationstep.Step{ID: stepIDIn(s.HTTPStepInput.ID), Payload: c.HttpStepIn(s.HTTPStepInput)}, nil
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
	b.Unknown, err = automationPathPtrIn(c, in.Unknown)
	if err != nil {
		return automationstep.Step{}, err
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
	w.Unknown, err = automationPathPtrIn(c, in.Unknown)
	if err != nil {
		return automationstep.Step{}, err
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
		return ruleaction.Action{Type: ruleaction.Enroll, AutomationID: convert.Key(a.EnrollActionInput.AutomationID)}
	case externalapi.HTTPActionInputRuleActionInputSum:
		h := a.HTTPActionInput
		return ruleaction.Action{Type: ruleaction.HTTP, ID: stringIn(h.ID), Call: c.HttpActionCall(h)}
	case externalapi.NotifyActionInputRuleActionInputSum:
		n := a.NotifyActionInput
		return ruleaction.Action{Type: ruleaction.Notify, MembershipIDs: convert.Keys(n.MembershipIds), Text: n.Text}
	case externalapi.SetFieldActionInputRuleActionInputSum:
		f := a.SetFieldActionInput
		return ruleaction.Action{Type: ruleaction.SetField, Field: f.Field, Value: setFieldValueIn(f.Value)}
	case externalapi.RecordOptOutActionInputRuleActionInputSum:
		o := a.RecordOptOutActionInput
		return ruleaction.Action{Type: ruleaction.RecordOptOut, Channel: c.ChannelStateChannelIn(o.Channel), SendingSource: sendingSourceOrNoneIn(c, o.SendingSource)}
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

// resultMatcherIn is the matcher a write of the Results list gives.
func resultMatcherIn(in externalapi.ResultMatcherInput) (eventmatcher.Matcher, error) {
	return eventMatcherIn(&in.Selection, in.Filter)
}

// resultMatcherPatch is the matcher an update of a Result writes: omitted keeps the stored one.
func resultMatcherPatch(o externalapi.OptResultMatcherInput) (patch.Field[eventmatcher.Matcher], error) {
	in, ok := o.Get()
	if !ok {
		return patch.Keep[eventmatcher.Matcher](), nil
	}
	m, err := resultMatcherIn(in)
	return patch.Set(m), err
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
func eventPropertiesIn(o externalapi.OptNilJSONObject) map[string]any {
	return convert.NumberMap(o.Or(nil))
}

// whatsAppStepContentIn is a WhatsApp step's content, nil while the request names none.
func whatsAppStepContentIn(c Inputs, o externalapi.OptNilWhatsAppContent) *whatsappmessage.Content {
	in, ok := o.Get()
	if !ok {
		return nil
	}
	return new(whatsappmessage.Content(c.WhatsAppContent(in)))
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
func nilObjectIn(o externalapi.OptNilJSONObject) map[string]any { return convert.NumberMap(o.Or(nil)) }

// nilObjectPatch is an opaque object of an update: an absent key keeps, an
// explicit null clears.
func nilObjectPatch(o externalapi.OptNilJSONObject) patch.Field[map[string]any] {
	return convert.MapPatch(o)
}

// emailCreateContent is the content of a new email Broadcast (ADR 0210): its one Variant, an
// omitted one taking email's defaults, with the From address.
func emailCreateContent(c Inputs, in externalapi.CreateEmailBroadcastInput) broadcasts.ContentInput {
	var variant externalapi.EmailBroadcastVariantInput
	if len(in.Variants) > 0 {
		variant = in.Variants[0]
	}
	content := c.EmailBroadcastVariantIn(variant)
	content.FromEmail = nilEmailPtrIn(in.FromEmail)
	return content
}

// smsCreateContent is the content of a new SMS Broadcast (ADR 0210): its one Variant, an omitted
// one taking SMS's defaults.
func smsCreateContent(c Inputs, in externalapi.CreateSMSBroadcastInput) broadcasts.ContentInput {
	var variant externalapi.SMSBroadcastVariantInput
	if len(in.Variants) > 0 {
		variant = in.Variants[0]
	}
	return c.SmsBroadcastVariantIn(variant)
}

// whatsAppCreateContent is the content of a new WhatsApp Broadcast: its one Variant, an omitted one
// with no template chosen.
func whatsAppCreateContent(c Inputs, in externalapi.CreateWhatsAppBroadcastInput) broadcasts.ContentInput {
	var content externalapi.OptWhatsAppContent
	if len(in.Variants) > 0 {
		content = in.Variants[0].Content
	}
	return broadcasts.WhatsAppContentInput{Content: convert.PtrVia(content, c.WhatsAppContent)}
}

// telegramCreateContent is the content of a new Telegram Broadcast (ADR 0210): its one Variant, an omitted
// one taking Telegram's defaults.
func telegramCreateContent(c Inputs, in externalapi.CreateTelegramBroadcastInput) broadcasts.ContentInput {
	var variant externalapi.TelegramBroadcastVariantInput
	if len(in.Variants) > 0 {
		variant = in.Variants[0]
	}
	return c.TelegramBroadcastVariantIn(variant)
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
	if in.OneOf.Type == externalapi.GenericConfigInputIntegrationConfigInputSum {
		return genericConfigIn(c, in.OneOf.GenericConfigInput), nil
	}
	return integrations.ConfigInput{}, errUnknownProvider
}

// firstSenderConfigIn maps the settings of an account's first sender, supplied before its Connection exists.
func firstSenderConfigIn(c Inputs, in externalapi.FirstSenderConfigInput) (integrations.ConfigInput, error) {
	if in.OneOf.Type == externalapi.FirstSenderGenericConfigFirstSenderConfigInputSum {
		cfg := in.OneOf.FirstSenderGenericConfig
		return integrations.ConfigInput{Generic: &integrations.GenericConfig{
			ProviderID: providers.ID(cfg.ProviderID), Channel: c.IntegrationChannelIn(cfg.Channel), Values: cfg.Values, Secrets: providerSecrets(cfg.Secrets),
		}}, nil
	}
	return integrations.ConfigInput{}, errUnknownProvider
}

// integrationCreateConfigIn is integrationConfigIn for a create, whose union is a type of its own.
func integrationCreateConfigIn(c Inputs, in externalapi.CreateIntegrationConfigInput) (integrations.ConfigInput, error) {
	if in.OneOf.Type == externalapi.GenericConfigInputCreateIntegrationConfigInputSum {
		return genericConfigIn(c, in.OneOf.GenericConfigInput), nil
	}
	return integrations.ConfigInput{}, errUnknownProvider
}

// genericConfigIn maps a sender of any Provider: its Channel, its Connection if it has one and the
// values the Provider's use schema checks.
func genericConfigIn(c Inputs, cfg externalapi.GenericConfigInput) integrations.ConfigInput {
	var connection *int64
	if id, ok := cfg.ConnectionID.Get(); ok {
		connection = new(convert.Key(id))
	}
	return integrations.ConfigInput{Generic: &integrations.GenericConfig{
		ProviderID: providers.ID(cfg.ProviderID), ConnectionID: connection,
		Channel: c.IntegrationChannelIn(cfg.Channel), Values: cfg.Values, Secrets: providerSecrets(cfg.Secrets),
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

// serverVerifiedIn is what the customer's server says of a Contact's email address (ADR 0428): true
// verifies it, false takes that back and an absent one says nothing.
func serverVerifiedIn(o externalapi.OptBool) contacts.EmailVerified {
	verified, said := o.Get()
	return patch.Of(emailverifiedvia.Server, said, !verified)
}

// theAPIVouches is true: goverter has no constant for a field, and a write through the API is the
// customer's server asserting the keys (ADR 0265).
func theAPIVouches(externalapi.UpsertContactInput) bool { return true }

func analyticsPeriodIn(source externalapi.AnalyticsOverviewGetParams) reportday.Period {
	return ReportPeriodIn(source.From, source.To)
}

func automationReportPeriodIn(source externalapi.AutomationsReportParams) reportday.Period {
	return ReportPeriodIn(source.From, source.To)
}

// ReportPeriodIn is the period between two dates a request may name.
func ReportPeriodIn(from, to externalapi.OptDate) reportday.Period {
	date := func(d time.Time) time.Time { return d }
	return reportday.Between(convert.PtrVia(from, date), convert.PtrVia(to, date))
}

// analyticsIntervalIn is the interval of the series a request asks for, nil when it asks for none.
func analyticsIntervalIn(c Inputs, source externalapi.OptAnalyticsInterval) *reportday.Interval {
	return convert.PtrVia(source, c.AnalyticsInterval)
}

// PreviewAutomation translates the scoped Contact and the author's sample data.
func PreviewAutomation(c Inputs, req *externalapi.PathPreviewInput) automations.PathPreviewInput {
	return automations.PathPreviewInput{
		ContactID: EntityKey(req.ContactID),
		Draft:     req.Version == externalapi.PathPreviewVersionDraft,
		WaitOutcomes: lo.MapValues(req.WaitOutcomes.Or(nil), func(v externalapi.PreviewWaitOutcome, _ string) automations.WaitOutcome {
			return c.PreviewWaitOutcome(v)
		}),
		HTTPSamples:     lo.MapValues(req.HTTPSamples.Or(nil), func(v externalapi.JSONObject, _ string) map[string]any { return convert.NumberMap(v) }),
		AwaitedSamples:  lo.MapValues(req.AwaitedSamples.Or(nil), func(v externalapi.JSONObject, _ string) map[string]any { return convert.NumberMap(v) }),
		EventProperties: convert.NumberMap(req.EventProperties.Or(nil)),
	}
}

// providerIDIn is the adapter id a contract's plain string names (the catalog's set is open, so the
// contract carries no enum).
func providerIDIn(v string) providers.ID { return providers.ID(v) }

// webhookAttemptOutcomePtrIn is the outcome a list of attempts is narrowed to: nil for every attempt.
func webhookAttemptOutcomePtrIn(c Inputs, o externalapi.OptWebhookAttemptOutcome) *webhookattemptoutcome.Outcome {
	return convert.PtrVia(o, c.WebhookAttemptOutcomeIn)
}

// whatsAppVariablePtrIn is the text header's variable, nil when the request names none.
func whatsAppVariablePtrIn(c Inputs, o externalapi.OptWhatsAppVariable) *outboundmessages.WhatsAppVariable {
	return convert.PtrVia(o, c.WhatsAppVariable)
}

// whatsAppMediaPtrIn is the media header's file, nil when the request names none.
func whatsAppMediaPtrIn(c Inputs, o externalapi.OptWhatsAppHeaderMedia) *outboundmessages.WhatsAppMedia {
	return convert.PtrVia(o, c.WhatsAppHeaderMedia)
}

// emailMoreContent is the content of the Variants of a new Email Broadcast after its first.
func emailMoreContent(c Inputs, in externalapi.CreateEmailBroadcastInput) []broadcasts.ContentInput {
	return lo.Map(lo.Drop(in.Variants, 1), func(v externalapi.EmailBroadcastVariantInput, _ int) broadcasts.ContentInput {
		return c.EmailBroadcastVariantIn(v)
	})
}

// emailVariants is the list of Variants an update writes, nil when it keeps them.
func emailVariants(c Inputs, variants []externalapi.UpdateEmailBroadcastVariantInput) []broadcasts.VariantEdit {
	if variants == nil {
		return nil
	}
	return lo.Map(variants, func(v externalapi.UpdateEmailBroadcastVariantInput, _ int) broadcasts.VariantEdit {
		return broadcasts.VariantEdit{ID: entityIDPtrIn(v.ID), Content: c.EmailBroadcastVariantPatch(v)}
	})
}

// emailContentPatch is the part of an email Broadcast's update that is the Broadcast's own, its From
// address; an update that names none keeps it.
func emailContentPatch(from externalapi.OptNilEmailAddress) broadcasts.ContentPatch {
	if !from.Set {
		return nil
	}
	return broadcasts.EmailContentPatch{FromEmail: nilEmailPatch(from)}
}

// smsMoreContent is the content of the Variants of a new SMS Broadcast after its first.
func smsMoreContent(c Inputs, in externalapi.CreateSMSBroadcastInput) []broadcasts.ContentInput {
	return lo.Map(lo.Drop(in.Variants, 1), func(v externalapi.SMSBroadcastVariantInput, _ int) broadcasts.ContentInput {
		return c.SmsBroadcastVariantIn(v)
	})
}

// smsVariants is the list of Variants an update writes, nil when it keeps them.
func smsVariants(c Inputs, variants []externalapi.UpdateSMSBroadcastVariantInput) []broadcasts.VariantEdit {
	if variants == nil {
		return nil
	}
	return lo.Map(variants, func(v externalapi.UpdateSMSBroadcastVariantInput, _ int) broadcasts.VariantEdit {
		return broadcasts.VariantEdit{ID: entityIDPtrIn(v.ID), Content: c.SmsBroadcastVariantPatch(v)}
	})
}

// whatsAppMoreContent is the content of the Variants of a new WhatsApp Broadcast after its first.
func whatsAppMoreContent(c Inputs, in externalapi.CreateWhatsAppBroadcastInput) []broadcasts.ContentInput {
	return lo.Map(lo.Drop(in.Variants, 1), func(v externalapi.WhatsAppBroadcastVariantInput, _ int) broadcasts.ContentInput {
		return broadcasts.WhatsAppContentInput{Content: convert.PtrVia(v.Content, c.WhatsAppContent)}
	})
}

// whatsAppVariants is the list of Variants an update writes, nil when it keeps them.
func whatsAppVariants(c Inputs, variants []externalapi.UpdateWhatsAppBroadcastVariantInput) []broadcasts.VariantEdit {
	if variants == nil {
		return nil
	}
	return lo.Map(variants, func(v externalapi.UpdateWhatsAppBroadcastVariantInput, _ int) broadcasts.VariantEdit {
		return broadcasts.VariantEdit{ID: entityIDPtrIn(v.ID), Content: broadcasts.WhatsAppContentPatch{Content: convert.PtrVia(v.Content, c.WhatsAppContent)}}
	})
}

// telegramMoreContent is the content of the Variants of a new Telegram Broadcast after its first.
func telegramMoreContent(c Inputs, in externalapi.CreateTelegramBroadcastInput) []broadcasts.ContentInput {
	return lo.Map(lo.Drop(in.Variants, 1), func(v externalapi.TelegramBroadcastVariantInput, _ int) broadcasts.ContentInput {
		return c.TelegramBroadcastVariantIn(v)
	})
}

// telegramVariants is the list of Variants an update writes, nil when it keeps them.
func telegramVariants(c Inputs, variants []externalapi.UpdateTelegramBroadcastVariantInput) []broadcasts.VariantEdit {
	if variants == nil {
		return nil
	}
	return lo.Map(variants, func(v externalapi.UpdateTelegramBroadcastVariantInput, _ int) broadcasts.VariantEdit {
		return broadcasts.VariantEdit{ID: entityIDPtrIn(v.ID), Content: c.TelegramBroadcastVariantPatch(v)}
	})
}

// splitShareIn, splitMetricIn and splitHoursIn are the settings of a Split test a request names
// (ADR 0152): omitted keeps, null takes the default.
func splitShareIn(o externalapi.OptNilSplitTestShare) patch.Field[int] {
	return patch.Of(int(o.Value), o.Set, o.Null)
}

func splitMetricIn(o externalapi.OptNilWinnerMetric) patch.Field[winnermetric.Metric] {
	return patch.Of(winnermetric.Metric(o.Value), o.Set, o.Null)
}

func splitHoursIn(o externalapi.OptNilSplitTestHours) patch.Field[int] {
	return patch.Of(int(o.Value), o.Set, o.Null)
}

// providerSecrets are the secrets of a Provider's fields as a write gives them, nil for none.
func providerSecrets(in externalapi.OptProviderSecrets) map[string]string {
	return convert.Via(in, func(secrets externalapi.ProviderSecrets) map[string]string {
		return lo.MapValues(secrets, func(secret externalapi.ProviderSecret, _ string) string { return string(secret) })
	})
}
