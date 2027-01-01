package resources

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/go-faster/jx"
	"github.com/samber/lo"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/bulkerasure"
	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/domain/contacts/confirmations"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactimports"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactsexport"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/domain/contacts/engagementtracking"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventsources"
	"github.com/getsphericon/sphericon/internal/domain/contacts/segments"
	"github.com/getsphericon/sphericon/internal/domain/contacts/suppressions"
	"github.com/getsphericon/sphericon/internal/domain/contacts/topics"
	"github.com/getsphericon/sphericon/internal/domain/content/brandkits"
	"github.com/getsphericon/sphericon/internal/domain/content/emailtemplates"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/identity/consentrecords"
	"github.com/getsphericon/sphericon/internal/domain/identity/invitations"
	"github.com/getsphericon/sphericon/internal/domain/identity/joinlinks"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/domain/identity/organizationpeople"
	"github.com/getsphericon/sphericon/internal/domain/identity/organizations"
	"github.com/getsphericon/sphericon/internal/domain/identity/organizationtokens"
	"github.com/getsphericon/sphericon/internal/domain/identity/passkeys"
	"github.com/getsphericon/sphericon/internal/domain/identity/secondfactors"
	"github.com/getsphericon/sphericon/internal/domain/identity/signup"
	"github.com/getsphericon/sphericon/internal/domain/identity/signupsurveyresponses"
	"github.com/getsphericon/sphericon/internal/domain/identity/stateless/consentanswers"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/insights/auditlog"
	"github.com/getsphericon/sphericon/internal/domain/insights/dataexport"
	"github.com/getsphericon/sphericon/internal/domain/insights/warehousefeeds"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/onsiteforms"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/series"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/webhookendpoints"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/workspaceresults"
	"github.com/getsphericon/sphericon/internal/domain/sending/adaudiences"
	"github.com/getsphericon/sphericon/internal/domain/sending/adspend"
	"github.com/getsphericon/sphericon/internal/domain/sending/adspendreadings"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/frequencycap"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingdomains"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingrules"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingwindow"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/eventlogpage"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/trackingattempts"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/kernel/postaladdress"
	"github.com/getsphericon/sphericon/internal/kernel/reportday"
	"github.com/getsphericon/sphericon/internal/kernel/tokenscope"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/usecase/contactmerge"
	"github.com/getsphericon/sphericon/internal/usecase/imageupload"
	"github.com/getsphericon/sphericon/internal/usecase/segmentpreview"
	"github.com/getsphericon/sphericon/internal/usecase/teammembers"
	"github.com/getsphericon/sphericon/internal/usecase/unsubscriberecording"
	"github.com/getsphericon/sphericon/internal/usecase/userdeletion"
	"github.com/getsphericon/sphericon/internal/usecase/workspaceview"
	"github.com/getsphericon/sphericon/internal/vocabulary/adspendorigin"
	"github.com/getsphericon/sphericon/internal/vocabulary/adspendoverlap"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/csvimport"
	"github.com/getsphericon/sphericon/internal/vocabulary/customerimportmode"
	"github.com/getsphericon/sphericon/internal/vocabulary/customfieldtype"
	"github.com/getsphericon/sphericon/internal/vocabulary/datetrigger"
	"github.com/getsphericon/sphericon/internal/vocabulary/entrypolicy"
	"github.com/getsphericon/sphericon/internal/vocabulary/eventmatcher"
	"github.com/getsphericon/sphericon/internal/vocabulary/memberrole"
	"github.com/getsphericon/sphericon/internal/vocabulary/messagekind"
	"github.com/getsphericon/sphericon/internal/vocabulary/onsiteformdef"
	"github.com/getsphericon/sphericon/internal/vocabulary/orderorigin"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
	"github.com/getsphericon/sphericon/internal/vocabulary/ruleaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/runstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/seriesdef"
	"github.com/getsphericon/sphericon/internal/vocabulary/signupsurvey"
	"github.com/getsphericon/sphericon/internal/vocabulary/telegram"
	"github.com/getsphericon/sphericon/internal/vocabulary/templatepurpose"
	"github.com/getsphericon/sphericon/internal/vocabulary/trackingcall"
	"github.com/getsphericon/sphericon/internal/vocabulary/trackingconsent"
	"github.com/getsphericon/sphericon/internal/vocabulary/trackingdecision"
	"github.com/getsphericon/sphericon/internal/vocabulary/visitorretention"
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
// goverter:extend seriesRefIn
// goverter:extend providerIDIn
// goverter:extend EntityKey
// goverter:extend stringPatch
// goverter:extend revisionIn
// goverter:extend noRevision
// goverter:extend namePatch
// goverter:extend userNamePatch
// goverter:extend nilTimeZonePatch
// goverter:extend nilRegionalFormatPatch
// goverter:extend userNameIn
// goverter:extend dateFieldIn
// goverter:extend dateOffsetDaysIn
// goverter:extend nameIn
// goverter:extend namePtrIn
// goverter:extend boolPatch
// goverter:extend maxPerSecondPatch
// goverter:extend maxPerDayPatch
// goverter:extend buttonsPtrIn
// goverter:extend stringIn
// goverter:extend stringPtrIn
// goverter:extend entityIDPtrIn
// goverter:extend nilStringPtrIn
// goverter:extend nilEmailPtrIn
// goverter:extend nilEntityIDPtrIn
// goverter:extend boolIn
// goverter:extend boolPtrIn
// goverter:extend entityIDIn
// goverter:extend currencyCodePtrIn
// goverter:extend attributionWindowDaysPtrIn
// goverter:extend adWindowDaysPtrIn
// goverter:extend controlGroupSharePtrIn
// goverter:extend personalTokenLifetimeDaysPtrIn
// goverter:extend nilCountryIn
// goverter:extend frequencyCapMaxMessagesIn
// goverter:extend frequencyCapPeriodMinutesIn
// goverter:extend integrationConfigIn
// goverter:extend inboundPtrIn
// goverter:extend inboundPatch
// goverter:extend integrationCreateConfigIn
// goverter:extend firstSenderConfigIn
// goverter:extend integrationConfigSet
// goverter:extend optNameIn
// goverter:extend optTimeZoneNameIn
// goverter:extend whatsAppVariablePtrIn
// goverter:extend whatsAppMediaPtrIn
// goverter:extend splitShareIn
// goverter:extend splitMetricIn
// goverter:extend splitHoursIn
// goverter:extend splitShareSet
// goverter:extend splitMetricSet
// goverter:extend splitHoursSet
// goverter:extend int32ToInt
// goverter:extend timestampPtrIn
// goverter:extend automationPathPtrIn
// goverter:extend automationStepsIn
// goverter:extend stepIDIn
// goverter:extend ruleActionsPtrIn
// goverter:extend signupSourcePtrIn
// goverter:extend customFieldTypePatch
// goverter:extend broadcastChannelPtrIn
// goverter:extend enrollmentProgressStateIn
// goverter:extend automationsSortIn
// goverter:extend contactsSortIn
// goverter:extend rulesSortIn
// goverter:extend segmentsSortIn
// goverter:extend sortDirectionIn
// goverter:extend timeIn
// goverter:extend branchConditionIn
// goverter:extend versionNumberIn
type Inputs interface {
	// goverter:enum:transform value
	PreviewWaitOutcome(source siteapi.PreviewWaitOutcome) automations.WaitOutcome

	// The Segment is the path's, and the User who states is the caller, which the handler sets.
	// goverter:ignore SegmentID
	// goverter:map . Statement | adAudienceTurnOnStatement
	AdAudienceTurnOn(source *siteapi.SiteTurnOnAdAudienceInput) adaudiences.TurnOnInput
	// goverter:map StatementAccepted Stated
	// goverter:ignore UserID
	AdAudienceStatement(source *siteapi.SiteAdAudienceStatement) adaudiences.Statement
	// ConnectionID comes from the path.
	// goverter:ignore ConnectionID
	WarehouseFeedTurnOn(source *siteapi.SiteTurnOnWarehouseFeedInput) warehousefeeds.TurnOnInput
	// goverter:enum:transform value
	WarehouseFeedInterval(source siteapi.SiteWarehouseFeedInterval) warehousefeedstate.Interval
	// goverter:enum:transform value
	WarehouseFeedTable(source siteapi.SiteWarehouseFeedTableName) warehousefeedstate.Table
	// goverter:enum:transform value
	AdSpendOverlapChoice(source siteapi.SiteAdSpendOverlapChoice) adspendoverlap.Choice
	SettleAdSpendOverlap(source *siteapi.SiteSettleAdSpendOverlapInput) adspendreadings.SettleOverlapInput
	// goverter:map AccountID.Value AccountID
	AdSpendPlace(source siteapi.SiteAdSpendPlace) adspendoverlap.Place

	// goverter:ignore Platform
	// goverter:map ServerOnly.Value ServerOnly
	CreateEventSourceInput(source *siteapi.SiteCreateEventSourceInput) eventsources.NewInput

	// goverter:ignore InputID
	EventSourceUpdate(source *siteapi.SiteUpdateEventSourceInput) eventsources.UpdateInput

	// goverter:map NotifyMe Notify
	// goverter:ignore CreatorID
	JoinLinkCreate(source *siteapi.SiteCreateJoinLinkInput) joinlinks.CreateInput

	// goverter:ignore Opener
	DomainJoinSet(source *siteapi.SiteSetDomainJoinInput) workspaces.SetDomainJoinInput

	// The page is the request's page and page size, which the handler sets.
	// goverter:ignore Page
	// goverter:map SegmentID | entityKeyPtrIn
	// goverter:map . Filter | segmentContactsFilterIn
	SegmentContactsList(source siteapi.SiteSegmentContactsListParams) segments.ContactsListInput

	// The page is the request's page and page size, which the handler sets.
	// goverter:ignore Page
	// goverter:map Outcome | webhookAttemptOutcomePtrIn
	WebhookAttemptsInput(source siteapi.SiteWebhookAttemptsListParams) webhookendpoints.AttemptsInput
	// goverter:enum:transform value
	WebhookAttemptOutcomeIn(source siteapi.WebhookAttemptOutcome) webhookattemptoutcome.Outcome

	// goverter:ignore Page
	// goverter:map Purpose Purposes
	// goverter:map Sort Sort | onsiteFormsSortIn
	OnsiteFormList(source siteapi.SiteOnsiteFormsListParams) onsiteforms.ListInput

	// goverter:enum:transform value
	OnsiteFormPurpose(source siteapi.SiteOnsiteFormPurpose) onsiteformdef.Purpose
	// goverter:enum:transform value
	OnsiteFormsSort(source siteapi.SiteOnsiteFormsSort) onsiteforms.Sort

	// goverter:enum:transform value
	OnsiteFormFormat(source siteapi.SiteOnsiteFormFormat) onsiteformdef.Format

	// goverter:enum:transform value
	OnsiteFormAudience(source siteapi.SiteOnsiteFormAudience) onsiteformdef.Audience
	// goverter:enum:transform value
	OnsiteFormDevice(source siteapi.SiteOnsiteFormDevice) onsiteformdef.Device
	// goverter:enum:transform value
	OnsiteFormVisit(source siteapi.FormVisitKind) onsiteformdef.Visit
	// goverter:enum:transform value
	OnsiteFormPriority(source siteapi.SiteOnsiteFormPriority) onsiteformdef.Priority
	// goverter:enum:transform value
	OnsiteFormCloseFrequency(source siteapi.SiteOnsiteFormCloseFrequency) onsiteformdef.CloseFrequency
	// goverter:enum:transform value
	OnsiteFormURLMatch(source siteapi.SiteOnsiteFormURLMatch) onsiteformdef.URLMatch

	// goverter:map . Definition | onsiteFormCreateDefinition
	// goverter:map Format | onsiteFormFormatIn
	OnsiteFormCreate(source *siteapi.SiteOnsiteFormCreateInput) onsiteforms.CreateInput

	// goverter:map . Definition | onsiteFormDraftDefinition
	OnsiteFormDraft(source *siteapi.SiteOnsiteFormInput) onsiteforms.UpdateInput

	// goverter:enum:transform value
	CustomerImportMode(source siteapi.CustomerImportMode) customerimportmode.Mode

	// goverter:map PageToken.Value PageToken
	CustomerPreview(source *siteapi.CustomerImportPageInput) connections.CustomerPreviewInput

	// goverter:ignore Origin
	// goverter:map . Settings | receptionSettings
	ConfigureReception(source *siteapi.SiteReceptionInput) connections.ConfigureReceptionInput

	// goverter:map Values.Value Values
	// goverter:map Secrets Secrets | providerSecrets
	ConnectionAuthorization(input siteapi.ConnectionAuthorizationInput) providercatalog.Fields

	ConnectionCreate(input *siteapi.SiteCreateConnectionInput) connections.CreateInput

	// The first sender's Inbound adapter is set on the account's page, after the account exists.
	// goverter:ignore Inbound
	FirstSenderCreate(source siteapi.FirstSenderInput) (integrations.CreateInput, error)

	// goverter:map ProviderID Provider
	// goverter:map Lookup Lookup | previewOptions
	PreviewSenderOptions(input *siteapi.PreviewSenderOptionsInput) connections.PreviewSenderOptionsInput

	// goverter:map ProviderID Provider
	PreviewAccountOptions(input *siteapi.PreviewAccountOptionsInput) connections.PreviewSenderOptionsInput
	// goverter:ignore Channel
	// goverter:map Dependencies.Value Dependencies
	AccountOptionLookup(input siteapi.AccountOptionsLookup) connections.SenderOptionsInput

	// goverter:map Dependencies.Value Dependencies
	ConnectionOptions(input *siteapi.ConnectionOptionsInput) connections.SenderOptionsInput
	// goverter:map ConnectionID ConnectionID | entityIDIn
	// goverter:map Authorization.Value Authorization
	ConnectionOAuth(input *siteapi.SiteStartConnectionOAuthInput) connections.OAuthStartInput

	// goverter:map Authorization.Value Authorization
	// goverter:ignore Revision
	ConnectionUpdate(input *siteapi.SiteUpdateConnectionInput) connections.UpdateInput

	// The proof of identity comes from the session and the password typed, which the handler
	// assigns.
	// goverter:ignore Proof
	SecondFactorConfirm(source *siteapi.SiteSecondFactorConfirmInput) secondfactors.ConfirmInput
	// The proof of identity comes from the session and the password typed, which the handler
	// assigns.
	// goverter:ignore Proof
	SecondFactorDisable(source *siteapi.SiteSecondFactorDisableInput) secondfactors.CodeInput
	// The proof of identity comes from the session and the password typed, which the handler
	// assigns.
	// goverter:ignore Proof
	RecoveryCodesRegenerate(source *siteapi.SiteRecoveryCodesInput) secondfactors.CodeInput
	// The proof of identity comes from the session and the password typed, which the handler
	// assigns.
	// goverter:map IdentityID ID
	// goverter:ignore Proof
	IdentityUnlink(source siteapi.SiteIdentitiesUnlinkParams) users.UnlinkInput
	// The Passkey is the path's, which the handler assigns.
	// goverter:ignore ID
	PasskeyRename(source *siteapi.SitePasskeyRenameInput) passkeys.RenameInput
	// The proof of identity comes from the session and the password typed, which the handler
	// assigns.
	// goverter:map PasskeyID ID
	// goverter:ignore Proof
	PasskeyRemove(source siteapi.SitePasskeysRemoveParams) passkeys.RemoveInput
	// The proof of identity comes from the session and the password typed, which the handler
	// assigns.
	// goverter:ignore Proof
	IdentityLinkStart(source *siteapi.SiteIdentityLinkInput) signup.LinkStartInput

	// The restoring User, the actor the Audit log records and whether the session is strong come
	// from the session, which the handler assigns.
	// goverter:ignore UserID Actor StrongSession
	WorkspaceRestore(source siteapi.SiteWorkspaceDeletionsRestoreParams) workspaceview.RestoreInput
	// The creating User and whether the session is strong come from the session, which the
	// handler assigns.
	// goverter:ignore UserID StrongSession
	WorkspaceCreate(source *siteapi.SiteCreateWorkspaceInput) workspaceview.CreateInput
	// goverter:map PostalAddress PostalAddress | postalAddressPatch
	WorkspaceUpdate(source *siteapi.SiteUpdateWorkspaceInput) workspaceview.UpdateInput
	PostalAddress(source siteapi.PostalAddressInput) postaladdress.Address
	// goverter:map EngagementTrackingDefault Default
	EngagementTrackingDefaultSet(source *siteapi.SiteSetEngagementTrackingDefaultInput) workspaceview.SetEngagementTrackingDefaultInput
	// The contract's constants carry the enum's name, so each value is named.
	// goverter:enum:map EngagementTrackingDecisionTrack Track
	// goverter:enum:map EngagementTrackingDecisionDontTrack DontTrack
	EngagementTrackingDefaultIn(source siteapi.EngagementTrackingDecision) trackingdecision.Decision
	TrackerConsentSet(source *siteapi.SiteSetTrackerConsentInput) workspaceview.SetTrackerConsentInput
	ExcludedReferrersSet(source *siteapi.SiteSetExcludedReferrersInput) workspaceview.SetExcludedReferrersInput
	VisitorRetentionSet(source *siteapi.SiteSetVisitorRetentionInput) workspaceview.SetVisitorRetentionInput
	// goverter:enum:transform value
	VisitorRetentionIn(source siteapi.VisitorRetention) visitorretention.Period
	VerifiedAddressRuleSet(source *siteapi.SiteSetVerifiedAddressRuleInput) workspaceview.SetVerifiedAddressRuleInput
	LinkIdentitySet(source *siteapi.SiteSetLinkIdentityInput) workspaceview.SetLinkIdentityInput
	RevenueSettingsSet(source *siteapi.SiteUpdateRevenueSettingsInput) workspaces.SetRevenueSettingsInput
	// goverter:enum:transform value
	OrderFeedIn(source siteapi.OrderFeed) orderorigin.Feed
	// A change of the Control group (ADR 0163): a field left out stays as it is.
	ControlGroupSet(source *siteapi.SiteUpdateControlGroupInput) eligibility.SetControlGroupInput
	// The whole of the Workspace's sending rules (ADR 0134, ADR 0137).
	SendingRulesReplace(source *siteapi.SiteReplaceSendingRulesInput) sendingrules.ReplaceInput
	FrequencyCapIn(source siteapi.FrequencyCapInput) frequencycap.Setting
	SendingWindowIn(source siteapi.SendingWindowInput) sendingwindow.SettingInput
	// goverter:enum:transform value
	FrequencyCapChannelIn(source siteapi.FrequencyCapChannel) channels.Channel
	// goverter:enum:transform value
	SendingWindowChannelIn(source siteapi.SendingWindowChannel) channels.Channel
	// goverter:enum:transform value
	MessageEngagementIn(source siteapi.MessageEngagement) conditiontree.Engagement
	// The write takes the read (ADR 0205), so it names no revision.
	// goverter:ignore Revision
	ConfirmationEmailSet(source *siteapi.SiteUpdateConfirmationEmailInput) workspaces.SetConfirmationEmailInput
	// Switching the requirement on: the caller sets Required.
	// goverter:ignore Required
	SecondFactorRequire(source *siteapi.SiteRequireSecondFactorInput) workspaces.SetSecondFactorRequirementInput
	// The Sign-up browser is the request's cookie, a parameter the handler assigns.
	// goverter:ignore Browser
	VerifyEmailLink(source *siteapi.SiteVerifyEmailInput) signup.VerifyEmailLinkInput
	// goverter:ignore Browser
	ResetPasswordLink(source *siteapi.SiteResetPasswordInput) signup.ResetPasswordLinkInput
	// goverter:map TurnstileToken BotToken
	ResendVerification(source *siteapi.SiteResendVerificationInput) users.ResendInput
	EmailChange(source *siteapi.SiteEmailChangeInput) users.EmailChangeInput
	ProfileChange(source *siteapi.SiteUpdateMeInput) users.ProfileChange
	OrganizationRename(source *siteapi.SiteUpdateOrganizationInput) organizations.RenameInput
	// The page is the request's page and page size, which the handler sets.
	// goverter:ignore Page
	OrganizationPeopleList(source siteapi.SiteOrganizationPeopleListParams) organizationpeople.ListInput
	OrganizationPeopleReactivate(source siteapi.SiteOrganizationPeopleReactivateParams) teammembers.ReactivateInOrganizationInput
	OrganizationInvitationCreate(source *siteapi.SiteCreateOrganizationInvitationInput) invitations.OrganizationInviteInput
	// The login email of the session the request carried is the session's, which the handler assigns.
	// goverter:ignore SessionEmail
	InvitationAcceptance(source *siteapi.SiteAcceptInvitationInput) users.InvitationAcceptance
	// The flow and the session holder are the request's cookies, which the handler opens and
	// assigns.
	// goverter:ignore Flow Session
	SigninCallback(source siteapi.SiteAuthSignInProviderCallbackParams) signup.ProviderSignInInput
	// The browser's cookie is the handler's to open and assign.
	// goverter:ignore BrowserPendingID
	SigninConfirmation(source *siteapi.SiteSigninConfirmationInput) signup.ConfirmInput

	// A Template's content, from which the server renders its body (ADR 0218); the body an update
	// takes with the read is not read (ADR 0206).
	// goverter:map Doc | blocksIn
	// goverter:map Style | styleIn
	// goverter:map PreviewText | previewTextIn
	TemplateCreate(source *siteapi.SiteCreateTemplateInput) emailtemplates.CreateInput
	// goverter:map Doc | blocksPatch
	// goverter:map Style | stylePatch
	// goverter:map PreviewText | previewTextPatch
	TemplateUpdate(source *siteapi.SiteUpdateTemplateInput) emailtemplates.UpdateInput
	// goverter:enum:transform value
	TemplatePurpose(source siteapi.TemplatePurpose) templatepurpose.Purpose
	// goverter:useEmptyOnNil:slice
	TemplatePurposes(source []siteapi.TemplatePurpose) []templatepurpose.Purpose
	MessageStyleIn(source siteapi.MessageStyleInput) emailblocks.Style
	// What a message's editor holds, unsaved, for its Preview (ADR 0218).
	// goverter:map Doc | blocksOf
	// goverter:map Style | styleIn
	// goverter:map PreviewText | previewTextIn
	EmailPreview(source *siteapi.SitePreviewEmailInput) brandkits.PreviewInput

	// The proofs User deletion asks (ADR 0176, ADR 0330): a code left out is blank, as the use case reads it.
	// goverter:map CurrentPassword Password
	PasswordProof(source *siteapi.SitePasswordProofInput) userdeletion.ProvePasswordInput
	DeletionLinkProof(source *siteapi.SiteDeletionLinkProofInput) userdeletion.ProveLinkInput

	// An optional consent's change (ADR 0062): the consent is the path's and whether it is given
	// is the operation's, a give or a withdrawal, which the handler assigns.
	// goverter:ignore Key Accepted
	OptionalConsentAcceptance(source *siteapi.SiteOptionalConsentAcceptance) consentrecords.SetOptionalConsentInput
	// goverter:ignore Key Accepted
	OptionalConsentWithdrawal(source *siteapi.SiteOptionalConsentWithdrawal) consentrecords.SetOptionalConsentInput

	// The app records SMS consent as given now: it states no time.
	// goverter:ignore OccurredAt kind
	ConsentEvidence(source *siteapi.ConsentEvidence) confirmations.Evidence
	// A member's Engagement tracking observation of one of a Contact's Destinations (ADR 0120): the
	// state is the operation's, a grant or a refusal, which the handler assigns.
	// goverter:ignore State
	EngagementTrackingByMember(source *siteapi.SiteRecordEngagementTrackingInput) engagementtracking.MemberInput
	// goverter:enum:transform value
	EngagementTrackingChannel(source siteapi.EngagementTrackingChannel) channels.Channel
	// A Channel state is Send eligibility's (ADR 0213), member by member: see ChannelStateToResource.
	// goverter:enum:transform value
	ChannelStateIn(source siteapi.ChannelState) eligibility.State
	// An opt-out a member records from a Contact's page (ADR 0213); the Contact is the path's.
	// goverter:ignore ContactID
	// goverter:map SendingSource Source | requiredSendingSourceIn
	ContactOptOut(source *siteapi.ContactOptOutInput) (unsubscriberecording.ContactOptOutInput, error)
	// goverter:enum:transform value
	IntegrationChannelIn(source siteapi.IntegrationChannel) channels.Channel
	// goverter:enum:transform value
	ChannelStateChannelIn(source siteapi.ChannelStateChannel) channels.Channel
	// goverter:enum:transform value
	EngagementTrackingState(source siteapi.EngagementTrackingState) trackingconsent.State
	// Where an email Broadcast's Test send goes. OnlyTo is an Agent connection's (ADR 0132), which /ui has
	// none of.
	// goverter:ignore OnlyTo
	EmailTestAddress(source *siteapi.SiteTestSendEmailBroadcastInput) outboundmessages.EmailTestAddress
	// A new email Broadcast (ADR 0210): its content is email's, an omitted one an empty subject and
	// body from the Integration's From.
	// goverter:map . Content | emailCreateContent
	// goverter:map . MoreContent | emailMoreContent
	// goverter:map . Split
	EmailBroadcastCreate(source *siteapi.SiteCreateEmailBroadcastInput) broadcasts.CreateInput
	// An email Broadcast's update writes it whole (ADR 0203): every field is set, and null clears a
	// reference.
	// goverter:map Name | nameSet
	// goverter:map SegmentID SegmentID | nilEntityIDSet
	// goverter:map TopicID TopicID | nilEntityIDSet
	// goverter:map IntegrationID IntegrationID | nilEntityIDSet
	// goverter:map FromEmail Content | emailContentPatch
	// goverter:map Variants Variants | emailVariants
	// goverter:map . Split
	EmailBroadcastUpdate(source *siteapi.SiteUpdateEmailBroadcastInput) broadcasts.UpdateInput

	// A WhatsApp message's content: a template and a Liquid expression for each value it takes.
	WhatsAppContent(source siteapi.WhatsAppContent) outboundmessages.WhatsAppContent
	WhatsAppVariable(source siteapi.WhatsAppVariable) outboundmessages.WhatsAppVariable
	WhatsAppHeaderMedia(source siteapi.WhatsAppHeaderMedia) outboundmessages.WhatsAppMedia
	// goverter:enum:transform value
	WhatsAppMediaKind(source siteapi.WhatsAppMediaKind) messaging.WhatsAppMediaKind
	// The Test send of a WhatsApp message. The Integration is the path's and EmailOnly the handler's
	// to set (ADR 0132).
	// goverter:ignore IntegrationID
	// goverter:ignore EmailOnly
	SendWhatsAppTest(source *siteapi.TestSendWhatsAppInput) outboundmessages.SendWhatsAppTestInput
	// Where an SMS Broadcast's Test send goes. EmailOnly is an Agent connection's (ADR 0132), which /ui
	// has none of.
	// goverter:ignore EmailOnly
	SMSTestAddress(source *siteapi.SiteTestSendSMSBroadcastInput) outboundmessages.SMSTestAddress
	// A new SMS Broadcast (ADR 0210): its content is SMS's, an omitted one an empty text with link
	// tracking on.
	// goverter:map . Content | smsCreateContent
	// goverter:map . MoreContent | smsMoreContent
	// goverter:map . Split
	SmsBroadcastCreate(source *siteapi.SiteCreateSMSBroadcastInput) broadcasts.CreateInput
	// An SMS Broadcast's update writes it whole (ADR 0203), as email's.
	// goverter:map Name | nameSet
	// goverter:map SegmentID SegmentID | nilEntityIDSet
	// goverter:map TopicID TopicID | nilEntityIDSet
	// goverter:map IntegrationID IntegrationID | nilEntityIDSet
	// The Broadcast's own content is email's From address alone, so this Channel's edit has none: its Variants
	// carry theirs.
	// goverter:ignore Content
	// goverter:map Variants Variants | smsVariants
	// goverter:map . Split
	SmsBroadcastUpdate(source *siteapi.SiteUpdateSMSBroadcastInput) broadcasts.UpdateInput
	// A new WhatsApp Broadcast (ADR 0210): an omitted content has no template chosen.
	// goverter:map . Content | whatsAppCreateContent
	// goverter:map . MoreContent | whatsAppMoreContent
	// goverter:map . Split
	WhatsAppBroadcastCreate(source *siteapi.SiteCreateWhatsAppBroadcastInput) broadcasts.CreateInput
	// A WhatsApp Broadcast's update writes it whole (ADR 0203), as email's.
	// goverter:map Name | nameSet
	// goverter:map SegmentID SegmentID | nilEntityIDSet
	// goverter:map TopicID TopicID | nilEntityIDSet
	// goverter:map IntegrationID IntegrationID | nilEntityIDSet
	// The Broadcast's own content is email's From address alone, so this Channel's edit has none: its Variants
	// carry theirs.
	// goverter:ignore Content
	// goverter:map Variants Variants | whatsAppVariants
	// goverter:map . Split
	WhatsAppBroadcastUpdate(source *siteapi.SiteUpdateWhatsAppBroadcastInput) broadcasts.UpdateInput
	WhatsAppTemplateReplacement(source *siteapi.SiteReplaceWhatsAppTemplateInput) broadcasts.ReplaceTemplateInput
	// A new Telegram Broadcast (ADR 0210): its content is Telegram's, an omitted one an empty text
	// with no image, no buttons, the link preview on and no unsubscribe button.
	// goverter:map . Content | telegramCreateContent
	// goverter:map . MoreContent | telegramMoreContent
	// goverter:map . Split
	TelegramBroadcastCreate(source *siteapi.SiteCreateTelegramBroadcastInput) broadcasts.CreateInput
	// A Telegram Broadcast's update writes it whole (ADR 0203), as email's.
	// goverter:map Name | nameSet
	// goverter:map SegmentID SegmentID | nilEntityIDSet
	// goverter:map TopicID TopicID | nilEntityIDSet
	// goverter:map IntegrationID IntegrationID | nilEntityIDSet
	// The Broadcast's own content is email's From address alone, so this Channel's edit has none: its Variants
	// carry theirs.
	// goverter:ignore Content
	// goverter:map Variants Variants | telegramVariants
	// goverter:map . Split
	TelegramBroadcastUpdate(source *siteapi.SiteUpdateTelegramBroadcastInput) broadcasts.UpdateInput

	// The From address is the Broadcast's, beside its Variants: the functions that call these set it.
	//
	// The content of each Channel's Variant on update, written whole: each field is set, an empty
	// sender name clears it, and the document, its style and its preview text are written, from which the server renders
	// the body (ADR 0218); the body the content takes with the read is not read.
	// goverter:map Subject | stringSet
	// goverter:map PreviewText | previewTextSet
	// goverter:map Style | styleSet
	// goverter:map Doc | blocksPatch
	// goverter:map FromName | emptyClears
	// goverter:ignore FromEmail
	SiteEmailBroadcastVariantPatch(source siteapi.SiteEmailBroadcastVariantInput) broadcasts.EmailContentPatch
	// goverter:map Text | stringSet
	// goverter:map ImageURL ImageURL | stringSet
	// goverter:map Buttons | buttonsSet
	// goverter:map LinkPreview | boolSet
	// goverter:map UnsubscribeButton | stringSet
	SiteTelegramBroadcastVariantPatch(source siteapi.SiteTelegramBroadcastVariantInput) broadcasts.TelegramContentPatch
	// goverter:map Text | stringSet
	// goverter:map LinkTracking | boolSet
	SiteSmsBroadcastVariantPatch(source siteapi.SiteSMSBroadcastVariantInput) broadcasts.SMSContentPatch
	// The content of each Channel's Variant on create; an email one without a style takes the Brand kit's.
	// goverter:ignore FromEmail
	// goverter:map Doc | emailBlocksIn
	// goverter:map Style | styleIn
	// goverter:map PreviewText | previewTextIn
	EmailBroadcastVariantIn(source siteapi.EmailBroadcastVariantInput) broadcasts.EmailContentInput
	TelegramBroadcastVariantIn(source siteapi.TelegramBroadcastVariantInput) broadcasts.TelegramContentInput
	SmsBroadcastVariantIn(source siteapi.SMSBroadcastVariantInput) broadcasts.SMSContentInput
	// goverter:map Weekdays | weekdaysIn
	// goverter:map DayOfMonth | dayOfMonthIn
	BroadcastSeriesSchedule(source siteapi.BroadcastSeriesScheduleInput) seriesdef.Schedule
	// goverter:enum:transform value
	BroadcastSeriesRecurrence(source siteapi.BroadcastSeriesRecurrence) seriesdef.Recurrence
	// goverter:map Channel Channels
	// goverter:map . Page | seriesPageIn
	BroadcastSeriesList(source siteapi.SiteBroadcastSeriesListParams) series.ListInput
	// goverter:ignore Definition
	BroadcastSeriesCreate(source *siteapi.SiteCreateBroadcastSeriesInput) series.CreateInput
	// The content of a series, written whole as its editor holds it (ADR 0203). The From address is the
	// series', beside its content, so the function that calls this sets it.
	// goverter:ignore FromEmail
	// goverter:map Doc | emailBlocksIn
	// goverter:map Style | seriesStyleIn
	// goverter:map PreviewText | seriesPreviewTextIn
	EmailBroadcastSeriesContent(source siteapi.SiteEmailBroadcastSeriesContentInput) broadcasts.EmailContentInput
	TelegramBroadcastSeriesContent(source siteapi.SiteTelegramBroadcastSeriesContentInput) broadcasts.TelegramContentInput
	SmsBroadcastSeriesContent(source siteapi.SiteSMSBroadcastSeriesContentInput) broadcasts.SMSContentInput
	// goverter:map . Content | emailSeriesContentIn
	// goverter:map . Refs
	// goverter:map FeedURL | seriesFeedURLIn
	EmailBroadcastSeriesDefinition(source siteapi.SiteEmailBroadcastSeriesDefinitionInput) series.Definition
	// goverter:ignore Revision
	// goverter:map Definition | emailSeriesDefinitionPtr
	EmailBroadcastSeriesUpdate(source *siteapi.SiteUpdateEmailBroadcastSeriesInput) series.UpdateInput
	// goverter:map . Content | smsSeriesContentIn
	// goverter:map . Refs
	// goverter:map FeedURL | seriesFeedURLIn
	SmsBroadcastSeriesDefinition(source siteapi.SiteSMSBroadcastSeriesDefinitionInput) series.Definition
	// goverter:ignore Revision
	// goverter:map Definition | smsSeriesDefinitionPtr
	SmsBroadcastSeriesUpdate(source *siteapi.SiteUpdateSMSBroadcastSeriesInput) series.UpdateInput
	// goverter:map . Content | whatsAppSeriesContentIn
	// goverter:map . Refs
	// goverter:map FeedURL | seriesFeedURLIn
	WhatsAppBroadcastSeriesDefinition(source siteapi.SiteWhatsAppBroadcastSeriesDefinitionInput) series.Definition
	// goverter:ignore Revision
	// goverter:map Definition | whatsAppSeriesDefinitionPtr
	WhatsAppBroadcastSeriesUpdate(source *siteapi.SiteUpdateWhatsAppBroadcastSeriesInput) series.UpdateInput
	// goverter:map . Content | telegramSeriesContentIn
	// goverter:map . Refs
	// goverter:map FeedURL | seriesFeedURLIn
	TelegramBroadcastSeriesDefinition(source siteapi.SiteTelegramBroadcastSeriesDefinitionInput) series.Definition
	// goverter:ignore Revision
	// goverter:map Definition | telegramSeriesDefinitionPtr
	TelegramBroadcastSeriesUpdate(source *siteapi.SiteUpdateTelegramBroadcastSeriesInput) series.UpdateInput
	// The list's filter; the send states go member by member (BroadcastSendStates), the order by BroadcastsOrder
	// (the contract declares its default).
	// goverter:map SendState SendStates
	// goverter:map Channel Channels
	// goverter:map Order.Value Order
	BroadcastsListFilter(source siteapi.SiteBroadcastsListParams) broadcasts.ListFilter
	// goverter:map Purpose Purposes
	TemplatesListFilter(source siteapi.SiteTemplatesListParams) emailtemplates.ListFilter
	// The lists of Segments and Suppressions: the kept ones or the archived (lifted) ones, and a search.
	SegmentsListFilter(source siteapi.SiteSegmentsListParams) segments.ListFilter
	// The list of Topics: the kept ones or the archived ones, and a search.
	TopicsListFilter(source siteapi.SiteTopicsListParams) topics.ListFilter
	SuppressionsListFilter(source siteapi.SiteSuppressionsListParams) suppressions.ListFilter
	SendingDomainsListFilter(source siteapi.SiteSendingDomainsListParams) sendingdomains.ListFilter
	// goverter:enum:transform value
	AuditActionIn(source siteapi.AuditAction) auditaction.Action
	// The Audit log's filter: an absent bound is unbounded and an absent filter matches every entry.
	// goverter:map ActorKind | auditActorKindIn
	// goverter:map Action | auditActionIn
	// goverter:map From | optTimestampIn
	// goverter:map To | optTimestampIn
	AuditFilter(source siteapi.SiteAuditListParams) events.AuditFilter
	// The export takes the filter of the list, so it matches what the page shows.
	// goverter:map ActorKind | auditActorKindIn
	// goverter:map Action | auditActionIn
	// goverter:map From | optTimestampIn
	// goverter:map To | optTimestampIn
	AuditExportFilter(source siteapi.SiteAuditExportParams) events.AuditFilter
	// The Organization audit log has a filter and actions of its own.
	// goverter:map ActorKind | auditActorKindIn
	// goverter:map Action | organizationAuditActionIn
	// goverter:map From | optTimestampIn
	// goverter:map To | optTimestampIn
	OrganizationAuditFilter(source siteapi.SiteOrganizationAuditListParams) auditlog.OrganizationFilter
	// goverter:map ActorKind | auditActorKindIn
	// goverter:map Action | organizationAuditActionIn
	// goverter:map From | optTimestampIn
	// goverter:map To | optTimestampIn
	OrganizationAuditExportFilter(source siteapi.SiteOrganizationAuditExportParams) auditlog.OrganizationFilter
	// Who exports which log is the admitted caller's, which the handler assigns.
	// goverter:map . Filter
	// goverter:ignore OrganizationID Actor
	OrganizationAuditExport(source siteapi.SiteOrganizationAuditExportParams) auditlog.OrganizationExportInput
	// goverter:map OccurredAfter | optTimestampIn
	// goverter:map OccurredBefore | optTimestampIn
	EventsLogFilter(source siteapi.SiteEventsListParams) eventlogpage.LogFilter
	// goverter:map Source | trackingSourceIn
	// goverter:map Call | trackingCallIn
	// goverter:map Outcome | trackingOutcomeIn
	// goverter:map InputID InputID | entityIDIn
	LiveEventsFilter(source siteapi.SiteLiveEventsListParams) trackingattempts.Filter
	// Schedule's time is a local date and time, which the module reads on the Workspace's clock
	// (ADR 0206). The Workspace time zone is the caller's Workspace's, which the handler assigns.
	// goverter:map Schedule | localScheduleIn
	// goverter:ignore WorkspaceZone
	BroadcastSchedule(source *siteapi.SiteScheduleBroadcastInput) broadcasts.LocalScheduleInput
	// The Workspace time zone is the caller's Workspace's, which the handler assigns.
	// goverter:map SegmentVersion | optVersionIn
	// goverter:map Schedule | optLocalScheduleIn
	// goverter:ignore WorkspaceZone
	BroadcastOutsideWindow(source *siteapi.SiteSendingWindowForecastInput) (broadcasts.WindowInput, error)
	// The Workspace time zone is the caller's Workspace's, which the handler assigns.
	// goverter:map . Planned | plannedStartIn
	// goverter:ignore WorkspaceZone
	BroadcastReview(source siteapi.SiteBroadcastsReviewParams) (broadcasts.LocalReviewInput, error)
	// goverter:map Kind Kinds
	// goverter:map Channel Channels
	// goverter:map DeliveryState DeliveryStates
	// goverter:map CreatedAfter | optTimestampIn
	// goverter:map CreatedBefore | optTimestampIn
	// goverter:map ContactID | entityIDPtrIn
	// goverter:ignore BroadcastID AutomationID
	MessagesListFilter(source siteapi.SiteMessagesListParams) outboundmessages.ListFilter
	// goverter:enum:transform value
	MessageKind(source siteapi.MessageKind) messagekind.Kind
	// goverter:enum:transform value
	MessageDeliveryState(source siteapi.MessageDeliveryState) outboundmessages.DeliveryState
	// goverter:map State States
	AutomationsListFilter(source siteapi.SiteAutomationsListParams) automations.ListFilter
	EnrollmentTargetFilter(source siteapi.SiteAutomationEnrollmentTargetsListParams) automations.EnrollmentTargetFilter
	// goverter:map State States
	RulesListFilter(source siteapi.SiteRulesListParams) rules.ListFilter
	EnrollmentsFilter(source siteapi.SiteEnrollmentsListParams) automations.EnrollmentsFilter
	// goverter:map Action Event
	FiringsFilter(source siteapi.SiteRuleFiringsListParams) rules.FiringsFilter
	// goverter:map ContactID ContactID | entityIDIn
	SkippedEntriesFilter(source siteapi.SiteSkippedEntriesListParams) automations.SkippedEntriesFilter
	// The Contact a Data export names by its id.
	// goverter:map ContactID ID | entityKeyPtrIn
	// goverter:ignore Email
	ContactDataExport(source siteapi.SiteContactDataExportsCreateParams) dataexport.OpenInput
	// The Contact a Data export names by the email address it holds.
	// goverter:ignore ID
	PrivacyDataExport(source *siteapi.SitePrivacyRequestInput) dataexport.OpenInput
	// The Contacts a CSV export takes and its columns (ADR 0138). The selection's filter is the
	// request's query, the Contacts list's own (ContactsSelectionFilter), and the session the
	// request's, which the handler assigns.
	// goverter:map ContactIds Selection | chosenContactsIn
	// goverter:ignore Session
	ContactCsvExport(source *siteapi.SiteContactCsvExportInput) contactsexport.LinkInput
	// The Contacts list's filter: the Channel states member by member (ChannelStateIn).
	// goverter:map Country Countries
	// goverter:map Channel | anyChannelIn
	// goverter:map ChannelState States
	// goverter:map LeftTopic LeftTopicIDs | leftTopicsIn
	// goverter:map CreatedAfter | optTimestampIn
	// goverter:map UpdatedAfter | optTimestampIn
	ContactsListFilter(source siteapi.SiteContactsListParams) contacts.Filter
	ContactsListOrder(source siteapi.SiteContactsListParams) contacts.ListOrder
	// The Contacts list: its filter and its order, both read from the query.
	// goverter:map . Filter
	// goverter:map . Order
	ContactsList(source siteapi.SiteContactsListParams) contacts.ListInput
	// The Contacts list's filter of the Tags the matched Contacts carry, read as ContactsListFilter
	// reads it.
	// goverter:map Country Countries
	// goverter:map Channel | anyChannelIn
	// goverter:map ChannelState States
	// goverter:map LeftTopic LeftTopicIDs | leftTopicsIn
	// goverter:map CreatedAfter | optTimestampIn
	// goverter:map UpdatedAfter | optTimestampIn
	ContactTagCountsFilter(source siteapi.SiteContactTagCountsListParams) contacts.Filter
	// The Contacts selected in the list to erase (ADR 0283). The filter is the request's query
	// (ContactsSelectionFilter), which the handler assigns.
	// goverter:map ContactIds Selection | chosenContactsIn
	ContactErasure(source *siteapi.SiteStartContactErasureInput) bulkerasure.OfSelection
	// The Contacts list's filter the query of an action on everything it matches carries, read as
	// ContactsListFilter reads it. The params of those actions are one shape, which their handlers
	// convert to this one.
	// goverter:map Country Countries
	// goverter:map Channel | anyChannelIn
	// goverter:map ChannelState States
	// goverter:map LeftTopic LeftTopicIDs | leftTopicsIn
	// goverter:map CreatedAfter | optTimestampIn
	// goverter:map UpdatedAfter | optTimestampIn
	ContactsSelectionFilter(source siteapi.SiteContactErasuresCreateParams) contacts.Filter
	// goverter:enum:transform value
	SendingSourceKindIn(source siteapi.SendingSourceKind) sendingsource.Kind
	// goverter:enum:transform value
	ContactCsvColumn(source siteapi.ContactCsvColumn) contactsexport.Column
	// The link of a CSV export followed. The session is the request's, which the handler assigns.
	// goverter:ignore Session
	ContactCsvExportFollow(source siteapi.SiteContactCsvExportsDownloadParams) contactsexport.OpenInput

	// goverter:map EventTypes | webhookEventTypesIn
	// goverter:ignore Authority Guard
	WebhookCreate(source *siteapi.CreateWebhookInput) webhookendpoints.CreateInput
	// The sample of a webhook test. The caller's authority over what it receives is the request's,
	// which the handler assigns.
	// goverter:map EventType | WebhookEventType
	// goverter:ignore Authority
	WebhookTest(source *siteapi.TestWebhookInput) webhookendpoints.TestSendInput
	// goverter:map EventTypes | webhookEventTypesPatch
	// goverter:map ExcludedAPITokenIds ExcludedAPITokenIDs | entityIDsPatch
	// goverter:ignore Authority Guard
	WebhookUpdate(source *siteapi.SiteUpdateWebhookInput) webhookendpoints.UpdateInput

	// goverter:map DkimSelector Selector
	// goverter:map DefaultReplyTo | nilEmailPtrIn
	SendingDomainCreate(source *siteapi.CreateSendingDomainInput) sendingdomains.CreateInput
	// The frontend edits the default Reply-To alone; the selector stays /api's.
	// goverter:ignore Selector
	// goverter:map DefaultReplyTo | nilEmailPatch
	SendingDomainReplyToUpdate(source *siteapi.UpdateSiteSendingDomainInput) sendingdomains.UpdateInput

	ContactMergeChoice(source *siteapi.SiteContactMergeChoice) contactmerge.Choice
	// goverter:ignore UserID
	ContactMergeConfirmation(source *siteapi.SiteContactMergeInput) contactmerge.Confirmation

	// goverter:map . Attributes
	ContactCreate(source *siteapi.SiteCreateContactInput) contacts.CreateInput
	// A new Contact of the fields the frontend edits (ADR 0203): an empty text or a null is not given.
	// goverter:ignore SubjectID CustomFields EmailVerified
	// goverter:map Email | emptyNil
	// goverter:map Phone | emptyNil
	// goverter:map FirstName | emptyNil
	// goverter:map LastName | emptyNil
	// goverter:map TimeZone | nilTimeZonePtrIn
	// goverter:map Country | nilCountryPtrIn
	// goverter:map Locale | emptyNil
	// goverter:map City | emptyNil
	// goverter:map Avatar | emptyNil
	// goverter:map Birthday | nilDateIn
	ContactAttributes(source siteapi.SiteCreateContactInput) contacts.Attributes
	// An update writes the fields the frontend edits whole (ADR 0203): an empty text or a null clears
	// one, and the tags are the complete set. Of the custom fields it takes the changed ones alone
	// (ADR 0415), and the subject id is kept. A Member says nothing of whether the address is verified (ADR 0428).
	// goverter:map . Core
	// goverter:ignore SubjectID CustomFields Origin EmailVerified
	// goverter:map CustomFields CustomFieldEdits | nilObjectIn
	// goverter:map Email | emptyClears
	// goverter:map Phone | emptyClears
	// goverter:map Tags | listSet
	ContactUpdate(source *siteapi.SiteUpdateContactInput) contacts.UpdateInput
	// goverter:map FirstName | emptyClears
	// goverter:map LastName | emptyClears
	// goverter:map TimeZone | nilTimeZoneSet
	// goverter:map Country | nilCountrySet
	// goverter:map Locale | emptyClears
	// goverter:map City | emptyClears
	// goverter:map Avatar | emptyClears
	// goverter:map Birthday | nilDateSet
	ContactCore(source siteapi.SiteUpdateContactInput) contacts.Core

	CustomFieldUpdate(source *siteapi.SiteUpdateCustomFieldInput) contacts.CustomFieldUpdateInput
	// goverter:enum:map CustomFieldTypeString String
	// goverter:enum:map CustomFieldTypeNumber Number
	// goverter:enum:map CustomFieldTypeBool Bool
	// goverter:enum:map CustomFieldTypeDatetime Datetime
	CustomFieldType(source siteapi.CustomFieldType) customfieldtype.Type

	// goverter:enum:transform value
	EnrollmentProgressState(source siteapi.EnrollmentProgressState) runstate.ProgressState
	// goverter:enum:transform value
	TrackingCall(source siteapi.SiteTrackingCall) trackingcall.Call

	IntegrationCreate(source *siteapi.SiteCreateIntegrationInput) (integrations.CreateInput, error)
	// The credentials are saved apart (IntegrationCredentials): an update keeps them.
	// goverter:ignore Config
	IntegrationUpdate(source *siteapi.SiteUpdateIntegrationInput) (integrations.UpdateInput, error)
	// A save of the credentials changes the config alone.
	// goverter:ignore Revision Name Enabled IsDefault Inbound RetireSecrets
	IntegrationCredentials(source *siteapi.SiteSaveIntegrationCredentialsInput) (integrations.UpdateInput, error)

	// goverter:map Condition | createSegmentCondition
	SegmentCreate(source *siteapi.CreateSegmentInput) (segments.CreateInput, error)
	// goverter:map Condition | segmentConditionPatch
	SegmentUpdate(source *siteapi.SiteUpdateSegmentInput) (segments.UpdateInput, error)
	// goverter:map Condition | segmentConditionIn
	// goverter:ignore Sample
	SegmentPreview(source *siteapi.SitePreviewSegmentInput) (segmentpreview.Input, error)

	// The frontend names no revision: the last write wins (ADR 0205).
	// goverter:ignore Revision
	// goverter:map Name | nameSet
	// goverter:map Matcher | resultMatcherSet
	WorkspaceResultUpdate(source *siteapi.SiteWorkspaceResultInput) (workspaceresults.UpdateInput, error)

	TopicCreate(source *siteapi.SiteCreateTopicInput) topics.CreateInput
	// goverter:ignore Revision
	// goverter:map Name | nameSet
	TopicUpdate(source *siteapi.SiteUpdateTopicInput) topics.UpdateInput

	// A Step of a fork's path as a Step of the root's union: the two unions have the same arms, so
	// an arm one of them lacks fails generation (pathStepsIn).
	// goverter:skipCopySameType
	PathStepInputSum(source siteapi.PathStepInputSum) siteapi.AutomationStepInputSum
	// goverter:enum:transform value
	PathStepInputType(source siteapi.PathStepInputSumType) siteapi.AutomationStepInputSumType
	// A Step of a Split's path as a Step of the root's union, as PathStepInputSum (splitPathStepsIn).
	// goverter:skipCopySameType
	SplitPathStepInputSum(source siteapi.SplitPathStepInputSum) siteapi.AutomationStepInputSum
	// goverter:enum:transform value
	SplitPathStepInputType(source siteapi.SplitPathStepInputSumType) siteapi.AutomationStepInputSumType
	// The Conditions of a Branch being edited, whose need of an unknown path the editor asks.
	BranchConditions(source []siteapi.BranchConditionInput) ([]conditiontree.Branch, error)
	// A version's root path; each Step is picked by automationStepIn.
	AutomationPath(source siteapi.AutomationPathInput) (automationstep.Path, error)
	// The arms of a Step, which automationStepIn picks; the Step's id is the arm's, which it
	// takes. The body is the save's own: the module renders it from the step's content (ADR 0218).
	// A step without a style takes the Brand kit's (styleIn).
	// goverter:ignore Body
	// goverter:map Doc | blocksIn
	// goverter:map Style | styleIn
	// goverter:map PreviewText | previewTextIn
	EmailStepIn(source siteapi.EmailStepInput) automationstep.Email
	TelegramStepIn(source siteapi.TelegramStepInput) automationstep.Telegram
	SmsStepIn(source siteapi.SMSStepInput) automationstep.SMS
	// goverter:map Content | whatsAppStepContentIn
	WhatsAppStepIn(source siteapi.WhatsAppStepInput) automationstep.WhatsApp
	WaitStepIn(source siteapi.WaitStepInput) automationstep.Wait
	// goverter:map Until | waitUntilMomentIn
	WaitUntilStepIn(source siteapi.WaitUntilStepInput) (automationstep.WaitUntil, error)
	WaitUntilTimeOfDayIn(source siteapi.WaitUntilTimeOfDayInput) automationstep.TimeOfDay
	// goverter:enum:transform value
	WeekdayIn(source siteapi.Weekday) localcalendar.Weekday
	ApplyTagStepIn(source siteapi.ApplyTagStepInput) automationstep.ApplyTag
	RemoveTagStepIn(source siteapi.RemoveTagStepInput) automationstep.RemoveTag
	EnrollStepIn(source siteapi.EnrollStepInput) automationstep.Enroll
	// goverter:map . Call
	HttpStepIn(source siteapi.HTTPStepInput) automationstep.HTTP
	TelegramButton(source siteapi.TelegramButtonInput) telegram.Button
	// goverter:map Trigger | automationTriggerIn
	// goverter:map Trigger Entry | automationEntryIn
	// goverter:map ExitEvents | automationExitsIn
	// goverter:map GoalEvent | automationGoalIn
	AutomationCreate(source *siteapi.CreateAutomationInput) (automations.CreateInput, error)
	// goverter:map Trigger | automationTriggerPtrIn
	// goverter:map Trigger Entry | automationEntryPtrIn
	// goverter:map ExitEvents | automationExitsPtrIn
	// goverter:map GoalEvent | automationGoalPatch
	// goverter:map TopicID Topic | nilEntityIDPatch
	// goverter:map PublicName | nilNamePatch
	AutomationUpdate(source *siteapi.SiteUpdateAutomationInput) (automations.UpdateInput, error)

	// An Action carries the fields of every kind; the rules module reads its kind's (ADR 0206).
	RuleActions(source []siteapi.SiteRuleActionInput) []ruleaction.Action
	// goverter:map . Call
	// goverter:map . EnrollMember | ruleEnrollIn
	// goverter:map . NotifyMember | ruleNotifyIn
	// goverter:map . SetFieldMember | ruleSetFieldIn
	// goverter:map . OptOutMember | ruleOptOutIn
	RuleAction(source siteapi.SiteRuleActionInput) ruleaction.Action
	RuleEditActions(source []siteapi.SiteRuleActionEdit) []ruleaction.Action
	// goverter:map . Call
	// goverter:map . EnrollMember | ruleEnrollEditIn
	// goverter:map . NotifyMember | ruleNotifyEditIn
	// goverter:map . SetFieldMember | ruleSetFieldEditIn
	// goverter:map . OptOutMember | ruleOptOutEditIn
	RuleEditAction(source siteapi.SiteRuleActionEdit) ruleaction.Action
	// goverter:map Condition | ruleConditionIn
	// goverter:map TriggerEvents | ruleTriggersIn
	RuleCreate(source *siteapi.SiteCreateRuleInput) (rules.CreateInput, error)
	// An update replaces the name and the draft's definition (ADR 0203).
	// goverter:map Condition | ruleConditionSetIn
	// goverter:map TriggerEvents | ruleTriggersSetIn
	RuleUpdate(source *siteapi.SiteUpdateRuleInput) (rules.UpdateInput, error)

	TokenCreate(source *siteapi.SiteCreateTokenInput) apitokens.Input
	OrganizationTokenCreate(source *siteapi.SiteCreateOrganizationTokenInput) organizationtokens.Input
	// goverter:ignore User Proof
	PersonalTokenCreate(source *siteapi.SiteCreatePersonalTokenInput) apitokens.PersonalInput

	// An empty footer is none set: the Workspace then has the default.
	// goverter:map Footer | footerIn
	BrandKitSave(source *siteapi.SiteSaveBrandKitInput) brandkits.Input

	// goverter:map TurnstileToken BotToken
	SignUp(source *siteapi.SiteSignUpInput) signup.SignUpInput
	SignupAnswers(source []siteapi.SiteSignupItemAnswer) []consentanswers.Answer

	// The inviting User is the session's, not the request's: the handler sets it.
	// goverter:ignore InvitedBy
	InvitationCreate(source *siteapi.SiteCreateInvitationInput) invitations.InviteInput
	// Who resends comes from the session, which the handler assigns.
	// goverter:map InvitationID ID
	// goverter:ignore InvitedBy
	InvitationResend(source siteapi.SiteInvitationsResendParams) invitations.ResendInput
	// The Membership changed is the path's, not the request's: the handler sets it.
	// goverter:ignore ID
	MembershipRoleChange(source *siteapi.SiteUpdateMembershipInput) memberships.ChangeRoleInput
	// The Member who uploads is the caller, whose Membership the handler sets.
	// goverter:map Data File | fileIn
	// goverter:ignore MembershipID
	ContactImportUpload(source siteapi.SiteContactImportsCreateReq) contactimports.UploadInput
	// The Member who uploads is the caller, whose Membership the handler sets.
	// goverter:map Data File | fileIn
	// goverter:ignore MembershipID
	ImageUpload(source siteapi.SiteImagesCreateReq) imageupload.Input
	// The role a mapping is saved with is the caller's, which the handler sets.
	// goverter:map . Mapping | contactImportMappingIn
	// The Role of the Member who saves is the caller's, which the handler sets.
	// The name of the Member who saves is the caller's too.
	// goverter:ignore Role MembershipID MemberName
	ContactImportMapping(source *siteapi.ContactImportMappingInput) contactimports.MappingInput
	// The session a link is followed in is the request's, which the handler sets.
	// goverter:ignore Session
	ContactImportReport(source siteapi.SiteContactImportsReportParams) contactimports.ReportInput
	// goverter:map Origin Origins
	// goverter:ignore From To
	AdSpendListFilter(source siteapi.SiteAdSpendListParams) adspend.ListFilter
	// goverter:enum:transform value
	AdSpendOriginIn(source siteapi.AdSpendOrigin) adspendorigin.Origin
	// goverter:map Spend | adSpendAmountIn
	// goverter:map FirstDay | adSpendDayIn
	// goverter:map LastDay | adSpendDayIn
	AdSpendEntry(source *siteapi.SiteAdSpendEntryInput) adspend.EntryInput
	// The file is the request's body, which the handler sets.
	// goverter:ignore File
	AdSpendFilePreview(source siteapi.SiteAdSpendPreviewFileParams) adspend.FileInput
	// goverter:ignore File
	AdSpendFileLoad(source siteapi.SiteAdSpendLoadFileParams) adspend.FileInput
	// goverter:enum:transform value
	ContactImportDateFormatIn(source siteapi.ContactImportDateFormat) csvimport.DateFormat
	// goverter:enum:transform value
	ContactImportDecimalSeparatorIn(source siteapi.ContactImportDecimalSeparator) csvimport.DecimalSeparator
	// goverter:enum:transform value
	ContactImportRefusalIn(source siteapi.ContactImportRefusal) csvimport.Refusal
	// goverter:enum:transform value
	ContactImportRefusalChannelIn(source siteapi.ContactImportRefusalChannel) channels.Channel
	// goverter:enum:transform value
	ContactImportConsentChannelIn(source siteapi.ContactImportConsentChannel) channels.Channel
	// Every answer was checked against the contract's enums when the request was decoded.
	SignupSurvey(source *siteapi.SiteSignupSurveyInput) signupsurveyresponses.Answers

	// goverter:enum:transform value
	EntryPolicy(source siteapi.EntryPolicy) entrypolicy.Policy
	// goverter:enum:transform value
	DateRecurrence(source siteapi.DateRecurrence) localcalendar.Recurrence
	// A date Trigger and a Wait until on a date take the same occurrence of a date (ADR 0126).
	DateTriggerIn(source siteapi.DateTriggerInput) datetrigger.Date
	WaitUntilDateIn(source siteapi.WaitUntilDateInput) datetrigger.Date
	// goverter:enum:transform value
	SuppressionChannel(source siteapi.SuppressionChannel) channels.Channel
	// The report's period and the version whose Splits it reads, the live one when the request names none.
	// goverter:map . Period | automationReportPeriodIn
	// goverter:map Version | reportVersionIn
	AutomationReportInput(source siteapi.SiteAutomationReportsGetParams) automations.ReportInput
	// The contract names a send state BroadcastSendState<Member>, ent SendState<Member>: each member is mapped.
	// goverter:enum:map BroadcastSendStateDraft Draft
	// goverter:enum:map BroadcastSendStateScheduled Scheduled
	// goverter:enum:map BroadcastSendStateSending Sending
	// goverter:enum:map BroadcastSendStateSent Sent
	// goverter:enum:map BroadcastSendStateFailed Failed
	// goverter:enum:map BroadcastSendStateCancelled Cancelled
	BroadcastSendState(source siteapi.BroadcastSendState) sendstate.State
	BroadcastSendStates(source []siteapi.BroadcastSendState) []sendstate.State
	// goverter:enum:transform value
	BroadcastsOrder(source siteapi.SiteBroadcastsOrder) broadcasts.Order
	// goverter:enum:transform value
	BroadcastChannel(source siteapi.BroadcastChannel) channels.Channel
	// goverter:enum:transform value
	AutomationState(source siteapi.SiteAutomationState) automations.State
	// goverter:enum:transform value
	AutomationsSort(source siteapi.SiteAutomationsSort) automations.Sort
	// goverter:enum:transform value
	RuleState(source siteapi.SiteRuleState) rules.State
	// goverter:enum:transform value
	RulesSort(source siteapi.SiteRulesSort) rules.Sort
	// goverter:enum:transform value
	SegmentsSort(source siteapi.SiteSegmentsSort) segments.Sort
	// goverter:enum:transform value
	ContactsSort(source siteapi.SiteContactsSort) contacts.Sort
	// goverter:enum:transform value
	SortDirection(source siteapi.SortDirection) pagination.Direction
	// goverter:enum:transform value
	InvitableRole(source siteapi.SiteInvitableRole) memberrole.Invited
	// goverter:enum:transform value
	MembershipRole(source siteapi.SiteMembershipRole) memberrole.Role
	// goverter:enum:transform value
	PersonalScope(source siteapi.PersonalScope) tokenscope.PersonalScope
	// goverter:enum:transform value
	RuleActionType(source siteapi.RuleActionType) ruleaction.Type
	// goverter:enum:transform value
	SignupCompanySize(source siteapi.SignupCompanySize) signupsurvey.CompanySize
	// goverter:enum:transform value
	SignupGoal(source siteapi.SignupGoal) signupsurvey.MainGoal
	// goverter:enum:transform value
	SignupRole(source siteapi.SignupRole) signupsurvey.Role
	// goverter:enum:transform value
	SignupSource(source siteapi.SignupSource) signupsurvey.HeardFrom
}

func nilNamePatch(o siteapi.OptNilName) patch.Field[string]   { return convert.StringPatch(o) }
func stringPatch(o siteapi.OptString) patch.Field[string]     { return convert.Patch(o) }
func namePatch(o siteapi.OptName) patch.Field[string]         { return convert.StringPatch(o) }
func userNamePatch(o siteapi.OptUserName) patch.Field[string] { return convert.StringPatch(o) }
func nilTimeZonePatch(o siteapi.OptNilTimeZoneName) patch.Field[string] {
	return convert.StringPatch(o)
}
func nilRegionalFormatPatch(o siteapi.OptNilRegionalFormat) patch.Field[string] {
	return convert.StringPatch(o)
}
func userNameIn(o siteapi.OptUserName) string { return string(o.Or("")) }
func nameIn(n siteapi.Name) string            { return string(n) }
func namePtrIn(o siteapi.OptName) *string     { return (*string)(o.Ptr()) }

// customFieldTypePatch is a Custom field's new type through the enum's method.
func customFieldTypePatch(c Inputs, o siteapi.OptCustomFieldType) patch.Field[customfieldtype.Type] {
	v, ok := o.Get()
	if !ok {
		return patch.Keep[customfieldtype.Type]()
	}
	return patch.Set(c.CustomFieldType(v))
}
func boolPatch(o siteapi.OptBool) patch.Field[bool]                   { return convert.Patch(o) }
func maxPerSecondPatch(o siteapi.OptNilMaxPerSecond) patch.Field[int] { return convert.IntPatch(o) }
func maxPerDayPatch(o siteapi.OptNilMaxPerDay) patch.Field[int]       { return convert.IntPatch(o) }
func stringIn(o siteapi.OptString) string                             { return o.Or("") }
func stringPtrIn(o siteapi.OptString) *string                         { return o.Ptr() }

// segmentContactsFilterIn is what a list of a Segment's Contacts is narrowed by: the search and the
// Channel states, each read as the Contacts list reads it.
func segmentContactsFilterIn(c Inputs, o siteapi.SiteSegmentContactsListParams) contacts.Filter {
	return contacts.Filter{
		Search:  o.Search.Or(""),
		Channel: anyChannelIn(c, o.Channel),
		States:  lo.Map(o.ChannelState, func(st siteapi.ChannelState, _ int) eligibility.State { return c.ChannelStateIn(st) }),
	}
}

// adSpendDayIn is a calendar day, midnight UTC of it as it was decoded.
func adSpendDayIn(t time.Time) time.Time { return t }

// adSpendAmountIn is an amount as it was written: the module reads it in its currency.
func adSpendAmountIn(a siteapi.MoneyAmount) json.Number { return json.Number(a) }

func entityKeyPtrIn(id siteapi.EntityID) *int64 {
	key := convert.Key(id)
	return &key
}

// entityIDsPatch is a list of ids an update may send: an absent one keeps, an empty one clears.
func entityIDsPatch(ids []siteapi.EntityID) patch.Field[[]int64] {
	return convert.ListPatch(convert.Keys(ids))
}

func entityIDPtrIn(o siteapi.OptEntityID) *int64                     { return convert.KeyPtr[siteapi.EntityID](o) }
func nilStringPtrIn(o siteapi.OptNilString) *string                  { return o.Ptr() }
func nilEmailPatch(o siteapi.OptNilEmailAddress) patch.Field[string] { return convert.StringPatch(o) }
func nilEmailPtrIn(o siteapi.OptNilEmailAddress) *string             { return (*string)(o.Ptr()) }
func nilCountryIn(o siteapi.NilCountryCode) *string                  { return (*string)(o.Ptr()) }
func nilCountryPtrIn(o siteapi.OptNilCountryCode) *string            { return (*string)(o.Ptr()) }
func nilTimeZonePtrIn(o siteapi.OptNilTimeZoneName) *string          { return (*string)(o.Ptr()) }

// leftTopicsIn is the Topics the Contacts list keeps the contacts that left, none for no narrowing.
func leftTopicsIn(ids []siteapi.EntityID) []int64 {
	return convert.Keys(ids)
}

// chosenContactsIn is the selection of the Contacts chosen in the list, which keeps no choice (nil) apart
// from a choice of nobody.
func chosenContactsIn(ids []siteapi.EntityID) contacts.Selection {
	return contacts.Selection{ContactIDs: convert.Keys(ids)}
}

// anyChannelIn is the Channel the Contacts list's states are asked on, empty for any Channel.
func anyChannelIn(c Inputs, o siteapi.OptChannelStateChannel) channels.Channel {
	return convert.Via(o, c.ChannelStateChannelIn)
}

func frequencyCapMaxMessagesIn(o siteapi.NilFrequencyCapMaxMessages) *int {
	return intPtr(o)
}
func frequencyCapPeriodMinutesIn(o siteapi.NilFrequencyCapPeriodMinutes) *int {
	return intPtr(o)
}
func nilEntityIDPtrIn(o siteapi.OptNilEntityID) *int64 { return convert.KeyPtr[siteapi.EntityID](o) }

// nilEntityIDPatch is a reference of an update that may leave it, set it or clear it.
func nilEntityIDPatch(o siteapi.OptNilEntityID) patch.Field[int64] {
	return convert.KeyPatch[siteapi.EntityID](o)
}

func boolIn(o siteapi.OptBool) bool          { return o.Or(false) }
func boolPtrIn(o siteapi.OptBool) *bool      { return o.Ptr() }
func entityIDIn(o siteapi.OptEntityID) int64 { return convert.OptKey[siteapi.EntityID](o) }

// currencyCodePtrIn is the Reporting currency an update sets, or nil to keep it: absent, or null as
// a read gives it before one is chosen (ADR 0206).
func currencyCodePtrIn(o siteapi.OptNilCurrencyCode) *string { return (*string)(o.Ptr()) }

func adWindowDaysPtrIn(o siteapi.OptAdWindowDays) *int { return intPtr(o) }

func attributionWindowDaysPtrIn(o siteapi.OptAttributionWindowDays) *int { return intPtr(o) }
func controlGroupSharePtrIn(o siteapi.OptControlGroupShare) *int         { return intPtr(o) }
func personalTokenLifetimeDaysPtrIn(o siteapi.OptNilPersonalTokenLifetimeDays) *int {
	return intPtr(o)
}
func int32ToInt(v int32) int { return int(v) }

// buttonsPtrIn is the link buttons a Telegram Broadcast's update replaces: an omitted list (nil)
// keeps the stored ones, an empty list removes them.
func buttonsPtrIn(c Inputs, list []siteapi.TelegramButtonInput) *[]telegram.Button {
	if list == nil {
		return nil
	}
	return new(lo.Map(list, func(b siteapi.TelegramButtonInput, _ int) telegram.Button { return c.TelegramButton(b) }))
}

// timeIn is a required time as the module takes it.
func timeIn(v siteapi.Timestamp) time.Time { return time.Time(v) }

func timestampPtrIn(o siteapi.OptNilTimestamp) *time.Time {
	return convert.PtrVia(o, timeIn)
}

// signupSourcePtrIn is where the User heard about the product, nil when the request does not say
// (absent or null).
func signupSourcePtrIn(c Inputs, o siteapi.OptNilSignupSource) *signupsurvey.HeardFrom {
	return convert.PtrVia(o, c.SignupSource)
}

// automationPathPtrIn is the root path a write replaces the steps with: omitted (nil) keeps the
// stored ones.
func automationPathPtrIn(c Inputs, o siteapi.OptAutomationPathInput) (*automationstep.Path, error) {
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
func stepIDIn(o siteapi.OptStepID) automationstep.ID {
	return automationstep.ID(o.Or(siteapi.StepID{}))
}

// automationStepsIn maps a path's Steps onto the module's, each by automationStepIn.
func automationStepsIn(c Inputs, in []siteapi.AutomationStepInput) ([]automationstep.Step, error) {
	return lo.MapErr(in, func(s siteapi.AutomationStepInput, _ int) (automationstep.Step, error) {
		return automationStepIn(c, &s.OneOf)
	})
}

// pathStepsIn maps the Steps of a fork's path onto the module's: the contract's union of a fork's
// path has the arms of the root's, so each is read as one of those (automationStepIn).
func pathStepsIn(c Inputs, in []siteapi.PathStepInput) ([]automationstep.Step, error) {
	return lo.MapErr(in, func(s siteapi.PathStepInput, _ int) (automationstep.Step, error) {
		sum := c.PathStepInputSum(s.OneOf)
		return automationStepIn(c, &sum)
	})
}

// splitPathStepsIn maps the Steps of a Split's path onto the module's: the contract's union of a
// Split's path has the arms of the root's, so each is read as one of those (automationStepIn).
func splitPathStepsIn(c Inputs, in []siteapi.SplitPathStepInput) ([]automationstep.Step, error) {
	return lo.MapErr(in, func(s siteapi.SplitPathStepInput, _ int) (automationstep.Step, error) {
		sum := c.SplitPathStepInputSum(s.OneOf)
		return automationStepIn(c, &sum)
	})
}

// automationStepIn maps a Step of the union onto its kind's payload, with the id its arm carries;
// a oneOf is beyond goverter, so only the switch is written here.
func automationStepIn(c Inputs, s *siteapi.AutomationStepInputSum) (automationstep.Step, error) {
	switch s.Type {
	case siteapi.EmailStepInputAutomationStepInputSum:
		return automationstep.Step{ID: stepIDIn(s.EmailStepInput.ID), Payload: c.EmailStepIn(s.EmailStepInput)}, nil
	case siteapi.TelegramStepInputAutomationStepInputSum:
		return automationstep.Step{ID: stepIDIn(s.TelegramStepInput.ID), Payload: c.TelegramStepIn(s.TelegramStepInput)}, nil
	case siteapi.SMSStepInputAutomationStepInputSum:
		return automationstep.Step{ID: stepIDIn(s.SMSStepInput.ID), Payload: c.SmsStepIn(s.SMSStepInput)}, nil
	case siteapi.WhatsAppStepInputAutomationStepInputSum:
		return automationstep.Step{ID: stepIDIn(s.WhatsAppStepInput.ID), Payload: c.WhatsAppStepIn(s.WhatsAppStepInput)}, nil
	case siteapi.WaitStepInputAutomationStepInputSum:
		return automationstep.Step{ID: stepIDIn(s.WaitStepInput.ID), Payload: c.WaitStepIn(s.WaitStepInput)}, nil
	case siteapi.WaitUntilStepInputAutomationStepInputSum:
		w, err := c.WaitUntilStepIn(s.WaitUntilStepInput)
		return automationstep.Step{ID: stepIDIn(s.WaitUntilStepInput.ID), Payload: w}, err
	case siteapi.ApplyTagStepInputAutomationStepInputSum:
		return automationstep.Step{ID: stepIDIn(s.ApplyTagStepInput.ID), Payload: c.ApplyTagStepIn(s.ApplyTagStepInput)}, nil
	case siteapi.RemoveTagStepInputAutomationStepInputSum:
		return automationstep.Step{ID: stepIDIn(s.RemoveTagStepInput.ID), Payload: c.RemoveTagStepIn(s.RemoveTagStepInput)}, nil
	case siteapi.HTTPStepInputAutomationStepInputSum:
		return automationstep.Step{ID: stepIDIn(s.HTTPStepInput.ID), Payload: c.HttpStepIn(s.HTTPStepInput)}, nil
	case siteapi.EnrollStepInputAutomationStepInputSum:
		return automationstep.Step{ID: stepIDIn(s.EnrollStepInput.ID), Payload: c.EnrollStepIn(s.EnrollStepInput)}, nil
	case siteapi.SetFieldStepInputAutomationStepInputSum:
		return setFieldStepIn(s.SetFieldStepInput), nil
	case siteapi.NotifyStepInputAutomationStepInputSum:
		return notifyStepIn(s.NotifyStepInput), nil
	case siteapi.RecordOptOutStepInputAutomationStepInputSum:
		return optOutStepIn(c, s.RecordOptOutStepInput), nil
	case siteapi.EndStepInputAutomationStepInputSum:
		return automationstep.Step{ID: stepIDIn(s.EndStepInput.ID), Payload: automationstep.End{}}, nil
	case siteapi.BranchStepInputAutomationStepInputSum:
		return branchStepIn(c, &s.BranchStepInput)
	case siteapi.SplitStepInputAutomationStepInputSum:
		return splitStepIn(c, &s.SplitStepInput)
	case siteapi.WaitForEventStepInputAutomationStepInputSum:
		return waitForEventStepIn(c, &s.WaitForEventStepInput)
	default:
		return automationstep.Step{}, nil // the save refuses a Step of no kind
	}
}

// waitUntilMomentIn maps a Wait until's moment onto its form's: a oneOf is beyond goverter, so only
// the switch is written here.
func waitUntilMomentIn(c Inputs, in siteapi.WaitUntilMomentInput) (automationstep.Until, error) {
	switch in.OneOf.Type {
	case siteapi.WaitUntilTimeOfDayInputWaitUntilMomentInputSum:
		return c.WaitUntilTimeOfDayIn(in.OneOf.WaitUntilTimeOfDayInput), nil
	case siteapi.WaitUntilDateInputWaitUntilMomentInputSum:
		return automationstep.OnDate{Date: c.WaitUntilDateIn(in.OneOf.WaitUntilDateInput)}, nil
	default:
		return nil, fmt.Errorf("the moment of form %q has no form of a wait until", in.OneOf.Type)
	}
}

// branchStepIn maps a Branch: each listed path with its Condition (the contract's typed tree is
// the stored shape, ADR 0169) and its Steps, its otherwise and its unknown path.
func branchStepIn(c Inputs, in *siteapi.BranchStepInput) (automationstep.Step, error) {
	b := automationstep.Branch{Paths: make([]automationstep.BranchPath, len(in.Paths))}
	for i := range in.Paths {
		p := &in.Paths[i]
		cond, err := branchConditionIn(p.Condition)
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
func splitStepIn(c Inputs, in *siteapi.SplitStepInput) (automationstep.Step, error) {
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
func waitForEventStepIn(c Inputs, in *siteapi.WaitForEventStepInput) (automationstep.Step, error) {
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
func waitForEventAwaitsIn(c Inputs, in siteapi.WaitForEventAwaitsInput) (automationstep.Awaits, error) {
	switch in.OneOf.Type {
	case siteapi.AwaitedEventInputWaitForEventAwaitsInputSum:
		return awaitedEventIn(in.OneOf.AwaitedEventInput)
	case siteapi.AwaitedMessageInputWaitForEventAwaitsInputSum:
		m := in.OneOf.AwaitedMessageInput
		return automationstep.AwaitedMessage{Step: automationstep.ID(m.Step), Engagement: c.MessageEngagementIn(m.Engagement)}, nil
	default:
		return nil, fmt.Errorf("what a wait for event awaits has no kind %q", in.OneOf.Type)
	}
}

// awaitedEventIn maps a Wait for event's Event matchers and its Condition (the contract's typed
// tree is the stored shape, ADR 0169). The save checks them.
func awaitedEventIn(in siteapi.AwaitedEventInput) (automationstep.Awaits, error) {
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

// The members of a flat Action of a request, each read by the type the frontend chose; the rules
// module reads one only for its type. A request names no Automation, Member or field for another type
// than its own, which the Action's type decides.

// ruleEnrollIn is what an enroll Action of a request does: the Automation it names, 0, none, while the
// request names none, which the rules module refuses for an enroll Action and ignores for another kind.
func ruleEnrollIn(a siteapi.SiteRuleActionInput) ruleaction.EnrollMember {
	return ruleaction.EnrollMember{AutomationID: ruleAutomationIn(a.AutomationID)}
}

// ruleEnrollEditIn is ruleEnrollIn for an update, which gives every field: null names none.
func ruleEnrollEditIn(a siteapi.SiteRuleActionEdit) ruleaction.EnrollMember {
	return ruleaction.EnrollMember{AutomationID: ruleAutomationEditIn(a.AutomationID)}
}

// ruleNotifyIn is what a notify Action of a request does.
func ruleNotifyIn(a siteapi.SiteRuleActionInput) ruleaction.NotifyMember {
	return ruleaction.NotifyMember{MembershipIDs: convert.Keys(a.MembershipIds), Text: a.Text.Or("")}
}

// ruleNotifyEditIn is ruleNotifyIn for an update.
func ruleNotifyEditIn(a siteapi.SiteRuleActionEdit) ruleaction.NotifyMember {
	return ruleaction.NotifyMember{MembershipIDs: convert.Keys(a.MembershipIds), Text: a.Text}
}

// ruleSetFieldIn is what a set_field Action of a request writes, by the kind the frontend chose. The
// frontend copies from the Event the Rule fired on, the one subject a Rule has.
func ruleSetFieldIn(a siteapi.SiteRuleActionInput) ruleaction.SetFieldMember {
	return ruleaction.SetFieldMember{Field: a.Field.Or(""), Value: setValueIn(a.ValueKind.Or(siteapi.SetFieldValueKindLiteral), a.Literal, a.PropertyKey.Or(""))}
}

// ruleSetFieldEditIn is ruleSetFieldIn for an update, which gives every field.
func ruleSetFieldEditIn(a siteapi.SiteRuleActionEdit) ruleaction.SetFieldMember {
	return ruleaction.SetFieldMember{Field: a.Field, Value: setValueIn(a.ValueKind, a.Literal, a.PropertyKey)}
}

// ruleOptOutIn is what a record_opt_out Action of a request does: the Channel and the Sending source the
// frontend chose. A kind and an Automation that do not go together name no source, which the rules
// module refuses for a record_opt_out Action and ignores for another kind.
func ruleOptOutIn(c Inputs, a siteapi.SiteRuleActionInput) ruleaction.OptOutMember {
	return ruleaction.OptOutMember{
		Channel:       c.ChannelStateChannelIn(a.OptOutChannel.Or(siteapi.ChannelStateChannelEmail)),
		SendingSource: optOutSourceIn(c, a.OptOutSourceKind.Or(siteapi.SendingSourceKindEverything), ruleAutomationIn(a.OptOutAutomationID), ruleAutomationIn(a.OptOutTopicID)),
	}
}

// ruleOptOutEditIn is ruleOptOutIn for an update, which gives every field: null names no Automation.
func ruleOptOutEditIn(c Inputs, a siteapi.SiteRuleActionEdit) ruleaction.OptOutMember {
	return ruleaction.OptOutMember{
		Channel: c.ChannelStateChannelIn(a.OptOutChannel), SendingSource: optOutSourceIn(c, a.OptOutSourceKind, ruleAutomationEditIn(a.OptOutAutomationID), ruleAutomationEditIn(a.OptOutTopicID)),
	}
}

// optOutSourceIn is the Sending source of a flat Action: its kind and, for `automation`, the
// Automation, for `topic`, the Topic; the zero Source, which names none, for a kind without the one
// it needs.
func optOutSourceIn(c Inputs, kind siteapi.SendingSourceKind, automationID, topicID int64) sendingsource.Source {
	switch c.SendingSourceKindIn(kind) {
	case sendingsource.KindBroadcasts:
		return sendingsource.Broadcasts()
	case sendingsource.KindAutomation:
		if automationID > 0 {
			return sendingsource.Automation(automationID)
		}
		return sendingsource.Source{}
	case sendingsource.KindTopic:
		if topicID > 0 {
			return sendingsource.Topic(topicID)
		}
		return sendingsource.Source{}
	case sendingsource.KindEverything:
		return sendingsource.Everything()
	}
	// The converter refuses a kind of the contract it does not know, so none gets here.
	panic(fmt.Sprintf("unexpected sending source kind: %v", kind))
}

func setValueIn(kind siteapi.SetFieldValueKind, literal jx.Raw, key string) ruleaction.Value {
	switch kind {
	case siteapi.SetFieldValueKindClear:
		return ruleaction.Value{Kind: ruleaction.Clear}
	case siteapi.SetFieldValueKindProperty:
		return ruleaction.Value{Kind: ruleaction.Property, Source: conditiontree.SourceTrigger, Key: key}
	case siteapi.SetFieldValueKindLiteral:
	}
	return ruleaction.Value{Kind: ruleaction.Literal, Literal: convert.RawValue(literal)}
}

// ruleActionsPtrIn is the Actions an update replaces, all of them: none removes every one.
func ruleActionsPtrIn(c Inputs, actions []siteapi.SiteRuleActionEdit) *[]ruleaction.Action {
	out := c.RuleEditActions(actions)
	if out == nil {
		out = []ruleaction.Action{}
	}
	return &out
}

// ruleAutomationIn is the Automation an enroll Action names; 0, none, while the request names
// none, which the rules module refuses for an enroll Action and ignores for another kind.
func ruleAutomationIn(o siteapi.OptNilEntityID) int64 { return convert.OptKey[siteapi.EntityID](o) }

// ruleAutomationEditIn is the Automation an updated enroll Action names; 0, none, while it is null.
func ruleAutomationEditIn(o siteapi.NilEntityID) int64 { return convert.OptKey[siteapi.EntityID](o) }

// segmentConditionIn is a Segment's Condition the request may leave out; nil when it is absent.
// branchConditionIn is a Branch path's Condition as the place's typed tree.
func branchConditionIn(in siteapi.BranchConditionInput) (conditiontree.Branch, error) {
	return condition.FromDTO[conditiontree.Branch](&in)
}

func segmentConditionIn(o siteapi.OptSegmentConditionInput) (*conditiontree.Segment, error) {
	return condition.FromOptionalDTO[conditiontree.Segment](o)
}

// optVersionIn is the Segment version a request names, nil for the latest (ADR 0316).
func versionNumberIn(v siteapi.VersionNumber) int64 { return int64(v) }

// adAudienceTurnOnStatement is the statement a turn-on carries, read as the one of a newer version.
func adAudienceTurnOnStatement(c Inputs, in siteapi.SiteTurnOnAdAudienceInput) adaudiences.Statement {
	return c.AdAudienceStatement(&siteapi.SiteAdAudienceStatement{SegmentVersion: in.SegmentVersion, StatementAccepted: in.StatementAccepted})
}

func optVersionIn(o siteapi.OptVersionNumber) *int64 {
	return convert.PtrVia(o, func(v siteapi.VersionNumber) int64 { return int64(v) })
}

// automationTriggerIn is the Trigger a write gives, by its kind: an Event matcher, its filter the
// stored Condition of the place (ADR 0169), or a date (ADR 0126). A oneOf is beyond goverter, so the
// switch is written here; a Trigger of no kind is no matcher, which the save refuses.
func automationTriggerIn(c Inputs, t siteapi.AutomationTriggerInput) (automations.Trigger, error) {
	switch t.OneOf.Type {
	case siteapi.EventTriggerInputAutomationTriggerInputSum:
		ev := t.OneOf.EventTriggerInput
		filter, err := condition.FromOptionalDTO[conditiontree.EventFilter](ev.Filter)
		if err != nil {
			return nil, err
		}
		matcher := eventmatcher.Matcher{Filter: filter}
		switch ev.Selection.OneOf.Type {
		case siteapi.AutomationStartSystemSelectionInputAutomationStartSelectionInputSum:
			selection := ev.Selection.OneOf.AutomationStartSystemSelectionInput
			matcher.Kind, matcher.Action = eventmatcher.SelectionSystem, string(selection.Action)
			matcher.Channels = lo.Map(selection.Channels, func(channel siteapi.ChannelStateChannel, _ int) channels.Channel {
				return c.ChannelStateChannelIn(channel)
			})
		case siteapi.InstanceActivityEventSelectionInputAutomationStartSelectionInputSum:
			matcher.Kind, matcher.Action = eventmatcher.SelectionInstanceActivity, string(ev.Selection.OneOf.InstanceActivityEventSelectionInput.Action)
		case siteapi.CustomerEventSelectionInputAutomationStartSelectionInputSum:
			matcher.Kind, matcher.Action = eventmatcher.SelectionCustomer, ev.Selection.OneOf.CustomerEventSelectionInput.Action
		}
		return automations.EventTrigger{Matcher: matcher}, nil
	case siteapi.DateTriggerInputAutomationTriggerInputSum:
		return automations.DateTrigger{Date: c.DateTriggerIn(t.OneOf.DateTriggerInput)}, nil
	}
	// A Trigger of no kind is an Event Trigger with no action, which the save refuses.
	return automations.EventTrigger{}, nil
}

// dateFieldIn is the date field a date Trigger names, by its kind: the birthday, or a Custom field by
// its key. A field of no kind names none, which the save refuses.
func dateFieldIn(f siteapi.DateFieldInput) datetrigger.Field {
	switch f.OneOf.Type {
	case siteapi.BirthdayDateFieldInputDateFieldInputSum:
		return datetrigger.Field{Kind: datetrigger.Birthday}
	case siteapi.CustomFieldDateFieldInputDateFieldInputSum:
		return datetrigger.Field{Kind: datetrigger.CustomField, Key: f.OneOf.CustomFieldDateFieldInput.Key}
	}
	return datetrigger.Field{}
}

// dateOffsetDaysIn is a date's offset in days, which the save holds to its bound.
func dateOffsetDaysIn(days siteapi.DateOffsetDays) int { return int(days) }

// automationEntryIn is the Entry policy and the Enrollment key a write gives with its Trigger, an
// Event Trigger's: an omitted field is left to the module's default, which for the key is none.
func automationEntryIn(c Inputs, t siteapi.AutomationTriggerInput) automations.Entry {
	if t.OneOf.Type != siteapi.EventTriggerInputAutomationTriggerInputSum {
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
func automationEntryPtrIn(c Inputs, o siteapi.OptAutomationTriggerInput) *automations.Entry {
	t, ok := o.Get()
	if !ok {
		return nil
	}
	return new(automationEntryIn(c, t))
}

// eventMatcherIn is an exit or goal event a write gives: an Event matcher, its filter the stored
// Condition of the Event filter's place (ADR 0133, ADR 0169).
func eventMatcherIn(inputSelection json.Marshaler, input siteapi.OptEventFilterInput) (eventmatcher.Matcher, error) {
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

// WorkspaceResultInput is the Result a write of the Results list gives.
func WorkspaceResultInput(req *siteapi.SiteWorkspaceResultInput) (workspaceresults.CreateInput, error) {
	m, err := eventMatcherIn(&req.Matcher.Selection, req.Matcher.Filter)
	if err != nil {
		return workspaceresults.CreateInput{}, err
	}
	return workspaceresults.CreateInput{Name: string(req.Name), Matcher: m}, nil
}

// resultMatcherSet is a Result's matcher of a write that takes it whole.
func resultMatcherSet(in siteapi.ResultMatcherInput) (patch.Field[eventmatcher.Matcher], error) {
	m, err := eventMatcherIn(&in.Selection, in.Filter)
	if err != nil {
		return patch.Field[eventmatcher.Matcher]{}, err
	}
	return patch.Set(m), nil
}

// automationExitsIn is the exit events a write gives; nil when it gives none.
func automationExitsIn(exits []siteapi.AutomationExitMatcherInput) ([]eventmatcher.Matcher, error) {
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
func automationExitsPtrIn(exits []siteapi.AutomationExitMatcherInput) (*[]eventmatcher.Matcher, error) {
	out, err := automationExitsIn(exits)
	if err != nil || out == nil {
		return nil, err
	}
	return &out, nil
}

// automationGoalIn is the goal event a write gives; nil for null or omitted, which is none.
func automationGoalIn(o siteapi.OptNilEventMatcherInput) (*eventmatcher.Matcher, error) {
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
func automationGoalPatch(o siteapi.OptNilEventMatcherInput) (patch.Field[eventmatcher.Matcher], error) {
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
func automationTriggerPtrIn(c Inputs, o siteapi.OptAutomationTriggerInput) (automations.Trigger, error) {
	t, ok := o.Get()
	if !ok {
		return nil, nil
	}
	return automationTriggerIn(c, t)
}

// ruleConditionIn is a Rule's Condition the request may leave out; nil when it is absent.
func ruleConditionIn(o siteapi.OptRuleConditionInput) (*conditiontree.Rule, error) {
	return condition.FromOptionalDTO[conditiontree.Rule](o)
}

// ruleConditionSetIn is the Condition an update replaces.
func ruleConditionSetIn(in siteapi.RuleConditionInput) (*conditiontree.Rule, error) {
	cond, err := condition.FromDTO[conditiontree.Rule](&in)
	if err != nil {
		return nil, err
	}
	return &cond, nil
}

func intPtr[T ~int32](o interface{ Get() (T, bool) }) *int {
	return convert.PtrVia(o, func(v T) int { return int(v) })
}

// errUnknownProvider: a config whose kind the contract does not know, which the decoder never
// lets through.
var errUnknownProvider = errors.New("unsupported provider")

// integrationConfigIn maps the typed config union of a save of the credentials onto the module's
// provider-neutral input; a oneOf is beyond goverter, so only the switch is written here.
func integrationConfigIn(c Inputs, in siteapi.SiteIntegrationConfigInput) (integrations.ConfigInput, error) {
	if in.OneOf.Type == siteapi.SiteGenericConfigInputSiteIntegrationConfigInputSum {
		return genericConfigIn(c, in.OneOf.SiteGenericConfigInput), nil
	}
	return integrations.ConfigInput{}, errUnknownProvider
}

// integrationCreateConfigIn maps sender selection on creation.
func integrationCreateConfigIn(c Inputs, in siteapi.SiteCreateIntegrationConfigInput) (integrations.ConfigInput, error) {
	if in.OneOf.Type == siteapi.SiteGenericConfigInputSiteCreateIntegrationConfigInputSum {
		return genericConfigIn(c, in.OneOf.SiteGenericConfigInput), nil
	}
	return integrations.ConfigInput{}, errUnknownProvider
}

// genericConfigIn maps a sender of any Provider: its Channel, its Connection if it has one and the
// values the Provider's use schema checks.
func genericConfigIn(c Inputs, cfg siteapi.SiteGenericConfigInput) integrations.ConfigInput {
	var connection *int64
	if id, ok := cfg.ConnectionID.Get(); ok {
		connection = new(convert.Key(id))
	}
	return integrations.ConfigInput{Generic: &integrations.GenericConfig{
		ProviderID: providers.ID(cfg.ProviderID), ConnectionID: connection,
		Channel: c.IntegrationChannelIn(cfg.Channel), Values: cfg.Values, Secrets: providerSecrets(cfg.Secrets),
	}}
}

// firstSenderConfigIn maps the settings of an account's first sender, supplied before its Connection exists.
func firstSenderConfigIn(c Inputs, in siteapi.FirstSenderConfigInput) (integrations.ConfigInput, error) {
	if in.OneOf.Type == siteapi.FirstSenderGenericConfigFirstSenderConfigInputSum {
		cfg := in.OneOf.FirstSenderGenericConfig
		return integrations.ConfigInput{Generic: &integrations.GenericConfig{
			ProviderID: providers.ID(cfg.ProviderID), Channel: c.IntegrationChannelIn(cfg.Channel), Values: cfg.Values, Secrets: providerSecrets(cfg.Secrets),
		}}, nil
	}
	return integrations.ConfigInput{}, errUnknownProvider
}

// integrationConfigSet is the config a save of the credentials sets.
func integrationConfigSet(c Inputs, in siteapi.SiteIntegrationConfigInput) (patch.Field[integrations.ConfigInput], error) {
	cfg, err := integrationConfigIn(c, in)
	if err != nil {
		return patch.Field[integrations.ConfigInput]{}, err
	}
	return patch.Set(cfg), nil
}

// optNameIn is the name a create gives, blank when it leaves it to the module to name.
func optNameIn(o siteapi.OptName) string { return string(o.Or("")) }

// optTimeZoneNameIn is the time zone a Workspace update names, empty when it names none: the zone stays.
func optTimeZoneNameIn(o siteapi.OptTimeZoneName) string { return string(o.Or("")) }

// emailCreateContent is the content of a new email Broadcast (ADR 0210): its one Variant, an
// omitted one taking email's defaults, with the From address.
func emailCreateContent(c Inputs, in siteapi.SiteCreateEmailBroadcastInput) broadcasts.ContentInput {
	var variant siteapi.EmailBroadcastVariantInput
	if len(in.Variants) > 0 {
		variant = in.Variants[0]
	}
	content := c.EmailBroadcastVariantIn(variant)
	content.FromEmail = nilEmailPtrIn(in.FromEmail)
	return content
}

// smsCreateContent is the content of a new SMS Broadcast (ADR 0210): its one Variant, an omitted
// one taking SMS's defaults.
func smsCreateContent(c Inputs, in siteapi.SiteCreateSMSBroadcastInput) broadcasts.ContentInput {
	var variant siteapi.SMSBroadcastVariantInput
	if len(in.Variants) > 0 {
		variant = in.Variants[0]
	}
	return c.SmsBroadcastVariantIn(variant)
}

// whatsAppCreateContent is the content of a new WhatsApp Broadcast: its one Variant, an omitted one
// with no template chosen.
func whatsAppCreateContent(c Inputs, in siteapi.SiteCreateWhatsAppBroadcastInput) broadcasts.ContentInput {
	var content siteapi.OptWhatsAppContent
	if len(in.Variants) > 0 {
		content = in.Variants[0].Content
	}
	return broadcasts.WhatsAppContentInput{Content: convert.PtrVia(content, c.WhatsAppContent)}
}

// telegramCreateContent is the content of a new Telegram Broadcast (ADR 0210): its one Variant, an omitted
// one taking Telegram's defaults.
func telegramCreateContent(c Inputs, in siteapi.SiteCreateTelegramBroadcastInput) broadcasts.ContentInput {
	var variant siteapi.TelegramBroadcastVariantInput
	if len(in.Variants) > 0 {
		variant = in.Variants[0]
	}
	return c.TelegramBroadcastVariantIn(variant)
}

// stringSet and boolSet are a field of a write that takes it whole.
func stringSet(v string) patch.Field[string] { return patch.Set(v) }
func boolSet(v bool) patch.Field[bool]       { return patch.Set(v) }

// emptyClears is an optional text of a write that takes it whole: empty clears it.
func emptyClears(v string) patch.Field[string] { return patch.Of(v, true, v == "") }

// emptyNil is an optional text of a new resource: left out or empty is not given.
func emptyNil(o siteapi.OptString) *string { return lo.EmptyableToPtr(o.Or("")) }

// nilDateIn is an optional date of a new resource: left out or null is not given.
func nilDateIn(o siteapi.OptNilDate) *time.Time { return o.Ptr() }

// nilTimeZoneSet, nilCountrySet and nilDateSet are an optional value of a write that takes it whole:
// null clears it.
func nilTimeZoneSet(o siteapi.NilTimeZoneName) patch.Field[string] {
	return patch.Of(string(o.Value), true, o.Null)
}
func nilCountrySet(o siteapi.NilCountryCode) patch.Field[string] {
	return patch.Of(string(o.Value), true, o.Null)
}
func nilDateSet(o siteapi.NilDate) patch.Field[time.Time] { return patch.Of(o.Value, true, o.Null) }

// nilObjectIn is an opaque object of a write as plain values; nil when absent or null.
func nilObjectIn(o siteapi.OptNilJSONObject) map[string]any { return convert.NumberMap(o.Or(nil)) }

// listSet is a list of a write that takes it whole: empty sets none.
func listSet(list []string) patch.Field[[]string] {
	return patch.Set(lo.Ternary(list == nil, []string{}, list))
}

// buttonsSet is a Telegram message's buttons, written whole.
func buttonsSet(c Inputs, list []siteapi.TelegramButtonInput) patch.Field[[]telegram.Button] {
	return patch.Set(lo.FromPtr(buttonsPtrIn(c, list)))
}

// whatsAppStepContentIn is a WhatsApp step's content, nil while the request names none.
func whatsAppStepContentIn(c Inputs, o siteapi.OptNilWhatsAppContent) *whatsappmessage.Content {
	in, ok := o.Get()
	if !ok {
		return nil
	}
	return new(whatsappmessage.Content(c.WhatsAppContent(in)))
}

// blocksIn and blocksPatch are a message's document of Email blocks (ADR 0218): null, as absent,
// writes none, and an update keeps the stored one.
func blocksIn(o siteapi.OptNilEmailBlockArray) json.RawMessage {
	return convert.BlocksJSON(o.Value, o.Set && !o.Null)
}

func blocksPatch(o siteapi.OptNilEmailBlockArray) patch.Field[json.RawMessage] {
	if !o.Set || o.Null {
		return patch.Keep[json.RawMessage]()
	}
	return patch.Set(convert.BlocksJSON(o.Value, true))
}

// footerIn is the Brand kit's footer of a save: an empty list is none, which is the default footer.
func footerIn(doc []siteapi.EmailBlock) json.RawMessage { return convert.BlocksJSON(doc, len(doc) > 0) }

// blocksOf is a document of Email blocks a request requires.
func blocksOf(doc []siteapi.EmailBlock) json.RawMessage { return convert.BlocksJSON(doc, true) }

// styleIn and stylePatch are a message's style: absent, a create takes the Brand kit's and an update
// keeps the stored one.
func styleIn(c Inputs, o siteapi.OptMessageStyleInput) *emailblocks.Style {
	return convert.PtrVia(o, c.MessageStyleIn)
}

func stylePatch(c Inputs, o siteapi.OptMessageStyleInput) patch.Field[emailblocks.Style] {
	return patch.FromPtr(styleIn(c, o))
}

// previewTextIn and previewTextPatch are a message's preview text: absent, a create has none and an
// update keeps the stored one.
func previewTextIn(o siteapi.OptPreviewText) string { return string(o.Or("")) }

func previewTextPatch(o siteapi.OptPreviewText) patch.Field[string] { return convert.StringPatch(o) }

// emailBlocksIn is the document of Email blocks of a Broadcast's create: absent writes none.
func emailBlocksIn(doc []siteapi.EmailBlock) json.RawMessage {
	return convert.BlocksJSON(doc, doc != nil)
}

// styleSet and previewTextSet are a Broadcast's email content written whole (ADR 0203).
func styleSet(c Inputs, style siteapi.MessageStyleInput) patch.Field[emailblocks.Style] {
	return patch.Set(c.MessageStyleIn(style))
}

func previewTextSet(v siteapi.PreviewText) patch.Field[string] { return patch.Set(string(v)) }

// nameSet is the name of a write that takes it whole.
func nameSet(n siteapi.Name) patch.Field[string] { return patch.Set(string(n)) }

// nilEntityIDSet is a reference of a write that takes it whole: null clears it.
func nilEntityIDSet(n siteapi.NilEntityID) patch.Field[int64] {
	return patch.Of(convert.OptKey[siteapi.EntityID](n), true, n.Null)
}

// localScheduleIn is what a frontend schedule names (ADR 0157): a moment's local date and time, or a
// local time, as the module reads them.
func localScheduleIn(s siteapi.SiteBroadcastScheduleInput) broadcasts.LocalSchedule {
	if l, ok := s.OneOf.GetLocalTimeScheduleInput(); ok {
		return broadcasts.LocalSchedule{LocalTime: &broadcasts.LocalTime{Date: localcalendar.DateOf(l.Date), Time: string(l.Time)}}
	}
	return broadcasts.LocalSchedule{At: string(s.OneOf.SiteMomentScheduleInput.At)}
}

// plannedStartIn is the start a review is asked about (ADR 0272), as the module reads a frontend's
// schedule: `at` is a moment on the Workspace's clock, or under `kind` localTime the date and the
// time of day of a local time. None without `at`.
func plannedStartIn(p siteapi.SiteBroadcastsReviewParams) (broadcasts.LocalSchedule, error) {
	at, ok := p.At.Get()
	if !ok {
		return broadcasts.LocalSchedule{}, nil
	}
	switch p.Kind.Or(siteapi.SiteReviewStartKindMoment) {
	case siteapi.SiteReviewStartKindMoment:
		return broadcasts.LocalSchedule{At: string(at)}, nil
	case siteapi.SiteReviewStartKindLocalTime:
	}
	local, err := validation.ParseMoment(validation.Nested(fieldname.Schedule, fieldname.At), string(at), time.UTC)
	if err != nil {
		return broadcasts.LocalSchedule{}, err
	}
	return broadcasts.LocalSchedule{LocalTime: &broadcasts.LocalTime{Date: localcalendar.DateOf(local), Time: local.Format("15:04")}}, nil
}

// optLocalScheduleIn is the schedule a Sending window is asked about: none for now.
func optLocalScheduleIn(o siteapi.OptSiteBroadcastScheduleInput) broadcasts.LocalSchedule {
	s, ok := o.Get()
	if !ok {
		return broadcasts.LocalSchedule{}
	}
	return localScheduleIn(s)
}

// broadcastChannelPtrIn is the Channel a Segment preview is narrowed to: nil for every Channel.
func broadcastChannelPtrIn(c Inputs, o siteapi.OptBroadcastChannel) *channels.Channel {
	return convert.PtrVia(o, c.BroadcastChannel)
}

// enrollmentProgressStateIn is the progress state the Enrollment list is narrowed to: empty for every one.
func enrollmentProgressStateIn(c Inputs, o siteapi.OptEnrollmentProgressState) runstate.ProgressState {
	return convert.Via(o, c.EnrollmentProgressState)
}

// automationsSortIn is what the Automation list is ordered by: empty for the default.
func automationsSortIn(c Inputs, o siteapi.OptSiteAutomationsSort) automations.Sort {
	return convert.Via(o, c.AutomationsSort)
}

// onsiteFormsSortIn is what the On-site form list is ordered by: empty for the default.
func onsiteFormsSortIn(c Inputs, o siteapi.OptSiteOnsiteFormsSort) onsiteforms.Sort {
	return convert.Via(o, c.OnsiteFormsSort)
}

// contactsSortIn is what the Contacts list is ordered by: empty for the default.
func contactsSortIn(c Inputs, o siteapi.OptSiteContactsSort) contacts.Sort {
	return convert.Via(o, c.ContactsSort)
}

// rulesSortIn is what the Rule list is ordered by: empty for the default.
func rulesSortIn(c Inputs, o siteapi.OptSiteRulesSort) rules.Sort {
	return convert.Via(o, c.RulesSort)
}

// segmentsSortIn is what the Segment list is ordered by: empty for the default.
func segmentsSortIn(c Inputs, o siteapi.OptSiteSegmentsSort) segments.Sort {
	return convert.Via(o, c.SegmentsSort)
}

// sortDirectionIn is the direction of a list's order: empty for the list's default.
func sortDirectionIn(c Inputs, o siteapi.OptSortDirection) pagination.Direction {
	return convert.Via(o, c.SortDirection)
}

func createSegmentCondition(g siteapi.SegmentConditionInput) (*conditiontree.Segment, error) {
	def, err := condition.FromDTO[conditiontree.Segment](&g)
	if err != nil {
		return nil, err
	}
	return &def, nil
}

func segmentConditionPatch(o siteapi.OptSegmentConditionInput) (patch.Field[conditiontree.Segment], error) {
	def, err := condition.FromOptionalDTO[conditiontree.Segment](o)
	if err != nil {
		return patch.Field[conditiontree.Segment]{}, err
	}
	return patch.FromPtr(def), nil
}

// revisionIn is the revision an edit names (ADR 0119), as the module takes it.
func revisionIn(v siteapi.Revision) int64 {
	return int64(v)
}

// noRevision is the revision of a frontend write, as the module takes it: none. A /ui write
// names no revision and the server compares none, so the last write wins (ADR 0205); a body that
// is the resource as read carries its revision, which is ignored (ADR 0206).
func noRevision(jx.Raw) *int64 {
	return nil
}

func optTimestampIn(o siteapi.OptTimestamp) time.Time { return time.Time(o.Or(siteapi.Timestamp{})) }

func auditActorKindIn(o siteapi.OptAuditActorKind) string { return string(o.Or("")) }

func auditActionIn(c Inputs, o siteapi.OptAuditAction) auditaction.Action {
	if !o.Set {
		return ""
	}
	return c.AuditActionIn(o.Value)
}

func organizationAuditActionIn(o siteapi.OptOrganizationAuditAction) string { return string(o.Or("")) }

func trackingSourceIn(o siteapi.OptString) string { return o.Or("") }

// trackingCallIn is the call the live event list is narrowed to: empty for every one.
func trackingCallIn(c Inputs, o siteapi.OptSiteTrackingCall) trackingcall.Call {
	return convert.Via(o, c.TrackingCall)
}

func trackingOutcomeIn(o siteapi.OptSiteTrackingOutcome) string { return string(o.Or("")) }

func postalAddressPatch(c Inputs, in siteapi.OptNilPostalAddressInput) patch.Field[postaladdress.Address] {
	return convert.Patch(in).Map(c.PostalAddress)
}

// requiredSendingSourceIn is the Sending source a request must name: its kind and, for an
// Automation or a Topic, its id; sendingsource.Of refuses a kind and an id that do not go together.
func requiredSendingSourceIn(c Inputs, v siteapi.SendingSourceInput) (sendingsource.Source, error) {
	return validation.SendingSourceOf(c.SendingSourceKindIn(v.Kind), entityIDPtrIn(v.AutomationID), entityIDPtrIn(v.TopicID))
}

// ReportPeriodIn is the period a frontend's report is asked for: the dates when the request names
// either, or the days up to today of its range, which the contract's default fills in.
func ReportPeriodIn(source siteapi.OptSiteAnalyticsRange, from, to siteapi.OptDate) reportday.Period {
	if from.Set || to.Set {
		date := func(d time.Time) time.Time { return d }
		return reportday.Between(convert.PtrVia(from, date), convert.PtrVia(to, date))
	}
	switch source.Value {
	case siteapi.SiteAnalyticsRange7d:
		return reportday.Last(7)
	case siteapi.SiteAnalyticsRange90d:
		return reportday.Last(90)
	case siteapi.SiteAnalyticsRange30d:
	}
	return reportday.Last(30)
}

func automationReportPeriodIn(source siteapi.SiteAutomationReportsGetParams) reportday.Period {
	return ReportPeriodIn(source.Range, source.From, source.To)
}

// reportVersionIn is the version number a report names, nil for the live version.
func reportVersionIn(o siteapi.OptInt32) *int {
	v, named := o.Get()
	if !named {
		return nil
	}
	return new(int(v))
}

// PreferenceSourceInput reads a selected source, or zero for the link's first choice.
func PreferenceSourceInput(c Inputs, source siteapi.OptSendingSourceInput) (sendingsource.Source, error) {
	if value, named := source.Get(); named {
		return requiredSendingSourceIn(c, value)
	}
	return sendingsource.Source{}, nil
}

// PreviewAutomation translates the scoped Contact and the author's sample data.
func PreviewAutomation(c Inputs, req *siteapi.PathPreviewInput) automations.PathPreviewInput {
	return automations.PathPreviewInput{
		ContactID:       EntityKey(req.ContactID),
		Draft:           req.Version == siteapi.PathPreviewVersionDraft,
		WaitOutcomes:    lo.MapValues(req.WaitOutcomes.Or(nil), func(v siteapi.PreviewWaitOutcome, _ string) automations.WaitOutcome { return c.PreviewWaitOutcome(v) }),
		HTTPSamples:     lo.MapValues(req.HTTPSamples.Or(nil), func(v siteapi.JSONObject, _ string) map[string]any { return convert.NumberMap(v) }),
		AwaitedSamples:  lo.MapValues(req.AwaitedSamples.Or(nil), func(v siteapi.JSONObject, _ string) map[string]any { return convert.NumberMap(v) }),
		EventProperties: convert.NumberMap(req.EventProperties.Or(nil)),
	}
}

func onsiteFormFormatIn(c Inputs, input siteapi.OptSiteOnsiteFormFormat) onsiteformdef.Format {
	return c.OnsiteFormFormat(input.Or(siteapi.SiteOnsiteFormFormatPopup))
}

func onsiteFormCreateDefinition(c Inputs, input *siteapi.SiteOnsiteFormCreateInput) onsiteforms.Definition {
	return onsiteFormDefinition(c, &input.Definition)
}

func onsiteFormDraftDefinition(c Inputs, input *siteapi.SiteOnsiteFormInput) onsiteforms.Definition {
	return onsiteFormDefinition(c, &input.Definition)
}

func onsiteFormDefinition(c Inputs, input *siteapi.SiteOnsiteFormDefinition) onsiteforms.Definition {
	campaign, _ := input.EntryCampaign.Get()
	schedule, _ := input.Schedule.Get()

	return onsiteforms.Definition{
		Content: onsiteformdef.ContentFromJSON(json.RawMessage(input.Content)),
		DisplayRules: onsiteformdef.Rules{
			Placement:          input.Placement.Or(""),
			Priority:           lo.FromPtr(convert.PtrVia(input.Priority, c.OnsiteFormPriority)),
			CloseFrequency:     lo.FromPtr(convert.PtrVia(input.CloseFrequency, c.OnsiteFormCloseFrequency)),
			CloseFrequencyDays: input.CloseFrequencyDays.Or(0),
			DelaySeconds:       input.DelaySeconds.Or(0),
			URLInclude:         onsiteFormURLRule(c, input.URLInclude),
			URLExclude:         onsiteFormURLRule(c, input.URLExclude),
			Device:             lo.FromPtr(convert.PtrVia(input.Device, c.OnsiteFormDevice)),
			Visitor:            lo.FromPtr(convert.PtrVia(input.Visitor, c.OnsiteFormVisit)),
			EntryCampaign: onsiteformdef.EntryCampaign{
				Source: campaign.Source.Or(""), Medium: campaign.Medium.Or(""), Campaign: campaign.Campaign.Or(""),
				Term: campaign.Term.Or(""), Content: campaign.Content.Or(""),
			},
			EntryReferrer:     onsiteFormURLRule(c, input.EntryReferrer),
			Manual:            input.Manual.Or(false),
			ShowPopupDirectly: input.ShowPopupDirectly.Or(false),
			Schedule:          onsiteformdef.Schedule{StartsAt: schedule.StartsAt, EndsAt: schedule.EndsAt},
			ScrollPercent:     input.ScrollPercent.Or(0),
			ExitIntent:        input.ExitIntent.Or(false),
			ClickSelector:     input.ClickSelector.Or(""),
			MinPages:          input.MinPages.Or(0),
			Event:             input.Event.Or(""),
		},
		Audience:  c.OnsiteFormAudience(input.Audience),
		SegmentID: convert.KeyPtr[siteapi.EntityID](input.SegmentID),
	}
}

func onsiteFormURLRule(c Inputs, input siteapi.OptSiteOnsiteFormURLRule) onsiteformdef.URLRule {
	rule, ok := input.Get()
	if !ok {
		return onsiteformdef.URLRule{}
	}
	return onsiteformdef.URLRule{Operator: c.OnsiteFormURLMatch(rule.Operator), Value: rule.Value}
}

// providerIDIn is the adapter id a contract's plain string names (the catalog's set is open, so the
// contract carries no enum).
func providerIDIn(v string) providers.ID { return providers.ID(v) }

func previewOptions(c Inputs, lookup siteapi.ConnectionOptionsInput) connections.SenderOptionsInput {
	return c.ConnectionOptions(&lookup)
}

// webhookAttemptOutcomePtrIn is the outcome a list of attempts is narrowed to: nil for every attempt.
func webhookAttemptOutcomePtrIn(c Inputs, o siteapi.OptWebhookAttemptOutcome) *webhookattemptoutcome.Outcome {
	return convert.PtrVia(o, c.WebhookAttemptOutcomeIn)
}

// whatsAppVariablePtrIn is the text header's variable, nil when the request names none.
func whatsAppVariablePtrIn(c Inputs, o siteapi.OptWhatsAppVariable) *outboundmessages.WhatsAppVariable {
	return convert.PtrVia(o, c.WhatsAppVariable)
}

// whatsAppMediaPtrIn is the media header's file, nil when the request names none.
func whatsAppMediaPtrIn(c Inputs, o siteapi.OptWhatsAppHeaderMedia) *outboundmessages.WhatsAppMedia {
	return convert.PtrVia(o, c.WhatsAppHeaderMedia)
}

// emailMoreContent is the content of the Variants of a new Email Broadcast after its first.
func emailMoreContent(c Inputs, in siteapi.SiteCreateEmailBroadcastInput) []broadcasts.ContentInput {
	return lo.Map(lo.Drop(in.Variants, 1), func(v siteapi.EmailBroadcastVariantInput, _ int) broadcasts.ContentInput {
		return c.EmailBroadcastVariantIn(v)
	})
}

// emailVariants is the list of Variants an update writes, nil when it keeps them.
func emailVariants(c Inputs, variants []siteapi.SiteEmailBroadcastVariantInput) []broadcasts.VariantEdit {
	if variants == nil {
		return nil
	}
	return lo.Map(variants, func(v siteapi.SiteEmailBroadcastVariantInput, _ int) broadcasts.VariantEdit {
		return broadcasts.VariantEdit{ID: entityIDPtrIn(v.ID), Content: c.SiteEmailBroadcastVariantPatch(v)}
	})
}

// emailContentPatch is the part of an email Broadcast's update that is the Broadcast's own, its From
// address, written whole.
func emailContentPatch(from string) broadcasts.ContentPatch {
	return broadcasts.EmailContentPatch{FromEmail: emptyClears(from)}
}

// smsMoreContent is the content of the Variants of a new SMS Broadcast after its first.
func smsMoreContent(c Inputs, in siteapi.SiteCreateSMSBroadcastInput) []broadcasts.ContentInput {
	return lo.Map(lo.Drop(in.Variants, 1), func(v siteapi.SMSBroadcastVariantInput, _ int) broadcasts.ContentInput {
		return c.SmsBroadcastVariantIn(v)
	})
}

// smsVariants is the list of Variants an update writes, nil when it keeps them.
func smsVariants(c Inputs, variants []siteapi.SiteSMSBroadcastVariantInput) []broadcasts.VariantEdit {
	if variants == nil {
		return nil
	}
	return lo.Map(variants, func(v siteapi.SiteSMSBroadcastVariantInput, _ int) broadcasts.VariantEdit {
		return broadcasts.VariantEdit{ID: entityIDPtrIn(v.ID), Content: c.SiteSmsBroadcastVariantPatch(v)}
	})
}

// whatsAppMoreContent is the content of the Variants of a new WhatsApp Broadcast after its first.
func whatsAppMoreContent(c Inputs, in siteapi.SiteCreateWhatsAppBroadcastInput) []broadcasts.ContentInput {
	return lo.Map(lo.Drop(in.Variants, 1), func(v siteapi.WhatsAppBroadcastVariantInput, _ int) broadcasts.ContentInput {
		return broadcasts.WhatsAppContentInput{Content: convert.PtrVia(v.Content, c.WhatsAppContent)}
	})
}

// whatsAppVariants is the list of Variants an update writes, nil when it keeps them.
func whatsAppVariants(c Inputs, variants []siteapi.SiteWhatsAppBroadcastVariantInput) []broadcasts.VariantEdit {
	if variants == nil {
		return nil
	}
	return lo.Map(variants, func(v siteapi.SiteWhatsAppBroadcastVariantInput, _ int) broadcasts.VariantEdit {
		return broadcasts.VariantEdit{ID: entityIDPtrIn(v.ID), Content: broadcasts.WhatsAppContentPatch{Content: convert.PtrVia(v.Content, c.WhatsAppContent)}}
	})
}

// telegramMoreContent is the content of the Variants of a new Telegram Broadcast after its first.
func telegramMoreContent(c Inputs, in siteapi.SiteCreateTelegramBroadcastInput) []broadcasts.ContentInput {
	return lo.Map(lo.Drop(in.Variants, 1), func(v siteapi.TelegramBroadcastVariantInput, _ int) broadcasts.ContentInput {
		return c.TelegramBroadcastVariantIn(v)
	})
}

// telegramVariants is the list of Variants an update writes, nil when it keeps them.
func telegramVariants(c Inputs, variants []siteapi.SiteTelegramBroadcastVariantInput) []broadcasts.VariantEdit {
	if variants == nil {
		return nil
	}
	return lo.Map(variants, func(v siteapi.SiteTelegramBroadcastVariantInput, _ int) broadcasts.VariantEdit {
		return broadcasts.VariantEdit{ID: entityIDPtrIn(v.ID), Content: c.SiteTelegramBroadcastVariantPatch(v)}
	})
}

// splitShareIn, splitMetricIn and splitHoursIn are the settings of a Split test a request names
// (ADR 0152): omitted keeps, null takes the default.
func splitShareIn(o siteapi.OptNilSplitTestShare) patch.Field[int] {
	return patch.Of(int(o.Value), o.Set, o.Null)
}

func splitMetricIn(o siteapi.OptNilWinnerMetric) patch.Field[winnermetric.Metric] {
	return patch.Of(winnermetric.Metric(o.Value), o.Set, o.Null)
}

func splitHoursIn(o siteapi.OptNilSplitTestHours) patch.Field[int] {
	return patch.Of(int(o.Value), o.Set, o.Null)
}

// splitShareSet, splitMetricSet and splitHoursSet are those an update writes whole: null takes the
// default.
func splitShareSet(o siteapi.NilSplitTestShare) patch.Field[int] {
	return patch.Of(int(o.Value), true, o.Null)
}

func splitMetricSet(o siteapi.NilWinnerMetric) patch.Field[winnermetric.Metric] {
	return patch.Of(winnermetric.Metric(o.Value), true, o.Null)
}

func splitHoursSet(o siteapi.NilSplitTestHours) patch.Field[int] {
	return patch.Of(int(o.Value), true, o.Null)
}

// providerSecrets are the secrets of a Provider's fields as a write gives them, nil for none.
func providerSecrets(in siteapi.OptProviderSecrets) map[string]string {
	return convert.Via(in, func(secrets siteapi.ProviderSecrets) map[string]string {
		return lo.MapValues(secrets, func(secret siteapi.ProviderSecret, _ string) string { return string(secret) })
	})
}

// receptionSettings are the verification settings a reception is saved with.
func receptionSettings(in siteapi.SiteReceptionInput) providercatalog.Fields {
	return providercatalog.Fields{Values: in.Values, Secrets: providerSecrets(in.Secrets)}
}
