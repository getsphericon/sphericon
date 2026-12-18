using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;
using TypeSpec.OpenAPI;

namespace Sphericon;

@@parentResource(ConnectionResource, SiteWorkspaceResource);

/** Read-only account authorization metadata recorded by the provider. */
model ConnectionOAuthMetadata {
  @untrusted
  account: string;

  /** Whether credentials are stored for the account. */
  hasAuthorization: boolean;

  /** Permissions returned by the provider when it last issued credentials. */
  grantedScopes: string[];
}

model ConnectionDetails {
  ...ConnectionResource;

  /** Present for a Connection tied to an OAuth account. */
  oauthMetadata?: ConnectionOAuthMetadata;
}

@tag("Site Connections")
namespace SiteConnections {
  /** List the Workspace's Connections. */
  @listsResource(ConnectionResource)
  @get
  @autoRoute
  @requiresPermissions(#[])
  op list(...ResourceCollectionParameters<ConnectionResource>):
    | {
        @statusCode statusCode: 200;
        @body body: ConnectionResource[];
      }
    | Problem;

  /** Save an account's authorization. The credentials are checked with the Provider first: a rejection answers 400 with a field error at `/authorization`, and a check that cannot answer about the credentials does not stop the save. */
  @createsResource(ConnectionResource)
  @post
  @autoRoute
  @requiresPermissions(#[Permission.integrationsManage])
  op create(
    ...ResourceCollectionParameters<ConnectionResource>,
    @body body: CreateConnectionInput,
  ):
    | {
        @statusCode statusCode: 201;
        @body body: ConnectionResource;
      }
    | Problem;

  /** Read a Connection's metadata. */
  @readsResource(ConnectionResource)
  @get
  @autoRoute
  @requiresPermissions(#[])
  op get(...ResourceParameters<ConnectionResource>):
    | ConnectionDetails
    | Problem;

  /** Update a Connection. New credentials are checked with the Provider like a new account's: a rejection answers 400 with a field error at `/authorization`. A rename sends none and is not checked. */
  @updatesResource(ConnectionResource)
  @put
  @autoRoute
  @requiresPermissions(#[Permission.integrationsManage])
  op update(
    ...ResourceParameters<ConnectionResource>,
    @body body: UpdateConnectionInput,
  ): ConnectionResource | Problem;

  /** Pause or resume all attached uses. */
  @action("set-pause")
  @post
  @autoRoute
  @requiresPermissions(#[Permission.integrationsManage])
  op setPause(
    ...ResourceParameters<ConnectionResource>,
    @body body: SetConnectionPauseInput,
  ): ConnectionResource | Problem;

  /** Register or release this Connection's live paid order subscription. */
  @action("set-order-subscription")
  @post
  @autoRoute
  @requiresPermissions(#[Permission.integrationsManage])
  op setOrderSubscription(
    ...ResourceParameters<ConnectionResource>,
    @body body: SetOrderSubscriptionInput,
  ): ConnectionResource | Problem;

  /** Test saved account access without sending a message or changing settings. */
  @action("check")
  @post
  @autoRoute
  @requiresPermissions(#[Permission.integrationsManage])
  op check(...ResourceParameters<ConnectionResource>):
    | ConnectionCheck
    | Problem;

  /** List uses that must be moved or removed before deleting the Connection. */
  @segment("dependencies")
  @get
  @autoRoute
  @requiresPermissions(#[])
  op dependencies(...ResourceParameters<ConnectionResource>):
    | ConnectionDependencies
    | Problem;

  /** Read the sender choices authorized for this Connection and the selected use settings. */
  @action("sender-options")
  @post
  @autoRoute
  @requiresPermissions(#[Permission.integrationsManage])
  op senderOptions(
    ...ResourceParameters<ConnectionResource>,
    @body body: ConnectionOptionsInput,
  ): ConnectionOptionsPage | Problem;

  /** Remove an unused Connection and its authorization. */
  @deletesResource(ConnectionResource)
  @delete
  @autoRoute
  @requiresPermissions(#[Permission.integrationsManage])
  op delete(...ResourceParameters<ConnectionResource>):
    | NoContentResponse
    | Problem;
}

/** Relative endpoints for configuring and testing a platform's Event source. */
model SiteEventSourcePaths {
  delivery: string;
  testAuth: string;
  testDelivery: string;
}

model SiteProviderCatalogEntry {
  ...ProviderCatalogEntry;

  /** SHA-256 of the catalog PNG, empty when the adapter has no usable logo. */
  logoHash: string;

  eventSourcePaths?: SiteEventSourcePaths;
}

namespace SiteConnections {
  /** Fetch an installed adapter's catalog logo. */
  @route("/workspaces/{workspaceId}/provider-catalog/logos/{hash}")
  @get
  @requiresPermissions(#[])
  op logo(
    @path workspaceId: EntityId,
    @path hash: string,
    @header("If-None-Match") ifNoneMatch?: string,
  ):
    | {
        @statusCode statusCode: 200;
        @header contentType: "image/png";
        @header("Cache-Control") cacheControl: string;
        @header("ETag") etag: string;
        @body body: bytes;
      }
    | {
        @statusCode statusCode: 304;
        @header("Cache-Control") cacheControl: string;
        @header("ETag") etag: string;
      }
    | Problem;

  /** Discover the effective Provider implementations on this Instance. */
  @route("/workspaces/{workspaceId}/provider-catalog")
  @get
  @requiresPermissions(#[])
  op catalog(@path workspaceId: EntityId):
    | {
        @statusCode statusCode: 200;
        @body body: SiteProviderCatalogEntry[];
      }
    | Problem;
}

/** Start a new Provider authorization or reauthorize a Connection. */
model SiteStartConnectionOAuthInput {
  providerId: string;
  name: string;
  account: string;
  connectionId?: EntityId;
}

model SiteConnectionOAuthRedirect {
  authorizationUrl: string;
}

model SiteCompleteConnectionOAuthInput {
  /** The original query string from the Provider redirect, including its signature. */
  callbackQuery: string;
}

namespace SiteConnections {
  @route("/workspaces/{workspaceId}/connection-oauth/start")
  @post
  @requiresPermissions(#[Permission.integrationsManage])
  op startOAuth(
    @path workspaceId: EntityId,
    @body body: SiteStartConnectionOAuthInput,
  ): SiteConnectionOAuthRedirect | Problem;

  @route("/workspaces/{workspaceId}/connection-oauth/complete")
  @post
  @requiresPermissions(#[Permission.integrationsManage])
  op completeOAuth(
    @path workspaceId: EntityId,
    @body body: SiteCompleteConnectionOAuthInput,
  ): ConnectionResource | Problem;

  @action("revoke-oauth")
  @post
  @autoRoute
  @requiresPermissions(#[Permission.integrationsManage])
  op revokeOAuth(...ResourceParameters<ConnectionResource>):
    | NoContentResponse
    | Problem;
}

namespace SiteConnections {
  /** Preview the fields in a page from the connected store. */
  @action("preview-customer-import")
  @post
  @autoRoute
  @requiresPermissions(#[
    Permission.integrationsManage,
    Permission.contactsImport
  ])
  op previewCustomerImport(
    ...ResourceParameters<ConnectionResource>,
    @body body: CustomerImportPageInput,
  ): CustomerImportPreview | Problem;

  /** Save the import mode and the fields selected for manual import. */
  @action("set-customer-import")
  @post
  @autoRoute
  @requiresPermissions(#[
    Permission.integrationsManage,
    Permission.contactsImport
  ])
  op setCustomerImport(
    ...ResourceParameters<ConnectionResource>,
    @body body: SetCustomerImportInput,
  ): NoContentResponse | Problem;

  /** Import one page of customers using the saved configuration. */
  @action("run-customer-import")
  @post
  @autoRoute
  @requiresPermissions(#[
    Permission.integrationsManage,
    Permission.contactsImport
  ])
  op runCustomerImport(
    ...ResourceParameters<ConnectionResource>,
    @body body: CustomerImportPageInput,
  ): CustomerImportPage | Problem;
}

namespace SiteConnections {
  /** Read the saved progress of this store's historical order import. */
  @route("/workspaces/{workspaceId}/connections/{id}/order-import")
  @get
  @requiresPermissions(#[Permission.integrationsManage])
  op getOrderImport(...ResourceParameters<ConnectionResource>):
    | OrderImportProgress
    | Problem;

  /** Import the next page of historical orders, resuming at the saved checkpoint. */
  @route("/workspaces/{workspaceId}/connections/{id}/order-import")
  @post
  @requiresPermissions(#[Permission.integrationsManage])
  op runOrderImport(...ResourceParameters<ConnectionResource>):
    | OrderImportProgress
    | Problem;
}

namespace SiteConnections {
  /** Read a page of verified order deliveries for this Connection, newest first. */
  @route("/workspaces/{workspaceId}/connections/{id}/order-events")
  @get
  @requiresPermissions(#[Permission.integrationsManage])
  op listStoreOrderEvents(
    ...ResourceParameters<ConnectionResource>,
    @query before?: EntityId,
  ): StoreOrderEventHistory | Problem;

  /** Requeue a store order delivery that exhausted its processing retries. */
  @route("/workspaces/{workspaceId}/connections/{id}/order-events/{eventId}/retry")
  @post
  @requiresPermissions(#[Permission.integrationsManage])
  op retryStoreOrderEvent(
    ...ResourceParameters<ConnectionResource>,
    @path eventId: EntityId,
  ): NoContentResponse | Problem;
}
