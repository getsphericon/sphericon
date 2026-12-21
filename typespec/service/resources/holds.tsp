import "../transport/hold-input.tsp";

using TypeSpec.Http;
using TypeSpec.OpenAPI;

namespace Sphericon;

/** A Staff hold: one reversible freeze of a Workspace's outbound sending (ADR 0009) */
model HoldResource {
  /** The key the setter chose; unique per Workspace */
  key: string;

  /** A machine code for the reason */
  reasonCode: string;

  /** The message shown to the Workspace Owner, as given */
  message: string;

  /** Where the Workspace's Owners and Admins can resolve the hold; null when none was given */
  actionUrl: string | null;

  /** When the hold stops freezing sending unless its setter renews it */
  expiresAt: Timestamp;

  /** The name of the Service credential that last set it */
  setBy: string;

  /** When the hold was first set */
  createdAt: Timestamp;

  /** When the hold was last set or renewed */
  updatedAt: Timestamp;
}

/** The outcome of setting a hold */
model HoldSetResult {
  /** False when the hold was already set exactly so and nothing changed, so a retry is visibly harmless */
  changed: boolean;

  /** The hold as it is stored now */
  hold: HoldResource;
}

/** The outcome of clearing a hold */
model HoldClearResult {
  /** False when no such hold was set and nothing changed, so a retry is visibly harmless */
  changed: boolean;
}

/** The active Service holds of a Workspace */
model HoldList {
  items: HoldResource[];
}

@tag("Service Holds")
// A path the control plane calls on the internal listener, with no resource model to `@key`.  The routes of its operations extend it.
@route("/workspaces/{workspaceId}/holds")
namespace ServiceHolds {
  /** The Service holds of a Workspace that are active now; a lapsed one is not listed */
  @get
  @requiresServiceScopes(#[ServiceScope.holdsWrite])
  op list(@path workspaceId: EntityId): HoldList | Problem;

  /** Set a hold under a key, or renew it by setting it again with a later expiry.
   * Idempotent: setting the same hold twice changes nothing and says so (`changed` false);
   * renewing with a different expiry is a change. */
  @route("/{holdKey}")
  @put
  @requiresServiceScopes(#[ServiceScope.holdsWrite])
  op set(
    @path workspaceId: EntityId,
    @path holdKey: string,
    @body body: HoldInput,
  ): HoldSetResult | Problem;

  /** Clear a hold by its key. Idempotent: clearing a missing hold succeeds with `changed` false. */
  @route("/{holdKey}")
  @delete
  @requiresServiceScopes(#[ServiceScope.holdsWrite])
  op clear(@path workspaceId: EntityId, @path holdKey: string):
    | HoldClearResult
    | Problem;
}
