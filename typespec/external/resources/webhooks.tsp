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

/** A page of the Workspace's Webhook endpoints. Newest first with the id as the tiebreaker (ADR 0222); it counts no total: follow `nextCursor` until it is null. */
@example(#{ items: #[ExampleWebhook], nextCursor: null })
model WebhookList is CursorPage<WebhookResource>;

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
      WebhookList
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
