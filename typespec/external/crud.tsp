import "@typespec/http";
import "@typespec/rest";
import "@typespec/openapi";

using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;
using TypeSpec.OpenAPI;

namespace Sphericon;

/**
 * Flat, token-scoped CRUD for the external (public) API. No parent nesting —
 * `/<segment>` and `/<segment>/{id}`. Every operation can be refused with 401
 * (bearer-token auth) and 403 (a token without the scope the operation declares,
 * ADR 0061), answered with the `Problem` default response. `ReadScope` gates list and get,
 * `WriteScope` create and update.
 */
interface ExternalCrudKept<
  Resource extends {},
  CreateInput,
  UpdateInput,
  ReadScope extends valueof ApiTokenScope,
  WriteScope extends valueof ApiTokenScope,
  ListFilter extends {} = {}
> {
  /** List resources with pagination */
  @listsResource(Resource)
  @get
  @autoRoute
  @requiresScopes(#[ReadScope])
  list(...ResourceCollectionParameters<Resource>, ...PageQuery, ...ListFilter):
    | Page<Resource>
    | Problem;

  /** Create a resource */
  @createsResource(Resource)
  @post
  @autoRoute
  @requiresScopes(#[WriteScope])
  @effect(Effect.create)
  create(...ResourceCollectionParameters<Resource>, @body body: CreateInput):
    | {
        @statusCode statusCode: 201;
        @body body: Resource;
      }
    | Problem;

  /** Get a resource by ID */
  @readsResource(Resource)
  @get
  @autoRoute
  @requiresScopes(#[ReadScope])
  get(...ResourceParameters<Resource>): Resource | Problem;

  /** Update a resource */
  @updatesResource(Resource)
  @put
  @autoRoute
  @requiresScopes(#[WriteScope])
  @effect(Effect.change)
  update(...ResourceParameters<Resource>, @body body: UpdateInput):
    | Resource
    | Problem;
}

/** Flat external CRUD of a resource that is archived instead of deleted (ADR 0100).
 * Archiving and restoring need `WriteScope`; an update of an archived resource is refused with
 * 409 until it is unarchived. A `ListFilter` declares `archived` itself, as in
 * WorkspaceCrudArchivable. */
interface ExternalCrudArchivable<
  Resource extends {},
  CreateInput,
  UpdateInput,
  ReadScope extends valueof ApiTokenScope,
  WriteScope extends valueof ApiTokenScope,
  ListFilter extends ArchivedFilter = ArchivedFilter
>
  extends ExternalCrudKept<
      Resource,
      CreateInput,
      UpdateInput,
      ReadScope,
      WriteScope,
      ListFilter
    > {
  /** Archive a resource: it leaves the list and new work, keeps its history, and can be restored. Refused with 409 while live work uses it. */
  @action("archive")
  @autoRoute
  @requiresScopes(#[WriteScope])
  @effect(Effect.change)
  archive(...ResourceParameters<Resource>): Resource | Problem;

  /** Restore an archived resource */
  @action("unarchive")
  @autoRoute
  @requiresScopes(#[WriteScope])
  @effect(Effect.change)
  unarchive(...ResourceParameters<Resource>): Resource | Problem;
}

/** Flat external CRUD with a delete, which needs `DeleteScope` (the write scope of most
 * resources; deleting a Contact erases it and needs contacts:erase). */
interface ExternalCrud<
  Resource extends {},
  CreateInput,
  UpdateInput,
  ReadScope extends valueof ApiTokenScope,
  WriteScope extends valueof ApiTokenScope,
  DeleteScope extends valueof ApiTokenScope,
  ListFilter extends {} = {}
>
  extends ExternalCrudKept<
      Resource,
      CreateInput,
      UpdateInput,
      ReadScope,
      WriteScope,
      ListFilter
    > {
  /** Delete a resource */
  @deletesResource(Resource)
  @delete
  @autoRoute
  @requiresScopes(#[DeleteScope])
  @effect(Effect.remove)
  delete(...ResourceParameters<Resource>): NoContentResponse | Problem;
}
