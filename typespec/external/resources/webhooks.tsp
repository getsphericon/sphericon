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
  /** Replace the endpoint's signing secret. The new secret signs at once and is shown once in the answer; the previous one signs beside it for 24 hours, the two signatures in one `webhook-signature` header, so a receiver verifies with either while it is redeployed. A rotation during an overlap is refused with 409, whose body names when that rotation started and until when its previous secret signs. Needs a person: hidden from MCP. Needs the webhooks:regenerate scope. */
  @createsResource(WebhookSecretRotationResource)
  @post
  @autoRoute
  @requiresScopes(#[ApiTokenScope.webhooksRegenerate])
  @effect(Effect.change)
  op create(
    ...ResourceCollectionParameters<WebhookSecretRotationResource>,
    ...IdempotencyKeyHeader,
  ): WebhookSecretRotationCreated | ApiProblem;
}

@@doc(
  Webhooks.create,
  "Create a webhook endpoint. Selecting Suppression events also requires suppressions:write."
);
@@doc(
  Webhooks.update,
  "Update a webhook endpoint. Keeping or selecting Suppression events also requires suppressions:write."
);
