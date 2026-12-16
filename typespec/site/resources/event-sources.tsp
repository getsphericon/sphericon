using TypeSpec.Http;
using TypeSpec.OpenAPI;

namespace Sphericon;

/** A Workspace's Event source of a platform: its door for the Events and Identify calls the platform forwards (ADR 0236). It is made on the platform's first connect and kept for its Visitors; what is managed is its Key, which is never returned again after it is shown. Without a Key the Event source is disconnected: its intake answers 401 */
model SiteEventSourceResource {
  /** Unique identifier */
  id: EntityId;

  /** The platform it receives from */
  platform: EventSourcePlatform;

  /** Public prefix of the Key it holds; null while it is disconnected */
  keyPrefix: string | null;

  /** When the Key it holds was issued; null while it is disconnected */
  keyIssuedAt: Timestamp | null;

  /** Whether the Event source is declared to receive only from server-side sources, which makes its Identify calls proven: they overwrite core attributes and replace the email and phone of the Contact their `userId` finds: to change an address, send the new `email` (or `phone`) beside the `userId`, in `traits` or `context.traits` (a `newEmail` trait is only a Custom field). An address another Contact holds is left out and the rest is written. Off by default, when an Identify is a claim */
  serverOnly: boolean;

  /** When it last delivered, to within a minute: had an Event or an Identify taken, a Backfill included; a refused or ignored call delivers nothing. Null while it never has */
  lastDeliveredAt: Timestamp | null;

  /** Creation timestamp: the platform's first connect */
  createdAt: Timestamp;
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

@route("/workspaces/{workspaceId}/event-sources")
@tag("Site Event Sources")
namespace SiteEventSources {
  /** List the Workspace's Event sources, at most one per platform: those that were ever connected, disconnected ones included (their `keyPrefix` is null). Owners and admins only */
  @get
  @requiresPermissions(#[Permission.eventSourcesManage])
  op list(@path workspaceId: EntityId): SiteEventSourceResource[] | Problem;

  /** Issue the platform's Key; it is returned once. The first call makes the Event source (the platform's connect); on one that holds a Key it replaces it (a regeneration: the old Key stops working at once); on a disconnected one it opens the door again with its Visitors. Owners and admins only */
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

  /** Revoke the platform's Key (the console's disconnect): the Key stops working at once, and the Event source with its Visitors, its dedup namespace and its server-only declaration stay. A platform that never connected is 404. Owners and admins only */
  @delete
  @route("/{platform}/key")
  @requiresPermissions(#[Permission.eventSourcesManage])
  op revokeKey(
    @path workspaceId: EntityId,
    @path platform: EventSourcePlatform,
  ): NoContentResponse | Problem;

  /** Declare whether the platform's Event source receives only from server-side sources (ADR 0236). An Identify through a declared one is proven (it overwrites core attributes and replaces the email and phone of the Contact its `userId` finds: send the new `email` beside the `userId` to change an address); through any other it is a claim. The change is in the Audit log. A platform that never connected is 404. Owners and admins only */
  @patch
  @route("/{platform}")
  @requiresPermissions(#[Permission.eventSourcesManage])
  op update(
    @path workspaceId: EntityId,
    @path platform: EventSourcePlatform,
    @body body: SiteUpdateEventSourceInput,
  ): SiteEventSourceResource | Problem;
}
