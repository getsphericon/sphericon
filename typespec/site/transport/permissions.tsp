import "../../lib/main.tsp";

namespace Sphericon;

/**
 * The Permissions the operation needs (ADR 0061), as `x-required-permissions`: on /ui its
 * caller's Role must hold them in the Workspace, `#[]` for any member; on /api an Agent connection's User
 * must, beyond the token's scopes.
 */
extern dec requiresPermissions(
  target: Reflection.Operation,
  permissions: valueof Permission[]
);

/** A named action in a Workspace that a Role allows (ADR 0061, GLOSSARY "Permission"),
 * written `resource:verb` like the API token scopes. A Role is a set of them; the table
 * from Role to Permissions lives in the server, and the client reads a Membership's
 * Permissions from its Workspace instead of computing them. */
enum Permission {
  /** Invitations, Roles, removal, others' Agent connections */
  membersManage: "members:manage",

  /** The Audit log list and export */
  auditRead: "audit:read",

  /** The Audit log retention */
  auditConfigure: "audit:configure",

  /** API tokens and the Identity secret */
  tokensManage: "tokens:manage",

  /** Writing Integrations, regenerating an ingest key */
  integrationsManage: "integrations:manage",

  /** Event sources and their Keys, reads included */
  eventSourcesManage: "event_sources:manage",

  /** Webhook endpoints, reads included */
  webhooksManage: "webhooks:manage",

  /** Adding, verifying, archiving Sending domains */
  sendingDomainsManage: "sending_domains:manage",

  /** Erasure, Contact lookup by address */
  contactsErase: "contacts:erase",

  /** Merging two Contacts in the console */
  contactsMerge: "contacts:merge",

  /** Exporting Contacts */
  contactsExport: "contacts:export",

  /** Importing a CSV file of Contacts, and its refused rows' report */
  contactsImport: "contacts:import",

  /** Renaming a Custom field and changing its type */
  customFieldsManage: "custom_fields:manage",

  /** Adding and lifting Suppressions (reading them stays open) */
  suppressionsManage: "suppressions:manage",

  /** The Two-factor requirement, resetting a Second factor */
  secondFactorManage: "second_factor:manage",

  /** The Workspace name and postal address */
  workspaceUpdate: "workspace:update",

  /** The Workspace time zone */
  workspaceTimezone: "workspace:timezone",

  /** The Reporting currency, the Attribution window and the Control group */
  revenueConfigure: "revenue:configure",

  /** Adding, importing, changing and deleting ad spend (reading it stays open) (ADR 0427) */
  adSpendManage: "ad_spend:manage",

  /** The Brand kit and its starter Templates */
  brandKitManage: "brand_kit:manage",

  /** Join domains and the Domain join switch */
  joinDomainsManage: "join_domains:manage",

  /** Setting, verifying and removing Tracking domains */
  trackingDomainsManage: "tracking_domains:manage",

  /** Publishing On-site forms on customer sites */
  onsiteFormsPublish: "onsite_forms:publish",

  /** Turning Ad audiences on, syncing and turning them off (ADR 0402) */
  adAudiencesManage: "ad_audiences:manage",

  /** Adding, changing, ordering and removing the Results of the Workspace's Results list (ADR 0404) */
  resultsManage: "results:manage",

  /** Following a Hold's action link to resolve it (a member is told to ask an owner or admin) */
  holdsResolve: "holds:resolve",

  /** Deleting and restoring the Workspace */
  workspaceDelete: "workspace:delete",

  /** Granting the owner Role, changing or removing an owner, resetting an owner's Second factor */
  ownersManage: "owners:manage",

  /** Being told which version runs and of a newer release the Release check found. Held in any live
   * Workspace, it shows them across the app; the Instance's settings are the Staff console's */
  releaseRead: "release:read",
}
