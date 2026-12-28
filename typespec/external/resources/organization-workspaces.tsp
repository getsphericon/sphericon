using TypeSpec.Http;

namespace Sphericon;

/** A Workspace of the Organization as an Organization token sees it (ADR 0412): its name and where
 * it stands, and none of its data */
@example(#{
  id: "1001",
  name: "Acme",
  createdAt: "2026-02-01T08:00:00Z",
  suspendedAt: null,
  discardedAt: null,
  eraseAt: null,
  revision: 1,
})
model OrganizationWorkspaceResource {
  /** The Workspace id */
  id: EntityId;

  /** The Workspace's name */
  @untrusted
  name: string;

  /** When the Workspace was created */
  createdAt: Timestamp;

  /** When it was suspended; null while it is not */
  suspendedAt: Timestamp | null;

  /** When it was deleted; null while it is live */
  discardedAt: Timestamp | null;

  /** When the data of a deleted Workspace will be erased; null while it is live */
  eraseAt: Timestamp | null;

  /** The revision of the Workspace this answer shows (ADR 0119): a rename names it in `If-Match` */
  revision: Revision;
}

/** A page of the Organization's Workspaces, ascending by id, with the exact totals (ADR 0342) */
@example(#{
  items: #[
    #{
      id: "1001",
      name: "Acme",
      createdAt: "2026-02-01T08:00:00Z",
      suspendedAt: null,
      discardedAt: null,
      eraseAt: null,
      revision: 1,
    }
  ],
  totalItems: 1,
  totalPages: 1,
})
model OrganizationWorkspacePage is NumberedPage<OrganizationWorkspaceResource>;

/** A Workspace to create in the Organization */
@example(#{ name: "Globex", ownerEmail: "ann@example.com" })
model CreateOrganizationWorkspaceInput {
  /** The Workspace's name */
  name: Name;

  /** The Organization Owner who becomes its Owner. Without one it is the person who made the token,
   * while they are an Organization Owner, and otherwise the oldest Organization Owner */
  ownerEmail?: EmailAddress;

  /** One API token of the new Workspace, returned in this answer alone. It may hold any scope but
   * `mcp:persistent_approval`. No operation makes a token for a Workspace that exists */
  apiToken?: CreateApiTokenInput;
}

/** The new Workspace, with the API token that was asked for */
@example(#{
  id: "1001",
  name: "Globex",
  createdAt: "2026-02-01T08:00:00Z",
  suspendedAt: null,
  discardedAt: null,
  eraseAt: null,
  revision: 1,
  apiToken: null,
})
model CreatedOrganizationWorkspace {
  ...OrganizationWorkspaceResource;

  /** The API token of the new Workspace with its secret, shown once; null when none was asked for */
  apiToken: CreateApiTokenResponse | null;
}

/** The body of a rename */
@example(#{ name: "Globex Europe" })
model UpdateOrganizationWorkspaceInput {
  /** The new name */
  name: Name;
}

@route("/organizations/{organizationId}/workspaces")
@tag("Organization Workspaces")
namespace OrganizationWorkspaces {
  /** List the Organization's Workspaces that are not yet erased, ascending by id, a page at a time */
  @summary("List the Organization's Workspaces")
  @list
  @get
  @requiresOrganizationScopes(#[OrganizationTokenScope.workspacesRead])
  op list(
    /** The id of the Organization the token belongs to */
    @path organizationId: EntityId,

    ...NumberedQuery,
  ): RateLimited<OrganizationWorkspacePage> | ApiProblem;

  /** Create a Workspace in the Organization, by the rules of the console. It needs an Owner, who is
   * an Organization Owner. It may answer with one API token of the new Workspace. A token's secret is
   * answered once: when the answer of a request with an `Idempotency-Key` was lost on the server, a
   * repeat answers the Workspace that request made, with a null
   * `apiToken` */
  @summary("Create a Workspace")
  @post
  @requiresOrganizationScopes(#[OrganizationTokenScope.workspacesWrite])
  @effect(Effect.create)
  op create(
    ...IdempotencyKeyHeader,

    /** The id of the Organization the token belongs to */
    @path organizationId: EntityId,

    @body body: CreateOrganizationWorkspaceInput,
  ): CreatedETagged<CreatedOrganizationWorkspace> | ApiProblem;

  /** Read a Workspace of the Organization. The answer's `ETag` is its Revision */
  @summary("Read a Workspace of the Organization")
  @get
  @route("/{workspaceId}")
  @requiresOrganizationScopes(#[OrganizationTokenScope.workspacesRead])
  op get(
    /** The id of the Organization the token belongs to */
    @path organizationId: EntityId,

    /** The id of the Workspace */
    @path workspaceId: EntityId,
  ): ETagged<OrganizationWorkspaceResource> | ApiProblem;

  /** Rename a live Workspace of the Organization. Requires `If-Match`. Recorded in the Workspace's
   * Audit log */
  @summary("Rename a Workspace")
  @patch(#{ implicitOptionality: false })
  @route("/{workspaceId}")
  @requiresOrganizationScopes(#[OrganizationTokenScope.workspacesWrite])
  @effect(Effect.change)
  op update(
    /** The id of the Organization the token belongs to */
    @path organizationId: EntityId,

    /** The id of the Workspace */
    @path workspaceId: EntityId,

    ...IfMatch,
    ...MergePatchBody<UpdateOrganizationWorkspaceInput>,
  ): ETagged<OrganizationWorkspaceResource> | ApiProblem;
}
