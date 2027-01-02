// The actions of a Workspace's Audit log, from which the core's type is generated. Each surface
// declares its own enum (ADR 0331), mapped value by value, so no surface imports this file.

namespace Sphericon;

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

  /** The Instance's bootstrap token minted its one API token (ADR 0373); the actor is the system and the diff names the scopes. */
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

  /** An Owner or Admin deactivated a member, who lost access until a Reactivation (ADR 0318). */
  membershipDeactivate: "membership.deactivate",

  /** An Owner or Admin gave a Deactivated member their access back (ADR 0318). */
  membershipReactivate: "membership.reactivate",

  /** An Organization Owner made themself an Owner of the Workspace (ADR 0411), whatever their Membership there was before. */
  membershipTakeOwnership: "membership.take_ownership",

  /** A Membership was deleted: for good by an Owner or Admin, or by the User leaving (ADR 0050, ADR 0318). */
  membershipDelete: "membership.delete",

  /** A User became a member because they proved an address on a Join domain (ADR 0051); the actor is the system and the diff names the domain. */
  membershipDomainJoin: "membership.domain_join",

  /** A User became a member by following the Workspace's Join link (ADR 0317); the actor is the joiner and the diff names the link's creator. */
  membershipLinkJoin: "membership.link_join",

  /** The Workspace's Join link was made, or replaced by a new one (ADR 0317). */
  joinLinkCreate: "join_link.create",

  /** The Workspace's Join link was revoked, so nobody joins by it any more (ADR 0317). */
  joinLinkRevoke: "join_link.revoke",

  /** Invited a person */
  invitationCreate: "invitation.create",

  /** Accepted an invitation */
  invitationAccept: "invitation.accept",

  /** Revoked an invitation */
  invitationRevoke: "invitation.revoke",

  /** A successful sign-in; its diff names the method: "password" or a Sign-in provider (ADR 0048). */
  userLogin: "user.login",

  /** A Sign-in provider account was linked to the User (ADR 0048); the diff names the provider and never the subject. */
  userIdentityLink: "user.identity_link",

  /** A Sign-in provider account was unlinked from the User (ADR 0048); the diff names the provider and never the subject. */
  userIdentityUnlink: "user.identity_unlink",

  /** The User proved its email by the emailed link and set its password (ADR 0030). */
  userEmailVerify: "user.email_verify",

  /** Changed their password */
  userPasswordChange: "user.password_change",

  /** "Sign out everywhere": every session of the User ends (ADR 0020). */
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

  /** The Workspace's marketing email was armed. */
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

  /** A Staff member set, changed or cleared the Send cap (ADR 0067). */
  workspaceSendCapChange: "workspace.send_cap_change",

  /** An Owner or Admin replaced the Frequency caps and the Sending windows (ADR 0134, ADR 0137); the diff names each list that changed. */
  workspaceSendingRulesChange: "workspace.sending_rules_change",

  /** An Owner or Admin turned the Control group on or off, changed its share or reset it (ADR 0163); the diff names what changed. */
  workspaceControlGroupChange: "workspace.control_group_change",

  /** Imported contacts */
  contactImport: "contact.import",

  /** Completed a Segment Erasure */
  segmentErasure: "segment.erasure",

  /** An erasure of the Contacts selected in the Contacts list ended (ADR 0283). */
  contactErasure: "contact.erasure",

  /** A Member took Contacts out: one Contact's Data export (ADR 0021), or a Segment's or every Contact as CSV (ADR 0138), recorded as the stream starts. */
  contactExport: "contact.export",

  /** The customer's server lifted an opt-out an API token had recorded (ADR 0270): the target is the opt-out lifted, and the diff names its Channel and Sending source, never its address. */
  unsubscribeLift: "unsubscribe.lift",

  /** Exported the audit log */
  auditLogExport: "audit_log.export",

  /** A sample event was sent to a Webhook endpoint (ADR 0039): no row changes. */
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

  /** Changed a broadcast; also an edit of only a draft's content, which lives in the unaudited rows of its Variants (ADR 0152). */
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

  /** Undid a load of a file of ad spend: its rows were deleted with it */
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
