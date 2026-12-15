package orchestrationevents

import "time"

// The changes of a Workspace's members, standing and configuration that its people are told of.
// Each belongs to its Workspace, and none is Projected: no Event row, no automation trigger, no
// webhook. Each is published in the transaction of the change it reports, so it exists iff the
// change commits.
const (
	// NameWebhookEndpointDisabled: the delivery turned a Webhook endpoint off (ADR 0039).
	NameWebhookEndpointDisabled = "webhook_endpoint.disabled"
)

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
