import "../transport/abuse.tsp";
import "../transport/hold-input.tsp";

using TypeSpec.Http;

namespace Sphericon;

/** Who set a Workspace suspension (ADR 0026) */
enum StaffSuspensionActorKind {
  system,
  cli,
  staff,
}

/** The actor of a suspension. Unlike a customer, a Staff member sees the real Staff member id. */
model StaffSuspensionActor {
  kind: StaffSuspensionActorKind;

  /** The Staff member id; present only for the `staff` kind */
  id: string | null;
}

/** A Workspace's suspension state (ADR 0007) */
model StaffSuspension {
  /** When outbound sending was suspended */
  at: Timestamp;

  /** Who suspended it */
  actor: StaffSuspensionActor;

  /** Why, as given by the actor */
  reason: string | null;
}

/** A Workspace as the Staff console sees it: metadata only, never Contacts,
 * content or Events (ADR 0026). */
model StaffWorkspaceResource {
  /** The Workspace id: its short opaque public address (ADR 0043) */
  id: EntityId;

  name: string;

  /** When the Workspace was created */
  createdAt: Timestamp;

  /** When the Workspace was deleted; present from deletion until a restore (ADR 0043) */
  discardedAt: Timestamp | null;

  /** When the Workspace's data was erased; the row stays as a tombstone */
  erasedAt: Timestamp | null;

  /** Present only while sending is suspended */
  suspension: StaffSuspension | null;

  /** Exempt from the abuse detector (set by a Staff member) */
  exempt: boolean;

  /** The owners were warned of the deliverability warning (ADR 0273) and the Workspace has not left it since */
  warned: boolean;

  /** The signs of trouble the Workspace shows now, each with when it last occurred (ADR 0273): one
   * entry per reason, newest first. Empty for a Workspace that shows none, or one the list does not
   * surface (exempt, suspended, deleted). Computed from what is recorded; nothing is stored. */
  reasons: StaffWorkspaceReason[];
}

/** A sign of trouble at any volume, for 7 days after it last occurred (ADR 0273) */
enum StaffWorkspaceReasonKind {
  /** A Broadcast was held for its bounces (ADR 0269), also when it has been continued or cancelled since */
  bounceHeld,

  /** A Mailbox provider rejects a Sending domain's mail, by the limits of the Needs attention item (ADR 0267) */
  senderRejections,

  /** A Sending domain sent more than 1,000 messages in 24 hours and more than twice its busiest day of the 90 before (ADR 0272) */
  volumeJump,
}

/** One reason a Workspace is worth a look, and when it last occurred */
model StaffWorkspaceReason {
  kind: StaffWorkspaceReasonKind;

  /** When it last occurred */
  at: Timestamp;
}

/** A Workspace's standing with the abuse detector (ADR 0026) */
model StaffAbuse {
  /** Exempt from the detector: neither warned of its rates nor frozen automatically */
  exempt: boolean;

  /** When a Staff member last lifted a suspension; the detector counts only Events after it */
  clearedAt: Timestamp | null;

  /** When the owners were told of the current warning; null outside an episode */
  warningNotifiedAt: Timestamp | null;

  /** When the owners were last told of a suspension */
  freezeNotifiedAt: Timestamp | null;

  /** The first Sending domain over a limit of the deliverability warning, computed now; null when none is */
  warning: AbuseWarning | null;
}

/** A rate as the (numerator, denominator, rate) triple (ADR 0011) */
model StaffRate {
  /** Events counted against the rate */
  numerator: int32;

  /** The population the rate is over */
  denominator: int32;

  /** numerator / denominator; null (undefined) under the rate's floor: for the Bounce rate
   * fewer sends than the volume floor in the window, for the Complaint rate fewer deliveries to
   * the mailbox providers that report complaints than the complaint floor; never reported as 0 */
  rate: float64 | null;
}

/** The Complaint and Bounce rates of one Sending domain over the trailing window */
model StaffDomainRates {
  /** Sending domain id */
  sendingDomainId: EntityId;

  /** The domain the rates are for */
  domain: string;

  /** Complaints over deliveries, both to the mailbox providers that report complaints */
  complaintRate: StaffRate;

  /** The share of the window's deliveries the Complaint rate counts: its deliveries over every
   * delivery; the rate is null when nothing was delivered */
  complaintCoverage: StaffRate;

  /** Hard bounces over sent */
  bounceRate: StaffRate;
}

/** A Workspace's deliverability over the trailing window: the rates of ADR 0011 per
 * Sending domain, and how much it sent. Counts only, never message content. */
model StaffDeliverability {
  /** Length of the trailing window, in hours */
  windowHours: int32;

  /** Fewest sends in the window (per Sending domain) for the Bounce rate to be defined */
  volumeFloor: int32;

  /** Fewest deliveries to the mailbox providers that report complaints in the window (per
   * Sending domain) for the Complaint rate to be defined */
  complaintFloor: int32;

  /** Messages sent in the window across all Sending domains */
  sendVolume: int32;

  /** One entry per Sending domain, oldest first */
  domains: StaffDomainRates[];
}

/** An active Staff hold on a Workspace, as the console shows it */
model StaffHold {
  /** Unique identifier; null for the Hold that the Workspace's deletion sets, which lasts for the
   * deletion window and lifts when the Workspace is restored */
  id: EntityId | null;

  /** Unique per setter and Workspace */
  key: string;

  /** Machine reason code */
  reasonCode: string;

  /** The message the setter gave for the Owner */
  message: string;

  /** When the hold was first set */
  createdAt: Timestamp;

  /** When the hold lapses unless renewed */
  expiresAt: Timestamp;

  /** Display label of the Staff member or Service credential that set the hold */
  setBy: string;

  /** True when this hold belongs to the signed-in Staff member */
  setByCurrentStaff?: boolean;

  /** Where an Owner or Admin can resolve the hold, as the setter gave it; null when none was given */
  actionUrl: string | null;
}

/** A Workspace's Send cap (ADR 0067): the most messages it may send per rolling 24 hours across
 * all its Integrations, set by a Staff member and never by the Workspace */
model StaffSendCap {
  /** Messages per rolling 24 hours; null when the Workspace has no Send cap */
  perDay: MaxPerDay | null;

  /** Messages the Workspace sent over the last 24 hours, through all its Integrations and
   * Transactional included */
  sentLast24h: int32;
}

/** A Workspace with its deliverability and active holds, as the detail page shows it */
model StaffWorkspaceDetailResource {
  ...StaffWorkspaceResource;

  /** Active Staff holds by key; a lapsed hold is not listed */
  holds: StaffHold[];

  deliverability: StaffDeliverability;
  abuse: StaffAbuse;

  /** The Workspace's Send cap; absent on an Instance that has no Send caps */
  sendCap?: StaffSendCap;
}

/** The Send cap a Staff member sets on a Workspace */
model StaffSendCapInput {
  /** Messages per rolling 24 hours */
  perDay: MaxPerDay;
}

/** Which Workspaces the list surfaces for review */
enum StaffWorkspaceReview {
  /** The owners were warned of the deliverability warning and the Workspace is still in it */
  warned,

  /** Suspended by the abuse detector (actor `system`) */
  systemFrozen,

  /** In the deletion window or erased (ADR 0043); the default list hides them */
  deleted,

  /** A Broadcast was held for its bounces in the last 7 days (ADR 0273) */
  bounceHeld,

  /** A Mailbox provider rejected a Sending domain's mail over the Needs attention item's limits in the last 7 days (ADR 0273) */
  senderRejections,

  /** A Sending domain's volume jumped in the last 7 days (ADR 0273) */
  volumeJump,
}

/** Search filter of the Workspace list */
model StaffWorkspaceSearch {
  /** Only Workspaces in one of these review states */
  @query(#{ explode: true }) review?: StaffWorkspaceReview[];

  /** Only Workspaces whose id or name contains this text; the name matches case-insensitively,
   * the id exactly */
  @query search?: string;
}

/** Why a Workspace is being suspended; the owner is told */
model StaffSuspendInput {
  /** The reason, required: the Workspace owner is told why sending stopped */
  @minLength(1)
  reason: string;
}

/** Whether a Workspace oversight action changed the Workspace's standing */
model StaffWorkspaceChange {
  changed: boolean;
}

@tag("StaffMember Workspaces")
// The Staff Enterprise surface has no resource model with a `@key`: its nouns are hand-written (ADR 0330).  The routes of its operations extend it.
@route("/workspaces")
namespace StaffWorkspaces {
  /** List all Workspaces, newest first, optionally narrowed by an id or name search */
  @get
  @requiresStaffPermissions(#[StaffPermission.workspacesRead])
  op list(...StaffWorkspaceSearch, ...PageQuery):
    | Page<StaffWorkspaceResource>
    | Problem;

  /** One Workspace's metadata, suspension state, rates and send volume */
  @route("/{workspaceId}")
  @get
  @requiresStaffPermissions(#[StaffPermission.workspacesRead])
  op get(@path workspaceId: EntityId): StaffWorkspaceDetailResource | Problem;

  /** Suspend a Workspace's outbound sending (ADR 0007) with a required reason, as the
   * signed-in Staff member. Idempotent: an already-suspended Workspace is left as it was. */
  @route("/{workspaceId}/suspend")
  @post
  @requiresStaffPermissions(#[StaffPermission.workspaceSendingSuspend])
  op suspend(@path workspaceId: EntityId, @body body: StaffSuspendInput):
    | StaffWorkspaceChange
    | Problem;

  /** Lift a Workspace's suspension; held sends resume. Idempotent: a Workspace that is
   * not suspended is left as it was. */
  @route("/{workspaceId}/unsuspend")
  @post
  @requiresStaffPermissions(#[StaffPermission.workspaceSendingResume])
  op unsuspend(@path workspaceId: EntityId): StaffWorkspaceChange | Problem;

  /** Exempt a Workspace from the abuse detector (ADR 0026): it is neither warned nor
   * frozen automatically, but stays listed with its rates and can still be suspended by
   * hand. Audited. Idempotent. */
  @route("/{workspaceId}/exempt")
  @post
  @requiresStaffPermissions(#[StaffPermission.workspaceAbuseWrite])
  op exempt(@path workspaceId: EntityId): StaffWorkspaceChange | Problem;

  /** Police a Workspace by the abuse detector again. Audited. Idempotent. */
  @route("/{workspaceId}/unexempt")
  @post
  @requiresStaffPermissions(#[StaffPermission.workspaceAbuseWrite])
  op unexempt(@path workspaceId: EntityId): StaffWorkspaceChange | Problem;

  /** Read the hold the signed-in Staff member set under this key; not found when there is none
   * (or it lapsed). */
  @route("/{workspaceId}/holds/{holdKey}")
  @get
  @requiresStaffPermissions(#[StaffPermission.workspacesRead])
  op getHold(@path workspaceId: EntityId, @path holdKey: string):
    | StaffHold
    | Problem;

  /** Set or renew a hold under a Workspace key owned by the signed-in Staff member. */
  @route("/{workspaceId}/holds/{holdKey}")
  @put
  @requiresStaffPermissions(#[StaffPermission.workspaceHoldsWrite])
  op setHold(
    @path workspaceId: EntityId,
    @path holdKey: string,
    @body body: HoldInput,
  ): StaffWorkspaceChange | Problem;

  /** Clear a hold owned by the signed-in Staff member. A missing hold changes nothing. */
  @route("/{workspaceId}/holds/{holdKey}")
  @delete
  @requiresStaffPermissions(#[StaffPermission.workspaceHoldsWrite])
  op clearHold(@path workspaceId: EntityId, @path holdKey: string):
    | StaffWorkspaceChange
    | Problem;

  /** Read a Workspace's Send cap (ADR 0067) and its sends over the last 24 hours: `perDay` is null
   * when it has none. Not found on an Instance that has no Send caps. */
  @route("/{workspaceId}/send-cap")
  @get
  @requiresStaffPermissions(#[StaffPermission.workspacesRead])
  op getSendCap(@path workspaceId: EntityId): StaffSendCap | Problem;

  /** Set a Workspace's Send cap (ADR 0067) as the signed-in Staff member: its sends beyond it in a
   * rolling 24 hours are deferred, not refused. Audited. Idempotent. Not found on an Instance that
   * has no Send caps. */
  @route("/{workspaceId}/send-cap")
  @put
  @requiresStaffPermissions(#[StaffPermission.workspaceSendCapsWrite])
  op setSendCap(@path workspaceId: EntityId, @body body: StaffSendCapInput):
    | StaffWorkspaceChange
    | Problem;

  /** Remove a Workspace's Send cap, so it is limited by its Provider limits only. Audited.
   * Idempotent. Not found on an Instance that has no Send caps. */
  @route("/{workspaceId}/send-cap")
  @delete
  @requiresStaffPermissions(#[StaffPermission.workspaceSendCapsWrite])
  op clearSendCap(@path workspaceId: EntityId): StaffWorkspaceChange | Problem;
}
