// The Webhook endpoint models /ui and /api show and take the same way.

namespace Sphericon;

/** Operational Events available by explicit subscription. */
enum WebhookOperationalAction {
  auditEntry: "audit.entry",
  attentionOpened: "needs_attention.opened",
  attentionResolved: "needs_attention.resolved",
  suppressionAdded: "suppression.added",
  suppressionLifted: "suppression.lifted",
}

model InstanceActivityWebhookSelection {
  kind: "instanceActivity";
  action: InstanceActivityAction;
}

model OperationalWebhookSelection {
  kind: "operational";
  action: WebhookOperationalAction;
}

/** An ordinary System or customer Event, or a named operational Event. */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union WebhookEventSelection {
  system: SystemEventSelection,
  customer: CustomerEventSelection,
  instanceActivity: InstanceActivityWebhookSelection,
  operational: OperationalWebhookSelection,
}

model SystemWebhookSelectionInput is SystemEventSelection;
model CustomerWebhookSelectionInput is CustomerEventSelection;
model InstanceActivityWebhookSelectionInput is InstanceActivityWebhookSelection;
model OperationalWebhookSelectionInput is OperationalWebhookSelection;

@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union WebhookEventSelectionInput {
  system: SystemWebhookSelectionInput,
  customer: CustomerWebhookSelectionInput,
  instanceActivity: InstanceActivityWebhookSelectionInput,
  operational: OperationalWebhookSelectionInput,
}

/** Request body for creating a webhook endpoint */
@example(#{
  url: "https://example.com/hooks/sphericon",
  eventTypes: #[#{ kind: "system", action: SystemEventAction.contactCreated }],
  enabled: true,
})
model CreateWebhookInput {
  /** Destination URL (absolute http or https) */
  url: string;

  /** Event selections. An empty filter receives all ordinary live Workspace Events. Operational Events always require explicit selection. */
  eventTypes?: WebhookEventSelectionInput[];

  /** Whether the endpoint receives deliveries (default true) */
  enabled?: boolean;

  /** The API tokens whose changes the endpoint leaves out, by id: an Event a request with one of them publishes is not sent here, whatever the Event selections. What the app does later in answer, such as an Action of a Rule or a Step of an Automation, and what a background job finishes is sent. What the change does at once is part of it: an Enrollment that an opt-out ends is not sent. Empty by default, which leaves nothing out. Each is an API token of this Workspace that is not revoked: not a Personal token, an Agent connection or an Organization token. */
  excludedApiTokenIds?: EntityId[];
}

/** Request body for updating a webhook endpoint */
@example(#{ enabled: false })
model UpdateWebhookInput {
  /** Destination URL (absolute http or https) */
  url?: string;

  /** Event selections. An empty filter receives all ordinary live Workspace Events. Operational Events always require explicit selection. */
  eventTypes?: WebhookEventSelectionInput[];

  /** Whether the endpoint receives deliveries. Those queued before it is turned off wait, and go out once it is turned on, the oldest first, unless they are more than 72 hours old. Events that happen while it is off are not sent later. */
  enabled?: boolean;

  /** The API tokens whose changes the endpoint leaves out, by id: an Event a request with one of them publishes is not sent here, whatever the Event selections. What the app does later in answer, such as an Action of a Rule or a Step of an Automation, and what a background job finishes is sent. What the change does at once is part of it: an Enrollment that an opt-out ends is not sent. The list replaces the current one, and an empty list leaves nothing out. A token added is an API token of this Workspace that is not revoked: not a Personal token, an Agent connection or an Organization token. A revoked one already in the list may stay. */
  excludedApiTokenIds?: EntityId[];
}

/** Request body for sending a sample event to a webhook endpoint */
@example(#{
  eventType: #{ kind: "system", action: SystemEventAction.emailComplained },
})
model TestWebhookInput {
  /** The Event to sample. Select one Channel when narrowing a System sample. */
  eventType: WebhookEventSelectionInput;
}

/** Why a request to a third party failed, whatever it was made for. */
enum CallFailureKind {
  timeout: "timeout",
  blocked_address: "blocked_address",
  http_status: "http_status",
  dns: "dns",
  connection_refused: "connection_refused",
  connection_reset: "connection_reset",
  tls: "tls",
  protocol: "protocol",
  network: "network",
}

/**
 * Why a delivery to a webhook endpoint failed. A closed set: `timeout` (no answer in
 * time), `blocked_address` (the URL names an address this instance does not permit),
 * `http_status` (a non-2xx answer, see `status`), `dns` (the host name did not resolve),
 * `connection_refused` (nothing accepts connections on the port), `connection_reset` (the
 * connection was reset or closed before an answer), `tls` (the handshake failed or the
 * certificate was not accepted), `protocol` (the answer is not HTTP), `network` (any
 * other transport failure) and `expired` (no request was made: the delivery had waited for
 * 72 hours, for example while its endpoint was disabled, and was given up; it can be
 * redelivered).
 */
enum WebhookErrorKind {
  ...CallFailureKind,
  expired: "expired",
}

/**
 * Why an endpoint is off. A closed set: `owner` (a member turned it off), `gone` (the
 * receiver answered 410 Gone) and `persistent_failure` (deliveries failed for longer
 * than the window). Absent while the endpoint is enabled.
 */
enum WebhookDisabledReason {
  owner: "owner",
  gone: "gone",
  persistent_failure: "persistent_failure",
}

/** The failure state of an endpoint that is currently failing; absent while it is healthy. */
model WebhookFailure {
  /** Deliveries that failed in a row */
  consecutiveFailures: int32;

  /** When the current run of failures began */
  since: Timestamp;

  /** When the latest delivery failed */
  lastFailureAt: Timestamp;

  /** Kind of the latest failure */
  kind: WebhookErrorKind;

  /** HTTP status of the latest failure; present only for kind `http_status` */
  status?: int32;
}

/** What the receiver answered to a test delivery. The endpoint's failure state is not touched. */
@example(#{ delivered: true, status: 200 })
model WebhookTestResult {
  /** Whether the receiver answered 2xx */
  delivered: boolean;

  /** HTTP status the receiver answered, when it answered */
  status?: int32;

  /** Why the delivery failed; absent when delivered */
  kind?: WebhookErrorKind;
}

/** Whether an attempt reached the receiver's 2xx answer. A response's enum is open (the `outcome` filter takes the two named). */
enum WebhookAttemptOutcome {
  delivered,
  failed,
}

/** How an attempt was made: `schedule` (the delivery's own attempt or a retry of it), `redelivery` (a kept delivery sent again on request) or `test` (a sample event sent on request). */
enum WebhookAttemptOrigin {
  schedule,
  redelivery,
  test,
}
