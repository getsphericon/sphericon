import "@typespec/http";
import "@typespec/rest";
import "@typespec/openapi";
import "./transport/archived-filter.tsp";

using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;

namespace Sphericon;

/**
 * Declarative CRUD for a workspace-scoped resource (the Rails `resources`
 * equivalent). Instantiate once per resource; @autoRoute derives the nested
 * path from the resource's @segment and its @parentResource(SiteWorkspaceResource):
 * `/workspaces/{workspaceId}/<segment>` for the collection and
 * `/workspaces/{workspaceId}/<segment>/{<singular>Id}` for a single item. Every operation answers a
 * refusal with the `SiteErrorResponse` default response, whatever its status. `ReadPermissions` gate list
 * and get, `WritePermissions` create and update (ADR 0061; `#[]` lets any member).
 */
interface WorkspaceCrudKept<
  Resource extends {},
  CreateInput,
  UpdateInput,
  ReadPermissions extends valueof Permission[],
  WritePermissions extends valueof Permission[],
  ListFilter extends {} = {},
  Detail extends {} = Resource,
  ListItem extends {} = Resource,
  Created extends {} = Resource
> {
  /** List resources for the site UI */
  @listsResource(Resource)
  @list
  @get
  @autoRoute
  @requiresPermissions(ReadPermissions)
  list(...ResourceCollectionParameters<Resource>, ...PageQuery, ...ListFilter):
    | Page<ListItem>
    | SiteErrorResponse;

  /** Create a resource from the site UI */
  @createsResource(Resource)
  @post
  @autoRoute
  @requiresPermissions(WritePermissions)
  create(...ResourceCollectionParameters<Resource>, @body body: CreateInput):
    | {
        @statusCode statusCode: 201;
        @body body: Created;
      }
    | SiteErrorResponse;

  /** Get a resource by ID for the site UI */
  @readsResource(Resource)
  @get
  @autoRoute
  @requiresPermissions(ReadPermissions)
  get(...ResourceParameters<Resource>): Detail | SiteErrorResponse;

  /** Update a resource from the site UI */
  @updatesResource(Resource)
  @put
  @autoRoute
  @requiresPermissions(WritePermissions)
  update(...ResourceParameters<Resource>, @body body: UpdateInput):
    | Resource
    | SiteErrorResponse;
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
  ListFilter extends ArchivedFilter = ArchivedFilter,
  Detail extends {} = Resource,
  ListItem extends {} = Resource
>
  extends WorkspaceCrudKept<
      Resource,
      CreateInput,
      UpdateInput,
      ReadPermissions,
      WritePermissions,
      ListFilter,
      Detail,
      ListItem
    > {
  /** Archive a resource: it leaves the list and new work, keeps its history, and can be restored. Refused with 409 while live work uses it. */
  @action("archive")
  @autoRoute
  @requiresPermissions(WritePermissions)
  archive(...ResourceParameters<Resource>): Resource | SiteErrorResponse;

  /** Restore an archived resource */
  @action("unarchive")
  @autoRoute
  @requiresPermissions(WritePermissions)
  unarchive(...ResourceParameters<Resource>): Resource | SiteErrorResponse;
}

/**
 * Workspace-scoped CRUD with a delete, which needs `DeletePermissions`. A create that answers with
 * more than the resource names its answer as `Created`.
 */
interface WorkspaceCrud<
  Resource extends {},
  CreateInput,
  UpdateInput,
  ReadPermissions extends valueof Permission[],
  WritePermissions extends valueof Permission[],
  DeletePermissions extends valueof Permission[],
  ListFilter extends {} = {},
  ListItem extends {} = Resource,
  Created extends {} = Resource
>
  extends WorkspaceCrudKept<
      Resource,
      CreateInput,
      UpdateInput,
      ReadPermissions,
      WritePermissions,
      ListFilter,
      Resource,
      ListItem,
      Created
    > {
  /** Delete a resource from the site UI */
  @deletesResource(Resource)
  @delete
  @autoRoute
  @requiresPermissions(DeletePermissions)
  delete(...ResourceParameters<Resource>):
    | NoContentResponse
    | SiteErrorResponse;
}
