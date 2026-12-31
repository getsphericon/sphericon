// The contract decorators that name no enum of the contract (docs/agents/codegen.md, "Contract
// decorators"). Each writes the `x-*` extension the Go readers of the OpenAPI documents read;
// decorators.ts implements and checks them. The ones typed by a contract enum are declared beside
// it within each owning surface, including the permission, scope and effect decorators.
import "./decorators.ts";

namespace Sphericon;

/**
 * How an /api operation is projected as an MCP tool (ADR 0016), as `x-mcp`. Every operation is a
 * tool named by its operation id in snake_case unless it is `hidden`; `name` overrides the name.
 */
extern dec mcp(
  target: Reflection.Operation,
  tool: valueof {
    hidden?: boolean,
    name?: string,
  }
);

/** The property carries text a caller wrote, which an MCP client must treat as data (ADR 0016), as `x-untrusted` */
extern dec untrusted(target: Reflection.ModelProperty);

/**
 * The property of a System event holds a person's address or phone, or the free text of a provider or a
 * server, which may quote one, as `x-contact-address`: a Warehouse feed leaves it out, since those go in
 * its `contacts` table alone (ADR 0417)
 */
extern dec contactAddress(target: Reflection.ModelProperty);

/** A User withheld by the Two-factor requirement may still call the operation in the Workspace (ADR 0020), as `x-allowed-while-withheld` */
extern dec allowedWhileWithheld(target: Reflection.Operation);

/**
 * The operation names a Workspace in its deletion window (ADR 0043), as `x-of-deleted-workspace`: the
 * caller holds no live Membership of it, so Access loads none and the operation declares no
 * Permissions (ADR 0330). The module restores it only for one of its Owners.
 */
extern dec ofDeletedWorkspace(target: Reflection.Operation);

/**
 * The server limits the operation per client address under the policy, as `x-rate-limit`: `login`,
 * one budget every step of a login shares; `forgot_password`, the reset requests'; `signup`, Sign-up's own hourly budget; `human`, a budget
 * of its own for each public form a person submits
 */
extern dec rateLimited(
  target: Reflection.Operation,
  policy: valueof "login" | "forgot_password" | "signup" | "human"
);

/**
 * The problem code enum: its `x-statuses` lists each member that carries `@status`, with its status
 * and `generic: true` where it is also `@generic`.
 */
extern dec problemStatuses(target: Reflection.Enum);

/** The HTTP status a problem code answers with, stated once, here */
extern dec status(target: Reflection.EnumMember, status: valueof int32);

/**
 * The code a problem answers its status with when a refusal names none: one per status. A code
 * with a status of its own that is not it carries `@status` alone.
 */
extern dec generic(target: Reflection.EnumMember);

/**
 * The day a deprecated operation was deprecated and the day it goes, each written YYYY-MM-DD, as
 * `x-sunset` (ADR 0222): the server answers it with `Deprecation` (RFC 9745) and `Sunset` (RFC 8594)
 * headers. Only an operation marked `#deprecated` carries it, and every one does.
 */
extern dec sunset(
  target: Reflection.Operation,
  dates: valueof {
    deprecated: string,
    sunset: string,
  }
);

/**
 * What every operation of the surface declares, checked at compile, one or more rules. `scopes`:
 * its scopes, `#[]` for none. `workspacePermissions`: an operation with `workspaceId` in its path
 * declares its Permissions, `#[]` for any member, or is `@ofDeletedWorkspace` and declares none, and no other operation declares Permissions,
 * `@allowedWhileWithheld` or `@ofDeletedWorkspace`; one with `organizationId` in its path is an
 * Organization's, whatever else its path names. `organizationRole`: an operation with `organizationId`
 * in its path declares its Organization role, and no other does. `staffPermissions`: an operation that takes a sign-in declares its Staff
 * permissions, `#[]` for any signed-in Staff member, and one with `@useAuth(NoAuth)` declares none
 * (ADR 0230). `problem`: it returns its success type `| Problem`, the one `default`
 * response every refusal and failure is answered with (ADR 0103). `effect`: every non-GET declares
 * its Operation effect, consistent with its method and send-class scopes (ADR 0182).
 * `frontendReads`: only POSTs declare a read on the frontend surfaces.
 * `pagination`: lists use the page or cursor parameters of ADR 0342. `described`:
 * the operation and each parameter carry a description. `exemplified`: the request body and each
 * resource a success answers carry an example, on the model or as an `@opExample` (ADR 0222). `rateLimitHeaders`: every success response declares the `RateLimit` and
 * `RateLimit-Policy` headers (ADR 0222).
 */
extern dec everyOperationDeclares(
  target: Reflection.Namespace,
  ...rules: valueof (
    | "scopes"
    | "workspacePermissions"
    | "organizationRole"
    | "organizationScopes"
    | "staffPermissions"
    | "problem"
    | "siteError"
    | "frontendReads"
    | "pagination"
    | "effect"
    | "described"
    | "exemplified"
    | "rateLimitHeaders")[]
);

/**
 * The errors a client handles apart, derived from what each operation of the surface declares (ADR
 * 0344): `TooManyRequests` (`429`) on every operation that declares the rate-limit headers, and
 * `PreconditionFailed` (`412`) and `PreconditionRequired` (`428`) on every operation that takes
 * `If-Match`; the surface declares these `@error` models, each with the one problem body. The
 * operation's own `default` stays.
 */
extern dec derivedErrors(target: Reflection.Namespace);

/**
 * Every request body of the surface is a closed object at every depth (ADR 0148): a property the
 * contract does not declare is refused. A map in a body must be declared `@openMap`.
 */
extern dec closedRequestBodies(target: Reflection.Namespace);

/**
 * An object whose keys the contract does not own (ADR 0148): a map whose keys are data, such as
 * Custom field values or an Event's properties (ADR 0006), or a document another schema checks,
 * such as the email editor's or a WebAuthn response. A request body may carry any key in it.
 */
extern dec openMap(target: Reflection.Model);

/**
 * A /ui update takes the resource as read (ADR 0206): every member of `read` the update does not
 * declare (its id, revision, timestamps, what the server derives) is taken, of any value, and
 * ignored. A member the read does not have is still refused (ADR 0148).
 */
extern dec takesTheRead(target: Reflection.Model, read: Reflection.Model);
