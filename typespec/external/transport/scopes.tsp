import "./permissions.tsp";

namespace Sphericon;

/** The API token scopes an /api operation needs (ADR 0061), as `x-required-scopes`: a token must carry all of them, `#[]` for none */
extern dec requiresScopes(
  target: Reflection.Operation,
  scopes: valueof ApiTokenScope[]
);

/**
 * A scope enum a User grants to an Agent connection (ADR 0061, "An Agent connection belongs to a User"): its
 * `x-grant-permissions` lists every member, with the Permission a User must hold to grant it
 * where the member carries @grantedWith, and none (any member's to grant) where it does not.
 */
extern dec grantable(target: Reflection.Enum);

/** The Permission a User must hold to grant this scope of a @grantable enum */
extern dec grantedWith(
  target: Reflection.EnumMember,
  permission: valueof Permission
);

// The grantable scopes (GrantableScope, SendScope, SetupScope) are @grantable; a member that only
// a User holding a Permission may grant carries @grantedWith.

/** Scopes an OAuth client may be granted without any extra opt-in: the external
 * API's read/write vocabulary. Token management scopes are deliberately absent,
 * so a connector can never mint further credentials. */
@grantable
enum GrantableScope {
  adSpendRead: "ad_spend:read",

  @grantedWith(Permission.adSpendManage)
  adSpendWrite: "ad_spend:write",

  analyticsRead: "analytics:read",
  attentionRead: "attention:read",
  contactsRead: "contacts:read",
  contactsWrite: "contacts:write",

  @grantedWith(Permission.contactsExport)
  contactsExport: "contacts:export",

  @grantedWith(Permission.suppressionsManage)
  suppressionsWrite: "suppressions:write",

  eventsRead: "events:read",
  eventsWrite: "events:write",
  segmentsRead: "segments:read",
  segmentsWrite: "segments:write",
  topicsRead: "topics:read",
  topicsWrite: "topics:write",
  resultsRead: "results:read",

  @grantedWith(Permission.resultsManage)
  resultsWrite: "results:write",

  broadcastsRead: "broadcasts:read",
  broadcastsWrite: "broadcasts:write",
  automationsRead: "automations:read",
  automationsWrite: "automations:write",
  enrollmentsRead: "enrollments:read",
  messagesRead: "messages:read",
  templatesRead: "templates:read",
  templatesWrite: "templates:write",

  @grantedWith(Permission.webhooksManage)
  webhooksRead: "webhooks:read",

  @grantedWith(Permission.webhooksManage)
  webhooksRotate: "webhooks:rotate",

  @grantedWith(Permission.webhooksManage)
  webhooksTest: "webhooks:test",

  customFieldsRead: "custom_fields:read",

  @grantedWith(Permission.customFieldsManage)
  customFieldsWrite: "custom_fields:write",

  sendingDomainsRead: "sending_domains:read",
  trackingDomainsRead: "tracking_domains:read",
  integrationsRead: "integrations:read",
}

/** Send-class scopes (ADR 0016, "Send is a second lock"). An OAuth client gets them
 * only when the user explicitly opts in. mcp:send is the MCP-specific key: send-class
 * tools are not listed over /mcp without it, so any send-class grant brings it along.
 * mcp:persistent_approval is the Persistent approval (ADR 0365): over /mcp, a message to one address
 * goes without asking a person each time. A client cannot ask for it: the user gives it on a box of
 * its own, or puts it on an API token. */
@grantable
enum SendScope {
  emailsSend: "emails:send",
  broadcastsSend: "broadcasts:send",
  automationsPublish: "automations:publish",
  confirmationsSend: "confirmations:send",
  mcpSend: "mcp:send",
  mcpPersistentApproval: "mcp:persistent_approval",
}

/** Setup scopes (ADR 0016): they change how the Workspace sends (the Sending domains it
 * authenticates, the Tracking domain its links are on, the Integrations and the provider
 * credentials they hold) or open a standing way out for its data (a Webhook endpoint's URL and
 * the Events it receives, ADR 0132). An OAuth client
 * gets them only when it asked for them and the user ticks a box of their own for them,
 * apart from the send class: they are no send-class scope and bring no mcp:send. */
@grantable
enum SetupScope {
  @grantedWith(Permission.contactsImport)
  contactsImport: "contacts:import",

  @grantedWith(Permission.sendingDomainsManage)
  sendingDomainsWrite: "sending_domains:write",

  @grantedWith(Permission.trackingDomainsManage)
  trackingDomainsWrite: "tracking_domains:write",

  @grantedWith(Permission.integrationsManage)
  integrationsWrite: "integrations:write",

  @grantedWith(Permission.webhooksManage)
  webhooksWrite: "webhooks:write",
}

/** Scopes only an API token can hold, never an OAuth grant */
enum TokenOnlyScope {
  contactsErase: "contacts:erase",
  capturedMessagesRead: "captured_messages:read",
  capturedMessagesWrite: "captured_messages:write",
  tokensRead: "tokens:read",
  tokensWrite: "tokens:write",
  auditRead: "audit:read",
}

/** Every API token scope: the one vocabulary of the external API */
enum ApiTokenScope {
  ...GrantableScope,
  ...SendScope,
  ...SetupScope,
  ...TokenOnlyScope,
}

/** The scopes of an Organization token (ADR 0412), a vocabulary of its own that overlaps no
 * Workspace scope: an Organization token reads and writes no Workspace's data */
enum OrganizationTokenScope {
  workspacesRead: "workspaces:read",
  workspacesWrite: "workspaces:write",
  peopleRead: "people:read",
  peopleWrite: "people:write",
}

/** The Organization token scopes an /api operation of an Organization needs (ADR 0412), as
 * `x-required-organization-scopes`: every operation with `organizationId` in its path declares
 * them, and no other does */
extern dec requiresOrganizationScopes(
  target: Reflection.Operation,
  scopes: valueof OrganizationTokenScope[]
);
