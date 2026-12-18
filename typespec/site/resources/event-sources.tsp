using TypeSpec.Http;
using TypeSpec.OpenAPI;

namespace Sphericon;

/** One named input of a Workspace's Event source. Its Key is only shown on issuance. Inputs for a platform share the same Visitors. */
model SiteEventSourceResource {
  /** Unique identifier */
  id: EntityId;

  /** The platform it receives from */
  platform: EventSourcePlatform;

  /** Stable identifier of the input */
  inputId: EntityId;

  /** Name of the input */
  inputName: string;

  /** Public prefix of the Key it holds; null while it is disconnected */
  keyPrefix: string | null;

  /** When the Key it holds was issued; null while it is disconnected */
  keyIssuedAt: Timestamp | null;

  /** When the current Key expires; null if access has no scheduled expiry */
  keyExpiresAt: Timestamp | null;

  /** When the current Key last authenticated; null while unused or disconnected */
  keyLastUsedAt: Timestamp | null;

  /** Safe metadata for the previous Key while it can still authenticate */
  previousKey?: SiteEventSourcePreviousKey;

  /** Whether the input is declared to receive only from server-side sources, which makes its Identify calls proven: they overwrite core attributes and replace the email and phone of the Contact their `userId` finds: to change an address, send the new `email` (or `phone`) beside the `userId`, in `traits` or `context.traits` (a `newEmail` trait is only a Custom field). An address another Contact holds is left out and the rest is written. Off by default, when an Identify is a claim */
  serverOnly: boolean;

  /** Whether intake is enabled on this input */
  enabled: boolean;

  /** When it was archived; null while it is active */
  archivedAt: Timestamp | null;

  /** When it last delivered, to within a minute: had an Event or an Identify taken, a Backfill included; a refused or ignored call delivers nothing. Null while it never has */
  lastDeliveredAt: Timestamp | null;

  /** Creation timestamp: the platform's first connect */
  createdAt: Timestamp;
}

/** A name that distinguishes this feed on the platform page. */
@pattern("\\S")
scalar EventSourceInputLabel extends Name;

model SiteEventSourceInputName {
  name: EventSourceInputLabel;
}

/** The predecessor during a Key rotation. */
model SiteEventSourcePreviousKey {
  /** Public prefix of the previous Key */
  prefix: string;

  /** When the previous Key was issued */
  issuedAt: Timestamp;

  /** When the previous Key stops authenticating */
  expiresAt: Timestamp;

  /** When the previous Key last authenticated; null while unused */
  lastUsedAt: Timestamp | null;
}

/** Change an Event source: today, whether it is declared to receive only from server-side sources */
model SiteUpdateEventSourceInput {
  /** True when every source connected to the platform's destination runs on a server, so its Identify calls are proven */
  serverOnly: boolean;
}

/** An Event source with its Key, which is shown only once */
model SiteEventSourceKeyResponse {
  /** The full Key, to send as `Authorization: Bearer <key>` */
  key: string;

  resource: SiteEventSourceResource;
}

/** The input after a trust change, with a one-time secret only if the change issued a Key. */
model SiteEventSourceTrustResponse {
  key?: string;
  resource: SiteEventSourceResource;
}

@route("/workspaces/{workspaceId}/event-sources")
@tag("Site Event Sources")
namespace SiteEventSources {
  /** List the Workspace's Event source inputs and safe Key metadata. */
  @get
  @requiresPermissions(#[])
  op list(@path workspaceId: EntityId): SiteEventSourceResource[] | Problem;

  /** Connect a platform, create Default and issue its Key once. Concurrent connects cannot replace the winning Key. */
  @post
  @route("/{platform}/key")
  @requiresPermissions(#[Permission.eventSourcesManage])
  op issueKey(
    @path workspaceId: EntityId,
    @path platform: EventSourcePlatform,
  ):
    | {
        @statusCode statusCode: 201;
        @body body: SiteEventSourceKeyResponse;
      }
    | Problem;

  /** Add a named input under a connected platform and issue its first Key. */
  @post
  @route("/{platform}/inputs")
  @requiresPermissions(#[Permission.eventSourcesManage])
  op addInput(
    @path workspaceId: EntityId,
    @path platform: EventSourcePlatform,
    @body body: SiteEventSourceInputName,
  ):
    | {
        @statusCode statusCode: 201;
        @body body: SiteEventSourceKeyResponse;
      }
    | Problem;

  /** Rename an input without changing its Keys, Visitor namespace or message history. */
  @patch
  @route("/{platform}/inputs/{inputId}/name")
  @requiresPermissions(#[Permission.eventSourcesManage])
  op renameInput(
    @path workspaceId: EntityId,
    @path platform: EventSourcePlatform,
    @path inputId: EntityId,
    @body body: SiteEventSourceInputName,
  ): SiteEventSourceResource | Problem;

  /** Issue an input's Key after loss of access. Refuses to replace a valid Key. */
  @post
  @route("/{platform}/inputs/{inputId}/key")
  @requiresPermissions(#[Permission.eventSourcesManage])
  op reissueKey(
    @path workspaceId: EntityId,
    @path platform: EventSourcePlatform,
    @path inputId: EntityId,
  ):
    | {
        @statusCode statusCode: 201;
        @body body: SiteEventSourceKeyResponse;
      }
    | Problem;

  /** Issue a new Key and allow the previous Key to authenticate for 24 hours. Refuses rotation during overlap. */
  @post
  @route("/{platform}/inputs/{inputId}/key/rotate")
  @requiresPermissions(#[Permission.eventSourcesManage])
  op rotateKey(
    @path workspaceId: EntityId,
    @path platform: EventSourcePlatform,
    @path inputId: EntityId,
  ):
    | {
        @statusCode statusCode: 201;
        @body body: SiteEventSourceKeyResponse;
      }
    | Problem;

  /** Retire the previous Key early, leaving the replacement in service. */
  @delete
  @route("/{platform}/inputs/{inputId}/key/previous")
  @requiresPermissions(#[Permission.eventSourcesManage])
  op retirePreviousKey(
    @path workspaceId: EntityId,
    @path platform: EventSourcePlatform,
    @path inputId: EntityId,
  ): NoContentResponse | Problem;

  /** Revoke an input's Keys immediately while preserving its activity and Visitors. */
  @delete
  @route("/{platform}/inputs/{inputId}/key")
  @requiresPermissions(#[Permission.eventSourcesManage])
  op revokeKey(
    @path workspaceId: EntityId,
    @path platform: EventSourcePlatform,
    @path inputId: EntityId,
  ): NoContentResponse | Problem;

  /** Update the trust of an input. Elevation revokes existing Keys and issues a fresh one. Lowering trust keeps access. */
  @patch
  @route("/{platform}/inputs/{inputId}")
  @requiresPermissions(#[Permission.eventSourcesManage])
  op update(
    @path workspaceId: EntityId,
    @path platform: EventSourcePlatform,
    @path inputId: EntityId,
    @body body: SiteUpdateEventSourceInput,
  ): SiteEventSourceTrustResponse | Problem;

  /** Pause intake while keeping the input and its Keys. */
  @post
  @route("/{platform}/inputs/{inputId}/disable")
  @requiresPermissions(#[Permission.eventSourcesManage])
  op disable(
    @path workspaceId: EntityId,
    @path platform: EventSourcePlatform,
    @path inputId: EntityId,
  ): NoContentResponse | Problem;

  /** Resume intake using the input’s still-valid Keys. */
  @post
  @route("/{platform}/inputs/{inputId}/enable")
  @requiresPermissions(#[Permission.eventSourcesManage])
  op enable(
    @path workspaceId: EntityId,
    @path platform: EventSourcePlatform,
    @path inputId: EntityId,
  ): NoContentResponse | Problem;

  /** Archive the input and immediately revoke all its Keys. */
  @post
  @route("/{platform}/inputs/{inputId}/archive")
  @requiresPermissions(#[Permission.eventSourcesManage])
  op archive(
    @path workspaceId: EntityId,
    @path platform: EventSourcePlatform,
    @path inputId: EntityId,
  ): NoContentResponse | Problem;

  /** Restore an archived input and its history. A fresh Key is required for intake. */
  @post
  @route("/{platform}/inputs/{inputId}/unarchive")
  @requiresPermissions(#[Permission.eventSourcesManage])
  op unarchive(
    @path workspaceId: EntityId,
    @path platform: EventSourcePlatform,
    @path inputId: EntityId,
  ): NoContentResponse | Problem;
}
