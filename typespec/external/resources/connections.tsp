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
  @route("/connections/{id}")
  @requiresScopes(#[ApiTokenScope.integrationsRead])
  op get(
    /** The Connection ID. */
    @path id: EntityId,
  ): RateLimited<ConnectionResource> | ApiProblem;

  /** Update a Connection. New credentials are checked with the Provider like a new account's: a rejection answers 400 with a field error at `/authorization`. A rename sends none and is not checked. */
  @put
  @route("/connections/{id}")
  @requiresScopes(#[ApiTokenScope.integrationsWrite])
  @effect(Effect.change)
  op update(
    /** The Connection ID. */
    @path id: EntityId,

    @body body: UpdateConnectionInput,
  ): RateLimited<ConnectionResource> | ApiProblem;

  /** Pause or resume all attached uses. */
  @post
  @route("/connections/{id}/set-pause")
  @requiresScopes(#[ApiTokenScope.integrationsWrite])
  @effect(Effect.change)
  op setPause(
    ...IdempotencyKeyHeader,

    /** The Connection ID. */
    @path id: EntityId,

    @body body: SetConnectionPauseInput,
  ): RateLimited<ConnectionResource> | ApiProblem;

  /** Register or release this Connection's live paid order subscription. */
  @post
  @route("/connections/{id}/set-order-subscription")
  @requiresScopes(#[ApiTokenScope.integrationsWrite])
  @effect(Effect.change)
  op setOrderSubscription(
    ...IdempotencyKeyHeader,

    /** The Connection ID. */
    @path id: EntityId,

    @body body: SetOrderSubscriptionInput,
  ): RateLimited<ConnectionResource> | ApiProblem;

  /** Test saved account access without sending a message or changing settings. */
  @post
  @route("/connections/{id}/check")
  @requiresScopes(#[ApiTokenScope.integrationsWrite])
  @effect(Effect.read)
  op check(
    /** The Connection ID. */
    @path id: EntityId,
  ): RateLimited<ConnectionCheck> | ApiProblem;

  /** List uses that must be moved or removed before deleting the Connection. */
  @get
  @route("/connections/{id}/dependencies")
  @requiresScopes(#[ApiTokenScope.integrationsRead])
  op dependencies(
    /** The Connection ID. */
    @path id: EntityId,
  ): RateLimited<ConnectionDependencies> | ApiProblem;

  /** Read the sender choices authorized for this Connection and the selected use settings. */
  @post
  @route("/connections/{id}/sender-options")
  @requiresScopes(#[ApiTokenScope.integrationsWrite])
  @effect(Effect.read)
  op senderOptions(
    /** The Connection ID. */
    @path id: EntityId,

    @body body: ConnectionOptionsInput,
  ): RateLimited<ConnectionOptionsPage> | ApiProblem;

  /** Remove an unused Connection and its authorization. */
  @delete
  @route("/connections/{id}")
  @requiresScopes(#[ApiTokenScope.integrationsWrite])
  @effect(Effect.remove)
  op delete(
    /** The Connection ID. */
    @path id: EntityId,
  ): NoContentRateLimited | ApiProblem;

  /** Revoke the Provider authorization for a Connection after releasing its live subscription. */
  @post
  @route("/connections/{id}/revoke-oauth")
  @requiresScopes(#[ApiTokenScope.integrationsWrite])
  @effect(Effect.remove)
  op revokeOAuth(
    ...IdempotencyKeyHeader,

    /** The Connection ID. */
    @path id: EntityId,
  ): NoContentRateLimited | ApiProblem;

  /** Preview the fields in a page from the connected store. */
  @post
  @route("/connections/{id}/preview-customer-import")
  @requiresScopes(#[
    ApiTokenScope.integrationsWrite,
    ApiTokenScope.contactsImport
  ])
  @effect(Effect.read)
  op previewCustomerImport(
    /** The Connection ID. */
    @path id: EntityId,

    @body body: CustomerImportPageInput,
  ): RateLimited<CustomerImportPreview> | ApiProblem;

  /** Save the import mode and the fields selected for manual import. */
  @post
  @route("/connections/{id}/set-customer-import")
  @requiresScopes(#[
    ApiTokenScope.integrationsWrite,
    ApiTokenScope.contactsImport
  ])
  @effect(Effect.change)
  op setCustomerImport(
    ...IdempotencyKeyHeader,

    /** The Connection ID. */
    @path id: EntityId,

    @body body: SetCustomerImportInput,
  ): NoContentRateLimited | ApiProblem;

  /** Import one page of customers using the saved configuration. */
  @post
  @route("/connections/{id}/run-customer-import")
  @requiresScopes(#[
    ApiTokenScope.integrationsWrite,
    ApiTokenScope.contactsImport
  ])
  @effect(Effect.change)
  op runCustomerImport(
    ...IdempotencyKeyHeader,

    /** The Connection ID. */
    @path id: EntityId,

    @body body: CustomerImportPageInput,
  ): RateLimited<CustomerImportPage> | ApiProblem;

  /** Read the saved progress of this store's historical order import. */
  @get
  @route("/connections/{id}/order-import")
  @requiresScopes(#[ApiTokenScope.integrationsWrite])
  op getOrderImport(
    /** The Connection ID. */
    @path id: EntityId,
  ): RateLimited<OrderImportProgress> | ApiProblem;

  /** Import the next page of historical orders, resuming at the saved checkpoint. */
  @post
  @route("/connections/{id}/order-import")
  @requiresScopes(#[ApiTokenScope.integrationsWrite])
  @effect(Effect.change)
  op runOrderImport(
    ...IdempotencyKeyHeader,

    /** The Connection ID. */
    @path id: EntityId,
  ): RateLimited<OrderImportProgress> | ApiProblem;

  /** Read a page of verified order deliveries for this Connection, newest first. */
  @get
  @route("/connections/{id}/order-events")
  @requiresScopes(#[ApiTokenScope.integrationsWrite])
  op listStoreOrderEvents(
    /** The Connection ID. */
    @path id: EntityId,

    /** The cursor from the previous page, omitted for the first page. */
    @query before?: EntityId,
  ): RateLimited<StoreOrderEventHistory> | ApiProblem;

  /** Requeue a store order delivery that exhausted its processing retries. */
  @post
  @route("/connections/{id}/order-events/{eventId}/retry")
  @requiresScopes(#[ApiTokenScope.integrationsWrite])
  @effect(Effect.change)
  op retryStoreOrderEvent(
    ...IdempotencyKeyHeader,

    /** The Connection ID. */
    @path id: EntityId,

    /** The failed order delivery ID. */
    @path eventId: EntityId,
  ): NoContentRateLimited | ApiProblem;
}

model ConnectionFirstSenderGenericConfig is OmitProperties<
  GenericConfigInput,
  "connectionId"
>;

/** A sender whose Connection is the one being created with it. */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union ConnectionFirstSenderConfigInput {
  generic: ConnectionFirstSenderGenericConfig,
}

/** The first sender of a new account: a sender whose Connection is the account the request creates. */
model ConnectionFirstSenderInput {
  ...OmitProperties<CreateIntegrationInput, "config" | "inbound">;
  config: ConnectionFirstSenderConfigInput;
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
  sender?: ConnectionFirstSenderInput;
}
