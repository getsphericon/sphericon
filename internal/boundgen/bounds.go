package boundgen

const (
	collect   = "openapi/collect.openapi.json"
	site      = "openapi/site.openapi.json"
	external  = "openapi/external.openapi.json"
	service   = "openapi/service.openapi.json"
	staff     = "openapi/staff.openapi.json"
	staffee   = "openapi/staffee.openapi.json"
	telemetry = "openapi/telemetry.openapi.json"
)

// The names the lists repeat: a bound's, an owner's, a parameter's and a schema's.
const (
	contactCity          = "ContactCity"
	city                 = "city"
	contactOwner         = "Contact"
	brandKitOwner        = "BrandKit"
	styleOwner           = "internal/kernel/emailblocksrender"
	limit                = "limit"
	telemetryReport      = "TelemetryReport"
	httpcallOwner        = "internal/infra/httpcall"
	notifyOwner          = "internal/domain/orchestration/notifies"
	consentDest          = "ConsentDestination"
	destination          = "destination"
	automationVersion    = "AutomationVersion"
	workspaceOwner       = "Workspace"
	conditionOwner       = "internal/domain/contacts/condition"
	contactImportOwner   = "ContactImport"
	emailAddress         = "EmailAddress"
	email                = "email"
	sendingWindowOwner   = "SendingWindow"
	region               = "region"
	integrationsOwner    = "Integration"
	twilioAccountSid     = "accountSid"
	twilioFrom           = "from"
	sesRegionName        = "SesRegion"
	twilioAccountSidName = "TwilioAccountSid"
	twilioFromName       = "TwilioFrom"
	secondFactorCode     = "code"
)

// Bounds are the contract's bounds on the input of a domain write, in the order they are written.
// A bound added here is checked by each of its owners: the bound-ownership test refuses one that an
// owner's code does not use. An entry that repeats a Name is another place of that bound.
var Bounds = []Bound{
	{
		Name: "ElementPropertyKey", Doc: "is a literal key of an object element.",
		Spec: site, Schema: "ElementPropertyLeafInput", Property: "key", Owners: []string{conditionOwner},
	},
	{
		Name: "SmsHttpAccountId", Doc: "is the nonempty colon-free account id of an SMS translator.",
		Spec: site, Schema: "SmsHttpAccountId", Owners: []string{"internal/infra/messaging/smshttp"},
	},
	{
		Name: "SmsHttpSender", Doc: "is the nonempty configured sender of an SMS translator.",
		Spec: site, Schema: "SmsHttpSender", Owners: []string{"internal/infra/messaging/smshttp"},
	},
	{
		Name: "SmsTranslatorProviderId", Doc: "bounds identifiers reported by an SMS translator.",
		Spec: external, Schema: "SmsTranslatorProviderId", Owners: []string{"internal/infra/messaging/smshttp", "internal/domain/sending/inbound"},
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
	{Name: emailAddress, Spec: site, Schema: "SiteEmailBroadcastContentInput", Property: "fromEmail"},
	{Name: emailAddress, Spec: site, Schema: "SiteCreateContactInput", Property: email},
	{Name: emailAddress, Spec: site, Schema: "SiteUpdateContactInput", Property: email},
	{Name: emailAddress, Spec: site, Schema: "SiteCreateInvitationInput", Property: email},
	{
		Name: "HoldReasonCode", Doc: "is the machine code of a Hold's reason.",
		Spec: service, Schema: "HoldInput", Property: "reasonCode", Owners: []string{"Hold"},
	},
	{
		Name: "HoldMessage", Doc: "is the message a Hold shows the Workspace's Owner.",
		Spec: service, Schema: "HoldInput", Property: "message", Owners: []string{"Hold"},
	},
	{
		Name: "HoldActionURL", Doc: "is where an Owner or Admin can resolve a Hold.",
		Spec: service, Schema: "HoldActionUrl", Owners: []string{"Hold"},
	},
	{
		Name: "MaxPerDay", Doc: "is a rolling 24-hour limit: a Provider limit's daily value or a Send cap.",
		Spec: site, Schema: "MaxPerDay", Owners: []string{workspaceOwner, "DefaultSendCap", "Integration"},
	},
	{
		Name: "MaxPerSecond", Doc: "is a Provider limit's value per second.",
		Spec: site, Schema: "MaxPerSecond", Owners: []string{"Integration"},
	},
	{
		Name: "SesConfigurationSet", Doc: "is the name of the SES configuration set an SES Integration's sends name.",
		Spec: site, Schema: "SesConfigurationSetName", Owners: []string{"Integration"},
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
		Name: "ControlGroupShare", Doc: "is the percentage of a Workspace's Contacts its Control group holds back.",
		Spec: site, Schema: "ControlGroupShare", Owners: []string{workspaceOwner},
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
		Name: contactCity, Doc: "is a Contact's city.",
		Spec: external, Schema: contactCity, Owners: []string{contactOwner},
	},
	{Name: contactCity, Spec: site, Schema: "SiteCreateContactInput", Property: city},
	{Name: contactCity, Spec: site, Schema: "SiteUpdateContactInput", Property: city},
	{
		Name: "LocaleTag", Doc: "is a BCP 47 language tag, a Contact's locale.",
		Spec: site, Schema: "LocaleTag", Owners: []string{contactOwner},
	},
	{
		Name: "ContactLocale", Doc: "is a Contact's locale as the console writes it, empty for none (ADR 0203); its form is LocaleTagPattern.",
		Spec: site, Schema: "SiteCreateContactInput", Property: "locale", Owners: []string{contactOwner},
	},
	{Name: "ContactLocale", Spec: site, Schema: "SiteUpdateContactInput", Property: "locale"},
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
		Name: "ContactAvatar", Doc: "is a Contact's avatar URL as the console writes it, empty for none (ADR 0203); its form is ImageURLPattern.",
		Spec: site, Schema: "SiteCreateContactInput", Property: "avatar", Owners: []string{contactOwner},
	},
	{Name: "ContactAvatar", Spec: site, Schema: "SiteUpdateContactInput", Property: "avatar"},
	{
		Name: "HexColor", Doc: "is a color written #rrggbb, a message style's and a Brand kit's.",
		Spec: site, Schema: "HexColor", Owners: []string{styleOwner},
	},
	{
		Name: "FontFamily", Doc: "is a CSS font-family list of web-safe families, a message style's and a Brand kit's.",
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
		Name: "BrandKitButtonRadius", Doc: "is the corner radius of a Brand kit's buttons, in pixels.",
		Spec: site, Schema: "SiteSaveBrandKitInput", Property: "buttonRadius", Owners: []string{styleOwner},
	},
	// A message's style takes the Brand kit's rules (ADR 0218), and the Email blocks' style schema
	// checks both (emailblocksrender.CheckStyle); /api's MessageStyleInput, HexColor and FontFamily are the
	// same places as /site's.
	{Name: "BrandKitButtonRadius", Spec: site, Schema: "MessageStyleInput", Property: "buttonRadius"},
	{
		Name: "PreviewText", Doc: "is the line an inbox shows after a message's subject (ADR 0218).",
		Spec: site, Schema: "PreviewText", Owners: []string{"internal/kernel/emailrender"},
	},
	{
		Name: "SignupSurveyOther", Doc: "is the text of a Sign-up survey answer's `other` choice.",
		Spec: site, Schema: "SiteSignupSurveyInput", Property: "roleOther", Owners: []string{"SignupSurveyResponse"},
	},
	{Name: "SignupSurveyOther", Spec: site, Schema: "SiteSignupSurveyInput", Property: "companySizeOther"},
	{Name: "SignupSurveyOther", Spec: site, Schema: "SiteSignupSurveyInput", Property: "mainGoalOther"},
	{Name: "SignupSurveyOther", Spec: site, Schema: "SiteSignupSurveyInput", Property: "heardFromOther"},
	{
		Name: "CollectEvents", Doc: "are the Events one request of the tracker sends: its whole queue at most.",
		Spec: collect, Schema: "CollectEventsInput", Property: "events", Owners: []string{"packages/analytics/src"},
	},
	{
		Name: "SignupItemKey", Doc: "is the key a Sign-up item is answered under.",
		Spec: site, Schema: "SignupItemKey", Owners: []string{"SignupItem"},
	},
	{
		Name: "SignupItemTitle", Doc: "is the title of a Sign-up item.",
		Spec: site, Schema: "SignupItemTitle", Owners: []string{"SignupItem"},
	},
	{
		Name: "LegalDocumentLabel", Doc: "is the label of a published version of a Legal document.",
		Spec: site, Schema: "LegalDocumentLabel", Owners: []string{"LegalDocumentVersion"},
	},
	{
		Name: "LegalDocumentMarkdown", Doc: "is the text of a Legal document, in Markdown.",
		Spec: site, Schema: "LegalDocumentMarkdown", Owners: []string{"LegalDocumentDraft"},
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
		Name: "TelegramButtons", Doc: "are the buttons of a Telegram message.",
		Spec: site, Schema: "TelegramBroadcastContentInput", Property: "buttons",
		Owners: []string{"internal/kernel/telegramrender"},
	},
	{Name: "TelegramButtons", Spec: site, Schema: "TelegramStepInput", Property: "buttons"},
	{Name: "TelegramButtons", Spec: site, Schema: "SiteTelegramBroadcastContentInput", Property: "buttons"},
	{
		Name: "TelegramUnsubscribeButton", Doc: "is the label of a Telegram message's unsubscribe button.",
		Spec: site, Schema: "TelegramBroadcastContentInput", Property: "unsubscribeButton",
		Owners: []string{"internal/kernel/telegramrender"},
	},
	{Name: "TelegramUnsubscribeButton", Spec: site, Schema: "TelegramStepInput", Property: "unsubscribeButton"},
	{Name: "TelegramUnsubscribeButton", Spec: site, Schema: "SiteTelegramBroadcastContentInput", Property: "unsubscribeButton"},
	{
		Name: "VisitorID", Doc: "is the tracker's id of a Visitor, the device an Event, an Identify or a start link names.",
		Spec: collect, Schema: "CollectEventInput", Property: "visitorId", Owners: []string{"Visitor"},
	},
	{Name: "VisitorID", Spec: collect, Schema: "CollectIdentifyInput", Property: "visitorId"},
	{Name: "VisitorID", Spec: collect, Schema: "CollectTelegramStartLinkInput", Property: "visitorId"},
	{Name: "VisitorID", Spec: collect, Schema: "CollectLinkIdentityInput", Property: "visitorId"},
	{
		Name: "LinkIdentityHost", Doc: "is a hostname of a Workspace's own site a Link identity token may go to.",
		Spec: site, Schema: "LinkIdentityHost", Owners: []string{workspaceOwner},
	},
	{
		Name: "LinkIdentityHosts", Doc: "are the hostnames of a Workspace's own sites a Link identity token may go to.",
		Spec: site, Schema: "SiteSetLinkIdentityInput", Property: "linkIdentityHosts", Owners: []string{workspaceOwner},
	},
	{
		Name: "CollectEventAction", Doc: "is the action of an Event the tracker collects.",
		Spec: collect, Schema: "CollectEventInput", Property: "action", Owners: []string{"Visitor"},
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
		Name: "IdentifyPhone", Doc: "is the phone an Identify of the tracker names its Contact by.",
		Spec: collect, Schema: "IdentifyPhone",
		Owners: []string{"internal/usecase/visitoridentification"},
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
		Spec: site, Schema: "DateOffsetDays", Owners: []string{"internal/vocabulary/localcalendar"},
	},
	{
		Name: "LocalTime", Doc: "is a local time of day, HH:MM in whole minutes (ADR 0126).",
		Spec: site, Schema: "LocalTime", Owners: []string{"internal/vocabulary/localcalendar", sendingWindowOwner},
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
		Name: "LocalDateTime", Doc: "is a local date and time, YYYY-MM-DDTHH:MM in whole minutes, which a console form schedules at in the Workspace time zone (ADR 0206).",
		Spec: site, Schema: "LocalDateTime", Owners: []string{"internal/vocabulary/localcalendar"},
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
		Name: "ConditionRevenueAmount", Doc: "is the revenue an order test bounds, in the minor unit of its currency.",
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
	{
		Name: "SuspensionReason", Doc: "is why a Workspace is suspended, which its owners are told.",
		Spec: staffee, Schema: "StaffSuspendInput", Property: "reason",
		Owners: []string{"internal/domain/identity/suspension"},
	},
	{
		Name: "NewSecret", Doc: "is a secret a create requires: never blank, as a create has no stored one to keep (ADR 0234).",
		Spec: site, Schema: "NewSecret", Owners: []string{integrationsOwner},
	},
	{
		Name: sesRegionName, Doc: "is the region an SES Integration sends from: never blank.",
		Spec: site, Schema: "SiteSesConfigInput", Property: region, Owners: []string{integrationsOwner},
	},
	{Name: sesRegionName, Spec: site, Schema: "SiteCreateSesConfigInput", Property: region},
	{Name: sesRegionName, Spec: site, Schema: "SiteSesCompatibleConfigInput", Property: region},
	{Name: sesRegionName, Spec: site, Schema: "SiteCreateSesCompatibleConfigInput", Property: region},
	{Name: sesRegionName, Spec: external, Schema: "SesConfigInput", Property: region},
	{Name: sesRegionName, Spec: external, Schema: "CreateSesConfigInput", Property: region},
	{Name: sesRegionName, Spec: external, Schema: "SesCompatibleConfigInput", Property: region},
	{Name: sesRegionName, Spec: external, Schema: "CreateSesCompatibleConfigInput", Property: region},
	{
		Name: "SmtpHost", Doc: "is the host of an SMTP Integration's server: never blank.",
		Spec: site, Schema: "SiteSmtpConfigInput", Property: "host", Owners: []string{integrationsOwner},
	},
	{Name: "SmtpHost", Spec: external, Schema: "SmtpConfigInput", Property: "host"},
	{
		Name: twilioAccountSidName, Doc: "is the Account SID of a Twilio Integration: never blank.",
		Spec: site, Schema: "SiteTwilioApiKeyConfigInput", Property: twilioAccountSid, Owners: []string{integrationsOwner},
	},
	{Name: twilioAccountSidName, Spec: site, Schema: "SiteTwilioAuthTokenConfigInput", Property: twilioAccountSid},
	{Name: twilioAccountSidName, Spec: site, Schema: "SiteCreateTwilioApiKeyConfigInput", Property: twilioAccountSid},
	{Name: twilioAccountSidName, Spec: site, Schema: "SiteCreateTwilioAuthTokenConfigInput", Property: twilioAccountSid},
	{Name: twilioAccountSidName, Spec: external, Schema: "TwilioApiKeyConfigInput", Property: twilioAccountSid},
	{Name: twilioAccountSidName, Spec: external, Schema: "TwilioAuthTokenConfigInput", Property: twilioAccountSid},
	{Name: twilioAccountSidName, Spec: external, Schema: "CreateTwilioApiKeyConfigInput", Property: twilioAccountSid},
	{Name: twilioAccountSidName, Spec: external, Schema: "CreateTwilioAuthTokenConfigInput", Property: twilioAccountSid},
	{
		Name: twilioFromName, Doc: "is the sender of a Twilio Integration's messages: never blank.",
		Spec: site, Schema: "SiteTwilioApiKeyConfigInput", Property: twilioFrom, Owners: []string{integrationsOwner},
	},
	{Name: twilioFromName, Spec: site, Schema: "SiteTwilioAuthTokenConfigInput", Property: twilioFrom},
	{Name: twilioFromName, Spec: site, Schema: "SiteCreateTwilioApiKeyConfigInput", Property: twilioFrom},
	{Name: twilioFromName, Spec: site, Schema: "SiteCreateTwilioAuthTokenConfigInput", Property: twilioFrom},
	{Name: twilioFromName, Spec: external, Schema: "TwilioApiKeyConfigInput", Property: twilioFrom},
	{Name: twilioFromName, Spec: external, Schema: "TwilioAuthTokenConfigInput", Property: twilioFrom},
	{Name: twilioFromName, Spec: external, Schema: "CreateTwilioApiKeyConfigInput", Property: twilioFrom},
	{Name: twilioFromName, Spec: external, Schema: "CreateTwilioAuthTokenConfigInput", Property: twilioFrom},
	{
		Name: "SesEndpoint", Doc: "is the https URL of an SES-compatible service's API.",
		Spec: site, Schema: "SesEndpoint", Owners: []string{integrationsOwner},
	},
}

// TransportOnly are the bounds of what a client sends that no write meets, each with the reason.
var TransportOnly = []TransportBound{
	{Spec: site, Schema: "EntityId", Doc: "is the form of an entity's id in a path, which ogen parses before a module sees the number."},
	{Spec: site, Schema: "Revision", Doc: "is the revision a write expects, a number the module compares and never stores as sent."},
	{
		Spec: site, Schema: "SiteSesConfigurationSet",
		Doc: "is the console's SES configuration set, blank naming none: the module checks a name against SesConfigurationSet.",
	},
	{
		Spec: site, Schema: "SnsTopicArn",
		Doc: "is the form of an SNS topic ARN, which the contract alone refuses a write of: the Inbound adapter's settings carry it as the contract checked it.",
	},
	{
		Spec: site, Schema: "BasicAuthUser",
		Doc: "is a basic auth user name an Inbound adapter is posted with, never blank, which the contract alone refuses a write of.",
	},
	{Spec: external, Operation: "AuditEntries_list", Parameter: limit, Doc: "is the size of a page of the Audit log a read returns."},
	{Spec: external, Operation: "Contacts_list", Parameter: limit, Doc: "is the size of a page of the Contacts a read returns."},
	{Spec: external, Operation: "Confirmations_list", Parameter: limit, Doc: "is the size of a page of the Confirmations a read returns."},
	{Spec: external, Operation: "EngagementTracking_list", Parameter: limit, Doc: "is the size of a page of the Engagement tracking consents a read returns."},
	{Spec: external, Operation: "Suppressions_list", Parameter: limit, Doc: "is the size of a page of the Suppressions a read returns."},
	{Spec: external, Operation: "Unsubscribes_list", Parameter: limit, Doc: "is the size of a page of the Unsubscribes a read returns."},
	{Spec: external, Operation: "Auth_tokensList", Parameter: limit, Doc: "is the size of a page of the API tokens a read returns."},
	{Spec: external, Operation: "Automations_list", Parameter: limit, Doc: "is the size of a page of the Automations a read returns."},
	{Spec: external, Operation: "Broadcasts_list", Parameter: limit, Doc: "is the size of a page of the Broadcasts a read returns."},
	{Spec: external, Operation: "CapturedMessages_list", Parameter: limit, Doc: "is the size of a page of the Captured messages a read returns."},
	{Spec: external, Operation: "CustomFields_list", Parameter: limit, Doc: "is the size of a page of the Custom fields a read returns."},
	{Spec: external, Operation: "Enrollments_list", Parameter: limit, Doc: "is the size of a page of the Enrollments of an Automation a read returns."},
	{Spec: external, Operation: "EventActions_list", Parameter: limit, Doc: "is the size of a page of the event actions a read returns."},
	{Spec: external, Operation: "Integrations_list", Parameter: limit, Doc: "is the size of a page of the Integrations a read returns."},
	{Spec: external, Operation: "RuleFirings_list", Parameter: limit, Doc: "is the size of a page of the Firings of a Rule a read returns."},
	{Spec: external, Operation: "Rules_list", Parameter: limit, Doc: "is the size of a page of the Rules a read returns."},
	{Spec: external, Operation: "Segments_list", Parameter: limit, Doc: "is the size of a page of the Segments a read returns."},
	{Spec: external, Operation: "SendingDomains_list", Parameter: limit, Doc: "is the size of a page of the Sending domains a read returns."},
	{Spec: external, Operation: "SkippedEntries_list", Parameter: limit, Doc: "is the size of a page of the skipped entries of an Automation a read returns."},
	{Spec: external, Operation: "Tags_list", Parameter: limit, Doc: "is the size of a page of the Tags a read returns."},
	{Spec: external, Operation: "Tags_listForContact", Parameter: limit, Doc: "is the size of a page of the Tags of a Contact a read returns."},
	{Spec: external, Operation: "Topics_list", Parameter: limit, Doc: "is the size of a page of the Topics a read returns."},
	{Spec: external, Operation: "Templates_list", Parameter: limit, Doc: "is the size of a page of the Templates a read returns."},
	{Spec: external, Operation: "Webhooks_list", Parameter: limit, Doc: "is the size of a page of the Webhook endpoints a read returns."},
	{Spec: external, Operation: "SendingDomainRates_list", Parameter: "windowDays", Doc: "is how many days of a Sending domain's rates a read returns."},
	{Spec: site, Operation: "SiteAudit_list", Parameter: limit, Doc: "is the size of a page of the Audit log a read returns."},
	{Spec: site, Operation: "SiteSegmentContacts_list", Parameter: limit, Doc: "is the size of a page of a Segment's Contacts a read returns."},
	{
		Spec: site, Schema: "PersonalTokenLifetimeDays",
		Doc: "is how many days a Personal token lasts, a number the module turns into its expiry and never stores.",
	},
	{Spec: site, Operation: "SiteContacts_lookup", Parameter: "address", Doc: "is the address or number a read looks what is held up by."},
	{Spec: site, Operation: "SiteContacts_erase", Parameter: email, Doc: "is the address an erasure finds its Contact by; it writes no address."},
	{Spec: service, Parameter: "UsagePeriodQuery", Doc: "is the period a read of the usage covers."},
	{Spec: service, Operation: "ServiceTrackingHostFeed_list", Parameter: limit, Doc: "is the size of a page of a /changes read."},
	{Spec: service, Operation: "ServiceUserFeed_list", Parameter: limit, Doc: "is the size of a page of a /changes read."},
	{Spec: service, Operation: "ServiceWorkspaceFeed_list", Parameter: limit, Doc: "is the size of a page of a /changes read."},
	{Spec: staff, Operation: "StaffInstance_listAuditEntries", Parameter: limit, Doc: "is the size of a page of the Audit log a read returns."},
	{Spec: staff, Operation: "StaffJobs_list", Parameter: limit, Doc: "is the size of the job queue page a read returns."},
	{Spec: staffee, Operation: "StaffWorkspaceAudit_list", Parameter: limit, Doc: "is the size of a page of the Audit log a read returns."},
	{
		Spec: collect, Schema: "IdentityToken",
		Doc: "is an Identity token, which the module verifies and never stores: its length caps only what the transport reads.",
	},
	{
		Spec: collect, Schema: "CollectLinkIdentityInput", Property: "token",
		Doc: "is a Link identity token, which the use case verifies and never stores: its length caps only what the transport reads.",
	},
	{Spec: external, Schema: "CreateTwilioApiKeyConfigInput", Property: "apiKeySid", Doc: apiKeySidDoc},
	{Spec: external, Schema: "TwilioApiKeyConfigInput", Property: "apiKeySid", Doc: apiKeySidDoc},
	{Spec: site, Schema: "SiteCreateTwilioApiKeyConfigInput", Property: "apiKeySid", Doc: apiKeySidDoc},
	{Spec: site, Schema: "SiteTwilioApiKeyConfigInput", Property: "apiKeySid", Doc: apiKeySidDoc},
	{Spec: telemetry, Schema: telemetryReport, Property: "appVersion", Doc: telemetryDoc},
	{Spec: telemetry, Schema: telemetryReport, Property: "arch", Doc: telemetryDoc},
	{Spec: telemetry, Schema: telemetryReport, Property: "instanceAgeDays", Doc: telemetryDoc},
	{Spec: telemetry, Schema: telemetryReport, Property: "instanceId", Doc: telemetryDoc},
	{Spec: telemetry, Schema: telemetryReport, Property: "integrationKinds", Doc: telemetryDoc},
	{Spec: telemetry, Schema: telemetryReport, Property: "os", Doc: telemetryDoc},
	{Spec: telemetry, Schema: telemetryReport, Property: "postgresMajor", Doc: telemetryDoc},
	{Spec: telemetry, Schema: telemetryReport, Property: "schemaVersion", Doc: telemetryDoc},
	{Spec: site, Schema: "SiteLoginInput", Property: email, Doc: signInBlankDoc},
	{Spec: site, Schema: "SiteLoginInput", Property: "password", Doc: signInBlankDoc},
	{Spec: site, Schema: "SiteLoginSecondFactorInput", Property: secondFactorCode, Doc: signInBlankDoc},
	{Spec: site, Schema: "SiteSecondFactorConfirmInput", Property: secondFactorCode, Doc: signInBlankDoc},
	{Spec: site, Schema: "SiteSecondFactorDisableInput", Property: secondFactorCode, Doc: signInBlankDoc},
	{Spec: site, Schema: "SiteUpdateMeInput", Property: "newPassword", Doc: newPasswordDoc},
	{Spec: staff, Schema: "StaffActivationConfirmInput", Property: secondFactorCode, Doc: signInBlankDoc},
	{Spec: staff, Schema: "StaffLoginInput", Property: email, Doc: signInBlankDoc},
	{Spec: staff, Schema: "StaffLoginInput", Property: "password", Doc: signInBlankDoc},
	{Spec: staff, Schema: "StaffReconfirmTOTPInput", Property: secondFactorCode, Doc: signInBlankDoc},
	{Spec: staff, Schema: "StaffSecondFactorInput", Property: secondFactorCode, Doc: signInBlankDoc},
	{Spec: staff, Schema: "StaffChangePasswordInput", Property: secondFactorCode, Doc: signInBlankDoc},
	{Spec: staff, Schema: "StaffReplaceAuthenticatorInput", Property: secondFactorCode, Doc: signInBlankDoc},
	{Spec: staff, Schema: "StaffReplaceAuthenticatorInput", Property: "newCode", Doc: signInBlankDoc},
}

// apiKeySidDoc is why only the transport checks that a Twilio API key's SID is not empty: the
// module's config names its kind by whether it has the SID, so a blank one is the Auth Token kind
// there and no write breaks the bound; the contract refuses it on the twilioApiKey kind (ADR 0234).
const apiKeySidDoc = "is the API key SID of a twilioApiKey config, which the module takes as the Auth Token kind when blank."

// telemetryDoc is why only the transport checks a field of the Telemetry report: the Instance sends
// the report and never receives one, and the report's tests hold what it sends to the published
// schema (internal/telemetryschema).
const telemetryDoc = "is a field of the Telemetry report, which the Instance sends and never receives."

// newPasswordDoc is why only the transport checks that a new password is not blank: the profile
// change reads an empty one as none given, so a blank one sent would answer as a password changed.
// The password rule itself (validation.Password) is the domain's.
const newPasswordDoc = "is the new password of a profile change, absent to keep the current one; a blank one is refused, not read as absent."

// signInBlankDoc is why only the transport checks the address, password or code a sign-in step
// is sent: the step stores none of them, and a blank one is never an account's, so the contract
// refuses it before the step consults or counts the account's login throttle.
const signInBlankDoc = "is what a sign-in step is sent, never stored; a blank one is refused before the login throttle."
