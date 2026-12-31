import "@typespec/http";
import "@typespec/rest";
import "@typespec/openapi";

using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;

namespace Sphericon;

/**
 * The optional key that makes a retry of an operation that creates or acts safe (ADR 0222). It is
 * kept 24 hours per API token with a hash of the request body: a repeat answers the stored status
 * and body, the same key with another body answers `422` (`idempotency_key_reused`), and a repeat
 * while the first request still runs answers `409` (`idempotency_key_in_use`). An operation that
 * only reads takes none.
 */
model IdempotencyKeyHeader {
  /** A unique value you choose, such as a UUID */
  @header("Idempotency-Key")
  @minLength(1)
  @maxLength(255)
  idempotencyKey?: string;
}

/** The answer of a create (ADR 0222): `201`, the new resource, and in `Location` where it is read. */
model Created<Resource> {
  @statusCode statusCode: 201;

  /** The address of the new resource: a `GET` of it reads what this answers */
  @header("Location") location: string;

  ...ApiResponseHeaders;
  ...IdempotentReplayHeader;
  @body body: Resource;
}

/** The answer of a read or a write of a resource that has a Revision (ADR 0222): the resource, and
 * the Revision as its `ETag`. */
model ETagged<Resource> {
  /** The Revision of the state this answer shows, in double quotes (`"3"`): send it as `If-Match`
   * to edit what you read */
  @header("ETag") etag: string;

  ...ApiResponseHeaders;
  ...IdempotentReplayHeader;
  @body body: Resource;
}

/** The answer of a create of a resource that has a Revision (ADR 0222): `201`, the new resource,
 * where it is read in `Location` and its Revision in `ETag`. */
model CreatedETagged<Resource> {
  @statusCode statusCode: 201;

  /** The address of the new resource: a `GET` of it reads what this answer shows */
  @header("Location") location: string;

  /** The Revision of the new resource, in double quotes */
  @header("ETag") etag: string;

  ...ApiResponseHeaders;
  ...IdempotentReplayHeader;
  @body body: Resource;
}

/** The precondition of a write that names a Revision (ADR 0222, amending ADR 0119). */
model IfMatch {
  /** The `ETag` you last read (the Revision, `"3"`): `428` without it, `412` when the resource has
   * moved since */
  @header("If-Match") ifMatch: string;
}

/** The body of an update (RFC 7396, JSON Merge Patch): a field it leaves out keeps its value and
 * `null` clears it. */
model MergePatchBody<Input> {
  @header contentType: "application/merge-patch+json";
  @body body: Input;
}

/**
 * Flat, token-scoped CRUD for the external (public) API. No parent nesting —
 * `/<segment>` and `/<segment>/{<resource>Id}`. Every operation can be refused with 401
 * (bearer-token auth) and 403 (a token without the scope the operation declares,
 * ADR 0061), answered with the `ApiProblem` default response. `ReadScope` gates list and get,
 * `WriteScope` create and update. A list takes `NumberedQuery` and answers `ListPage`, a named
 * `NumberedPage` of the resource (ADR 0342). `One` and `Many` name the resource in the titles and
 * descriptions of its operations, which the reference and the MCP tools show: "a Contact", "Contacts".
 */
interface ExternalListCreate<
  Resource extends {},
  One extends valueof string,
  Many extends valueof string,
  CreateInput,
  ReadScope extends valueof ApiTokenScope,
  WriteScope extends valueof ApiTokenScope,
  ListFilter extends {} = {},
  ListPage extends {} = NumberedPage<Resource>,
  CreateAnswer extends {} = Created<Resource>
> {
  @summary("List ${Many}")
  @doc("List ${Many}, a page at a time")
  @list
  @listsResource(Resource)
  @get
  @autoRoute
  @requiresScopes(#[ReadScope])
  list(
    ...ResourceCollectionParameters<Resource>,
    ...NumberedQuery,
    ...ListFilter,
  ): RateLimited<ListPage> | ApiProblem;

  @summary("Create ${One}")
  @doc("Create ${One}")
  @createsResource(Resource)
  @post
  @autoRoute
  @requiresScopes(#[WriteScope])
  @effect(Effect.create)
  create(
    ...IdempotencyKeyHeader,
    ...ResourceCollectionParameters<Resource>,
    @body body: CreateInput,
  ): CreateAnswer | ApiProblem;
}

/** The list, create, get and conditional update of a resource whose Revision is its `ETag` (ADR
 * 0222): a read and every write that answers it carry the `ETag`, and its update is a merge `PATCH`
 * conditional on `If-Match` (`428` without it, `412` when the resource has moved). */
interface ExternalConditionalCrud<
  Resource extends {},
  One extends valueof string,
  Many extends valueof string,
  CreateInput,
  UpdateInput,
  ReadScope extends valueof ApiTokenScope,
  WriteScope extends valueof ApiTokenScope,
  ListFilter extends {} = {},
  ListPage extends {} = NumberedPage<Resource>,
  CreatedResource extends {} = Resource
>
  extends ExternalListCreate<
      Resource,
      One,
      Many,
      CreateInput,
      ReadScope,
      WriteScope,
      ListFilter,
      ListPage,
      CreatedETagged<CreatedResource>
    > {
  @summary("Read ${One}")
  @doc("Read ${One} by its id. The answer's `ETag` is its Revision")
  @readsResource(Resource)
  @get
  @autoRoute
  @requiresScopes(#[ReadScope])
  get(...ResourceParameters<Resource>): ETagged<Resource> | ApiProblem;

  @summary("Update ${One}")
  @doc("Update ${One} by JSON Merge Patch (RFC 7396): a field the body leaves out keeps its value and `null` clears it. Requires `If-Match`. The answer's `ETag` is the new Revision")
  @updatesResource(Resource)
  @patch
  @autoRoute
  @requiresScopes(#[WriteScope])
  @effect(Effect.change)
  update(
    ...ResourceParameters<Resource>,
    ...IfMatch,
    ...MergePatchBody<UpdateInput>,
  ): ETagged<Resource> | ApiProblem;
}

/** Flat external CRUD of a resource whose Revision is its `ETag` (ADR 0222), with a delete that
 * needs `DeleteScope`. A create answers `CreatedResource`: the resource, unless it says more. */
interface ExternalCrudConditional<
  Resource extends {},
  One extends valueof string,
  Many extends valueof string,
  CreateInput,
  UpdateInput,
  ReadScope extends valueof ApiTokenScope,
  WriteScope extends valueof ApiTokenScope,
  DeleteScope extends valueof ApiTokenScope,
  ListFilter extends {} = {},
  ListPage extends {} = NumberedPage<Resource>,
  CreatedResource extends {} = Resource
>
  extends ExternalConditionalCrud<
      Resource,
      One,
      Many,
      CreateInput,
      UpdateInput,
      ReadScope,
      WriteScope,
      ListFilter,
      ListPage,
      CreatedResource
    > {
  @summary("Delete ${One}")
  @doc("Delete ${One}")
  @deletesResource(Resource)
  @delete
  @autoRoute
  @requiresScopes(#[DeleteScope])
  @effect(Effect.remove)
  delete(...ResourceParameters<Resource>): NoContentRateLimited | ApiProblem;
}

/** Flat external CRUD of a resource that has an `ETag` (ADR 0222) and is archived instead of
 * deleted (ADR 0100): archiving and restoring need `WriteScope` and answer the new `ETag`; an
 * update of an archived resource is refused with 409 until it is unarchived. */
interface ExternalCrudArchivableConditional<
  Resource extends {},
  One extends valueof string,
  Many extends valueof string,
  CreateInput,
  UpdateInput,
  ReadScope extends valueof ApiTokenScope,
  WriteScope extends valueof ApiTokenScope,
  ListFilter extends ArchivedFilter = ArchivedFilter,
  ListPage extends {} = NumberedPage<Resource>
>
  extends ExternalConditionalCrud<
      Resource,
      One,
      Many,
      CreateInput,
      UpdateInput,
      ReadScope,
      WriteScope,
      ListFilter,
      ListPage
    > {
  @summary("Archive ${One}")
  @doc("Archive ${One}: it leaves the list and new work, keeps its history, and can be restored. Refused with 409 while live work uses it.")
  @action("archive")
  @autoRoute
  @requiresScopes(#[WriteScope])
  @effect(Effect.change)
  archive(...IdempotencyKeyHeader, ...ResourceParameters<Resource>):
    | ETagged<Resource>
    | ApiProblem;

  @summary("Restore ${One}")
  @doc("Restore ${One} that was archived")
  @action("unarchive")
  @autoRoute
  @requiresScopes(#[WriteScope])
  @effect(Effect.change)
  unarchive(...IdempotencyKeyHeader, ...ResourceParameters<Resource>):
    | ETagged<Resource>
    | ApiProblem;
}
