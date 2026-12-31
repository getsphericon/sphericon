import "../transport/audit-log.tsp";
import "../transport/organization-roles.tsp";

using TypeSpec.Http;

namespace Sphericon;

/** What an entry of the Organization audit log (ADR 0411) says was done */
enum OrganizationAuditAction {
  /** An Organization was renamed. */
  organizationRename: "organization.rename",

  /** A person was appointed an Organization Owner. */
  organizationOwnerAppoint: "organization.owner_appoint",

  /** A person stopped being an Organization Owner. */
  organizationOwnerRemove: "organization.owner_remove",

  /** The Organization was handed over. */
  organizationHandOver: "organization.hand_over",

  /** The Organization was deleted. */
  organizationDelete: "organization.delete",

  /** An Invitation to be a Billing member was made or renewed. */
  organizationBillingMemberInvite: "organization.billing_member_invite",

  /** Such an Invitation ended before it was accepted. */
  organizationBillingMemberInviteRevoke: "organization.billing_member_invite_revoke",

  /** A person was made a Billing member. */
  organizationBillingMemberAdd: "organization.billing_member_add",

  /** A person stopped being a Billing member. */
  organizationBillingMemberRemove: "organization.billing_member_remove",

  /** An Organization token was made. */
  organizationTokenCreate: "organization_token.create",

  /** An Organization token was revoked. */
  organizationTokenRevoke: "organization_token.revoke",

  /** An agent was connected to the Organization. */
  organizationAgentConnectionCreate: "organization_agent_connection.create",

  /** An agent connection to the Organization ended. */
  organizationAgentConnectionRevoke: "organization_agent_connection.revoke",

  /** The Organization audit log was exported. */
  organizationAuditExport: "organization_audit.export",
}

/** One immutable entry of the Organization audit log (Enterprise) */
model SiteOrganizationAuditEntry {
  /** Unique identifier */
  id: EntityId;

  /** When the change happened */
  occurredAt: Timestamp;

  /** Who did it: a User, an Organization token or the system */
  actor: AuditActor;

  /** What was done */
  action: OrganizationAuditAction;

  /** Before/after of the changed fields; a person is named, and a field that says which object the
   * entry is about may be the same on both sides */
  diff: JsonObject | null;
}

/** The values that occur in the Organization audit log, offered as the choices of its filter */
model SiteOrganizationAuditFacets {
  /** Every actor with an entry in the log, by kind, then name, then id, each with its latest name snapshot */
  actors: AuditActor[];

  /** Every action with an entry in the log, sorted */
  actions: OrganizationAuditAction[];
}

/** Filters of an Organization audit log read; every one is optional and they combine with AND */
model OrganizationAuditFilter {
  /** Only entries at or after this time */
  @query from?: Timestamp;

  /** Only entries strictly before this time */
  @query to?: Timestamp;

  /** Only entries by this kind of actor */
  @query actorKind?: AuditActorKind;

  /** Only entries by the actor with this id (a User id or an Organization token id) */
  @query actorId?: string;

  /** Only entries with exactly this action */
  @query action?: OrganizationAuditAction;
}

@route("/organizations/{organizationId}/audit-entries")
@tag("Site Organization Audit")
namespace SiteOrganizationAudit {
  /** List the Organization audit log, newest first (Enterprise; Organization Owners only) */
  @list
  @get
  @requiresOrganizationRole(OrganizationRole.owner)
  op list(
    @path organizationId: EntityId,
    ...OrganizationAuditFilter,
    ...PageQuery,
  ): Page<SiteOrganizationAuditEntry> | SiteErrorResponse;

  /** The actors and actions that occur in the Organization audit log, for its filter (Enterprise; Organization Owners only) */
  @get
  @route("/facets")
  @requiresOrganizationRole(OrganizationRole.owner)
  op facets(@path organizationId: EntityId):
    | SiteOrganizationAuditFacets
    | SiteErrorResponse;

  /** Export the Organization audit log as CSV, newest first, narrowed by the same filter as the list; recorded in the log (Enterprise; Organization Owners only) */
  @get
  @route("/export")
  @requiresOrganizationRole(OrganizationRole.owner)
  op export(@path organizationId: EntityId, ...OrganizationAuditFilter):
    | {
        @header contentType: "text/csv";
        @header contentDisposition: string;
        @body body: string;
      }
    | SiteErrorResponse;
}
