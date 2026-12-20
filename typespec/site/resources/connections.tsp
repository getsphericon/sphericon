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

/** The first business rule preventing a Connection from being deleted. */
enum ConnectionDeleteBlocker {
  managed,
  orderSubscription,
  senders,
}

model SiteConnectionDependencies {
  ...ConnectionDependencies;

  /** Null when there is no business blocker. */
  deleteBlockedBy: ConnectionDeleteBlocker | null;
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

  /** List affected uses and explain what currently blocks deletion. */
  @segment("dependencies")
  @get
  @autoRoute
  @requiresPermissions(#[])
  op dependencies(...ResourceParameters<ConnectionResource>):
    | SiteConnectionDependencies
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

/** When the first sender can be supplied. */
enum SenderSetupMode {
  known,
  afterAccount,
}

/** Ordered, plain-text instructions supplied by the Provider. */
model SiteProviderSetupSection {
  title: string;
  body: string;
}

/** How many senders one account of a Provider takes. */
enum ProviderSendersPerAccount {
  one,
  many,
}

/** How an account of a Provider is set up, whatever the Provider is. */
enum ProviderSetupKind {
  /** The account is described by `accountSchema`. */
  accountSchema,

  oauth,
  guideOnly,
  eventSource,

  /** The app cannot take the Provider's setup. */
  unsupported,

  /** The Provider cannot be set up now. */
  unavailable,
}

/** A part of an account's setup that comes after its credentials. */
enum ProviderSetupStep {
  /** The Sending domain of each sender's address, with its DNS records. */
  sendingDomain,

  /** Where the Provider reports bounces and complaints back. */
  deliveryNotifications,

  /** The postal address and consent statement marketing email needs. */
  businessDetails,
}

/** An inbound callback adapter a Provider accepts. */
model SiteProviderInboundAdapter {
  name: string;
  signingScheme: string;

  /** JSON Schema of the adapter's secret fields. */
  secretSchema: string;
}

model SiteProviderCatalogEntry {
  ...ProviderCatalogEntry;
  senderSetupMode?: SenderSetupMode;

  /** The JSON Schema of a sender's fields for each sending Capability the Provider offers, keyed by Capability. */
  useSchemas: Record<string>;

  sendersPerAccount: ProviderSendersPerAccount;

  /** The Provider's word for an account, singular. */
  accountNoun: string;

  accountNounPlural: string;

  /** The app implements the Provider itself: it has no account to connect. */
  builtIn: boolean;

  inboundAdapters: SiteProviderInboundAdapter[];

  /** How an account is set up, in place of the per-Provider `setup`. */
  setupKind: ProviderSetupKind;

  /** The steps an account's page shows after its credentials, from the Channels, Capabilities and Inbound adapters of the Provider and never from its id. */
  setupSteps: ProviderSetupStep[];

  /** SHA-256 of the catalog PNG, empty when the adapter has no usable logo. */
  logoHash: string;

  eventSourcePaths?: SiteEventSourcePaths;

  /** The Event source setup status, independently of other Capabilities. */
  eventSourceSetup?: ProviderSetup;

  /** Whether this service supports store accounts, regardless of current setup availability. */
  storeProvider?: boolean;

  /** Whether this Member can add an Event source input now. */
  canAddEventSourceInput?: boolean;

  /** Whether this Member can start account authorization now. */
  canAuthorizeAccount?: boolean;

  setupSections?: SiteProviderSetupSection[];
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

/** The opaque ID minted by the console for one sending setup submission. */
@format("uuid")
scalar SendingSetupSubmissionID extends string;

enum SendingSetupOperation {
  account: "account",
  sender: "sender",
  knownSender: "knownSender",
}

model SendingSetupMissing {
  state: "missing";
}
model SendingSetupPending {
  state: "pending";
  connectionId?: EntityId;
}
model SendingSetupRetryable {
  state: "retryable";
  connectionId?: EntityId;
}
model SendingSetupSaved {
  state: "saved";
  connectionId: EntityId;
}
model SendingSetupRejected {
  state: "rejected";
}
model SendingSetupExpired {
  state: "expired";
}
model SendingSetupConnected {
  state: "connected";
  connectionId: EntityId;
  senderId: EntityId;
}
model SendingSetupSenderRequired {
  state: "senderRequired";
  connectionId: EntityId;

  /** Safe field reasons from a refused sender setup. */
  errors: Record<string[]>;
}
model SendingSetupUnconfirmed {
  state: "unconfirmed";
  connectionId: EntityId;
}

@discriminated(#{ envelope: "none", discriminatorPropertyName: "state" })
union SendingSetupOutcome {
  missing: SendingSetupMissing,
  pending: SendingSetupPending,
  retryable: SendingSetupRetryable,
  saved: SendingSetupSaved,
  rejected: SendingSetupRejected,
  expired: SendingSetupExpired,
  connected: SendingSetupConnected,
  senderRequired: SendingSetupSenderRequired,
  unconfirmed: SendingSetupUnconfirmed,
}

model CreateAccountSetupInput {
  submissionId: SendingSetupSubmissionID;
  ...CreateConnectionInput;
}

model CreateSenderSetupInput {
  submissionId: SendingSetupSubmissionID;
  sender: SiteCreateIntegrationInput;
}

model SetupSmtpSenderConfig is OmitProperties<
  SiteConnectedSmtpConfigInput,
  "connectionId"
>;
model SetupSesSenderConfig is OmitProperties<
  SiteConnectedSesConfigInput,
  "connectionId"
>;
model SetupSmsSenderConfig is OmitProperties<
  ConnectedSmsConfigInput,
  "connectionId"
>;
model SetupTelegramSenderConfig is OmitProperties<
  ConnectedTelegramConfigInput,
  "connectionId"
>;

/** A sender whose Connection will be supplied by this submission. */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union KnownSenderConfigInput {
  connectedSmtp: SetupSmtpSenderConfig,
  connectedSes: SetupSesSenderConfig,
  connectedSms: SetupSmsSenderConfig,
  connectedTelegram: SetupTelegramSenderConfig,
}

model KnownSenderSetupInput {
  ...OmitProperties<SiteCreateIntegrationInput, "config" | "inbound">;
  config: KnownSenderConfigInput;
}

model CreateKnownSenderSetupInput {
  ...CreateAccountSetupInput;
  sender: KnownSenderSetupInput;
}

@tag("Site Sending Setup")
namespace SiteSendingSetup {
  /** Save one account for a sender whose choices require authorization first. */
  @route("/workspaces/{workspaceId}/sending-setup/account-submissions")
  @post
  @requiresPermissions(#[Permission.integrationsManage])
  op createAccount(
    @path workspaceId: EntityId,
    @body body: CreateAccountSetupInput,
  ): SendingSetupOutcome | Problem;

  /** Save a sender on an existing Connection. */
  @route("/workspaces/{workspaceId}/sending-setup/sender-submissions")
  @post
  @requiresPermissions(#[Permission.integrationsManage])
  op createSender(
    @path workspaceId: EntityId,
    @body body: CreateSenderSetupInput,
  ): SendingSetupOutcome | Problem;

  /** Save one account and its known first sender. */
  @route("/workspaces/{workspaceId}/sending-setup/known-sender-submissions")
  @post
  @requiresPermissions(#[Permission.integrationsManage])
  op createKnownSender(
    @path workspaceId: EntityId,
    @body body: CreateKnownSenderSetupInput,
  ): SendingSetupOutcome | Problem;

  /** Recover the outcome of a sending setup submission made by the current caller. */
  @route("/workspaces/{workspaceId}/sending-setup/submissions/{operation}/{submissionId}")
  @get
  @requiresPermissions(#[Permission.integrationsManage])
  op outcome(
    @path workspaceId: EntityId,
    @path operation: SendingSetupOperation,
    @path submissionId: SendingSetupSubmissionID,
  ): SendingSetupOutcome | Problem;
}

model SendingSetupRepairStatus {
  /** The Connection has an unresolved sender setup attempt. */
  required: boolean;
}

namespace SiteSendingSetup {
  /** Find an unresolved sender setup on the exact saved Connection. */
  @route("/workspaces/{workspaceId}/connections/{id}/setup-repair")
  @get
  @requiresPermissions(#[Permission.integrationsManage])
  op repairStatus(...ResourceParameters<ConnectionResource>):
    | SendingSetupRepairStatus
    | Problem;

  /** Repair an unconfirmed sender setup on this Connection, whatever its Channel, and save the sender. */
  @route("/workspaces/{workspaceId}/connections/{id}/setup-repair")
  @post
  @requiresPermissions(#[Permission.integrationsManage])
  op repair(
    ...ResourceParameters<ConnectionResource>,
    @body body: SiteCreateIntegrationInput,
  ): SendingSetupOutcome | Problem;
}

/** Observable activity and configuration across the current connections of one service. */
model SiteDataSourceSummary {
  providerId: string;
  connectionCount: int32;
  enabledCount: int32;
  attentionCount: int32;
  disabled: boolean;

  /** Latest observed delivery or synchronization, including from paused connections. */
  lastActivityAt: Timestamp | null;

  /** Whether the configured Event source can be inspected in Live Events. */
  canViewLiveEvents: boolean;

  storeActivity: SiteStoreActivity[];
}

/** Last activity observed for one connected store. */
model SiteStoreActivity {
  connectionId: EntityId;
  lastActivityAt: Timestamp | null;
}

@tag("Site Data sources")
namespace SiteDataSources {
  /** Read the summaries of configured services in the Workspace. */
  @route("/workspaces/{workspaceId}/data-sources")
  @get
  @requiresPermissions(#[])
  op list(@path workspaceId: EntityId):
    | {
        @statusCode statusCode: 200;
        @body body: SiteDataSourceSummary[];
      }
    | Problem;
}
