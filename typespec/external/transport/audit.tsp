import "../../lib/main.tsp";

// The actions, targets and entries of a Workspace's Audit log: /ui, /ui-staff and /api show the
// same, and filter by action. An entry is a template, as the Staff console names one more kind of
// actor; the actor /ui and /api share is in audit-log.tsp.

namespace Sphericon;

/** Who performed an audited change: the kinds of actor /ui, /ui-staff and /api share; the Staff console
 * spreads them and names one more */
enum AuditActorKind {
  user,
  api_token,
  organization_token,
  staff,
  system,
}

/** What an Audit entry says was done, as `<entity>.<verb>`: an action the server records on its
 * own, or the create, update or delete of an audited object */
enum AuditAction {
  /** An Ad audience was turned on, with the statement that its people may be passed on (ADR 0402). */
  adAudienceEnable: "ad_audience.enable",

  /** An Ad audience took a newer Segment version, with the statement. */
  adAudienceTakeVersion: "ad_audience.take_version",

  /** An Ad audience was turned off. */
  adAudienceTurnOff: "ad_audience.turn_off",

  /** An Ad audience was removed and its list left at the platform. */
  adAudienceLeave: "ad_audience.leave",

  /** A Warehouse feed was turned on in a Connection's database (ADR 0417). */
  warehouseFeedEnable: "warehouse_feed.enable",

  /** A Warehouse feed was paused. */
  warehouseFeedPause: "warehouse_feed.pause",

  /** A paused Warehouse feed was resumed. */
  warehouseFeedResume: "warehouse_feed.resume",

  /** The interval of a Warehouse feed was changed. */
  warehouseFeedUpdate: "warehouse_feed.update",

  /** A Warehouse feed was turned off; its tables stay in the customer's database. */
  warehouseFeedTurnOff: "warehouse_feed.turn_off",

  /** A Member had a Warehouse feed load everything again (ADR 0417). */
  warehouseFeedStartOver: "warehouse_feed.start_over",

  /** The reading of a Connection's ad spend was turned on (ADR 0427). */
  adSpendReadingEnable: "ad_spend_reading.enable",

  /** A Member chose what becomes of spend given before a Connection read it. */
  adSpendReadingSettleOverlap: "ad_spend_reading.settle_overlap",

  /** The reading of a Connection's ad spend was turned off; what it read stays. */
  adSpendReadingTurnOff: "ad_spend_reading.turn_off",

  /** Created the first API token with the bootstrap token */
  apiTokenBootstrap: "api_token.bootstrap",

  /** Changed which capabilities a Connection may use */
  connectionConfigure: "connection.configure",

  /** A provider declined Connection setup or setup could not finish */
  connectionSetupFailed: "connection.setup_failed",

  /** Requeued a failed Business event delivery */
  connectionBusinessEventDeliveryRetry: "connection.business_event_delivery_retry",

  /** Discarded a failed Business event delivery */
  connectionBusinessEventDeliveryDiscard: "connection.business_event_delivery_discard",

  /** Acknowledged a Business event delivery in Conflict */
  connectionBusinessEventDeliveryAcknowledge: "connection.business_event_delivery_acknowledge",

  /** Added a Connection */
  connectionCreate: "connection.create",

  /** Changed a Connection or replaced its authorization */
  connectionUpdate: "connection.update",

  /** Deleted a Connection */
  connectionDelete: "connection.delete",

  /** Deleted a Connection for good (it stays as history) */
  connectionDiscard: "connection.discard",

  /** Changed a member's role */
  membershipUpdate: "membership.update",

  /** Deactivated a member */
  membershipDeactivate: "membership.deactivate",

  /** Reactivated a member */
  membershipReactivate: "membership.reactivate",

  /** An Organization Owner made themself an Owner of the Workspace (ADR 0411) */
  membershipTakeOwnership: "membership.take_ownership",

  /** Deleted a member for good, or a member left */
  membershipDelete: "membership.delete",

  /** Added a member through a join domain */
  membershipDomainJoin: "membership.domain_join",

  /** Added a member through the join link */
  membershipLinkJoin: "membership.link_join",

  /** Made or replaced the join link */
  joinLinkCreate: "join_link.create",

  /** Revoked the join link */
  joinLinkRevoke: "join_link.revoke",

  /** Invited a person */
  invitationCreate: "invitation.create",

  /** Accepted an invitation */
  invitationAccept: "invitation.accept",

  /** Revoked an invitation */
  invitationRevoke: "invitation.revoke",

  /** Signed in */
  userLogin: "user.login",

  /** Linked a sign-in provider */
  userIdentityLink: "user.identity_link",

  /** Unlinked a sign-in provider */
  userIdentityUnlink: "user.identity_unlink",

  /** Verified their email */
  userEmailVerify: "user.email_verify",

  /** Changed their password */
  userPasswordChange: "user.password_change",

  /** Signed out everywhere */
  userSignOutEverywhere: "user.sign_out_everywhere",

  /** Turned on two-factor authentication */
  userSecondFactorEnroll: "user.second_factor_enroll",

  /** Turned off two-factor authentication */
  userSecondFactorDisable: "user.second_factor_disable",

  /** Reset two-factor authentication */
  userSecondFactorReset: "user.second_factor_reset",

  /** Generated new recovery codes */
  userRecoveryCodesRegenerate: "user.recovery_codes_regenerate",

  /** Used a recovery code */
  userRecoveryCodeUse: "user.recovery_code_use",

  /** Created the workspace */
  workspaceCreate: "workspace.create",

  /** Changed the workspace settings */
  workspaceUpdate: "workspace.update",

  workspaceMarketingEmailArmed: "workspace.marketing_email_armed",

  /** Deleted the workspace */
  workspaceDelete: "workspace.delete",

  /** Restored the workspace */
  workspaceRestore: "workspace.restore",

  /** Suspended the workspace */
  workspaceSuspend: "workspace.suspend",

  /** Lifted the suspension of the workspace */
  workspaceUnsuspend: "workspace.unsuspend",

  /** Exempted the workspace from the abuse detector */
  workspaceAbuseExempt: "workspace.abuse_exempt",

  /** Ended the exemption from the abuse detector */
  workspaceAbuseUnexempt: "workspace.abuse_unexempt",

  /** Changed the Send cap */
  workspaceSendCapChange: "workspace.send_cap_change",

  /** Changed the sending rules: the Frequency caps and the Sending windows */
  workspaceSendingRulesChange: "workspace.sending_rules_change",

  /** Changed the Control group: turned it on or off, changed its share or reset it */
  workspaceControlGroupChange: "workspace.control_group_change",

  /** Imported contacts */
  contactImport: "contact.import",

  /** Completed a Segment Erasure */
  segmentErasure: "segment.erasure",

  /** Completed an erasure of the contacts selected in the list */
  contactErasure: "contact.erasure",

  /** Exported contacts: one contact's data, or a segment's or every contact as CSV */
  contactExport: "contact.export",

  /** Lifted an opt-out for the customer's server, which an API token had recorded */
  unsubscribeLift: "unsubscribe.lift",

  /** Exported the audit log */
  auditLogExport: "audit_log.export",

  /** Sent a test event to a webhook endpoint */
  webhookEndpointTest: "webhook_endpoint.test",

  /** Created an API token */
  apiTokenCreate: "api_token.create",

  /** Changed an API token */
  apiTokenUpdate: "api_token.update",

  /** Deleted an API token */
  apiTokenDelete: "api_token.delete",

  /** Connected an event source for the first time */
  eventSourceCreate: "event_source.create",

  /** Changed an event source */
  eventSourceUpdate: "event_source.update",

  /** Deleted an event source */
  eventSourceDelete: "event_source.delete",

  eventSourceInputCreate: "event_source_input.create",
  eventSourceInputUpdate: "event_source_input.update",
  eventSourceInputArchive: "event_source_input.archive",
  eventSourceInputUnarchive: "event_source_input.unarchive",
  eventSourceInputDelete: "event_source_input.delete",
  eventSourceKeyCreate: "event_source_key.create",
  eventSourceKeyUpdate: "event_source_key.update",
  eventSourceKeyDelete: "event_source_key.delete",
  integrationKeyRotationCreate: "integration_key_rotation.create",
  integrationKeyRotationUpdate: "integration_key_rotation.update",
  integrationKeyRotationDelete: "integration_key_rotation.delete",

  /** Created an automation */
  automationCreate: "automation.create",

  /** Changed an automation */
  automationUpdate: "automation.update",

  /** Deleted an automation */
  automationDelete: "automation.delete",

  /** Archived an automation */
  automationArchive: "automation.archive",

  /** Unarchived an automation */
  automationUnarchive: "automation.unarchive",

  /** Published an automation: its draft went live, or its live version became active again */
  automationPublish: "automation.publish",

  /** Reverted an automation's draft */
  automationRevert: "automation.revert",

  /** Deactivated an automation */
  automationDeactivate: "automation.deactivate",

  /** Created the brand kit */
  brandKitCreate: "brand_kit.create",

  /** Changed the brand kit */
  brandKitUpdate: "brand_kit.update",

  /** Deleted the brand kit */
  brandKitDelete: "brand_kit.delete",

  /** Created a broadcast */
  broadcastCreate: "broadcast.create",

  /** Changed a broadcast */
  broadcastUpdate: "broadcast.update",

  /** Deleted a broadcast */
  broadcastDelete: "broadcast.delete",

  /** Archived a broadcast */
  broadcastArchive: "broadcast.archive",

  /** Unarchived a broadcast */
  broadcastUnarchive: "broadcast.unarchive",

  /** Created a contact */
  contactCreate: "contact.create",

  /** Changed a contact */
  contactUpdate: "contact.update",

  /** Deleted a contact */
  contactDelete: "contact.delete",

  /** Created a custom field */
  customFieldCreate: "custom_field.create",

  /** Changed a custom field */
  customFieldUpdate: "custom_field.update",

  /** Deleted a custom field */
  customFieldDelete: "custom_field.delete",

  /** Created a template */
  templateCreate: "template.create",

  /** Changed a template */
  templateUpdate: "template.update",

  /** Deleted a template */
  templateDelete: "template.delete",

  /** Placed a Staff hold */
  holdCreate: "hold.create",

  /** Changed a Staff hold */
  holdUpdate: "hold.update",

  /** Lifted a Staff hold */
  holdDelete: "hold.delete",

  /** Generated the identity secret */
  identitySecretCreate: "identity_secret.create",

  /** Regenerated the identity secret */
  identitySecretUpdate: "identity_secret.update",

  /** Deleted the identity secret */
  identitySecretDelete: "identity_secret.delete",

  /** Created an integration */
  integrationCreate: "integration.create",

  /** Changed an integration */
  integrationUpdate: "integration.update",

  /** Deleted an integration */
  integrationDelete: "integration.delete",

  /** Deleted an integration for good (it stays as history) */
  integrationDiscard: "integration.discard",

  /** Created a join domain */
  joinDomainCreate: "join_domain.create",

  /** Changed a join domain */
  joinDomainUpdate: "join_domain.update",

  /** Deleted a join domain */
  joinDomainDelete: "join_domain.delete",

  /** Created a Broadcast series (ADR 0135) */
  broadcastSeriesCreate: "broadcast_series.create",

  /** Changed a Broadcast series' draft or its name */
  broadcastSeriesUpdate: "broadcast_series.update",

  /** Deleted a Broadcast series */
  broadcastSeriesDelete: "broadcast_series.delete",

  /** Archived a Broadcast series */
  broadcastSeriesArchive: "broadcast_series.archive",

  /** Restored a Broadcast series from the archive */
  broadcastSeriesUnarchive: "broadcast_series.unarchive",

  /** Published a Broadcast series, which makes an issue at each occurrence from then on */
  broadcastSeriesPublish: "broadcast_series.publish",

  /** Dropped the draft of a Broadcast series */
  broadcastSeriesRevert: "broadcast_series.revert",

  /** Deactivated a Broadcast series */
  broadcastSeriesDeactivate: "broadcast_series.deactivate",

  /** Created an On-site form */
  onsiteFormCreate: "onsite_form.create",

  /** Changed an On-site form */
  onsiteFormUpdate: "onsite_form.update",

  /** Deleted an On-site form */
  onsiteFormDelete: "onsite_form.delete",

  /** Archived an On-site form */
  onsiteFormArchive: "onsite_form.archive",

  /** Restored an On-site form */
  onsiteFormUnarchive: "onsite_form.unarchive",

  /** Published an On-site form */
  onsiteFormPublish: "onsite_form.publish",

  /** Reverted an On-site form's draft */
  onsiteFormRevert: "onsite_form.revert",

  /** Deactivated an On-site form */
  onsiteFormDeactivate: "onsite_form.deactivate",

  /** Created a rule */
  ruleCreate: "rule.create",

  /** Changed a rule */
  ruleUpdate: "rule.update",

  /** Deleted a rule */
  ruleDelete: "rule.delete",

  /** Deleted a rule for good (its firings stay as history) */
  ruleDiscard: "rule.discard",

  /** Published a rule: its draft went live, or its live version became active again */
  rulePublish: "rule.publish",

  /** Reverted a rule's draft */
  ruleRevert: "rule.revert",

  /** Deactivated a rule */
  ruleDeactivate: "rule.deactivate",

  /** Created a segment */
  segmentCreate: "segment.create",

  /** Changed a segment */
  segmentUpdate: "segment.update",

  /** Deleted a segment */
  segmentDelete: "segment.delete",

  /** Archived a segment */
  segmentArchive: "segment.archive",

  /** Unarchived a segment */
  segmentUnarchive: "segment.unarchive",

  /** Created a sending domain */
  sendingDomainCreate: "sending_domain.create",

  /** Changed a sending domain */
  sendingDomainUpdate: "sending_domain.update",

  /** Deleted a sending domain */
  sendingDomainDelete: "sending_domain.delete",

  /** Deleted a sending domain for good (it stays as history) */
  sendingDomainDiscard: "sending_domain.discard",

  /** Created a tag */
  tagCreate: "tag.create",

  /** Changed a tag */
  tagUpdate: "tag.update",

  /** Deleted a tag */
  tagDelete: "tag.delete",

  /** Created a topic */
  topicCreate: "topic.create",

  /** Changed a topic */
  topicUpdate: "topic.update",

  /** Deleted a topic */
  topicDelete: "topic.delete",

  /** Archived a topic */
  topicArchive: "topic.archive",

  /** Unarchived a topic */
  topicUnarchive: "topic.unarchive",

  /** Created a tracking domain */
  trackingDomainCreate: "tracking_domain.create",

  /** Changed a tracking domain */
  trackingDomainUpdate: "tracking_domain.update",

  /** Deleted a tracking domain */
  trackingDomainDelete: "tracking_domain.delete",

  /** Created a webhook endpoint */
  webhookEndpointCreate: "webhook_endpoint.create",

  /** Changed a webhook endpoint */
  webhookEndpointUpdate: "webhook_endpoint.update",

  /** Deleted a webhook endpoint */
  webhookEndpointDelete: "webhook_endpoint.delete",

  /** Loaded a file of ad spend, or sent rows of it through the API */
  adSpendImport: "ad_spend.import",

  /** Undid a file of ad spend, deleting its rows */
  adSpendUndoImport: "ad_spend.undo_import",

  /** Deleted rows of ad spend */
  adSpendDelete: "ad_spend.delete",

  /** Entered by hand what a campaign spent over a period */
  adSpendEntryCreate: "ad_spend_entry.create",

  /** Corrected an entry of ad spend */
  adSpendEntryUpdate: "ad_spend_entry.update",

  /** Removed an entry of ad spend */
  adSpendEntryDelete: "ad_spend_entry.delete",

  /** Added a Result to the Results list */
  workspaceResultCreate: "workspace_result.create",

  /** Renamed, moved or changed a Result */
  workspaceResultUpdate: "workspace_result.update",

  /** Removed a Result from the Results list */
  workspaceResultDelete: "workspace_result.delete",
}

/** What an audited change was done to */
model AuditTarget {
  /** Entity type, e.g. membership */
  type: string;

  /** The target's id */
  id: string | null;

  /** Name snapshot taken when the entry was written; null for a Contact */
  name: string | null;
}

/** What the actor of an audited change acted with */
enum AuditCredentialKind {
  /** The User's own session in the app */
  session,

  /** A Personal token of the User */
  personal_token,

  /** An Agent connection: an application the User consented to, acting for them */
  agent_connection,

  /** The Workspace's API token */
  api_token,

  /** An Organization token (ADR 0412) */
  organization_token,
}

/** The credential an audited change was made with, which tells an agent from a person */
model AuditCredential {
  /** What the actor acted with; a Personal token and an Agent connection act as their User */
  kind: AuditCredentialKind;

  /** The token's id; null for a session */
  tokenId: string | null;

  /** Name snapshot of the token taken when the entry was written; null for a session */
  tokenName: string | null;

  /** An Agent connection's client name, as the client declared it when the entry was written; null for any other credential */
  @untrusted
  clientName: string | null;

  /** The host of an Agent connection client's id, known only when that id is the URL of a Client ID Metadata Document; null for a dynamically registered client and any other credential */
  @untrusted
  clientHost: string | null;
}

/** One immutable Audit entry, by the actor model of the surface that shows it */
model AuditEntryOf<Actor> {
  /** Unique identifier */
  id: EntityId;

  /** When the change happened */
  occurredAt: Timestamp;

  /** Who did it */
  actor: Actor;

  /** What the actor acted with; null for the system, a staff member and work the server does for a User */
  credential: AuditCredential | null;

  /** What was done */
  action: AuditAction;

  /** What it was done to */
  target: AuditTarget;

  /** Before/after of the changed fields; secrets appear as changed only */
  diff: JsonObject | null;

  /** Request id of the change */
  requestId: string | null;

  /** Client address of the change */
  ip: string | null;

  /** Client user agent of the change */
  userAgent: string | null;
}
