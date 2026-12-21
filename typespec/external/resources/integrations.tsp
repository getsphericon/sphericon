using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;
using TypeSpec.OpenAPI;

namespace Sphericon;

// --- Output config (secrets redacted; never echo passwords/keys) ---

// The input config (carries secrets; write-only) is external/transport/integrations.tsp.

// --- Resource + request bodies ---

/** A Sending integration. Provider authorization for a connected sender is managed on its Connection. */
@resource("integrations")
@segment("integrations")
@example(integrationExample)
model IntegrationResource {
  /** Unique identifier */
  @key("integrationId")
  id: EntityId;

  /** Human-readable label */
  @untrusted
  name: string;

  /** Delivery channel */
  channel: IntegrationChannel;

  /** Concrete provider */
  provider: string;

  /** Whether this integration may be used for sending */
  enabled: boolean;

  /** Whether this is the default provider for its channel */
  isDefault: boolean;

  /** Why the Connection this sender sends through holds it (ADR 0327): `provider_stopped` or `provider_refused`, the Connection's standing, which holds every sender through it; or `no_connection` for a sender of a Provider that is not a Built-in provider and has no Connection (ADR 0327); null when nothing holds it. */
  connectionHold: HoldReason | null;

  /** Provider config (secrets redacted) */
  config: IntegrationConfig;

  /** What is wrong with this sender's settings, by code and property; the caller words it. Empty when nothing is. */
  warnings: SenderWarning[];

  /** The Inbound adapter this Integration's provider callbacks are read with, with its settings (secrets are never returned); null when it names none */
  inbound: InboundResource | null;

  /** The names of the Inbound adapters this Integration's provider lets a caller choose among, as its Provider's manifest lists them: empty where its adapter is fixed by the Provider or it takes none (the Test inbox) */
  inboundAdapters: string[];

  /** Where the provider posts this Integration's callbacks: paste it into the provider. The key in it is an address, not the authentication (the adapter's signature or secret is) */
  hookUrl: string;

  /** When the integration was deleted (discarded); null while it is kept. A deleted integration is no longer listed, is read-only and cannot be restored, but stays readable by id for the history that names it; it is never the default, takes no new work, and its hook still reads the provider's callbacks. */
  discardedAt: Timestamp | null;

  /** The revision of the state this answer shows (ADR 0119, 0222), which is also the answer's `ETag`: an update names it in `If-Match`. A provider's reading of the integration (its quota, standing and refusal) does not move it */
  revision: Revision;

  /** Creation timestamp */
  createdAt: Timestamp;

  /** Last update timestamp */
  updatedAt: Timestamp;
}

/** A page of the Workspace's Integrations, ascending by id, with the exact totals (ADR 0342) */
@example(#{ items: #[integrationExample], totalItems: 1, totalPages: 1 })
model IntegrationPage is NumberedPage<IntegrationResource>;

/** A replacement of an Integration's hook key: the new key takes over at once and the previous hook URL keeps accepting callbacks for 24 hours (ADR 0344). */
@resource("key-rotations")
@segment("key-rotations")
@parentResource(IntegrationResource)
model IntegrationKeyRotationResource {
  /** Unique identifier */
  @key("keyRotationId")
  id: EntityId;
}

/** A started Key rotation, with the Integration as it stands under the new key */
@example(#{
  startedAt: "2026-12-10T09:00:00Z",
  previousKeyExpiresAt: "2026-12-11T09:00:00Z",
  integration: integrationExample,
})
model IntegrationKeyRotation {
  /** When the rotation started */
  startedAt: Timestamp;

  /** Until when the previous hook URL keeps accepting callbacks */
  previousKeyExpiresAt: Timestamp;

  /** The Integration under its new key: its `hookUrl` is the one to paste into the provider */
  integration: IntegrationResource;
}

/** The answer of a Key rotation: `201` with the rotation. It names no address: a rotation is not read afterwards. */
model IntegrationKeyRotationCreated {
  @statusCode statusCode: 201;
  ...ApiResponseHeaders;
  ...IdempotentReplayHeader;
  @body body: IntegrationKeyRotation;
}

/**
 * A deleted integration is discarded, not removed physically (ADR 0049): its sent mail keeps the
 * channel it went through. Its delete answers 409 while live work uses it.
 */
@tag("Integrations")
interface Integrations
  extends ExternalCrudConditional<
      IntegrationResource,
      CreateIntegrationInput,
      UpdateIntegrationInput,
      ApiTokenScope.integrationsRead,
      ApiTokenScope.integrationsWrite,
      ApiTokenScope.integrationsWrite,
      {},
<<<<<<< HEAD
      IntegrationPage,
      NumberedQuery
    > {}
||||||| parent of 79fe80d (refactor: remove the cursor form from lists (ADR 0342))
      IntegrationPage,
      NumberedQuery
    > {
  /** Replace the Integration's hook key: the old hook URL stops working at once and the new one must be pasted into the provider; a hook URL registered at the Provider follows it (the Provider's refusal is a 400); a deleted integration answers 404. Needs a person: hidden from MCP. */
  @action("regenerate-key")
  @autoRoute
  @requiresScopes(#[ApiTokenScope.integrationsWrite])
  @effect(Effect.change)
  regenerateKey(
    ...IdempotencyKeyHeader,
    ...ResourceParameters<IntegrationResource>,
  ): ETagged<IntegrationResource> | ApiProblem;
}
=======
      IntegrationPage
    > {
  /** Replace the Integration's hook key: the old hook URL stops working at once and the new one must be pasted into the provider; a hook URL registered at the Provider follows it (the Provider's refusal is a 400); a deleted integration answers 404. Needs a person: hidden from MCP. */
  @action("regenerate-key")
  @autoRoute
  @requiresScopes(#[ApiTokenScope.integrationsWrite])
  @effect(Effect.change)
  regenerateKey(
    ...IdempotencyKeyHeader,
    ...ResourceParameters<IntegrationResource>,
  ): ETagged<IntegrationResource> | ApiProblem;
}
>>>>>>> 79fe80d (refactor: remove the cursor form from lists (ADR 0342))

@@doc(Integrations.list, "List integrations, a page at a time");
@@doc(Integrations.create, "Create an integration");
@@doc(Integrations.get, "Get an integration by ID, deleted or not");
@@doc(
  Integrations.update,
  "Update an integration; a deleted one is read-only and answers 404"
);
@@doc(
  Integrations.delete,
  "Delete an integration for good: it leaves the list, gives up the default and is never restored; what it sent keeps its history. Refused with 409 while a scheduled or sending broadcast, or an active email automation through the default, uses it (`usedBy` names them). A hook URL registered at the Provider is released, best effort."
);

@tag("Integrations")
namespace IntegrationKeyRotations {
  /** Replace the Integration's hook key. The new key takes over at once; the previous hook URL keeps accepting callbacks for 24 hours, so the new one can be pasted into the provider meanwhile. A hook URL registered at the Provider follows the new key at once (the Provider's refusal is a 400). A rotation during an overlap is refused with 409, whose body names when that rotation started and until when its previous key works; a deleted integration answers 404. Needs a person: hidden from MCP. */
  @createsResource(IntegrationKeyRotationResource)
  @post
  @autoRoute
  @requiresScopes(#[ApiTokenScope.integrationsWrite])
  @effect(Effect.change)
  op create(
    ...ResourceCollectionParameters<IntegrationKeyRotationResource>,
    ...IdempotencyKeyHeader,
  ): IntegrationKeyRotationCreated | ApiProblem;
}

/** A Sending integration using a shared SMTP Connection. */
const integrationExample: IntegrationResource = #{
  id: "int_01HZXC1D2E3F4G5H6J7K8M9N0P",
  name: "Primary SMTP",
  channel: IntegrationChannel.email,
  provider: "generic",
  enabled: true,
  isDefault: true,
  connectionHold: null,
  config: #{
    kind: "generic",
    providerId: "example-mail",
    connectionId: "con_01HZXC1D2E3F4G5H6J7K8M9N0P",
    channel: IntegrationChannel.email,
    values: #{ from: "hello@example.com", fromName: "Example" },
    address: "hello@example.com",
  },
  warnings: #[],
  inbound: null,
  inboundAdapters: #[],
  hookUrl: "https://app.example.com/hooks/int_01HZXC1D2E3F4G5H6J7K8M9N0P/k3Yx9TqLw2",
  discardedAt: null,
  revision: 1,
  createdAt: "2026-03-14T09:30:00Z",
  updatedAt: "2026-03-14T09:30:00Z",
};
