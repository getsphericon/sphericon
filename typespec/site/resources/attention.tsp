using TypeSpec.Http;
using TypeSpec.OpenAPI;

namespace Sphericon;

/** The object a Needs attention item is about */
model SiteAttentionSubject {
  /** Its id: a Sending domain, a Sending domain envelope, an Integration, a Broadcast, an Automation or a Webhook endpoint, by `kind` */
  id: EntityId;

  /** Its name: the domain, the label, the name, or the endpoint's URL */
  name: string;
}

/** One thing in the Workspace that needs a member's action now */
model SiteAttentionItem {
  kind: AttentionKind;
  severity: AttentionSeverity;

  /** The object the item is about; null for the Workspace's own Send cap, a deliverability
   * warning and a missing postal address */
  subject: SiteAttentionSubject | null;

  /** How many the item stands for: failed runs of an Automation, the estimated audience of a
   * `scheduledBroadcastOverSendCap` Broadcast, 1 for every other kind */
  count: int32;

  /** When the problem began, when that is known */
  since: Timestamp | null;

  /** Why sending is held, set on a `broadcastHeld` item (the Broadcast's own hold reason) and an
   * `automationCannotSend` item (what a send of the Automation would be held for now) only. Only a
   * reason of the object's own source makes an item: a Workspace-level hold is the layout's banner */
  holdReason: HoldReason | null;

  /** The rate behind a deliverability warning */
  abuse: AbuseWarning | null;

  /** When the Send cap is expected to have let the Broadcast out, set on a
   * `scheduledBroadcastOverSendCap` item only: the same estimate as the Broadcast's progress once
   * it is sending */
  estimatedCompletionAt: Timestamp | null;
}

/** What in the Workspace needs a member's action now, most urgent first and, within a severity,
 * the oldest first. Every item is true at the moment it is read; a Workspace suspension and a
 * Staff hold are not items, the Workspace itself carries them. */
model SiteAttentionList {
  items: SiteAttentionItem[];
}

@route("/workspaces/{workspaceId}/attention")
@tag("Site Attention")
namespace SiteAttention {
  /** What needs attention in the Workspace. Open to every member. */
  @get
  @requiresPermissions(#[])
  op get(@path workspaceId: WorkspaceId): SiteAttentionList | Problem;
}
