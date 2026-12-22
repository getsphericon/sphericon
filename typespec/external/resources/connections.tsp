using TypeSpec.Http;
using TypeSpec.OpenAPI;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;

namespace Sphericon;

/** A page of the Workspace's Connections, ordered by name with the id as the tiebreaker, with the exact totals (ADR 0342) */
@example(#{ items: #[exampleConnection], totalItems: 1, totalPages: 1 })
model ConnectionPage is NumberedPage<ConnectionResource>;

@tag("Connections")
namespace Connections {
  /** List the Workspace's Connections, ordered by name, a page at a time. Credentials are write-only. */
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
  @post
  @createsResource(ConnectionResource)
  @autoRoute
  @requiresScopes(#[ApiTokenScope.integrationsWrite])
  @effect(Effect.create)
  op create(
    ...ResourceCollectionParameters<ConnectionResource>,
    ...IdempotencyKeyHeader,
    @body body: CreateConnectionInput,
  ): Created<ConnectionResource> | ApiProblem;

  /** Read a Connection's metadata. */
  @get
  @autoRoute
  @requiresScopes(#[ApiTokenScope.integrationsRead])
  op get(...ResourceParameters<ConnectionResource>):
    | RateLimited<ConnectionResource>
    | ApiProblem;

  /** Update a Connection. New credentials are checked with the Provider like a new account's: a rejection answers 400 with a field error at `/authorization`. A rename sends none and is not checked. */
  @patch
  @autoRoute
  @requiresScopes(#[ApiTokenScope.integrationsWrite])
  @effect(Effect.change)
  op update(
    ...ResourceParameters<ConnectionResource>,
    ...MergePatchBody<UpdateConnectionInput>,
  ): RateLimited<ConnectionResource> | ApiProblem;

  /** Suspend every attached use of the Connection. Pausing a paused Connection changes nothing. */
  @post
  @action("pause")
  @autoRoute
  @requiresScopes(#[ApiTokenScope.integrationsWrite])
  @effect(Effect.change)
  op pause(...IdempotencyKeyHeader, ...ResourceParameters<ConnectionResource>):
    | RateLimited<ConnectionResource>
    | ApiProblem;

  /** Let the attached uses of the Connection run again. Resuming a Connection that is not paused changes nothing. */
  @post
  @action("resume")
  @autoRoute
  @requiresScopes(#[ApiTokenScope.integrationsWrite])
  @effect(Effect.change)
  op resume(
    ...IdempotencyKeyHeader,
    ...ResourceParameters<ConnectionResource>,
  ): RateLimited<ConnectionResource> | ApiProblem;

  /** List the account's declared topics and their delivery status. */
  @get
  @action("topic-subscriptions")
  @autoRoute
  @requiresScopes(#[ApiTokenScope.integrationsWrite])
  @effect(Effect.read)
  op listTopicSubscriptions(...ResourceParameters<ConnectionResource>):
    | RateLimited<TopicSubscriptionList>
    | ApiProblem;

  /** Reconcile a declared topic subscription with the Provider. */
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
  @post
  @action("checks")
  @autoRoute
  @requiresScopes(#[ApiTokenScope.integrationsWrite])
  @effect(Effect.read)
  op createCheck(...ResourceParameters<ConnectionResource>):
    | RateLimited<ConnectionCheck>
    | ApiProblem;

  /** List uses that must be moved or removed before deleting the Connection. */
  @get
  @action("dependencies")
  @autoRoute
  @requiresScopes(#[ApiTokenScope.integrationsRead])
  op dependencies(...ResourceParameters<ConnectionResource>):
    | RateLimited<ConnectionDependencies>
    | ApiProblem;

  /** Read the sender choices authorized for this Connection and the selected use settings. */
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
  @delete
  @autoRoute
  @requiresScopes(#[ApiTokenScope.integrationsWrite])
  @effect(Effect.remove)
  op delete(...ResourceParameters<ConnectionResource>):
    | NoContentRateLimited
    | ApiProblem;

  /** Revoke the Provider authorization for a Connection after releasing its live subscription. */
  @delete
  @action("authorization")
  @autoRoute
  @requiresScopes(#[ApiTokenScope.integrationsWrite])
  @effect(Effect.remove)
  op deleteAuthorization(...ResourceParameters<ConnectionResource>):
    | NoContentRateLimited
    | ApiProblem;

  /** Preview the fields in a page from the connected store. */
  @post
  @action("customer-import/previews")
  @autoRoute
  @requiresScopes(#[
    ApiTokenScope.integrationsWrite,
    ApiTokenScope.contactsImport
  ])
  @effect(Effect.read)
  op createCustomerImportPreview(
    ...ResourceParameters<ConnectionResource>,

    @doc("Stable Import stream identifier declared by the Data source.")
    @query
    streamId: string,

    @body body: CustomerImportPageInput,
  ): RateLimited<CustomerImportPreview> | ApiProblem;

  /** Read the saved import mode and the fields selected for manual import. */
  @get
  @action("customer-import")
  @autoRoute
  @requiresScopes(#[
    ApiTokenScope.integrationsWrite,
    ApiTokenScope.contactsImport
  ])
  op getCustomerImport(
    ...ResourceParameters<ConnectionResource>,

    @doc("Stable Import stream identifier declared by the Data source.")
    @query
    streamId: string,
  ): RateLimited<CustomerImportSettings> | ApiProblem;

  /** Save the import mode and the fields selected for manual import. The answer reads back what was saved. */
  @patch
  @action("customer-import")
  @autoRoute
  @requiresScopes(#[
    ApiTokenScope.integrationsWrite,
    ApiTokenScope.contactsImport
  ])
  @effect(Effect.change)
  op updateCustomerImport(
    ...ResourceParameters<ConnectionResource>,

    @doc("Stable Import stream identifier declared by the Data source.")
    @query
    streamId: string,

    ...MergePatchBody<SetCustomerImportInput>,
  ): RateLimited<CustomerImportSettings> | ApiProblem;

  /** Import one page of customers using the saved configuration. */
  @post
  @action("customer-import/run")
  @autoRoute
  @requiresScopes(#[
    ApiTokenScope.integrationsWrite,
    ApiTokenScope.contactsImport
  ])
  @effect(Effect.change)
  op runCustomerImport(
    ...IdempotencyKeyHeader,
    ...ResourceParameters<ConnectionResource>,

    @doc("Stable Import stream identifier declared by the Data source.")
    @query
    streamId: string,

    @body body: RunCustomerImportInput,
  ): RateLimited<CustomerImportPage> | ApiProblem;

  /** Read the saved configuration and progress of a historical Event stream. */
  @get
  @action("event-import")
  @autoRoute
  @requiresScopes(#[ApiTokenScope.integrationsWrite, ApiTokenScope.eventsWrite])
  op getEventImport(
    ...ResourceParameters<ConnectionResource>,

    @doc("Stable Import stream identifier declared by the Data source.")
    @query
    streamId: string,
  ): RateLimited<EventImportSettings> | ApiProblem;

  /** Save the configuration of a historical Event stream. */
  @patch
  @action("event-import")
  @autoRoute
  @requiresScopes(#[ApiTokenScope.integrationsWrite, ApiTokenScope.eventsWrite])
  @effect(Effect.change)
  op updateEventImport(
    ...ResourceParameters<ConnectionResource>,

    @doc("Stable Import stream identifier declared by the Data source.")
    @query
    streamId: string,

    ...MergePatchBody<SetEventImportInput>,
  ): RateLimited<EventImportSettings> | ApiProblem;

  /** Import one page of historical Events using the saved configuration. */
  @post
  @action("event-import/run")
  @autoRoute
  @requiresScopes(#[ApiTokenScope.integrationsWrite, ApiTokenScope.eventsWrite])
  @effect(Effect.change)
  op runEventImport(
    ...IdempotencyKeyHeader,
    ...ResourceParameters<ConnectionResource>,

    @doc("Stable Import stream identifier declared by the Data source.")
    @query
    streamId: string,

    @body body: RunEventImportInput,
  ): RateLimited<EventImportProgress> | ApiProblem;

  /** Read the saved progress of this store's historical order import. */
  @get
  @action("order-import")
  @autoRoute
  @requiresScopes(#[ApiTokenScope.integrationsWrite])
  op getOrderImport(
    ...ResourceParameters<ConnectionResource>,

    @doc("Stable Import stream identifier declared by the Data source.")
    @query
    streamId: string,
  ): RateLimited<OrderImportProgress> | ApiProblem;

  /** Import the next page of historical orders, resuming at the saved checkpoint. */
  @post
  @action("order-import/run")
  @autoRoute
  @requiresScopes(#[ApiTokenScope.integrationsWrite])
  @effect(Effect.change)
  op runOrderImport(
    ...IdempotencyKeyHeader,
    ...ResourceParameters<ConnectionResource>,

    @doc("Stable Import stream identifier declared by the Data source.")
    @query
    streamId: string,

    @body body: RunOrderImportInput,
  ): RateLimited<OrderImportProgress> | ApiProblem;

  /** Read a page of verified order deliveries for this Connection, newest first, with the exact totals of this Connection's deliveries (ADR 0342). */
  @list
  @get
  @action("order-events")
  @autoRoute
  @requiresScopes(#[ApiTokenScope.integrationsWrite])
  op listStoreOrderEvents(
    ...ResourceParameters<ConnectionResource>,
    ...NumberedQuery,
  ): RateLimited<StoreOrderEventHistory> | ApiProblem;

  /** Requeue a store order delivery that exhausted its processing retries. */
  @post
  // An order delivery is addressed by `{orderEventId}` and has no resource model on this surface.
  @route("/order-events/{orderEventId}/retry")
  @requiresScopes(#[ApiTokenScope.integrationsWrite])
  @effect(Effect.change)
  op retryStoreOrderEvent(
    ...IdempotencyKeyHeader,

    /** The failed order delivery ID. */
    @path orderEventId: EntityId,
  ): NoContentRateLimited | ApiProblem;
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
  authorization: #{ apiKey: "example-key", apiSecret: "example-secret" },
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
  /** Discover the effective Provider implementations on this Instance, every one in one response: a bounded set, with no cursor and no total. Connections that require browser authorization are set up in the console. */
  @get
  @requiresScopes(#[ApiTokenScope.integrationsRead])
  op list(): RateLimited<ProviderCatalogList> | ApiProblem;
}
