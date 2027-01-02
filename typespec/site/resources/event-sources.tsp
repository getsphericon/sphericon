using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;

namespace Sphericon;

/** One named input of a Workspace's Event source. Its Key is only shown on issuance. Inputs for a platform share the same Visitors. */
@resource("event-source-inputs")
@segment("event-source-inputs")
@parentResource(SiteWorkspaceResource)
model SiteEventSourceResource {
  /** Unique identifier of the platform's Event source, which its inputs share */
  id: EntityId;

  /** The platform it receives from */
  platform: EventSourcePlatform;

  /** Stable identifier of the input */
  @key("inputId")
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

  /** Whether the input is declared to receive only from server-side sources, which makes its Identify calls proven: they overwrite core attributes and replace the email and phone of the Contact their `userId` finds: to change an address, send the new `email` (or `phone`) beside the `userId`, in `traits` or `context.traits` (a `newEmail` trait is only a Custom field). An `emailVerified` trait says whether the address is verified: `true` only with an `email` trait beside it, `false` also for the address the Contact holds. An address another Contact holds is left out and the rest is written. Off by default, when an Identify is a claim */
  serverOnly: boolean;

  /** Where the input is in its life */
  state: SiteEventSourceInputState;

  /** When it last delivered, to within a minute: had an Event or an Identify taken, a Backfill included; a refused or ignored call delivers nothing. Null while it never has */
  lastDeliveredAt: Timestamp | null;

  /** Creation timestamp: the platform's first connect */
  createdAt: Timestamp;
}

/** Where an input is in its life. An archived input that was disabled is disabled again once restored. */
enum SiteEventSourceInputState {
  /** It takes deliveries */
  active,

  /** It refuses deliveries and keeps its Keys */
  disabled,

  /** Out of use with no Key until it is restored */
  archived,
}

/** A name that distinguishes this feed on the platform page. */
@pattern("\\S")
scalar EventSourceInputLabel extends Name;

model SiteEventSourceInputName {
  name: EventSourceInputLabel;
}

model SiteCreateEventSourceInput {
  ...SiteEventSourceInputName;

  /** True only when all senders for this input run on servers. Their Identify calls can prove identity. Defaults to false. */
  serverOnly?: boolean;
}

/** The predecessor during a Key rotation. */
model SiteEventSourcePreviousKey {
  /** Unique identifier of the Key, to retire it at `…/keys/{keyId}` */
  id: EntityId;

  /** Public prefix of the previous Key */
  prefix: string;

  /** When the previous Key was issued */
  issuedAt: Timestamp;

  /** When the previous Key stops authenticating */
  expiresAt: Timestamp;

  /** When the previous Key last authenticated; null while unused */
  lastUsedAt: Timestamp | null;
}

/** Replace an input's name and its server-only declaration. */
model SiteUpdateEventSourceInput {
  name: EventSourceInputLabel;

  /** True when every source connected to the platform's destination runs on a server, so its Identify calls are proven. Elevation revokes the existing Keys and issues a fresh one; lowering keeps access. */
  serverOnly: boolean;
}

/** One Key of an input: safe metadata only, never the secret. */
@resource("keys")
@segment("keys")
@parentResource(SiteEventSourceResource)
model SiteEventSourceKeyResource {
  /** Unique identifier */
  @key("keyId")
  id: EntityId;

  /** Public prefix of the Key */
  prefix: string;

  /** When the Key was issued */
  issuedAt: Timestamp;

  /** When the Key stops authenticating; null while it has no scheduled end. A rotation's predecessor holds the end of its overlap. */
  expiresAt: Timestamp | null;

  /** When the Key last authenticated; null while unused */
  lastUsedAt: Timestamp | null;
}

/** A replacement of an input's Key: the new Key takes over and the previous one keeps working for its overlap. */
@resource("key-rotations")
@segment("key-rotations")
@parentResource(SiteEventSourceResource)
model SiteEventSourceKeyRotation {
  /** Unique identifier */
  @key("keyRotationId")
  id: EntityId;
}

/** An Event source with its Key, which is shown only once */
model SiteEventSourceKeyResponse {
  /** The full Key, to send as `Authorization: Bearer <key>` */
  @secret
  key: string;

  resource: SiteEventSourceResource;
}

/** The input after a trust change, with a one-time secret only if the change issued a Key. */
model SiteEventSourceTrustResponse {
  @secret
  key?: string;

  resource: SiteEventSourceResource;
}

@tag("Site Event Sources")
namespace SiteEventSources {
  // A hand-written route: the list is the whole Workspace's, across platforms, and an input is
  // created under its platform, the one parent an input does not yet have an id under (ADR 0330).
  /** List the Workspace's Event source inputs and safe Key metadata. */
  @get
  @action("event-sources")
  @autoRoute
  @requiresPermissions(#[])
  op list(...ResourceParameters<SiteWorkspaceResource>):
    | SiteEventSourceResource[]
    | SiteErrorResponse;

  /** Create a named input with its first Key, creating the platform source when needed. */
  @post
  // `{platform}` names a fixed platform, not a resource id with a `@key`.
  @route("/workspaces/{workspaceId}/event-sources/{platform}/inputs")
  @requiresPermissions(#[Permission.eventSourcesManage])
  op addInput(
    @path workspaceId: EntityId,
    @path platform: EventSourcePlatform,
    @body body: SiteCreateEventSourceInput,
  ):
    | {
        @statusCode statusCode: 201;
        @body body: SiteEventSourceKeyResponse;
      }
    | SiteErrorResponse;

  /** Replace an input's name and server-only declaration. Elevation revokes existing Keys and issues a fresh one. Lowering trust keeps access. */
  @updatesResource(SiteEventSourceResource)
  @put
  @autoRoute
  @requiresPermissions(#[Permission.eventSourcesManage])
  op update(
    ...ResourceParameters<SiteEventSourceResource>,
    @body body: SiteUpdateEventSourceInput,
  ): SiteEventSourceTrustResponse | SiteErrorResponse;

  /** List an input's valid Keys: the current one first, then a rotation's predecessor with the end of its overlap. */
  @listsResource(SiteEventSourceKeyResource)
  @get
  @autoRoute
  @requiresPermissions(#[])
  op listKeys(...ResourceCollectionParameters<SiteEventSourceKeyResource>):
    | {
        @statusCode statusCode: 200;
        @body body: SiteEventSourceKeyResource[];
      }
    | SiteErrorResponse;

  /** Issue an input's Key after loss of access. Refuses to replace a valid Key. */
  @createsResource(SiteEventSourceKeyResource)
  @post
  @autoRoute
  @requiresPermissions(#[Permission.eventSourcesManage])
  op createKey(...ResourceCollectionParameters<SiteEventSourceKeyResource>):
    | {
        @statusCode statusCode: 201;
        @body body: SiteEventSourceKeyResponse;
      }
    | SiteErrorResponse;

  /** Issue a new Key and allow the previous Key to authenticate for 24 hours. Refuses rotation during overlap. */
  @createsResource(SiteEventSourceKeyRotation)
  @post
  @autoRoute
  @requiresPermissions(#[Permission.eventSourcesManage])
  op createKeyRotation(
    ...ResourceCollectionParameters<SiteEventSourceKeyRotation>,
  ):
    | {
        @statusCode statusCode: 201;
        @body body: SiteEventSourceKeyResponse;
      }
    | SiteErrorResponse;

  /** Retire one Key at once, such as the previous Key during a rotation's overlap. */
  @deletesResource(SiteEventSourceKeyResource)
  @delete
  @autoRoute
  @requiresPermissions(#[Permission.eventSourcesManage])
  op retireKey(...ResourceParameters<SiteEventSourceKeyResource>):
    | NoContentResponse
    | SiteErrorResponse;

  /** Revoke all of an input's Keys immediately while preserving its activity and Visitors. */
  @segmentOf(SiteEventSourceKeyResource)
  @delete
  @autoRoute
  @requiresPermissions(#[Permission.eventSourcesManage])
  op revokeKeys(...ResourceCollectionParameters<SiteEventSourceKeyResource>):
    | NoContentResponse
    | SiteErrorResponse;

  /** Pause intake while keeping the input and its Keys. */
  @action("disable")
  @autoRoute
  @requiresPermissions(#[Permission.eventSourcesManage])
  op disable(...ResourceParameters<SiteEventSourceResource>):
    | NoContentResponse
    | SiteErrorResponse;

  /** Resume intake using the input’s still-valid Keys. */
  @action("enable")
  @autoRoute
  @requiresPermissions(#[Permission.eventSourcesManage])
  op enable(...ResourceParameters<SiteEventSourceResource>):
    | NoContentResponse
    | SiteErrorResponse;

  /** Archive the input and immediately revoke all its Keys. */
  @action("archive")
  @autoRoute
  @requiresPermissions(#[Permission.eventSourcesManage])
  op archive(...ResourceParameters<SiteEventSourceResource>):
    | NoContentResponse
    | SiteErrorResponse;

  /** Restore an archived input and its history. A fresh Key is required for intake. */
  @action("unarchive")
  @autoRoute
  @requiresPermissions(#[Permission.eventSourcesManage])
  op unarchive(...ResourceParameters<SiteEventSourceResource>):
    | NoContentResponse
    | SiteErrorResponse;
}
