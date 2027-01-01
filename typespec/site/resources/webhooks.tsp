using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;

namespace Sphericon;

/** Request body for updating a webhook from the frontend: the /api body without its `revision`, which a frontend write never names (ADR 0205) */
@takesTheRead(SiteWebhookEndpointResource)
model SiteUpdateWebhookInput {
  ...OmitProperties<UpdateWebhookInput, "revision">;
}

/** The outcome of one request, including a repeated or test delivery. */
model SiteWebhookAttempt {
  id: EntityId;
  deliveryId: string;
  eventType: string;

  /** `delivered` when the receiver answered 2xx, `failed` otherwise */
  outcome: WebhookAttemptOutcome;

  /** How the attempt was made */
  origin: WebhookAttemptOrigin;

  createdAt: Timestamp;
  httpStatus?: int32;
  errorKind?: WebhookErrorKind;
}

/** Webhook endpoint resource used by the site UI */
@resource("webhooks")
@segment("webhooks")
@parentResource(SiteWorkspaceResource)
model SiteWebhookEndpointResource {
  /** Unique identifier */
  @key("webhookId")
  id: EntityId;

  /** Destination URL events are POSTed to */
  url: string;

  /** HMAC signing secret (receivers verify the webhook-id, webhook-timestamp and webhook-signature headers, the Standard Webhooks scheme) */
  @secret
  secret: string;

  /** Event selections. An empty filter receives all ordinary live Workspace Events. Operational Events always require explicit selection. */
  eventTypes: WebhookEventSelection[];

  /** Whether the endpoint receives deliveries: true while it has no `disabledAt` */
  enabled: boolean;

  /** The API tokens whose changes the endpoint leaves out, by id: an Event a request with one of them publishes is not sent here, whatever the Event selections. What the app does later in answer, such as an Action of a Rule or a Step of an Automation, and what a background job finishes is sent. What the change does at once is part of it: an Enrollment that an opt-out ends is not sent. Empty when it leaves nothing out. A revoked token stays in the list until it is taken out. */
  excludedApiTokenIds: EntityId[];

  /** When the endpoint was turned off; absent while it is enabled */
  disabledAt?: Timestamp;

  /** Why the endpoint is off; present exactly when `disabledAt` is */
  disabledReason?: WebhookDisabledReason;

  /** Present while deliveries are failing; cleared by the next 2xx */
  failure?: WebhookFailure;

  /** Until when the receiver is paused: it answered a delivery with `429`, or `503` with `Retry-After`, so queued deliveries wait until then. `null` with no pause, or once the time has passed. Disabling and enabling the endpoint, or changing its URL, ends the pause */
  pausedUntil: Timestamp | null;

  /** The revision of the state this answer shows (ADR 0119): an update may carry it, and it is ignored (ADR 0205) */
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

/** A kept Webhook delivery sent again. */
@resource("redeliveries")
@segment("redeliveries")
@parentResource(SiteWebhookEndpointResource)
model SiteWebhookRedelivery {
  /** Unique identifier */
  @key("redeliveryId")
  id: EntityId;
}

/** Request body for redelivering a kept delivery from the frontend */
model SiteRedeliverWebhookInput {
  /** The delivery's `deliveryId`, as an attempt lists it. A delivery is kept for 30 days. */
  deliveryId: string;
}

/** What a Redelivery answers: the delivery that was queued to be sent again. */
model SiteWebhookRedeliveryResponse {
  /** The delivery's `webhook-id`, the one the receiver gets again */
  deliveryId: string;
}

/** A replacement of a Webhook endpoint's signing secret: the new secret signs at once and the previous one signs beside it for 24 hours. */
@resource("secret-rotations")
@segment("secret-rotations")
@parentResource(SiteWebhookEndpointResource)
model SiteWebhookSecretRotation {
  /** Unique identifier */
  @key("secretRotationId")
  id: EntityId;
}

/** A started secret rotation, with the endpoint as it stands under the new secret. */
model SiteWebhookSecretRotationResponse {
  /** When the rotation started */
  startedAt: Timestamp;

  /** Until when the previous secret keeps signing beside the new one */
  previousSecretExpiresAt: Timestamp;

  /** The endpoint under its new secret: its `secret` is the one to install */
  webhook: SiteWebhookEndpointResource;
}

/**
 * Webhook endpoints are managed by owners and admins only: the resource carries the
 * signing secret, so every operation, reads included, is refused to a member with 403.
 */
@tag("Site Webhooks")
interface SiteWebhooks
  extends WorkspaceCrud<
      SiteWebhookEndpointResource,
      CreateWebhookInput,
      SiteUpdateWebhookInput,
      #[Permission.webhooksManage],
      #[Permission.webhooksManage],
      #[Permission.webhooksManage],
      {
        /** Endpoint URL contains this text, ignoring case. */
        @query search?: string,
      }
    > {
  /** Send a sample event of the chosen type, signed as a real delivery, and return the receiver's answer. Owners and admins only. */
  @action("test")
  @autoRoute
  @requiresPermissions(#[Permission.webhooksManage])
  test(
    ...ResourceParameters<SiteWebhookEndpointResource>,
    @body body: TestWebhookInput,
  ): WebhookTestResult | SiteErrorResponse;
}

@tag("Site Webhooks")
namespace SiteWebhookAttempts {
  /** A Webhook endpoint's attempts of the last 30 days, newest first, a page at a time. Owners and admins only. */
  @list
  @get
  @requiresPermissions(#[Permission.webhooksManage])
  @action("attempts")
  @autoRoute
  op list(
    ...ResourceParameters<SiteWebhookEndpointResource>,
    ...PageQuery,

    /** Only the attempts with this outcome */
    @query outcome?: WebhookAttemptOutcome,
  ): Page<SiteWebhookAttempt> | SiteErrorResponse;
}

@tag("Site Webhooks")
namespace SiteWebhookRedeliveries {
  /** Send a kept delivery again, delivered or given up, with the same body and `webhook-id`. One attempt, with no retry schedule: it appears in the attempt list once made. A paused receiver (the endpoint's `pausedUntil`) delays it: it is sent when the pause ends, before the deliveries that wait, and one still held 72 hours after the request is given up, with the refusal as its attempt. A disabled endpoint answers 409 (`webhook_endpoint_disabled`); a delivery no longer kept answers 404. Owners and admins only. */
  @createsResource(SiteWebhookRedelivery)
  @post
  @autoRoute
  @requiresPermissions(#[Permission.webhooksManage])
  op create(
    ...ResourceCollectionParameters<SiteWebhookRedelivery>,
    @body body: SiteRedeliverWebhookInput,
  ):
    | {
        @statusCode statusCode: 202;
        @body body: SiteWebhookRedeliveryResponse;
      }
    | SiteErrorResponse;
}

@tag("Site Webhooks")
namespace SiteWebhookSecretRotations {
  /** Replace the signing secret: the new one signs at once and the previous one signs beside it for 24 hours. Refuses a rotation during an overlap with 409. Owners and admins only. */
  @createsResource(SiteWebhookSecretRotation)
  @post
  @autoRoute
  @requiresPermissions(#[Permission.webhooksManage])
  op create(...ResourceCollectionParameters<SiteWebhookSecretRotation>):
    | {
        @statusCode statusCode: 201;
        @body body: SiteWebhookSecretRotationResponse;
      }
    | SiteErrorResponse;
}

@@doc(SiteWebhooks.list, "List webhook endpoints. Owners and admins only.");
@@doc(
  SiteWebhooks.create,
  "Create a webhook endpoint. Owners and admins only. Selecting Suppression events also requires Suppression management permission."
);
@@doc(
  SiteWebhooks.get,
  "Get a webhook endpoint by ID. Owners and admins only."
);
@@doc(
  SiteWebhooks.update,
  "Update a webhook endpoint. Owners and admins only. Keeping or selecting Suppression events requires Suppression management permission."
);
@@doc(
  SiteWebhooks.delete,
  "Delete a webhook endpoint. Owners and admins only."
);
