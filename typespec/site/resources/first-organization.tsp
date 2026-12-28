using TypeSpec.Http;

namespace Sphericon;

/** What a signed-in User without an Organization is asked (ADR 0411). */
model SiteFirstOrganizationResource {
  /** Whether the User is to name an Organization now: they have no role in one and no
   * Workspace, and on a selfhosted Instance there is no Organization yet. Computed on each
   * read; nothing records that they were asked. */
  due: boolean;

  /** The name the field is filled in with: the company of the User's address, empty for a free
   * mailbox domain and when nothing is due */
  name: string;
}

/** The name of the User's Organization */
model SiteNameOrganizationInput {
  /** Display name: free text, not unique */
  name: Name;
}

/** Where a User who named their Organization goes next */
model SiteFirstWorkspaceResult {
  /** The first Workspace of the Organization */
  workspaceId: EntityId;
}

// A singleton of the signed-in caller (`/me`, `/session`) or a sign-in step: it has no id to `@key`, so `@autoRoute` cannot build it. The routes of its operations extend it.
@route("/me/first-organization")
@tag("Site User")
namespace SiteFirstOrganization {
  /** Read whether the User is to name an Organization, and the suggested name. */
  @get
  op get():
    | {
        @statusCode statusCode: 200;
        @body body: SiteFirstOrganizationResource;
      }
    | SiteErrorResponse;

  /** Name the Organization and make its first Workspace, in one transaction; the User is the
   * Owner of both. The Workspace is named by the server: by the company domain of the User's
   * address, else "<Organization> workspace". Sent again, it makes nothing and answers the
   * Workspace the User made. 409 when the User has no Organization to name, 403 with code
   * `email_verification_required` for an Unverified User, 400 for a blank name or one over the
   * limit. */
  @post
  op create(@body body: SiteNameOrganizationInput):
    | {
        @statusCode statusCode: 201;
        @body body: SiteFirstWorkspaceResult;
      }
    | SiteErrorResponse;
}
