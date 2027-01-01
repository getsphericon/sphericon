package boundgen

import "slices"

const (
	collect   = "openapi/collect.openapi.json"
	forms     = "openapi/forms.openapi.json"
	site      = "openapi/site.openapi.json"
	external  = "openapi/external.openapi.json"
	staff     = "openapi/staff.openapi.json"
	telemetry = "openapi/telemetry.openapi.json"
)

// The names the lists repeat: a bound's, an owner's, a parameter's and a schema's.
const (
	visitorIDBound        = "VisitorID"
	visitorIDProperty     = "visitorId"
	onsiteFormDefinition  = "SiteOnsiteFormDefinition"
	onsiteFormOwner       = "internal/domain/orchestration/onsiteforms"
	contactName           = "ContactName"
	contactCity           = "ContactCity"
	city                  = "city"
	contactOwner          = "Contact"
	createContactInput    = "SiteCreateContactInput"
	updateContactInput    = "SiteUpdateContactInput"
	brandKitOwner         = "BrandKit"
	styleOwner            = "libs/email-editor/emailblocksrender"
	limit                 = "limit"
	telemetryReport       = "TelemetryReport"
	httpcallOwner         = "internal/infra/httpcall"
	notifyOwner           = "internal/domain/orchestration/notifies"
	consentDest           = "ConsentDestination"
	destination           = "destination"
	automationVersion     = "AutomationVersion"
	workspaceOwner        = "Workspace"
	conditionOwner        = "internal/domain/contacts/condition"
	contactImportOwner    = "ContactImport"
	emailAddress          = "EmailAddress"
	email                 = "email"
	sendingWindowOwner    = "SendingWindow"
	signupSurveyOther     = "SignupSurveyOther"
	signupSurveyInput     = "SiteSignupSurveyInput"
	secondFactorCode      = "code"
	sendEmailInput        = "SendTransactionalEmailInput"
	outboundMessagesOwner = "internal/domain/sending/outboundmessages"
	broadcastsOwner       = "internal/domain/orchestration/broadcasts"
	seriesOwner           = "internal/domain/orchestration/stateless/seriescheck"
	adSpendOwner          = "internal/domain/sending/adspend"

	// The bounds of a Telegram message, which every contract of its content names.
	telegramButtons           = "TelegramButtons"
	buttonsProperty           = "buttons"
	telegramUnsubscribeButton = "TelegramUnsubscribeButton"
	unsubscribeButtonProperty = "unsubscribeButton"
)

// Bounds are the contract's bounds on the input of a domain write, in the order they are written.
// A bound added here is checked by each of its owners: the bound-ownership test refuses one that an
// owner's code does not use. An entry that repeats a Name is another place of that bound.
var Bounds = []Bound{
	{Name: "FillMilliseconds", Doc: "is how long a person takes, at the least, from being shown a form to submitting it.", Spec: forms, Schema: "FormFillMilliseconds", Owners: []string{"internal/domain/orchestration/stateless/botcheck", trackerOwner}},
	{Name: "ResponsePage", Doc: "is the page URL accepted in a Form submission.", Spec: forms, Schema: "FormResponseContext", Property: "page", Owners: []string{onsiteFormOwner, trackerOwner}},
	{Name: "ResponseEntryReferrer", Doc: "is the entry referrer accepted in a Form submission.", Spec: forms, Schema: "FormResponseContext", Property: "entryReferrer", Owners: []string{onsiteFormOwner, trackerOwner}},
	{Name: "FirstName", Doc: "is the first name accepted in a Form submission.", Spec: forms, Schema: "FormSubmitInput", Property: "firstName", Owners: []string{onsiteFormOwner}},
	{Name: "DelaySeconds", Doc: "is the delay after page load before an On-site form can show.", Spec: site, Schema: onsiteFormDefinition, Property: "delaySeconds", Owners: []string{onsiteFormOwner}},
	{Name: "ScrollPercent", Doc: "is the page scroll percentage required to show an On-site form.", Spec: site, Schema: onsiteFormDefinition, Property: "scrollPercent", Owners: []string{onsiteFormOwner}},
	{Name: "MinPages", Doc: "is the minimum number of page views required to show an On-site form.", Spec: site, Schema: onsiteFormDefinition, Property: "minPages", Owners: []string{onsiteFormOwner}},
	{Name: "CloseFrequencyDays", Doc: "is how long to wait before showing a closed On-site form again.", Spec: site, Schema: onsiteFormDefinition, Property: "closeFrequencyDays", Owners: []string{onsiteFormOwner}},
	{
		Name: "ElementPropertyKey", Doc: "is a literal key of an object element.",
		Spec: site, Schema: "ElementPropertyLeafInput", Property: "key", Owners: []string{conditionOwner},
	},
	{
		Name: "Name", Doc: "is what a person calls a named row (a Tag, a Segment, a Template, ...), trimmed.",
		Spec: site, Schema: "Name", Owners: []string{"internal/kernel/validation"},
	},
	{
		Name: "UserName", Doc: "is what a User is called, trimmed; a Sign-in provider's name has the same length.",
		Spec: site, Schema: "UserName", Owners: []string{"internal/kernel/validation"},
	},
	{
		Name: emailAddress, Doc: "is a stored email address.",
		Spec: site, Schema: emailAddress, Owners: []string{"internal/vocabulary/emailaddress"},
	},
	{Name: emailAddress, Spec: site, Schema: "SiteUpdateEmailBroadcastInput", Property: "fromEmail"},
	{Name: emailAddress, Spec: site, Schema: "SiteEmailBroadcastSeriesDefinitionInput", Property: "fromEmail"},
	{Name: emailAddress, Spec: site, Schema: createContactInput, Property: email},
	{Name: emailAddress, Spec: site, Schema: updateContactInput, Property: email},
	{Name: emailAddress, Spec: site, Schema: "SiteInvitationAddress"},
	{
		Name: "InvitationEmails", Doc: "is how many addresses one invite takes.",
		Spec: site, Schema: "SiteCreateInvitationInput", Property: "emails", Owners: []string{"internal/domain/identity/invitations"},
	},
	{Name: "InvitationEmails", Spec: site, Schema: "SiteCreateOrganizationInvitationInput", Property: "emails"},
	{
		Name: "InvitationWorkspaces", Doc: "is how many Workspaces one invite from the Organization names.",
		Spec: site, Schema: "SiteCreateOrganizationInvitationInput", Property: "workspaces", Owners: []string{"internal/domain/identity/invitations"},
	},
	{Name: "InvitationEmails", Spec: external, Schema: "CreateOrganizationInvitationsInput", Property: "emails"},
	{Name: "InvitationWorkspaces", Spec: external, Schema: "CreateOrganizationInvitationsInput", Property: "workspaces"},
	{
		Name: "EmailCopies", Doc: "is how many copies of either kind one Transactional email takes.",
		Spec: external, Schema: sendEmailInput, Property: "cc", Owners: []string{outboundMessagesOwner},
	},
	{Name: "EmailCopies", Spec: external, Schema: sendEmailInput, Property: "bcc"},
	{
		Name: "EmailAttachments", Doc: "is how many files one Transactional email takes.",
		Spec: external, Schema: sendEmailInput, Property: "attachments", Owners: []string{outboundMessagesOwner},
	},
	{
		Name: "AttachmentFilename", Doc: "is the name of a file sent with an email.",
		Spec: external, Schema: "EmailAttachmentInput", Property: "filename", Owners: []string{outboundMessagesOwner},
	},
	{
		Name: "AttachmentContentType", Doc: "is the media type of a file sent with an email.",
		Spec: external, Schema: "EmailAttachmentInput", Property: "contentType", Owners: []string{outboundMessagesOwner},
	},
	{
		Name: "HoldReasonCode", Doc: "is the machine code of a Hold's reason.",
		Spec: site, Schema: "SiteWorkspaceHold", Property: "reasonCode", Owners: []string{"Hold"},
	},
	{
		Name: "HoldMessage", Doc: "is the message a Hold shows the Workspace's Owner.",
		Spec: site, Schema: "SiteWorkspaceHold", Property: "message", Owners: []string{"Hold"},
	},
	{
		Name: "HoldActionURL", Doc: "is where an Owner or Admin can resolve a Hold.",
		Spec: site, Schema: "SiteHoldActionUrl", Owners: []string{"Hold"},
	},
	{
		Name: "MaxPerDay", Doc: "is a rolling 24-hour limit: a Provider limit's daily value or a Send cap.",
		Spec: site, Schema: "MaxPerDay", Owners: []string{workspaceOwner, "DefaultSendCap", "Connection"},
	},
	{
		Name: "MaxPerSecond", Doc: "is a Provider limit's value per second.",
		Spec: site, Schema: "MaxPerSecond", Owners: []string{"Connection"},
	},
	{
		Name: "AttributionWindowDays", Doc: "is how many days a Workspace's Attribution window lasts.",
		Spec: site, Schema: "AttributionWindowDays", Owners: []string{workspaceOwner},
	},
	{
		Name: "NewAttributionWindowDays", Doc: "is the Attribution window in days of a new Workspace until it sets one (ADR 0064).",
		Spec: site, Schema: "SiteRevenueSettingsResource", Property: "attributionWindowDays", Owners: []string{workspaceOwner},
	},
	{
		Name: "AdWindowDays", Doc: "is how many days a Workspace's Ad window lasts.",
		Spec: site, Schema: "AdWindowDays", Owners: []string{workspaceOwner},
	},
	{
		Name: "NewAdWindowDays", Doc: "is the Ad window in days until a Workspace sets one (ADR 0427).",
		Spec: site, Schema: "SiteRevenueSettingsResource", Property: "adWindowDays", Owners: []string{workspaceOwner},
	},
	{
		Name: "ControlGroupShare", Doc: "is the percentage of a Workspace's Contacts its Control group holds back.",
		Spec: site, Schema: "ControlGroupShare", Owners: []string{"ControlGroupPeriod"},
	},
	{
		Name: "RetentionDays", Doc: "is how many days a Workspace's Audit log is kept.",
		Spec: site, Schema: "RetentionDays", Owners: []string{workspaceOwner},
	},
	{
		Name: "HTTPCallHeaders", Doc: "are the headers of an http Action or step.",
		Spec: site, Schema: "SiteRuleActionInput", Property: "headers", Owners: []string{httpcallOwner},
	},
	{Name: "HTTPCallHeaders", Spec: site, Schema: "SiteRuleActionEdit", Property: "headers"},
	{Name: "HTTPCallHeaders", Spec: external, Schema: "HttpActionInput", Property: "headers"},
	{Name: "HTTPCallHeaders", Spec: site, Schema: "HttpStepInput", Property: "headers"},
	{
		Name: "NotifyMembers", Doc: "are the Memberships a Notify mails.",
		Spec: external, Schema: "NotifyActionInput", Property: "membershipIds", Owners: []string{notifyOwner},
	},
	{
		Name: "NotifyText", Doc: "is the author's text of a Notify, Liquid in plain text.",
		Spec: external, Schema: "NotifyActionInput", Property: "text", Owners: []string{notifyOwner},
	},
	{Name: "NotifyMembers", Spec: external, Schema: "NotifyStepInput", Property: "membershipIds"},
	{Name: "NotifyText", Spec: external, Schema: "NotifyStepInput", Property: "text"},
	{Name: "NotifyText", Spec: site, Schema: "SiteRuleActionInput", Property: "text"},
	{Name: "NotifyText", Spec: site, Schema: "SiteRuleActionEdit", Property: "text"},
	{
		Name: contactName, Doc: "is a Contact's first or last name.",
		Spec: external, Schema: contactName, Owners: []string{contactOwner},
	},
	{Name: contactName, Spec: site, Schema: createContactInput, Property: "firstName"},
	{Name: contactName, Spec: site, Schema: createContactInput, Property: "lastName"},
	{Name: contactName, Spec: site, Schema: updateContactInput, Property: "firstName"},
	{Name: contactName, Spec: site, Schema: updateContactInput, Property: "lastName"},
	{
		Name: contactCity, Doc: "is a Contact's city.",
		Spec: external, Schema: contactCity, Owners: []string{contactOwner},
	},
	{Name: contactCity, Spec: site, Schema: createContactInput, Property: city},
	{Name: contactCity, Spec: site, Schema: updateContactInput, Property: city},
	{
		Name: "LocaleTag", Doc: "is a BCP 47 language tag, a Contact's locale.",
		Spec: site, Schema: "LocaleTag", Owners: []string{contactOwner},
	},
	{
		Name: "ContactLocale", Doc: "is a Contact's locale as the frontend writes it, empty for none (ADR 0203); its form is LocaleTagPattern.",
		Spec: site, Schema: createContactInput, Property: "locale", Owners: []string{contactOwner},
	},
	{Name: "ContactLocale", Spec: site, Schema: updateContactInput, Property: "locale"},
	{
		Name: "CountryCode", Doc: "is an ISO 3166-1 alpha-2 country code, a Contact's country.",
		Spec: site, Schema: "CountryCode", Owners: []string{contactOwner, "FrequencyCap", sendingWindowOwner},
	},
	{
		Name: "FrequencyCapMaxMessages", Doc: "is the most marketing messages a Frequency cap lets one Destination receive in its period.",
		Spec: site, Schema: "FrequencyCapMaxMessages", Owners: []string{"FrequencyCap"},
	},
	{
		Name: "FrequencyCapPeriodMinutes", Doc: "is a Frequency cap's rolling period in minutes.",
		Spec: site, Schema: "FrequencyCapPeriodMinutes", Owners: []string{"FrequencyCap"},
	},
	{
		Name: "FrequencyCaps", Doc: "is how many Frequency caps a Workspace has.",
		Spec: site, Schema: "SiteReplaceSendingRulesInput", Property: "frequencyCaps", Owners: []string{"FrequencyCap"},
	},
	{
		Name: "SendingWindows", Doc: "is how many Sending windows a Workspace has.",
		Spec: site, Schema: "SiteReplaceSendingRulesInput", Property: "sendingWindows", Owners: []string{sendingWindowOwner},
	},
	{
		Name: "ImageURL", Doc: "is the https URL of an image, a Contact's avatar.",
		Spec: site, Schema: "ImageUrl", Owners: []string{contactOwner},
	},
	{
		Name: "ContactAvatar", Doc: "is a Contact's avatar URL as the frontend writes it, empty for none (ADR 0203); its form is ImageURLPattern.",
		Spec: site, Schema: createContactInput, Property: "avatar", Owners: []string{contactOwner},
	},
	{Name: "ContactAvatar", Spec: site, Schema: updateContactInput, Property: "avatar"},
	{
		Name: "HexColor", Doc: "is a color written #rrggbb, a message style's value.",
		Spec: site, Schema: "HexColor", Owners: []string{styleOwner},
	},
	{
		Name: "FontFamily", Doc: "is a CSS font-family list of web-safe families, a message style's value.",
		Spec: site, Schema: "FontFamily", Owners: []string{styleOwner},
	},
	{
		Name: "BrandKitLogoURL", Doc: "is the URL of a Brand kit's logo.",
		Spec: site, Schema: "SiteSaveBrandKitInput", Property: "logoUrl", Owners: []string{brandKitOwner},
	},
	{
		Name: "BrandKitWebsiteURL", Doc: "is the URL of a Brand kit's website.",
		Spec: site, Schema: "SiteSaveBrandKitInput", Property: "websiteUrl", Owners: []string{brandKitOwner},
	},
	{
		Name: "MessageStyleButtonRadius", Doc: "is the corner radius of a message's buttons, in pixels.",
		Spec: site, Schema: "SiteSaveBrandKitInput", Property: "buttonRadius", Owners: []string{styleOwner},
	},
	// A message's style takes the Brand kit's rules (ADR 0218), and the Email blocks' style schema
	// checks both (emailblocksrender.CheckStyle); /api's MessageStyleInput, HexColor and FontFamily are the
	// same places as /ui's.
	{Name: "MessageStyleButtonRadius", Spec: site, Schema: "MessageStyleInput", Property: "buttonRadius"},
	{
		Name: "PreviewText", Doc: "is the line an inbox shows after a message's subject (ADR 0218).",
		Spec: site, Schema: "PreviewText", Owners: []string{"internal/kernel/emailrender"},
	},
	{
		Name: "VariableFallback", Doc: "is the text a variable of an email shows a Contact who has no value (ADR 0391).",
		Spec: site, Schema: "VariableFallback", Owners: []string{styleOwner},
	},
	{
		Name: signupSurveyOther, Doc: "is the short text of a Sign-up survey answer: an `other` choice's, or who recommended the product.",
		Spec: site, Schema: signupSurveyInput, Property: "roleOther", Owners: []string{"SignupSurveyResponse"},
	},
	{Name: signupSurveyOther, Spec: site, Schema: signupSurveyInput, Property: "companySizeOther"},
	{Name: signupSurveyOther, Spec: site, Schema: signupSurveyInput, Property: "mainGoalOther"},
	{Name: signupSurveyOther, Spec: site, Schema: signupSurveyInput, Property: "heardFromOther"},
	{Name: signupSurveyOther, Spec: site, Schema: signupSurveyInput, Property: "recommendedBy"},
	{
		Name: "CollectEvents", Doc: "are the Events one request of the tracker sends: its whole queue at most.",
		Spec: collect, Schema: "CollectEventsInput", Property: "events", Owners: []string{trackerOwner},
	},
	{
		Name: "SignupItemKey", Doc: "is the key a Sign-up item is answered under.",
		Spec: site, Schema: "SignupItemKey", Owners: []string{"SignupItem"},
	},
	{
		Name: "SignupItemLine", Doc: "is the line of a Sign-up item, addresses included.",
		Spec: site, Schema: "SignupItemLine", Owners: []string{"SignupItemVersion"},
	},
	{
		Name: "ConsentWording", Doc: "is the wording a person consented to.",
		Spec: site, Schema: "ConsentEvidence", Property: "wording", Owners: []string{"Confirmation"},
	},
	{Name: "ConsentWording", Spec: external, Schema: "CreateConfirmationInput", Property: "wording"},
	{Name: "ConsentWording", Spec: external, Schema: "ImportedConsentEvidence", Property: "wording"},
	{
		Name: "ConsentSource", Doc: "is where a person consented.",
		Spec: site, Schema: "ConsentEvidence", Property: "source", Owners: []string{"Confirmation"},
	},
	{Name: "ConsentSource", Spec: external, Schema: "CreateConfirmationInput", Property: "source"},
	{Name: "ConsentSource", Spec: external, Schema: "ImportedConsentEvidence", Property: "source"},
	{
		Name: "ConsentBrand", Doc: "is the brand a person consented to hear from.",
		Spec: site, Schema: "ConsentEvidence", Property: "brand", Owners: []string{"Confirmation"},
	},
	{Name: "ConsentBrand", Spec: external, Schema: "CreateConfirmationInput", Property: "brand"},
	{Name: "ConsentBrand", Spec: external, Schema: "ImportedConsentEvidence", Property: "brand"},
	{
		Name: "TrackingDomainHost", Doc: "is the host a Workspace serves its links and tracker on, as typed.",
		Spec: site, Schema: "SetTrackingDomainInput", Property: "host", Owners: []string{"TrackingDomain"},
	},
	{
		Name: "Page", Doc: "is the 1-based number of a page of a list.",
		Spec: site, Parameter: "PageQuery.page", Owners: []string{"internal/kernel/pagination"},
	},
	{
		Name: "PageSize", Doc: "is how many items a page of a list holds.",
		Spec: site, Parameter: "PageQuery.pageSize", Owners: []string{"internal/kernel/pagination"},
	},
	{
		Name: telegramButtons, Doc: "are the buttons of a Telegram message.",
		Spec: site, Schema: "TelegramBroadcastVariantInput", Property: buttonsProperty,
		Owners: []string{"internal/kernel/telegramrender"},
	},
	{Name: telegramButtons, Spec: site, Schema: "TelegramStepInput", Property: buttonsProperty},
	{Name: telegramButtons, Spec: external, Schema: "UpdateTelegramBroadcastVariantInput", Property: buttonsProperty},
	{Name: telegramButtons, Spec: site, Schema: "SiteTelegramBroadcastVariantInput", Property: buttonsProperty},
	{Name: telegramButtons, Spec: site, Schema: "SiteTelegramBroadcastSeriesContentInput", Property: buttonsProperty},
	{
		Name: telegramUnsubscribeButton, Doc: "is the label of a Telegram message's unsubscribe button.",
		Spec: site, Schema: "TelegramBroadcastVariantInput", Property: unsubscribeButtonProperty,
		Owners: []string{"internal/kernel/telegramrender"},
	},
	{Name: telegramUnsubscribeButton, Spec: site, Schema: "TelegramStepInput", Property: unsubscribeButtonProperty},
	{Name: telegramUnsubscribeButton, Spec: external, Schema: "UpdateTelegramBroadcastVariantInput", Property: unsubscribeButtonProperty},
	{Name: telegramUnsubscribeButton, Spec: site, Schema: "SiteTelegramBroadcastVariantInput", Property: unsubscribeButtonProperty},
	{Name: telegramUnsubscribeButton, Spec: site, Schema: "SiteTelegramBroadcastSeriesContentInput", Property: unsubscribeButtonProperty},
	{
		Name: "FeedURL", Doc: "is the address of the feed of a Broadcast series.",
		Spec: site, Schema: "BroadcastSeriesFeedUrl", Owners: []string{seriesOwner},
	},
	{
		Name: "IssueItems", Doc: "is how many items of a feed one issue of a Broadcast series carries.",
		Spec: site, Schema: "BroadcastSeriesMaxItems", Owners: []string{seriesOwner},
	},
	{
		Name: "DayOfMonth", Doc: "is the day of a Broadcast series' monthly schedule.",
		Spec: site, Schema: "BroadcastSeriesDayOfMonth", Owners: []string{seriesOwner},
	},
	{
		Name: visitorIDBound, Doc: "is the tracker's id of a Visitor, the device an Event, an Identify or a start link names.",
		Spec: collect, Schema: "CollectEventInput", Property: visitorIDProperty, Owners: []string{"Visitor"},
	},
	{Name: visitorIDBound, Spec: collect, Schema: "CollectIdentifyInput", Property: visitorIDProperty},
	{Name: visitorIDBound, Spec: collect, Schema: "OnsiteFormObservationInput", Property: visitorIDProperty},
	{Name: "FormStepID", Doc: "is the id of a Form step an observation names.", Spec: collect, Schema: "OnsiteFormObservationInput", Property: "step", Owners: []string{onsiteFormOwner}},
	{Name: visitorIDBound, Spec: collect, Schema: "CollectTelegramStartLinkInput", Property: visitorIDProperty},
	{Name: visitorIDBound, Spec: collect, Schema: "CollectLinkIdentityInput", Property: visitorIDProperty},
	{
		Name: "Hostname", Doc: "is a hostname a setting of the Workspace lists.",
		Spec: site, Schema: "ListedHostname", Owners: []string{workspaceOwner},
	},
	{
		Name: "LinkIdentityHosts", Doc: "are the hostnames of a Workspace's own sites a Link identity token may go to.",
		Spec: site, Schema: "SiteSetLinkIdentityInput", Property: "linkIdentityHosts", Owners: []string{workspaceOwner},
	},
	{
		Name: "ExcludedReferrers", Doc: "are the hosts a Workspace leaves out of its Contacts' Sources.",
		Spec: site, Schema: "SiteSetExcludedReferrersInput", Property: "excludedReferrers", Owners: []string{workspaceOwner},
	},
	{
		Name: "ClientEventID", Doc: "is a client's own id of an Event, which makes a retry of it a no-op.",
		Spec: collect, Schema: "ClientEventId",
		Owners: []string{"Visitor", "internal/domain/contacts/eventrecording"},
	},
	{
		Name: "IdempotencyKey", Doc: "is a client's own key of a request that creates or acts, which makes a retry of it a no-op.",
		Spec: external, Parameter: "IdempotencyKeyHeader", Owners: []string{"internal/domain/identity/idempotencykeys"},
	},
	{
		Name: "EventBatch", Doc: "are the Events one request of the external API records.",
		Spec: external, Schema: "RecordEventsInput", Property: "events",
		Owners: []string{"internal/domain/contacts/eventrecording"},
	},
	{
		Name: "ContactBatch", Doc: "are the Contacts one request of the external API upserts.",
		Spec: external, Schema: "UpsertContactsInput", Property: "contacts", Owners: []string{contactOwner},
	},
	{
		Name: "ContactSelection", Doc: "are the Contacts selected in the list for an action on many, a page at most.",
		Spec: site, Schema: "SiteContactsTagInput", Property: "contactIds", Owners: []string{contactOwner},
	},
	{Name: "ContactSelection", Spec: site, Schema: "SiteContactCsvExportInput", Property: "contactIds"},
	{Name: "ContactSelection", Spec: site, Schema: "SiteStartContactErasureInput", Property: "contactIds"},
	{
		Name: "AdPlatformID", Doc: "is what an ad platform calls an ad account or a campaign.",
		Spec: external, Schema: "AdPlatformId", Owners: []string{adSpendOwner},
	},
	{
		Name: "AdCampaignName", Doc: "is a campaign's name at its ad platform.",
		Spec: external, Schema: "AdCampaignName", Owners: []string{adSpendOwner},
	},
	{
		Name: "AdSpendCount", Doc: "is how often the ads of a campaign were shown or clicked in a day.",
		Spec: external, Schema: "AdSpendCount", Owners: []string{adSpendOwner},
	},
	{
		Name: "AdSpendBatch", Doc: "are the rows of ad spend one request of the external API keeps.",
		Spec: external, Schema: "UpsertAdSpendInput", Property: "rows", Owners: []string{adSpendOwner},
	},
	{
		Name: "AdSpendSelection", Doc: "are the rows of ad spend deleted at once, a page of the list at most.",
		Spec: site, Schema: "SiteDeleteAdSpendInput", Property: "ids", Owners: []string{adSpendOwner},
	},
	{
		Name: "ContactImportColumns", Doc: "are the columns a CSV import of Contacts maps: a file of more is refused at upload.",
		Spec: site, Schema: "ContactImportMappingInput", Property: "columns", Owners: []string{contactImportOwner},
	},
	{
		Name: "ContactImportRefusalValues", Doc: "are the values a refusal column of a CSV import lists.",
		Spec: site, Schema: "ContactImportRefusalColumnInput", Property: "values", Owners: []string{contactImportOwner},
	},
	{
		Name: "ContactImportRefusalValue", Doc: "is a value a refusal column of a CSV import lists.",
		Spec: site, Schema: "ContactImportRefusalValueInput", Property: "value", Owners: []string{contactImportOwner},
	},
	{
		Name: "ContactImportConsentValues", Doc: "are the values a consent column of a CSV import lists.",
		Spec: site, Schema: "ContactImportConsentColumnInput", Property: "values", Owners: []string{contactImportOwner},
	},
	{
		Name: "ContactImportVerifiedValues", Doc: "are the values that mean yes in the column of a CSV import saying which addresses are verified.",
		Spec: site, Schema: "ContactImportEmailVerifiedColumnInput", Property: "values", Owners: []string{contactImportOwner},
	},
	{
		Name: "ContactImportTrackingValues", Doc: "are the values an Engagement tracking column of a CSV import lists for a grant or a refusal.",
		Spec: site, Schema: "ContactImportEngagementTrackingColumnInput", Property: "granted", Owners: []string{contactImportOwner},
	},
	{Name: "ContactImportTrackingValues", Spec: site, Schema: "ContactImportEngagementTrackingColumnInput", Property: "denied"},
	{
		Name: "ContactImportEvidenceWording", Doc: "is the consent wording a consent column of a CSV import gives once.",
		Spec: site, Schema: "ContactImportConsentEvidenceInput", Property: "wording", Owners: []string{contactImportOwner},
	},
	{
		Name: "ContactImportEvidenceSource", Doc: "is the consent source a consent column of a CSV import gives once.",
		Spec: site, Schema: "ContactImportConsentEvidenceInput", Property: "source", Owners: []string{contactImportOwner},
	},
	{
		Name: "ContactImportEvidenceBrand", Doc: "is the consent brand a consent column of a CSV import gives once.",
		Spec: site, Schema: "ContactImportConsentEvidenceInput", Property: "brand", Owners: []string{contactImportOwner},
	},
	{
		Name: "IdentifySubjectID", Doc: "is the subject id an Identify of the tracker names its Contact by.",
		Spec: collect, Schema: "IdentifySubjectId",
		Owners: []string{"internal/usecase/visitoridentification"},
	},
	{
		Name: "IdentifyTimeZone", Doc: "is the time zone the browser of an Identify reports.",
		Spec: collect, Schema: "BrowserTimeZone",
		Owners: []string{"internal/usecase/visitoridentification"},
	},
	{
		Name: "IdentifyLocale", Doc: "is the language the browser of an Identify reports.",
		Spec: collect, Schema: "BrowserLocale",
		Owners: []string{"internal/usecase/visitoridentification"},
	},
	{
		Name: consentDest, Doc: "is the address or phone a Consent fact (a Confirmation, a Suppression, an Unsubscribe, an Engagement tracking consent) is about.",
		Spec: external, Schema: "CreateConfirmationInput", Property: destination,
		Owners: []string{"Confirmation", "Suppression", "Unsubscribe", "EngagementTrackingConsent"},
	},
	{Name: consentDest, Spec: external, Schema: "RecordEngagementTrackingInput", Property: destination},
	{Name: consentDest, Spec: site, Schema: "SiteRecordEngagementTrackingInput", Property: destination},
	{Name: consentDest, Spec: external, Schema: "CreateSuppressionInput", Property: destination},
	{Name: consentDest, Spec: external, Schema: "CreateUnsubscribeInput", Property: destination},
	{Name: consentDest, Spec: external, Schema: "LookupDestinationInput", Property: destination},
	{Name: consentDest, Spec: external, Schema: "CreatePreferenceLinkInput", Property: "email"},
	{
		Name: "WorkspaceResults", Doc: "are the Results of a Workspace's Results list (ADR 0404).",
		Spec: site, Schema: "SiteWorkspaceResultList", Property: "items",
		Owners: []string{"internal/domain/orchestration/workspaceresults"},
	},
	{Name: "WorkspaceResults", Spec: site, Schema: "SiteWorkspaceResultOrderInput", Property: "ids"},
	{Name: "WorkspaceResults", Spec: external, Schema: "ReorderWorkspaceResultsInput", Property: "ids"},
	{
		Name: "RuleTriggerEvents", Doc: "are the Event actions that fire a Rule.",
		Spec: site, Schema: "SiteCreateRuleInput", Property: "triggerEvents", Owners: []string{"Rule"},
	},
	{Name: "RuleTriggerEvents", Spec: external, Schema: "CreateRuleInput", Property: "triggerEvents"},
	{Name: "RuleTriggerEvents", Spec: external, Schema: "UpdateRuleInput", Property: "triggerEvents"},
	{Name: "RuleTriggerEvents", Spec: site, Schema: "SiteUpdateRuleInput", Property: "triggerEvents"},
	{
		Name: "ContactCsvExportColumns", Doc: "are the columns a CSV export of Contacts writes.",
		Spec: site, Schema: "SiteContactCsvExportInput", Property: "columns",
		Owners: []string{"internal/domain/contacts/contactsexport"},
	},
	{
		Name: "EntryCooldownHours", Doc: "is the least time in hours from the beginning of a Contact's previous Enrollment in an Automation to the next (ADR 0127).",
		Spec: site, Schema: "EntryCooldownHours", Owners: []string{automationVersion},
	},
	{
		Name: "TriggerCooldownHours", Doc: "is the cooldown in hours of an Event Trigger written without one (ADR 0127).",
		Spec: site, Schema: "EventTriggerInput", Property: "cooldownHours", Owners: []string{automationVersion},
	},
	{
		Name: "BranchPaths", Doc: "are the listed paths of a Branch, `otherwise` and `unknown` aside (ADR 0124).",
		Spec: site, Schema: "BranchStepInput", Property: "paths", Owners: []string{automationVersion},
	},
	{Name: "BranchPaths", Spec: site, Schema: "BranchUnknownPathInput", Property: "conditions"},
	{
		Name: "DateOffsetDays", Doc: "is how many whole days before (negative) or after a Contact's date its occurrence comes (ADR 0126).",
		Spec: site, Schema: "DateOffsetDays", Owners: []string{"libs/calendar/localcalendar"},
	},
	{
		Name: "LocalTime", Doc: "is a local time of day, HH:MM in whole minutes (ADR 0126).",
		Spec: site, Schema: "LocalTime", Owners: []string{"libs/calendar/localcalendar"},
	},
	{
		Name: "SendingWindowOpens", Doc: "is the local time a new Sending window opens at on each day, a new Workspace's too (ADR 0134).",
		Spec: site, Schema: "SendingWindowDay", Property: "opens", Owners: []string{sendingWindowOwner},
	},
	{
		Name: "SendingWindowCloses", Doc: "is the local time a new Sending window closes at on each day, a new Workspace's too (ADR 0134).",
		Spec: site, Schema: "SendingWindowDay", Property: "closes", Owners: []string{sendingWindowOwner},
	},
	{
		Name: "LocalDateTime", Doc: "is a local date and time, YYYY-MM-DDTHH:MM in whole minutes, which a frontend form schedules at in the Workspace time zone (ADR 0206).",
		Spec: site, Schema: "LocalDateTime", Owners: []string{"libs/calendar/localcalendar"},
	},
	{
		Name: "SplitPaths", Doc: "are the paths of a Split (ADR 0124).",
		Spec: site, Schema: "SplitStepInput", Property: "paths", Owners: []string{automationVersion},
	},
	{
		Name: "SplitWeight", Doc: "is the share of a Split's path, a whole percentage of the Contacts that reach it (ADR 0124).",
		Spec: site, Schema: "SplitPathInput", Property: "weight", Owners: []string{automationVersion},
	},
	{
		Name: "SplitConversionWindow", Doc: "is how long after an Enrollment passes a Split its goal still counts for the Split's path, in days (ADR 0192).",
		Spec: site, Schema: "SplitStepInput", Property: "conversionWindowDays", Owners: []string{automationVersion},
	},
	{
		Name: "StepName", Doc: "is the name of a Wait for event or an HTTP step, which later Steps read what it kept by (ADR 0136, ADR 0161).",
		Spec: site, Schema: "StepName", Owners: []string{automationVersion},
	},
	{
		Name: "WaitForEventTimeout", Doc: "is how long a Wait for event waits, in seconds from the moment the Enrollment reaches it (ADR 0124).",
		Spec: site, Schema: "WaitForEventStepInput", Property: "timeoutSeconds", Owners: []string{automationVersion},
	},
	{
		Name: "WaitSeconds", Doc: "is the delay of a Wait step, in seconds before the next Step.",
		Spec: site, Schema: "WaitStepInput", Property: "seconds", Owners: []string{automationVersion},
	},
	{
		Name: "TagStepTag", Doc: "is the name of the Tag a tag step applies or removes, trimmed.",
		Spec: site, Schema: "ApplyTagStepInput", Property: "tag", Owners: []string{automationVersion},
	},
	{Name: "TagStepTag", Spec: site, Schema: "RemoveTagStepInput", Property: "tag"},
	{
		Name: "AwaitedMatchers", Doc: "are the Event matchers a Wait for event waits for (ADR 0124, ADR 0180).",
		Spec: site, Schema: "AwaitedEventInput", Property: "matchers", Owners: []string{automationVersion},
	},
	{
		Name: "ConditionWithinDays", Doc: "is how many days back a condition looks: an Event count's window or a moment's within the last days.",
		Spec: site, Schema: "EventLeafInput", Property: "withinDays",
		Owners: []string{conditionOwner},
	},
	{Name: "ConditionWithinDays", Spec: site, Schema: "WithinLastTestInput", Property: "days"},
	{Name: "ConditionWithinDays", Spec: site, Schema: "OrderCountTestInput", Property: "withinDays"},
	{
		Name: "ConditionChannelStates", Doc: "are the Channel states a channelState leaf compares the Contact's with.",
		Spec: site, Schema: "ChannelStateLeafInput", Property: "states",
		Owners: []string{conditionOwner},
	},
	{
		Name: "ConditionEventTimes", Doc: "is how many Events of an action a condition leaf counts.",
		Spec: site, Schema: "EventLeafInput", Property: "times",
		Owners: []string{conditionOwner},
	},
	{Name: "ConditionEventTimes", Spec: site, Schema: "OrderCountTestInput", Property: "times"},
	{Name: "ConditionWithinDays", Spec: site, Schema: "OrderRevenueTestInput", Property: "withinDays"},
	{
		Name: "ConditionRevenueAmount", Doc: "is the revenue an order test bounds, a decimal in the main unit of its currency.",
		Spec: site, Schema: "OrderRevenueTestInput", Property: "amount",
		Owners: []string{conditionOwner},
	},
	{
		Name: "SigningSecret", Doc: "is the Standard Webhooks secret an HTTP step or an http Action signs its calls with.",
		Spec: site, Schema: "SigningSecret", Owners: []string{httpcallOwner},
	},
	{
		Name: "CurrencyCode", Doc: "is an ISO 4217 currency code, a Workspace's reporting currency.",
		Spec: site, Schema: "CurrencyCode", Owners: []string{workspaceOwner, conditionOwner},
	},
	{
		Name: "RegionalFormat", Doc: "is the BCP 47 tag of how the app shows a User dates, times and numbers.",
		Spec: site, Schema: "RegionalFormat", Owners: []string{"User"},
	},
	{Name: "SplitTestShare", Doc: "is the percent of the audience in a Split test's test share.", Spec: external, Schema: "SplitTestShare", Owners: []string{broadcastsOwner}},
	{Name: "SplitTestHours", Doc: "is how many hours a Split test's window stays open.", Spec: external, Schema: "SplitTestHours", Owners: []string{broadcastsOwner}},
	{Name: variantsBound, Doc: "is how many Variants a Broadcast has.", Spec: external, Schema: "CreateEmailBroadcastInput", Property: variantsProperty, Owners: []string{broadcastsOwner}},
	{Name: variantsBound, Spec: external, Schema: "CreateSmsBroadcastInput", Property: variantsProperty},
	{Name: variantsBound, Spec: external, Schema: "CreateTelegramBroadcastInput", Property: variantsProperty},
	{Name: variantsBound, Spec: external, Schema: "CreateWhatsAppBroadcastInput", Property: variantsProperty},
	{Name: variantsBound, Spec: external, Schema: "UpdateEmailBroadcastInput", Property: variantsProperty},
	{Name: variantsBound, Spec: external, Schema: "UpdateSmsBroadcastInput", Property: variantsProperty},
	{Name: variantsBound, Spec: external, Schema: "UpdateTelegramBroadcastInput", Property: variantsProperty},
	{Name: variantsBound, Spec: external, Schema: "UpdateWhatsAppBroadcastInput", Property: variantsProperty},
	{Name: variantsBound, Spec: site, Schema: "SiteCreateEmailBroadcastInput", Property: variantsProperty},
	{Name: variantsBound, Spec: site, Schema: "SiteCreateSmsBroadcastInput", Property: variantsProperty},
	{Name: variantsBound, Spec: site, Schema: "SiteCreateTelegramBroadcastInput", Property: variantsProperty},
	{Name: variantsBound, Spec: site, Schema: "SiteCreateWhatsAppBroadcastInput", Property: variantsProperty},
	{Name: variantsBound, Spec: site, Schema: "SiteUpdateEmailBroadcastInput", Property: variantsProperty},
	{Name: variantsBound, Spec: site, Schema: "SiteUpdateSmsBroadcastInput", Property: variantsProperty},
	{Name: variantsBound, Spec: site, Schema: "SiteUpdateTelegramBroadcastInput", Property: variantsProperty},
	{Name: variantsBound, Spec: site, Schema: "SiteUpdateWhatsAppBroadcastInput", Property: variantsProperty},
}

// TransportOnly are the bounds of what a client sends that no write meets, each with the reason.
var TransportOnly = slices.Concat(transportReads, pageNumberReads)

const (
	variantsProperty = "variants"
	variantsBound    = "BroadcastVariants"
)

var transportReads = []TransportBound{
	{Spec: collect, Schema: "CollectLibrary", Property: "name", Doc: "limits the name of the code that sent a batch, which no write keeps."},
	{Spec: collect, Schema: "CollectLibrary", Property: "version", Doc: "limits the version of the code that sent a batch, which no write keeps."},
	{
		Spec: site, Schema: "EventSourceInputLabel",
		Doc: "rejects a blank input in the frontend form; the domain trims and checks the submitted Name.",
	},
	{
		Spec: site, Schema: "SiteCreateTopicInput", Property: "name",
		Doc: "rejects an empty name in the frontend form; the domain trims and checks the submitted Name.",
	},
	{
		Spec: site, Schema: "SiteUpdateTopicInput", Property: "name",
		Doc: "rejects an empty name in the frontend form; the domain trims and checks the submitted Name.",
	},
	{
		Spec: site, Schema: "BroadcastSeriesScheduleInput", Property: "weekdays",
		Doc: "limits the days as the week they are taken from; the local calendar refuses one that is none of them.",
	},
	{
		Spec: site, Schema: "MoneyAmount",
		Doc: "rejects an amount that is no decimal; the domain reads the submitted amount in its currency.",
	},
	{
		Spec: site, Schema: "SiteSettleAdSpendOverlapInput", Property: "places",
		Doc: "limits the places of a choice as the list they are taken from; the domain refuses any that are not the ones that wait.",
	},
	{
		Spec: external, Schema: "SettleAdSpendOverlapInput", Property: "places",
		Doc: "limits the places of a choice as the list they are taken from; the domain refuses any that are not the ones that wait.",
	},
	{
		Spec: site, Schema: "SiteAdSpendEntryInput", Property: "campaignName",
		Doc: "rejects an empty name in the frontend form; the domain trims and checks the submitted name.",
	},
	{
		Spec: site, Schema: "SiteWorkspaceResultInput", Property: "name",
		Doc: "rejects an empty name in the frontend form; the domain trims and checks the submitted Name.",
	},
	{Spec: site, Schema: "ConnectionOptionsInput", Property: "search", Doc: "limits the search text sent on a read-only sender options lookup."},
	{Spec: site, Schema: "ConnectionOptionsInput", Property: "pageToken", Doc: "limits the opaque cursor sent on a read-only sender options lookup."},
	{Spec: site, Schema: "AccountOptionsLookup", Property: "search", Doc: "limits the search text sent on a read-only account options lookup."},
	{Spec: site, Schema: "AccountOptionsLookup", Property: "pageToken", Doc: "limits the opaque cursor sent on a read-only account options lookup."},
	{Spec: site, Schema: "EntityId", Doc: "is the form of an entity's id in a path, which ogen parses before a module sees the number."},
	{Spec: site, Schema: "SiteExcludedTopicId", Doc: "is the decimal Topic id used only to filter a selector read."},
	{Spec: site, Schema: "Revision", Doc: "is the revision a write expects, a number the module compares and never stores as sent."},
	{Spec: external, Operation: "SendingDomainRates_list", Parameter: "windowDays", Doc: "is how many days of a Sending domain's rates a read returns."},
	{
		Spec: site, Schema: "PersonalTokenLifetimeDays",
		Doc: "is how many days a Personal token lasts, a number the module turns into its expiry and never stores.",
	},
	{Spec: site, Schema: "SitePrivacyLookupInput", Property: "address", Doc: "is the address or number a read looks what is held up by."},
	{Spec: site, Schema: "SitePrivacyErasureInput", Property: "address", Doc: "is the address or number an erasure finds the person by; it writes no address."},
	{Spec: external, Schema: "PrivacyErasureInput", Property: "address", Doc: "is the address or number an erasure finds the person by; it writes no address."},
	{Spec: site, Schema: "SitePrivacyRequestInput", Property: email, Doc: "is the address an export finds its Contact by; it writes no address."},
	{Spec: staff, Operation: "StaffJobs_list", Parameter: limit, Doc: "is the size of the job queue page a read returns."},
	{
		Spec: collect, Schema: "IdentityToken",
		Doc: "is an Identity token, which the module verifies and never stores: its length caps only what the transport reads.",
	},
	{
		Spec: collect, Schema: "CollectLinkIdentityInput", Property: "token",
		Doc: "is a Link identity token, which the use case verifies and never stores: its length caps only what the transport reads.",
	},
	{Spec: telemetry, Schema: telemetryReport, Property: "appVersion", Doc: telemetryDoc},
	{Spec: telemetry, Schema: telemetryReport, Property: "arch", Doc: telemetryDoc},
	{Spec: telemetry, Schema: "TelemetryLocale", Doc: telemetryDoc},
	{Spec: telemetry, Schema: telemetryReport, Property: "instanceAgeDays", Doc: telemetryDoc},
	{Spec: telemetry, Schema: telemetryReport, Property: "instanceId", Doc: telemetryDoc},
	{Spec: telemetry, Schema: telemetryReport, Property: "sendingChannels", Doc: telemetryDoc},
	{Spec: telemetry, Schema: telemetryReport, Property: "os", Doc: telemetryDoc},
	{Spec: telemetry, Schema: telemetryReport, Property: "postgresMajor", Doc: telemetryDoc},
	{Spec: telemetry, Schema: telemetryReport, Property: "schemaVersion", Doc: telemetryDoc},
	{Spec: site, Schema: "SiteLoginInput", Property: email, Doc: signInBlankDoc},
	{Spec: site, Schema: "SiteLoginInput", Property: "password", Doc: signInBlankDoc},
	{Spec: site, Schema: "SiteLoginSecondFactorInput", Property: secondFactorCode, Doc: signInBlankDoc},
	{Spec: site, Schema: "SiteSecondFactorConfirmInput", Property: secondFactorCode, Doc: signInBlankDoc},
	{Spec: site, Schema: "SiteRecoveryCodesInput", Property: secondFactorCode, Doc: signInBlankDoc},
	{Spec: site, Schema: "SiteSecondFactorDisableInput", Property: secondFactorCode, Doc: signInBlankDoc},
	{Spec: staff, Schema: "StaffActivationConfirmInput", Property: secondFactorCode, Doc: signInBlankDoc},
	{Spec: staff, Schema: "StaffLoginInput", Property: email, Doc: signInBlankDoc},
	{Spec: staff, Schema: "StaffLoginInput", Property: "password", Doc: signInBlankDoc},
	{Spec: staff, Schema: "StaffReconfirmTOTPInput", Property: secondFactorCode, Doc: signInBlankDoc},
	{Spec: staff, Schema: "StaffSecondFactorInput", Property: secondFactorCode, Doc: signInBlankDoc},
	{Spec: staff, Schema: "StaffChangePasswordInput", Property: secondFactorCode, Doc: signInBlankDoc},
	{Spec: staff, Schema: "StaffReplaceAuthenticatorInput", Property: secondFactorCode, Doc: signInBlankDoc},
	{Spec: staff, Schema: "StaffReplaceAuthenticatorInput", Property: "newCode", Doc: signInBlankDoc},
}

// telemetryDoc is why only the transport checks a field of the Telemetry report: the Instance sends
// the report and never receives one, and the report's tests hold what it sends to the published
// schema (internal/telemetryschema).
const telemetryDoc = "is a field of the Telemetry report, which the Instance sends and never receives."

// signInBlankDoc is why only the transport checks the address, password or code that a sign-in or a
// Second factor step is sent: the step stores none of them, and a blank one is never an account's,
// so the contract refuses it before the step checks it or a login throttle counts it.
const signInBlankDoc = "is what a sign-in or a Second factor step is sent, never stored; a blank one is refused before it is checked or counted."

// pageNumberReads are the lists of /api that page by number (ADR 0342). Each takes the page and the
// page size of NumberedQuery, which only the transport checks: pagination.ParamsOf reads them, and
// paginationbounds holds their range. A list that moves to page numbers adds one pageNumberRead.
var pageNumberReads = slices.Concat(
	pageNumberRead("AdSpend_list", "ad spend"),
	pageNumberRead("AdSpendLoads_list", "loads of ad spend"),
	pageNumberRead("AdSpendReadings_listSyncRuns", "Sync runs of a Connection's ad spend"),
	pageNumberRead("AnalyticsCampaigns_list", "campaigns of the report"),
	pageNumberRead("Tags_list", "Tags"),
	pageNumberRead("Connections_list", "Connections"),
	pageNumberRead("BusinessEventDeliveries_list", "order deliveries of a Connection"),
	pageNumberRead("StreamImports_listSyncRuns", "Sync runs of a stream"),
	pageNumberRead("WarehouseFeeds_listSyncRuns", "Sync runs of a table of a Warehouse feed"),
	pageNumberRead("Integrations_list", "Integrations"),
	pageNumberRead("SendingDomains_list", "Sending domains"),
	pageNumberRead("Webhooks_list", "Webhook endpoints"),
	pageNumberRead("WebhookAttempts_list", "attempts at a Webhook endpoint"),
	pageNumberRead("Tokens_list", "API tokens"),
	pageNumberRead("AuditEntries_list", "Audit log"),
	pageNumberRead("Automations_list", "Automations"),
	pageNumberRead("Enrollments_list", "Enrollments of an Automation"),
	pageNumberRead("SkippedEntries_list", "skipped entries of an Automation"),
	pageNumberRead("Rules_list", "Rules"),
	pageNumberRead("RuleFirings_list", "Firings of a Rule"),
	pageNumberRead("Broadcasts_list", "Broadcasts"),
	pageNumberRead("BroadcastSeries_list", "Broadcast series"),
	pageNumberRead("EmailBroadcastSeries_listOccurrences", "occurrences of an email series"),
	pageNumberRead("SmsBroadcastSeries_listOccurrences", "occurrences of an SMS series"),
	pageNumberRead("TelegramBroadcastSeries_listOccurrences", "occurrences of a Telegram series"),
	pageNumberRead("WhatsappBroadcastSeries_listOccurrences", "occurrences of a WhatsApp series"),
	pageNumberRead("Contacts_list", "Contacts"),
	pageNumberRead("Tags_listForContact", "Tags of a Contact"),
	pageNumberRead("Images_list", "Images"),
	pageNumberRead("Messages_list", "messages"),
	pageNumberRead("Messages_listForContact", "messages of a Contact"),
	pageNumberRead("Events_list", "Events"),
	pageNumberRead("CustomFields_list", "Custom fields"),
	pageNumberRead("Suppressions_list", "Suppressions"),
	pageNumberRead("Unsubscribes_list", "Unsubscribes"),
	pageNumberRead("Confirmations_list", "Confirmations"),
	pageNumberRead("EngagementTracking_list", "Engagement tracking consents"),
	pageNumberRead("Segments_list", "Segments"),
	pageNumberRead("SegmentVersions_list", "versions of a Segment"),
	pageNumberRead("Templates_list", "Templates"),
	pageNumberRead("Topics_list", "Topics"),
	pageNumberRead("OrganizationWorkspaces_list", "Workspaces of an Organization"),
	pageNumberRead("OrganizationPeople_list", "people of an Organization"),
	pageNumberRead("CapturedMessages_list", "Captured messages"),
)

// pageNumberRead is the page and page size of the list an operation names, of the things it lists.
func pageNumberRead(operation, what string) []TransportBound {
	return []TransportBound{
		{Spec: external, Operation: operation, Parameter: "page", Doc: "is the number of a page of the " + what + " a read returns."},
		{Spec: external, Operation: operation, Parameter: "pageSize", Doc: "is the size of a page of the " + what + " a read returns."},
	}
}
