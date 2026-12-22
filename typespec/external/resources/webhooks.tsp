using TypeSpec.Http;
using TypeSpec.OpenAPI;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;

namespace Sphericon;

const ExampleWebhook: WebhookResource = #{
  id: "7201",
  url: "https://example.com/hooks/sphericon",
  eventTypes: #[#{ kind: "system", action: SystemEventAction.contactCreated }],
  enabled: true,
  apiVersion: "2026-12-10",
  revision: 1,
  createdAt: "2026-03-01T10:00:00Z",
  updatedAt: "2026-03-01T10:00:00Z",
};

/**
 * Outbound webhook endpoint. The HMAC signing secret is deliberately absent:
 * it is never returned through the external API (view it in the app).
 */
@example(ExampleWebhook)
@resource("webhooks")
@segment("webhooks")
model WebhookResource {
  /** Unique identifier */
  @key("webhookId")
  id: EntityId;

  /** Destination URL events are POSTed to */
  url: string;

  /** Event selections. An empty filter receives all ordinary live Workspace Events. Operational Events always require explicit selection. */
  eventTypes: WebhookEventSelection[];

  /** Whether the endpoint receives deliveries: true while it has no `disabledAt` */
  enabled: boolean;

  /** The version of the API the endpoint was created at and pins (ADR 0222). Each delivery names it in
   * its `Sphericon-Version` header. Only one version exists, so the payload does not depend on it yet:
   * once a second version exists, the payload is shaped by it */
  apiVersion: PinnedApiVersion;

  /** When the endpoint was turned off; absent while it is enabled */
  disabledAt?: Timestamp;

  /** Why the endpoint is off; present exactly when `disabledAt` is */
  disabledReason?: WebhookDisabledReason;

  /** Present while deliveries are failing; cleared by the next 2xx */
  failure?: WebhookFailure;

  /** The revision of the state this answer shows (ADR 0119, 0222), which is also the answer's `ETag`: an update names it in `If-Match` */
  revision: Revision;

  /** Creation timestamp */
  createdAt: Timestamp;

  /** Last update timestamp */
  updatedAt: Timestamp;
}

/** A page of the Workspace's Webhook endpoints, ascending by id, with the exact totals (ADR 0342) */
@example(#{ items: #[ExampleWebhook], totalItems: 1, totalPages: 1 })
model WebhookPage is NumberedPage<WebhookResource>;

const ExampleWebhookAttempt: WebhookAttemptResource = #{
  id: "9101",
  webhookId: "7201",
  deliveryId: "evt_01hzxc1d2e3f4g5h6j7k8m9n0p",
  eventType: "contact.created",
  outcome: WebhookAttemptOutcome.failed,
  status: 503,
  kind: WebhookErrorKind.http_status,
  origin: WebhookAttemptOrigin.schedule,
  createdAt: "2026-03-14T09:30:00Z",
};

/** One request the app made to a Webhook endpoint, kept for 30 days (ADR 0345). */
@example(ExampleWebhookAttempt)
@resource("webhook-attempts")
@segment("webhook-attempts")
model WebhookAttemptResource {
  /** Unique identifier */
  @key("webhookAttemptId")
  id: EntityId;

  /** The Webhook endpoint the request was made to */
  webhookId: EntityId;

  /** The delivery's `webhook-id`, shared by every attempt at the same delivery */
  deliveryId: string;

  /** The type of the event the request carried */
  eventType: string;

  /** `delivered` when the receiver answered 2xx, `failed` otherwise */
  outcome: WebhookAttemptOutcome;

  /** The HTTP status the receiver answered, when it answered */
  status?: int32;

  /** Why the request failed; absent when it was delivered */
  kind?: WebhookErrorKind;

  /** How the attempt was made */
  origin: WebhookAttemptOrigin;

  /** When the request was made */
  createdAt: Timestamp;
}

/** A page of a Webhook endpoint's attempts, newest first, with the exact totals of the list as filtered (ADR 0342) */
@example(#{ items: #[ExampleWebhookAttempt], totalItems: 1, totalPages: 1 })
model WebhookAttemptPage is NumberedPage<WebhookAttemptResource>;

/** The attempts the app made to Webhook endpoints, kept 30 days (ADR 0345). Needs the webhooks:read scope. */
@tag("Webhook attempts")
interface WebhookAttempts {
  /** List a Webhook endpoint's attempts, newest first, a page at a time, with the exact totals. */
  @list
  @get
  // The list is nested under its endpoint, while an attempt is read at its own flat address.
  @route("/webhooks/{webhookId}/attempts")
  @requiresScopes(#[ApiTokenScope.webhooksRead])
  list(
    /** The Webhook endpoint the attempts were made to */
    @path webhookId: EntityId,

    /** Only the attempts with this outcome */
    @query outcome?: WebhookAttemptOutcome,

    ...NumberedQuery,
  ): RateLimited<WebhookAttemptPage> | ApiProblem;

  /** Read one attempt. */
  @readsResource(WebhookAttemptResource)
  @get
  @autoRoute
  @requiresScopes(#[ApiTokenScope.webhooksRead])
  get(...ResourceParameters<WebhookAttemptResource>):
    | RateLimited<WebhookAttemptResource>
    | ApiProblem;
}

@tag("Webhooks")
interface Webhooks
  extends ExternalCrudConditional<
      WebhookResource,
      CreateWebhookInput,
      UpdateWebhookInput,
      ApiTokenScope.webhooksRead,
      ApiTokenScope.webhooksWrite,
      ApiTokenScope.webhooksWrite,
      {},
      WebhookPage
    > {
  /** Replace the endpoint's signing secret; the old one stops verifying at once. The new secret is never returned here: read it in the app. Needs the webhooks:regenerate scope. */
  @action("regenerate-secret")
  @autoRoute
  @requiresScopes(#[ApiTokenScope.webhooksRegenerate])
  @effect(Effect.change)
  regenerateSecret(
    ...IdempotencyKeyHeader,
    ...ResourceParameters<WebhookResource>,
  ): ETagged<WebhookResource> | ApiProblem;

  /** Send a sample event of the chosen type, signed as a real delivery, and return the receiver's answer. Does not change the endpoint's failure state. Needs the webhooks:test scope. */
  @action("test-deliveries")
  @autoRoute
  @requiresScopes(#[ApiTokenScope.webhooksTest])
  @effect(Effect.create)
  createTestDelivery(
    ...IdempotencyKeyHeader,
    ...ResourceParameters<WebhookResource>,
    @body body: TestWebhookInput,
  ): RateLimited<WebhookTestResult> | ApiProblem;
}

@@doc(
  Webhooks.create,
  "Create a webhook endpoint. Selecting Suppression events also requires suppressions:write."
);
@@doc(
  Webhooks.update,
  "Update a webhook endpoint. Keeping or selecting Suppression events also requires suppressions:write."
);
