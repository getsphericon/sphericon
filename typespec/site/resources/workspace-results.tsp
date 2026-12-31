using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;

namespace Sphericon;

/** A Result of the Workspace's Results list: a name and the Events it counts (ADR 0404) */
@resource("workspace-results")
@parentResource(SiteWorkspaceResource)
model SiteWorkspaceResultResource {
  /** Unique identifier */
  @key("resultId")
  id: EntityId;

  /** The name a report shows the Result under */
  name: string;

  /** The Events the Result counts */
  matcher: ResultMatcher;

  /** Share (0-1) of the past counted while the Result is counted over it, partial until null */
  counting: float32 | null;

  /** Creation timestamp */
  createdAt: Timestamp;

  /** Last update timestamp */
  updatedAt: Timestamp;
}

/** The whole Results list of a Workspace, in its order. */
model SiteWorkspaceResultList {
  @maxItems(20)
  items: SiteWorkspaceResultResource[];
}

/** A Result as the frontend writes it: added after the others, or replacing one. */
model SiteWorkspaceResultInput {
  @minLength(1)
  name: Name;

  /** The Events the Result counts */
  matcher: ResultMatcherInput;
}

/** The ID of the Result added in the frontend. */
model SiteCreatedWorkspaceResult {
  id: EntityId;
}

/** The new order of the Results list: the id of every Result of the list, each once. */
model SiteWorkspaceResultOrderInput {
  @maxItems(20)
  ids: EntityId[];
}

/** The goals of the Workspace's Automations that may be added as Results. */
model SiteWorkspaceResultSuggestions {
  items: ResultMatcher[];
}

@tag("Site Workspace Results")
interface SiteWorkspaceResults {
  /** Read the Results list, in its order. */
  @listsResource(SiteWorkspaceResultResource)
  @get
  @autoRoute
  @requiresPermissions(#[])
  list(...ResourceCollectionParameters<SiteWorkspaceResultResource>):
    | SiteWorkspaceResultList
    | SiteErrorResponse;

  /** Add a Result after the others. */
  @createsResource(SiteWorkspaceResultResource)
  @post
  @autoRoute
  @requiresPermissions(#[Permission.resultsManage])
  create(
    ...ResourceCollectionParameters<SiteWorkspaceResultResource>,
    @body body: SiteWorkspaceResultInput,
  ):
    | {
        @statusCode statusCode: 201;
        @body body: SiteCreatedWorkspaceResult;
      }
    | SiteErrorResponse;

  /** Replace a Result's name and matcher. */
  @updatesResource(SiteWorkspaceResultResource)
  @put
  @autoRoute
  @requiresPermissions(#[Permission.resultsManage])
  update(
    ...ResourceParameters<SiteWorkspaceResultResource>,
    @body body: SiteWorkspaceResultInput,
  ): NoContentResponse | SiteErrorResponse;

  /** Remove a Result from the list. Its Events stay. */
  @deletesResource(SiteWorkspaceResultResource)
  @delete
  @autoRoute
  @requiresPermissions(#[Permission.resultsManage])
  delete(...ResourceParameters<SiteWorkspaceResultResource>):
    | NoContentResponse
    | SiteErrorResponse;

  /** Put the list in a new order. */
  @put
  @autoRoute
  @collectionAction(SiteWorkspaceResultResource, "order")
  @requiresPermissions(#[Permission.resultsManage])
  reorder(
    ...ResourceCollectionParameters<SiteWorkspaceResultResource>,
    @body body: SiteWorkspaceResultOrderInput,
  ): NoContentResponse | SiteErrorResponse;

  /** The goals of the kept Automations that may be added: those the list does not hold yet and
   * the System event policy lets a Result name. */
  @get
  @autoRoute
  @collectionAction(SiteWorkspaceResultResource, "suggestions")
  @requiresPermissions(#[])
  suggestions(...ResourceCollectionParameters<SiteWorkspaceResultResource>):
    | SiteWorkspaceResultSuggestions
    | SiteErrorResponse;
}
