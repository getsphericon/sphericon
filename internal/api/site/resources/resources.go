// Package resources holds goverter-generated mappers from ent entities to site
// API resources (the ogen *Resource DTOs), plus the custom conversions goverter
// cannot infer on its own. The generated implementation (ConverterImpl) lives in
// converter_gen.go; consumers instantiate it (see internal/api/site).
package resources

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"time"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/go-faster/jx"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/site/siteerror"
	"github.com/getsphericon/sphericon/internal/domain/contacts/bulkerasure"
	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/domain/contacts/confirmations"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactconsent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactimports"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactsexport"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactsources"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/domain/contacts/engagementtracking"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventsources"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/domain/contacts/segments"
	"github.com/getsphericon/sphericon/internal/domain/contacts/stateless/adlinks"
	"github.com/getsphericon/sphericon/internal/domain/contacts/stateless/emailverification"
	"github.com/getsphericon/sphericon/internal/domain/content/brandkits"
	"github.com/getsphericon/sphericon/internal/domain/content/emailtemplates"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/identity/invitations"
	"github.com/getsphericon/sphericon/internal/domain/identity/joindomains"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/domain/identity/oauthclients"
	"github.com/getsphericon/sphericon/internal/domain/identity/organizationpeople"
	"github.com/getsphericon/sphericon/internal/domain/identity/organizations"
	"github.com/getsphericon/sphericon/internal/domain/identity/organizationtokens"
	"github.com/getsphericon/sphericon/internal/domain/identity/secondfactors"
	"github.com/getsphericon/sphericon/internal/domain/identity/signinprovider"
	"github.com/getsphericon/sphericon/internal/domain/identity/signup"
	"github.com/getsphericon/sphericon/internal/domain/identity/stateless/consentanswers"
	"github.com/getsphericon/sphericon/internal/domain/identity/stateless/optionalconsents"
	"github.com/getsphericon/sphericon/internal/domain/identity/suspension"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/insights/auditlog"
	"github.com/getsphericon/sphericon/internal/domain/insights/setupchecklist"
	"github.com/getsphericon/sphericon/internal/domain/insights/warehousefeeds"
	"github.com/getsphericon/sphericon/internal/domain/instance/instancestates"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations/enrollmenttarget"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/onsiteforms"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/series"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/stateless/splitsettings"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/versioneddefinition"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/webhookendpoints"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/workspaceresults"
	"github.com/getsphericon/sphericon/internal/domain/sending/adaudiences"
	"github.com/getsphericon/sphericon/internal/domain/sending/adspend"
	"github.com/getsphericon/sphericon/internal/domain/sending/adspendreadings"
	"github.com/getsphericon/sphericon/internal/domain/sending/businesseventdeliveries"
	"github.com/getsphericon/sphericon/internal/domain/sending/confirmationrequests"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/connectionsubscribers"
	"github.com/getsphericon/sphericon/internal/domain/sending/frequencycap"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/knownhosts"
	"github.com/getsphericon/sphericon/internal/domain/sending/linkclick"
	"github.com/getsphericon/sphericon/internal/domain/sending/mailboxproviders"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/domain/sending/providerfeatures"
	"github.com/getsphericon/sphericon/internal/domain/sending/providerlimit"
	"github.com/getsphericon/sphericon/internal/domain/sending/reputation"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingdomains"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingrules"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingwindow"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/connectionstatus"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/hookownership"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/newsender"
	"github.com/getsphericon/sphericon/internal/domain/sending/syncedrecords"
	"github.com/getsphericon/sphericon/internal/domain/sending/trackingdomains"
	"github.com/getsphericon/sphericon/internal/infra/httpcall"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/contenthosts"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
	"github.com/getsphericon/sphericon/internal/kernel/emailrender"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/messagefailure"
	"github.com/getsphericon/sphericon/internal/kernel/money"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/kernel/postaladdress"
	"github.com/getsphericon/sphericon/internal/kernel/ratio"
	"github.com/getsphericon/sphericon/internal/kernel/rulewords"
	"github.com/getsphericon/sphericon/internal/kernel/sitelinks"
	"github.com/getsphericon/sphericon/internal/kernel/statistics"
	"github.com/getsphericon/sphericon/internal/kernel/tokenscope"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/usecase/analyticsreport"
	"github.com/getsphericon/sphericon/internal/usecase/consentview"
	"github.com/getsphericon/sphericon/internal/usecase/contacterasure"
	"github.com/getsphericon/sphericon/internal/usecase/contactmerge"
	"github.com/getsphericon/sphericon/internal/usecase/datasources"
	"github.com/getsphericon/sphericon/internal/usecase/eventlog"
	"github.com/getsphericon/sphericon/internal/usecase/needsattentionreport"
	"github.com/getsphericon/sphericon/internal/usecase/organizationdeletion"
	"github.com/getsphericon/sphericon/internal/usecase/segmentuses"
	"github.com/getsphericon/sphericon/internal/usecase/teammembers"
	"github.com/getsphericon/sphericon/internal/usecase/topicreading"
	"github.com/getsphericon/sphericon/internal/usecase/unsubscriberecording"
	"github.com/getsphericon/sphericon/internal/usecase/workspaceview"
	"github.com/getsphericon/sphericon/internal/vocabulary/adaudiencestate"
	"github.com/getsphericon/sphericon/internal/vocabulary/adspendorigin"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/authorkind"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/businesseventprocessing"
	"github.com/getsphericon/sphericon/internal/vocabulary/capturedsurface"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/closedset"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/consentdecision"
	"github.com/getsphericon/sphericon/internal/vocabulary/createdvia"
	"github.com/getsphericon/sphericon/internal/vocabulary/csvimport"
	"github.com/getsphericon/sphericon/internal/vocabulary/customerimportmode"
	"github.com/getsphericon/sphericon/internal/vocabulary/customfieldtype"
	"github.com/getsphericon/sphericon/internal/vocabulary/datetrigger"
	"github.com/getsphericon/sphericon/internal/vocabulary/deferralcause"
	"github.com/getsphericon/sphericon/internal/vocabulary/definitionstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/deliverystate"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailverifiedvia"
	"github.com/getsphericon/sphericon/internal/vocabulary/entrypolicy"
	"github.com/getsphericon/sphericon/internal/vocabulary/erasureprogress"
	"github.com/getsphericon/sphericon/internal/vocabulary/eventmatcher"
	"github.com/getsphericon/sphericon/internal/vocabulary/exactjson"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/httpspec"
	"github.com/getsphericon/sphericon/internal/vocabulary/imagetype"
	"github.com/getsphericon/sphericon/internal/vocabulary/importstream"
	"github.com/getsphericon/sphericon/internal/vocabulary/invitationsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/memberrole"
	"github.com/getsphericon/sphericon/internal/vocabulary/membershipsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/messagekind"
	"github.com/getsphericon/sphericon/internal/vocabulary/onsiteformdef"
	"github.com/getsphericon/sphericon/internal/vocabulary/orderorigin"
	"github.com/getsphericon/sphericon/internal/vocabulary/organizationrole"
	"github.com/getsphericon/sphericon/internal/vocabulary/provenance"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
	"github.com/getsphericon/sphericon/internal/vocabulary/ruleaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/runstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/seriesdef"
	"github.com/getsphericon/sphericon/internal/vocabulary/signupitemkind"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/sourcekind"
	"github.com/getsphericon/sphericon/internal/vocabulary/suppressionfact"
	"github.com/getsphericon/sphericon/internal/vocabulary/syncrun"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
	"github.com/getsphericon/sphericon/internal/vocabulary/telegram"
	"github.com/getsphericon/sphericon/internal/vocabulary/templatepurpose"
	"github.com/getsphericon/sphericon/internal/vocabulary/templatestanding"
	"github.com/getsphericon/sphericon/internal/vocabulary/timezone"
	"github.com/getsphericon/sphericon/internal/vocabulary/trackingcall"
	"github.com/getsphericon/sphericon/internal/vocabulary/trackinghost"
	"github.com/getsphericon/sphericon/internal/vocabulary/unsubscribevia"
	"github.com/getsphericon/sphericon/internal/vocabulary/visitornamespace"
	"github.com/getsphericon/sphericon/internal/vocabulary/visitorretention"
	"github.com/getsphericon/sphericon/internal/vocabulary/warehousefeedstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/webhookattemptorigin"
	"github.com/getsphericon/sphericon/internal/vocabulary/webhookattemptoutcome"
	"github.com/getsphericon/sphericon/internal/vocabulary/webhookdisabled"
	"github.com/getsphericon/sphericon/internal/vocabulary/webhookerror"
	"github.com/getsphericon/sphericon/internal/vocabulary/whatsappmessage"
	"github.com/getsphericon/sphericon/internal/vocabulary/winnermetric"
	"github.com/getsphericon/sphericon/internal/vocabulary/winnerverdict"
	"github.com/getsphericon/sphericon/libs/calendar/localcalendar"
	"github.com/getsphericon/sphericon/libs/email-editor/emailblocks"
	"github.com/getsphericon/sphericon/libs/sms"
)

// Converter maps ent entities to site API resources. goverter generates the
// implementation; named string/time casts are inferred, the extends below cover
// the conversions it can't (ids, optionals, the event property bag).
//
// goverter:converter
// goverter:useEmptyOnNil:slice
// goverter:annotate:unmapped
// goverter:output:file ./converter_gen.go
// goverter:matchIgnoreCase
// goverter:enum:unknown @panic
// goverter:useZeroValueOnPointerInconsistency
// goverter:extend automationPublicName
// goverter:extend EntityID
// goverter:extend providerIDOut
// goverter:extend EntityKey
// goverter:extend timestamp
// goverter:extend moneyAmount
// goverter:extend nilMoneyAmount
// goverter:extend nilCampaignOverlap
// goverter:extend github.com/getsphericon/sphericon/gen/site:NewNilInt64FromPtr
// goverter:extend revision
// goverter:extend versionNumber
// goverter:extend controlGroupShare
// goverter:extend github.com/getsphericon/sphericon/gen/site:NewNilFloat64FromPtr
// goverter:extend github.com/getsphericon/sphericon/gen/site:NewNilStringFromPtr
// goverter:extend nilStepID
// goverter:extend github.com/getsphericon/sphericon/gen/site:NewNilFloat32FromPtr
// goverter:extend nilOptOutVia
// goverter:extend nilEmailVerifiedVia
// goverter:extend nilDestinationConfirmation
// goverter:extend nilDestinationSuppression
// goverter:extend nilOptOutMessage
// goverter:extend nilStandingOptOut
// goverter:extend nilConfirmationProvenance
// goverter:extend nilSuppressionReason
// goverter:extend nilSourceToResource
// goverter:extend nilEngagementTrackingProvenance
// goverter:extend nilHoldReason
// goverter:extend nilTemplateHold
// goverter:extend omitEmpty
// goverter:extend nilEntityID
// goverter:extend optEntityID
// goverter:extend optStepID
// goverter:extend nilTimeZone
// goverter:extend nilAddressString
// goverter:extend addressString
// goverter:extend addressPtrString
// goverter:extend github.com/getsphericon/sphericon/gen/site:NewNilDateFromPtr
// goverter:extend nilCurrencyCode
// goverter:extend nilRegionalFormat
// goverter:extend nilHoldActionURL
// goverter:extend attributionWindowDays
// goverter:extend adWindowDays
// goverter:extend nilCountryCode
// goverter:extend nilFrequencyCapMaxMessages
// goverter:extend nilFrequencyCapPeriodMinutes
// goverter:extend workspaceTimezone
// goverter:extend nilTimestamp
// goverter:extend nilVersionNumber
// goverter:extend onsiteFormVersionNumber
// goverter:extend nilSchedule
// goverter:extend nilScheduleOf
// goverter:extend jsonObject
// goverter:extend customFieldValues
// goverter:extend emailBlocks
// goverter:extend broadcastStyle
// goverter:extend automationPath
// goverter:extend automationStepViews
// goverter:extend emailStepType
// goverter:extend telegramStepType
// goverter:extend smsStepType
// goverter:extend whatsAppStepType
// goverter:extend waitStepType
// goverter:extend waitUntilStepType
// goverter:extend waitUntilMoment
// goverter:extend dateField
// goverter:extend dateOffsetDays
// goverter:extend dateTriggerKind
// goverter:extend waitUntilDateForm
// goverter:extend waitUntilTimeOfDayForm
// goverter:extend applyTagStepType
// goverter:extend removeTagStepType
// goverter:extend httpStepType
// goverter:extend endStepType
// goverter:extend enrollStepType
// goverter:extend branchStepType
// goverter:extend splitStepType
// goverter:extend waitForEventStepType
// goverter:extend stepName
// goverter:extend waitForEventAwaits
// goverter:extend splitPathStepViews
// goverter:extend pathStepViews
// goverter:extend optAutomationPath
// goverter:extend optContactErasure
// goverter:extend branchCondition
// goverter:extend segmentCondition
// goverter:extend ruleCondition
// goverter:extend ruleActions
// goverter:extend timeSet
// goverter:extend openCount
// goverter:extend nilWinnerMetric
// goverter:extend nilWinnerVerdict
// goverter:extend nilSplitTestShare
// goverter:extend nilSplitTestHours
// goverter:extend nilOpenCount
// goverter:extend nilOpenRate
// goverter:extend automationChannelFigure
// goverter:extend automationEmailFiguresChannel
// goverter:extend automationSmsFiguresChannel
// goverter:extend automationTelegramFiguresChannel
// goverter:extend openRate
// goverter:extend nilInt32
// goverter:extend count
// goverter:extend maxPerDay
// goverter:extend providerLimitSource
// goverter:extend broadcastLimit
// goverter:extend nilSendCap
// goverter:extend nilAfterSubmit
// goverter:extend nilEventReference
// goverter:extend nilEventBroadcastReference
// goverter:extend optTimestamp
// goverter:extend optSyncRunError
// goverter:extend optSkippedRecord
// goverter:extend optInt32
// goverter:extend github.com/getsphericon/sphericon/gen/site:NewOptStringFromPtr
// goverter:extend nilAttentionSubject
// goverter:extend nilAbuseWarning
// goverter:extend nilAttentionBounces
// goverter:extend optAttentionContentRefusals
// goverter:extend optAttentionProviderLimit
// goverter:extend optReviewWarningConnection
// goverter:extend optSplitTestSampleSize
// goverter:extend optTrackingReason
// goverter:extend nilSkippedReason
// goverter:extend nilMailboxProvider
// goverter:extend nilRate
// goverter:extend optDeferralCause
// goverter:extend optEnrollmentExitReason
// goverter:extend timestampOf
// goverter:extend tagNames
// goverter:extend auditDiff
// goverter:extend nilAuditCredential
// goverter:extend optWebhookDisabledReason
// goverter:extend optConsentDecision
// goverter:extend durationSeconds
// goverter:extend attentionBroadcastType
// goverter:extend attentionBroadcastSeriesType
// goverter:extend seriesMaxItems
// goverter:extend nilSeriesFeedURL
// goverter:extend attentionSendingDomainType
// goverter:extend attentionSendingDomainEnvelopeType
// goverter:extend attentionIntegrationType
// goverter:extend attentionConnectionType
// goverter:extend attentionAutomationType
// goverter:extend attentionWebhookEndpointType
// goverter:extend attentionEventSourceType
// goverter:extend linkOwner
// goverter:extend broadcastOwnerKind
// goverter:extend automationOwnerKind
// goverter:extend nilSmsConfirmation
// goverter:extend nilSmsOptOut
// goverter:extend connectionAccountBalance
// goverter:extend optStoredWhatsAppVariable
// goverter:extend optStoredWhatsAppMedia
// goverter:extend nilWhatsAppHeader
// goverter:extend nilWhatsAppMediaKind
type Converter interface {
	// An approved marketing template of a WhatsApp number's Messaging account, as Meta keeps it.
	WhatsAppTemplateToResource(source messaging.WhatsAppTemplate) siteapi.WhatsAppTemplate
	// goverter:useEmptyOnNil:slice
	WhatsAppTemplatesToResources(source []messaging.WhatsAppTemplate) []siteapi.WhatsAppTemplate
	WhatsAppTemplatesListPage(source pagination.Page[messaging.WhatsAppTemplate]) *siteapi.WhatsAppTemplateList
	// goverter:autoMap WhatsAppTemplateText
	WhatsAppHeaderToResource(source messaging.WhatsAppTemplateHeader) siteapi.WhatsAppTemplateHeader
	// goverter:enum:transform value
	WhatsAppButtonKindToResource(source messaging.WhatsAppButtonKind) siteapi.WhatsAppButtonKind
	// goverter:enum:transform value
	WhatsAppMediaKindToResource(source messaging.WhatsAppMediaKind) siteapi.WhatsAppMediaKind
	// The values of a WhatsApp message rendered for a sample Contact.
	WhatsAppPreviewToResult(source outboundmessages.WhatsAppPreview) siteapi.SitePreviewWhatsAppResult
	// goverter:enum:transform value
	PublicationDecisionToResource(source versioneddefinition.PublicationDecision) siteapi.SitePublicationDecision

	// goverter:enum:transform value
	OnsiteFormFormat(source onsiteformdef.Format) siteapi.SiteOnsiteFormFormat

	// goverter:map ID ID | EntityID
	// goverter:map Revision Revision | revision
	OnsiteFormToResource(source *ent.OnsiteForm) siteapi.SiteOnsiteFormResource

	// goverter:enum:transform value
	OnsiteFormActivityState(source definitionstate.ActivityState) siteapi.SiteOnsiteFormActivityState

	// goverter:map ID ID | EntityID
	// goverter:map Revision Revision | revision
	// goverter:map LiveVersion LiveVersion | onsiteFormVersionNumber
	// goverter:map DraftVersion DraftVersion | onsiteFormVersionNumber
	// goverter:map . Definition | editableOnsiteForm
	// goverter:map . LiveSegment | nilLiveSegment
	// goverter:map . Purpose | onsiteFormPurpose
	OnsiteFormDetail(source *ent.OnsiteForm) *siteapi.SiteOnsiteFormDetail

	// goverter:enum:transform value
	OnsiteFormPurpose(source onsiteformdef.Purpose) siteapi.SiteOnsiteFormPurpose
	// goverter:enum:transform value
	OnsiteFormAudience(source onsiteformdef.Audience) siteapi.SiteOnsiteFormAudience
	// goverter:enum:transform value
	OnsiteFormDevice(source onsiteformdef.Device) siteapi.SiteOnsiteFormDevice
	// goverter:enum:transform value
	OnsiteFormVisit(source onsiteformdef.Visit) siteapi.FormVisitKind
	// goverter:enum:transform value
	OnsiteFormPriority(source onsiteformdef.Priority) siteapi.SiteOnsiteFormPriority
	// goverter:enum:transform value
	OnsiteFormCloseFrequency(source onsiteformdef.CloseFrequency) siteapi.SiteOnsiteFormCloseFrequency
	// goverter:enum:transform value
	OnsiteFormURLMatch(source onsiteformdef.URLMatch) siteapi.SiteOnsiteFormURLMatch

	OnsiteFormsListPage(source pagination.Page[onsiteforms.ListItem]) *siteapi.SiteOnsiteFormsListOK

	// goverter:map ID ID | EntityID
	// goverter:map Revision Revision | revision
	// goverter:map LiveVersion LiveVersion | onsiteFormVersionNumber
	// goverter:map DraftVersion DraftVersion | onsiteFormVersionNumber
	OnsiteFormListItem(source onsiteforms.ListItem) siteapi.SiteOnsiteFormListItem

	// goverter:enum:transform value
	OnsiteFormReportDevice(source onsiteformdef.FigureDevice) siteapi.OnsiteFormReportDevice
	OnsiteFormReport(source onsiteforms.Report) siteapi.OnsiteFormReport

	// goverter:map Figures.Views Views
	// goverter:map Figures.Closes Closes
	// goverter:map Figures.Clicks Clicks
	// goverter:map Figures.SubmitRate SubmitRate
	// goverter:map Figures.Submits Submits
	// goverter:map Figures.NewContacts NewContacts
	// goverter:map Figures.EmailConfirmations EmailConfirmations
	// goverter:map Figures.Spam Spam
	OnsiteFormReportDay(source onsiteforms.ReportDay) siteapi.OnsiteFormReportDay

	PostalCountries(source []postaladdress.Country) []siteapi.PostalAddressCountry
	PostalFormat(source postaladdress.Format) siteapi.PostalAddressFormat
	// The contact is read with its tags loaded (`WithTags`).
	// goverter:map Edges.Tags Tags
	// goverter:map . EmailVerification | contactEmailVerification
	// goverter:map . FirstSource | firstSource
	// goverter:map . LastSource | lastSource
	ContactToResource(source *ent.Contact) siteapi.SiteContactResource
	ContactsToResources(source []*ent.Contact) []siteapi.SiteContactResource
	// A created contact, with the likely typo of its address (ADR 0238).
	// goverter:autoMap Contact
	// goverter:autoMap AddressTraits
	// goverter:map Contact.Edges.Tags Tags
	// goverter:map Contact EmailVerification | contactEmailVerification
	// goverter:map AddressTraits.SuggestedEmail SuggestedEmail | nilSuggestedEmail
	// goverter:useEmptyOnNil:slice
	// goverter:map Contact FirstSource | firstSource
	// goverter:map Contact LastSource | lastSource
	ContactCreationToResource(source contacts.Creation) siteapi.SiteCreatedContact
	// A create warns of the typo alone: the other warnings are the Contact intake's.
	// goverter:enum:transform value
	// goverter:enum:map WarningConsentTimeInFuture @panic
	// goverter:enum:map WarningDisposableEmail @panic
	// goverter:enum:map WarningEmailNotVerified @panic
	// goverter:enum:map WarningKeysNameTwoContacts @panic
	// goverter:enum:map WarningPhoneConsentNotCarried @panic
	// goverter:enum:map WarningRoleEmail @panic
	ContactCreateWarning(source contacts.Warning) siteapi.SiteContactCreateWarning
	// A contact of the list, with its Channel states.
	// goverter:autoMap Contact
	// goverter:map Contact.Edges.Tags Tags
	// goverter:map Contact EmailVerification | contactEmailVerification
	// goverter:map Contact FirstSource | firstSource
	// goverter:map Contact LastSource | lastSource
	ContactListItem(source contacts.Listed) siteapi.SiteContactListItem
	EmailVerificationToResource(source emailverification.Verification) siteapi.SiteEmailVerification
	// The Segment is read with its authors loaded (`WithAuthors`, ADR 0132).
	// goverter:map Edges.Authors Authors | segmentAuthors
	SegmentToResource(source *ent.Segment) (siteapi.SiteSegmentResource, error)
	// A Segment of the list, with how many armed uses it has.
	// goverter:autoMap Segment
	// goverter:map Segment Authors | listedSegmentAuthors
	SegmentListItem(source segmentuses.Listed) (siteapi.SiteSegmentListItem, error)
	// An armed use of a Segment (ADR 0316): the version it pinned, and a Broadcast's Channel.
	// goverter:map Version SegmentVersion
	// goverter:map Channel | nilUseChannel
	SegmentUseToResource(source segmentuses.Use) siteapi.SegmentUse
	// goverter:enum:transform value
	UsedByKindToResource(source segmentuses.Kind) siteapi.UsedByKind
	SegmentUsesToResources(source []segmentuses.Use) []siteapi.SegmentUse
	SegmentsToResources(source []*ent.Segment) ([]siteapi.SiteSegmentResource, error)
	// A version's author is the one that made it, with both its times the version's (ADR 0316).
	// goverter:map . Author | versionAuthor
	SegmentVersionToResource(source *ent.SegmentVersion) (siteapi.SegmentVersionResource, error)
	SegmentVersionsListPage(source pagination.Page[*ent.SegmentVersion]) (*siteapi.SiteSegmentVersionsListOK, error)
	TopicAutomations(source []*ent.Automation) []siteapi.SiteTopicAutomation
	TopicBroadcasts(source []*ent.Broadcast) []siteapi.SiteTopicBroadcast
	// A Topic list row with the kept Automations and Broadcasts that belong to it.
	// goverter:autoMap Topic
	TopicToResource(source topicreading.Listed) siteapi.SiteTopicResource
	TopicCreated(source *ent.Topic) siteapi.SiteCreatedTopic
	// goverter:map Matcher | resultMatcher
	// goverter:map . Counting | resultCounting
	WorkspaceResultToResource(source *ent.WorkspaceResult) (siteapi.SiteWorkspaceResultResource, error)
	WorkspaceResultsToResources(source []*ent.WorkspaceResult) ([]siteapi.SiteWorkspaceResultResource, error)
	WorkspaceResultCreated(source *ent.WorkspaceResult) siteapi.SiteCreatedWorkspaceResult

	// goverter:map AccountID | adSpendText
	// goverter:map CampaignID | adSpendText
	// goverter:map CampaignName | adSpendText
	// goverter:map . Spend | adSpendAmount
	// goverter:map Impressions | adSpendCount
	// goverter:map Clicks | adSpendCount
	// goverter:map AdSpendEntryID EntryID
	// goverter:map Day | adSpendDay
	AdSpendToResource(source *ent.AdSpend) siteapi.SiteAdSpendResource
	// goverter:enum:transform value
	AdSpendOriginToResource(source adspendorigin.Origin) siteapi.AdSpendOrigin
	AdSpendListPage(source pagination.Page[*ent.AdSpend]) *siteapi.SiteAdSpendListOK
	// goverter:map RowCount | count
	// goverter:map RowsLeft | count
	// goverter:map ReplacedRows | count
	AdSpendLoadToResource(source adspend.Load) siteapi.SiteAdSpendLoadResource
	AdSpendLoadsListPage(source pagination.Page[adspend.Load]) *siteapi.SiteAdSpendLoadsListOK
	// goverter:map . Spend | adSpendEntryAmount
	// goverter:map FirstDay | adSpendDay
	// goverter:map LastDay | adSpendDay
	AdSpendEntryToResource(source *ent.AdSpendEntry) siteapi.SiteAdSpendEntryResource
	AdSpendEntryCreated(source *ent.AdSpendEntry) siteapi.SiteCreatedAdSpendEntry
	// What a file of ad spend holds, each wrong row with its reason in the frontend's language.
	// goverter:map RightRows | count
	// goverter:map WrongRows | count
	// goverter:map Ignored IgnoredColumns
	AdSpendFileToResource(source adspend.File) siteapi.SiteAdSpendFile
	// goverter:map Line | count
	// goverter:map Why Reason | adSpendReason
	AdSpendWrongRow(source adspend.WrongRow) siteapi.SiteAdSpendWrongRow
	AdSpendWrongRows(source []adspend.WrongRow) []siteapi.SiteAdSpendWrongRow
	// goverter:map AccountID | adSpendText
	// goverter:map MoreCampaigns | count
	AdSpendPlace(source adspend.Elsewhere) siteapi.SiteAdSpendElsewhere
	AdSpendElsewhere(source []adspend.Elsewhere) []siteapi.SiteAdSpendElsewhere
	// goverter:enum:transform value
	AdSpendReadingStateToResource(source adspendreadings.State) siteapi.SiteAdSpendReadingState
	// goverter:map LastReadAt | nilTimestamp
	// goverter:map NextReadAt | nilTimestamp
	// goverter:map ErrorCode Error | nilSyncRunErrorCode
	AdSpendReadingToResource(source adspendreadings.Reading) siteapi.SiteAdSpendReadingSettings
	AdSpendSyncRunsListPage(source pagination.Page[connections.SyncRun]) *siteapi.SiteAdSpendReadingsListSyncRunsOK
	// goverter:map . Currency | adSpendTotalCurrency
	// goverter:map . Spend
	AdSpendTotal(source money.Amount) siteapi.SiteAdSpendTotal
	AdSpendTotals(source []money.Amount) []siteapi.SiteAdSpendTotal

	// goverter:map ArchivedAt Archived | timeSet
	TopicToChoice(source *ent.Topic) siteapi.SiteTopicChoice
	TokenToResource(source *ent.APIToken) siteapi.SiteAPITokenResource
	TokensToResources(source []*ent.APIToken) []siteapi.SiteAPITokenResource
	// An Agent connection is an API token read with its Membership and that Membership's User loaded
	// (apitokens.Module.AgentConnections); the User is who it belongs to.
	// goverter:map Edges.Membership.UserID UserID
	// goverter:map Edges.Membership.Edges.User.Name UserName
	// goverter:map Edges.Membership.Edges.User.Email UserEmail
	AgentConnectionToResource(source *ent.APIToken) siteapi.SiteAgentConnectionResource
	AgentConnectionsToResources(source []*ent.APIToken) []siteapi.SiteAgentConnectionResource
	// A Personal token is an API token read with its Membership and that Membership's User loaded
	// (apitokens.Module.PersonalTokens, MintPersonal); the User is who it belongs to.
	// goverter:map Edges.Membership.UserID UserID
	// goverter:map Edges.Membership.Edges.User.Name UserName
	// goverter:map Edges.Membership.Edges.User.Email UserEmail
	PersonalTokenToResource(source *ent.APIToken) siteapi.SitePersonalTokenResource
	PersonalTokensToResources(source []*ent.APIToken) []siteapi.SitePersonalTokenResource

	// Verification is derived: a non-nil email_verified_at means verified. The Sign-up survey is due
	// only while the User carries the marker and the Instance still asks it (surveyAsked: a switch
	// turned off or a lapsed license stops asking at once, for a User marked earlier too).
	// goverter:map EmailVerifiedAt EmailVerified | timeSet
	// goverter:map SignupSurveyDueAt SignupSurveyDue | signupSurveyDue
	// goverter:map . Organizations | userOrganizations
	// goverter:context surveyAsked
	// goverter:context roles
	// goverter:context billing
	// goverter:context deletion
	UserToResource(source *ent.User, surveyAsked bool, roles []*ent.OrganizationRole, billing Billing, deletion Deletion) *siteapi.SiteUserResource
	// An Organization as its Organization Owners see it (ADR 0411).
	OrganizationToResource(source *ent.Organization) *siteapi.SiteOrganizationResource
	// One person of an Organization, with each Workspace they are in or invited to.
	// goverter:map OrganizationRole OrganizationRole | nilOrganizationRole
	// goverter:map BillingInvitationID BillingInvitationID | nilEntityID
	OrganizationPersonToResource(source organizationpeople.Person) siteapi.SiteOrganizationPerson
	// goverter:map Edges.Workspace Workspace
	// goverter:map DeactivatedAt DeactivatedAt | nilTimestamp
	OrganizationPersonMembershipToResource(source *ent.Membership) siteapi.SiteOrganizationPersonMembership
	// goverter:map InvitationID ID | EntityID
	// goverter:map Edges.Workspace Workspace
	OrganizationPersonInvitationToResource(source *ent.InvitationWorkspace) siteapi.SiteOrganizationPersonInvitation
	// goverter:map DiscardedAt DeletedAt | nilTimestamp
	OrganizationPersonPlaceToResource(source *ent.Workspace) siteapi.SiteOrganizationPersonPlace
	// What a Deactivation everywhere would do.
	DeactivationPreviewToResource(source teammembers.Everywhere) siteapi.SiteOrganizationDeactivationPreview
	// The provider is shown by its display name, which the Instance's registry holds.
	// goverter:map Provider | registeredProviderName
	// goverter:context registry
	PendingSignupToResource(source *ent.PendingSignup, registry *signinprovider.Providers) *siteapi.SitePendingSignup
	// A Workspace as one of its members sees it (workspaceview.View): the row and the summary by
	// name, the Role and the Permissions it holds, the grace end under the Two-factor requirement
	// (ADR 0020), and the Instance's values (instance) besides the app's own.
	// goverter:autoMap Summary
	// goverter:autoMap Summary.Workspace
	// goverter:map Summary.SendCap SendCap
	// goverter:map Summary.Holds Holds
	// goverter:map Membership Role | membershipRole
	// goverter:map Membership Permissions | membershipPermissions
	// goverter:map Summary.Workspace SupportEmail | supportEmail
	// goverter:map APIURL | apiURL
	// goverter:map McpURL | mcpURL
	// goverter:map TrackerURL | trackerURL
	// goverter:map FormURL | formURL
	// goverter:map ImageUploadAvailable | imageUploadAvailable
	// goverter:map Summary.TrackingTarget TrackingTarget | optNonZeroString
	// goverter:map Summary.ShortLinkLength ShortLinkLength | github.com/getsphericon/sphericon/internal/kernel/narrow:Int32
	// goverter:map Summary.Workspace PostalAddress | workspaceAddress
	// goverter:map Summary ConsentStatement | consentStatement
	// goverter:map Summary Organization | workspaceOrganization
	// goverter:context instance
	WorkspaceToResource(source workspaceview.View, instance Instance) siteapi.SiteWorkspaceResource
	// goverter:context instance
	WorkspacesToResources(source []workspaceview.View, instance Instance) []siteapi.SiteWorkspaceResource
	// Every field of the layout, a blank one as '' (ADR 0206).
	AddressToResource(source postaladdress.Address) siteapi.SitePostalAddress

	// The revenue settings are columns of the Workspace (ADRs 0064, 0294 and 0427).
	// goverter:map . AdWindowDays | adWindowDaysOf
	RevenueSettingsToResource(source *ent.Workspace) siteapi.SiteRevenueSettingsResource
	// goverter:enum:transform value
	OrderFeedToResource(source orderorigin.Feed) siteapi.OrderFeed
	// The Workspace's Control group (ADR 0163) with the revision it was read at.
	ControlGroupToResource(source eligibility.ControlGroup) siteapi.SiteControlGroupResource
	// The periods of the Control group report, the running one first (ADR 0163).
	ControlGroupPeriodsToResource(source []workspaceresults.ControlGroupPeriod) []siteapi.ControlGroupPeriodReport
	// The Reporting currency is the Workspace's, null until chosen.
	// goverter:map ControlGroupPeriod.Currency ReportingCurrency
	// goverter:autoMap ControlGroupPeriod
	ControlGroupPeriodToResource(source workspaceresults.ControlGroupPeriod) siteapi.ControlGroupPeriodReport
	ControlGroupComparisonToResource(source orders.Comparison) siteapi.ControlGroupComparison
	// The Workspace's sending rules (ADR 0134, ADR 0137) with the revision they were read at.
	SendingRulesToResource(source sendingrules.Rules) siteapi.SiteSendingRulesResource
	FrequencyCapToResource(source frequencycap.Setting) siteapi.FrequencyCap
	// A window reads as its week, each day open or not (ADR 0206).
	// goverter:map Days Days
	SendingWindowToResource(source sendingwindow.Setting) siteapi.SiteSendingWindow
	// goverter:enum:transform value
	FrequencyCapChannelToResource(source channels.Channel) siteapi.FrequencyCapChannel
	// A Channel state is Send eligibility's (ADR 0213): the two enums hold the same members, so one
	// added on either side alone fails generation, here or in ChannelStateIn.
	// goverter:enum:transform value
	ChannelStateToResource(source eligibility.State) siteapi.ChannelState
	// A Confirmation request's status as the contract words its outcome: the contract's constants
	// carry the enum's name, so each value is named.
	// goverter:enum:map Accepted ConfirmationRequestOutcomeSent
	// goverter:enum:map Confirmed ConfirmationRequestOutcomeAlreadyConfirmed
	ConfirmationRequestOutcomeToResource(source confirmationrequests.Status) siteapi.ConfirmationRequestOutcome
	// Only SMS and WhatsApp have a Sending window (channels.Channel.HasSendingWindow).
	// goverter:enum:transform value
	// goverter:enum:map Email @panic
	// goverter:enum:map Telegram @panic
	SendingWindowChannelToResource(source channels.Channel) siteapi.SendingWindowChannel
	// The confirmation email's settings (ADR 0013): what the Workspace stores beside the defaults,
	// '' where it keeps the default and before the From is set, as its form holds them (ADR 0206).
	// goverter:map FromEmail | addressText
	// goverter:map FromName | textOf
	// goverter:map Subject | textOf
	// goverter:map Intro | textOf
	// goverter:map ButtonLabel | textOf
	// goverter:map Closing | textOf
	ConfirmationEmailToResource(source workspaces.ConfirmationEmailSettings) siteapi.SiteConfirmationEmail
	// The singletons of the Workspace's settings (ADR 0330): each form's own columns of the
	// Workspace, with its revision.
	EngagementTrackingDefaultToResource(source *ent.Workspace) siteapi.SiteEngagementTrackingDefaultResource
	TrackerConsentToResource(source *ent.Workspace) siteapi.SiteTrackerConsentResource
	// goverter:map VerifiedAddressRuleHeldBackAt HeldBackAt | nilTimestamp
	VerifiedAddressRuleToResource(source *ent.Workspace) siteapi.SiteVerifiedAddressRuleResource
	LinkIdentityToResource(source *ent.Workspace) siteapi.SiteLinkIdentityResource
	ExcludedReferrersToResource(source *ent.Workspace) siteapi.SiteExcludedReferrersResource
	// goverter:map . VisitorRetention | visitorRetentionOf
	VisitorRetentionToResource(source *ent.Workspace) siteapi.SiteVisitorRetentionResource
	// goverter:enum:transform value
	VisitorRetentionPeriodToResource(source visitorretention.Period) siteapi.VisitorRetention
	// goverter:autoMap Summary
	// goverter:autoMap Summary.Workspace
	SecondFactorRequirementToResource(source workspaceview.View) siteapi.SiteSecondFactorRequirementResource
	// The Reporting currency is the Workspace's, null until chosen.
	// goverter:map Currency ReportingCurrency
	RevenueToResource(source *orders.WorkspaceRevenue) siteapi.SiteAnalyticsRevenue
	RevenuePeriodToResource(source orders.RevenuePeriod) siteapi.SiteAnalyticsRevenuePeriod

	// The report of campaigns (ADR 0427).
	// goverter:autoMap Rows
	// goverter:map VisitorsDeletedUpTo | nilTimestamp
	CampaignReportToResource(source *analyticsreport.Campaigns) *siteapi.SiteCampaignReport
	// goverter:autoMap CampaignFigures
	CampaignRowToResource(source analyticsreport.CampaignRow) siteapi.SiteCampaignRow
	// goverter:enum:transform value
	CampaignRowKindToResource(source analyticsreport.CampaignRowKind) siteapi.SiteCampaignRowKind
	CampaignOverlapToResource(source analyticsreport.CampaignOverlap) siteapi.SiteCampaignOverlap
	// goverter:map . Currency | adSpendTotalCurrency
	// goverter:map . Amount
	CampaignAmountToResource(source money.Amount) siteapi.SiteCampaignAmount
	// goverter:autoMap Compared
	// goverter:map VisitorsDeletedUpTo | nilTimestamp
	AnalyticsResultToResource(source *analyticsreport.ResultSummary) *siteapi.SiteAnalyticsResult

	// The analytics reports map whole from the module's report, so a field the response gains
	// with no source fails generation.
	AnalyticsOverviewToResource(source *analyticsreport.Overview) *siteapi.SiteAnalyticsOverview
	// goverter:map Series Timeseries
	AnalyticsOverviewChannelToResource(source analyticsreport.OverviewChannel) siteapi.SiteAnalyticsOverviewChannel
	// A Channel's report (ADR 0211) maps whole the same way, its periods and points included.
	// goverter:map Series Timeseries
	AnalyticsEmailReportToResource(source *analyticsreport.EmailReport) *siteapi.SiteAnalyticsEmailReport
	// goverter:map Series Timeseries
	AnalyticsSMSToResource(source *analyticsreport.SMSReport) *siteapi.SiteAnalyticsSMSReport
	// goverter:map Series Timeseries
	AnalyticsTelegramToResource(source *analyticsreport.TelegramReport) *siteapi.SiteAnalyticsTelegramReport
	// goverter:map Series Timeseries
	AnalyticsWhatsAppToResource(source *analyticsreport.WhatsAppReport) *siteapi.SiteAnalyticsWhatsAppReport
	// A Channel's period embeds what every Channel's has (analyticsreport.ChannelPeriod).
	// goverter:autoMap ChannelPeriod
	AnalyticsEmailPeriodToResource(source analyticsreport.EmailPeriod) siteapi.SiteAnalyticsEmailPeriod
	// goverter:autoMap ChannelPeriod
	AnalyticsSMSPeriodToResource(source analyticsreport.SMSPeriod) siteapi.SiteAnalyticsSMSPeriod
	// goverter:autoMap ChannelPeriod
	AnalyticsTelegramPeriodToResource(source analyticsreport.TelegramPeriod) siteapi.SiteAnalyticsTelegramPeriod
	// goverter:autoMap ChannelPeriod
	AnalyticsWhatsAppPeriodToResource(source analyticsreport.WhatsAppPeriod) siteapi.SiteAnalyticsWhatsAppPeriod
	// goverter:map Window WindowHours | windowHours
	AnalyticsDeliverabilityReportToResource(source analyticsreport.DeliverabilityReport) siteapi.SiteAnalyticsDeliverabilityReport
	// goverter:map Complaint ComplaintRate
	// goverter:map Bounce BounceRate
	// goverter:map SenderRejection SenderRejectionRate
	AnalyticsDomainRatesToResource(source analyticsreport.DomainRates) siteapi.SiteSendingDomainRates
	RateToTriple(source ratio.Rate) siteapi.RateTriple
	// A row of the split by Mailbox provider (ADR 0185): the complaint rate is null where the
	// provider reports none.
	// goverter:map Complained ComplainedCount
	// goverter:map Unconfirmed UnconfirmedCount
	MailboxProviderFiguresToResource(source mailboxproviders.Figures) siteapi.MailboxProviderFigures
	// goverter:enum:transform value
	MailboxProviderToResource(source mailboxproviders.Provider) siteapi.MailboxProvider
	AnalyticsContactsToResource(source analyticsreport.Contacts) siteapi.SiteAnalyticsContacts
	AnalyticsPeriodToResource(source analyticsreport.Period) siteapi.SiteAnalyticsPeriod
	// The Clicks by link report is a list, which goverter cannot map onto its envelope: the handler builds
	// that, of one list.
	RecentActivityItems(source []analyticsreport.RecentActivityItem) []siteapi.SiteRecentActivityItem

	// The two enums hold the same calls (ADR 0236, 0171).
	// goverter:enum:transform value
	TrackingCallToResource(source trackingcall.Call) siteapi.SiteTrackingCall
	// goverter:map CreatedAt ReceivedAt
	// goverter:map Payload Payload | jsonObject
	// goverter:map EventSourceInputID InputID | optEntityID
	TrackingAttempt(source *ent.TrackingAttempt) siteapi.SiteTrackingAttempt
	LiveEventsListPage(source pagination.Page[*ent.TrackingAttempt]) *siteapi.SiteLiveEventsListOK
	AnalyticsEventActionsToResources(source []analyticsreport.EventAction) []siteapi.SiteAnalyticsEventAction
	// goverter:map VisitorsDeletedUpTo | nilTimestamp
	AnalyticsEventsToResource(source analyticsreport.EventsReport) siteapi.SiteAnalyticsEvents
	AnalyticsSubscribedPeopleToResource(source *analyticsreport.SubscribedPeople) *siteapi.SiteAnalyticsSubscribedPeople
	AnalyticsLinksToResources(source []analyticsreport.LinkClicks) []siteapi.SiteAnalyticsLink
	// goverter:map Items Links
	AnalyticsClicksByLinkPage(source pagination.Page[analyticsreport.LinkClicks]) *siteapi.SiteAnalyticsClicksByLink
	// The arms of a link's owner, the one of its kind that linkOwner wraps; a Broadcast's carries
	// its Channel.
	AnalyticsBroadcastLinkOwnerToResource(source analyticsreport.OwnerClicks) siteapi.SiteAnalyticsBroadcastLinkOwner
	AnalyticsAutomationLinkOwnerToResource(source analyticsreport.OwnerClicks) siteapi.SiteAnalyticsAutomationLinkOwner
	// goverter:map Total Opens
	AnalyticsOpensByHourToResource(source *analyticsreport.OpensByHour) *siteapi.SiteAnalyticsOpensByHour
	// goverter:map Series Timeseries
	AnalyticsNewPeopleToResource(source *analyticsreport.NewPeople) *siteapi.SiteNewPeopleReport
	// goverter:map . Rate | warningRate
	// goverter:map Numerator Count | count
	// goverter:map Denominator Total | count
	AbuseWarningToResource(source reputation.Warning) siteapi.AbuseWarning
	AttentionBouncesToResource(source needsattentionreport.Bounces) siteapi.AttentionBounces
	AttentionContentRefusalsToResource(source needsattentionreport.ContentRefusals) siteapi.AttentionContentRefusals
	AttentionProviderLimitToResource(source needsattentionreport.ProviderLimit) siteapi.AttentionProviderLimit
	ReviewWarningConnectionToResource(source broadcasts.WarningConnection) siteapi.ReviewWarningConnection
	// goverter:map Needed | optInt32
	SplitTestSampleSizeToResource(source broadcasts.SampleSize) siteapi.SplitTestSampleSize

	// What needs attention maps whole from the module's items; an absent subject, start, hold
	// reason or rate is left out.
	AttentionItemsToResources(source []needsattentionreport.Item) []siteapi.SiteAttentionItem
	// goverter:map StreamID StreamID | optNonEmpty
	// goverter:map StreamName StreamName | optNonEmpty
	// goverter:map TopicName TopicName | optNonEmpty
	// goverter:map TopicID TopicID | optNonEmpty
	AttentionItemToResource(source needsattentionreport.Item) siteapi.SiteAttentionItem
	// The arms of what an item is about, the one of its type that attentionSubject wraps; a
	// Broadcast's and an Integration's carry their Channel.
	AttentionBroadcastSubjectToResource(source needsattentionreport.Subject) siteapi.SiteAttentionBroadcastSubject
	AttentionBroadcastSeriesSubjectToResource(source needsattentionreport.Subject) siteapi.SiteAttentionBroadcastSeriesSubject
	AttentionSendingDomainSubjectToResource(source needsattentionreport.Subject) siteapi.SiteAttentionSendingDomainSubject
	AttentionSendingDomainEnvelopeSubjectToResource(source needsattentionreport.Subject) siteapi.SiteAttentionSendingDomainEnvelopeSubject
	AttentionIntegrationSubjectToResource(source needsattentionreport.Subject) siteapi.SiteAttentionIntegrationSubject
	AttentionConnectionSubjectToResource(source needsattentionreport.Subject) siteapi.SiteAttentionConnectionSubject
	AttentionAutomationSubjectToResource(source needsattentionreport.Subject) siteapi.SiteAttentionAutomationSubject
	AttentionWebhookEndpointSubjectToResource(source needsattentionreport.Subject) siteapi.SiteAttentionWebhookEndpointSubject
	AttentionEventSourceSubjectToResource(source needsattentionreport.Subject) siteapi.SiteAttentionEventSourceSubject

	ContactTimelineToResource(source *analyticsreport.ContactTimeline) *siteapi.SiteContactTimeline
	// An entry of the Event log: the Event's own fields, and what its row names as the Event log
	// resolved it.
	// goverter:autoMap Event
	// goverter:map Event.ContactID ContactID | nilEntityID
	// goverter:map Event Properties | eventProperties
	// goverter:map Event Channel | eventChannel
	// goverter:map Event System | eventSystem
	EventLogEntryToResource(source eventlog.Entry) siteapi.SiteEventResource
	EventReferenceToResource(source eventlog.Reference) siteapi.SiteEventReference
	EventBroadcastReferenceToResource(source eventlog.BroadcastReference) siteapi.SiteEventBroadcastReference
	LinkClicksToResource(source []linkclick.Clicks) []siteapi.LinkClicks
	// The Reporting currency is the Workspace's, null until chosen.
	// goverter:autoMap Credited
	// goverter:map Currency ReportingCurrency
	MessageRevenueToResource(source orders.Revenue) siteapi.MessageRevenue
	// Revenue per recipient (ADR 0191) with the figures it is computed from: the value is in the
	// main unit, unrounded, and null with no Reporting currency or no tracked message.
	// goverter:map Currency ReportingCurrency
	RevenuePerRecipientToResource(source orders.PerRecipient) siteapi.RevenuePerRecipient
	AutomationReportToResource(source automations.Report) siteapi.AutomationReport
	// goverter:autoMap AutomationFigure
	// goverter:autoMap AutomationFigure.ResultFigure
	// goverter:autoMap AutomationFigure.ResultFigure.Figure
	AutomationWorkspaceResultToResource(source automations.WorkspaceResultFigures) siteapi.AutomationWorkspaceResult
	// goverter:autoMap Figure
	AutomationChannelResultToResource(source automations.ChannelResultFigure) siteapi.AutomationChannelResult
	// goverter:map Channel | automationEmailFiguresChannel
	AutomationEmailFiguresToResource(source automations.ChannelFigures) siteapi.AutomationEmailFigures
	// goverter:map Channel | automationSmsFiguresChannel
	AutomationSmsFiguresToResource(source automations.ChannelFigures) siteapi.AutomationSMSFigures
	// goverter:map Channel | automationTelegramFiguresChannel
	AutomationTelegramFiguresToResource(source automations.ChannelFigures) siteapi.AutomationTelegramFigures
	// goverter:map Channel | automationWhatsAppFiguresChannel
	AutomationWhatsAppFiguresToResource(source automations.ChannelFigures) siteapi.AutomationWhatsAppFigures
	// goverter:autoMap StepFigures
	AutomationVersionStepFiguresToResource(source automations.VersionStepFigures) siteapi.AutomationVersionStepFigures
	// A comparison's interval bounds are absent while they are infinite (the domain holds nil), and
	// its direction while it is not significant.
	// goverter:map ResultComparison.Lower Lower | github.com/getsphericon/sphericon/gen/site:NewOptFloat64FromPtr
	// goverter:map ResultComparison.Upper Upper | github.com/getsphericon/sphericon/gen/site:NewOptFloat64FromPtr
	// goverter:map Direction Direction | optComparisonDirection
	// goverter:autoMap ResultComparison
	PathComparisonToResource(source automations.PathComparison) siteapi.PathComparison
	// A Result's comparison has no status (ADR 0404); its bounds are absent as a PathComparison's are.
	// goverter:map Lower Lower | github.com/getsphericon/sphericon/gen/site:NewOptFloat64FromPtr
	// goverter:map Upper Upper | github.com/getsphericon/sphericon/gen/site:NewOptFloat64FromPtr
	ResultComparisonToResource(source automations.ResultComparison) siteapi.WorkspaceResultComparison
	// goverter:enum:transform value
	ComparedFigureToResource(source automations.Figure) siteapi.ComparedFigure
	// goverter:enum:transform value
	AbsentFigureReasonToResource(source automations.AbsentReason) siteapi.AbsentFigureReason
	// goverter:enum:transform value
	ComparisonStatusToResource(source statistics.Status) siteapi.ComparisonStatus
	// goverter:enum:transform value
	// goverter:enum:map NoDirection @ignore
	ComparisonDirectionToResource(source statistics.Direction) siteapi.ComparisonDirection
	// goverter:autoMap ResultCounts
	// goverter:map AverageDuration AverageDurationSeconds
	AutomationPeriodResultsToResource(source automations.PeriodResults) siteapi.AutomationPeriodResults
	// goverter:autoMap ResultCounts
	AutomationResultsPointToResource(source automations.ResultsPoint) siteapi.AutomationResultsPoint
	AutomationResultsToResource(source automations.Results) siteapi.AutomationResults

	// A Broadcast of any Channel as the list and the operations every Channel shares answer it (ADR
	// 0210): the row by name, and beside it the View's figures, the Recipients counted by Schedule
	// (ADR 0149) and the unsent counted by Cancel (ADR 0150).
	// goverter:autoMap Broadcast
	// goverter:map Broadcast Schedule | nilSchedule
	// goverter:map Stats | broadcastFigures
	// goverter:map Segment | nilSegmentRef
	// goverter:map Broadcast WinnerVariantID | winnerVariantID
	BroadcastToSummary(source broadcasts.View) siteapi.SiteBroadcastSummary
	// A Broadcast series of any Channel as the list, its page and every action answer it (ADR 0135): what it
	// is and where it is in its life, without its definition, which its Channel's own read answers.
	// goverter:autoMap Series
	// goverter:map . FeedURL | shownSeriesFeedURL
	// goverter:map . PublicationDecision | seriesPublicationDecision
	// goverter:map Series.LiveVersion LiveVersion | nilSeriesVersionNumber
	// goverter:map Series.DraftVersion DraftVersion | nilSeriesVersionNumber
	// goverter:map . Schedule | shownSeriesSchedule
	// goverter:map LiveSegment | nilSeriesLiveSegment
	BroadcastSeriesToResource(source series.View) siteapi.SiteBroadcastSeriesResource
	BroadcastSeriesListPage(source pagination.Page[series.View]) *siteapi.SiteBroadcastSeriesListOK
	BroadcastSeriesListOccurrencesPage(source pagination.Page[series.Occurrence]) *siteapi.SiteBroadcastSeriesListOccurrencesOK
	// goverter:map Issue | nilIssue
	// goverter:map SkipReason | nilSkipReason
	BroadcastSeriesOccurrenceToResource(source series.Occurrence) siteapi.SiteBroadcastSeriesOccurrence
	// goverter:autoMap Review
	BroadcastSeriesReviewToResource(source series.Review) siteapi.SiteBroadcastSeriesReview
	// goverter:map ID SegmentID
	// goverter:map Pinned SegmentVersion
	// goverter:map Latest LatestVersion
	BroadcastSeriesLiveSegmentToResource(source series.LiveSegment) siteapi.SiteBroadcastSeriesLiveSegment
	// goverter:map Weekdays | weekdaysOut
	// goverter:map DayOfMonth | nilDayOfMonth
	BroadcastSeriesScheduleToResource(source seriesdef.Schedule) siteapi.BroadcastSeriesSchedule
	// goverter:enum:transform value
	BroadcastSeriesRecurrenceToResource(source seriesdef.Recurrence) siteapi.BroadcastSeriesRecurrence
	// goverter:enum:transform value
	BroadcastSeriesActivityStateToResource(source definitionstate.ActivityState) siteapi.BroadcastSeriesActivityState
	// goverter:enum:transform value
	BroadcastSeriesSkipReasonToResource(source seriesdef.SkipReason) siteapi.BroadcastSeriesSkipReason
	// The series of this Channel with the definition its editor holds: its draft's, or the live one's.
	// goverter:autoMap Series
	// goverter:map . FeedURL | shownSeriesFeedURL
	// goverter:map . PublicationDecision | seriesPublicationDecision
	// goverter:map Series.LiveVersion LiveVersion | nilSeriesVersionNumber
	// goverter:map Series.DraftVersion DraftVersion | nilSeriesVersionNumber
	// goverter:map . Schedule | shownSeriesSchedule
	// goverter:map LiveSegment | nilSeriesLiveSegment
	// goverter:map . Definition | emailSeriesDefinition
	EmailBroadcastSeriesToResource(source series.View) siteapi.SiteEmailBroadcastSeriesResource
	// goverter:map . Content | emailSeriesContent
	EmailBroadcastSeriesDefinitionToResource(source *ent.BroadcastSeriesVersion) siteapi.SiteEmailBroadcastSeriesDefinition
	// goverter:map . Channel | emailSeriesContentChannel
	EmailBroadcastSeriesContentToResource(source seriesdef.Content) siteapi.SiteEmailBroadcastSeriesContent
	// The series of this Channel with the definition its editor holds: its draft's, or the live one's.
	// goverter:autoMap Series
	// goverter:map . FeedURL | shownSeriesFeedURL
	// goverter:map . PublicationDecision | seriesPublicationDecision
	// goverter:map Series.LiveVersion LiveVersion | nilSeriesVersionNumber
	// goverter:map Series.DraftVersion DraftVersion | nilSeriesVersionNumber
	// goverter:map . Schedule | shownSeriesSchedule
	// goverter:map LiveSegment | nilSeriesLiveSegment
	// goverter:map . Definition | smsSeriesDefinition
	SmsBroadcastSeriesToResource(source series.View) siteapi.SiteSMSBroadcastSeriesResource
	// goverter:map . Content | smsSeriesContent
	SmsBroadcastSeriesDefinitionToResource(source *ent.BroadcastSeriesVersion) siteapi.SiteSMSBroadcastSeriesDefinition
	// goverter:map . Channel | smsSeriesContentChannel
	SmsBroadcastSeriesContentToResource(source seriesdef.Content) siteapi.SiteSMSBroadcastSeriesContent
	// The series of this Channel with the definition its editor holds: its draft's, or the live one's.
	// goverter:autoMap Series
	// goverter:map . FeedURL | shownSeriesFeedURL
	// goverter:map . PublicationDecision | seriesPublicationDecision
	// goverter:map Series.LiveVersion LiveVersion | nilSeriesVersionNumber
	// goverter:map Series.DraftVersion DraftVersion | nilSeriesVersionNumber
	// goverter:map . Schedule | shownSeriesSchedule
	// goverter:map LiveSegment | nilSeriesLiveSegment
	// goverter:map . Definition | whatsAppSeriesDefinition
	WhatsAppBroadcastSeriesToResource(source series.View) siteapi.SiteWhatsAppBroadcastSeriesResource
	// goverter:map . Content | whatsAppSeriesContent
	WhatsAppBroadcastSeriesDefinitionToResource(source *ent.BroadcastSeriesVersion) siteapi.SiteWhatsAppBroadcastSeriesDefinition
	// goverter:map . Channel | whatsAppSeriesContentChannel
	// goverter:map WhatsApp Content | optStoredWhatsAppContent
	WhatsAppBroadcastSeriesContentToResource(source seriesdef.Content) siteapi.SiteWhatsAppBroadcastSeriesContent
	// The series of this Channel with the definition its editor holds: its draft's, or the live one's.
	// goverter:autoMap Series
	// goverter:map . FeedURL | shownSeriesFeedURL
	// goverter:map . PublicationDecision | seriesPublicationDecision
	// goverter:map Series.LiveVersion LiveVersion | nilSeriesVersionNumber
	// goverter:map Series.DraftVersion DraftVersion | nilSeriesVersionNumber
	// goverter:map . Schedule | shownSeriesSchedule
	// goverter:map LiveSegment | nilSeriesLiveSegment
	// goverter:map . Definition | telegramSeriesDefinition
	TelegramBroadcastSeriesToResource(source series.View) siteapi.SiteTelegramBroadcastSeriesResource
	// goverter:map . Content | telegramSeriesContent
	TelegramBroadcastSeriesDefinitionToResource(source *ent.BroadcastSeriesVersion) siteapi.SiteTelegramBroadcastSeriesDefinition
	// goverter:map . Channel | telegramSeriesContentChannel
	TelegramBroadcastSeriesContentToResource(source seriesdef.Content) siteapi.SiteTelegramBroadcastSeriesContent
	// A Segment as a use names it (ADR 0316): live, with its latest version.
	SegmentRefToResource(source segments.Ref) siteapi.SegmentRef
	// The Variants of a Broadcast, which its resource carries (ADR 0152): on email with its document of
	// Email blocks and its style (ADR 0218, emailBlocks and broadcastStyle).
	// goverter:map . Channel | emailVariantChannel
	EmailBroadcastVariantToResource(source *ent.BroadcastVariant) siteapi.SiteEmailBroadcastVariant
	// goverter:map . Channel | telegramVariantChannel
	TelegramBroadcastVariantToResource(source *ent.BroadcastVariant) siteapi.SiteTelegramBroadcastVariant
	// goverter:map . Channel | smsVariantChannel
	SmsBroadcastVariantToResource(source *ent.BroadcastVariant) siteapi.SiteSMSBroadcastVariant
	// goverter:map . Channel | whatsAppVariantChannel
	// goverter:map WhatsappContent Content | optStoredWhatsAppContent
	WhatsAppBroadcastVariantToResource(source *ent.BroadcastVariant) siteapi.SiteWhatsAppBroadcastVariant
	StoredWhatsAppContentToResource(source whatsappmessage.Content) siteapi.StoredWhatsAppContent
	StoredWhatsAppVariableToResource(source whatsappmessage.Variable) siteapi.StoredWhatsAppVariable
	StoredWhatsAppMediaToResource(source whatsappmessage.Media) siteapi.StoredWhatsAppHeaderMedia

	// The delivery figures every Channel reports of a Broadcast. The rates are ratios in [0,1].
	// goverter:map Recipients RecipientsTotal
	// goverter:map Sent SentCount
	// goverter:map Skipped SkippedCount
	// goverter:map Pending PendingCount
	// goverter:map Clicked ClickedCount
	// goverter:map Unsubscribed UnsubscribedCount
	// goverter:map Failed FailedCount
	// goverter:map Unconfirmed UnconfirmedCount
	// goverter:map Cancelled CancelledCount
	// goverter:map Untracked UntrackedCount
	BroadcastFiguresToResource(source broadcasts.Figures) siteapi.BroadcastFigures
	// What one Variant of a Split test did (ADR 0152), counted as the Broadcast's figures are.
	// goverter:autoMap Figures
	// goverter:autoMap Earned
	// goverter:map Figures.Recipients RecipientsTotal
	// goverter:map Figures.Sent SentCount
	// goverter:map Figures.Skipped SkippedCount
	// goverter:map Figures.Pending PendingCount
	// goverter:map Figures.Opened OpenedCount
	// goverter:map Figures.Clicked ClickedCount
	// goverter:map Figures.Unsubscribed UnsubscribedCount
	// goverter:map Figures.Failed FailedCount
	// goverter:map Figures.Unconfirmed UnconfirmedCount
	// goverter:map Figures.Cancelled CancelledCount
	// goverter:map Figures.Untracked UntrackedCount
	BroadcastVariantFiguresToResource(source broadcasts.VariantFigures) siteapi.BroadcastVariantFigures
	// The figure of one Result of the Results list, as a report shows it (ADR 0404).
	// goverter:autoMap Figure
	WorkspaceResultFigureToResource(source workspaceresults.ResultFigure) siteapi.WorkspaceResultNamedFigure

	// An email Broadcast as email's own endpoints answer it (ADR 0210): the row by name, and beside
	// it the View's figures, its progress while it is sending (ADR 0023) and the lint warnings of a
	// draft (ADR 0040).
	// goverter:autoMap Broadcast
	// goverter:map Broadcast.Edges.Variants Variants
	// goverter:map Broadcast Schedule | nilSchedule
	// goverter:map . Stats | emailBroadcastStats
	// goverter:map Progress | nilBroadcastProgress
	// goverter:map Broadcast WinnerVariantID | winnerVariantID
	// goverter:map Broadcast WinnerPickable | winnerPickable
	// goverter:map . SplitTestDefaults | splitTestDefaults
	EmailBroadcastToResource(source broadcasts.View) siteapi.SiteEmailBroadcastResource
	// The result of an email Broadcast's Test send: the address it went out from and whether a Test
	// inbox captured it.
	EmailTestSendResultToResource(source outboundmessages.Result) siteapi.TestSendEmailBroadcastResult
	// goverter:enum:transform value
	TestSenderToResource(source outboundmessages.TestSender) siteapi.TestSendSender

	// An SMS Broadcast as SMS's own endpoints answer it (ADR 0210): the row by name, and beside it
	// the View's figures and its progress while it is sending (ADR 0023).
	// goverter:autoMap Broadcast
	// goverter:map Broadcast.Edges.Variants Variants
	// goverter:map Broadcast Schedule | nilSchedule
	// goverter:map . Stats | smsBroadcastStats
	// goverter:map Progress | nilBroadcastProgress
	// goverter:map Broadcast WinnerVariantID | winnerVariantID
	// goverter:map Broadcast WinnerPickable | winnerPickable
	// goverter:map . SplitTestDefaults | splitTestDefaults
	SmsBroadcastToResource(source broadcasts.View) siteapi.SiteSMSBroadcastResource
	// An SMS Broadcast's figures: those every Channel reports, the deliveries with their rate and the
	// sends a Sending window judged by a single zone, which SMS always reports, and what it earned.
	// goverter:autoMap Figures
	// goverter:map Figures.Recipients RecipientsTotal
	// goverter:map Figures.Sent SentCount
	// goverter:map Figures.Skipped SkippedCount
	// goverter:map Figures.Pending PendingCount
	// goverter:map Figures.Clicked ClickedCount
	// goverter:map Figures.Unsubscribed UnsubscribedCount
	// goverter:map Figures.Failed FailedCount
	// goverter:map Figures.Unconfirmed UnconfirmedCount
	// goverter:map Figures.Cancelled CancelledCount
	// goverter:map Figures.Delivered DeliveredCount
	// goverter:map Figures.Undelivered UndeliveredCount
	// goverter:map Figures.ContentRefused ContentRefusedCount
	// goverter:map Figures.Untracked UntrackedCount
	// goverter:map Figures.SingleZone SingleZoneCount
	// goverter:map Figures.DeliveredRate DeliveryRate
	// goverter:autoMap Due
	// goverter:map Earned.Revenue Revenue
	// goverter:map Earned.RevenuePerRecipient RevenuePerRecipient
	SmsBroadcastFiguresToResource(source broadcasts.DetailFigures) siteapi.SiteSMSBroadcastFigures
	// A WhatsApp Broadcast as WhatsApp's own endpoints answer it (ADR 0210), as SMS's.
	// goverter:autoMap Broadcast
	// goverter:map Broadcast.Edges.Variants Variants
	// goverter:map Broadcast Schedule | nilSchedule
	// goverter:map . Stats | whatsAppBroadcastStats
	// goverter:map Progress | nilBroadcastProgress
	// goverter:map Broadcast WinnerVariantID | winnerVariantID
	// goverter:map Broadcast WinnerPickable | winnerPickable
	// goverter:map . SplitTestDefaults | splitTestDefaults
	WhatsAppBroadcastToResource(source broadcasts.View) siteapi.SiteWhatsAppBroadcastResource
	// A WhatsApp Broadcast's figures: those every Channel reports, the sends a Sending window judged
	// by a single zone, and what it earned.
	// goverter:autoMap Figures
	// goverter:map Figures.Recipients RecipientsTotal
	// goverter:map Figures.Sent SentCount
	// goverter:map Figures.Skipped SkippedCount
	// goverter:map Figures.Pending PendingCount
	// goverter:map Figures.Clicked ClickedCount
	// goverter:map Figures.Unsubscribed UnsubscribedCount
	// goverter:map Figures.Failed FailedCount
	// goverter:map Figures.Unconfirmed UnconfirmedCount
	// goverter:map Figures.Cancelled CancelledCount
	// goverter:map Figures.Untracked UntrackedCount
	// goverter:map Figures.SingleZone SingleZoneCount
	// goverter:map Figures.Delivered DeliveredCount
	// goverter:map Figures.Read ReadCount
	// goverter:map Figures.Undelivered UndeliveredCount
	// goverter:map Figures.DeliveredRate DeliveryRate
	// goverter:autoMap Due
	// goverter:map Earned.Revenue Revenue
	// goverter:map Earned.RevenuePerRecipient RevenuePerRecipient
	WhatsAppBroadcastFiguresToResource(source broadcasts.DetailFigures) siteapi.SiteWhatsAppBroadcastFigures
	// A Telegram Broadcast as Telegram's own endpoints answer it (ADR 0210), as SMS's.
	// goverter:autoMap Broadcast
	// goverter:map Broadcast.Edges.Variants Variants
	// goverter:map Broadcast Schedule | nilSchedule
	// goverter:map . Stats | telegramBroadcastStats
	// goverter:map Progress | nilBroadcastProgress
	// goverter:map Broadcast WinnerVariantID | winnerVariantID
	// goverter:map Broadcast WinnerPickable | winnerPickable
	// goverter:map . SplitTestDefaults | splitTestDefaults
	TelegramBroadcastToResource(source broadcasts.View) siteapi.SiteTelegramBroadcastResource
	// A Telegram Broadcast's figures: those every Channel reports, and what it earned.
	// goverter:autoMap Figures
	// goverter:map Figures.Recipients RecipientsTotal
	// goverter:map Figures.Sent SentCount
	// goverter:map Figures.Skipped SkippedCount
	// goverter:map Figures.Pending PendingCount
	// goverter:map Figures.Clicked ClickedCount
	// goverter:map Figures.Unsubscribed UnsubscribedCount
	// goverter:map Figures.Failed FailedCount
	// goverter:map Figures.Unconfirmed UnconfirmedCount
	// goverter:map Figures.Cancelled CancelledCount
	// goverter:map Figures.Untracked UntrackedCount
	// goverter:autoMap Due
	// goverter:map Earned.Revenue Revenue
	// goverter:map Earned.RevenuePerRecipient RevenuePerRecipient
	TelegramBroadcastFiguresToResource(source broadcasts.DetailFigures) siteapi.SiteTelegramBroadcastFigures
	// An email Broadcast's figures: those every Channel reports, the opens, deliveries, bounces,
	// complaints, captured mail and machine count email always reports, the split by Mailbox
	// provider, and what it earned.
	// goverter:autoMap Figures
	// goverter:map Figures.Recipients RecipientsTotal
	// goverter:map Figures.Sent SentCount
	// goverter:map Figures.Skipped SkippedCount
	// goverter:map Figures.Pending PendingCount
	// goverter:map Figures.Opened OpenedCount
	// goverter:map Figures.Clicked ClickedCount
	// goverter:map Figures.Unsubscribed UnsubscribedCount
	// goverter:map Figures.Failed FailedCount
	// goverter:map Figures.Unconfirmed UnconfirmedCount
	// goverter:map Figures.Cancelled CancelledCount
	// goverter:map Figures.Delivered DeliveredCount
	// goverter:map Figures.Bounced BouncedCount
	// goverter:map Figures.HardBounced HardBouncedCount
	// goverter:map Figures.Complained ComplainedCount
	// goverter:map Figures.Captured CapturedCount
	// goverter:map Figures.Untracked UntrackedCount
	// goverter:map MachineOpens.MachineOpenedCount MachineOpenedCount
	// goverter:autoMap Due
	// goverter:map Earned.Revenue Revenue
	// goverter:map Earned.RevenuePerRecipient RevenuePerRecipient
	EmailBroadcastFiguresToResource(source broadcasts.DetailFigures) siteapi.SiteEmailBroadcastFigures

	// goverter:map Processed ProcessedCount
	// goverter:map Remaining RemainingCount
	// goverter:map EstimatedCompletion EstimatedCompletionAt
	BroadcastProgressToResource(source broadcasts.Progress) siteapi.SiteBroadcastProgress
	// A Broadcast's progress names only the Send cap or the Provider limit, never the provider's
	// own throttling nor a per-recipient cause, which only a Deferral reports.
	// goverter:enum:map LimitSendCap SiteBroadcastLimitSendCap
	// goverter:enum:map LimitProviderLimit SiteBroadcastLimitProviderLimit
	// goverter:enum:map LimitLocalTime SiteBroadcastLimitLocalTime
	BroadcastLimitToResource(source broadcasts.Limit) siteapi.SiteBroadcastLimit

	// The Template is read with its authors loaded (`WithAuthors`, ADR 0132); a starter the Brand
	// kit made has none. A Template read as a row has no lint warnings to show.
	// goverter:map Warnings | noLintFindings
	// goverter:map Edges.Authors Authors | templateAuthors
	EmailTemplateToResource(source *ent.EmailTemplate) siteapi.SiteEmailTemplateResource
	// A Template as stored, with the lint warnings of its content (ADR 0040).
	// goverter:autoMap Template
	// goverter:map Template Authors | savedTemplateAuthors
	SavedTemplateToResource(source emailtemplates.Saved) siteapi.SiteEmailTemplateResource
	MessageStyleToResource(source emailblocks.Style) siteapi.MessageStyle
	EmailTemplatesToResources(source []*ent.EmailTemplate) []siteapi.SiteEmailTemplateResource

	// A lint finding (ADR 0040) names its element and detail only when the check has one.
	// goverter:map Element | optNonEmpty
	// goverter:map Detail | optNonEmpty
	// goverter:map . Message | lintMessage
	LintFindingToResource(source emailrender.Finding) siteapi.LintFinding
	LintFindingsToResource(source []emailrender.Finding) []siteapi.LintFinding

	// The live version and the draft are the edges the automations module loads (ADR 0065).
	// goverter:map LiveVersion Live | automationVersionOrNull
	// goverter:map DraftVersion Draft | automationVersionOrNull
	// An Automation read as a row has no lint warnings of its email steps to show.
	// goverter:map Warnings | noStepWarnings
	// Only a Deactivate answers the Enrollments it ended (AutomationDeactivatedToResource).
	// goverter:map Ended | noEnded
	// Only the list counts Enrollments (AutomationsListPage).
	// goverter:map Counts | noCounts
	// goverter:map HoldReason | noHold
	// goverter:map TemplateHold | noTemplateHold
	// goverter:map TemplateHolds | noTemplateHolds
	// goverter:map . PublicationDecision | automationPublicationDecision
	AutomationToResource(source *ent.Automation) (siteapi.SiteAutomationResource, error)
	// An Automation as its editor reads or saves it, with the lint warnings of its email steps
	// (ADR 0040), which read the Brand kit.
	// goverter:autoMap Automation
	// goverter:map Automation.LiveVersion Live | automationVersionOrNull
	// goverter:map Automation.DraftVersion Draft | automationVersionOrNull
	// goverter:map Ended | noEnded
	// goverter:map Counts | noCounts
	// goverter:map HoldReason | noHold
	// goverter:map TemplateHold | noTemplateHold
	// goverter:map Automation PublicationDecision | automationPublicationDecision
	EditedAutomationToResource(source automations.EditorView) (siteapi.SiteAutomationResource, error)
	// An Automation Deactivate answers, with how many Enrollments it ended (ADR 0212). It reads as
	// a row does, with no lint warnings of its email steps.
	// goverter:autoMap Automation
	// goverter:map Automation.LiveVersion Live | automationVersionOrNull
	// goverter:map Automation.DraftVersion Draft | automationVersionOrNull
	// goverter:map Warnings | noStepWarnings
	// goverter:map Ended | endedCount
	// goverter:map Counts | noCounts
	// goverter:map HoldReason | noHold
	// goverter:map TemplateHold | noTemplateHold
	// goverter:map TemplateHolds | noTemplateHolds
	// goverter:map Automation PublicationDecision | automationPublicationDecision
	AutomationDeactivatedToResource(source automations.Deactivated) (siteapi.SiteAutomationResource, error)
	// goverter:map Step StepID
	AutomationStepWarningsToResource(source automations.StepWarnings) siteapi.AutomationStepWarnings
	AutomationStepsWarningsToResource(source []automations.StepWarnings) []siteapi.AutomationStepWarnings
	// An Automation of the list, with the counts of its Enrollments (ADR 0209).
	// goverter:autoMap Automation
	// goverter:map Automation.LiveVersion Live | automationVersionOrNull
	// goverter:map Automation.DraftVersion Draft | automationVersionOrNull
	// goverter:map Warnings | noStepWarnings
	// goverter:map Ended | noEnded
	// goverter:map Counts | enrollmentCountsOrNull
	// goverter:map Hold HoldReason | holdOrNull
	// goverter:map TemplateHolds | noTemplateHolds
	// goverter:map Automation PublicationDecision | automationPublicationDecision
	AutomationListedToResource(source automations.Listed) (siteapi.SiteAutomationResource, error)
	AutomationsToResources(source []*ent.Automation) ([]siteapi.SiteAutomationResource, error)
	// The stored definition string (the executor's JSON format) is decoded into the typed steps
	// DTO at this boundary. The contract names the version "number".
	// goverter:map Version Number | count
	// goverter:map Steps | automationPath
	// goverter:map . Trigger | automationTrigger
	// goverter:map . ExitEvents | automationExits
	// goverter:map Goal GoalEvent | automationGoal
	// goverter:map . StructuralWarnings | automationStructuralWarnings
	AutomationVersionToResource(source *ent.AutomationVersion) (siteapi.AutomationVersion, error)
	AutomationExitsToResources(source []eventmatcher.Matcher) ([]siteapi.AutomationExitMatcher, error)
	// goverter:map . Selection | automationExitSelection
	// goverter:map Filter | eventFilter
	// goverter:map CoversAutomationEmail | optTrue
	AutomationExitToResource(source eventmatcher.Matcher) (siteapi.AutomationExitMatcher, error)
	// goverter:enum:transform value
	AutomationWarningCode(source automations.WarningCode) siteapi.AutomationStructuralWarningCode
	// goverter:enum:transform value
	AutomationWarningSetting(source automations.WarningSetting) siteapi.AutomationWarningSetting
	// goverter:map Setting | structuralWarningSetting
	// goverter:map StepID StepID | optStepID
	AutomationStructuralWarningToResource(source automations.StructuralWarning) siteapi.AutomationStructuralWarning
	AutomationStructuralWarningsToResources(source []automations.StructuralWarning) []siteapi.AutomationStructuralWarning
	// goverter:map Steps | automationStepViews
	AutomationPathToResource(source automations.PathView) (siteapi.AutomationPath, error)
	// The arms of a Step, the module's masked view of each kind, which automationStepViews wraps.
	EmailStepToResource(source automations.EmailView) siteapi.EmailStep
	// An unsubscribe button or an image the Step has none of reads empty (ADR 0206).
	// goverter:useZeroValueOnPointerInconsistency
	TelegramStepToResource(source automations.TelegramView) siteapi.TelegramStep
	SmsStepToResource(source automations.SMSView) siteapi.SMSStep
	// goverter:map Content Content | nilStoredWhatsAppContent
	WhatsAppStepToResource(source automations.WhatsAppView) siteapi.WhatsAppStep
	WaitStepToResource(source automations.WaitView) siteapi.WaitStep
	WaitUntilStepToResource(source automations.WaitUntilView) (siteapi.WaitUntilStep, error)
	// goverter:map . Form | waitUntilTimeOfDayForm
	WaitUntilTimeOfDayToResource(source automationstep.TimeOfDay) siteapi.WaitUntilTimeOfDay
	// goverter:enum:transform value
	WeekdayToResource(source localcalendar.Weekday) siteapi.Weekday
	ApplyTagStepToResource(source automations.TagView) siteapi.ApplyTagStep
	RemoveTagStepToResource(source automations.TagView) siteapi.RemoveTagStep
	// The URL and the signing secret are never read back: they read blank (ADR 0206).
	// goverter:map URL | blank
	// goverter:map Secret | blank
	HttpStepToResource(source automations.HTTPView) siteapi.HTTPStep
	EndStepToResource(source automations.EndView) siteapi.EndStep
	EnrollStepToResource(source automations.EnrollView) siteapi.EnrollStep
	BranchStepToResource(source automations.BranchView) (siteapi.BranchStep, error)
	BranchPathToResource(source automations.BranchPathView) (siteapi.BranchPath, error)
	// A Step of the root's union as a Step of a fork's path: the two unions have the same arms, so
	// an arm one of them lacks fails generation (pathStepViews).
	// goverter:skipCopySameType
	PathStepSum(source siteapi.AutomationStepSum) siteapi.PathStepSum
	// goverter:enum:transform value
	PathStepType(source siteapi.AutomationStepSumType) siteapi.PathStepSumType
	// A Step of the root's union as a Step of a Split's path, as PathStepSum (splitPathStepViews).
	// goverter:skipCopySameType
	SplitPathStepSum(source siteapi.AutomationStepSum) siteapi.SplitPathStepSum
	// goverter:enum:transform value
	SplitPathStepType(source siteapi.AutomationStepSumType) siteapi.SplitPathStepSumType
	SplitStepToResource(source automations.SplitView) (siteapi.SplitStep, error)
	WaitForEventStepToResource(source automations.WaitForEventView) (siteapi.WaitForEventStep, error)
	SplitPathToResource(source automations.SplitPathView) (siteapi.SplitPath, error)
	// A header's value is never read back: it reads blank (ADR 0206).
	// goverter:map Value | blank
	AutomationHttpHeaderToResource(source automations.HeaderName) siteapi.AutomationHTTPHeader
	TelegramButtonToResource(source telegram.Button) siteapi.TelegramButton

	// goverter:autoMap Connection
	// goverter:map Connection.ProviderID ProviderID
	// goverter:map . Standing | connectionStanding
	// goverter:map . ProviderLimit | connectionProviderLimit
	// goverter:map NewSenders.Channels SenderChannels
	// goverter:map NewSenders.Blocker SenderBlockedBy | connectionSenderBlocker
	ConnectionToResource(source connections.Account) siteapi.ConnectionResource
	// goverter:enum:transform value
	// goverter:enum:map None @panic
	ConnectionSenderBlockerToResource(source newsender.Blocker) siteapi.ConnectionSenderBlocker

	// goverter:autoMap Account.Connection
	// goverter:map Account.Status Status
	// goverter:map Account.Troubles Troubles
	// goverter:map Account.CanCheck CanCheck
	// goverter:map Account.Connection.ProviderID ProviderID
	// goverter:map OAuthMetadata OAuthMetadata | optConnectionOAuthMetadata
	// goverter:map WonDeals | optConnectionWonDeals
	// goverter:map Subscribers | optConnectionSubscribers
	// goverter:map Account Standing | connectionStanding
	// goverter:map Account ProviderLimit | connectionProviderLimit
	// goverter:map Account.NewSenders.Channels SenderChannels
	// goverter:map Account.NewSenders.Blocker SenderBlockedBy | connectionSenderBlocker
	ConnectionDetailsToResource(source connections.Details) siteapi.ConnectionDetails
	ConnectionWonDealsToResource(source connections.WonDeals) siteapi.ConnectionWonDeals
	ConnectionSubscribersToResource(source connectionsubscribers.Told) siteapi.ConnectionSubscribers
	ConnectionOAuthMetadataToResource(source *connections.OAuthMetadata) siteapi.ConnectionOAuthMetadata
	// goverter:map AccountBalance | connectionAccountBalance
	// goverter:map Issue | optCheckIssue
	// goverter:map Setting | optNonEmpty
	ConnectionCheckReport(source connections.CheckReport) *siteapi.ConnectionCheck
	// goverter:map ID ID
	// goverter:map Issue | optCheckIssue
	ConnectionResourceAccessToResource(source connections.ResourceCheck) siteapi.ConnectionResourceAccess
	// goverter:map Issue | optCheckIssue
	ConnectionSenderCheckToResource(source connections.SenderCheck) siteapi.ConnectionSenderCheck
	// goverter:map Issue | optCheckIssue
	// goverter:map HookState | optHookState
	// goverter:map ForeignTables | optForeignTables
	// goverter:map MissingRights | optMissingRights
	// goverter:map Setting | optNonEmpty
	// goverter:map SettingBlank | optTrue
	ConnectionFeatureCheckToResource(source connections.FeatureCheck) siteapi.ConnectionFeatureCheck
	// goverter:enum:transform value
	ConnectionCheckStateToResource(source connections.CheckState) siteapi.ConnectionCheckState
	SenderWarningToResource(source connections.CheckWarning) siteapi.SenderWarning
	// goverter:enum:transform value
	SenderWarningCodeToResource(source connections.WarningCode) siteapi.SenderWarningCode
	// goverter:enum:transform value
	ConnectionCheckIssueToResource(source connections.CheckIssue) siteapi.ConnectionCheckIssue
	// goverter:enum:transform value
	ConnectionHookStateToResource(source connections.HookState) siteapi.ConnectionHookState
	// goverter:enum:transform value
	ProviderCapabilityToResource(source providercatalog.Capability) siteapi.ProviderCapability
	// goverter:enum:transform value
	ProviderSetupToResource(source providercatalog.SetupStatus) siteapi.ProviderSetup
	// goverter:enum:transform value
	ProviderSendersPerAccountToResource(source providercatalog.SendersPerAccount) siteapi.ProviderSendersPerAccount
	// goverter:enum:transform value
	ProviderSetupKindToResource(source providercatalog.SetupKind) siteapi.ProviderSetupKind
	// goverter:enum:transform value
	ProviderSetupStepToResource(source providercatalog.SetupStep) siteapi.ProviderSetupStep
	ProviderInboundAdapterToResource(source providercatalog.InboundAdapter) siteapi.SiteProviderInboundAdapter
	// goverter:enum:transform value
	ProviderMaturityToResource(source providercatalog.Maturity) siteapi.ProviderMaturity
	// goverter:enum:transform value
	ProviderSchemaProblemToResource(source providercatalog.SchemaProblem) siteapi.ProviderSchemaProblem
	// goverter:map Property Property | optNonZeroString
	ProviderUnsupportedToResource(source providercatalog.Unsupported) siteapi.ProviderUnsupported
	// goverter:enum:transform value
	ProviderCategoryToResource(source providercatalog.Category) siteapi.ProviderCategory
	// goverter:enum:transform value
	CustomerImportModeToResource(source customerimportmode.Mode) siteapi.CustomerImportMode
	CustomerImportPreviewToResource(source connections.CustomerPreview) siteapi.CustomerImportPreview
	// goverter:map State State | streamImportState
	// goverter:useEmptyOnNil:map
	// goverter:useEmptyOnNil:slice
	StreamImportToResource(source connections.StreamImport) siteapi.StreamImport
	SyncRunToResource(source connections.SyncRun) siteapi.SyncRun
	// goverter:enum:transform value
	SyncRunKindToResource(source syncrun.Kind) siteapi.SyncRunKind
	// goverter:enum:transform value
	SyncRunStateToResource(source syncrun.State) siteapi.SyncRunState
	// goverter:enum:transform value
	SyncRunErrorCodeToResource(source syncrun.ErrorCode) siteapi.SyncRunErrorCode
	// goverter:enum:transform value
	SyncRunActionToResource(source syncrun.Action) siteapi.SyncRunAction
	// goverter:enum:transform value
	SyncRunSkipReasonToResource(source syncrun.SkipReason) siteapi.SyncRunSkipReason
	// A page of a stream's Sync runs read by number (ADR 0342).
	SyncRunsListPage(source pagination.Page[connections.SyncRun]) *siteapi.SiteStreamImportsListSyncRunsOK
	WarehouseFeedSyncRunsListPage(source pagination.Page[connections.SyncRun]) *siteapi.SiteWarehouseFeedsListSyncRunsOK
	// goverter:map . Kind | businessEventDeliveryKind
	// goverter:map ProcessingState Outcome
	// goverter:map CreatedAt ReceivedAt
	// goverter:map ConflictAcknowledgedAt AcknowledgedAt | optTimestamp
	// goverter:map ConflictAcknowledgedBy AcknowledgedBy | optEntityID
	BusinessEventDeliveryToResource(source *ent.BusinessEventDelivery) siteapi.BusinessEventDelivery
	// An operation that left nothing out has no leftOut.
	// goverter:useEmptyOnNil:slice no
	// goverter:map PropertiesAsOf PropertiesAsOf | optTimestamp
	BusinessOperationToResource(source businesseventprocessing.Operation) siteapi.BusinessOperation
	// goverter:enum:transform value
	BusinessOperationKindToResource(source businesseventprocessing.OperationKind) siteapi.BusinessOperationKind
	// goverter:enum:transform value
	BusinessOperationOutcomeToResource(source businesseventprocessing.OperationOutcome) siteapi.BusinessOperationOutcome
	// goverter:enum:transform value
	BusinessOperationLeftOutToResource(source businesseventprocessing.LeftOut) siteapi.BusinessOperationLeftOut
	// goverter:enum:transform value
	BusinessEventDeliveryOutcomeToResource(source businesseventprocessing.State) siteapi.BusinessEventDeliveryOutcome
	BusinessEventDeliveriesToResources(source []*ent.BusinessEventDelivery) []siteapi.BusinessEventDelivery
	ConnectionsToResources(source []connections.Account) []siteapi.ConnectionResource
	ConnectionSenderToResource(source *ent.Integration) siteapi.ConnectionSender
	// goverter:enum:transform value
	AdAudienceWantedToResource(source adaudiencestate.Wanted) siteapi.SiteAdAudienceWanted
	// goverter:enum:transform value
	AdAudienceStateToResource(source adaudiencestate.State) siteapi.SiteAdAudienceState
	// goverter:enum:transform value
	AdAudienceIssueToResource(source adaudiencestate.Issue) siteapi.SiteAdAudienceIssue
	// goverter:enum:transform value
	AdAudienceHoldToResource(source adaudiences.Hold) siteapi.SiteAdAudienceHold
	// goverter:enum:transform value
	WarehouseFeedIntervalToResource(source warehousefeedstate.Interval) siteapi.SiteWarehouseFeedInterval
	// goverter:enum:transform value
	WarehouseFeedTableNameToResource(source warehousefeedstate.Table) siteapi.SiteWarehouseFeedTableName
	// A Member sees one load anew, whichever step it is at.
	//
	// goverter:enum:transform value
	// goverter:enum:map LoadClosing SiteWarehouseFeedLoadStateAgain
	// goverter:enum:map LoadSwapping SiteWarehouseFeedLoadStateAgain
	WarehouseFeedLoadStateToResource(source warehousefeedstate.LoadState) siteapi.SiteWarehouseFeedLoadState
	// goverter:enum:transform value
	WarehouseFeedStartOverReasonToResource(source warehousefeedstate.StartOverReason) siteapi.SiteWarehouseFeedStartOverReason
	// goverter:map TableName Name
	// goverter:map LoadState State
	// goverter:map StartOverReason | nilStartOverReason
	// goverter:context rowsSent
	// goverter:context awaited
	// goverter:map TableName RowsSent | nilRowsSent
	// goverter:map TableName AwaitsAnswerUntil | nilAwaited
	// goverter:map LastLoadedAt | nilTimestamp
	// goverter:map . NextLoadAt | nextLoadAt
	// goverter:map StoppedAt | nilTimestamp
	// goverter:map ErrorCode Error | nilSyncRunErrorCode
	WarehouseFeedTableToResource(source *ent.WarehouseFeedTable, rowsSent map[warehousefeedstate.Table]int64, awaited map[warehousefeedstate.Table]time.Time) siteapi.SiteWarehouseFeedTable
	// goverter:context rowsSent
	// goverter:context awaited
	// goverter:map Paused State | warehouseFeedState
	WarehouseFeedToResource(source warehousefeeds.Feed, rowsSent map[warehousefeedstate.Table]int64, awaited map[warehousefeedstate.Table]time.Time) siteapi.SiteWarehouseFeedSettings
	// goverter:enum:transform value
	ConnectionDeleteBlockerToResource(source connections.DeleteBlocker) siteapi.ConnectionDeleteBlocker
	// goverter:map DeleteBlockedBy | connectionDeleteBlocker
	ConnectionDependenciesToResource(source connections.Dependencies) *siteapi.SiteConnectionDependencies
	// goverter:map Maturity | optProviderMaturity
	// goverter:map Unsupported | optProviderUnsupported
	// goverter:map . EventSourceUrls | eventSourceURLs
	// goverter:map IconURL IconURL | optNonZeroString
	// goverter:map SetupInstructions SetupInstructions | optNonZeroString
	// goverter:map SendQuotaPermission SendQuotaPermission | optNonZeroString
	// goverter:map EventSourceSetup | optEventSourceSetup
	// goverter:map CanAddEventSourceInput CanAddEventSourceInput | optTrue
	// goverter:map CanAuthorizeAccount CanAuthorizeAccount | optTrue
	// goverter:map CanCreateConnection CanCreateConnection | optTrue
	// goverter:map DataSource | dataSourceOut
	// goverter:map AdAudiences | adAudienceDefinition
	// goverter:map AdSpend | adSpendDefinition
	// goverter:map UseSchemas | useSchemasOut
	// goverter:map . SetupKind | setupKindOut
	// goverter:context ingest
	ProviderCatalogEntryToResource(source providercatalog.Entry, ingest origin.Origin) siteapi.SiteProviderCatalogEntry
	// goverter:context ingest
	ProviderCatalogToResources(source []providercatalog.Entry, ingest origin.Origin) []siteapi.SiteProviderCatalogEntry

	// goverter:map ProviderID ProviderID | providerIDOut
	// goverter:map Totals.ConnectionCount ConnectionCount
	// goverter:map Totals.EnabledCount EnabledCount
	// goverter:map Totals.AttentionCount AttentionCount
	// goverter:map Totals.NeedsSetupCount NeedsSetupCount
	// goverter:map Totals.Disabled Disabled
	// goverter:map Totals.LastActivityAt LastActivityAt
	DataSourceToResource(source datasources.Summary) siteapi.SiteDataSourceSummary
	// goverter:map ConnectionID ConnectionID | EntityID
	ConnectionActivityToResource(source connections.ConnectionActivity) siteapi.SiteConnectionActivity
	DataSourcesToResources(source []datasources.Summary) []siteapi.SiteDataSourceSummary

	// The Integration's View: the row by name, and beside it what the integrations module built
	// (the Inbound adapter, the hook URL and the Provider limit). The config is a oneOf,
	// which integrationConfig wraps.
	// goverter:autoMap Row
	// goverter:map ProviderID Provider
	// goverter:map Config | integrationConfig
	// goverter:map Inbound | inboundResource
	// goverter:map LastDeliveryNoticeAt | nilTimestamp
	// goverter:map ConnectionHold | connectionHold
	// goverter:map SenderHold | connectionHold
	// goverter:map PerSecond ThroughputPerSecond
	// goverter:context canManage
	// goverter:map . EditableSettings | editableSenderSettings
	// goverter:map . AttachmentSettings | senderAttachmentSettings
	IntegrationToResource(source integrations.View, canManage bool) (siteapi.SiteIntegrationResource, error)
	// goverter:context canManage
	IntegrationsToResources(source []integrations.View, canManage bool) ([]siteapi.SiteIntegrationResource, error)
	// goverter:enum:transform value
	EntryPolicyToResource(source entrypolicy.Policy) siteapi.EntryPolicy
	// goverter:enum:transform value
	DateRecurrenceToResource(source localcalendar.Recurrence) siteapi.DateRecurrence
	// A date Trigger and a Wait until on a date show the same occurrence of a date (ADR 0126).
	// goverter:map . Kind | dateTriggerKind
	DateTriggerToResource(source datetrigger.Date) siteapi.DateTrigger
	// goverter:map . Form | waitUntilDateForm
	WaitUntilDateToResource(source datetrigger.Date) siteapi.WaitUntilDate
	OptionPageToResource(source providercatalog.OptionsPage) siteapi.ConnectionOptionsPage
	OptionToResource(source providercatalog.ResourceOption) siteapi.ConnectionOption

	// goverter:map Sent24h SentLast24h
	ProviderLimitToStatus(source providerlimit.Status) siteapi.ProviderLimitStatus
	// goverter:map Sent24h SentLast24h
	SendCapToResource(source providerlimit.SendCapStatus) siteapi.SendCap
	// The Send cap that applies (outboundmessages.Module.SendCapStatus), null when none does.
	SendCapStatusToResource(source *providerlimit.SendCapStatus) siteapi.NilSendCap
	PasskeyToResource(source *ent.Passkey) siteapi.SitePasskey
	PasskeysToResources(source []*ent.Passkey) []siteapi.SitePasskey
	// A Linked identity's display name is the provider registry's (ADR 0048), not a column.
	// goverter:map Provider DisplayName | providerDisplayName
	IdentityToResource(source *ent.UserIdentity) siteapi.SiteLinkedIdentity
	IdentitiesToResources(source []*ent.UserIdentity) []siteapi.SiteLinkedIdentity
	// goverter:map ContactID ContactID | nilEntityID
	SuppressionToResource(source *ent.Suppression) siteapi.SiteSuppressionResource
	SuppressionsToResources(source []*ent.Suppression) []siteapi.SiteSuppressionResource
	ContactMergePreview(source contactmerge.Preview) siteapi.SiteContactMergePreview

	// A Privacy request lookup (ADR 0141): its counts, and the refusals that stand for the address,
	// which carry no Destination, so a phone number looked up is never in the answer.
	// goverter:map OptOuts StandingOptOuts
	HoldingsToResource(source contacterasure.Holdings) siteapi.SiteContactHoldings
	// goverter:enum:transform value
	HoldingsAddressKindToResource(source contacterasure.AddressKind) siteapi.SiteHoldingsAddressKind
	// goverter:map . SendingSource | unsubscribeSendingSource
	// goverter:map Edges.Automation AutomationName | heldAutomationName
	// goverter:map Edges.Topic TopicName | heldTopicName
	// goverter:map CreatedAt OptedOutAt
	HeldOptOutToResource(source *ent.Unsubscribe) siteapi.SiteHeldOptOut
	// goverter:map CreatedAt SuppressedAt
	HeldSuppressionToResource(source *ent.Suppression) siteapi.SiteHeldSuppression
	HeldTrackingRefusalToResource(source *ent.EngagementTrackingConsent) siteapi.SiteHeldTrackingRefusal
	// goverter:enum:transform value
	ChannelStateChannelToResource(source channels.Channel) siteapi.ChannelStateChannel
	ConditionTestsToResource(source condition.Tests) siteapi.CustomFieldConditionTests
	// goverter:enum:transform value
	TextOperatorToResource(source conditiontree.TextOperator) siteapi.TextOperator
	// goverter:enum:transform value
	MessageEngagementToResource(source conditiontree.Engagement) siteapi.MessageEngagement
	// goverter:enum:transform value
	NumberOperatorToResource(source conditiontree.NumberOperator) siteapi.NumberOperator
	// goverter:enum:transform value
	MomentOperatorToResource(source conditiontree.MomentOperator) siteapi.MomentOperator
	// goverter:enum:transform value
	PresenceOperatorToResource(source conditiontree.PresenceOperator) siteapi.PresenceOperator
	// goverter:map Type ConditionTests | customFieldConditionTests
	CustomFieldToResource(source *ent.CustomField) siteapi.SiteCustomFieldResource

	// A CSV import (ADR 0138): its row, the mapping it reads its file by (the saved one or the
	// proposal) with its "only add new" choice, what its run wrote and its report's rows.
	// goverter:autoMap Import
	// goverter:map Import.RowCount Rows
	// goverter:map . Mapping | contactImportMapping
	// goverter:map Import Counts
	// goverter:map Import.StartedAt StartedAt
	// goverter:map Import.EndedAt EndedAt
	// goverter:map Import.CancelRequestedAt CancelRequestedAt
	// goverter:map . EmailVerifiedAnsweredBy | contactImportAnsweredBy
	ContactImportToResource(source contactimports.View) siteapi.SiteContactImport
	ContactImportCounts(source *ent.ContactImport) siteapi.ContactImportCounts
	// goverter:enum:transform value
	ContactImportState(source csvimport.ProgressState) siteapi.ContactImportProgressState
	// goverter:enum:transform value
	ContactImportDelimiter(source csvimport.Delimiter) siteapi.ContactImportDelimiter
	// goverter:enum:transform value
	ContactImportDateFormat(source csvimport.DateFormat) siteapi.ContactImportDateFormat
	// goverter:enum:transform value
	ContactImportDecimalSeparator(source csvimport.DecimalSeparator) siteapi.ContactImportDecimalSeparator
	ImageToResource(source *ent.Image) siteapi.SiteImage
	// goverter:enum:transform value
	ImageType(source imagetype.Type) siteapi.ImageType
	// goverter:enum:transform value
	ContactImportIssueReason(source csvimport.Reason) siteapi.ContactImportIssueReason
	// goverter:enum:transform value
	ContactImportRefusal(source csvimport.Refusal) siteapi.ContactImportRefusal
	// goverter:enum:transform value
	ContactImportRefusalChannel(source channels.Channel) siteapi.ContactImportRefusalChannel
	// A consent or tracking column is never of Telegram (the save refuses it).
	// goverter:enum:transform value
	// goverter:enum:map Telegram @panic
	ContactImportConsentChannel(source channels.Channel) siteapi.ContactImportConsentChannel
	// A preview carries only what the address check says of a row (ADR 0117, ADR 0238): the consent
	// and the two-Contacts warnings are the run's.
	// goverter:enum:transform value
	// goverter:enum:map WarningConsentTimeInFuture @panic
	// goverter:enum:map WarningEmailNotVerified @panic
	// goverter:enum:map WarningKeysNameTwoContacts @panic
	// goverter:enum:map WarningPhoneConsentNotCarried @panic
	ContactImportWarning(source contacts.Warning) siteapi.ContactImportWarning
	ContactImportPreviewToResource(source contactimports.Preview) siteapi.SiteContactImportPreview
	// goverter:map Refusal | contactImportRefusal
	// goverter:map SuggestedEmail | contactImportSuggestedEmail
	ContactImportPreviewRowToResource(source contactimports.PreviewRow) siteapi.ContactImportPreviewRow
	ContactImportIssueToResource(source csvimport.Issue) siteapi.ContactImportIssue
	// A link to download a file (downloadlinks): its path, which the handler builds, and its expiry.
	// goverter:map . URL | contactImportReportURL
	ContactImportReportLink(source contactimports.ReportLink) siteapi.DownloadLink
	CustomFieldsToResources(source []*ent.CustomField) []siteapi.SiteCustomFieldResource
	StartLinkToResource(source integrations.StartLink) siteapi.TelegramStartLinkResource
	WhatsAppStartLinkToResource(source integrations.StartLink) siteapi.WhatsAppStartLinkResource
	// goverter:map . URL | contactCsvExportURL
	ContactCsvExportLink(source contactsexport.Link) *siteapi.SiteContactCsvExportLink
	BindingToResource(source integrations.Chat) siteapi.SiteBindingResource
	BindingsToResources(source []integrations.Chat) []siteapi.SiteBindingResource
	SmsConsentToResource(source confirmations.ContactSMS) siteapi.SMSConsent
	// The Engagement tracking consent of a Destination (ADR 0120), and what an observation did.
	// goverter:map Captured CapturedGrant
	EngagementTrackingConsentToResource(source engagementtracking.Consent) siteapi.EngagementTrackingConsent
	EngagementTrackingRecordedToResource(source engagementtracking.Recorded) siteapi.EngagementTrackingObservationResult
	// A Contact's consent on every Channel it has a Destination on (ADR 0141, ADR 0213).
	// goverter:map Consent.Channels Channels
	// goverter:map EmailVerifiedThrough | nilConsentConnection
	ContactConsentToResource(source consentview.View) siteapi.ContactConsent
	ConsentAutomationToResource(source *ent.Automation) siteapi.ConsentAutomation
	ConsentBroadcastToResource(source *ent.Broadcast) siteapi.ConsentBroadcast
	ConsentTopicToResource(source *ent.Topic) siteapi.ConsentTopic
	ConsentConnectionToResource(source *ent.Connection) siteapi.ConsentConnection
	ChannelConsentToResource(source contactconsent.Channel) siteapi.ChannelConsent
	// goverter:map At ConfirmedAt
	DestinationConfirmationToResource(source eligibility.ConfirmationFact) siteapi.DestinationConfirmation
	// goverter:map At SuppressedAt
	DestinationSuppressionToResource(source eligibility.SuppressionFact) siteapi.DestinationSuppression
	// goverter:map Source SendingSource | sourceToResource
	// goverter:map At OptedOutAt
	StandingOptOutToResource(source contactconsent.OptOut) siteapi.StandingOptOut
	OptOutMessageToResource(source contactconsent.Message) siteapi.OptOutMessage
	// A Destination's Consent history (ADR 0141), past Destinations included.
	DestinationConsentHistoryToResource(source contactconsent.DestinationHistory) siteapi.DestinationConsentHistory
	// goverter:map EvidenceSource Source
	// goverter:map ReturnVia | nilConsentReturnVia
	// goverter:map LiftedRefusal | github.com/getsphericon/sphericon/gen/site:NewNilBoolFromPtr
	ConsentHistoryEntryToResource(source contactconsent.HistoryEntry) siteapi.ConsentHistoryEntry
	// goverter:enum:transform value
	ConsentHistoryKindToResource(source contactconsent.HistoryKind) siteapi.ConsentHistoryKind
	// goverter:enum:transform value
	EngagementTrackingChannelToResource(source channels.Channel) siteapi.EngagementTrackingChannel
	// goverter:enum:transform value
	EngagementTrackingReadingToResource(source engagementtracking.Reading) siteapi.EngagementTrackingReading
	// goverter:enum:transform value
	EngagementTrackingProvenanceToResource(source provenance.Tracking) siteapi.EngagementTrackingProvenance
	// goverter:enum:transform value
	EngagementTrackingDecisionToResource(source engagementtracking.Decision) siteapi.EngagementTrackingDecision
	// goverter:enum:transform value
	EngagementTrackingOutcomeToResource(source engagementtracking.Outcome) siteapi.EngagementTrackingOutcome
	OutsideWindowToResource(source broadcasts.OutsideWindow) siteapi.SiteSendingWindowForecast
	SmsLengthLimitToResource(source sms.Limit) siteapi.SiteSMSLengthLimit
	SmsOptOutToResource(source *confirmations.SMSOptOut) siteapi.SMSOptOut
	// goverter:enum:transform value
	EmailVerifiedViaToResource(source emailverifiedvia.Via) siteapi.EmailVerifiedVia
	// goverter:enum:transform value
	OptOutViaToResource(source unsubscribevia.Via) siteapi.OptOutVia
	// goverter:map CreatedAt ConfirmedAt
	SmsConfirmationToResource(source *ent.Confirmation) siteapi.SMSConfirmation
	// goverter:enum:transform value
	ConfirmationProvenanceToResource(source provenance.Confirmation) siteapi.ConfirmationProvenance
	TagToResource(source *ent.Tag) siteapi.SiteTagResource
	TagsToResources(source []*ent.Tag) []siteapi.SiteTagResource

	// A Message is the delivery record of one send: its delivery state folds in what the provider reported.
	// goverter:map ClaimedAt CreatedAt
	// goverter:map TemplateID TemplateID | nilEntityID
	// goverter:map . DeliveryState | messageDeliveryState
	// goverter:map ContactID ContactID | nilEntityID
	// goverter:map BroadcastID BroadcastID | nilEntityID
	// goverter:map AutomationID AutomationID | nilEntityID
	// goverter:map Subject Subject | github.com/getsphericon/sphericon/gen/site:NewNilStringFromPtr
	// goverter:map Failure Error | messageFailure
	// goverter:map Destination Destination | omitEmpty
	MessageToResource(source *ent.OutboundMessage) siteapi.SiteMessageResource
	// goverter:enum:transform value
	DeliveryStateToResource(source outboundmessages.DeliveryState) siteapi.MessageDeliveryState
	// goverter:enum:transform value
	MessageKindToResource(source messagekind.Kind) siteapi.MessageKind

	// A Captured message names its From as the contract does, and the nullable parts as null.
	// goverter:map FromEmail From
	// goverter:map OutboundMessageID OutboundMessageID | nilEntityID
	// goverter:map FromName FromName | github.com/getsphericon/sphericon/gen/site:NewNilStringFromPtr
	// goverter:map . SendingSource | capturedMessageSendingSource
	CapturedMessageToResource(source *ent.CapturedMessage) siteapi.SiteCapturedMessageResource
	// The list leaves the content out.
	// goverter:map FromEmail From
	// goverter:map OutboundMessageID OutboundMessageID | nilEntityID
	// goverter:map FromName FromName | github.com/getsphericon/sphericon/gen/site:NewNilStringFromPtr
	// goverter:map . SendingSource | capturedMessageSendingSource
	CapturedMessageToSummary(source *ent.CapturedMessage) siteapi.SiteCapturedMessageSummary
	CapturedMessagesToSummaries(source []*ent.CapturedMessage) []siteapi.SiteCapturedMessageSummary

	// The member's identity comes from the loaded User edge.
	// goverter:autoMap Membership
	// goverter:map Membership.Edges.User.Email Email
	// goverter:map Membership.Edges.User.Name Name
	MemberToResource(source teammembers.Member) siteapi.SiteMembershipResource
	MembersToResources(source []teammembers.Member) []siteapi.SiteMembershipResource

	// A pending Invitation as the Workspace whose team lists it sees it: the Role it gives there.
	// goverter:useZeroValueOnPointerInconsistency
	// goverter:autoMap Invitation
	// goverter:map Invitation InvitedByEmail | inviterEmail
	// goverter:map Invitation.Email Email | pendingEmail
	// goverter:map Invitation ByOrganization | sentByOrganization
	// goverter:map Role Role
	InvitationToResource(source invitations.WorkspaceInvitation) siteapi.SiteInvitationResource
	InvitationsToResources(source []invitations.WorkspaceInvitation) []siteapi.SiteInvitationResource
	// What the public accept page shows of a pending invite: each Workspace it joins, with the Role
	// there.
	// goverter:map Edges.Places Workspaces
	// goverter:map Email | pendingEmail
	// goverter:map Edges.Organization BillingOrganizationName | billingOrganizationName
	InvitationToLookupResult(source *ent.Invitation) *siteapi.SiteInvitationLookupResult
	// goverter:useZeroValueOnPointerInconsistency
	// goverter:map Edges.Workspace.Name Name
	InvitationLookupWorkspaceToResource(source *ent.InvitationWorkspace) siteapi.SiteInvitationLookupWorkspace
	// An Invitation made from the Organization, with its one-time accept link.
	// goverter:useZeroValueOnPointerInconsistency
	// goverter:autoMap Invitation
	// goverter:map Invitation.Email Email | pendingEmail
	// goverter:map URL InviteURL
	OrganizationInvitationIssuedToResource(source OrganizationInvitationIssued) siteapi.SiteIssuedOrganizationInvitation
	// goverter:map Invitation Invitation | nilOrganizationInvitationIssued
	OrganizationBillingMemberInvitedToResponse(source OrganizationBillingMemberInvited) siteapi.SiteCreateOrganizationBillingMemberResponse
	// goverter:map Issued Invitations
	OrganizationInvitationsIssuedToResponse(source OrganizationInvitationsIssued) siteapi.SiteCreateOrganizationInvitationsResponse
	// goverter:map WorkspaceID WorkspaceID | EntityID
	OrganizationInvitationSkippedToResource(source invitations.OrganizationSkipped) siteapi.SiteSkippedOrganizationInvitation

	// The live version and the draft are the edges the rules module loads (ADR 0065). The Trigger
	// events, Condition and Actions are the version an edit starts from: the draft, else the live
	// version.
	// goverter:map LiveVersion Live | ruleVersionOrNull
	// goverter:map DraftVersion Draft | ruleVersionOrNull
	// goverter:map . TriggerEvents | ruleEditedTriggerEvents
	// goverter:map . Condition | ruleEditedCondition
	// goverter:map . Actions | ruleEditedActions
	// Only the list reads when a Rule last fired (RuleListedToResource).
	// goverter:map LastFiredAt | noLastFired
	// goverter:map . PublicationDecision | rulePublicationDecision
	RuleToResource(source *ent.Rule) (siteapi.SiteRuleResource, error)
	// A Rule of the list, with when it last fired.
	// goverter:autoMap Rule
	// goverter:map Rule.LiveVersion Live | ruleVersionOrNull
	// goverter:map Rule.DraftVersion Draft | ruleVersionOrNull
	// goverter:map Rule TriggerEvents | ruleEditedTriggerEvents
	// goverter:map Rule Condition | ruleEditedCondition
	// goverter:map Rule Actions | ruleEditedActions
	// goverter:map LastFiredAt | nilTimestamp
	// goverter:map Rule PublicationDecision | rulePublicationDecision
	RuleListedToResource(source rules.Listed) (siteapi.SiteRuleResource, error)
	RulesToResources(source []*ent.Rule) ([]siteapi.SiteRuleResource, error)

	// The contract numbers a version; its Trigger events are the rows of its `triggers` edge,
	// loaded with it, and the stored actions JSON is decoded into the typed Actions.
	// goverter:map Version Number
	// goverter:map . TriggerEvents | ruleTriggerEvents
	RuleVersionToResource(source *ent.RuleVersion) (siteapi.SiteRuleVersion, error)

	// The store names the Event's source id; the contract says whose it is.
	// goverter:map SourceID EventSourceID
	RuleFiringToResource(source *ent.RuleFiring) siteapi.RuleFiringResource
	RuleFiringsToResources(source []*ent.RuleFiring) []siteapi.RuleFiringResource

	RuleDryRunToResource(source rules.DryRun) siteapi.RuleDryRunResource

	// goverter:map . Failure | enrollmentFailure
	// goverter:map Occurrence | enrollmentOccurrence
	// goverter:map . Awaited | enrollmentAwaited
	// goverter:map . HTTP | enrollmentHTTP
	// goverter:map . Timeline | enrollmentTimeline
	EnrollmentToResource(source *ent.AutomationRun) siteapi.EnrollmentResource
	// goverter:map HTTPStatus HTTPStatus | github.com/getsphericon/sphericon/gen/site:NewOptInt32FromPtr
	// goverter:map BranchOutcomes | timelineBranchOutcomes
	// goverter:map WentOn | optWentOn
	// goverter:map Outcome | optStepOutcome
	// goverter:map MessageState | optStepMessageState
	// goverter:map SkipReason | optStepSkipReason
	// goverter:map HTTPFailure HTTPFailure | optHTTPFailure
	// goverter:map EntryVerdict | optEntryVerdict
	// goverter:map RecipientIDs RecipientIds
	// goverter:map FieldValue | keptBody
	// goverter:map Failure Failure | stepFailure
	TimelineStepToResource(source automations.TimelineStep) siteapi.EnrollmentTimelineStep
	TimelineStepsToResources(source []automations.TimelineStep) []siteapi.EnrollmentTimelineStep
	PathPreviewToResource(source automations.PathPreviewResult) siteapi.PathPreviewResult
	PreviewStepsToResources(source []automations.PathPreviewStep) []siteapi.PathPreviewStep
	// goverter:map RecipientIDs RecipientIds
	// goverter:map FieldValue | keptBody
	// goverter:map BranchOutcomes | previewBranchOutcomes
	// goverter:map Send | previewSend
	// goverter:map EffectReason | optStepSkipReason
	// goverter:map WentOn | optWentOn
	// goverter:map EntryVerdict | optEntryVerdict
	PreviewStepToResource(source automations.PathPreviewStep) siteapi.PathPreviewStep
	// goverter:enum:transform value
	// goverter:enum:map SkipMissed @panic
	// goverter:enum:map SkipSendLocked @panic
	StepSkipReasonToResource(source automationstep.SkipReason) siteapi.StepSkipReason
	// goverter:enum:transform value
	AutomationStepKindToResource(source automationstep.Kind) siteapi.AutomationStepKind
	// goverter:enum:transform value
	WaitUntilWentOnToResource(source automationstep.WentOn) siteapi.WaitUntilWentOn
	// goverter:enum:transform value
	ConditionTruthToResource(source conditiontree.Truth) siteapi.ConditionTruth
	// goverter:enum:transform value
	EntryVerdictToResource(source automations.EntryVerdict) siteapi.EntryVerdict
	// goverter:enum:transform value
	StepOutcomeToResource(source automationstep.Outcome) siteapi.StepOutcome
	// goverter:enum:transform value
	StepMessageStateToResource(source deliverystate.State) siteapi.StepMessageState
	// goverter:map SkippedReason | optSkippedReason
	// goverter:map HoldReason | optHoldReason
	// goverter:map DeferralCause | optDeferralCause
	// goverter:map . RenderError | previewRenderError
	// goverter:map WhatsApp Whatsapp | previewWhatsApp
	PreviewSendToResource(source outboundmessages.PreviewSend) siteapi.PathPreviewSend
	// goverter:autoMap WhatsAppPreview
	PreviewWhatsAppToResource(source outboundmessages.PreviewWhatsAppMessage) siteapi.PathPreviewWhatsApp
	// goverter:enum:transform value
	PreviewVerdictToResource(source outboundmessages.PreviewVerdict) siteapi.PreviewSendVerdict
	PreviewMessageButtonToResource(source messaging.TelegramButton) siteapi.PreviewMessageButton
	// goverter:map Properties | awaitedProperties
	KeptEventToResource(source automations.KeptEvent) siteapi.KeptEvent
	KeptEventsToResources(source []automations.KeptEvent) []siteapi.KeptEvent
	// goverter:map Body | keptBody
	// goverter:map Dropped | keptDropped
	KeptResponseToResource(source automations.KeptResponse) siteapi.KeptResponse
	KeptResponsesToResources(source []automations.KeptResponse) []siteapi.KeptResponse
	// goverter:enum:transform value
	BodyDroppedToResource(source automationstep.BodyDropped) siteapi.HTTPBodyDropped
	// The store names the triggering Event's source id; the contract says whose it is.
	// goverter:map SourceID EventSourceID
	SkippedEntryToResource(source *ent.AutomationSkippedEntry) siteapi.SkippedEntryResource
	// The Enrollment is read with its Automation loaded (`WithAutomation`).
	// goverter:map Edges.Automation.Name AutomationName
	ContactEnrollmentToResource(source *ent.AutomationRun) siteapi.SiteContactEnrollment
	ContactSegmentToResource(source *ent.Segment) siteapi.SiteContactSegment
	EnrollmentsToResources(source []*ent.AutomationRun) []siteapi.EnrollmentResource

	// The deletion window: the date the Workspace's data will be erased, and whether the caller is
	// its only Owner (read from the Memberships).
	// goverter:autoMap Workspace
	// goverter:map Workspace.DiscardedAt EraseAt | eraseAt
	DeletedWorkspaceToResource(source memberships.DeletedWorkspace) siteapi.SiteDeletedWorkspaceResource
	DeletedWorkspacesToResources(source []memberships.DeletedWorkspace) []siteapi.SiteDeletedWorkspaceResource
	// goverter:map DomainJoinEnabled Enabled
	// goverter:map DomainJoinNotify NotifyMe
	DomainJoinToResource(source *ent.Workspace) *siteapi.SiteDomainJoinResource
	// Where a User who just proved the address lands, no Workspace included.
	// goverter:map WorkspaceID LandingWorkspaceID | nilEntityID
	VerifyEmailResultToResource(source VerifyEmailLanding) siteapi.SiteVerifyEmailResult

	FirstOrganizationToResource(source signup.NamingOffer) siteapi.SiteFirstOrganizationResource
	// goverter:map ID WorkspaceID
	FirstWorkspaceToResource(source *ent.Workspace) siteapi.SiteFirstWorkspaceResult

	// goverter:map NameRequired OrganizationNameRequired
	// goverter:map Name OrganizationName
	NewWorkspaceToResource(source organizations.CreationOffer) siteapi.SiteNewWorkspaceResource

	// goverter:autoMap Workspace
	// goverter:map Workspace.DiscardedAt EraseAt | nilEraseAt
	OrganizationWorkspaceToResource(source organizations.Workspace) siteapi.SiteOrganizationWorkspaceResource
	OrganizationWorkspacesToResources(source []organizations.Workspace) []siteapi.SiteOrganizationWorkspaceResource
	// goverter:autoMap Edges.User
	// goverter:map Edges.User.ID UserID
	OrganizationWorkspaceOwnerToResource(source *ent.Membership) siteapi.SiteOrganizationWorkspaceOwner

	// What a deletion of an Organization would meet.
	// goverter:map Live LiveWorkspaces
	// goverter:map Deleted DeletedWorkspaces
	OrganizationDeletionToResource(source organizationdeletion.Standing) siteapi.SiteOrganizationDeletion
	OrganizationDeletionWorkspaceToResource(source *ent.Workspace) siteapi.SiteOrganizationDeletionWorkspace
	// goverter:map ActionURL ActionURL | nilHoldActionURL
	OrganizationDeletionBlockToResource(source *ent.OrganizationDeletionBlock) siteapi.SiteOrganizationDeletionBlock

	// goverter:map CreatedAt Since
	OrganizationHoldToResource(source *ent.OrganizationHold) siteapi.SiteOrganizationHold
	OrganizationHoldsToResources(source []*ent.OrganizationHold) []siteapi.SiteOrganizationHold
	// goverter:map CreatedAt Since
	HoldToResource(source *ent.Hold) siteapi.SiteWorkspaceHold
	HoldsToResources(source []*ent.Hold) []siteapi.SiteWorkspaceHold

	// goverter:map . Record | joinDomainRecord
	// goverter:map . Verified | joinDomainVerified
	JoinDomainToResource(source *ent.JoinDomain) siteapi.SiteJoinDomainResource
	JoinDomainsToResources(source []*ent.JoinDomain) []siteapi.SiteJoinDomainResource

	// The View carries the row, the DNS records its owner publishes and the envelopes its checks
	// read. The private key is never exposed.
	// goverter:autoMap Domain
	// goverter:map Domain.Domain Domain
	// goverter:map Records.DKIM DkimRecord
	// goverter:map Records.DMARC DmarcRecord
	// goverter:map Domain Verified | sendingDomainVerified
	// goverter:map Domain.DefaultReplyTo DefaultReplyTo | nilAddress
	SendingDomainToResource(source sendingdomains.View) siteapi.SendingDomainResource
	// goverter:autoMap View
	// goverter:autoMap View.Domain
	// goverter:map View.Domain.Domain Domain
	// goverter:map View.Records.DKIM DkimRecord
	// goverter:map View.Records.DMARC DmarcRecord
	// goverter:map View.Domain Verified | sendingDomainVerified
	// goverter:map View.Domain.DefaultReplyTo DefaultReplyTo | nilAddress
	SendingDomainToDetail(source sendingdomains.Detail) siteapi.SiteSendingDomainDetail
	SendingDomainEnvelopesToResource(source []sendingdomains.Envelope) []siteapi.SendingDomainEnvelope
	MailFromRecordsToResource(source []sendingdomains.MailFromRecord) []siteapi.MailFromRecord
	// goverter:map Found | github.com/getsphericon/sphericon/gen/site:NewNilBoolFromPtr
	MailFromRecordToResource(source sendingdomains.MailFromRecord) siteapi.MailFromRecord
	// goverter:map MailFrom | envelopeMailFrom
	// goverter:map PermissionNeeded | envelopePermission
	// goverter:map CheckedAt | envelopeCheckedAt
	SendingDomainEnvelopeToResource(source sendingdomains.Envelope) siteapi.SendingDomainEnvelope
	// goverter:map OnMXFailure OnMxFailure
	SendingDomainMailFromToResource(source messaging.MailFrom) siteapi.SendingDomainMailFrom
	// goverter:map . Type | dnsRecordType
	DnsRecordToResource(source sendingdomains.Record) siteapi.DNSRecord

	// goverter:map PreviousKey | optEventSourcePreviousKey
	EventSourceToResource(source eventsources.InputView) siteapi.SiteEventSourceResource
	EventSourcesToResources(source []eventsources.InputView) []siteapi.SiteEventSourceResource
	// goverter:enum:transform value
	EventSourceInputStateToResource(source eventsources.InputState) siteapi.SiteEventSourceInputState
	EventSourcePreviousKeyToResource(source eventsources.PreviousKey) siteapi.SiteEventSourcePreviousKey
	EventSourceKeysToResources(source []eventsources.KeyView) []siteapi.SiteEventSourceKeyResource
	// goverter:map ExpiresAt | nilTimestamp
	// goverter:map LastUsedAt | nilTimestamp
	EventSourceKeyToResource(source eventsources.KeyView) siteapi.SiteEventSourceKeyResource

	// The View carries the row and the records the module builds for it.
	// goverter:autoMap Domain
	// goverter:map Domain.CheckedAt LastCheckedAt
	TrackingDomainToResource(source trackingdomains.View) siteapi.TrackingDomainResource
	TrackingDomainsToResources(source []trackingdomains.View) []siteapi.TrackingDomainResource
	// goverter:map . Type | cnameRecordType
	CnameRecordToResource(source trackingdomains.Record) siteapi.CnameRecord
	// goverter:map . Type | ownershipRecordType
	OwnershipRecordToResource(source trackingdomains.OwnershipRecord) siteapi.DNSRecord

	// A Workspace that has not saved a Brand kit has no row to convert, so the mapper
	// takes the module's Kit.
	// goverter:map . UpdatedAt | brandKitUpdatedAt
	// goverter:map . Footer | brandKitFooter
	// goverter:map . DefaultFooter | brandKitDefaultFooter
	BrandKitToResource(source brandkits.Kit) siteapi.BrandKitResource

	// The Brand kit a public page is in (the confirmation page, ADR 0013), as it stands.
	PublicBrandToResource(source brandkits.Kit) siteapi.SitePublicBrand
	ConfirmationPageToResource(source confirmationrequests.Page) siteapi.SiteConfirmationPage
	// goverter:map Channel | preferenceChannel
	// goverter:map Destination | preferenceDestination
	// goverter:map FirstAction | preferenceFirstAction
	// goverter:map ChannelStop | preferenceStop
	// goverter:map Grant Widening
	// goverter:map WideningReason | preferenceReason
	// goverter:map Tracking | preferenceTracking
	PreferencePageToResource(source unsubscriberecording.PreferenceView) siteapi.SitePreferencePage
	// goverter:map Source | sourceToResource
	// goverter:map PublicName | github.com/getsphericon/sphericon/gen/site:NewOptStringFromPtr
	// goverter:map Widening | preferenceWidening
	PreferenceSourceToResource(source unsubscriberecording.PreferenceSource) siteapi.SitePreferenceSource
	PreferenceTopicToResource(source unsubscriberecording.PreferenceTopic) siteapi.SitePreferenceTopic
	// goverter:map GrantReason | preferenceReason
	PreferenceTrackingToResource(source unsubscriberecording.PreferenceTracking) siteapi.SitePreferenceTracking
	// goverter:enum:transform value
	PreferenceSourceStateToResource(source unsubscriberecording.SourceState) siteapi.SitePreferenceSourceState
	// goverter:enum:transform value
	PreferenceChannelStopToResource(source unsubscriberecording.ChannelStop) siteapi.SitePreferenceChannelStop
	// goverter:enum:transform value
	PreferenceWideningToResource(source unsubscriberecording.Widening) siteapi.SitePreferenceWidening
	// goverter:enum:transform value
	PreferenceWideningReasonToResource(source unsubscriberecording.WideningReason) siteapi.SitePreferenceWideningReason
	// goverter:enum:transform value
	PreferenceGrantToResource(source unsubscriberecording.Grant) siteapi.SitePreferenceGrant
	MaskedDestinationToResource(source unsubscriberecording.MaskedDestination) siteapi.SiteMaskedDestination

	// An action is mapped value by value: one the contract does not declare fails the generation.
	// goverter:enum:transform value
	AuditAction(source auditaction.Action) siteapi.AuditAction

	// goverter:map . Actor
	// goverter:map . Target
	// goverter:map Diff Diff | auditDiff
	AuditEntryToResource(source auditlog.View) siteapi.AuditEntryResource
	AuditEntriesToResources(source []auditlog.View) []siteapi.AuditEntryResource
	// An entry's actor and target are columns of the entry, nested in the contract.
	// goverter:map ActorKind Kind
	// goverter:map ActorID ID
	// goverter:map ActorName Name
	AuditActorToResource(source auditlog.View) siteapi.AuditActor
	AuditCredentialToResource(source auditlog.Credential) siteapi.AuditCredential

	// An entry of the Organization audit log has an actor and no target.
	// goverter:map Diff Diff | auditDiff
	OrganizationAuditEntryToResource(source auditlog.OrganizationView) siteapi.SiteOrganizationAuditEntry
	OrganizationAuditEntriesToResources(source []auditlog.OrganizationView) []siteapi.SiteOrganizationAuditEntry
	OrganizationAuditFacetsToResource(source auditlog.OrganizationFacets) siteapi.SiteOrganizationAuditFacets

	// The review of a Broadcast (ADR 0132): the revision it was read on, its unapproved authors, its
	// Segment's last author and the hosts its message reaches.
	// goverter:map SegmentAuthor | optAuthor
	// goverter:map SegmentVersion | optVersionNumber
	// goverter:map Recipients | optInt32
	// goverter:map Refusals | reviewRefusals
	BroadcastReviewToResource(source broadcasts.Review) siteapi.SiteBroadcastReview
	// The warnings a review lists (ADR 0272): each with its code, message and the figures behind it,
	// and for a Content check the lint finding.
	// goverter:map Finding | optLintFinding
	ReviewWarningToResource(source broadcasts.Warning) siteapi.ReviewWarning
	// goverter:enum:transform value
	ReviewWarningCodeToResource(source broadcasts.WarningCode) siteapi.ReviewWarningCode
	// goverter:map Recipients | optInt32
	// goverter:map PerDay | optInt32
	// goverter:map FinishesAt | optTimestamp
	// goverter:map SendingDomain | optNonEmpty
	// goverter:map BusiestDay | optInt32
	// goverter:map SmallAudience | optInt32
	ReviewWarningFiguresToResource(source broadcasts.WarningFigures) siteapi.ReviewWarningFigures
	// An author's User, token and client are columns of its row, nested in the contract, each only
	// when the author has one.
	// goverter:map Author.Kind Kind
	// goverter:map . User | authorUser
	// goverter:map . Token | authorToken
	// goverter:map . Client | authorClient
	AuthorToResource(source ent.AuthorRecord) siteapi.Author
	AuthorsToResources(source []ent.AuthorRecord) []siteapi.Author
	// goverter:map UserID ID | optEntityID
	// goverter:map UserName Name
	AuthorUserToResource(source ent.Author) siteapi.AuthorUser
	// goverter:map TokenID ID | optEntityID
	// goverter:map TokenName Name
	AuthorTokenToResource(source ent.Author) siteapi.AuthorToken
	// goverter:map ClientName Name
	// goverter:map ClientHost Host | omitEmpty
	AuthorClientToResource(source ent.Author) siteapi.AuthorClient
	// goverter:enum:transform value
	TemplatePurposeToResource(source templatepurpose.Purpose) siteapi.TemplatePurpose
	// goverter:enum:transform value
	AuthorKindToResource(source authorkind.Kind) siteapi.AuthorKind
	// The review of an Automation's draft (ADR 0132): the revision it was read on, its unapproved
	// authors and the hosts the version would reach.
	// goverter:autoMap Review
	AutomationDraftReviewToResource(source automations.Review) siteapi.SiteAutomationDraftReview
	// The review of a Rule's draft (ADR 0132), as an Automation's.
	RuleDraftReviewToResource(source rules.Review) siteapi.SiteRuleDraftReview
	// goverter:autoMap Review
	OnsiteFormReviewToResource(source onsiteforms.Review) siteapi.SiteOnsiteFormReview
	OnsiteFormAfterSubmitToResource(source onsiteforms.AfterSubmit) siteapi.SiteOnsiteFormAfterSubmit
	// A reviewed host's name and URL are fields of its contenthosts.Host, each only when it has one.
	// goverter:map Host.Host Host | optNonEmpty
	// goverter:map Host.URL URL | optNonEmpty
	// goverter:map Host.Uses Uses
	ReviewHostToResource(source knownhosts.Reviewed) siteapi.ReviewHost
	// goverter:enum:transform value
	HostUseToResource(source contenthosts.Use) siteapi.HostUse
	// goverter:map TargetType Type
	// goverter:map TargetID ID
	// goverter:map TargetName Name
	AuditTargetToResource(source auditlog.View) siteapi.AuditTarget
	AuditFacetsToResource(source auditlog.Facets) siteapi.SiteAuditFacets
	AuditFacetActorToResource(source auditlog.Actor) siteapi.AuditActor

	// The signing secret is decrypted by the webhooks module, which the mapper cannot see:
	// the handler attaches it. The failure state is derived from the failure columns, and an
	// endpoint with no event filter shows an empty list, never null.
	// An attempt says whether it was delivered by its failure kind, which a delivered one has none of.
	// goverter:map ErrorKind ErrorKind | optWebhookErrorKind
	// goverter:map ErrorKind Outcome | webhookAttemptOutcome
	WebhookAttemptToResource(source *ent.WebhookAttempt) siteapi.SiteWebhookAttempt
	// goverter:enum:transform value
	WebhookAttemptOutcomeToResource(source webhookattemptoutcome.Outcome) siteapi.WebhookAttemptOutcome
	// goverter:enum:transform value
	WebhookAttemptOriginToResource(source webhookattemptorigin.Origin) siteapi.WebhookAttemptOrigin
	// A page of a Webhook endpoint's attempts.
	WebhookAttemptsListPage(source pagination.Page[*ent.WebhookAttempt]) *siteapi.SiteWebhookAttemptsListOK

	// A started rotation with the endpoint under its new secret, which the frontend shows.
	// goverter:map Endpoint Webhook
	WebhookSecretRotationToResource(source webhookendpoints.SecretRotation) (siteapi.SiteWebhookSecretRotationResponse, error)

	// The endpoint with its decrypted signing secret, which the UI displays for signature
	// verification.
	// goverter:autoMap WebhookEndpoint
	// goverter:map WebhookEndpoint Failure | webhookFailure
	// goverter:map WebhookEndpoint Enabled | github.com/getsphericon/sphericon/internal/domain/orchestration/webhookendpoints:IsEnabled
	// goverter:map WebhookEndpoint EventTypes | webhookSelections
	// goverter:map WaitingDeliveries WaitingDeliveries | optInt32
	WebhookEndpointToResource(source webhookendpoints.Endpoint) (siteapi.SiteWebhookEndpointResource, error)

	// The Data export members (ADR 0021): the contract's typed projection of the
	// stored rows, so the ent JSON tags are never the public format.
	ContactToExport(source *ent.Contact) siteapi.ContactExportContact
	// A Source of a Contact (ADR 0425): what its address or lead did not give is null.
	// goverter:map CampaignID | nilText
	// goverter:map CampaignName | nilText
	// goverter:map UtmSource | nilText
	// goverter:map UtmMedium | nilText
	// goverter:map UtmTerm | nilText
	// goverter:map UtmContent | nilText
	// goverter:map Referrer | nilText
	ContactSourceToResource(source *ent.ContactSource) siteapi.ContactSource
	// goverter:enum:transform value
	ContactSourceKindToResource(source sourcekind.Kind) siteapi.ContactSourceKind
	TagToExport(source *ent.Tag) siteapi.ContactExportTag
	// goverter:map . Namespace | visitorNamespace
	VisitorToExport(source *ent.Visitor) siteapi.ContactExportVisitor
	// goverter:map . Properties | eventProperties
	// goverter:map . VisitorNamespace | eventVisitorNamespace
	EventToExport(source *ent.Event) siteapi.ContactExportEvent
	// goverter:map . SendingSource | unsubscribeSendingSource
	UnsubscribeToExport(source *ent.Unsubscribe) siteapi.ContactExportUnsubscribe
	SuppressionToExport(source *ent.Suppression) siteapi.ContactExportSuppression
	ConfirmationToExport(source *ent.Confirmation) siteapi.ContactExportConfirmation
	WhatsAppUserKeyToExport(source *ent.WhatsAppUserKey) siteapi.ContactExportWhatsappUserID
	// goverter:map . SendingSource | outboundMessageSendingSource
	// goverter:map Failure Failure | messageFailure
	OutboundMessageToExport(source *ent.OutboundMessage) siteapi.ContactExportOutboundMessage
	BroadcastRecipientToExport(source *ent.BroadcastRecipient) siteapi.ContactExportBroadcastRecipient

	// The Sign-up items in effect (ADR 0062).
	SignupItemToSite(source consentanswers.Item) siteapi.SiteSignupItem
	SignupItemsToSite(source []consentanswers.Item) []siteapi.SiteSignupItem
	// The optional consents of account settings with the User's current answer (ADR 0062).
	OptionalConsentToSite(source optionalconsents.Consent) siteapi.SiteOptionalConsent
	OptionalConsentsToSite(source []optionalconsents.Consent) []siteapi.SiteOptionalConsent
	// The banner of a newer release, the one part of the Instance a Workspace's owner sees (ADR 0032).
	InstanceReleaseToResource(source instancestates.Release) siteapi.SiteInstanceRelease

	// Pages: a list response is the module's pagination.Page mapped whole, its items through
	// the list methods above. Items the handler maps itself (an extra per item) arrive as a
	// page of resources (Page.Map), an unpaginated list as pagination.Whole.
	ContactsListPage(source pagination.Page[contacts.Listed]) *siteapi.SiteContactsListOK
	SegmentContactsListPage(source pagination.Page[*ent.Contact]) *siteapi.SiteSegmentContactsListOK
	SegmentsListPage(source pagination.Page[segmentuses.Listed]) (*siteapi.SiteSegmentsListOK, error)
	TopicsListPage(source pagination.Page[topicreading.Listed]) *siteapi.SiteTopicsListOK
	TopicChoicesListPage(source pagination.Page[*ent.Topic]) *siteapi.SiteTopicChoicesListOK
	CustomFieldsListPage(source pagination.Page[*ent.CustomField]) *siteapi.SiteCustomFieldsListOK
	TagsListPage(source pagination.Page[*ent.Tag]) *siteapi.SiteTagsListOK
	ContactTagCountsListPage(source pagination.Page[contacts.TagCount]) *siteapi.SiteContactTagCountsListOK
	TagsListForContactPage(source pagination.Page[*ent.Tag]) *siteapi.SiteTagsListForContactOK
	MessagesListPage(source pagination.Page[*ent.OutboundMessage]) *siteapi.SiteMessagesListOK
	CapturedMessagesListPage(source pagination.Page[*ent.CapturedMessage]) *siteapi.SiteCapturedMessagesListOK
	SkippedEntriesListPage(source pagination.Page[*ent.AutomationSkippedEntry]) *siteapi.SiteSkippedEntriesListOK
	ContactEnrollmentsListPage(source pagination.Page[*ent.AutomationRun]) *siteapi.SiteContactEnrollmentsListOK
	ContactSegmentsListPage(source pagination.Page[*ent.Segment]) *siteapi.SiteContactSegmentsListOK
	EnrollmentsListPage(source pagination.Page[*ent.AutomationRun]) *siteapi.SiteEnrollmentsListOK
	RulesListPage(source pagination.Page[rules.Listed]) (*siteapi.SiteRulesListOK, error)
	RuleFiringsListPage(source pagination.Page[*ent.RuleFiring]) *siteapi.SiteRuleFiringsListOK
	ImagesListPage(source pagination.Page[*ent.Image]) *siteapi.SiteImagesListOK
	SuppressionsListPage(source pagination.Page[*ent.Suppression]) *siteapi.SiteSuppressionsListOK
	OrganizationPeopleListPage(source pagination.Page[organizationpeople.Person]) *siteapi.SiteOrganizationPeopleListOK
	AutomationsListPage(source pagination.Page[automations.Listed]) (*siteapi.SiteAutomationsListOK, error)
	EnrollmentTargetsListPage(source pagination.Page[*ent.Automation]) *siteapi.SiteAutomationEnrollmentTargetsListOK
	EnrollmentTarget(source *ent.Automation) siteapi.EnrollmentTarget
	// goverter:enum:transform value
	EnrollmentTargetReasonToResource(source enrollmenttarget.Reason) siteapi.EnrollmentTargetUnavailableReason
	// goverter:map UnavailableReason | enrollmentTargetReason
	SavedEnrollmentTarget(source automations.SavedEnrollmentTarget) *siteapi.SavedEnrollmentTarget
	EventsListPage(source pagination.Page[eventlog.Entry]) *siteapi.SiteEventsListOK
	TemplatesListPage(source pagination.Page[*ent.EmailTemplate]) *siteapi.SiteTemplatesListOK
	// goverter:skipCopySameType
	WebhooksListPage(source pagination.Page[siteapi.SiteWebhookEndpointResource]) *siteapi.SiteWebhooksListOK
	// goverter:skipCopySameType
	SendingDomainsListPage(source pagination.Page[siteapi.SendingDomainResource]) *siteapi.SiteSendingDomainsListOK
	// goverter:skipCopySameType
	ContactErasuresListPage(source pagination.Page[siteapi.SiteContactErasure]) *siteapi.SiteContactErasuresListOK
	// goverter:skipCopySameType
	BroadcastsListPage(source pagination.Page[siteapi.SiteBroadcastSummary]) *siteapi.SiteBroadcastsListOK
	AttentionListPage(source pagination.Page[needsattentionreport.Item]) *siteapi.SiteAttentionList
	BroadcastLinkClicksListPage(source pagination.Page[broadcasts.LinkFigures]) *siteapi.SiteBroadcastLinkClicksList
	// goverter:autoMap Clicks
	// goverter:map Clicks.Clicks Clicks
	BroadcastLinkToResource(source broadcasts.LinkFigures) siteapi.SiteBroadcastLinkClicks
	SignupItemListPage(source pagination.Page[consentanswers.Item]) *siteapi.SiteSignupItemList
	OptionalConsentListPage(source pagination.Page[optionalconsents.Consent]) *siteapi.SiteOptionalConsentList
	PostalAddressCountriesPage(source pagination.Page[postaladdress.Country]) *siteapi.PostalAddressCountries
	SegmentUseListPage(source pagination.Page[segmentuses.Use]) *siteapi.SegmentUseList
	// The Control group report is its periods.
	// goverter:map Items Periods
	ControlGroupReportPage(source pagination.Page[workspaceresults.ControlGroupPeriod]) *siteapi.ControlGroupReport
	// A page of the Audit log by number (ADR 0342): the module's page of the customer's views.
	AuditEntriesListPage(source pagination.Page[auditlog.View]) *siteapi.SiteAuditListOK
	OrganizationAuditEntriesListPage(source pagination.Page[auditlog.OrganizationView]) *siteapi.SiteOrganizationAuditListOK
	// goverter:map Settings Values
	ReceptionToResource(source connections.Reception) siteapi.SiteReception
	// goverter:map Issue | optCheckIssue
	TopicSubscriptionToResource(source connections.TopicSubscription) siteapi.SiteTopicSubscription
	TopicSubscriptionsToResource(source []connections.TopicSubscription) []siteapi.SiteTopicSubscription

	BusinessEventDeliveriesListPage(source pagination.Page[*ent.BusinessEventDelivery]) *siteapi.SiteConnectionsListBusinessEventDeliveriesOK

	SetupChecklistToResource(source setupchecklist.Checklist) siteapi.SiteSetupProgress

	// The Permissions a Role holds, and the one each requested OAuth scope needs.
	PermissionsToResources(source []memberships.Permission) []siteapi.Permission
	// goverter:useEmptyOnNil:map
	RequiredPermissionsToResource(source map[string]memberships.Permission) siteapi.SiteOAuthAuthorizationRequestRequiredPermissions
	// The scopes a User whose Role it is may give a Personal token.
	PersonalScopesToResources(source []tokenscope.PersonalScope) []siteapi.PersonalScope

	// Enums: goverter checks each member, matched by value (tools/goverter); a member with no
	// counterpart is mapped with enum:map.
	// goverter:enum:transform value
	AbuseMetricToResource(source reputation.Metric) siteapi.AbuseMetric
	// goverter:enum:transform value
	AttentionKindToResource(source needsattentionreport.Kind) siteapi.AttentionKind
	// goverter:enum:transform value
	AttentionSeverityToResource(source needsattentionreport.Severity) siteapi.AttentionSeverity
	// goverter:enum:transform value
	AutomationActivityStateToResource(source definitionstate.ActivityState) siteapi.AutomationActivityState
	// goverter:enum:transform value
	BroadcastSendStateToResource(source sendstate.State) siteapi.BroadcastSendState
	// goverter:enum:transform value
	BroadcastChannelToResource(source channels.Channel) siteapi.BroadcastChannel
	// goverter:enum:transform value
	AnalyticsChannelToResource(source channels.Channel) siteapi.SiteAnalyticsChannel
	// goverter:enum:transform value
	PreferenceChannelToResource(source channels.Channel) siteapi.SitePreferenceChannel
	// goverter:enum:transform value
	CapturedMessageSurfaceToResource(source capturedsurface.Surface) siteapi.CapturedMessageSurface
	// goverter:enum:transform value
	ContactCreatedViaToResource(via createdvia.Via) siteapi.ContactCreatedVia
	// goverter:enum:transform value
	HoldReasonToResource(source holdreason.Reason) siteapi.HoldReason
	// goverter:enum:transform value
	WinnerVerdictToResource(source winnerverdict.Verdict) siteapi.WinnerVerdict
	// goverter:enum:transform value
	WinnerMetricToResource(source winnermetric.Metric) siteapi.WinnerMetric
	// goverter:enum:transform value
	TemplateStandingToResource(source templatestanding.Standing) siteapi.TemplateHoldStanding
	// goverter:map Step StepID
	StepTemplateHoldToResource(source automations.StepTemplateHold) siteapi.AutomationStepTemplateHold
	// goverter:enum:transform value
	CustomFieldTypeToResource(source customfieldtype.Type) siteapi.CustomFieldType
	// goverter:enum:transform value
	EnrollmentFailureKindToResource(source runstate.FailureKind) siteapi.EnrollmentFailureKind
	// goverter:enum:transform value
	EnrollmentExitReasonToResource(source runstate.ExitReason) siteapi.EnrollmentExitReason
	// goverter:enum:transform value
	EnrollmentProgressStateToResource(source runstate.ProgressState) siteapi.EnrollmentProgressState
	// A skipped entry has the reasons of an entry only: the Steps' own reasons never reach it.
	// goverter:enum:transform value
	// goverter:enum:map SkipSuppressed @panic
	// goverter:enum:map SkipUnsubscribedEverything @panic
	// goverter:enum:map SkipUnsubscribedSource @panic
	// goverter:enum:map SkipControlGroup @panic
	// goverter:enum:map SkipNoConfirmation @panic
	// goverter:enum:map SkipAddressNotVerified @panic
	// goverter:enum:map SkipNoDestination @panic
	// goverter:enum:map SkipContactErased @panic
	// goverter:enum:map SkipNoLocalTime @panic
	// goverter:enum:map SkipFrequencyCap @panic
	// goverter:enum:map SkipInactiveTarget @panic
	// goverter:enum:map SkipDateTrigger @panic
	// goverter:enum:map SkipNoProperty @panic
	// goverter:enum:map SkipTypeMismatch @panic
	// goverter:enum:map SkipNoField @panic
	// goverter:enum:map SkipNoMembers @panic
	// goverter:enum:map SkipNoSystemSender @panic
	// goverter:enum:map SkipNotifyCap @panic
	// goverter:enum:map SkipRenderFailed @panic
	SkippedEntryReasonToResource(source automationstep.SkipReason) siteapi.SkippedEntryReason
	// goverter:map . Kind | genericConfigKind
	// goverter:map ConnectionID ConnectionID | optEntityID
	// goverter:map VerifyToken VerifyToken | optNonEmpty
	// goverter:map CallbackSetup CallbackSetup | optCallbackSetup
	// goverter:map AccountCallback AccountCallback | optAccountCallback
	GenericConfigToResource(source integrations.RedactedGeneric) siteapi.SiteGenericConfig
	HookStatusToResource(source integrations.HookStatus) siteapi.HookStatus
	// goverter:enum:transform value
	HookOwnershipToResource(source hookownership.HookOwnership) siteapi.HookOwnership
	// goverter:enum:transform value
	HookActionToChange(source siteapi.HookActionInputAction) hookownership.HookChange
	// goverter:map URL URL | optNonEmpty
	// goverter:map VerifyToken VerifyToken | optNonEmpty
	AccountCallbackToResource(source integrations.AccountCallback) siteapi.SiteAccountCallback
	// goverter:enum:transform value
	CallbackSetupToResource(source messaging.CallbackSetup) siteapi.CallbackSetup
	// goverter:enum:transform value
	IntegrationChannelToResource(source channels.Channel) siteapi.IntegrationChannel
	// goverter:enum:transform value
	SendingDomainEnvelopeStateToResource(source sendingdomains.EnvelopeState) siteapi.SendingDomainEnvelopeState
	// goverter:enum:transform value
	MailFromStatusToResource(source providers.MailFromStatus) siteapi.MailFromStatus
	// goverter:enum:transform value
	MxFailureBehaviorToResource(source providers.MXFailureBehavior) siteapi.MxFailureBehavior
	// goverter:enum:transform value
	InvitableRoleToResource(source memberrole.Invited) siteapi.SiteInvitableRole
	// goverter:enum:transform value
	LintCodeToResource(source emailrender.Code) siteapi.LintCode
	// goverter:enum:transform value
	MembershipRoleToResource(source memberrole.Role) siteapi.SiteMembershipRole
	// goverter:enum:transform value
	MembershipSourceToResource(source membershipsource.Source) siteapi.SiteMembershipSource
	// A User's answer is never `shown`, which only a notice is (ADR 0062).
	// goverter:enum:transform value
	// goverter:enum:map Shown @panic
	OptionalConsentDecisionToResource(source consentdecision.Decision) siteapi.SiteOptionalConsentDecision
	// goverter:enum:transform value
	PermissionToResource(source memberships.Permission) siteapi.Permission
	// goverter:enum:transform value
	PersonalScopeToResource(source tokenscope.PersonalScope) siteapi.PersonalScope
	// goverter:enum:transform value
	ProviderLimitSourceToResource(source providerlimit.Source) siteapi.ProviderLimitSource
	// goverter:enum:transform value
	ProviderLimitWarningToResource(source providerlimit.Warning) siteapi.ProviderLimitWarning
	// goverter:enum:transform value
	ConnectionStatusToResource(source connectionstatus.Status) siteapi.ConnectionStatus
	// goverter:enum:transform value
	ServiceUseToResource(source datasources.Use) siteapi.ServiceUse
	// goverter:enum:transform value
	ConnectionTroubleToResource(source connectionstatus.Trouble) siteapi.ConnectionTrouble
	// goverter:enum:transform value
	ConnectionStandingWarningToResource(source providerlimit.StandingWarning) siteapi.ConnectionStandingWarning
	// goverter:enum:transform value
	RuleActionStatusToResource(source ruleaction.Outcome) siteapi.RuleActionStatus
	// goverter:map . Detail | ruleActionDetail
	RuleActionResultToResource(source ruleaction.Result) siteapi.RuleActionResult
	// goverter:enum:transform value
	RuleActionTypeToResource(source ruleaction.Type) siteapi.RuleActionType
	// goverter:enum:transform value
	RuleDryRunOutcomeToResource(source rules.DryRunOutcome) siteapi.RuleDryRunOutcome
	// goverter:enum:transform value
	RuleActivityStateToResource(source definitionstate.ActivityState) siteapi.RuleActivityState
	// goverter:map RouteHold | nilHoldReason
	SetupSenderToResource(source outboundmessages.SetupSender) siteapi.SiteSetupSender
	// goverter:enum:transform value
	SetupSenderStatusToResource(source outboundmessages.SetupStatus) siteapi.SiteSetupSenderStatus
	// goverter:enum:transform value
	SignupItemKindToResource(source signupitemkind.Kind) siteapi.SignupItemKind
	// goverter:enum:transform value
	SuppressionChannelToResource(source channels.Channel) siteapi.SuppressionChannel
	// goverter:enum:transform value
	SuppressionReasonToResource(source suppressionfact.Reason) siteapi.SuppressionReason
	// goverter:enum:transform value
	TrackingReasonToResource(source trackinghost.Reason) siteapi.TrackingReason
	// goverter:enum:transform value
	SkippedReasonToResource(source skipreason.Reason) siteapi.SkippedReason
	// goverter:enum:transform value
	SendingSourceKindToResource(source sendingsource.Kind) siteapi.SendingSourceKind
	// goverter:enum:transform value
	DeferralCauseToResource(source deferralcause.Cause) siteapi.DeferralCause
	// goverter:map Member Reason
	SkippedReasonCountToResource(source closedset.Count[skipreason.Reason]) siteapi.SkippedReasonCount
	// goverter:map Member Cause
	DeferralCauseCountToResource(source closedset.Count[deferralcause.Cause]) siteapi.DeferralCauseCount
	// goverter:enum:transform value
	TrackingDomainServingStateToResource(source trackinghost.ServingState) siteapi.TrackingDomainServingState
	// goverter:enum:transform value
	TrackingDomainRotationStateToResource(source trackinghost.RotationState) siteapi.TrackingDomainRotationState
	// goverter:enum:transform value
	WebhookDisabledReasonToResource(source webhookdisabled.Reason) siteapi.WebhookDisabledReason
	// What a delivery failed with: the kind a test send answers and a Webhook endpoint keeps.
	// goverter:enum:transform value
	WebhookErrorKindToResource(source webhookerror.Kind) siteapi.WebhookErrorKind
	// What an HTTP step's dry run answered: the body when it rendered, else the error kind and its detail.
	// goverter:map Body | optNonEmpty
	// goverter:map ErrorKind | optDryRunErrorKind
	// goverter:map Detail | optNonEmpty
	DryRunHttpStepToResult(source automations.DryRunResult) siteapi.DryRunHTTPStepResult
	// goverter:enum:transform value
	DryRunErrorKindToResource(source httpcall.ErrorKind) siteapi.AutomationHTTPErrorKind
	// What a retype to a type leaves out: the Contacts whose stored value the type does not read.
	CustomFieldUnreadCountToResource(source contacts.UnreadCount) siteapi.CustomFieldUnreadCount
	// The counts of a Segment's unsaved rule: the Recipients are the Channel's, absent for none.
	SegmentPreviewToResource(source segments.Counts) siteapi.SitePreviewSegmentResult
	// goverter:map Count | optInt32
	// goverter:map Job Job | optContactErasure
	SegmentErasureToResource(source bulkerasure.SegmentStatus) siteapi.SiteSegmentErasure
	// goverter:map Erasure Erasure | optContactErasure
	ContactErasureStartToResource(source bulkerasure.Start) siteapi.SiteContactErasureStart
	ContactErasureToResource(source *ent.SegmentErasure) siteapi.SiteContactErasure
	// goverter:enum:transform value
	ContactErasureStateToResource(source erasureprogress.State) siteapi.SiteContactErasureState
	// What a test send answered: the status and the failure kind are left out when there are none.
	// goverter:map Status | optStatus
	// goverter:map Kind | optWebhookErrorKindOf
	WebhookTestResultToResource(source webhookendpoints.TestResult) siteapi.WebhookTestResult
	// What the public join page shows of a standing Join link: the Workspace it joins is the loaded edge.
	// goverter:map Edges.Workspace.Name WorkspaceName
	JoinLinkToLookupResult(source *ent.JoinLink) *siteapi.SiteJoinLinkLookupResult
	// The Workspace a followed Join link put the person in.
	// goverter:map ID WorkspaceID
	WorkspaceToJoined(source *ent.Workspace) *siteapi.SiteJoinedWorkspace
	// The Join link as its managers read it; every field is absent while the Workspace has none.
	// goverter:map URL | optNonEmpty
	// goverter:map ExpiresAt | optTimestamp
	// goverter:map NotifyMe | github.com/getsphericon/sphericon/gen/site:NewOptBoolFromPtr
	JoinLinkToResource(source JoinLink) siteapi.SiteJoinLinkResource
	// The Identity secret a regenerate answers, shown once.
	// goverter:map Secret | optNonEmpty
	IdentitySecretToResource(source IdentitySecret) siteapi.SiteIdentitySecretResource
	// The Sign-in providers beside whether sign-up is open and the bot check's site key.
	// goverter:map TurnstileSiteKey | optNonEmpty
	SigninProvidersListToResource(source SigninProviders) siteapi.SiteSigninProviders
	// An Invitation with the one-time accept link.
	// goverter:map Invitation Resource
	// goverter:map URL InviteURL
	InvitationIssuedToResource(source InvitationIssued) siteapi.SiteIssuedInvitation
	// What an invite came to: each Invitation with its link, and the addresses skipped.
	// goverter:map Issued Invitations
	InvitationsIssuedToResponse(source InvitationsIssued) siteapi.SiteCreateInvitationsResponse
	// An address an invite skipped and its reason, a value that grows with the reasons.
	InvitationSkippedToResource(source invitations.Skipped) siteapi.SiteSkippedInvitation
	// goverter:enum:transform value
	InvitationSkipReasonToResource(source invitations.SkipReason) siteapi.SiteInvitationSkipReason
	// An update of the Workspace answers it as the list does, with the warning about its postal code.
	// goverter:context instance
	// goverter:map View Workspace
	// goverter:map PostalCodeWarning Warnings | postalCodeWarnings
	WorkspaceUpdatedToResource(source workspaceview.UpdateResult, instance Instance) siteapi.SiteWorkspaceUpdateResult
	TelegramPreviewToResult(source outboundmessages.TelegramPreview) siteapi.SitePreviewTelegramResult
	EmailPreviewToResult(source EmailPreview) siteapi.SitePreviewEmailResult
	// The Owner's Account link: where it opens, its token and when the token expires.
	AccountLinkToResource(source AccountLink) siteapi.SiteAccountLinkResource
	// The distinct Event actions of the Workspace, and those whose filter may name what sent a message.
	EventActionsToResult(source EventActions) siteapi.SiteEventActionsResult
	EventPropertyKeysToResult(source EventPropertyKeys) siteapi.SiteEventPropertyKeysResult
	RecentActivityToResource(source *analyticsreport.RecentActivity) siteapi.SiteRecentActivity
	// goverter:map . Period
	// goverter:map VisitorsDeletedUpTo | nilTimestamp
	AdLinksToResource(source *analyticsreport.AdLinks) siteapi.SiteAdLinks
	// goverter:enum:transform value
	AdLinkStepToResource(source adlinks.Step) siteapi.SiteAdLinkStep
	// What an SMS's unsaved text renders to, and its part count.
	SmsPreviewToResult(source outboundmessages.SMSPreview) siteapi.SitePreviewSMSResult
	// The state of a User's Second factor beside the standing of their password.
	// goverter:autoMap Status
	// goverter:autoMap Standing
	SecondFactorStatusToResource(source SecondFactorState) siteapi.SiteSecondFactorStatus
	// goverter:map ID EnrollmentID
	// goverter:map URI OtpauthURI
	SecondFactorEnrollmentToResource(source *secondfactors.Enrollment) siteapi.SiteSecondFactorEnrollment
	// goverter:map RecoveryCodes Codes
	RecoveryCodesToResource(source *secondfactors.CodesIssued) siteapi.SiteRecoveryCodes
	// A token a mint answers: the value shown once, and the token's resource.
	// goverter:map Value Token
	// goverter:map Token Resource
	TokenMintedToResource(source apitokens.Minted) siteapi.SiteCreateTokenResponse
	// goverter:map Value Token
	// goverter:map Token Resource
	PersonalTokenMintedToResource(source apitokens.Minted) siteapi.SiteCreatePersonalTokenResponse
	OrganizationTokenToResource(source *ent.OrganizationToken) siteapi.SiteOrganizationTokenResource
	OrganizationTokensToResources(source []*ent.OrganizationToken) []siteapi.SiteOrganizationTokenResource
	// goverter:map Value Token
	// goverter:map Token Resource
	OrganizationTokenMintedToResource(source organizationtokens.Minted) siteapi.SiteCreateOrganizationTokenResponse
	// An agent connection to an Organization, read with the User who made it
	// (organizationtokens.Module.AgentConnections).
	// goverter:map Edges.CreatedBy.ID UserID
	// goverter:map Edges.CreatedBy.Name UserName
	// goverter:map Edges.CreatedBy.Email UserEmail
	OrganizationAgentConnectionToResource(source *ent.OrganizationToken) siteapi.SiteOrganizationAgentConnectionResource
	OrganizationAgentConnectionsToResources(source []*ent.OrganizationToken) []siteapi.SiteOrganizationAgentConnectionResource
	// An Event source with the key shown once.
	// goverter:map Source Resource
	EventSourceIssuedToResource(source eventsources.Issued) siteapi.SiteEventSourceKeyResponse
	// goverter:map Source Resource
	// goverter:map Key | optNonEmpty
	EventSourceTrustToResource(source eventsources.Issued) siteapi.SiteEventSourceTrustResponse
	// goverter:map Days RetentionDays | nilRetentionDays
	AuditRetentionToResource(source auditlog.RetentionWindow) siteapi.SiteAuditRetention
	// The Identities linked to a User beside the standing of their password.
	// goverter:map Rows Items
	// goverter:autoMap Standing
	LinkedIdentitiesToResource(source LinkedIdentities) siteapi.SiteLinkedIdentities
	// goverter:map Rows Items
	// goverter:autoMap Standing
	PasskeyListToResource(source PasskeyList) siteapi.SitePasskeyList
	// The Sign-in providers the Instance enabled, for the buttons of the login and sign up pages.
	SigninProvidersToResources(source []signinprovider.Info) []siteapi.SiteSigninProvider
	// An OAuth authorization request as the consent screen reads it.
	// goverter:map ClientHost | optNonEmpty
	// goverter:map . OrganizationScopes | organizationScopes
	OAuthRequestToResource(source *oauthclients.Request) siteapi.SiteOAuthAuthorizationRequest
}

// ExportMapper adapts the Converter to dataexport.Mapper.
type ExportMapper struct{ Converter }

func (m ExportMapper) Contact(r *ent.Contact) json.Marshaler { return new(m.ContactToExport(r)) }
func (m ExportMapper) Tag(r *ent.Tag) json.Marshaler         { return new(m.TagToExport(r)) }
func (m ExportMapper) Source(r *ent.ContactSource) json.Marshaler {
	return new(m.ContactSourceToResource(r))
}
func (m ExportMapper) Visitor(r *ent.Visitor) json.Marshaler { return new(m.VisitorToExport(r)) }
func (m ExportMapper) Event(r *ent.Event) json.Marshaler     { return new(m.EventToExport(r)) }
func (m ExportMapper) Unsubscribe(r *ent.Unsubscribe) json.Marshaler {
	return new(m.UnsubscribeToExport(r))
}
func (m ExportMapper) Suppression(r *ent.Suppression) json.Marshaler {
	return new(m.SuppressionToExport(r))
}
func (m ExportMapper) Confirmation(r *ent.Confirmation) json.Marshaler {
	return new(m.ConfirmationToExport(r))
}
func (m ExportMapper) WhatsAppUserKey(r *ent.WhatsAppUserKey) json.Marshaler {
	return new(m.WhatsAppUserKeyToExport(r))
}
func (m ExportMapper) OutboundMessage(r *ent.OutboundMessage) json.Marshaler {
	return new(m.OutboundMessageToExport(r))
}
func (m ExportMapper) BroadcastRecipient(r *ent.BroadcastRecipient) json.Marshaler {
	return new(m.BroadcastRecipientToExport(r))
}

// providerDisplayName is what a sign-in provider is called to a person.
func providerDisplayName(provider string) string { return signinprovider.DisplayName(provider) }

// count narrows a count to the contract's int32.
func count(n int) int32 { return narrow.Int32(n) }

// maxPerDay narrows a rolling 24-hour limit to the contract's bounded int32.
func maxPerDay(n int) siteapi.MaxPerDay { return siteapi.MaxPerDay(narrow.Int32(n)) }

func useSchemasOut(schemas map[providercatalog.Capability]string) siteapi.SiteProviderCatalogEntryUseSchemas {
	out := make(siteapi.SiteProviderCatalogEntryUseSchemas, len(schemas))
	for capability, schema := range schemas {
		out[string(capability)] = schema
	}
	return out
}

func dataSourceOut(definition *v1.DataSourceDefinition) siteapi.OptSiteDataSourceDefinition {
	if definition == nil {
		return siteapi.OptSiteDataSourceDefinition{}
	}
	out := siteapi.SiteDataSourceDefinition{
		SubscriptionTopics: make([]siteapi.SiteSubscriptionTopic, 0, len(definition.GetSubscriptionTopics())),
		ImportStreams:      make([]siteapi.SiteImportStream, 0, len(definition.GetImportStreams())),
	}
	if receive := definition.GetReceiveEvents(); receive != nil {
		var mode siteapi.SiteEventReceptionMode
		switch receive.GetMode() {
		case v1.EventReceptionMode_EVENT_RECEPTION_MODE_UNSPECIFIED:
			// A missing mode offers no receiving controls.
		case v1.EventReceptionMode_EVENT_RECEPTION_MODE_FORWARDED:
			mode = siteapi.SiteEventReceptionModeForwarded
		case v1.EventReceptionMode_EVENT_RECEPTION_MODE_DIRECT:
			mode = siteapi.SiteEventReceptionModeDirect
		}
		if mode != "" {
			out.ReceiveEvents = siteapi.NewOptSiteEventReception(siteapi.SiteEventReception{
				Mode: mode, SettingsSchema: receive.GetSettingsSchemaJson(), ConsentForms: ConsentForms(receive.GetConsentForms()),
				AccountConsentForms: receive.GetAccountConsentForms(),
			})
		}
	}
	for _, topic := range definition.GetSubscriptionTopics() {
		out.SubscriptionTopics = append(out.SubscriptionTopics, siteapi.SiteSubscriptionTopic{
			ID: topic.GetId(), DisplayName: topic.GetDisplayName(), ParametersSchema: topic.GetParametersSchemaJson(),
		})
	}
	for _, stream := range definition.GetImportStreams() {
		var reader siteapi.SiteImportStreamReader
		switch stream.GetReader() {
		case v1.ImportReader_IMPORT_READER_CUSTOMERS:
			reader = siteapi.SiteImportStreamReaderCustomers
		case v1.ImportReader_IMPORT_READER_ORDERS:
			reader = siteapi.SiteImportStreamReaderOrders
		case v1.ImportReader_IMPORT_READER_EVENTS:
			reader = siteapi.SiteImportStreamReaderEvents
		case v1.ImportReader_IMPORT_READER_UNSPECIFIED:
			// Skip streams this version cannot read.
		}
		if reader == "" {
			continue
		}
		out.ImportStreams = append(out.ImportStreams, siteapi.SiteImportStream{
			ID: stream.GetId(), DisplayName: stream.GetDisplayName(), ParametersSchema: stream.GetParametersSchemaJson(),
			SyncModes: stream.GetSyncModes(), Reader: reader, Reconciliation: reconciliationOut(stream),
		})
	}
	return siteapi.NewOptSiteDataSourceDefinition(out)
}

func reconciliationOut(stream *v1.ImportStream) siteapi.OptSiteStreamReconciliation {
	if !stream.GetReadsChanges() {
		return siteapi.OptSiteStreamReconciliation{}
	}
	return siteapi.NewOptSiteStreamReconciliation(siteapi.SiteStreamReconciliation{
		EveryMinutes:    narrow.Int32(int64(providerfeatures.ReconciliationInterval(stream) / time.Minute)),
		WhileSubscribed: stream.GetLiveTopicId() != "",
	})
}

func setupKindOut(c Converter, entry providercatalog.Entry) siteapi.ProviderSetupKind {
	return c.ProviderSetupKindToResource(entry.Kind())
}

func genericConfigKind(integrations.RedactedGeneric) siteapi.SiteGenericConfigKind {
	return siteapi.SiteGenericConfigKindGeneric
}

// textOf is a text a form edits: ” for one not set (ADR 0206).
func textOf(v *string) string { return lo.FromPtr(v) }

// addressText is an address a form edits: ” for one not set.
func addressText(v *emailaddress.Address) string { return lo.FromPtr(v).String() }

// nilEntityID renders an optional reference: null when there is none.
func nilEntityID(v *int64) siteapi.NilEntityID {
	return siteapi.NewNilEntityIDFromPtr(convert.IDPtr[siteapi.EntityID](v))
}

const openFigureConfidence = siteapi.FigureConfidenceLow

func openCount(n int) siteapi.OpenCount {
	return siteapi.OpenCount{Value: count(n), Confidence: openFigureConfidence}
}

func openRate(v float32) siteapi.OpenRate {
	return siteapi.OpenRate{Value: v, Confidence: openFigureConfidence}
}

func nilOpenCount(v *int) siteapi.NilOpenCount {
	return convert.NilVia[siteapi.NilOpenCount](v, openCount)
}

func nilOpenRate(v *float32) siteapi.NilOpenRate {
	return convert.NilVia[siteapi.NilOpenRate](v, openRate)
}

// nilInt32 renders a limit: null when there is none.
func nilInt32(v *int) siteapi.NilInt32 {
	return siteapi.NewNilInt32FromPtr(convert.Int32Ptr(v))
}

// connectionProviderLimit is the Provider limit a Connection's Integrations are held to (ADR 0327).
func connectionProviderLimit(c Converter, v connections.Account) siteapi.ProviderLimitStatus {
	return c.ProviderLimitToStatus(providerlimit.StatusOf(v.Connection, v.Sent24h))
}

// connectionStanding is what the provider says about a Connection's account (ADR 0327).
func connectionStanding(c Converter, v connections.Account) siteapi.ConnectionStanding {
	standing := v.Standing()
	return siteapi.ConnectionStanding{
		SettingsFault:         nilSettingsFault(standing.SettingsFault),
		SettingsStoppedAt:     nilTimestamp(standing.SettingsStoppedAt),
		ReportedMaxPerSecond:  nilInt32(standing.PerSecond),
		ReportedMaxPerDay:     nilInt32(standing.PerDay),
		Enforcement:           nilEnforcement(standing.Enforcement),
		Sandbox:               standing.Sandbox,
		QuotaCheckedAt:        nilTimestamp(standing.QuotaCheckedAt),
		QuotaUnavailableSince: nilTimestamp(standing.QuotaFailedAt),
		QuotaNotReported:      standing.QuotaNotReported,
		RefusedAt:             nilTimestamp(standing.RefusedAt),
		Hold:                  connectionHold(c, standing.Hold()),
		Warnings: lo.Map(standing.Warnings(), func(w providerlimit.StandingWarning, _ int) siteapi.ConnectionStandingWarning {
			return c.ConnectionStandingWarningToResource(w)
		}),
	}
}

// nilSettingsFault is why the app cannot use the stored settings (ADR 0349): null while it can.
func nilSettingsFault(v providers.SettingsFault) siteapi.NilConnectionSettingsFault {
	switch v {
	case providers.SettingsUnreadable:
		return siteapi.NewNilConnectionSettingsFault(siteapi.ConnectionSettingsFaultUnreadable)
	case providers.SettingsUnsupportedVersion:
		return siteapi.NewNilConnectionSettingsFault(siteapi.ConnectionSettingsFaultUnsupportedVersion)
	case providers.SettingsInvalid:
		return siteapi.NewNilConnectionSettingsFault(siteapi.ConnectionSettingsFaultInvalid)
	}
	return siteapi.NilConnectionSettingsFault{Null: true}
}

// nilEnforcement is what the provider is doing about the account's sending: null for nothing.
func nilEnforcement(v providers.Enforcement) siteapi.NilProviderEnforcement {
	switch v {
	case providers.EnforcementProbation:
		return siteapi.NewNilProviderEnforcement(siteapi.ProviderEnforcementProbation)
	case providers.EnforcementShutdown:
		return siteapi.NewNilProviderEnforcement(siteapi.ProviderEnforcementShutdown)
	case providers.EnforcementNone:
	}
	return siteapi.NilProviderEnforcement{Null: true}
}

// connectionHold is why a Connection holds its Integrations (ADR 0327); null when it holds none.
func connectionHold(c Converter, h holdreason.Reason) siteapi.NilHoldReason {
	return convert.NilVia[siteapi.NilHoldReason](lo.EmptyableToPtr(h), c.HoldReasonToResource)
}

// providerLimitSource is null exactly when the window has no limit (its source is empty).
func providerLimitSource(c Converter, v providerlimit.Source) siteapi.NilProviderLimitSource {
	return convert.NilVia[siteapi.NilProviderLimitSource](lo.EmptyableToPtr(v), c.ProviderLimitSourceToResource)
}

// heldAutomationName is the name of the Automation an opt-out is of, loaded archived or not; null on
// an opt-out of no Automation.
func heldAutomationName(a *ent.Automation) siteapi.NilString {
	if a == nil {
		return siteapi.NilString{Null: true}
	}
	return siteapi.NewNilString(a.Name)
}

// heldTopicName is the name of the Topic an opt-out is of, loaded archived or not; null on an
// opt-out of no Topic.
func heldTopicName(t *ent.Topic) siteapi.NilString {
	if t == nil {
		return siteapi.NilString{Null: true}
	}
	return siteapi.NewNilString(t.Name)
}

// nilEventReference is null on an Event that names no such record.
func nilEventReference(c Converter, v *eventlog.Reference) siteapi.NilSiteEventReference {
	return convert.NilVia[siteapi.NilSiteEventReference](v, c.EventReferenceToResource)
}

// nilSegmentRef is null for a Broadcast whose audience is not chosen.
func nilSegmentRef(c Converter, v *segments.Ref) siteapi.NilSegmentRef {
	return convert.NilVia[siteapi.NilSegmentRef](v, c.SegmentRefToResource)
}

// nilEventBroadcastReference is null on an Event that names no Broadcast the Workspace has.
func nilEventBroadcastReference(c Converter, v *eventlog.BroadcastReference) siteapi.NilSiteEventBroadcastReference {
	return convert.NilVia[siteapi.NilSiteEventBroadcastReference](v, c.EventBroadcastReferenceToResource)
}

// linkOwner is a clicked link's owner in the arm of its kind: a oneOf is beyond goverter, so only
// the switch is written here.
func linkOwner(c Converter, o analyticsreport.OwnerClicks) siteapi.SiteAnalyticsLinkOwner {
	switch o.Kind {
	case analyticsreport.OwnerBroadcast:
		return siteapi.SiteAnalyticsLinkOwner{OneOf: siteapi.NewSiteAnalyticsBroadcastLinkOwnerSiteAnalyticsLinkOwnerSum(c.AnalyticsBroadcastLinkOwnerToResource(o))}
	case analyticsreport.OwnerAutomation:
		return siteapi.SiteAnalyticsLinkOwner{OneOf: siteapi.NewSiteAnalyticsAutomationLinkOwnerSiteAnalyticsLinkOwnerSum(c.AnalyticsAutomationLinkOwnerToResource(o))}
	}
	return siteapi.SiteAnalyticsLinkOwner{}
}

// broadcastOwnerKind is the discriminator of a Broadcast owner's arm.
func broadcastOwnerKind(analyticsreport.OwnerKind) siteapi.SiteAnalyticsBroadcastLinkOwnerKind {
	return siteapi.SiteAnalyticsBroadcastLinkOwnerKindBroadcast
}

// automationOwnerKind is the discriminator of an Automation owner's arm.
func automationOwnerKind(analyticsreport.OwnerKind) siteapi.SiteAnalyticsAutomationLinkOwnerKind {
	return siteapi.SiteAnalyticsAutomationLinkOwnerKindAutomation
}

// nilSendCap is null exactly when no Send cap applies.
func nilSendCap(c Converter, v *providerlimit.SendCapStatus) siteapi.NilSendCap {
	return convert.NilVia[siteapi.NilSendCap](v, c.SendCapToResource)
}

// nilSmsConfirmation is absent exactly when the phone has no SMS Confirmation.
func nilSmsConfirmation(c Converter, v *ent.Confirmation) siteapi.NilSMSConfirmation {
	if v == nil {
		return siteapi.NilSMSConfirmation{Null: true}
	}
	return siteapi.NewNilSMSConfirmation(c.SmsConfirmationToResource(v))
}

// nilSmsOptOut is absent exactly when the phone has no SMS opt-out.
func nilSmsOptOut(c Converter, v *confirmations.SMSOptOut) siteapi.NilSMSOptOut {
	if v == nil {
		return siteapi.NilSMSOptOut{Null: true}
	}
	return siteapi.NewNilSMSOptOut(c.SmsOptOutToResource(v))
}

// broadcastLimit is null exactly when nothing limits the Broadcast (its limit is empty).
func broadcastLimit(c Converter, v broadcasts.Limit) siteapi.NilSiteBroadcastLimit {
	return convert.NilVia[siteapi.NilSiteBroadcastLimit](lo.EmptyableToPtr(v), c.BroadcastLimitToResource)
}

// smsVariantChannel is the Channel sms's Variant names.
func smsVariantChannel(*ent.BroadcastVariant) siteapi.SiteSMSBroadcastVariantChannel {
	return siteapi.SiteSMSBroadcastVariantChannelSMS
}

// telegramVariantChannel is the Channel telegram's Variant names.
func telegramVariantChannel(*ent.BroadcastVariant) siteapi.SiteTelegramBroadcastVariantChannel {
	return siteapi.SiteTelegramBroadcastVariantChannelTelegram
}

// emailVariantChannel is the Channel email's Variant names.
func emailVariantChannel(*ent.BroadcastVariant) siteapi.SiteEmailBroadcastVariantChannel {
	return siteapi.SiteEmailBroadcastVariantChannelEmail
}

// eventChannel is the Channel a recorded System event applies to.
func eventChannel(c Converter, e *ent.Event) siteapi.OptChannelStateChannel {
	channel := systemevent.ChannelOf(e.Action, e.Properties["channel"])
	if channel == "" {
		return siteapi.OptChannelStateChannel{}
	}
	return siteapi.NewOptChannelStateChannel(c.ChannelStateChannelToResource(channel))
}

// eventSystem decodes the stored public projection into the generated action variant. The
// Event row remains the canonical source of the identity, time and references in the response.
func eventSystem(e *ent.Event) siteapi.OptSystemHistoryEvent {
	if _, known := systemevent.ForAction(e.Action); !known {
		return siteapi.OptSystemHistoryEvent{}
	}
	channel := systemevent.ChannelOf(e.Action, e.Properties["channel"])
	properties := e.Properties
	// An outcome recorded under a reason the closed list no longer has (ADR 0200) reads without one:
	// the server validates the variant, so it would fail the whole response.
	if reason, ok := properties["reason"].(string); ok && slices.Contains(systemevent.MessageOutcomeActions, e.Action) &&
		siteapi.MessageOutcomeReason(reason).Validate() != nil {
		properties = lo.OmitByKeys(properties, []string{"reason"})
	}
	details := struct {
		Action     string            `json:"action"`
		Channel    *channels.Channel `json:"channel"`
		Properties map[string]any    `json:"properties"`
		Redacted   bool              `json:"redacted,omitempty"`
	}{
		Action: e.Action, Channel: lo.EmptyableToPtr(channel),
		Properties: lo.Ternary(len(properties) == 0, nil, properties),
		Redacted:   e.Anonymized,
	}
	var system siteapi.OptSystemHistoryEvent
	data, err := json.Marshal(details)
	if err == nil && system.Value.UnmarshalJSON(data) == nil {
		system.Set = true
	}
	return system
}

// eventProperties is an Event's properties as a client sees them.
func eventProperties(e *ent.Event) siteapi.NilJSONObject {
	return jsonObject(e.Properties)
}

// jsonObject renders a stored JSON object, null when it has no keys.
func jsonObject(m map[string]any) siteapi.NilJSONObject {
	return convert.NilObject[siteapi.NilJSONObject](convert.RawObject[siteapi.JSONObject](m))
}

// brandKitFooter is the footer a message starts with: the kit's, or the default while it has none.
func brandKitFooter(k brandkits.Kit) []siteapi.EmailBlock { return emailBlocks(k.FooterOrDefault()) }

// brandKitDefaultFooter is the footer of a Workspace that has set none, which a save can restore.
func brandKitDefaultFooter(brandkits.Kit) []siteapi.EmailBlock {
	return emailBlocks(brandkits.DefaultFooter())
}

// emailBlocks is a stored document of Email blocks as a resource's list of blocks; a message with
// nothing written has none.
func emailBlocks(doc json.RawMessage) []siteapi.EmailBlock {
	return convert.Blocks[[]siteapi.EmailBlock](doc)
}

// broadcastStyle is an email Broadcast's style, which every email Broadcast has.
func broadcastStyle(c Converter, style *emailblocks.Style) siteapi.MessageStyle {
	return c.MessageStyleToResource(lo.FromPtr(style))
}

// nilOrganizationRole is the role in the Organization of who has one.
func nilOrganizationRole(r *organizationrole.Role) siteapi.NilOrganizationRole {
	if r == nil {
		return siteapi.NilOrganizationRole{Null: true}
	}
	return siteapi.NewNilOrganizationRole(siteapi.OrganizationRole(*r))
}

// timeSet derives a flag (verified, archived) from the nullable timestamp that records it.
func timeSet(t *time.Time) bool {
	return t != nil
}

// moneyAmount writes an amount with the places its currency has (ADR 0405).
// adSpendText is a name of an ad account or a campaign, null when the origin gave none.
func adSpendText(v string) siteapi.NilString { return convert.NilNonZero[siteapi.NilString](v) }

// adSpendDay is a calendar day, held as midnight UTC of it.
func adSpendDay(t time.Time) time.Time { return t }

// adSpendCount is how often the ads were shown or clicked, null when unknown.
func adSpendCount(v *int64) siteapi.NilInt64 { return siteapi.NewNilInt64FromPtr(v) }

// adSpendAmount and adSpendEntryAmount are an amount with the places its currency has.
func adSpendAmount(r *ent.AdSpend) siteapi.MoneyAmount {
	return moneyAmount(money.New(r.Spend, r.Currency))
}

func adSpendEntryAmount(e *ent.AdSpendEntry) siteapi.MoneyAmount {
	return moneyAmount(money.New(e.Spend, e.Currency))
}

func adSpendTotalCurrency(a money.Amount) siteapi.CurrencyCode {
	return siteapi.CurrencyCode(a.Currency())
}

// adSpendReason is why a row of a file is wrong, in the frontend's language (ADR 0381).
func adSpendReason(why i18n.Text) string { return why.In(i18n.Instance()) }

func moneyAmount(a money.Amount) siteapi.MoneyAmount { return siteapi.MoneyAmount(a.String()) }

// nilMoneyAmount is an amount that is null while there is nothing to say it of.
func nilMoneyAmount(a *money.Amount) siteapi.NilMoneyAmount {
	if a == nil {
		return siteapi.NilMoneyAmount{Null: true}
	}
	return siteapi.NewNilMoneyAmount(moneyAmount(*a))
}

// nilCampaignOverlap is null unless more than one origin holds spend of the campaign for one day.
func nilCampaignOverlap(c Converter, v *analyticsreport.CampaignOverlap) siteapi.NilSiteCampaignOverlap {
	if v == nil {
		return siteapi.NilSiteCampaignOverlap{Null: true}
	}
	return siteapi.NewNilSiteCampaignOverlap(c.CampaignOverlapToResource(*v))
}

func timestamp(t time.Time) siteapi.Timestamp {
	return siteapi.Timestamp(t)
}

// messageDeliveryState is where the message is in its delivery, which the Outbound messages module decides.
func messageDeliveryState(c Converter, m *ent.OutboundMessage) siteapi.MessageDeliveryState {
	return c.DeliveryStateToResource(outboundmessages.DeliveryStateOf(m))
}

// optStepID is a Step id absent when there is none.
func optStepID(v *automationstep.ID) siteapi.OptStepID {
	return siteapi.NewOptStepIDFromPtr((*siteapi.StepID)(v))
}

// nilStepID is the Step id an Automation message names, null for another kind of message.
func nilStepID(v *automationstep.ID) siteapi.NilStepID {
	return siteapi.NewNilStepIDFromPtr((*siteapi.StepID)(v))
}

// optEntityID is an id absent when there is none.
func optEntityID(v *int64) siteapi.OptEntityID {
	return siteapi.NewOptEntityIDFromPtr(convert.IDPtr[siteapi.EntityID](v))
}

// durationSeconds is a duration in whole seconds, null when there was nothing to measure.
func durationSeconds(d *time.Duration) siteapi.NilInt64 {
	return siteapi.NewNilInt64FromPtr(convert.WholeSeconds(d))
}

// workspaceTimezone is the Workspace time zone, UTC while an Owner has not set one (ADR 0057).
func workspaceTimezone(v *string) siteapi.TimeZoneName {
	return siteapi.TimeZoneName(timezone.Name(v))
}

// nilCurrencyCode is the Reporting currency, null until an Owner or Admin chooses one (ADR 0064).
func nilCurrencyCode(v *string) siteapi.NilCurrencyCode {
	return siteapi.NewNilCurrencyCodeFromPtr((*siteapi.CurrencyCode)(v))
}

// nilTimeZone is the User time zone (ADR 0068), null while the app follows the browser.
func nilTimeZone(v *string) siteapi.NilTimeZoneName {
	return siteapi.NewNilTimeZoneNameFromPtr((*siteapi.TimeZoneName)(v))
}

// nilRegionalFormat is the User's Regional format, null while the app follows the Instance's language.
func nilRegionalFormat(v *string) siteapi.NilRegionalFormat {
	return siteapi.NewNilRegionalFormatFromPtr((*siteapi.RegionalFormat)(v))
}

// nilHoldActionURL is where a Hold can be resolved, or null when its setter gave none.
func nilHoldActionURL(v *string) siteapi.NilSiteHoldActionURL {
	return siteapi.NewNilSiteHoldActionURLFromPtr((*siteapi.SiteHoldActionURL)(v))
}

func controlGroupShare(v int) siteapi.ControlGroupShare {
	return siteapi.ControlGroupShare(narrow.Int32(v))
}

// adWindowDaysOf is the Ad window in force, the default while the Workspace has set none.
func adWindowDaysOf(ws *ent.Workspace) siteapi.AdWindowDays {
	return adWindowDays(workspaces.AdWindowDays(ws))
}

func adWindowDays(v int) siteapi.AdWindowDays { return siteapi.AdWindowDays(narrow.Int32(v)) }

func attributionWindowDays(v int) siteapi.AttributionWindowDays {
	return siteapi.AttributionWindowDays(narrow.Int32(v))
}

// nilCountryCode is a country of a sending rule, null for the Channel's own.
func nilCountryCode(v *string) siteapi.NilCountryCode {
	return siteapi.NewNilCountryCodeFromPtr((*siteapi.CountryCode)(v))
}

// nilFrequencyCapMaxMessages is a Frequency cap's maximum, null where the row removes the cap.
func nilFrequencyCapMaxMessages(v *int) siteapi.NilFrequencyCapMaxMessages {
	return convert.NilVia[siteapi.NilFrequencyCapMaxMessages](v, func(n int) siteapi.FrequencyCapMaxMessages {
		return siteapi.FrequencyCapMaxMessages(narrow.Int32(n))
	})
}

// nilFrequencyCapPeriodMinutes is a Frequency cap's period, null where the row removes the cap.
func nilFrequencyCapPeriodMinutes(v *int) siteapi.NilFrequencyCapPeriodMinutes {
	return convert.NilVia[siteapi.NilFrequencyCapPeriodMinutes](v, func(n int) siteapi.FrequencyCapPeriodMinutes {
		return siteapi.FrequencyCapPeriodMinutes(narrow.Int32(n))
	})
}

// nilSchedule is a Broadcast's schedule as the contract shows it (ADR 0157): its moment, or its local
// time with the span it runs over, or null while it is not scheduled.
func nilSchedule(b *ent.Broadcast) siteapi.NilBroadcastSchedule {
	return nilScheduleOf(broadcasts.ScheduleOf(b))
}

// nilScheduleOf is a schedule as the contract shows it, null for none. A stored or a resolved
// schedule was checked whole by the module: a time of another shape is a fault.
func nilScheduleOf(schedule broadcasts.Schedule) siteapi.NilBroadcastSchedule {
	switch s := schedule.(type) {
	case broadcasts.Moment:
		return siteapi.NewNilBroadcastSchedule(siteapi.BroadcastSchedule{OneOf: siteapi.NewMomentScheduleBroadcastScheduleSum(siteapi.MomentSchedule{
			Kind: siteapi.MomentScheduleKindMoment,
			At:   siteapi.Timestamp(s.At),
		})})
	case broadcasts.LocalTime:
		span, err := s.Span()
		if err != nil {
			panic(fmt.Sprintf("local time %s %s: %v", s.Date, s.Time, err))
		}
		return siteapi.NewNilBroadcastSchedule(siteapi.BroadcastSchedule{OneOf: siteapi.NewLocalTimeScheduleBroadcastScheduleSum(siteapi.LocalTimeSchedule{
			Kind:     siteapi.LocalTimeScheduleKindLocalTime,
			Date:     s.Date.Midnight(),
			Time:     siteapi.LocalTime(s.Time),
			StartsAt: siteapi.Timestamp(span.Start),
			EndsAt:   siteapi.Timestamp(span.End),
		})})
	case nil:
		return siteapi.NilBroadcastSchedule{Null: true}
	}
	panic(fmt.Sprintf("unknown schedule %T", schedule))
}

// onsiteFormPurpose reads what the form is from the version the list reads it from.
func onsiteFormPurpose(source *ent.OnsiteForm) siteapi.SiteOnsiteFormPurpose {
	return siteapi.SiteOnsiteFormPurpose(onsiteforms.Shown(source).Content.Purpose())
}

func onsiteFormVersionNumber(v *ent.OnsiteFormVersion) siteapi.NilInt32 {
	if v == nil {
		return siteapi.NilInt32{Null: true}
	}
	return siteapi.NewNilInt32(narrow.Int32(v.Version))
}

// visitorRetentionOf is how long the Workspace keeps a Visitor nobody identified, its default too.
func visitorRetentionOf(c Converter, ws *ent.Workspace) siteapi.VisitorRetention {
	return c.VisitorRetentionPeriodToResource(workspaces.VisitorRetention(ws))
}

// nilTimestamp is a required time that may be null (the first Order of a Workspace that sent none).
func nilTimestamp(v *time.Time) siteapi.NilTimestamp {
	return siteapi.NewNilTimestampFromPtr((*siteapi.Timestamp)(v))
}

// automationVersionOrNull is a version of the Automation, or null when it has none.
func automationVersionOrNull(c Converter, v *ent.AutomationVersion) (siteapi.NilAutomationVersion, error) {
	if v == nil {
		return siteapi.NilAutomationVersion{Null: true}, nil
	}
	res, err := c.AutomationVersionToResource(v)
	if err != nil {
		return siteapi.NilAutomationVersion{}, err
	}
	return siteapi.NewNilAutomationVersion(res), nil
}

func automationStructuralWarnings(c Converter, v *ent.AutomationVersion) []siteapi.AutomationStructuralWarning {
	return c.AutomationStructuralWarningsToResources(automations.StructuralWarnings(v))
}

func structuralWarningSetting(c Converter, setting automations.WarningSetting) siteapi.OptAutomationWarningSetting {
	return convert.OptVia[siteapi.OptAutomationWarningSetting](lo.EmptyableToPtr(setting), c.AutomationWarningSetting)
}

// automationPath maps a version's steps into the typed path DTO, through the automations module's
// masked view of each step.
func automationPath(c Converter, steps automationstep.Path) (siteapi.AutomationPath, error) {
	view, err := automations.View(steps)
	if err != nil {
		return siteapi.AutomationPath{}, err
	}
	return c.AutomationPathToResource(view)
}

// automationStepViews wraps each Step's view of the root path in the arm of its kind (stepSum).
func automationStepViews(c Converter, views []automations.StepView) ([]siteapi.AutomationStep, error) {
	return lo.MapErr(views, func(v automations.StepView, _ int) (siteapi.AutomationStep, error) {
		sum, err := stepSum(c, v)
		return siteapi.AutomationStep{OneOf: sum}, err
	})
}

// pathStepViews wraps each Step's view of a fork's path in the arm of its kind (stepSum): the
// contract's union of a fork's path has the arms of the root's.
func pathStepViews(c Converter, views []automations.StepView) ([]siteapi.PathStep, error) {
	return lo.MapErr(views, func(v automations.StepView, _ int) (siteapi.PathStep, error) {
		sum, err := stepSum(c, v)
		if err != nil {
			return siteapi.PathStep{}, err
		}
		return siteapi.PathStep{OneOf: c.PathStepSum(sum)}, nil
	})
}

// splitPathStepViews wraps each Step's view of a Split's path in the arm of its kind (stepSum): the
// contract's union of a Split's path has the arms of the root's.
func splitPathStepViews(c Converter, views []automations.StepView) ([]siteapi.SplitPathStep, error) {
	return lo.MapErr(views, func(v automations.StepView, _ int) (siteapi.SplitPathStep, error) {
		sum, err := stepSum(c, v)
		if err != nil {
			return siteapi.SplitPathStep{}, err
		}
		return siteapi.SplitPathStep{OneOf: c.SplitPathStepSum(sum)}, nil
	})
}

// stepSum is the arm of the Step's view: a oneOf is beyond goverter, so only the switch is written
// here. A view with no arm fails the response, never shown as an empty Step.
func stepSum(c Converter, v automations.StepView) (siteapi.AutomationStepSum, error) {
	switch v := v.(type) {
	case automations.EmailView:
		return siteapi.NewEmailStepAutomationStepSum(c.EmailStepToResource(v)), nil
	case automations.TelegramView:
		return siteapi.NewTelegramStepAutomationStepSum(c.TelegramStepToResource(v)), nil
	case automations.SMSView:
		return siteapi.NewSMSStepAutomationStepSum(c.SmsStepToResource(v)), nil
	case automations.WhatsAppView:
		return siteapi.NewWhatsAppStepAutomationStepSum(c.WhatsAppStepToResource(v)), nil
	case automations.WaitView:
		return siteapi.NewWaitStepAutomationStepSum(c.WaitStepToResource(v)), nil
	case automations.WaitUntilView:
		w, err := c.WaitUntilStepToResource(v)
		if err != nil {
			return siteapi.AutomationStepSum{}, err
		}
		return siteapi.NewWaitUntilStepAutomationStepSum(w), nil
	case automations.TagView:
		// The module shows both tag kinds as one view; the union has an arm for each.
		switch v.Type {
		case automationstep.KindApplyTag:
			return siteapi.NewApplyTagStepAutomationStepSum(c.ApplyTagStepToResource(v)), nil
		case automationstep.KindRemoveTag:
			return siteapi.NewRemoveTagStepAutomationStepSum(c.RemoveTagStepToResource(v)), nil
		default:
			return siteapi.AutomationStepSum{}, fmt.Errorf("a tag step view of kind %q has no arm", v.Type)
		}
	case automations.HTTPView:
		return siteapi.NewHTTPStepAutomationStepSum(c.HttpStepToResource(v)), nil
	case automations.EndView:
		return siteapi.NewEndStepAutomationStepSum(c.EndStepToResource(v)), nil
	case automations.EnrollView:
		return siteapi.NewEnrollStepAutomationStepSum(c.EnrollStepToResource(v)), nil
	case automations.SetFieldView:
		return setFieldStepSum(v), nil
	case automations.NotifyView:
		return notifyStepSum(v), nil
	case automations.OptOutView:
		return optOutStepSum(c, v), nil
	case automations.BranchView:
		b, err := c.BranchStepToResource(v)
		if err != nil {
			return siteapi.AutomationStepSum{}, err
		}
		return siteapi.NewBranchStepAutomationStepSum(b), nil
	case automations.SplitView:
		sp, err := c.SplitStepToResource(v)
		if err != nil {
			return siteapi.AutomationStepSum{}, err
		}
		return siteapi.NewSplitStepAutomationStepSum(sp), nil
	case automations.WaitForEventView:
		w, err := c.WaitForEventStepToResource(v)
		if err != nil {
			return siteapi.AutomationStepSum{}, err
		}
		return siteapi.NewWaitForEventStepAutomationStepSum(w), nil
	default:
		return siteapi.AutomationStepSum{}, fmt.Errorf("the step view %T has no arm", v)
	}
}

// optAutomationPath is a Branch's unknown path, absent for none.
func optAutomationPath(c Converter, v *automations.PathView) (siteapi.OptAutomationPath, error) {
	if v == nil {
		return siteapi.OptAutomationPath{}, nil
	}
	p, err := c.AutomationPathToResource(*v)
	if err != nil {
		return siteapi.OptAutomationPath{}, err
	}
	return siteapi.NewOptAutomationPath(p), nil
}

// branchCondition maps a Branch path's Condition into the typed DTO.
func branchCondition(g conditiontree.Branch) (siteapi.BranchCondition, error) {
	return convert.Document[siteapi.BranchCondition](g)
}

// The discriminators of the Step arms.
func emailStepType(automationstep.Kind) siteapi.EmailStepType { return siteapi.EmailStepTypeEmail }
func telegramStepType(automationstep.Kind) siteapi.TelegramStepType {
	return siteapi.TelegramStepTypeTelegram
}
func smsStepType(automationstep.Kind) siteapi.SMSStepType { return siteapi.SMSStepTypeSMS }
func whatsAppStepType(automationstep.Kind) siteapi.WhatsAppStepType {
	return siteapi.WhatsAppStepTypeWhatsapp
}
func waitStepType(automationstep.Kind) siteapi.WaitStepType { return siteapi.WaitStepTypeWait }
func waitUntilStepType(automationstep.Kind) siteapi.WaitUntilStepType {
	return siteapi.WaitUntilStepTypeWaitUntil
}
func waitUntilTimeOfDayForm(automationstep.TimeOfDay) siteapi.WaitUntilTimeOfDayForm {
	return siteapi.WaitUntilTimeOfDayFormTimeOfDay
}

// waitUntilMoment is the arm of a Wait until's moment: a oneOf is beyond goverter, so only the
// switch is written here. A moment with no arm fails the response.
func waitUntilMoment(c Converter, u automationstep.Until) (siteapi.WaitUntilMoment, error) {
	switch u := u.(type) {
	case automationstep.TimeOfDay:
		return siteapi.WaitUntilMoment{OneOf: siteapi.NewWaitUntilTimeOfDayWaitUntilMomentSum(c.WaitUntilTimeOfDayToResource(u))}, nil
	case automationstep.OnDate:
		return siteapi.WaitUntilMoment{OneOf: siteapi.NewWaitUntilDateWaitUntilMomentSum(c.WaitUntilDateToResource(u.Date))}, nil
	case nil:
		return siteapi.WaitUntilMoment{}, errors.New("a wait until without a moment")
	}
	return siteapi.WaitUntilMoment{}, fmt.Errorf("the moment %T has no arm", u)
}

func applyTagStepType(automationstep.Kind) siteapi.ApplyTagStepType {
	return siteapi.ApplyTagStepTypeApplyTag
}
func removeTagStepType(automationstep.Kind) siteapi.RemoveTagStepType {
	return siteapi.RemoveTagStepTypeRemoveTag
}
func httpStepType(automationstep.Kind) siteapi.HTTPStepType { return siteapi.HTTPStepTypeHTTP }
func enrollStepType(automationstep.Kind) siteapi.EnrollStepType {
	return siteapi.EnrollStepTypeEnroll
}
func endStepType(automationstep.Kind) siteapi.EndStepType { return siteapi.EndStepTypeEnd }
func branchStepType(automationstep.Kind) siteapi.BranchStepType {
	return siteapi.BranchStepTypeBranch
}
func splitStepType(automationstep.Kind) siteapi.SplitStepType {
	return siteapi.SplitStepTypeSplit
}
func waitForEventStepType(automationstep.Kind) siteapi.WaitForEventStepType {
	return siteapi.WaitForEventStepTypeWaitForEvent
}
func stepName(name string) siteapi.StepName { return siteapi.StepName(name) }

// waitForEventAwaits is the arm of what a Wait for event waits for: a oneOf is beyond goverter, so
// only the switch is written here. One with no arm fails the response.
func waitForEventAwaits(c Converter, a automationstep.Awaits) (siteapi.WaitForEventAwaits, error) {
	switch a := a.(type) {
	case automationstep.AwaitedEvent:
		ev, err := awaitedEvent(a)
		if err != nil {
			return siteapi.WaitForEventAwaits{}, err
		}
		return siteapi.WaitForEventAwaits{OneOf: siteapi.NewAwaitedEventWaitForEventAwaitsSum(ev)}, nil
	case automationstep.AwaitedMessage:
		m := siteapi.AwaitedMessage{Kind: siteapi.AwaitedMessageKindMessage, Step: siteapi.StepID(a.Step), Engagement: c.MessageEngagementToResource(a.Engagement)}
		return siteapi.WaitForEventAwaits{OneOf: siteapi.NewAwaitedMessageWaitForEventAwaitsSum(m)}, nil
	case nil:
	}
	return siteapi.WaitForEventAwaits{}, errors.New("a wait for event that awaits nothing")
}

// awaitedEvent maps a Wait for event's Event matchers and its Condition into the typed DTO, each
// checked as a stored Condition is (convert.Document).
func awaitedEvent(a automationstep.AwaitedEvent) (siteapi.AwaitedEvent, error) {
	ev := siteapi.AwaitedEvent{Kind: siteapi.AwaitedEventKindEvent, Matchers: make([]siteapi.WaitEventMatcher, len(a.Matchers))}
	for i, m := range a.Matchers {
		selection, err := convert.Document[siteapi.AutomationWaitSelection](m.Selection())
		if err != nil {
			return siteapi.AwaitedEvent{}, err
		}
		filter, err := eventFilter(m.Filter)
		if err != nil {
			return siteapi.AwaitedEvent{}, err
		}
		ev.Matchers[i] = siteapi.WaitEventMatcher{Selection: selection, Filter: filter}
	}
	if a.Condition != nil {
		cond, err := convert.Document[siteapi.WaitForEventCondition](*a.Condition)
		if err != nil {
			return siteapi.AwaitedEvent{}, err
		}
		ev.Condition = siteapi.NewOptWaitForEventCondition(cond)
	}
	return ev, nil
}

// segmentCondition maps a Segment's Condition into the typed DTO. A stored Condition is checked when it
// is written, so one that does not decode is a broken row, and it fails the response.
func segmentCondition(g conditiontree.Segment) (siteapi.SegmentCondition, error) {
	return convert.Document[siteapi.SegmentCondition](g)
}

// automationTrigger maps a version's Trigger into the typed DTO by its kind: an Event matcher whose
// filter is checked as a stored Condition is (convert.Document).
func automationTrigger(c Converter, v *ent.AutomationVersion) (siteapi.AutomationTrigger, error) {
	switch t := automations.TriggerOf(v).(type) {
	case automations.DateTrigger:
		return siteapi.AutomationTrigger{OneOf: siteapi.NewDateTriggerAutomationTriggerSum(c.DateTriggerToResource(t.Date))}, nil
	case automations.EventTrigger:
		selection, err := convert.Document[siteapi.AutomationStartSelection](t.Matcher.Selection())
		if err != nil {
			return siteapi.AutomationTrigger{}, err
		}
		ev := siteapi.EventTrigger{
			Kind: siteapi.EventTriggerKindEvent, Selection: selection,
			EntryPolicy: c.EntryPolicyToResource(v.EntryPolicy), CooldownHours: siteapi.EntryCooldownHours(narrow.Int32(automations.CooldownHours(v))),
			EnrollmentKey: lo.FromPtr(v.EnrollmentKey),
		}
		ev.Filter, err = eventFilter(t.Matcher.Filter)
		if err != nil {
			return siteapi.AutomationTrigger{}, err
		}
		return siteapi.AutomationTrigger{OneOf: siteapi.NewEventTriggerAutomationTriggerSum(ev)}, nil
	}
	return siteapi.AutomationTrigger{}, fmt.Errorf("version %d has a trigger of no kind", v.ID)
}

func dateTriggerKind(datetrigger.Date) siteapi.DateTriggerKind { return siteapi.DateTriggerKindDate }
func waitUntilDateForm(datetrigger.Date) siteapi.WaitUntilDateForm {
	return siteapi.WaitUntilDateFormDate
}

// dateOffsetDays is a date's offset in days, within the contract's bound when it was stored.
func dateOffsetDays(days int) siteapi.DateOffsetDays {
	return siteapi.DateOffsetDays(narrow.Int32(days))
}

// dateField maps a date Trigger's field into the typed DTO by its kind. A stored field is checked
// when it is written, so a kind it does not know is the birthday's never.
func dateField(f datetrigger.Field) siteapi.DateField {
	switch f.Kind {
	case datetrigger.CustomField:
		return siteapi.DateField{OneOf: siteapi.NewCustomFieldDateFieldDateFieldSum(siteapi.CustomFieldDateField{
			Kind: siteapi.CustomFieldDateFieldKindCustomField, Key: f.Key,
		})}
	case datetrigger.Birthday:
	}
	return siteapi.DateField{OneOf: siteapi.NewBirthdayDateFieldDateFieldSum(siteapi.BirthdayDateField{Kind: siteapi.BirthdayDateFieldKindBirthday})}
}

func automationExits(c Converter, v *ent.AutomationVersion) ([]siteapi.AutomationExitMatcher, error) {
	return c.AutomationExitsToResources(automations.ExitsOf(v))
}

// eventFilter decodes a matcher’s stored Condition into the typed Event filter.
func eventFilter(filter *conditiontree.EventFilter) (siteapi.OptEventFilter, error) {
	if filter == nil {
		return siteapi.OptEventFilter{}, nil
	}
	f, err := convert.Document[siteapi.EventFilter](*filter)
	if err != nil {
		return siteapi.OptEventFilter{}, err
	}
	return siteapi.NewOptEventFilter(f), nil
}

func optTrue(value bool) siteapi.OptBool {
	if value {
		return siteapi.NewOptBool(true)
	}
	return siteapi.OptBool{}
}

func automationExitSelection(m eventmatcher.Matcher) (siteapi.AutomationExitSelection, error) {
	return convert.Document[siteapi.AutomationExitSelection](m.Selection())
}

func eventMatcher(m eventmatcher.Matcher) (siteapi.EventMatcher, error) {
	f, err := eventFilter(m.Filter)
	if err != nil {
		return siteapi.EventMatcher{}, err
	}
	selection, err := convert.Document[siteapi.AutomationGoalSelection](m.Selection())
	return siteapi.EventMatcher{Selection: selection, Filter: f}, err
}

// resultMatcher maps a Result's matcher into the typed DTO.
func resultMatcher(m eventmatcher.Matcher) (siteapi.ResultMatcher, error) {
	f, err := eventFilter(m.Filter)
	if err != nil {
		return siteapi.ResultMatcher{}, err
	}
	selection, err := convert.Document[siteapi.WorkspaceResultSelection](m.Selection())
	return siteapi.ResultMatcher{Selection: selection, Filter: f}, err
}

// ResultMatchers maps the matchers suggested for the Results list.
func ResultMatchers(matchers []eventmatcher.Matcher) ([]siteapi.ResultMatcher, error) {
	out := make([]siteapi.ResultMatcher, len(matchers))
	for i, m := range matchers {
		var err error
		if out[i], err = resultMatcher(m); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// automationGoal maps a version's goal event into the typed DTO: null when there is none.
func automationGoal(goal *eventmatcher.Matcher) (siteapi.NilEventMatcher, error) {
	if goal == nil {
		return siteapi.NilEventMatcher{Null: true}, nil
	}
	m, err := eventMatcher(*goal)
	if err != nil {
		return siteapi.NilEventMatcher{}, err
	}
	return siteapi.NewNilEventMatcher(m), nil
}

// ruleCondition maps a Rule's Condition into the typed DTO, failing as segmentCondition does.
func ruleCondition(g conditiontree.Rule) (siteapi.RuleCondition, error) {
	return convert.Document[siteapi.RuleCondition](g)
}

// optSyncRunError leaves the failure of a run that had none out.
func optSyncRunError(c Converter, v *connections.SyncRunError) siteapi.OptSyncRunError {
	if v == nil {
		return siteapi.OptSyncRunError{}
	}
	return siteapi.NewOptSyncRunError(siteapi.SyncRunError{
		Code: c.SyncRunErrorCodeToResource(v.Code), Action: c.SyncRunActionToResource(v.Action),
	})
}

// optSkippedRecord leaves the last skipped record of a run that took them all out.
func optSkippedRecord(c Converter, v *syncedrecords.SkippedRecord) siteapi.OptSyncRunSkippedRecord {
	if v == nil {
		return siteapi.OptSyncRunSkippedRecord{}
	}
	return siteapi.NewOptSyncRunSkippedRecord(siteapi.SyncRunSkippedRecord{ID: v.ID, Reason: c.SyncRunSkipReasonToResource(v.Reason)})
}

func optTimestamp(v *time.Time) siteapi.OptTimestamp {
	return siteapi.NewOptTimestampFromPtr((*siteapi.Timestamp)(v))
}

func optInt32(v *int) siteapi.OptInt32 {
	return siteapi.NewOptInt32FromPtr(convert.Int32Ptr(v))
}

// optConsentDecision is a User's current answer to an optional consent, absent with none; it is
// never `shown`, which only a notice is.
func optConsentDecision(c Converter, v *consentdecision.Decision) siteapi.OptSiteOptionalConsentDecision {
	return convert.OptVia[siteapi.OptSiteOptionalConsentDecision](v, c.OptionalConsentDecisionToResource)
}

func optTrackingReason(c Converter, v *trackinghost.Reason) siteapi.OptTrackingReason {
	return convert.OptVia[siteapi.OptTrackingReason](v, c.TrackingReasonToResource)
}

// nilMailboxProvider is null on the row of the domains not yet looked up.
func nilMailboxProvider(c Converter, v *mailboxproviders.Provider) siteapi.NilMailboxProvider {
	return convert.NilVia[siteapi.NilMailboxProvider](v, c.MailboxProviderToResource)
}

// nilRate is null on the row of a provider that reports no complaints.
func nilRate(c Converter, v *ratio.Rate) siteapi.NilRateTriple {
	return convert.NilVia[siteapi.NilRateTriple](v, c.RateToTriple)
}

// nilSkippedReason is absent on every message but a skipped one, and on a row whose stored reason
// the closed list does not name.
func nilSkippedReason(c Converter, v *skipreason.Reason) siteapi.NilSkippedReason {
	return convert.NilVia[siteapi.NilSkippedReason](skipreason.Listed(v), c.SkippedReasonToResource)
}

func optEnrollmentExitReason(c Converter, v *runstate.ExitReason) siteapi.OptEnrollmentExitReason {
	return convert.OptVia[siteapi.OptEnrollmentExitReason](v, c.EnrollmentExitReasonToResource)
}

// optDeferralCause is absent on everything that does not wait.
func optDeferralCause(c Converter, v *deferralcause.Cause) siteapi.OptDeferralCause {
	return convert.OptVia[siteapi.OptDeferralCause](v, c.DeferralCauseToResource)
}

// tagNames lists the names of a contact's loaded tags, in the order they were read.
func tagNames(tags []*ent.Tag) []string {
	return lo.Map(tags, func(t *ent.Tag, _ int) string { return t.Name })
}

// timestampOf renders a time the schema keeps nullable but the contract always shows.
func timestampOf(t *time.Time) siteapi.Timestamp {
	if t == nil {
		return siteapi.Timestamp{}
	}
	return siteapi.Timestamp(*t)
}

// eraseAt is the date a discarded Workspace's data will be erased.
func eraseAt(discardedAt *time.Time) siteapi.Timestamp {
	if discardedAt == nil {
		return siteapi.Timestamp{}
	}
	return siteapi.Timestamp(workspaces.EraseDate(*discardedAt))
}

// nilEraseAt is eraseAt, null for a live Workspace.
func nilEraseAt(discardedAt *time.Time) siteapi.NilTimestamp {
	if discardedAt == nil {
		return siteapi.NilTimestamp{Null: true}
	}
	return siteapi.NewNilTimestamp(eraseAt(discardedAt))
}

// pendingEmail is a pending Invitation's address; the API lists and looks up pending ones alone,
// and only an accepted one has none.
func pendingEmail(email *emailaddress.Address) siteapi.EmailAddress {
	return siteapi.EmailAddress(lo.FromPtr(email))
}

// sentByOrganization says whether the Organization sent the Invitation (ADR 0411).
func sentByOrganization(inv *ent.Invitation) bool {
	return inv.Source != invitationsource.Workspace
}

// inviterEmail is the inviting User's address when the inviter edge is loaded.
func inviterEmail(inv *ent.Invitation) siteapi.NilString {
	if inv.Edges.Inviter == nil {
		return siteapi.NilString{Null: true}
	}
	return siteapi.NewNilString(inv.Edges.Inviter.Email.String())
}

// enrollmentOccurrence is the occurrence of a date Trigger the enrollment was made for (ADR 0126):
// its anniversary year, or a once date's one occurrence; absent for one an Event or a rule began.
func enrollmentOccurrence(stored *datetrigger.StoredOccurrence) siteapi.OptEnrollmentOccurrence {
	if stored == nil {
		return siteapi.OptEnrollmentOccurrence{}
	}
	var sum siteapi.EnrollmentOccurrenceSum
	switch o := stored.Occurrence().(type) {
	case datetrigger.Yearly:
		sum = siteapi.NewYearlyEnrollmentOccurrenceEnrollmentOccurrenceSum(siteapi.YearlyEnrollmentOccurrence{
			Recurrence: siteapi.YearlyEnrollmentOccurrenceRecurrenceYearly, Year: count(o.Year),
		})
	case datetrigger.Once:
		sum = siteapi.NewOnceEnrollmentOccurrenceEnrollmentOccurrenceSum(siteapi.OnceEnrollmentOccurrence{
			Recurrence: siteapi.OnceEnrollmentOccurrenceRecurrenceOnce,
		})
	}
	return siteapi.NewOptEnrollmentOccurrence(siteapi.EnrollmentOccurrence{OneOf: sum})
}

// enrollmentAwaited is what the enrollment keeps of the Events its Wait for event Steps arrived on
// (ADR 0136), by name; empty once it ended.
func enrollmentAwaited(c Converter, r ent.AutomationRun) []siteapi.KeptEvent {
	return c.KeptEventsToResources(automations.KeptEvents(&r))
}

// awaitedProperties is a kept Event's properties, an empty object when it kept none.
func awaitedProperties(m map[string]any) siteapi.JSONObject {
	return convert.RawObject[siteapi.JSONObject](m)
}

// enrollmentHTTP is what the enrollment keeps of the responses its HTTP steps received (ADR 0161),
// by name: empty unless it was read with them, and once it ended.
func enrollmentHTTP(c Converter, r ent.AutomationRun) []siteapi.KeptResponse {
	return c.KeptResponsesToResources(automations.KeptResponses(&r))
}

// keptBody is the JSON object a kept response carried, absent when its body was dropped; a kept
// empty object is present and empty.
func keptBody(m map[string]any) siteapi.OptJSONObject {
	if m == nil {
		return siteapi.OptJSONObject{}
	}
	body := convert.RawObject[siteapi.JSONObject](m)
	if body == nil {
		body = siteapi.JSONObject{}
	}
	return siteapi.NewOptJSONObject(body)
}

// keptDropped is why a kept response's body was dropped, absent when it was kept.
func keptDropped(c Converter, d *automationstep.BodyDropped) siteapi.OptHTTPBodyDropped {
	return convert.OptVia[siteapi.OptHTTPBodyDropped](d, c.BodyDroppedToResource)
}

// enrollmentFailure is the enrollment's failure detail; absent unless it failed.
func enrollmentFailure(c Converter, r ent.AutomationRun) siteapi.OptEnrollmentFailure {
	if r.FailureKind == nil {
		return siteapi.OptEnrollmentFailure{}
	}
	return siteapi.NewOptEnrollmentFailure(siteapi.EnrollmentFailure{
		Kind:    c.EnrollmentFailureKindToResource(*r.FailureKind),
		Status:  optInt32(r.FailureStatus),
		Excerpt: siteapi.NewOptStringFromPtr(r.FailureExcerpt),
	})
}

// joinDomainRecord is the TXT record the Owner publishes to prove the domain.
func joinDomainRecord(d ent.JoinDomain) siteapi.DNSRecord {
	rec := joindomains.RecordOf(&d)
	return siteapi.DNSRecord{Type: siteapi.DNSRecordTypeTXT, Host: rec.Host, Value: rec.Value}
}

func joinDomainVerified(d ent.JoinDomain) bool { return joindomains.Verified(&d) }

func dnsRecordType(sendingdomains.Record) siteapi.DNSRecordType {
	return siteapi.DNSRecordTypeTXT
}

func cnameRecordType(trackingdomains.Record) siteapi.CnameRecordType {
	return siteapi.CnameRecordTypeCNAME
}

// brandKitUpdatedAt is set only once the Brand kit has been saved.
func brandKitUpdatedAt(k brandkits.Kit) siteapi.NilTimestamp {
	if !k.Saved {
		return siteapi.NilTimestamp{Null: true}
	}
	return siteapi.NewNilTimestamp(siteapi.Timestamp(k.UpdatedAt))
}

func auditDiff(d map[string]jx.Raw) siteapi.NilJSONObject {
	return convert.NilObject[siteapi.NilJSONObject](siteapi.JSONObject(d))
}

// webhookFailure is the endpoint's failure state; it is absent while the endpoint is healthy.
func webhookFailure(c Converter, e *ent.WebhookEndpoint) siteapi.OptWebhookFailure {
	f, failing := webhookendpoints.FailureOf(e)
	if !failing {
		return siteapi.OptWebhookFailure{}
	}
	return siteapi.NewOptWebhookFailure(siteapi.WebhookFailure{
		ConsecutiveFailures: narrow.Int32(f.ConsecutiveFailures),
		Since:               siteapi.Timestamp(f.Since),
		LastFailureAt:       siteapi.Timestamp(f.LastFailureAt),
		Kind:                c.WebhookErrorKindToResource(f.Kind),
		Status:              optInt32(f.Status),
	})
}

// optStatus is the HTTP status of a test send, absent when the receiver was never reached.
func optStatus(status int) siteapi.OptInt32 {
	return convert.OptNonZero[siteapi.OptInt32](narrow.Int32(status))
}

// optWebhookErrorKindOf is the kind of a failed test send, absent when it was delivered.
func optWebhookErrorKindOf(c Converter, kind webhookerror.Kind) siteapi.OptWebhookErrorKind {
	return convert.OptVia[siteapi.OptWebhookErrorKind](lo.EmptyableToPtr(kind), c.WebhookErrorKindToResource)
}

func optWebhookErrorKind(c Converter, v *webhookerror.Kind) siteapi.OptWebhookErrorKind {
	return convert.OptVia[siteapi.OptWebhookErrorKind](v, c.WebhookErrorKindToResource)
}

// optWebhookDisabledReason is why the endpoint turned itself off; absent otherwise.
func optWebhookDisabledReason(c Converter, v *webhookdisabled.Reason) siteapi.OptWebhookDisabledReason {
	return convert.OptVia[siteapi.OptWebhookDisabledReason](v, c.WebhookDisabledReasonToResource)
}

// omitEmpty is unset for an empty value, so redacted optional fields are omitted.
func omitEmpty(s string) siteapi.NilString {
	return convert.NilNonZero[siteapi.NilString](s)
}

// sendingDomainVerified derives the verified flag from the verified and lost moments.
func sendingDomainVerified(d *ent.SendingDomain) bool { return sendingdomains.IsVerified(d) }

// ruleVersionOrNull is a version of the Rule, or null when it has none.
func ruleVersionOrNull(c Converter, v *ent.RuleVersion) (siteapi.NilSiteRuleVersion, error) {
	if v == nil {
		return siteapi.NilSiteRuleVersion{Null: true}, nil
	}
	version, err := c.RuleVersionToResource(v)
	if err != nil {
		return siteapi.NilSiteRuleVersion{}, err
	}
	return siteapi.NewNilSiteRuleVersion(version), nil
}

// ruleEdited is the version an edit of the Rule starts from: its draft, else its live version. A
// Rule always has one of them (its draft from its creation on).
func ruleEdited(r *ent.Rule) *ent.RuleVersion {
	if r.DraftVersion() != nil {
		return r.DraftVersion()
	}
	return r.LiveVersion()
}

// ruleEditedTriggerEvents are the Trigger events of the version an edit of the Rule starts from.
func ruleEditedTriggerEvents(r *ent.Rule) ([]siteapi.RuleTriggerEvent, error) {
	return ruleTriggerEvents(ruleEdited(r))
}

// ruleEditedCondition is the Condition of the version an edit of the Rule starts from.
func ruleEditedCondition(r *ent.Rule) (siteapi.RuleCondition, error) {
	return ruleCondition(ruleEdited(r).Condition)
}

// ruleEditedActions are the Actions of the version an edit of the Rule starts from.
func ruleEditedActions(c Converter, r *ent.Rule) []siteapi.SiteRuleAction {
	return ruleActions(c, ruleEdited(r).Actions)
}

// ruleActionDetail is what a Rule's Action says of how it ended, in the Instance's language (ADR 0381).
func ruleActionDetail(r ruleaction.Result) siteapi.OptString {
	return optNonEmpty(rulewords.Detail(r, i18n.Instance()))
}

// optNonEmpty is a text that is absent when empty.
func optNonEmpty(s string) siteapi.OptString {
	return convert.OptNonZero[siteapi.OptString](s)
}

// ruleActions maps a Rule's Actions into the typed DTO, each with the fields of every kind (ADR
// 0206): those its kind does not use are blank, and so are an http Action's URL, header values and
// signing secret, which never leave the server.
func ruleActions(c Converter, actions []ruleaction.Action) []siteapi.SiteRuleAction {
	return lo.Map(actions, func(a ruleaction.Action, _ int) siteapi.SiteRuleAction {
		out := siteapi.SiteRuleAction{
			Type:         c.RuleActionTypeToResource(a.Type),
			Tag:          a.Tag,
			AutomationID: siteapi.NilEntityID{Null: true},
			Headers:      []siteapi.SiteRuleHTTPHeader{},
			// A Member who left is still listed: the frontend shows them as a Member who left.
			MembershipIds: []siteapi.EntityID{},
			ValueKind:     siteapi.SetFieldValueKindLiteral,
			// A new Action's defaults, which a record_opt_out Action replaces below.
			OptOutChannel:      siteapi.ChannelStateChannelEmail,
			OptOutSourceKind:   siteapi.SendingSourceKindEverything,
			OptOutAutomationID: siteapi.NilEntityID{Null: true},
			OptOutTopicID:      siteapi.NilEntityID{Null: true},
		}
		if a.Type == ruleaction.RecordOptOut {
			out.OptOutChannel = c.ChannelStateChannelToResource(a.Channel)
			out.OptOutSourceKind = c.SendingSourceKindToResource(a.SendingSource.Kind())
			if id, isAutomation := a.SendingSource.AutomationID(); isAutomation {
				out.OptOutAutomationID = siteapi.NewNilEntityID(convert.ID[siteapi.EntityID](id))
			}
			if id, isTopic := a.SendingSource.TopicID(); isTopic {
				out.OptOutTopicID = siteapi.NewNilEntityID(convert.ID[siteapi.EntityID](id))
			}
		}
		if a.Type == ruleaction.SetField {
			out.Field, out.ValueKind, out.Literal, out.PropertyKey = a.Field, siteSetValueKind(a.Value.Kind), convert.RawOf(a.Value.Literal), a.Value.Key
		}
		if a.Type == ruleaction.Notify {
			out.MembershipIds, out.Text = convert.IDs[siteapi.EntityID](a.MembershipIDs), a.Text
		}
		if a.Type == ruleaction.Enroll {
			out.AutomationID = siteapi.NewNilEntityID(convert.ID[siteapi.EntityID](a.AutomationID))
		}
		if a.Type == ruleaction.HTTP {
			out.ID, out.Body, out.HasSecret = a.ID, a.Body, a.Secret != ""
			out.Headers = lo.Map(a.Headers, func(h httpspec.Header, _ int) siteapi.SiteRuleHTTPHeader {
				return siteapi.SiteRuleHTTPHeader{Name: h.Name}
			})
		}
		return out
	})
}

// siteSetValueKind is the kind of what a Set field writes as the frontend's flat Action names it.
func siteSetValueKind(k ruleaction.ValueKind) siteapi.SetFieldValueKind {
	switch k {
	case ruleaction.Clear:
		return siteapi.SetFieldValueKindClear
	case ruleaction.Property:
		return siteapi.SetFieldValueKindProperty
	case ruleaction.Literal:
	}
	return siteapi.SetFieldValueKindLiteral
}

func nilConsentReturnVia(value string) siteapi.NilConsentReturnVia {
	via, ok := convert.ParseEnum[siteapi.ConsentReturnVia](value)
	if !ok {
		return siteapi.NilConsentReturnVia{Null: true}
	}
	return siteapi.NewNilConsentReturnVia(via)
}

// contactEmailVerification is null exactly when the Contact's email address is not verified.
func contactEmailVerification(c Converter, source *ent.Contact) siteapi.NilSiteEmailVerification {
	return convert.NilVia[siteapi.NilSiteEmailVerification](contacts.VerificationOf(source), c.EmailVerificationToResource)
}

func nilConsentConnection(c Converter, source *ent.Connection) siteapi.NilConsentConnection {
	if source == nil {
		return siteapi.NilConsentConnection{Null: true}
	}
	return siteapi.NewNilConsentConnection(c.ConsentConnectionToResource(source))
}

func nilEmailVerifiedVia(c Converter, v *emailverifiedvia.Via) siteapi.NilEmailVerifiedVia {
	return convert.NilVia[siteapi.NilEmailVerifiedVia](v, c.EmailVerifiedViaToResource)
}

func nilOptOutVia(c Converter, v *unsubscribevia.Via) siteapi.NilOptOutVia {
	return convert.NilVia[siteapi.NilOptOutVia](v, c.OptOutViaToResource)
}

func nilEngagementTrackingProvenance(c Converter, v *engagementtracking.Provenance) siteapi.NilEngagementTrackingProvenance {
	return convert.NilVia[siteapi.NilEngagementTrackingProvenance](v, c.EngagementTrackingProvenanceToResource)
}

func nilHoldReason(c Converter, v *holdreason.Reason) siteapi.NilHoldReason {
	return convert.NilVia[siteapi.NilHoldReason](v, c.HoldReasonToResource)
}

// customFieldConditionTests is what a Condition may ask of a Custom field of the type: the
// Condition's table, listed so a client offers what the server takes.
func customFieldConditionTests(c Converter, t customfieldtype.Type) siteapi.CustomFieldConditionTests {
	return c.ConditionTestsToResource(condition.CustomFieldTests(t))
}

// nilAttentionSubject is the object an attention item is about, absent for the Workspace's own.
func nilAttentionSubject(c Converter, v *needsattentionreport.Subject) siteapi.NilSiteAttentionSubject {
	return convert.NilVia[siteapi.NilSiteAttentionSubject](v, func(s needsattentionreport.Subject) siteapi.SiteAttentionSubject {
		return attentionSubject(c, s)
	})
}

// attentionSubject is what an attention item is about in the arm of its type: a oneOf is beyond
// goverter, so only the switch is written here.
func attentionSubject(c Converter, s needsattentionreport.Subject) siteapi.SiteAttentionSubject {
	switch s.Type {
	case needsattentionreport.ObjectBroadcast:
		return siteapi.SiteAttentionSubject{OneOf: siteapi.NewSiteAttentionBroadcastSubjectSiteAttentionSubjectSum(c.AttentionBroadcastSubjectToResource(s))}
	case needsattentionreport.ObjectBroadcastSeries:
		return siteapi.SiteAttentionSubject{OneOf: siteapi.NewSiteAttentionBroadcastSeriesSubjectSiteAttentionSubjectSum(c.AttentionBroadcastSeriesSubjectToResource(s))}
	case needsattentionreport.ObjectSendingDomain:
		return siteapi.SiteAttentionSubject{OneOf: siteapi.NewSiteAttentionSendingDomainSubjectSiteAttentionSubjectSum(c.AttentionSendingDomainSubjectToResource(s))}
	case needsattentionreport.ObjectSendingDomainEnvelope:
		return siteapi.SiteAttentionSubject{OneOf: siteapi.NewSiteAttentionSendingDomainEnvelopeSubjectSiteAttentionSubjectSum(c.AttentionSendingDomainEnvelopeSubjectToResource(s))}
	case needsattentionreport.ObjectIntegration:
		return siteapi.SiteAttentionSubject{OneOf: siteapi.NewSiteAttentionIntegrationSubjectSiteAttentionSubjectSum(c.AttentionIntegrationSubjectToResource(s))}
	case needsattentionreport.ObjectConnection:
		return siteapi.SiteAttentionSubject{OneOf: siteapi.NewSiteAttentionConnectionSubjectSiteAttentionSubjectSum(c.AttentionConnectionSubjectToResource(s))}
	case needsattentionreport.ObjectAutomation:
		return siteapi.SiteAttentionSubject{OneOf: siteapi.NewSiteAttentionAutomationSubjectSiteAttentionSubjectSum(c.AttentionAutomationSubjectToResource(s))}
	case needsattentionreport.ObjectWebhookEndpoint:
		return siteapi.SiteAttentionSubject{OneOf: siteapi.NewSiteAttentionWebhookEndpointSubjectSiteAttentionSubjectSum(c.AttentionWebhookEndpointSubjectToResource(s))}
	case needsattentionreport.ObjectEventSource:
		return siteapi.SiteAttentionSubject{OneOf: siteapi.NewSiteAttentionEventSourceSubjectSiteAttentionSubjectSum(c.AttentionEventSourceSubjectToResource(s))}
	}
	return siteapi.SiteAttentionSubject{}
}

// attentionBroadcastType is the discriminator of a Broadcast subject's arm.
func attentionBroadcastType(needsattentionreport.ObjectType) siteapi.SiteAttentionBroadcastSubjectType {
	return siteapi.SiteAttentionBroadcastSubjectTypeBroadcast
}

// attentionBroadcastSeriesType is the discriminator of a Broadcast series subject's arm.
func attentionBroadcastSeriesType(needsattentionreport.ObjectType) siteapi.SiteAttentionBroadcastSeriesSubjectType {
	return siteapi.SiteAttentionBroadcastSeriesSubjectTypeBroadcastSeries
}

// attentionSendingDomainType is the discriminator of a Sending domain subject's arm.
func attentionSendingDomainType(needsattentionreport.ObjectType) siteapi.SiteAttentionSendingDomainSubjectType {
	return siteapi.SiteAttentionSendingDomainSubjectTypeSendingDomain
}

// attentionSendingDomainEnvelopeType is the discriminator of a Sending domain envelope subject's arm.
func attentionSendingDomainEnvelopeType(needsattentionreport.ObjectType) siteapi.SiteAttentionSendingDomainEnvelopeSubjectType {
	return siteapi.SiteAttentionSendingDomainEnvelopeSubjectTypeSendingDomainEnvelope
}

// attentionIntegrationType is the discriminator of an Integration subject's arm.
func attentionIntegrationType(needsattentionreport.ObjectType) siteapi.SiteAttentionIntegrationSubjectType {
	return siteapi.SiteAttentionIntegrationSubjectTypeIntegration
}

// attentionConnectionType is the discriminator of a Connection subject's arm.
func attentionConnectionType(needsattentionreport.ObjectType) siteapi.SiteAttentionConnectionSubjectType {
	return siteapi.SiteAttentionConnectionSubjectTypeConnection
}

// attentionAutomationType is the discriminator of an Automation subject's arm.
func attentionAutomationType(needsattentionreport.ObjectType) siteapi.SiteAttentionAutomationSubjectType {
	return siteapi.SiteAttentionAutomationSubjectTypeAutomation
}

// attentionWebhookEndpointType is the discriminator of a Webhook endpoint subject's arm.
func attentionWebhookEndpointType(needsattentionreport.ObjectType) siteapi.SiteAttentionWebhookEndpointSubjectType {
	return siteapi.SiteAttentionWebhookEndpointSubjectTypeWebhookEndpoint
}

func optAttentionProviderLimit(c Converter, v *needsattentionreport.ProviderLimit) siteapi.OptAttentionProviderLimit {
	return convert.OptVia[siteapi.OptAttentionProviderLimit](v, c.AttentionProviderLimitToResource)
}

func optReviewWarningConnection(c Converter, v *broadcasts.WarningConnection) siteapi.OptReviewWarningConnection {
	return convert.OptVia[siteapi.OptReviewWarningConnection](v, c.ReviewWarningConnectionToResource)
}

// optSplitTestSampleSize is a Split test's sample size, absent where a review has none.
func optSplitTestSampleSize(c Converter, v *broadcasts.SampleSize) siteapi.OptSplitTestSampleSize {
	return convert.OptVia[siteapi.OptSplitTestSampleSize](v, c.SplitTestSampleSizeToResource)
}

func optAttentionContentRefusals(c Converter, v *needsattentionreport.ContentRefusals) siteapi.OptAttentionContentRefusals {
	return convert.OptVia[siteapi.OptAttentionContentRefusals](v, c.AttentionContentRefusalsToResource)
}

// attentionEventSourceType is the discriminator of an Event source subject's arm.
func attentionEventSourceType(needsattentionreport.ObjectType) siteapi.SiteAttentionEventSourceSubjectType {
	return siteapi.SiteAttentionEventSourceSubjectTypeEventSource
}

// nilAttentionBounces is the hard bounces of a Broadcast held for them, absent on every other item.
func nilAttentionBounces(c Converter, v *needsattentionreport.Bounces) siteapi.NilAttentionBounces {
	return convert.NilVia[siteapi.NilAttentionBounces](v, c.AttentionBouncesToResource)
}

// warningRate is the rate of a deliverability warning, 0–1.
func warningRate(w reputation.Warning) float64 { return w.Rate() }

// nilAbuseWarning is the rate behind a deliverability warning, absent on every other item.
func nilAbuseWarning(c Converter, v *reputation.Warning) siteapi.NilAbuseWarning {
	return convert.NilVia[siteapi.NilAbuseWarning](v, c.AbuseWarningToResource)
}

func windowHours(d time.Duration) int32 { return narrow.Int32(d / time.Hour) }

// versionNumber is a Segment version's number (ADR 0316) as the contract carries it.
func versionNumber(v int64) siteapi.VersionNumber {
	return siteapi.VersionNumber(v)
}

// nilVersionNumber is the Segment version a use pinned (ADR 0316), null while it pins none.
func nilVersionNumber(v *int64) siteapi.NilVersionNumber {
	return convert.NilVia[siteapi.NilVersionNumber](v, versionNumber)
}

// optVersionNumber is the Segment version a review counted on (ADR 0316), absent for none.
func optVersionNumber(v *int64) siteapi.OptVersionNumber {
	return convert.OptVia[siteapi.OptVersionNumber](v, versionNumber)
}

// revision is a row's revision (ADR 0119) as the contract carries it.
func revision(v int64) siteapi.Revision {
	return siteapi.Revision(v)
}

// ownershipRecordType is the type of a Tracking domain's ownership record (ADR 0173).
func ownershipRecordType(trackingdomains.OwnershipRecord) siteapi.DNSRecordType {
	return siteapi.DNSRecordTypeTXT
}

// contactCsvExportURL is the path the browser follows to download a CSV export of Contacts: the
// contract's SiteContactCsvExports download under the /ui prefix (ADR 0138).
func contactCsvExportURL(l contactsexport.Link) string {
	return sitelinks.ContactCsvExportsDownload(strconv.FormatInt(l.WorkspaceID, 10), l.Token).String()
}

// envelopeMailFrom is an envelope's custom MAIL FROM, null for any other envelope.
func envelopeMailFrom(c Converter, v *messaging.MailFrom) siteapi.NilSendingDomainMailFrom {
	return convert.NilVia[siteapi.NilSendingDomainMailFrom](v, c.SendingDomainMailFromToResource)
}

// envelopePermission is the permission an unknown envelope needs, null for any other envelope.
func envelopePermission(v string) siteapi.NilString {
	if v == "" {
		return siteapi.NilString{Null: true}
	}
	return siteapi.NewNilString(v)
}

// envelopeCheckedAt is when an envelope was read, null when it never was.
func envelopeCheckedAt(v *time.Time) siteapi.NilTimestamp {
	return siteapi.NewNilTimestampFromPtr((*siteapi.Timestamp)(v))
}

// nilAuditCredential is an entry's credential, null when the entry stores none.
func nilAuditCredential(c Converter, v *auditlog.Credential) siteapi.NilAuditCredential {
	return convert.NilVia[siteapi.NilAuditCredential](v, c.AuditCredentialToResource)
}

// authorUser is an author's User: absent for the Workspace's API token. A deleted User still has
// the name it had.
func authorUser(c Converter, a ent.AuthorRecord) siteapi.OptAuthorUser {
	if a.UserName == "" {
		return siteapi.OptAuthorUser{}
	}
	return siteapi.NewOptAuthorUser(c.AuthorUserToResource(a.Author))
}

// authorToken is the token an author wrote with: absent for a User in the app.
func authorToken(c Converter, a ent.AuthorRecord) siteapi.OptAuthorToken {
	if a.TokenName == "" {
		return siteapi.OptAuthorToken{}
	}
	return siteapi.NewOptAuthorToken(c.AuthorTokenToResource(a.Author))
}

// authorClient is an Agent connection's client: absent for any other kind of author.
func authorClient(c Converter, a ent.AuthorRecord) siteapi.OptAuthorClient {
	if a.ClientName == "" {
		return siteapi.OptAuthorClient{}
	}
	return siteapi.NewOptAuthorClient(c.AuthorClientToResource(a.Author))
}

// reviewRefusals are the refusals a review lists, as the problem of each would word them (ADR 0272).
func reviewRefusals(rs []broadcasts.Refusal) []siteapi.SiteReviewRefusal {
	return lo.Map(rs, func(r broadcasts.Refusal, _ int) siteapi.SiteReviewRefusal { return siteerror.ReviewRefusal(r.Err) })
}

// lintMessage is a finding's message in the frontend's language.
func lintMessage(f emailrender.Finding) string { return f.MessageIn(i18n.Instance()) }

// optLintFinding is the lint finding behind a Content check, absent for any other warning.
func optLintFinding(c Converter, f *emailrender.Finding) siteapi.OptLintFinding {
	return convert.OptVia[siteapi.OptLintFinding](f, c.LintFindingToResource)
}

// optAuthor is an author that may be absent: the review's Segment author.
func optAuthor(c Converter, a *ent.AuthorRecord) siteapi.OptAuthor {
	return convert.OptVia[siteapi.OptAuthor](a, c.AuthorToResource)
}

// versionAuthor is who made a Segment version, null for a version nobody wrote (ADR 0316).
func versionAuthor(c Converter, v *ent.SegmentVersion) siteapi.NilAuthor {
	record, ok := v.Record()
	if !ok {
		return siteapi.NilAuthor{Null: true}
	}
	return siteapi.NewNilAuthor(c.AuthorToResource(record))
}

// listedSegmentAuthors is segmentAuthors of a Segment of the list.
func listedSegmentAuthors(c Converter, s *ent.Segment) []siteapi.Author {
	return segmentAuthors(c, s.Edges.Authors)
}

// segmentAuthors are the loaded authors of a Segment, earliest first.
func segmentAuthors(c Converter, rows []*ent.SegmentAuthor) []siteapi.Author {
	return c.AuthorsToResources(lo.Map(rows, func(r *ent.SegmentAuthor, _ int) ent.AuthorRecord { return r.Record() }))
}

// templateAuthors are the loaded authors of a Template, earliest first.
func templateAuthors(c Converter, rows []*ent.EmailTemplateAuthor) []siteapi.Author {
	return c.AuthorsToResources(lo.Map(rows, func(r *ent.EmailTemplateAuthor, _ int) ent.AuthorRecord { return r.Record() }))
}

func workspaceAddress(c Converter, ws *ent.Workspace) siteapi.NilSitePostalAddress {
	return convert.NilVia[siteapi.NilSitePostalAddress](workspaces.PostalAddress(ws), c.AddressToResource)
}

// workspaceOrganization is the Organization the Workspace belongs to (ADR 0411), null while the
// release before made it and it is not placed yet.
func workspaceOrganization(_ Converter, sum workspaceview.Summary) siteapi.NilSiteWorkspaceOrganization {
	if sum.Organization == nil {
		return siteapi.NilSiteWorkspaceOrganization{Null: true}
	}
	return siteapi.NewNilSiteWorkspaceOrganization(siteapi.SiteWorkspaceOrganization{
		ID:   convert.ID[siteapi.EntityID](sum.Organization.ID),
		Name: sum.Organization.Name,
	})
}

// consentStatement is the Workspace's Consent statement (ADR 0268), null until stated.
func consentStatement(_ Converter, sum workspaceview.Summary) siteapi.NilSiteConsentStatement {
	if sum.Workspace.ConsentStatedAt == nil {
		return siteapi.NilSiteConsentStatement{Null: true}
	}
	return siteapi.NewNilSiteConsentStatement(siteapi.SiteConsentStatement{
		StatedAt: timestamp(*sum.Workspace.ConsentStatedAt),
		StatedBy: nilAddress(sum.ConsentStatedBy),
	})
}

// sendingSource is a Sending source as the contract shows it: its kind, the Automation of an
// `automation` source and the Topic of a `topic` one.
func sendingSource(c Converter, kind sendingsource.Kind, automationID, topicID *int64) siteapi.SendingSource {
	return siteapi.SendingSource{Kind: c.SendingSourceKindToResource(kind), AutomationID: optEntityID(automationID), TopicID: optEntityID(topicID)}
}

// nilSendingSource is the Sending source of a message, null for one that carries none.
func nilSendingSource(c Converter, kind *sendingsource.Kind, automationID, topicID *int64) siteapi.NilSendingSource {
	if kind == nil {
		return siteapi.NilSendingSource{Null: true}
	}
	return siteapi.NewNilSendingSource(sendingSource(c, *kind, automationID, topicID))
}

// visitorNamespace is whose id a Visitor's is (visitornamespace.Of). The reader loads the Event
// source edge.
func visitorNamespace(_ Converter, v *ent.Visitor) string {
	return string(visitornamespace.Of(lo.FromPtr(v.EventSourceID), lo.FromPtr(v.Edges.EventSource).Platform))
}

// eventVisitorNamespace is whose id an Event's visitor id is, null for an Event of no visitor.
func eventVisitorNamespace(_ Converter, e *ent.Event) siteapi.NilString {
	if e.VisitorID == nil {
		return siteapi.NilString{Null: true}
	}
	return siteapi.NewNilString(string(visitornamespace.Of(lo.FromPtr(e.EventSourceID), lo.FromPtr(e.Edges.EventSource).Platform)))
}

// unsubscribeSendingSource is the Sending source an opt-out is of.
func unsubscribeSendingSource(c Converter, u *ent.Unsubscribe) siteapi.SendingSource {
	return sendingSource(c, u.SendingSource, u.AutomationID, u.TopicID)
}

// outboundMessageSendingSource is the Sending source of a message, null for one that carries none.
func outboundMessageSendingSource(c Converter, m *ent.OutboundMessage) siteapi.NilSendingSource {
	return nilSendingSource(c, m.SendingSource, outboundmessages.SourceAutomationID(m), outboundmessages.SourceTopicID(m))
}

// capturedMessageSendingSource is the Sending source of a captured message, null for one of a
// Transactional or Test send.
func capturedMessageSendingSource(c Converter, m *ent.CapturedMessage) siteapi.NilSendingSource {
	return nilSendingSource(c, m.SendingSource, m.AutomationID, m.TopicID)
}

// nilDestinationConfirmation is null exactly when the Destination holds no Confirmation.
func nilDestinationConfirmation(c Converter, v *eligibility.ConfirmationFact) siteapi.NilDestinationConfirmation {
	return convert.NilVia[siteapi.NilDestinationConfirmation](v, c.DestinationConfirmationToResource)
}

// nilDestinationSuppression is null exactly when no Suppression stands on the Destination.
func nilDestinationSuppression(c Converter, v *eligibility.SuppressionFact) siteapi.NilDestinationSuppression {
	return convert.NilVia[siteapi.NilDestinationSuppression](v, c.DestinationSuppressionToResource)
}

// nilOptOutMessage is null exactly when the opt-out's Event names no message.
func nilStandingOptOut(c Converter, v *contactconsent.OptOut) siteapi.NilStandingOptOut {
	return convert.NilVia[siteapi.NilStandingOptOut](v, c.StandingOptOutToResource)
}

func nilOptOutMessage(c Converter, v *contactconsent.Message) siteapi.NilOptOutMessage {
	return convert.NilVia[siteapi.NilOptOutMessage](v, c.OptOutMessageToResource)
}

// sourceToResource is a Sending source as the contract shows it.
func sourceToResource(c Converter, src sendingsource.Source) siteapi.SendingSource {
	return sendingSource(c, src.Kind(), src.AutomationRef(), src.TopicRef())
}

func nilConfirmationProvenance(c Converter, v *provenance.Confirmation) siteapi.NilConfirmationProvenance {
	return convert.NilVia[siteapi.NilConfirmationProvenance](v, c.ConfirmationProvenanceToResource)
}

func nilSuppressionReason(c Converter, v *suppressionfact.Reason) siteapi.NilSuppressionReason {
	return convert.NilVia[siteapi.NilSuppressionReason](v, c.SuppressionReasonToResource)
}

// nilSourceToResource is a Sending source as the contract shows it, null where none is named.
func nilSourceToResource(c Converter, v *sendingsource.Source) siteapi.NilSendingSource {
	if v == nil {
		return siteapi.NilSendingSource{Null: true}
	}
	return siteapi.NewNilSendingSource(sourceToResource(c, *v))
}

// EntityID and EntityKey are the one place a primary key crosses the contract boundary: the
// domain holds it as an int64 and the contract writes it as the EntityId string.
func EntityID(key int64) siteapi.EntityID { return convert.ID[siteapi.EntityID](key) }

func EntityKey(id siteapi.EntityID) int64 { return convert.Key(id) }

// broadcastFigures are the figures every Channel reports of a Broadcast.
func broadcastFigures(c Converter, st broadcasts.Stats) siteapi.BroadcastFigures {
	return c.BroadcastFiguresToResource(st.Figures())
}

func emailBroadcastStats(c Converter, v broadcasts.View) siteapi.SiteEmailBroadcastFigures {
	return c.EmailBroadcastFiguresToResource(v.DetailFigures())
}

func smsBroadcastStats(c Converter, v broadcasts.View) siteapi.SiteSMSBroadcastFigures {
	return c.SmsBroadcastFiguresToResource(v.DetailFigures())
}

func whatsAppBroadcastStats(c Converter, v broadcasts.View) siteapi.SiteWhatsAppBroadcastFigures {
	return c.WhatsAppBroadcastFiguresToResource(v.DetailFigures())
}

// whatsAppVariantChannel is the Channel WhatsApp's Variant names.
func whatsAppVariantChannel(*ent.BroadcastVariant) siteapi.SiteWhatsAppBroadcastVariantChannel {
	return siteapi.SiteWhatsAppBroadcastVariantChannelWhatsapp
}

// nilStoredWhatsAppContent is null while a Step has no template chosen.
func nilStoredWhatsAppContent(c Converter, v *whatsappmessage.Content) siteapi.NilStoredWhatsAppContent {
	if v == nil {
		return siteapi.NilStoredWhatsAppContent{Null: true}
	}
	return siteapi.NewNilStoredWhatsAppContent(c.StoredWhatsAppContentToResource(*v))
}

// optStoredWhatsAppContent is absent while a Variant has no template chosen.
func optStoredWhatsAppContent(c Converter, v *whatsappmessage.Content) siteapi.OptStoredWhatsAppContent {
	if v == nil {
		return siteapi.OptStoredWhatsAppContent{}
	}
	return siteapi.NewOptStoredWhatsAppContent(c.StoredWhatsAppContentToResource(*v))
}

func optStoredWhatsAppVariable(c Converter, v *whatsappmessage.Variable) siteapi.OptStoredWhatsAppVariable {
	if v == nil {
		return siteapi.OptStoredWhatsAppVariable{}
	}
	return siteapi.NewOptStoredWhatsAppVariable(c.StoredWhatsAppVariableToResource(*v))
}

func optStoredWhatsAppMedia(c Converter, v *whatsappmessage.Media) siteapi.OptStoredWhatsAppHeaderMedia {
	if v == nil {
		return siteapi.OptStoredWhatsAppHeaderMedia{}
	}
	return siteapi.NewOptStoredWhatsAppHeaderMedia(c.StoredWhatsAppMediaToResource(*v))
}

func telegramBroadcastStats(c Converter, v broadcasts.View) siteapi.SiteTelegramBroadcastFigures {
	return c.TelegramBroadcastFiguresToResource(v.DetailFigures())
}

// nilBroadcastProgress is the Progress of a Broadcast while it is sending, null otherwise.
func nilBroadcastProgress(c Converter, p *broadcasts.Progress) siteapi.NilSiteBroadcastProgress {
	return convert.NilVia[siteapi.NilSiteBroadcastProgress](p, c.BroadcastProgressToResource)
}

// noLintFindings is the lint warnings of a Template read as a row: none.
func noLintFindings() []siteapi.LintFinding { return []siteapi.LintFinding{} }

// noEnded is the Enrollments ended of an Automation that is not the answer of a Deactivate: unset.
func noEnded() siteapi.OptInt32 { return siteapi.OptInt32{} }

// endedCount is the Enrollments a Deactivate ended, as the resource answers them.
func endedCount(n int) siteapi.OptInt32 { return siteapi.NewOptInt32(narrow.Int32(n)) }

// noCounts is the Enrollment counts of an Automation that is not a row of the list: null.
func noCounts() siteapi.NilAutomationEnrollmentCounts {
	return siteapi.NilAutomationEnrollmentCounts{Null: true}
}

// noLastFired is when a Rule that is not a row of the list last fired: null, as only the list reads
// it.
func noLastFired() siteapi.NilTimestamp { return siteapi.NilTimestamp{Null: true} }

// noHold is the hold reason of an Automation that is not a row of the list: null.
func noHold() siteapi.NilHoldReason { return siteapi.NilHoldReason{Null: true} }

// holdOrNull is the hold reason of a row of the list; null for an Automation that can send.
func holdOrNull(c Converter, h *holdreason.Reason) siteapi.NilHoldReason {
	if h == nil {
		return noHold()
	}
	return siteapi.NewNilHoldReason(c.HoldReasonToResource(*h))
}

// enrollmentCountsOrNull is the Enrollment counts of a row of the list; null for none (no live version).
func enrollmentCountsOrNull(c *automations.Counts) siteapi.NilAutomationEnrollmentCounts {
	if c == nil {
		return noCounts()
	}
	return siteapi.NewNilAutomationEnrollmentCounts(siteapi.AutomationEnrollmentCounts{
		InProgress: narrow.Int32(c.InProgress), Entered: narrow.Int32(c.Entered), Failed: narrow.Int32(c.Failed),
	})
}

// noStepWarnings is the lint warnings of an Automation read as a row: none.
func noStepWarnings() []siteapi.AutomationStepWarnings { return []siteapi.AutomationStepWarnings{} }

// blank is a secret the contract never reads back: it reads blank (ADR 0206).
func blank() string { return "" }

// integrationConfig is the Integration's redacted provider config as the contract's oneOf, the arm
// of the provider it is for.
func integrationConfig(c Converter, cfg integrations.RedactedConfig) (siteapi.SiteIntegrationConfig, error) {
	if cfg.Generic == nil {
		return siteapi.SiteIntegrationConfig{}, errors.New("integration config names no provider")
	}
	return siteapi.SiteIntegrationConfig{OneOf: siteapi.NewSiteGenericConfigSiteIntegrationConfigSum(c.GenericConfigToResource(*cfg.Generic))}, nil
}

// savedTemplateAuthors are the authors the Template was read with.
func savedTemplateAuthors(c Converter, t *ent.EmailTemplate) []siteapi.Author {
	return templateAuthors(c, t.Edges.Authors)
}

// webhookAttemptOutcome is whether the attempt with the failure kind was delivered
// (webhookattemptoutcome.Of).
func webhookAttemptOutcome(c Converter, kind *webhookerror.Kind) siteapi.WebhookAttemptOutcome {
	return c.WebhookAttemptOutcomeToResource(webhookattemptoutcome.Of(kind))
}

// Instance holds the values of the Instance a Workspace resource names beside its own data (ADR
// 0239): the support address where a suspended Workspace's owner appeals, the origins an AI agent
// and the tracker snippet use, and what the installation is configured for.
type Instance struct {
	SupportEmail string
	APIURL       string
	MCPURL       string
	TrackerURL   string
	FormURL      string
	// ImageUpload is whether the installation has storage for uploads.
	ImageUpload bool
}

// signupSurveyDue is whether the Sign-up survey is due: the User carries the marker and the
// Instance still asks it.
//
// goverter:context surveyAsked
func signupSurveyDue(dueAt *time.Time, surveyAsked bool) bool { return dueAt != nil && surveyAsked }

// Billing is whether the installation is configured for the Account link, so an Organization has a
// Billing page.
type Billing bool

// Deletion is whether an Organization of the installation can be deleted.
type Deletion bool

// userOrganizations are the Organizations of the User's roles (each with its Organization loaded),
// empty for most.
//
// goverter:context roles
// goverter:context billing
// goverter:context deletion
func userOrganizations(_ *ent.User, roles []*ent.OrganizationRole, billing Billing, deletion Deletion) []siteapi.SiteUserOrganization {
	return lo.Map(roles, func(r *ent.OrganizationRole, _ int) siteapi.SiteUserOrganization {
		return siteapi.SiteUserOrganization{
			ID:   convert.ID[siteapi.EntityID](r.OrganizationID),
			Name: r.Edges.Organization.Name,
			Role: siteapi.OrganizationRole(r.Role),

			AccountLinkAvailable: bool(billing),
			DeletionAvailable:    bool(deletion),
		}
	})
}

// registeredProviderName is the provider as the registry names it for the screen.
//
// goverter:context registry
func registeredProviderName(provider string, registry *signinprovider.Providers) string {
	return registry.DisplayName(provider)
}

// membershipRole is the Role of the Membership.
func membershipRole(c Converter, m *ent.Membership) siteapi.SiteMembershipRole {
	return c.MembershipRoleToResource(m.Role)
}

// membershipPermissions are the Permissions its Role holds.
func membershipPermissions(c Converter, m *ent.Membership) []siteapi.Permission {
	return c.PermissionsToResources(memberships.Permissions(m.Role))
}

// supportEmail is the address a suspended Workspace's owner appeals to, null while it can send or
// the Instance has none.
//
// goverter:context instance
func supportEmail(ws *ent.Workspace, instance Instance) siteapi.NilString {
	if suspension.Is(ws) && instance.SupportEmail != "" {
		return siteapi.NewNilString(instance.SupportEmail)
	}
	return siteapi.NilString{Null: true}
}

// goverter:context instance
func apiURL(instance Instance) string { return instance.APIURL }

// goverter:context instance
func mcpURL(instance Instance) string { return instance.MCPURL }

// goverter:context instance
func trackerURL(instance Instance) string { return instance.TrackerURL }

// goverter:context instance
func formURL(instance Instance) string { return instance.FormURL }

// goverter:context instance
func imageUploadAvailable(instance Instance) bool { return instance.ImageUpload }

// optNonZeroString is the string, absent when it is empty.
func optNonZeroString(v string) siteapi.OptString { return convert.OptNonZero[siteapi.OptString](v) }

// optDryRunErrorKind is the kind an HTTP step's body failed with, absent when it rendered.
func optDryRunErrorKind(c Converter, kind httpcall.ErrorKind) siteapi.OptAutomationHTTPErrorKind {
	return convert.OptVia[siteapi.OptAutomationHTTPErrorKind](lo.EmptyableToPtr(kind), c.DryRunErrorKindToResource)
}

// Standing is how a User stands with their password: whether one is set and whether the session
// proved the identity lately. The Account pages answer it beside their own lists.
type Standing struct {
	PasswordSet        bool
	IdentityProofFresh bool
}

// nilRetentionDays is the Audit log's retention window in days, null while entries are kept for good.
func nilRetentionDays(days *int) siteapi.NilRetentionDays {
	return siteapi.NewNilRetentionDaysFromPtr((*siteapi.RetentionDays)(convert.Int32Ptr(days)))
}

// SecondFactorState is a User's Second factor and the standing of their password.
type SecondFactorState struct {
	Status   secondfactors.Status
	Standing Standing
}

// LinkedIdentities are the Identities linked to a User and the standing of their password.
type LinkedIdentities struct {
	Rows     []*ent.UserIdentity
	Standing Standing
}

// PasskeyList is a User's Passkeys, whether the Instance offers Passkeys, and the standing of their password.
type PasskeyList struct {
	Rows      []*ent.Passkey
	Available bool
	Standing  Standing
}

// JoinLink is what a Workspace's manager reads of its Join link: the link to share, when it ends and
// whether its creator is told of each join. The zero value is no link.
type JoinLink struct {
	URL       string
	ExpiresAt *time.Time
	NotifyMe  *bool
}

// IdentitySecret is a Workspace's Identity secret, shown once when it is generated.
type IdentitySecret struct{ Secret string }

// SigninProviders are the Sign-in providers the Instance enabled, whether sign-up is open, and the
// site key of the bot check, empty while it is off.
type SigninProviders struct {
	Items            []signinprovider.Info
	SignUpOpen       bool
	TurnstileSiteKey string
}

// InvitationIssued is an Invitation and the one-time link that accepts it.
type InvitationIssued struct {
	Invitation invitations.WorkspaceInvitation
	URL        string
}

// OrganizationInvitationIssued is an Invitation made from the Organization and the one-time link that
// accepts it.
type OrganizationInvitationIssued struct {
	Invitation *ent.Invitation
	URL        string
}

// OrganizationBillingMemberInvited is what inviting a Billing member came to: the Invitation mailed,
// nil for a person who got the role at once.
type OrganizationBillingMemberInvited struct {
	Invitation *siteapi.SiteIssuedOrganizationInvitation
}

// billingOrganizationName is the Organization an Invitation makes a Billing member of: it is loaded
// for no other Invitation (invitations.Module.PendingInvitation).
func billingOrganizationName(o *ent.Organization) siteapi.NilString {
	if o == nil {
		return siteapi.NilString{Null: true}
	}
	return siteapi.NewNilString(o.Name)
}

// nilOrganizationInvitationIssued is the Invitation mailed, null when there is none.
func nilOrganizationInvitationIssued(source *siteapi.SiteIssuedOrganizationInvitation) siteapi.NilSiteIssuedOrganizationInvitation {
	if source == nil {
		return siteapi.NilSiteIssuedOrganizationInvitation{Null: true}
	}
	return siteapi.NewNilSiteIssuedOrganizationInvitation(*source)
}

// OrganizationInvitationsIssued is what an invite from the Organization came to: the Invitations,
// each with its link, and the Workspaces an address was skipped for.
type OrganizationInvitationsIssued struct {
	Issued  []OrganizationInvitationIssued
	Skipped []invitations.OrganizationSkipped
}

// InvitationsIssued is the Invitations an invite created or renewed, each with the one-time link
// that accepts it, and the addresses it skipped.
type InvitationsIssued struct {
	Issued  []InvitationIssued
	Skipped []invitations.Skipped
}

// EmailPreview is the rendered body of an email's unsaved content.
type EmailPreview struct{ Body string }

// postalCodeWarnings is the advice about the postal code, keyed by the field it is about.
func postalCodeWarnings(warn bool) siteapi.SiteWorkspaceUpdateResultWarnings {
	warnings := siteapi.SiteWorkspaceUpdateResultWarnings{}
	if warn {
		warnings[validation.Nested(fieldname.PostalAddress, fieldname.PostalCode)] = i18n.T(i18n.WarningsPostalCodePattern, nil)
	}
	return warnings
}

// AccountLink is an Account link token with where it opens and when it expires.
type AccountLink struct {
	URL       string
	Token     string
	ExpiresAt time.Time
}

// EventActions are the Workspace's distinct Event actions and the actions whose filter may name what
// sent a message.
type EventActions struct {
	Actions        []string
	MessageActions []string
}

// EventPropertyKeys are the property keys of an action's most recent Events.
type EventPropertyKeys struct{ Keys []string }

// nilAddress is a stored address that may be absent, null when it is.
func nilAddress(v *emailaddress.Address) siteapi.NilEmailAddress {
	return siteapi.NewNilEmailAddressFromPtr((*siteapi.EmailAddress)(v))
}

// nilSuggestedEmail is the address a likely typo meant, null when there is none (ADR 0238).
func nilSuggestedEmail(suggested string) siteapi.NilEmailAddress {
	return convert.NilNonZero[siteapi.NilEmailAddress](siteapi.EmailAddress(suggested))
}

// nilAddressString is an address as a nullable string.
func nilAddressString(v *emailaddress.Address) siteapi.NilString {
	return siteapi.NewNilStringFromPtr(addressPtrString(v))
}

func addressString(a emailaddress.Address) string { return a.String() }

func addressPtrString(a *emailaddress.Address) *string {
	if a == nil {
		return nil
	}
	return new(a.String())
}

// optComparisonDirection is the direction of a significant comparison, absent with none.
func optComparisonDirection(c Converter, d statistics.Direction) siteapi.OptComparisonDirection {
	return convert.OptVia[siteapi.OptComparisonDirection](lo.EmptyableToPtr(d), c.ComparisonDirectionToResource)
}

func optContactErasure(c Converter, job *ent.SegmentErasure) siteapi.OptSiteContactErasure {
	if job == nil {
		return siteapi.OptSiteContactErasure{}
	}
	return siteapi.NewOptSiteContactErasure(c.ContactErasureToResource(job))
}

func automationPublicName(name *string) siteapi.NilName {
	return siteapi.NewNilNameFromPtr((*siteapi.Name)(name))
}

func preferenceChannel(c Converter, v *channels.Channel) siteapi.OptSitePreferenceChannel {
	return convert.OptVia[siteapi.OptSitePreferenceChannel](v, c.PreferenceChannelToResource)
}

func preferenceDestination(c Converter, v *unsubscriberecording.MaskedDestination) siteapi.OptSiteMaskedDestination {
	return convert.OptVia[siteapi.OptSiteMaskedDestination](v, c.MaskedDestinationToResource)
}

func preferenceFirstAction(c Converter, v *sendingsource.Source) siteapi.OptSendingSource {
	return convert.OptVia[siteapi.OptSendingSource](v, func(src sendingsource.Source) siteapi.SendingSource {
		return sourceToResource(c, src)
	})
}

func preferenceTracking(c Converter, v *unsubscriberecording.PreferenceTracking) siteapi.OptSitePreferenceTracking {
	return convert.OptVia[siteapi.OptSitePreferenceTracking](v, c.PreferenceTrackingToResource)
}

func preferenceStop(c Converter, v *unsubscriberecording.ChannelStop) siteapi.OptSitePreferenceChannelStop {
	return convert.OptVia[siteapi.OptSitePreferenceChannelStop](v, c.PreferenceChannelStopToResource)
}

func preferenceWidening(c Converter, v *unsubscriberecording.Widening) siteapi.OptSitePreferenceWidening {
	return convert.OptVia[siteapi.OptSitePreferenceWidening](v, c.PreferenceWideningToResource)
}

func preferenceReason(c Converter, v *unsubscriberecording.WideningReason) siteapi.OptSitePreferenceWideningReason {
	return convert.OptVia[siteapi.OptSitePreferenceWideningReason](v, c.PreferenceWideningReasonToResource)
}

func enrollmentTimeline(c Converter, r ent.AutomationRun) []siteapi.EnrollmentTimelineStep {
	return c.TimelineStepsToResources(automations.Timeline(&r))
}

func timelineBranchOutcomes(c Converter, m map[string]conditiontree.Truth) siteapi.OptEnrollmentTimelineStepBranchOutcomes {
	return convert.OptMapVia[siteapi.OptEnrollmentTimelineStepBranchOutcomes, siteapi.EnrollmentTimelineStepBranchOutcomes](m, c.ConditionTruthToResource)
}

func previewBranchOutcomes(c Converter, m map[string]conditiontree.Truth) siteapi.OptPathPreviewStepBranchOutcomes {
	return convert.OptMapVia[siteapi.OptPathPreviewStepBranchOutcomes, siteapi.PathPreviewStepBranchOutcomes](m, c.ConditionTruthToResource)
}

// previewRenderError is why a previewed message cannot be rendered, in the Instance's language (ADR 0381).
func previewRenderError(in outboundmessages.PreviewSend) siteapi.OptString {
	if in.RenderError == nil {
		return siteapi.OptString{}
	}
	return siteapi.NewOptString(in.RenderError.In(i18n.Instance()))
}

func previewSend(c Converter, in *outboundmessages.PreviewSend) siteapi.OptPathPreviewSend {
	return convert.OptVia[siteapi.OptPathPreviewSend](in, c.PreviewSendToResource)
}

func previewWhatsApp(c Converter, in *outboundmessages.PreviewWhatsAppMessage) siteapi.OptPathPreviewWhatsApp {
	return convert.OptVia[siteapi.OptPathPreviewWhatsApp](in, c.PreviewWhatsAppToResource)
}

// optCheckIssue is the issue a check found, absent for none.
func optCheckIssue(c Converter, issue connections.CheckIssue) siteapi.OptConnectionCheckIssue {
	return convert.OptVia[siteapi.OptConnectionCheckIssue](lo.EmptyableToPtr(issue), c.ConnectionCheckIssueToResource)
}

// optMissingRights is absent for a feature whose account lacks no right that is known by name.
func optMissingRights(rights []string) []string {
	if len(rights) == 0 {
		return nil
	}
	return rights
}

// optHookState is the state of a feature's delivery callbacks, absent for a feature without them.
func optHookState(c Converter, state connections.HookState) siteapi.OptConnectionHookState {
	return convert.OptVia[siteapi.OptConnectionHookState](lo.EmptyableToPtr(state), c.ConnectionHookStateToResource)
}

// optForeignTables is absent for a feature that is no Warehouse feed, and for a feed with a place of its own.
func optForeignTables(c Converter, tables []warehousefeedstate.Table) []siteapi.SiteWarehouseFeedTableName {
	if len(tables) == 0 {
		return nil
	}
	return lo.Map(tables, func(table warehousefeedstate.Table, _ int) siteapi.SiteWarehouseFeedTableName {
		return c.WarehouseFeedTableNameToResource(table)
	})
}

// optStepSkipReason is absent for a Step that was not skipped, and for a stored reason the closed
// list does not name.
func optStepSkipReason(c Converter, v *automationstep.SkipReason) siteapi.OptStepSkipReason {
	return convert.OptVia[siteapi.OptStepSkipReason](automationstep.ListedSkipReason(v), c.StepSkipReasonToResource)
}

func optWentOn(c Converter, v *automationstep.WentOn) siteapi.OptWaitUntilWentOn {
	return convert.OptVia[siteapi.OptWaitUntilWentOn](v, c.WaitUntilWentOnToResource)
}

func optEntryVerdict(c Converter, v *automations.EntryVerdict) siteapi.OptEntryVerdict {
	return convert.OptVia[siteapi.OptEntryVerdict](v, c.EntryVerdictToResource)
}

func optStepOutcome(c Converter, v *automationstep.Outcome) siteapi.OptStepOutcome {
	return convert.OptVia[siteapi.OptStepOutcome](v, c.StepOutcomeToResource)
}

func optStepMessageState(c Converter, v *deliverystate.State) siteapi.OptStepMessageState {
	return convert.OptVia[siteapi.OptStepMessageState](v, c.StepMessageStateToResource)
}

func optHTTPFailure(c Converter, v *runstate.FailureKind) siteapi.OptEnrollmentFailureKind {
	return convert.OptVia[siteapi.OptEnrollmentFailureKind](v, c.EnrollmentFailureKindToResource)
}

func optProviderUnsupported(c Converter, v *providercatalog.Unsupported) siteapi.OptProviderUnsupported {
	return convert.OptVia[siteapi.OptProviderUnsupported](v, c.ProviderUnsupportedToResource)
}

func optProviderMaturity(c Converter, v *providercatalog.Maturity) siteapi.OptProviderMaturity {
	return convert.OptVia[siteapi.OptProviderMaturity](v, c.ProviderMaturityToResource)
}

func optSkippedReason(c Converter, v *skipreason.Reason) siteapi.OptSkippedReason {
	return convert.OptVia[siteapi.OptSkippedReason](v, c.SkippedReasonToResource)
}

func optHoldReason(c Converter, v *holdreason.Reason) siteapi.OptHoldReason {
	return convert.OptVia[siteapi.OptHoldReason](v, c.HoldReasonToResource)
}

func connectionAccountBalance(balance *connections.AccountBalance) siteapi.OptConnectionAccountBalance {
	if balance == nil {
		return siteapi.OptConnectionAccountBalance{}
	}
	return siteapi.NewOptConnectionAccountBalance(siteapi.ConnectionAccountBalance{
		Amount: balance.Amount, Currency: balance.Currency,
	})
}

func businessEventDeliveryKind(event *ent.BusinessEventDelivery) string {
	return businesseventdeliveries.DeliveryKind(event)
}

func optConnectionSubscribers(c Converter, told *connectionsubscribers.Told) siteapi.OptConnectionSubscribers {
	if told == nil {
		return siteapi.OptConnectionSubscribers{}
	}
	return siteapi.NewOptConnectionSubscribers(c.ConnectionSubscribersToResource(*told))
}

func optConnectionWonDeals(c Converter, deals *connections.WonDeals) siteapi.OptConnectionWonDeals {
	if deals == nil {
		return siteapi.OptConnectionWonDeals{}
	}
	return siteapi.NewOptConnectionWonDeals(c.ConnectionWonDealsToResource(*deals))
}

func optConnectionOAuthMetadata(c Converter, metadata *connections.OAuthMetadata) siteapi.OptConnectionOAuthMetadata {
	if metadata == nil {
		return siteapi.OptConnectionOAuthMetadata{}
	}
	return siteapi.NewOptConnectionOAuthMetadata(c.ConnectionOAuthMetadataToResource(metadata))
}

func optEventSourcePreviousKey(c Converter, key *eventsources.PreviousKey) siteapi.OptSiteEventSourcePreviousKey {
	return convert.OptVia[siteapi.OptSiteEventSourcePreviousKey](key, c.EventSourcePreviousKeyToResource)
}

func enrollmentTargetReason(c Converter, reason enrollmenttarget.Reason) siteapi.NilEnrollmentTargetUnavailableReason {
	return convert.NilVia[siteapi.NilEnrollmentTargetUnavailableReason](lo.EmptyableToPtr(reason), c.EnrollmentTargetReasonToResource)
}

// providerIDOut is an adapter id as the contract carries it, a plain string.
func providerIDOut(v providers.ID) string { return string(v) }

func connectionSenderBlocker(c Converter, source newsender.Blocker) siteapi.NilConnectionSenderBlocker {
	return convert.NilVia[siteapi.NilConnectionSenderBlocker](lo.EmptyableToPtr(source), c.ConnectionSenderBlockerToResource)
}

func connectionDeleteBlocker(c Converter, source connections.DeleteBlocker) siteapi.NilConnectionDeleteBlocker {
	return convert.NilVia[siteapi.NilConnectionDeleteBlocker](lo.EmptyableToPtr(source), c.ConnectionDeleteBlockerToResource)
}

func automationPublicationDecision(c Converter, row *ent.Automation) siteapi.SitePublicationDecision {
	return c.PublicationDecisionToResource(automations.PublicationDecision(row))
}

func rulePublicationDecision(c Converter, row *ent.Rule) siteapi.SitePublicationDecision {
	return c.PublicationDecisionToResource(rules.PublicationDecision(row))
}

func optEventSourceSetup(c Converter, status *providercatalog.SetupStatus) siteapi.OptProviderSetup {
	return convert.OptVia[siteapi.OptProviderSetup](status, c.ProviderSetupToResource)
}

// nilUseChannel is the Channel of a Broadcast use, null for an Automation and an On-site form.
func nilUseChannel(c Converter, v *channels.Channel) siteapi.NilBroadcastChannel {
	return convert.NilVia[siteapi.NilBroadcastChannel](v, c.BroadcastChannelToResource)
}

// optCallbackSetup is the Callback setup of an SMS sender, absent on a sender of another Channel.
func optCallbackSetup(c Converter, v messaging.CallbackSetup) siteapi.OptCallbackSetup {
	return convert.OptVia[siteapi.OptCallbackSetup](lo.EmptyableToPtr(v), c.CallbackSetupToResource)
}

// ConsentForms are the forms of a Provider, or of an account of one.
func ConsentForms(forms []*v1.ConsentForm) []siteapi.SiteConsentForm {
	result := make([]siteapi.SiteConsentForm, 0, len(forms))
	for _, form := range forms {
		questions := make([]siteapi.SiteConsentQuestion, 0, len(form.GetQuestions()))
		for _, question := range form.GetQuestions() {
			questions = append(questions, siteapi.SiteConsentQuestion{
				ID: question.GetId(), Wording: question.GetWording(), Required: question.GetRequired(),
			})
		}
		result = append(result, siteapi.SiteConsentForm{ID: form.GetId(), DisplayName: form.GetDisplayName(), Questions: questions})
	}
	return result
}

func streamImportState(phase importstream.Phase) siteapi.StreamImportState {
	switch phase {
	case importstream.InProgress:
		return siteapi.StreamImportStateRunning
	case importstream.Paused:
		return siteapi.StreamImportStatePaused
	case importstream.Complete:
		return siteapi.StreamImportStateComplete
	case importstream.Failed:
		return siteapi.StreamImportStateFailed
	case importstream.Idle:
	}
	return siteapi.StreamImportStateIdle
}

// messageFailure is why a message failed, in the Instance's language where the app words it (ADR 0381).
func messageFailure(stored *string) siteapi.NilString {
	return siteapi.NewNilStringFromPtr(failureWords(stored))
}

// stepFailure is messageFailure of an Enrollment's step.
func stepFailure(stored *string) siteapi.OptString {
	return siteapi.NewOptStringFromPtr(failureWords(stored))
}

func failureWords(stored *string) *string {
	if stored == nil {
		return nil
	}
	return new(messagefailure.Words(*stored).In(i18n.Instance()))
}

// nilWhatsAppHeader is null exactly when the template has no header.
func nilWhatsAppHeader(c Converter, v *messaging.WhatsAppTemplateHeader) siteapi.NilWhatsAppTemplateHeader {
	if v == nil {
		return siteapi.NilWhatsAppTemplateHeader{Null: true}
	}
	return siteapi.NewNilWhatsAppTemplateHeader(c.WhatsAppHeaderToResource(*v))
}

// nilWhatsAppMediaKind is null for a text header.
func nilWhatsAppMediaKind(c Converter, v *messaging.WhatsAppMediaKind) siteapi.NilWhatsAppMediaKind {
	if v == nil {
		return siteapi.NilWhatsAppMediaKind{Null: true}
	}
	return siteapi.NewNilWhatsAppMediaKind(c.WhatsAppMediaKindToResource(*v))
}

func nilTemplateHold(c Converter, v *templatestanding.Standing) siteapi.NilTemplateHoldStanding {
	return convert.NilVia[siteapi.NilTemplateHoldStanding](v, c.TemplateStandingToResource)
}

// noTemplateHold is the template hold of an Automation that is not a row of the list: null.
func noTemplateHold() siteapi.NilTemplateHoldStanding {
	return siteapi.NilTemplateHoldStanding{Null: true}
}

// noTemplateHolds is the held Steps of an Automation that is not read for its editor: absent.
func noTemplateHolds() []siteapi.AutomationStepTemplateHold { return nil }

// optAccountCallback is the Callback setup of the account's own address, absent where its Provider
// has none.
func optAccountCallback(c Converter, v *integrations.AccountCallback) siteapi.OptSiteAccountCallback {
	return convert.OptVia[siteapi.OptSiteAccountCallback](v, c.AccountCallbackToResource)
}

// resultCounting is how far a Result is counted over the past, null once it is whole.
func resultCounting(r *ent.WorkspaceResult) siteapi.NilFloat32 {
	return siteapi.NewNilFloat32FromPtr(workspaceresults.Counting(r))
}

// VerifyEmailLanding is the Workspace a User who proved their address lands in, nil for none.
type VerifyEmailLanding struct {
	WorkspaceID *int64
}

// organizationScopes is every scope of an Organization, which a connection to one takes whole,
// whatever the client asked for (ADR 0412).
func organizationScopes(*oauthclients.Request) []siteapi.OrganizationTokenScope {
	return lo.Map(organizationtokens.Scopes, func(s organizationtokens.Scope, _ int) siteapi.OrganizationTokenScope {
		return siteapi.OrganizationTokenScope(s)
	})
}

// winnerVariantID is the id of the Winner of a Split test (ADR 0152), null before one is picked.
func winnerVariantID(b *ent.Broadcast) siteapi.NilEntityID {
	var out siteapi.NilEntityID
	if winner := broadcasts.WinnerOf(b.Edges.Variants); winner != nil {
		out.SetTo(convert.ID[siteapi.EntityID](winner.ID))
	} else {
		out.SetToNull()
	}
	return out
}

// nilWinnerVerdict is how the Winner of a Split test was picked, null before one is.
func nilWinnerVerdict(c Converter, v *winnerverdict.Verdict) siteapi.NilWinnerVerdict {
	return convert.NilVia[siteapi.NilWinnerVerdict](v, c.WinnerVerdictToResource)
}

func nilWinnerMetric(c Converter, v *winnermetric.Metric) siteapi.NilWinnerMetric {
	return convert.NilVia[siteapi.NilWinnerMetric](v, c.WinnerMetricToResource)
}

func splitTestShare(percent int) siteapi.SplitTestShare {
	return siteapi.SplitTestShare(narrow.Int32(percent))
}

func splitTestHours(hours int) siteapi.SplitTestHours {
	return siteapi.SplitTestHours(narrow.Int32(hours))
}

func nilSplitTestShare(v *int) siteapi.NilSplitTestShare {
	return convert.NilVia[siteapi.NilSplitTestShare](v, splitTestShare)
}

func nilSplitTestHours(v *int) siteapi.NilSplitTestHours {
	return convert.NilVia[siteapi.NilSplitTestHours](v, splitTestHours)
}

// winnerPickable is whether a person can pick the Winner of the Broadcast now (ADR 0152).
func winnerPickable(b *ent.Broadcast) bool { return broadcasts.WinnerPickable(b) }

// splitTestDefaults are the settings a Split test takes where its author sets none (ADR 0152), the same
// for every Broadcast: its editor shows them and states none of its own.
func splitTestDefaults(c Converter, _ broadcasts.View) siteapi.SiteSplitTestDefaults {
	return siteapi.SiteSplitTestDefaults{
		TestShare: splitTestShare(splitsettings.DefaultTestShare), WinnerMetric: c.WinnerMetricToResource(splitsettings.DefaultMetric),
		TestDuration: siteapi.SiteSplitTestDefaultDurations{
			OnClickRate: splitTestHours(splitsettings.DefaultHours(winnermetric.ClickRate)),
			OnRevenue:   splitTestHours(splitsettings.DefaultHours(winnermetric.RevenuePerRecipient)),
		},
	}
}

func customFieldValues(fields exactjson.Object) siteapi.NilJSONObject { return jsonObject(fields) }

// nilText renders a text that is empty when there is none: null then.
func nilText(v string) siteapi.NilString {
	return siteapi.NewNilStringFromPtr(lo.EmptyableToPtr(v))
}

// firstSource is the Contact's first Source, null when it is unknown. The Contact is read with its
// Sources loaded (`WithSources`).
func firstSource(c Converter, v *ent.Contact) siteapi.NilContactSource {
	return nilSource(c, contactsources.First(v))
}

// lastSource is firstSource for the last one.
func lastSource(c Converter, v *ent.Contact) siteapi.NilContactSource {
	return nilSource(c, contactsources.Last(v))
}

func nilSource(c Converter, v *ent.ContactSource) siteapi.NilContactSource {
	return convert.NilVia[siteapi.NilContactSource](v, func(source ent.ContactSource) siteapi.ContactSource { return c.ContactSourceToResource(&source) })
}
