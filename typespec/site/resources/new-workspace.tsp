import "@typespec/http";

using TypeSpec.Http;

namespace Sphericon;

/** An Organization a new Workspace may go to */
model SiteNewWorkspaceOrganization {
  /** The Organization id */
  id: EntityId;

  /** The Organization's name */
  name: string;
}

/** What the creation of a Workspace asks the signed-in User besides its name (ADR 0411). Nothing
 * on a `selfhosted` Instance, which has one Organization. */
model SiteNewWorkspaceResource {
  /** The Organizations the User is an Organization Owner of; the User chooses when there are
   * several */
  organizations: SiteNewWorkspaceOrganization[];

  /** Whether the User owns none, and so names an Organization of their own */
  organizationNameRequired: boolean;

  /** The name the field is filled in with: the company of the User's address, else empty */
  organizationName: string;
}

// A singleton of the signed-in caller (`/me`): it has no id to `@key`.
@route("/me/new-workspace")
@tag("Site User")
namespace SiteNewWorkspace {
  /** Read what the creation of a Workspace asks the User. */
  @get
  op get():
    | {
        @statusCode statusCode: 200;
        @body body: SiteNewWorkspaceResource;
      }
    | SiteErrorResponse;
}
