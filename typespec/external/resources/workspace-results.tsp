using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;

namespace Sphericon;

/** A Result of the Workspace's Results list: a name and the Events it counts, such as a trial started
 * or a lesson finished */
@resource("workspace-results")
@segment("workspace-results")
@example(workspaceResultExample)
model WorkspaceResultResource {
  /** Unique identifier */
  @key("resultId")
  id: EntityId;

  /** The name a report shows the Result under; unique within the list */
  name: string;

  /** The Events the Result counts */
  matcher: ResultMatcher;

  /** Share (0-1) of the past counted while a new or changed matcher is counted over it: every figure of the Result is partial until this is null */
  counting: float32 | null;

  /** The revision of the state this answer shows, which is also the `ETag` of a read or a write of this Result: an update names it in `If-Match` */
  revision: Revision;

  /** Creation timestamp */
  createdAt: Timestamp;

  /** Last update timestamp */
  updatedAt: Timestamp;
}

/** The whole Results list of the Workspace, in its order: the first Result matters most */
@example(#{ items: #[workspaceResultExample] })
model WorkspaceResultList {
  @maxItems(20)
  items: WorkspaceResultResource[];
}

/** Request body for adding a Result, which goes after the others */
@example(#{
  name: "Trial started",
  matcher: #{ selection: #{ kind: "customer", action: "Trial Started" } },
})
model CreateWorkspaceResultInput {
  /** The name a report shows the Result under; unique within the list */
  name: Name;

  /** The Events the Result counts: an Event action, narrowed if wanted by a `filter` on the Event's
   * properties. A customer action may be one the Workspace has not recorded yet. A click, an open, a
   * delivery, a reply and any other Event about a message cannot be a Result. An order Event of the
   * tracker is never counted. */
  matcher: ResultMatcherInput;
}

/** Request body for renaming a Result or changing what it counts */
@example(#{ name: "Trial of Pro" })
model UpdateWorkspaceResultInput {
  /** The name a report shows the Result under; unique within the list */
  name?: Name;

  /** The Events the Result counts, as when adding it. It replaces the whole matcher, its filter
   * included: every past figure of the Result is then counted by the new one. */
  matcher?: ResultMatcherInput;
}

/** The new order of the Results list */
@example(#{ ids: #["310"] })
model ReorderWorkspaceResultsInput {
  /** The id of every Result of the list, each once, the one that matters most first */
  @maxItems(20)
  ids: EntityId[];
}

/** The goals of the Workspace's Automations that may be added as Results */
@example(#{
  items: #[#{ selection: #{ kind: "customer", action: "Trial Started" } }],
})
model WorkspaceResultSuggestions {
  /** Matchers ready to be sent as the `matcher` of a new Result */
  items: ResultMatcher[];
}

@tag("Workspace Results")
interface WorkspaceResults {
  @summary("List Results")
  @doc("List the Workspace's Results list: every Result, in its order, in one answer")
  @listsResource(WorkspaceResultResource)
  @get
  @autoRoute
  @requiresScopes(#[ApiTokenScope.resultsRead])
  list(...ResourceCollectionParameters<WorkspaceResultResource>):
    | RateLimited<WorkspaceResultList>
    | ApiProblem;

  @summary("Add a Result")
  @doc("Add a Result to the end of the Results list. Past Events are counted in the background: figures are partial while `counting` is not null. Refused with 409 when the list already holds 20 Results (`invalid_state`) or one of the name, and with 400 when the matcher cannot be a Result's")
  @createsResource(WorkspaceResultResource)
  @post
  @autoRoute
  @requiresScopes(#[ApiTokenScope.resultsWrite])
  @effect(Effect.create)
  create(
    ...IdempotencyKeyHeader,
    ...ResourceCollectionParameters<WorkspaceResultResource>,
    @body body: CreateWorkspaceResultInput,
  ): CreatedETagged<WorkspaceResultResource> | ApiProblem;

  @summary("Read a Result")
  @doc("Read a Result by its id. The answer's `ETag` is its Revision")
  @readsResource(WorkspaceResultResource)
  @get
  @autoRoute
  @requiresScopes(#[ApiTokenScope.resultsRead])
  get(...ResourceParameters<WorkspaceResultResource>):
    | ETagged<WorkspaceResultResource>
    | ApiProblem;

  @summary("Update a Result")
  @doc("Rename a Result or change what it counts, by JSON Merge Patch (RFC 7396): a field the body leaves out keeps its value. A new name changes no figure; a new matcher counts the whole past anew, in the background (`counting`). Requires `If-Match`. The answer's `ETag` is the new Revision")
  @updatesResource(WorkspaceResultResource)
  @patch
  @autoRoute
  @requiresScopes(#[ApiTokenScope.resultsWrite])
  @effect(Effect.change)
  update(
    ...ResourceParameters<WorkspaceResultResource>,
    ...IfMatch,
    ...MergePatchBody<UpdateWorkspaceResultInput>,
  ): ETagged<WorkspaceResultResource> | ApiProblem;

  @summary("Remove a Result")
  @doc("Remove a Result from the Results list. Its figures leave the reports and its Events stay")
  @deletesResource(WorkspaceResultResource)
  @delete
  @autoRoute
  @requiresScopes(#[ApiTokenScope.resultsWrite])
  @effect(Effect.remove)
  delete(...ResourceParameters<WorkspaceResultResource>):
    | NoContentRateLimited
    | ApiProblem;

  @summary("Reorder Results")
  @doc("Put the Results list in a new order, which the reports open on and list by. Name every Result of the list once: refused with 409 (`revision_changed`) otherwise, as when the list changed since you read it. A moved Result gets a new Revision, so read it again before you update it")
  @post
  @autoRoute
  @collectionAction(WorkspaceResultResource, "reorder")
  @requiresScopes(#[ApiTokenScope.resultsWrite])
  @effect(Effect.change)
  reorder(
    ...IdempotencyKeyHeader,
    ...ResourceCollectionParameters<WorkspaceResultResource>,
    @body body: ReorderWorkspaceResultsInput,
  ): NoContentRateLimited | ApiProblem;

  @summary("Suggest Results")
  @doc("The goals of the Workspace's Automations that can be added as Results: those the list does not hold yet and that a Result may count")
  @get
  @autoRoute
  @collectionAction(WorkspaceResultResource, "suggestions")
  @requiresScopes(#[ApiTokenScope.resultsRead])
  suggestions(...ResourceCollectionParameters<WorkspaceResultResource>):
    | RateLimited<WorkspaceResultSuggestions>
    | ApiProblem;
}

/** A Result as the API shows it */
const workspaceResultExample: WorkspaceResultResource = #{
  id: "310",
  name: "Trial started",
  matcher: #{ selection: #{ kind: "customer", action: "Trial Started" } },
  counting: null,
  revision: 1,
  createdAt: "2026-03-14T09:30:00Z",
  updatedAt: "2026-03-14T09:30:00Z",
};
