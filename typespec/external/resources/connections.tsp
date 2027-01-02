using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;

namespace Sphericon;

/** A page of the Workspace's Connections, ordered by name with the id as the tiebreaker, with the exact totals (ADR 0342) */
@example(#{ items: #[exampleConnection], totalItems: 1, totalPages: 1 })
model ConnectionPage is NumberedPage<ConnectionResource>;

/** A page of the Sync runs of a stream, newest first, with the exact totals (ADR 0342) */
@example(#{ items: #[exampleSyncRun], totalItems: 1, totalPages: 1 })
model SyncRunPage is NumberedPage<SyncRun>;

@tag("Connections")
namespace Connections {
  /** List the Workspace's Connections, ordered by name, a page at a time. Credentials are write-only. */
  @summary("List Connections")
  @get
  @list
  @listsResource(ConnectionResource)
  @autoRoute
  @requiresScopes(#[ApiTokenScope.integrationsRead])
  op list(
    ...ResourceCollectionParameters<ConnectionResource>,
    ...NumberedQuery,
  ): RateLimited<ConnectionPage> | ApiProblem;

  /** Save an account's authorization and its first sender in one write. The credentials are checked with the Provider first: a rejection answers 400 with a field error at `/authorization`, and a check that cannot answer about the credentials does not stop the save. An account of a Provider that sends needs its first `sender`: without one the answer is 400 with a field error at `/sender`, as for a sender the Provider or its use schema refuses, and nothing is saved. An account of a Provider that sends nothing (a store, an event source) takes no sender. */
  @summary("Create a Connection")
  @post
  @createsResource(ConnectionResource)
  @autoRoute
  @requiresScopes(#[ApiTokenScope.integrationsWrite])
  @effect(Effect.create)
  op create(
    ...ResourceCollectionParameters<ConnectionResource>,
    ...IdempotencyKeyHeader,
    @body body: CreateConnectionInput,
  ): CreatedETagged<ConnectionResource> | ApiProblem;

  /** Read a Connection's metadata. */
  @summary("Read a Connection")
  @get
  @autoRoute
  @requiresScopes(#[ApiTokenScope.integrationsRead])
  op get(...ResourceParameters<ConnectionResource>):
    | ETagged<ConnectionResource>
    | ApiProblem;

  /** Update a Connection. New credentials are checked with the Provider like a new account's: a rejection answers 400 with a field error at `/authorization`. A rename sends none and is not checked. Requires `If-Match` with the `ETag` you last read. */
  @summary("Update a Connection")
  @patch
  @autoRoute
  @requiresScopes(#[ApiTokenScope.integrationsWrite])
  @effect(Effect.change)
  op update(
    ...ResourceParameters<ConnectionResource>,
    ...IfMatch,
    ...MergePatchBody<UpdateConnectionInput>,
  ): ETagged<ConnectionResource> | ApiProblem;

  /** Suspend every attached use of the Connection. Pausing a paused Connection changes nothing. */
  @summary("Pause a Connection")
  @post
  @action("pause")
  @autoRoute
  @requiresScopes(#[ApiTokenScope.integrationsWrite])
  @effect(Effect.change)
  op pause(...IdempotencyKeyHeader, ...ResourceParameters<ConnectionResource>):
    | ETagged<ConnectionResource>
    | ApiProblem;

  /** Let the attached uses of the Connection run again. Resuming a Connection that is not paused changes nothing. The Business event deliveries it kept are processed, which can start an Automation that sends, so an Agent connection also needs the mcp:send scope when there are any. */
  @summary("Resume a Connection")
  @post
  @action("resume")
  @autoRoute
  @requiresScopes(#[ApiTokenScope.integrationsWrite])
  @effect(Effect.change)
  op resume(
    ...IdempotencyKeyHeader,
    ...ResourceParameters<ConnectionResource>,
  ): ETagged<ConnectionResource> | ApiProblem;

  /** List the account's declared topics and their delivery status. */
  @summary("List a Connection's topic subscriptions")
  @get
  @action("topic-subscriptions")
  @autoRoute
  @requiresScopes(#[ApiTokenScope.integrationsWrite])
  @effect(Effect.read)
  op listTopicSubscriptions(...ResourceParameters<ConnectionResource>):
    | RateLimited<TopicSubscriptionList>
    | ApiProblem;

  /** Reconcile a declared topic subscription with the Provider. */
  @summary("Update a Connection's topic subscription")
  @patch
  @autoRoute
  @requiresScopes(#[ApiTokenScope.integrationsWrite])
  @effect(Effect.change)
  op updateTopicSubscription(
    ...ResourceParameters<ConnectionResource>,

    /** The topic identifier declared by the Provider. */
    @segment("topic-subscriptions")
    @path
    topicId: string,

    ...MergePatchBody<TopicSubscriptionChange>,
  ): RateLimited<TopicSubscription> | ApiProblem;

  /** Test saved account access without sending a message or changing settings. */
  @summary("Check a Connection")
  @post
  @action("checks")
  @autoRoute
  @requiresScopes(#[ApiTokenScope.integrationsWrite])
  @effect(Effect.read)
  op createCheck(...ResourceParameters<ConnectionResource>):
    | RateLimited<ConnectionCheck>
    | ApiProblem;

  /** List uses that must be moved or removed before deleting the Connection. */
  @summary("List what uses a Connection")
  @get
  @action("dependencies")
  @autoRoute
  @requiresScopes(#[ApiTokenScope.integrationsRead])
  op dependencies(...ResourceParameters<ConnectionResource>):
    | RateLimited<ConnectionDependencies>
    | ApiProblem;

  /** Read the sender choices authorized for this Connection and the selected use settings. */
  @summary("Read a Connection's sender options")
  @post
  @action("sender-options")
  @autoRoute
  @requiresScopes(#[ApiTokenScope.integrationsWrite])
  @effect(Effect.read)
  op senderOptions(
    ...ResourceParameters<ConnectionResource>,
    @body body: ConnectionOptionsInput,
  ): RateLimited<ConnectionOptionsPage> | ApiProblem;

  /** Remove an unused Connection and its authorization. */
  @summary("Delete a Connection")
  @delete
  @autoRoute
  @requiresScopes(#[ApiTokenScope.integrationsWrite])
  @effect(Effect.remove)
  op delete(...ResourceParameters<ConnectionResource>):
    | NoContentRateLimited
    | ApiProblem;

  /** Revoke the Provider authorization for a Connection after releasing its live subscription. */
  @summary("Revoke a Connection's authorization")
  @delete
  @action("authorization")
  @autoRoute
  @requiresScopes(#[ApiTokenScope.integrationsWrite])
  @effect(Effect.remove)
  op deleteAuthorization(...ResourceParameters<ConnectionResource>):
    | NoContentRateLimited
    | ApiProblem;
}

/** An Import stream of a Connection, named by the stable identifier its Data source declares. */
@resource("import-streams")
@segment("import-streams")
model ConnectionImportStream {
  /** Stable Import stream identifier declared by the Data source. */
  @key("streamId")
  id: string;
}

@@parentResource(ConnectionImportStream, ConnectionResource);

/** The import of one stream of a Connection: a background run of the app that reads it page by page
 * (ADR 0350). Every operation takes `integrations:write`; a stream of customers also takes
 * `contacts:import` and a stream of Events `events:write`. */
@tag("Connections")
namespace StreamImports {
  /** Read the saved configuration of an import and the progress of its run, whoever started it. A stream of customers also takes `contacts:import` and a stream of Events `events:write`; a stream the Provider no longer offers takes both. */
  @summary("Read an import")
  @segment("import")
  @get
  @autoRoute
  @requiresScopes(#[ApiTokenScope.integrationsWrite])
  op get(...ResourceParameters<ConnectionImportStream>):
    | RateLimited<StreamImport>
    | ApiProblem;

  /** Save what the import reads. Changed settings stop a run and forget its position. A stream of customers also takes `contacts:import` and a stream of Events `events:write`. */
  @summary("Update an import")
  @segment("import")
  @patch
  @autoRoute
  @requiresScopes(#[ApiTokenScope.integrationsWrite])
  @effect(Effect.change)
  op update(
    ...ResourceParameters<ConnectionImportStream>,
    ...MergePatchBody<SetStreamImportInput>,
  ): RateLimited<StreamImport> | ApiProblem;

  /** Start a run from the beginning with the saved configuration and answer at once; poll the import for its progress. Refused with `409` while one runs. A stream of customers also takes `contacts:import` and a stream of Events `events:write`. */
  @summary("Start an import")
  @action("import/start")
  @post
  @autoRoute
  @requiresScopes(#[ApiTokenScope.integrationsWrite])
  @effect(Effect.change)
  op start(
    ...IdempotencyKeyHeader,
    ...ResourceParameters<ConnectionImportStream>,
  ): RateLimited<StreamImport> | ApiProblem;

  /** Stop reading until resumed; the position is kept. Pausing an import that does not run changes nothing. A stream of customers also takes `contacts:import` and a stream of Events `events:write`. */
  @summary("Pause an import")
  @action("import/pause")
  @post
  @autoRoute
  @requiresScopes(#[ApiTokenScope.integrationsWrite])
  @effect(Effect.change)
  op pause(
    ...IdempotencyKeyHeader,
    ...ResourceParameters<ConnectionImportStream>,
  ): RateLimited<StreamImport> | ApiProblem;

  /** Go on from the saved position of a paused or failed run. Resuming one that runs changes nothing. A stream of customers also takes `contacts:import` and a stream of Events `events:write`. */
  @summary("Resume an import")
  @action("import/resume")
  @post
  @autoRoute
  @requiresScopes(#[ApiTokenScope.integrationsWrite])
  @effect(Effect.change)
  op resume(
    ...IdempotencyKeyHeader,
    ...ResourceParameters<ConnectionImportStream>,
  ): RateLimited<StreamImport> | ApiProblem;

  /** List the Sync runs of a stream, newest first: its imports and its reconciliations (ADR 0350). A run is removed 30 days after it finished. A stream of customers also takes `contacts:import` and a stream of Events `events:write`. */
  @summary("List a stream's Sync runs")
  @segment("sync-runs")
  @get
  @list
  @autoRoute
  @requiresScopes(#[ApiTokenScope.integrationsWrite])
  op listSyncRuns(
    ...ResourceParameters<ConnectionImportStream>,
    ...NumberedQuery,
  ): RateLimited<SyncRunPage> | ApiProblem;

  /** Preview the fields in a page of a stream of customers. */
  @summary("Preview an import's fields")
  @action("import/previews")
  @post
  @autoRoute
  @requiresScopes(#[
    ApiTokenScope.integrationsWrite,
    ApiTokenScope.contactsImport
  ])
  @effect(Effect.read)
  op createPreview(
    ...ResourceParameters<ConnectionImportStream>,
    @body body: CustomerImportPageInput,
  ): RateLimited<CustomerImportPreview> | ApiProblem;
}

model FirstSenderGenericConfig is OmitProperties<
  GenericConfigInput,
  "connectionId"
>;

/** A sender whose Connection is the one being created with it. */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union FirstSenderConfigInput {
  generic: FirstSenderGenericConfig,
}

/** The first sender of a new account: a sender whose Connection is the account the request creates. */
model FirstSenderInput {
  ...OmitProperties<CreateIntegrationInput, "config" | "inbound">;
  config: FirstSenderConfigInput;
}

/** Authorize a Provider account and save its first sender in one write. Later senders of the account are added with `POST /integrations`. */
@example(#{
  name: "SMS account",
  providerId: "example-sms",
  authorization: #{
    values: #{ accountId: "example-account" },
    secrets: #{ apiKey: "example-key" },
  },
  sender: #{
    name: "Support",
    config: #{
      kind: "generic",
      providerId: "example-sms",
      channel: IntegrationChannel.sms,
      values: #{ from: "+12025550123" },
    },
  },
})
model CreateConnectionInput {
  ...AuthorizeConnectionInput;
  sender?: FirstSenderInput;
}

@example(#{ items: #[] })
model ProviderCatalogList is BoundedList<ProviderCatalogEntry>;

// A catalogue computed from what the Instance supports: no id to `@key`, no read by id.
@route("/providers")
@tag("Providers")
namespace Providers {
  /** Discover the effective Provider implementations on this Instance, every one in one response: a bounded set, with no cursor and no total. Connections that require browser authorization are set up in the app. */
  @summary("List Providers")
  @get
  @requiresScopes(#[ApiTokenScope.integrationsRead])
  op list(): RateLimited<ProviderCatalogList> | ApiProblem;
}
