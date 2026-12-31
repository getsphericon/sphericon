import "@typespec/http";
import "./transport/live-use.tsp";

using TypeSpec.Http;

namespace Sphericon;

/** A distinction a frontend workflow needs in addition to the HTTP status and message. */
enum SiteErrorCode {
  invalidReference: "invalid_reference",
  secondFactorRequired: "second_factor_required",
  permissionRequired: "permission_required",
  emailVerificationRequired: "email_verification_required",
  migrationsPending: "migrations_pending",
  postalAddressRequired: "postal_address_required",
  consentStatementRequired: "consent_statement_required",
  confirmationEmailRequired: "confirmation_email_required",
  localTimePassed: "local_time_passed",
  unverifiedFrom: "unverified_from",
  workspaceSuspendedInOrganization: "workspace_suspended_in_organization",
  organizationTokenRequired: "organization_token_required",
  apiTokenRequired: "api_token_required",
}

/** The frontend's validation result. The HTTP response supplies the status. */
model SiteError {
  /** Messages by form field name, including bracket indexes such as `entries[0].name`. */
  fields: Record<string>;

  /** A general refusal the frontend can show to the user. */
  form?: string;

  code?: SiteErrorCode;

  /** The wait displayed on a rate-limited form. */
  retryAfter?: int32;

  /** The next time a verification email can be requested. */
  nextRequestAt?: Timestamp;

  /** Live work the user must change before removing a resource. */
  usedBy?: SiteErrorUsedBy[];

  /** Workspaces the user needs to hand over before deleting their account. */
  workspaces?: SiteErrorWorkspace[];

  /** Organizations the user is the only Organization Owner of, to hand over or delete before
   * deleting their account. */
  organizations?: SiteErrorOrganization[];
}

enum SiteErrorUsedByKind {
  ...UsedByKind,
}

model SiteErrorUsedBy {
  kind: SiteErrorUsedByKind;
  id: EntityId;
  name: string;
  count?: int32;
}

model SiteErrorWorkspace {
  id: EntityId;
  name: string;
}

model SiteErrorOrganization {
  id: EntityId;
  name: string;
}

@error
model SiteErrorResponse {
  @header contentType: "application/json";
  @header("Retry-After") retryAfter?: int32;
  @header("RateLimit") rateLimit?: string;
  @header("RateLimit-Policy") rateLimitPolicy?: string;
  @body body: SiteError;
}
