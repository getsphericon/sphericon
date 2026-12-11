using TypeSpec.Http;
using TypeSpec.OpenAPI;

namespace Sphericon;

/** A customer data platform an Event source receives from (ADR 0236) */
enum EventSourcePlatform {
  /** Segment */
  segment,

  /** RudderStack */
  rudderstack,
}

/** A Workspace's Event source of a platform: its door for the Events and Identify calls the platform forwards (ADR 0236). The Key is never returned again after it is shown */
model SiteEventSourceResource {
  /** Unique identifier */
  id: EntityId;

  /** The platform it receives from */
  platform: EventSourcePlatform;

  /** Public prefix of the Key */
  keyPrefix: string;

  /** Whether the Event source is declared to receive only from server-side sources, which makes its Identify calls proven: they overwrite core attributes and fill alias keys. Off by default, when an Identify is a claim */
  serverOnly: boolean;

  /** Creation timestamp */
  createdAt: Timestamp;

  /** When the Key was last regenerated, if it was */
  regeneratedAt: Timestamp | null;
}

/** Create the Event source of a platform */
model SiteCreateEventSourceInput {
  platform: EventSourcePlatform;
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
  /** List the Workspace's Event sources, at most one per platform. Owners and admins only */
  @get
  @requiresPermissions(#[Permission.eventSourcesManage])
  op list(@path workspaceId: EntityId): SiteEventSourceResource[] | Problem;

  /** Create the Event source of a platform; the Key is returned once. Creating the platform's Event source again after it was removed brings back the same one with a new Key. A platform that already has one is 409. Owners and admins only */
  @post
  @requiresPermissions(#[Permission.eventSourcesManage])
  op create(
    @path workspaceId: EntityId,
    @body body: SiteCreateEventSourceInput,
  ):
    | {
        @statusCode statusCode: 201;
        @body body: SiteEventSourceKeyResponse;
      }
    | Problem;

  /** Replace the Key: the old one stops working at once and the new one is returned once. Owners and admins only */
  @post
  @route("/{id}/regenerate")
  @requiresPermissions(#[Permission.eventSourcesManage])
  op regenerate(@path workspaceId: EntityId, @path id: EntityId):
    | SiteEventSourceKeyResponse
    | Problem;

  /** Declare whether an Event source receives only from server-side sources (ADR 0236). An Identify through a declared one is proven (it overwrites core attributes and fills alias keys); through any other it is a claim. The change is in the Audit log. Owners and admins only */
  @patch
  @route("/{id}")
  @requiresPermissions(#[Permission.eventSourcesManage])
  op update(
    @path workspaceId: EntityId,
    @path id: EntityId,
    @body body: SiteUpdateEventSourceInput,
  ): SiteEventSourceResource | Problem;

  /** Remove an Event source: its Key stops working. Owners and admins only */
  @delete
  @route("/{id}")
  @requiresPermissions(#[Permission.eventSourcesManage])
  op remove(@path workspaceId: EntityId, @path id: EntityId):
    | NoContentResponse
    | Problem;
}
