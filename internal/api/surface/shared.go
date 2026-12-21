// Package surface holds what the /site and /api handlers are both built from (Shared): the code the
// two surfaces share besides the security handlers (internal/api/auth) and the Problem mapping
// (internal/api/problem).
package surface

import (
	"github.com/getsphericon/sphericon/internal/domain/sending/callbackinterpretation"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/domain/sending/providerlimit"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/usecase/customerimport"

	"time"

	"github.com/getsphericon/sphericon/internal/domain/contacts/confirmations"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/domain/contacts/engagementtracking"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/domain/contacts/segments"
	"github.com/getsphericon/sphericon/internal/domain/contacts/suppressions"
	"github.com/getsphericon/sphericon/internal/domain/contacts/tags"
	"github.com/getsphericon/sphericon/internal/domain/contacts/topics"
	"github.com/getsphericon/sphericon/internal/domain/content/emailtemplates"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/insights/auditlog"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/webhookendpoints"
	"github.com/getsphericon/sphericon/internal/domain/sending/capturedmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/confirmationrequests"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingdomains"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingrules"
	"github.com/getsphericon/sphericon/internal/domain/sending/trackingdomains"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/usecase/brandkitsaving"
	"github.com/getsphericon/sphericon/internal/usecase/consentview"
	"github.com/getsphericon/sphericon/internal/usecase/contacterasure"
	"github.com/getsphericon/sphericon/internal/usecase/customfieldretyping"
	"github.com/getsphericon/sphericon/internal/usecase/integrationdeletion"
	"github.com/getsphericon/sphericon/internal/usecase/needsattentionreport"
	"github.com/getsphericon/sphericon/internal/usecase/segmentpreview"
	"github.com/getsphericon/sphericon/internal/usecase/segmentsaving"
	"github.com/getsphericon/sphericon/internal/usecase/segmentuses"
	"github.com/getsphericon/sphericon/internal/usecase/senderattention"
	"github.com/getsphericon/sphericon/internal/usecase/sendingdomaindeletion"
	"github.com/getsphericon/sphericon/internal/usecase/tagdeletion"
	"github.com/getsphericon/sphericon/internal/usecase/teammembers"
	"github.com/getsphericon/sphericon/internal/usecase/templateediting"
	"github.com/getsphericon/sphericon/internal/usecase/topicarchiving"
	"github.com/getsphericon/sphericon/internal/usecase/topicreading"
	"github.com/getsphericon/sphericon/internal/usecase/unsubscriberecording"
	"github.com/getsphericon/sphericon/internal/usecase/webhookendpointediting"
	"github.com/getsphericon/sphericon/internal/usecase/workspaceview"
)

// Shared is what the /site and /api handlers are both built from: each surface's Deps embeds it,
// and the container provides it once, so a module both surfaces call is added here, never to each.
type Shared struct {
	CustomerImport *customerimport.UseCase
	OrderHooks     *callbackinterpretation.OrderHooks
	Connections    *connections.Module
	// Limits reads the sends through each Connection over the last 24 hours, which a Connection shows beside its Provider limit (ADR 0327).
	Limits          *providerlimit.Module
	ProviderCatalog *providercatalog.Module
	AppURL          origin.Origin

	// Attention reads the current Needs attention report.
	Attention *needsattentionreport.UseCase
	// Clock is the Instance clock (app.Clock) the handlers read: on /site the session's expiry and a
	// Two-factor requirement's grace among others (ADR 0020). Required; tests inject one to move
	// past a session's lifetime or a grace period.
	Clock func() time.Time
	Bus   *events.Bus
	// Audit reads the Audit log (ADR 0022).
	Audit *auditlog.Log
	// Workspaces is the Workspace with its settings.
	Workspaces *workspaces.Module
	// WorkspaceView reads a Workspace as its members and its agents see it (a use case, ADR 0111):
	// its Holds come from the module the send path reads, so the same license gate applies (ADR 0009).
	WorkspaceView *workspaceview.UseCase
	// Revenues reads revenue from the Order Movements: the Control group report (ADR 0163).
	Revenues *orders.Revenues
	// SendingRules are the Workspace's Frequency caps and Sending windows (ADR 0134, ADR 0137).
	SendingRules *sendingrules.Module
	// ControlGroups is the Workspace's Control group as a setting (ADR 0163).
	ControlGroups  *eligibility.ControlGroups
	Contacts       *contacts.Module
	Erasure        *contacterasure.UseCase
	Segments       *segments.Module
	SegmentSaving  *segmentsaving.UseCase
	SegmentPreview *segmentpreview.UseCase
	SegmentUses    *segmentuses.UseCase
	// Topics are the subjects a person can leave as a whole (ADR 0276).
	Topics *topics.Module
	// TopicArchiving archives a Topic unless an Automation still sends under it (a use case, ADR 0276).
	TopicArchiving *topicarchiving.UseCase
	// TopicReading reads a Topic with the Automations that belong to it (a use case, ADR 0276).
	TopicReading *topicreading.UseCase
	Tags         *tags.Module
	TagDeletion  *tagdeletion.UseCase
	// TeamMembers lists the members and changes a Membership with the credentials and the Join link
	// that go with it (a use case, ADRs 0318 and 0325).
	TeamMembers *teammembers.UseCase
	// CustomFieldRetyping is the use case behind editing a Custom field (ADR 0102).
	CustomFieldRetyping *customfieldretyping.UseCase
	// Unsubscribe records an opt-out (a use case, ADR 0102).
	Unsubscribe *unsubscriberecording.UseCase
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
	// BrandKitSaving saves the Brand kit and makes its starter Templates (a use case, ADR 0102).
	BrandKitSaving *brandkitsaving.UseCase
	// TemplateEditing edits a Template, refused to an Agent connection without mcp:send once a
	// Transactional send used it (a use case, ADR 0132).
	TemplateEditing *templateediting.UseCase
	Webhooks        *webhookendpoints.Module
	// WebhookEditing creates and edits a Webhook endpoint (a use case, ADR 0187).
	WebhookEditing *webhookendpointediting.UseCase
	Outbound       *outboundmessages.Module

	// Integrations, SendingDomains and TrackingDomains are the Workspace's sending setup;
	// IntegrationDeletion and SendingDomainDeletion the use cases behind deleting an Integration or
	// a Sending domain (ADR 0102).
	Integrations        *integrations.Module
	IntegrationDeletion *integrationdeletion.UseCase
	// SenderAttention reads and writes senders and accounts with the setup attention the Workspace decides.
	SenderAttention       *senderattention.UseCase
	SendingDomains        *sendingdomains.Module
	SendingDomainDeletion *sendingdomaindeletion.UseCase
	TrackingDomains       *trackingdomains.Module
	// CapturedMessages is the store of what the Workspace's Test inbox kept.
	CapturedMessages *capturedmessages.Module
	Automations      *automations.Module
	Rules            *rules.Module
	Broadcasts       *broadcasts.Module
	// BroadcastViews answers a Broadcast with its figures: the summary both surfaces share (ADR 0210).
	BroadcastViews *broadcasts.Views
}
