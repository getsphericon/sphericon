import "../../lib/main.tsp";

namespace Sphericon;

/** A role a User may have in an Organization (ADR 0411); most have neither. An Organization Owner
 * may do what a Billing member may. */
enum OrganizationRole {
  /** The Organization Owner: its pages, people and Workspaces */
  owner: "owner",

  /** Opens Billing and nothing else */
  billingMember: "billing_member",
}

/**
 * The Organization role the operation needs (ADR 0411), as `x-required-organization-role`: the
 * least one that may call it, so `billing_member` admits an Organization Owner too. Every operation
 * with `organizationId` in its path declares one, and no other does.
 */
extern dec requiresOrganizationRole(
  target: Reflection.Operation,
  role: valueof OrganizationRole
);
