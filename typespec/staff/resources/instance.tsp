using TypeSpec.Http;

namespace Sphericon;

/** Why the environment, not the Staff member, decides the Telemetry report */
enum StaffInstanceTelemetryLock {
  /** The Instance's Mode keeps the report off (the saas Mode) */
  environment: "environment",

  /** `SPHERICON_DO_NOT_TRACK=1` switches the report off */
  doNotTrack: "do_not_track",
}

/** An Enterprise feature a License key switches on, each on its own (ADR 0035) */
enum StaffLicenseFeature {
  /** The Audit log (ADR 0022) */
  audit: "audit",

  /** The advanced-retention control (ADR 0014) */
  retention: "retention",

  /** The Enterprise sections of the Staff console (ADR 0063) */
  staff: "staff",

  /** The Analytics store (ADR 0347) */
  analyticsStore: "analytics_store",
}

/** The Instance's License as the Staff console needs it: which Enterprise features are on. Every signed-in
 * Staff member reads it, with no permission (ADR 0226), since which Enterprise sections the Staff console
 * offers depends on it. */
model StaffLicense {
  /** The License features in effect: the ones the License key switches on, none without a key or
   * once it has lapsed (ADR 0035). The Staff console shows an Enterprise section only while `staff` is
   * among them. */
  features: StaffLicenseFeature[];

  /** When the Instance's license key expired, set only while it has lapsed: the Instance then
   * runs the free core, and nothing Enterprise is deleted (ADR 0035). */
  expiredAt?: Timestamp;
}

/** The Telemetry report setting as it applies right now (ADR 0032) */
model StaffInstanceTelemetry {
  /** Whether the Instance sends the Telemetry report */
  enabled: boolean;

  /** Whether the environment decides, which makes the switch in the Staff console read-only */
  locked: boolean;

  /** What decides, set when locked */
  lockedBy?: StaffInstanceTelemetryLock;
}

/** The build the Instance runs, as `sphericon version` names it (ADR 0034) */
model StaffInstanceBuild {
  /** A bare version such as `0.4.0` for a release, whatever the build is named otherwise (`dev`) */
  version: string;

  /** The commit it was built from; absent when the build does not know it */
  commit?: string;

  /** When it was built; absent when the build does not know it */
  builtAt?: Timestamp;

  /** The line `sphericon version` prints, to paste into a bug report */
  line: string;
}

/** The Instance's own settings and state, which belong to no Workspace (ADR 0063): what a Staff
 * member sees and decides about the Instance itself. */
model StaffInstanceState {
  /** The build that runs, in every Mode */
  build: StaffInstanceBuild;

  /** The Telemetry report setting */
  telemetry: StaffInstanceTelemetry;

  /** Whether a Staff member acknowledged the one-time notice about the Telemetry report. No report
   * is sent before. */
  noticeAcknowledged: boolean;

  /** The newest stable release (a bare version such as `0.4.0`) when the Release check found
   * one newer than the running version; absent otherwise, and always absent for a build whose
   * version is not a release or in the saas Mode, which makes no Release check. */
  latestRelease?: string;

  /** The page that documents the schema of the Telemetry report */
  telemetrySchemaUrl: string;

  /** The Send cap every new Workspace starts with; absent on an Instance that has no Send caps */
  defaultSendCap?: StaffDefaultSendCap;

  /** Whether a person can sign up with a password (ADR 0237) */
  signUp: StaffInstanceSignUp;
}

/** The Instance's sign-up switch (ADR 0237): open by default in the saas Mode and closed by
 * default in the selfhosted Mode, until a Staff member sets it either way. */
model StaffInstanceSignUp {
  /** Whether sign-up is open now: always open while the Instance has no User, else the Staff
   * member's choice, else the Mode's default */
  open: boolean;

  /** What the Mode alone decides: open in the saas Mode, closed in the selfhosted Mode */
  modeDefault: boolean;

  /** Whether a Staff member set the switch, as opposed to it following the Mode's default */
  set: boolean;
}

/** The email messages of the last 30 days, counted exactly, whatever their Workspace: the window
 * of the Telemetry report's `emails_sent_30d`, which carries no Unconfirmed count (ADR 0032). Both
 * counts leave out Captured messages and those of another Channel, and select by the time the
 * message ended. */
model StaffInstanceEmailFigures {
  /** Email messages a provider accepted (ADR 0248) */
  accepted: int32;

  /** Email messages that ended Unconfirmed (ADR 0245): handed to the provider with no answer
   * whether it took them. Never counted as accepted. */
  unconfirmed: int32;
}

/** The sign-up switch a Staff member sets */
model StaffInstanceSignUpInput {
  /** Whether sign-up is open */
  open: boolean;
}

/** Which Instance settings a Staff member may write in this deployment. */
model StaffInstanceWriteOptions {
  telemetryEditable: boolean;
  noticeAvailable: boolean;
  defaultSendCapAvailable: boolean;
}

/** The default Send cap (ADR 0067): copied onto every Workspace created from now on. Changing it
 * leaves the Send caps of existing Workspaces as they are. */
model StaffDefaultSendCap {
  /** Messages per rolling 24 hours; null when new Workspaces get no Send cap */
  perDay: MaxPerDay | null;
}

/** The default Send cap a Staff member sets */
model StaffDefaultSendCapInput {
  /** Messages per rolling 24 hours */
  perDay: MaxPerDay;
}

/** The outcome of setting or clearing the default Send cap: the default as it now stands, and
 * whether anything changed (setting the same value, or clearing none, changes nothing) */
model StaffDefaultSendCapChange {
  changed: boolean;
  defaultSendCap: StaffDefaultSendCap;
}

/** A live Workspace that can receive Instance activity Events */
model StaffActivityWorkspace {
  id: EntityId;
  name: string;
}

/** The current Instance activity destination */
model StaffActivityDestination {
  /** The Workspace receiving Instance activity Events, absent while collection is off */
  workspace?: StaffActivityWorkspace;
}

/** A Staff member's choice of Workspace */
model StaffActivityDestinationInput {
  workspaceId: EntityId;
}

/** Live Workspaces matching a search */
model StaffActivityWorkspaceList {
  items: StaffActivityWorkspace[];
}

/** What an entry of the Instance audit log says was changed, as `instance.<what>_<verb>` */
enum InstanceAuditAction {
  /** Changed the default Send cap of new workspaces */
  defaultSendCapChange: "instance.default_send_cap_change",

  /** Opened or closed sign-up */
  signUpChange: "instance.sign_up_change",

  /** Changed where the Instance records activity Events */
  activityDestinationChange: "instance.activity_destination_change",

  /** Added a Sign-up item */
  signupItemAdd: "instance.signup_item_add",

  /** Changed a Sign-up item's line, which made its next version, or its mailings consent */
  signupItemChange: "instance.signup_item_change",

  /** Deleted a Sign-up item */
  signupItemDelete: "instance.signup_item_delete",

  /** Reordered the Sign-up items */
  signupItemsReorder: "instance.signup_items_reorder",

  staffInvitationCreate: "instance.staff_invitation_create",
  staffInvitationReissue: "instance.staff_invitation_reissue",
  staffInvitationCancel: "instance.staff_invitation_cancel",
  staffInvitationActivate: "instance.staff_invitation_activate",
  staffGrantGrant: "instance.staff_grant_grant",
  staffGrantRevoke: "instance.staff_grant_revoke",
  staffMemberDisable: "instance.staff_member_disable",
}

/** One entry of the Instance audit log (ADR 0070): a Staff member changed a setting of the
 * Instance itself, or the Instance changed it */
model StaffInstanceAuditEntryResource {
  /** Unique identifier */
  id: EntityId;

  /** When the change was made */
  occurredAt: Timestamp;

  /** The Staff member who made it, absent for a change the Instance made itself */
  actor?: StaffResource;

  /** What was changed */
  action: InstanceAuditAction;

  /** The old (`from`) and the new (`to`) value of each changed field; `from` is absent where there
   * was no value, `to` where it was cleared */
  diff: JsonObject;
}

/** Switch the Telemetry report on or off */
model StaffInstanceTelemetryInput {
  /** The Staff member's choice */
  enabled: boolean;
}

// A singleton of the Instance: it has no id to `@key`, so `@autoRoute` cannot build it. The routes of its operations extend it.
@route("/instance")
@tag("StaffMember Instance")
namespace StaffInstance {
  /** The Instance's own settings and state */
  @get
  @requiresStaffPermissions(#[StaffPermission.instanceSettingsRead])
  op getState(): StaffInstanceState | Problem;

  /** The Instance's License: the features in effect and when the key lapsed. Open to every
   * signed-in Staff member, with no permission (ADR 0226). */
  @get
  @route("/license")
  @requiresStaffPermissions(#[])
  op getLicense(): StaffLicense | Problem;

  /** Which write controls the deployment supports. */
  @get
  @route("/write-options")
  @requiresStaffPermissions(#[StaffPermission.instanceSettingsWrite])
  op getWriteOptions(): StaffInstanceWriteOptions | Problem;

  /** The Telemetry report setting as it applies right now. */
  @get
  @route("/telemetry")
  @requiresStaffPermissions(#[StaffPermission.instanceSettingsRead])
  op getTelemetry(): StaffInstanceTelemetry | Problem;

  /** Switch the Telemetry report on or off. Answers 409 while the environment decides. */
  @put
  @route("/telemetry")
  @requiresStaffPermissions(#[StaffPermission.instanceSettingsWrite])
  op setTelemetry(@body body: StaffInstanceTelemetryInput):
    | NoContentResponse
    | Problem;

  /** Acknowledge the one-time Telemetry report notice: the first report waits for it. The first
   * acknowledgement stands, and a repeat changes nothing. */
  @post
  @route("/notice/acknowledge")
  @requiresStaffPermissions(#[StaffPermission.instanceSettingsWrite])
  op acknowledgeNotice(): NoContentResponse | Problem;

  /**
   * The Telemetry report exactly as the Instance would send it now (ADR 0032): the body the
   * published schema describes, built by the code that sends it. Works whether or not sending is
   * on.
   */
  @get
  @route("/telemetry/preview")
  @requiresStaffPermissions(#[StaffPermission.instanceSettingsRead])
  op previewTelemetryReport(): JsonObject | Problem;

  /** How many email messages of the last 30 days a provider accepted and how many ended
   * Unconfirmed: exact counts for the Instance, read-only. */
  @get
  @route("/email-figures")
  @requiresStaffPermissions(#[StaffPermission.instanceSettingsRead])
  op getEmailFigures(): StaffInstanceEmailFigures | Problem;

  /** Whether sign-up is open for the whole Instance now (ADR 0237). */
  @get
  @route("/sign-up")
  @requiresStaffPermissions(#[StaffPermission.instanceSettingsRead])
  op getSignUp(): StaffInstanceSignUp | Problem;

  /** Open or close sign-up for the whole Instance (ADR 0237) as the signed-in Staff member.
   * Recorded in the Instance audit log. Idempotent: setting the value it already has records
   * nothing. Answers the switch as it now stands. */
  @put
  @route("/sign-up")
  @requiresStaffPermissions(#[StaffPermission.instanceSettingsWrite])
  op setSignUp(@body body: StaffInstanceSignUpInput):
    | StaffInstanceSignUp
    | Problem;

  /** The default Send cap (ADR 0067) as it stands: `perDay` is null when new Workspaces get no
   * Send cap. Not found on an Instance that has no Send caps. */
  @get
  @route("/default-send-cap")
  @requiresStaffPermissions(#[StaffPermission.instanceSettingsRead])
  op getDefaultSendCap(): StaffDefaultSendCap | Problem;

  /** Set the default Send cap (ADR 0067) as the signed-in Staff member: every Workspace created
   * from now on starts with it; existing Workspaces keep theirs. Recorded in the Instance audit
   * log. Idempotent. Not found on an Instance that has no Send caps. */
  @put
  @route("/default-send-cap")
  @requiresStaffPermissions(#[StaffPermission.instanceSettingsWrite])
  op setDefaultSendCap(@body body: StaffDefaultSendCapInput):
    | StaffDefaultSendCapChange
    | Problem;

  /** Remove the default Send cap: Workspaces created from now on get no Send cap; existing
   * Workspaces keep theirs. Recorded in the Instance audit log. Idempotent. Not found on an
   * Instance that has no Send caps. */
  @delete
  @route("/default-send-cap")
  @requiresStaffPermissions(#[StaffPermission.instanceSettingsWrite])
  op clearDefaultSendCap(): StaffDefaultSendCapChange | Problem;

  /** Find live Workspaces by name or identifier for the Instance activity setting. */
  @get
  @route("/activity-workspaces")
  @requiresStaffPermissions(#[StaffPermission.instanceActivityDestinationWrite])
  op listActivityWorkspaces(@query search?: string):
    | StaffActivityWorkspaceList
    | Problem;

  /** Read the Workspace receiving Instance activity Events. */
  @get
  @route("/activity-destination")
  @requiresStaffPermissions(#[StaffPermission.instanceActivityDestinationWrite])
  op getActivityDestination(): StaffActivityDestination | Problem;

  /** Record new Instance activity Events in the selected live Workspace. A recent TOTP
   * confirmation is required. */
  @put
  @route("/activity-destination")
  @requiresStaffPermissions(#[StaffPermission.instanceActivityDestinationWrite])
  op setActivityDestination(@body body: StaffActivityDestinationInput):
    | NoContentResponse
    | Problem;

  /** Stop recording Instance activity Events. Events already recorded stay in their Workspace.
   * A recent TOTP confirmation is required. */
  @delete
  @route("/activity-destination")
  @requiresStaffPermissions(#[StaffPermission.instanceActivityDestinationWrite])
  op clearActivityDestination(): NoContentResponse | Problem;

  /** The Instance audit log (ADR 0070), newest first: the changes Staff members made to the
   * Instance's own settings */
  @list
  @get
  @route("/audit-entries")
  @requiresStaffPermissions(#[StaffPermission.instanceAuditLogRead])
  op listAuditEntries(
    ...PageQuery,

    /** Only entries recording this action. */
    @query action?: string,
  ): Page<StaffInstanceAuditEntryResource> | Problem;
}
