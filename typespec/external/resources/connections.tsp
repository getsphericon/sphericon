using TypeSpec.Http;
using TypeSpec.OpenAPI;

namespace Sphericon;

@example(#{ items: #[exampleConnection], nextCursor: null })
model ConnectionList is CursorPage<ConnectionResource>;

@example(#{ items: #[] })
model ProviderCatalogList is BoundedList<ProviderCatalogEntry>;

@tag("Connections")
namespace Connections {
  /** List the Workspace's Connections, newest first. Credentials are write-only. */
  @get
  @list
  @route("/connections")
  @requiresScopes(#[ApiTokenScope.integrationsRead])
  op list(...CursorQuery): RateLimited<ConnectionList> | ApiProblem;

  /** Discover the effective Provider implementations on this Instance. Connections that require browser authorization are set up in the console. */
  @get
  @route("/provider-catalog")
  @requiresScopes(#[ApiTokenScope.integrationsRead])
  op catalog(): RateLimited<ProviderCatalogList> | ApiProblem;

  /** Save an account's authorization and its first sender in one write. The credentials are checked with the Provider first: a rejection answers 400 with a field error at `/authorization`, and a check that cannot answer about the credentials does not stop the save. An account of a Provider that sends needs its first `sender`: without one the answer is 400 with a field error at `/sender`, as for a sender the Provider or its use schema refuses, and nothing is saved. An account of a Provider that sends nothing (a store, an event source) takes no sender. */
  @post
  @route("/connections")
  @requiresScopes(#[ApiTokenScope.integrationsWrite])
  @effect(Effect.create)
  op create(...IdempotencyKeyHeader, @body body: CreateConnectionInput):
    | Created<ConnectionResource>
    | ApiProblem;

  /** Read a Connection's metadata. */
  @get
  @route("/connections/{connectionId}")
  @requiresScopes(#[ApiTokenScope.integrationsRead])
  op get(
    /** The Connection ID. */
    @path connectionId: EntityId,
  ): RateLimited<ConnectionResource> | ApiProblem;

  /** Update a Connection. New credentials are checked with the Provider like a new account's: a rejection answers 400 with a field error at `/authorization`. A rename sends none and is not checked. */
  @patch
  @route("/connections/{connectionId}")
  @requiresScopes(#[ApiTokenScope.integrationsWrite])
  @effect(Effect.change)
  op update(
    /** The Connection ID. */
    @path connectionId: EntityId,

    ...MergePatchBody<UpdateConnectionInput>,
  ): RateLimited<ConnectionResource> | ApiProblem;

  /** Suspend every attached use of the Connection. Pausing a paused Connection changes nothing. */
  @post
  @route("/connections/{connectionId}/pause")
  @requiresScopes(#[ApiTokenScope.integrationsWrite])
  @effect(Effect.change)
  op pause(
    ...IdempotencyKeyHeader,

    /** The Connection ID. */
    @path connectionId: EntityId,
  ): RateLimited<ConnectionResource> | ApiProblem;

  /** Let the attached uses of the Connection run again. Resuming a Connection that is not paused changes nothing. */
  @post
  @route("/connections/{connectionId}/resume")
  @requiresScopes(#[ApiTokenScope.integrationsWrite])
  @effect(Effect.change)
  op resume(
    ...IdempotencyKeyHeader,

    /** The Connection ID. */
    @path connectionId: EntityId,
  ): RateLimited<ConnectionResource> | ApiProblem;

  /** Read where this Connection's paid order subscription stands. */
  @get
  @route("/connections/{connectionId}/order-subscription")
  @requiresScopes(#[ApiTokenScope.integrationsWrite])
  op getOrderSubscription(
    /** The Connection ID. */
    @path connectionId: EntityId,
  ): RateLimited<OrderSubscription> | ApiProblem;

  /** Register this Connection's live paid order subscription with the Provider. Registering an active subscription changes nothing. */
  @put
  @route("/connections/{connectionId}/order-subscription")
  @requiresScopes(#[ApiTokenScope.integrationsWrite])
  @effect(Effect.change)
  op putOrderSubscription(
    /** The Connection ID. */
    @path connectionId: EntityId,
  ): RateLimited<OrderSubscription> | ApiProblem;

  /** Release this Connection's live paid order subscription. Releasing an inactive subscription changes nothing. */
  @delete
  @route("/connections/{connectionId}/order-subscription")
  @requiresScopes(#[ApiTokenScope.integrationsWrite])
  @effect(Effect.remove)
  op deleteOrderSubscription(
    /** The Connection ID. */
    @path connectionId: EntityId,
  ): NoContentRateLimited | ApiProblem;

  /** Test saved account access without sending a message or changing settings. */
  @post
  @route("/connections/{connectionId}/check")
  @requiresScopes(#[ApiTokenScope.integrationsWrite])
  @effect(Effect.read)
  op check(
    /** The Connection ID. */
    @path connectionId: EntityId,
  ): RateLimited<ConnectionCheck> | ApiProblem;

  /** List uses that must be moved or removed before deleting the Connection. */
  @get
  @route("/connections/{connectionId}/dependencies")
  @requiresScopes(#[ApiTokenScope.integrationsRead])
  op dependencies(
    /** The Connection ID. */
    @path connectionId: EntityId,
  ): RateLimited<ConnectionDependencies> | ApiProblem;

  /** Read the sender choices authorized for this Connection and the selected use settings. */
  @post
  @route("/connections/{connectionId}/sender-options")
  @requiresScopes(#[ApiTokenScope.integrationsWrite])
  @effect(Effect.read)
  op senderOptions(
    /** The Connection ID. */
    @path connectionId: EntityId,

    @body body: ConnectionOptionsInput,
  ): RateLimited<ConnectionOptionsPage> | ApiProblem;

  /** Remove an unused Connection and its authorization. */
  @delete
  @route("/connections/{connectionId}")
  @requiresScopes(#[ApiTokenScope.integrationsWrite])
  @effect(Effect.remove)
  op delete(
    /** The Connection ID. */
    @path connectionId: EntityId,
  ): NoContentRateLimited | ApiProblem;

  /** Revoke the Provider authorization for a Connection after releasing its live subscription. */
  @delete
  @route("/connections/{connectionId}/authorization")
  @requiresScopes(#[ApiTokenScope.integrationsWrite])
  @effect(Effect.remove)
  op deleteAuthorization(
    /** The Connection ID. */
    @path connectionId: EntityId,
  ): NoContentRateLimited | ApiProblem;

  /** Preview the fields in a page from the connected store. */
  @post
  @route("/connections/{connectionId}/customer-import/previews")
  @requiresScopes(#[
    ApiTokenScope.integrationsWrite,
    ApiTokenScope.contactsImport
  ])
  @effect(Effect.read)
  op createCustomerImportPreview(
    /** The Connection ID. */
    @path connectionId: EntityId,

    @body body: CustomerImportPageInput,
  ): RateLimited<CustomerImportPreview> | ApiProblem;

  /** Read the saved import mode and the fields selected for manual import. */
  @get
  @route("/connections/{connectionId}/customer-import")
  @requiresScopes(#[
    ApiTokenScope.integrationsWrite,
    ApiTokenScope.contactsImport
  ])
  op getCustomerImport(
    /** The Connection ID. */
    @path connectionId: EntityId,
  ): RateLimited<CustomerImportSettings> | ApiProblem;

  /** Save the import mode and the fields selected for manual import. The answer reads back what was saved. */
  @patch
  @route("/connections/{connectionId}/customer-import")
  @requiresScopes(#[
    ApiTokenScope.integrationsWrite,
    ApiTokenScope.contactsImport
  ])
  @effect(Effect.change)
  op updateCustomerImport(
    /** The Connection ID. */
    @path connectionId: EntityId,

    ...MergePatchBody<SetCustomerImportInput>,
  ): RateLimited<CustomerImportSettings> | ApiProblem;

  /** Import one page of customers using the saved configuration. */
  @post
  @route("/connections/{connectionId}/customer-import/run")
  @requiresScopes(#[
    ApiTokenScope.integrationsWrite,
    ApiTokenScope.contactsImport
  ])
  @effect(Effect.change)
  op runCustomerImport(
    ...IdempotencyKeyHeader,

    /** The Connection ID. */
    @path connectionId: EntityId,

    @body body: CustomerImportPageInput,
  ): RateLimited<CustomerImportPage> | ApiProblem;

  /** Read the saved progress of this store's historical order import. */
  @get
  @route("/connections/{connectionId}/order-import")
  @requiresScopes(#[ApiTokenScope.integrationsWrite])
  op getOrderImport(
    /** The Connection ID. */
    @path connectionId: EntityId,
  ): RateLimited<OrderImportProgress> | ApiProblem;

  /** Import the next page of historical orders, resuming at the saved checkpoint. */
  @post
  @route("/connections/{connectionId}/order-import/run")
  @requiresScopes(#[ApiTokenScope.integrationsWrite])
  @effect(Effect.change)
  op runOrderImport(
    ...IdempotencyKeyHeader,

    /** The Connection ID. */
    @path connectionId: EntityId,
  ): RateLimited<OrderImportProgress> | ApiProblem;

  /** Read a page of verified order deliveries for this Connection, newest first. */
  @get
  @route("/connections/{connectionId}/order-events")
  @requiresScopes(#[ApiTokenScope.integrationsWrite])
  op listStoreOrderEvents(
    /** The Connection ID. */
    @path connectionId: EntityId,

    /** The cursor from the previous page, omitted for the first page. */
    @query before?: EntityId,
  ): RateLimited<StoreOrderEventHistory> | ApiProblem;

  /** Requeue a store order delivery that exhausted its processing retries. */
  @post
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
