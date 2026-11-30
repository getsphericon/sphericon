import "@typespec/http";
import "@typespec/rest";
import "@typespec/openapi";

using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;
using TypeSpec.OpenAPI;

namespace Sphericon;

/**
 * Declarative CRUD for a workspace-scoped resource (the Rails `resources`
 * equivalent). Instantiate once per resource; @autoRoute derives the nested
 * path from the resource's @segment and its @parentResource(SiteWorkspaceResource):
 * `/workspaces/{workspaceId}/<segment>` for the collection and
 * `/workspaces/{workspaceId}/<segment>/{id}` for a single item. Every operation answers a
 * refusal with the `Problem` default response, whatever its status. `ReadPermissions` gate list
 * and get, `WritePermissions` create and update (ADR 0061; `#[]` lets any member).
 */
interface WorkspaceCrudKept<
  Resource extends {},
  CreateInput,
  UpdateInput,
  ReadPermissions extends valueof Permission[],
  WritePermissions extends valueof Permission[],
  ListFilter extends {} = {}
> {
  /** List resources for the site UI */
  @listsResource(Resource)
  @get
  @autoRoute
  @requiresPermissions(ReadPermissions)
  list(...ResourceCollectionParameters<Resource>, ...PageQuery, ...ListFilter):
    | Page<Resource>
    | Problem;

  /** Create a resource from the site UI */
  @createsResource(Resource)
  @post
  @autoRoute
  @requiresPermissions(WritePermissions)
  create(...ResourceCollectionParameters<Resource>, @body body: CreateInput):
    | {
        @statusCode statusCode: 201;
        @body body: Resource;
      }
    | Problem;

  /** Get a resource by ID for the site UI */
  @readsResource(Resource)
  @get
  @autoRoute
  @requiresPermissions(ReadPermissions)
  get(...ResourceParameters<Resource>): Resource | Problem;

  /** Update a resource from the site UI */
  @updatesResource(Resource)
  @put
  @autoRoute
  @requiresPermissions(WritePermissions)
  update(...ResourceParameters<Resource>, @body body: UpdateInput):
    | Resource
    | Problem;
}

/**
 * Workspace-scoped CRUD of a resource that is archived instead of deleted (ADR 0100): no
 * delete, an `archived` list filter, and `archive` / `unarchive` operations. Archive is
 * refused with 409 while live work uses the resource, and an update of an archived resource
 * with 409 until it is unarchived. A `ListFilter` of more filters declares `archived` itself:
 * a query parameter is named in the OpenAPI after the model that declares it, so a filter that
 * spread `ArchivedFilter` would share its parameter and its doc.
 */
interface WorkspaceCrudArchivable<
  Resource extends {},
  CreateInput,
  UpdateInput,
  ReadPermissions extends valueof Permission[],
  WritePermissions extends valueof Permission[],
  ListFilter extends ArchivedFilter = ArchivedFilter
>
  extends WorkspaceCrudKept<
      Resource,
      CreateInput,
      UpdateInput,
      ReadPermissions,
      WritePermissions,
      ListFilter
    > {
  /** Archive a resource: it leaves the list and new work, keeps its history, and can be restored. Refused with 409 while live work uses it. */
  @action("archive")
  @autoRoute
  @requiresPermissions(WritePermissions)
  archive(...ResourceParameters<Resource>): Resource | Problem;

  /** Restore an archived resource */
  @action("unarchive")
  @autoRoute
  @requiresPermissions(WritePermissions)
  unarchive(...ResourceParameters<Resource>): Resource | Problem;
}

/** Filter of a list of archivable resources */
model ArchivedFilter {
  /** true lists the archived resources instead of the kept ones; the default hides them */
  @query archived?: boolean;
}

/** Workspace-scoped CRUD with a delete, which needs `DeletePermissions`. */
interface WorkspaceCrud<
  Resource extends {},
  CreateInput,
  UpdateInput,
  ReadPermissions extends valueof Permission[],
  WritePermissions extends valueof Permission[],
  DeletePermissions extends valueof Permission[],
  ListFilter extends {} = {}
>
  extends WorkspaceCrudKept<
      Resource,
      CreateInput,
      UpdateInput,
      ReadPermissions,
      WritePermissions,
      ListFilter
    > {
  /** Delete a resource from the site UI */
  @deletesResource(Resource)
  @delete
  @autoRoute
  @requiresPermissions(DeletePermissions)
  delete(...ResourceParameters<Resource>): NoContentResponse | Problem;
}

/** Case-insensitive text search over the identifying fields of a collection */
model SiteListSearch {
  /** Text contained in the name or identifying text of a record */
  @query search?: string;
}
