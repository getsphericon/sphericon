// Package surface holds what the /ui and /api handlers are both built from (Shared): the code the
// two surfaces share besides the security handlers (internal/api/auth) and the Problem mapping
// (internal/api/problem).
package surface

import (
	"time"

	"github.com/getsphericon/sphericon/internal/domain/contacts/confirmations"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/contacts/engagementtracking"
	"github.com/getsphericon/sphericon/internal/domain/contacts/segments"
	"github.com/getsphericon/sphericon/internal/domain/contacts/suppressions"
	"github.com/getsphericon/sphericon/internal/domain/contacts/tags"
	"github.com/getsphericon/sphericon/internal/domain/contacts/topics"
	"github.com/getsphericon/sphericon/internal/domain/content/emailtemplates"
	"github.com/getsphericon/sphericon/internal/domain/content/images"
	"github.com/getsphericon/sphericon/internal/domain/insights/auditlog"
	"github.com/getsphericon/sphericon/internal/domain/insights/warehousefeeds"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/series"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/webhookendpoints"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/workspaceresults"
	"github.com/getsphericon/sphericon/internal/domain/sending/adaudiences"
	"github.com/getsphericon/sphericon/internal/domain/sending/adspend"
	"github.com/getsphericon/sphericon/internal/domain/sending/adspendreadings"
	"github.com/getsphericon/sphericon/internal/domain/sending/businesseventdeliveries"
	"github.com/getsphericon/sphericon/internal/domain/sending/capturedmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/confirmationrequests"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingdomains"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingrules"
	"github.com/getsphericon/sphericon/internal/domain/sending/trackingdomains"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/usecase/analyticsreport"
	"github.com/getsphericon/sphericon/internal/usecase/connectionchecking"
	"github.com/getsphericon/sphericon/internal/usecase/connectionview"
	"github.com/getsphericon/sphericon/internal/usecase/consentview"
	"github.com/getsphericon/sphericon/internal/usecase/contacterasure"
	"github.com/getsphericon/sphericon/internal/usecase/customfieldretyping"
	"github.com/getsphericon/sphericon/internal/usecase/imageupload"
	"github.com/getsphericon/sphericon/internal/usecase/integrationdeletion"
	"github.com/getsphericon/sphericon/internal/usecase/needsattentionreport"
	"github.com/getsphericon/sphericon/internal/usecase/segmentpreview"
	"github.com/getsphericon/sphericon/internal/usecase/segmentsaving"
	"github.com/getsphericon/sphericon/internal/usecase/segmentuses"
	"github.com/getsphericon/sphericon/internal/usecase/sendingdomaindeletion"
	"github.com/getsphericon/sphericon/internal/usecase/tagdeletion"
	"github.com/getsphericon/sphericon/internal/usecase/topicarchiving"
	"github.com/getsphericon/sphericon/internal/usecase/unsubscriberecording"
	"github.com/getsphericon/sphericon/internal/usecase/webhookendpointediting"
	"github.com/getsphericon/sphericon/internal/usecase/workspaceview"
)

// Shared is what the /ui and /api handlers are both built from: each surface's Deps embeds it,
// and the container provides it once, so a module both surfaces call is added here, never to each.
type Shared struct {
	EventDeliveries *businesseventdeliveries.Module
	Connections     *connections.Module
	// ConnectionView answers Connections with their whole status (a use case, ADR 0102).
	ConnectionView *connectionview.UseCase
	// ConnectionChecking checks a Connection and what it is used for (a use case, ADR 0102).
	ConnectionChecking *connectionchecking.UseCase
	ProviderCatalog    *providercatalog.Module
	AppURL             origin.Origin
	// IngestURL is the origin of the addresses given to providers, stores and data platforms.
	IngestURL origin.Origin

	// Attention reads the current Needs attention report.
	Attention *needsattentionreport.UseCase
	// Clock is the Instance clock (app.Clock) the handlers read: on /ui the session's expiry and a
	// Two-factor requirement's grace among others (ADR 0020). Required; tests inject one to move
	// past a session's lifetime or a grace period.
	Clock func() time.Time
	// Audit reads the Audit log (ADR 0022).
	Audit *auditlog.Log
	// WorkspaceView reads a Workspace as its members and its agents see it (a use case, ADR 0111):
	// its Holds come from the module the send path reads, so the same license gate applies (ADR 0009).
	WorkspaceView *workspaceview.UseCase
	// SendingRules are the Workspace's Frequency caps and Sending windows (ADR 0134, ADR 0137).
	SendingRules   *sendingrules.Module
	Contacts       *contacts.Module
	Erasure        *contacterasure.UseCase
	Segments       *segments.Module
	SegmentSaving  *segmentsaving.UseCase
	SegmentPreview *segmentpreview.UseCase
	SegmentUses    *segmentuses.UseCase
	AdAudiences    *adaudiences.Module
	// WarehouseFeeds writes the Workspace's data into a database of the customer's own (ADR 0417).
	WarehouseFeeds *warehousefeeds.Module
	// AdSpend is what the advertising campaigns spent (ADR 0427).
	AdSpend *adspend.Module
	// AdSpendReadings reads the ad spend of Connections (ADR 0427).
	AdSpendReadings *adspendreadings.Module
	// Topics are the subjects a person can leave as a whole (ADR 0276).
	Topics *topics.Module
	// WorkspaceResults is the Workspace's Results list (ADR 0404).
	WorkspaceResults *workspaceresults.Module
	// TopicArchiving archives a Topic unless an Automation still sends under it (a use case, ADR 0276).
	TopicArchiving *topicarchiving.UseCase
	Tags           *tags.Module
	TagDeletion    *tagdeletion.UseCase
	// CustomFieldRetyping is the use case behind editing a Custom field (ADR 0102).
	CustomFieldRetyping *customfieldretyping.UseCase
	// Unsubscribe records an opt-out (a use case, ADR 0102).
	Unsubscribe *unsubscriberecording.Hand
	// Suppressions holds the Workspace's Suppressions.
	Suppressions *suppressions.Module
	// Confirmations records and reads the consent a Contact gave.
	Confirmations *confirmations.Module
	// ConfirmationRequests asks for a Contact's confirmation email (ADR 0013).
	ConfirmationRequests *confirmationrequests.Module
	// Tracking records and reads the Engagement tracking consent of a Contact's Destinations.
	Tracking *engagementtracking.Module
	// Consent reads a Contact's consent on every Channel with what it names (ADR 0141, ADR 0213).
	Consent   *consentview.UseCase
	Templates *emailtemplates.Module
	// ImageUpload uploads a picture to a Workspace's image library, and Images reads the library (ADR
	// 0078).
	ImageUpload *imageupload.UseCase
	Images      *images.Module
	Webhooks    *webhookendpoints.Module
	// WebhookEditing creates and edits a Webhook endpoint (a use case, ADR 0187).
	WebhookEditing *webhookendpointediting.UseCase
	Outbound       *outboundmessages.Module
	// Messages is the record of the Outbound messages, which Outbound makes.
	Messages *outboundmessages.Messages

	// Integrations, SendingDomains and TrackingDomains are the Workspace's sending setup;
	// IntegrationDeletion and SendingDomainDeletion the use cases behind deleting an Integration or
	// a Sending domain (ADR 0102).
	Integrations          *integrations.Module
	StartLinks            *integrations.StartLinks
	IntegrationDeletion   *integrationdeletion.UseCase
	SendingDomains        *sendingdomains.Module
	SendingDomainDeletion *sendingdomaindeletion.UseCase
	TrackingDomains       *trackingdomains.Module
	// CapturedMessages is the store of what the Workspace's Test inbox kept.
	CapturedMessages  *capturedmessages.Module
	Automations       *automations.Module
	AutomationReports *automations.Reports
	// Analytics reads the Analytics reports: the frontend's, and the Overview an agent reads (ADR 0370).
	Analytics  *analyticsreport.UseCase
	Rules      *rules.Module
	Broadcasts *broadcasts.Module
	// BroadcastViews answers a Broadcast with its figures: the summary both surfaces share (ADR 0210).
	BroadcastViews *broadcasts.Views
	// Series is the Broadcast series (ADR 0135), SeriesOccurrences what their occurrences came to.
	Series            *series.Module
	SeriesOccurrences *series.Occurrences
}
