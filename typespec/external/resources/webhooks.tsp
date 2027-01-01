using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;

namespace Sphericon;

const ExampleWebhook: WebhookResource = #{
  id: "7201",
  url: "https://example.com/hooks/sphericon",
  eventTypes: #[#{ kind: "system", action: SystemEventAction.contactCreated }],
  enabled: true,
  excludedApiTokenIds: #[],
  pausedUntil: null,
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

  /** The API tokens whose changes the endpoint leaves out, by id: an Event a request with one of them publishes is not sent here, whatever the Event selections. What the app does later in answer, such as an Action of a Rule or a Step of an Automation, and what a background job finishes is sent. What the change does at once is part of it: an Enrollment that an opt-out ends is not sent. Empty when it leaves nothing out. A revoked token stays in the list until it is taken out. */
  excludedApiTokenIds: EntityId[];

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

  /** Until when the receiver is paused: it answered a delivery with `429`, or `503` with `Retry-After`, so queued deliveries wait until then. `null` with no pause, or once the time has passed. Disabling and enabling the endpoint, or changing its URL, ends the pause */
  pausedUntil: Timestamp | null;

  /** The revision of the state this answer shows (ADR 0119, 0222), which is also the answer's `ETag`: an update names it in `If-Match` */
  revision: Revision;

  /** Creation timestamp */
  createdAt: Timestamp;

  /** Last update timestamp */
  updatedAt: Timestamp;

  /** How many deliveries wait: those that have not had their turn, and those a disabled endpoint
   * keeps. A retry after a failure is not counted. Set where the endpoint is answered on its own,
   * absent in a list (ADR 0418) */
  waitingDeliveries?: int32;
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
  @untrusted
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
  @summary("List a Webhook endpoint's attempts")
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
  @summary("Read a Webhook attempt")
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
      "a Webhook endpoint",
      "Webhook endpoints",
      CreateWebhookInput,
      UpdateWebhookInput,
      ApiTokenScope.webhooksRead,
      ApiTokenScope.webhooksWrite,
      ApiTokenScope.webhooksWrite,
      {},
      WebhookPage
    > {
  /** Send a sample event of the chosen type, signed as a real delivery, and return the receiver's answer. Does not change the endpoint's failure state. Needs the webhooks:test scope; a sample of a Suppression event also suppressions:write, and one of `audit.entry` audit:read. */
  @summary("Send a test Webhook delivery")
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

/** A replacement of a Webhook endpoint's signing secret: the new secret signs at once and the previous one signs beside it for 24 hours. */
@resource("secret-rotations")
@segment("secret-rotations")
@parentResource(WebhookResource)
model WebhookSecretRotationResource {
  /** Unique identifier */
  @key("secretRotationId")
  id: EntityId;
}

/** A started secret rotation. The new secret is shown here once. */
@example(#{
  startedAt: "2026-12-10T09:00:00Z",
  previousSecretExpiresAt: "2026-12-11T09:00:00Z",
  secret: "whsec_MfKQ9r8GKYqrTwjUPD8ILPZIo2LaLaSw",
})
model WebhookSecretRotation {
  /** When the rotation started */
  startedAt: Timestamp;

  /** Until when the previous secret keeps signing beside the new one */
  previousSecretExpiresAt: Timestamp;

  /** The new signing secret. It is shown once: no read returns it afterwards. */
  @secret
  secret: string;
}

/** The answer of a secret rotation: `201` with the rotation. It names no address: a rotation is not read afterwards. */
model WebhookSecretRotationCreated {
  @statusCode statusCode: 201;
  ...ApiResponseHeaders;
  ...IdempotentReplayHeader;
  @body body: WebhookSecretRotation;
}

@tag("Webhooks")
namespace WebhookSecretRotations {
  /** Replace the endpoint's signing secret. The new secret signs at once and is shown once in the answer; the previous one signs beside it for 24 hours, the two signatures in one `webhook-signature` header, so a receiver verifies with either while it is redeployed. A rotation during an overlap is refused with 409, whose body names when that rotation started and until when its previous secret signs. Needs a person: hidden from MCP. Needs the webhooks:rotate scope. */
  @summary("Rotate a Webhook endpoint's signing secret")
  @createsResource(WebhookSecretRotationResource)
  @post
  @autoRoute
  @requiresScopes(#[ApiTokenScope.webhooksRotate])
  @effect(Effect.change)
  op create(
    ...ResourceCollectionParameters<WebhookSecretRotationResource>,
    ...IdempotencyKeyHeader,
  ): WebhookSecretRotationCreated | ApiProblem;
}

/** A kept Webhook delivery sent again. */
@resource("redeliveries")
@segment("redeliveries")
@parentResource(WebhookResource)
model WebhookRedeliveryResource {
  /** Unique identifier */
  @key("redeliveryId")
  id: EntityId;
}

/** Request body for redelivering a kept delivery */
@example(#{ deliveryId: "evt_01hzxc1d2e3f4g5h6j7k8m9n0p" })
model RedeliverWebhookInput {
  /** The delivery's `webhook-id`, as an attempt lists it as `deliveryId`. A delivery is kept for 30 days. */
  deliveryId: string;
}

/** What a Redelivery answers: the delivery that was queued to be sent again. */
@example(#{ deliveryId: "evt_01hzxc1d2e3f4g5h6j7k8m9n0p" })
model WebhookRedelivery {
  /** The delivery's `webhook-id`, the one the receiver gets again */
  deliveryId: string;
}

/** The answer of a Redelivery: `202` with the delivery queued. Its attempt shows in the attempt list, with origin `redelivery`. */
model WebhookRedeliveryAccepted {
  @statusCode statusCode: 202;
  ...ApiResponseHeaders;
  ...IdempotentReplayHeader;
  @body body: WebhookRedelivery;
}

@tag("Webhooks")
namespace WebhookRedeliveries {
  /** Send a kept delivery again, delivered or given up, with the same body and `webhook-id`, so a receiver that already has it drops it, signed at the time of sending. It is one attempt: no retry schedule, and a failure does not count toward disabling the endpoint. Answers `202`; the attempt appears in the attempt list with origin `redelivery`. A paused receiver (the endpoint's `pausedUntil`) delays it: it is sent when the pause ends, before the deliveries that wait, and one still held 72 hours after the request is given up, with the refusal as its attempt. A disabled endpoint answers `409` (`webhook_endpoint_disabled`); a delivery no longer kept, aged out after 30 days or erased with its Contact, answers `404`. Needs the webhooks:write scope. */
  @summary("Send a Webhook delivery again")
  @createsResource(WebhookRedeliveryResource)
  @post
  @autoRoute
  @requiresScopes(#[ApiTokenScope.webhooksWrite])
  @effect(Effect.change)
  op create(
    ...ResourceCollectionParameters<WebhookRedeliveryResource>,
    ...IdempotencyKeyHeader,
    @body body: RedeliverWebhookInput,
  ): WebhookRedeliveryAccepted | ApiProblem;
}

@@doc(
  Webhooks.create,
  "Create a webhook endpoint. Selecting Suppression events also requires suppressions:write, and selecting `audit.entry` audit:read."
);
@@doc(
  Webhooks.update,
  "Update a webhook endpoint. Keeping or selecting Suppression events also requires suppressions:write, and `audit.entry` audit:read."
);
