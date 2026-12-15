package events

import "time"

// The changes of a Workspace's members, standing and configuration that its people are told of.
// Each belongs to its Workspace, and none is Projected: no Event row, no automation trigger, no
// webhook. Each is published in the transaction of the change it reports, so it exists iff the
// change commits.
const (
	// NameWorkspaceAbuseWarned: the abuse detector warned the Workspace of a breach (ADR 0026).
	NameWorkspaceAbuseWarned = "workspace.abuse_warned"
	// NameSendingDomainVerificationLost: a check found that a verified Sending domain lost its
	// DKIM verification (ADR 0046).
	NameSendingDomainVerificationLost = "sending_domain.verification_lost"
	// NameTrackingDomainReplaced: a replacement Tracking host took over from the current one
	// (ADR 0071).
	NameTrackingDomainReplaced = "tracking_domain.replaced"
	// NameTrackingDomainRemoved: a retired Tracking host no longer reaches the edge and was
	// removed (ADR 0071).
	NameTrackingDomainRemoved = "tracking_domain.removed"
	// NameWebhookEndpointDisabled: the delivery turned a Webhook endpoint off (ADR 0039).
	NameWebhookEndpointDisabled = "webhook_endpoint.disabled"
)

// AbuseWarned is the abuse detector's warning of a breach on the Workspace's sending domain
// Domain, worded by the detector as it found it: the breached rate's name (Metric), its value and
// its limit as percentages, and the counts behind the rate.
type AbuseWarned struct {
	WorkspaceID int64  `json:"workspaceId"`
	Domain      string `json:"domain"`
	Metric      string `json:"metric"`
	Rate        string `json:"rate"`
	Limit       string `json:"limit"`
	Count       int64  `json:"count"`
	Total       int64  `json:"total"`
}

func (*AbuseWarned) EventName() string  { return NameWorkspaceAbuseWarned }
func (*AbuseWarned) EventVersion() int  { return 1 }
func (e *AbuseWarned) Workspace() int64 { return e.WorkspaceID }

// SendingDomainVerificationLost is the Sending domain Domain of the Workspace no longer
// verified; Record is the DKIM record that verifies it again.
type SendingDomainVerificationLost struct {
	WorkspaceID     int64  `json:"workspaceId"`
	SendingDomainID int64  `json:"sendingDomainId"`
	Domain          string `json:"domain"`
	Record          string `json:"record"`
}

func (*SendingDomainVerificationLost) EventName() string  { return NameSendingDomainVerificationLost }
func (*SendingDomainVerificationLost) EventVersion() int  { return 1 }
func (e *SendingDomainVerificationLost) Workspace() int64 { return e.WorkspaceID }

// TrackingDomainReplaced is the Tracking host Host serving in place of Old, which is retired.
type TrackingDomainReplaced struct {
	WorkspaceID      int64  `json:"workspaceId"`
	TrackingDomainID int64  `json:"trackingDomainId"`
	Host             string `json:"host"`
	Old              string `json:"old"`
}

func (*TrackingDomainReplaced) EventName() string  { return NameTrackingDomainReplaced }
func (*TrackingDomainReplaced) EventVersion() int  { return 1 }
func (e *TrackingDomainReplaced) Workspace() int64 { return e.WorkspaceID }

// TrackingDomainRemoved is the retired Tracking host Host removed once its CNAME no longer reaches
// the edge.
type TrackingDomainRemoved struct {
	WorkspaceID      int64  `json:"workspaceId"`
	TrackingDomainID int64  `json:"trackingDomainId"`
	Host             string `json:"host"`
}

func (*TrackingDomainRemoved) EventName() string  { return NameTrackingDomainRemoved }
func (*TrackingDomainRemoved) EventVersion() int  { return 1 }
func (e *TrackingDomainRemoved) Workspace() int64 { return e.WorkspaceID }

// WebhookDisabledReason is why the delivery turned a Webhook endpoint off (ADR 0039). An Owner
// turning one off publishes nothing.
type WebhookDisabledReason string

const (
	// WebhookDisabledGone: the receiver answered 410 Gone.
	WebhookDisabledGone WebhookDisabledReason = "gone"
	// WebhookDisabledPersistentFailure: deliveries kept failing, at least Failures in a row over
	// more than Window.
	WebhookDisabledPersistentFailure WebhookDisabledReason = "persistent_failure"
)

// WebhookEndpointDisabled is the Webhook endpoint EndpointID turned off by the delivery, for
// Reason. Origin is the scheme and host of its URL: the path and the query may carry a secret, so
// they are never carried. Failures and Window are the run of failures that disables an endpoint
// (at least Failures in a row over more than Window), as they were when this one was disabled, so
// a threshold changed since words an old disable as it happened. Version 1 carried neither: one
// still queued decodes with both zero, and Measured says so.
type WebhookEndpointDisabled struct {
	WorkspaceID int64                 `json:"workspaceId"`
	EndpointID  int64                 `json:"endpointId"`
	Origin      string                `json:"origin"`
	Reason      WebhookDisabledReason `json:"reason"`
	Failures    int                   `json:"failures,omitempty"`
	Window      time.Duration         `json:"window,omitempty"`
}

func (*WebhookEndpointDisabled) EventName() string  { return NameWebhookEndpointDisabled }
func (*WebhookEndpointDisabled) EventVersion() int  { return 2 }
func (e *WebhookEndpointDisabled) Workspace() int64 { return e.WorkspaceID }

// Measured reports whether the event carries the run of failures that disabled the endpoint: a
// version 1 event carries none. The delivery never disables on a run of no failures.
func (e *WebhookEndpointDisabled) Measured() bool { return e.Failures > 0 && e.Window > 0 }
