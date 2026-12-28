// `@everyOperationDeclares("scopes", "organizationScopes", "problem")`, as /api declares them, and the
// scope decorators: each rule fails on its own.
import "@typespec/http";
import "../../external/transport/scopes.tsp";
import "../../external/transport/scalars.tsp";
import "../../external/transport/errors.tsp";

using TypeSpec.Http;
using Sphericon;

@service(#{ title: "Fixture" })
@everyOperationDeclares("scopes", "organizationScopes", "problem")
namespace Fixture;

@route("/contacts")
@get
@requiresScopes(#[ApiTokenScope.contactsRead])
op contacts(): void | Problem;

@route("/me")
@get
@requiresScopes(#[])
op me(): void | Problem;

// expect-next-line: sphericon/scopes-missing
@route("/tags")
@get
op tags(): void | Problem;

/** A template's operation takes its scope from the template, as the CRUD templates do */
interface Reads<Scope extends valueof ApiTokenScope> {
  @get
  @requiresScopes(#[Scope])
  list(): void | Problem;
}

@route("/events")
interface Events extends Reads<ApiTokenScope.eventsRead> {}

// expect-next-line: sphericon/problem-missing
@route("/segments")
@get
@requiresScopes(#[ApiTokenScope.contactsRead])
op segments(): void;

// An operation of an Organization declares the scopes of an Organization token, and no other does.
@route("/organizations/{organizationId}/workspaces")
@get
@requiresOrganizationScopes(#[OrganizationTokenScope.workspacesRead])
op organizationWorkspaces(@path organizationId: string): void | Problem;

// expect-next-line: sphericon/organization-scopes-missing
@route("/organizations/{organizationId}/people")
@get
@requiresScopes(#[])
op organizationPeople(@path organizationId: string): void | Problem;

// expect-next-line: sphericon/outside-organization-scopes
@route("/topics")
@get
@requiresScopes(#[ApiTokenScope.contactsRead])
@requiresOrganizationScopes(#[OrganizationTokenScope.workspacesRead])
op topics(): void | Problem;
