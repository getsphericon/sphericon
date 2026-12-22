using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;
using TypeSpec.OpenAPI;

namespace Sphericon;

@@parentResource(ConnectionResource, SiteWorkspaceResource);

/**
 * Request body for updating a Connection from the console. It takes what an update takes, and the
 * read's other members are taken and ignored (ADR 0206).
 */
@takesTheRead(ConnectionDetails)
model SiteUpdateConnectionInput is UpdateConnectionInput;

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

  /** How many store order deliveries a paused Connection keeps to process when it is resumed; zero while it is not paused. */
  waitingOrderEvents: int64;

  /** Whether a Member should look at this account (ADR 0305), as the server decides it: any sender through it needs attention (SiteIntegrationResource.needsAttention). */
  needsAttention: boolean;
}

/** The first business rule preventing a Connection from being deleted. */
enum ConnectionDeleteBlocker {
  managed,
  topicSubscriptions,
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
    | SiteErrorResponse;

  /** Save an account's authorization, with its first sender when the request names one. The credentials are checked with the Provider first: a rejection answers 400 with a field error at `/authorization`, and a check that cannot answer about the credentials does not stop the save. The account and its sender are saved in one write, together or not at all. An account of a Provider that sends is saved with its first sender, and one that sends nothing (a store, an event source) takes none. */
  @createsResource(ConnectionResource)
  @post
  @autoRoute
  @requiresPermissions(#[Permission.integrationsManage])
  op create(
    ...ResourceCollectionParameters<ConnectionResource>,
    @body body: SiteCreateConnectionInput,
  ):
    | {
        @statusCode statusCode: 201;
        @body body: ConnectionResource;
      }
    | SiteErrorResponse;

  /** Read a Connection's metadata. */
  @readsResource(ConnectionResource)
  @get
  @autoRoute
  @requiresPermissions(#[])
  op get(...ResourceParameters<ConnectionResource>):
    | ConnectionDetails
    | SiteErrorResponse;

  /** Update a Connection. New credentials are checked with the Provider like a new account's: a rejection answers 400 with a field error at `/authorization`. A rename sends none and is not checked. */
  @updatesResource(ConnectionResource)
  @put
  @autoRoute
  @requiresPermissions(#[Permission.integrationsManage])
  op update(
    ...ResourceParameters<ConnectionResource>,
    @body body: SiteUpdateConnectionInput,
  ): ConnectionResource | SiteErrorResponse;

  /** Suspend every attached use of the Connection. Pausing a paused Connection changes nothing. */
  @action("pause")
  @post
  @autoRoute
  @requiresPermissions(#[Permission.integrationsManage])
  op pause(...ResourceParameters<ConnectionResource>):
    | ConnectionResource
    | SiteErrorResponse;

  /** Let the attached uses of the Connection run again. Resuming a Connection that is not paused changes nothing. */
  @action("resume")
  @post
  @autoRoute
  @requiresPermissions(#[Permission.integrationsManage])
  op resume(...ResourceParameters<ConnectionResource>):
    | ConnectionResource
    | SiteErrorResponse;

  /** Test saved account access without sending a message or changing settings. */
  @action("check")
  @post
  @autoRoute
  @requiresPermissions(#[Permission.integrationsManage])
  op check(...ResourceParameters<ConnectionResource>):
    | ConnectionCheck
    | SiteErrorResponse;

  /** List affected uses and explain what currently blocks deletion. */
  @segment("dependencies")
  @get
  @autoRoute
  @requiresPermissions(#[])
  op dependencies(...ResourceParameters<ConnectionResource>):
    | SiteConnectionDependencies
    | SiteErrorResponse;

  /** Read the sender choices authorized for this Connection and the selected use settings. */
  @action("sender-options")
  @post
  @autoRoute
  @requiresPermissions(#[Permission.integrationsManage])
  op senderOptions(
    ...ResourceParameters<ConnectionResource>,
    @body body: ConnectionOptionsInput,
  ): ConnectionOptionsPage | SiteErrorResponse;

  /** Read the sender choices the given access would offer, before any account is saved: nothing is stored. */
  // A catalogue computed from what the Instance supports: no id to `@key`.
  @route("/workspaces/{workspaceId}/connection-previews/sender-options")
  @post
  @requiresPermissions(#[Permission.integrationsManage])
  op previewSenderOptions(
    @path workspaceId: EntityId,
    @body body: PreviewSenderOptionsInput,
  ): ConnectionOptionsPage | SiteErrorResponse;

  /** List options for a Data source account setting using the authorization supplied so far. */
  @route("/workspaces/{workspaceId}/connection-previews/account-options")
  @post
  @requiresPermissions(#[Permission.integrationsManage])
  op previewAccountOptions(
    @path workspaceId: EntityId,
    @body body: PreviewAccountOptionsInput,
  ): ConnectionOptionsPage | SiteErrorResponse;

  /** Remove an unused Connection and its authorization. */
  @deletesResource(ConnectionResource)
  @delete
  @autoRoute
  @requiresPermissions(#[Permission.integrationsManage])
  op delete(...ResourceParameters<ConnectionResource>):
    | NoContentResponse
    | SiteErrorResponse;
}

/** Relative endpoints for configuring and testing a platform's Event source. */
model SiteEventSourcePaths {
  delivery: string;
  testAuth: string;
  testDelivery: string;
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

model SiteEventReception {
  /** How the delivery reaches the Workspace. */
  mode: "forwarded" | "direct";

  settingsSchema: string;
  consentForms?: SiteConsentForm[];
}

model SiteConsentForm {
  id: string;
  displayName: string;
  questions: SiteConsentQuestion[];
}

model SiteConsentQuestion {
  id: string;
  wording: string;
  required: boolean;
}

model SiteSubscriptionTopic {
  id: string;
  displayName: string;
  parametersSchema: string;
}

model SiteImportStream {
  id: string;
  displayName: string;
  parametersSchema: string;
  syncModes: string[];
  reader: "customers" | "orders" | "events";
}

model SiteDataSourceDefinition {
  receiveEvents?: SiteEventReception;
  subscriptionTopics: SiteSubscriptionTopic[];
  importStreams: SiteImportStream[];
}

model SiteProviderCatalogEntry {
  ...ProviderCatalogEntry;

  /** The JSON Schema of a sender's fields for each sending Capability the Provider offers, keyed by Capability. */
  useSchemas: Record<string>;

  /** The Channels the Provider sends on, as its use schemas say: what its accounts can send, whether or not any sender exists yet. */
  sendingChannels: IntegrationChannel[];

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

  /** Data source actions declared by the installed Provider. */
  dataSource?: SiteDataSourceDefinition;

  /** Whether this Member can add an Event source input now. */
  canAddEventSourceInput?: boolean;

  /** Whether this Member can start account authorization now. */
  canAuthorizeAccount?: boolean;

  /** Whether the Member may configure a Connection that requires no account authorization. */
  canCreateConnection?: boolean;

  setupSections?: SiteProviderSetupSection[];
}

namespace SiteConnections {
  /** Fetch an installed adapter's catalog logo. */
  // A noun two levels under its owner: `@action` names one segment, so `@autoRoute` cannot build it.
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
    | SiteErrorResponse;

  /** Discover the effective Provider implementations on this Instance. */
  // A catalogue computed from what the Instance supports: no id to `@key`.
  @route("/workspaces/{workspaceId}/provider-catalog")
  @get
  @requiresPermissions(#[])
  op catalog(@path workspaceId: EntityId):
    | {
        @statusCode statusCode: 200;
        @body body: SiteProviderCatalogEntry[];
      }
    | SiteErrorResponse;
}

/** Start a new Provider authorization or reauthorize a Connection. */
model SiteStartConnectionOAuthInput {
  providerId: string;
  name: string;
  account: string;

  /** Other settings declared by the Provider for its OAuth flow. */
  settings?: ConnectionSettings;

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
  /** Start authorizing a Provider account: answers where to send the browser. */
  // A step of a Provider's OAuth flow: an attempt is not a stored resource.
  @route("/workspaces/{workspaceId}/oauth-attempts")
  @post
  @requiresPermissions(#[Permission.integrationsManage])
  op createOAuthAttempt(
    @path workspaceId: EntityId,
    @body body: SiteStartConnectionOAuthInput,
  ): SiteConnectionOAuthRedirect | SiteErrorResponse;

  /** Finish an attempt with the query the Provider's redirect carried, and save the Connection. */
  // A step of a Provider's OAuth flow: an attempt is not a stored resource.
  @route("/workspaces/{workspaceId}/oauth-attempt-completions")
  @post
  @requiresPermissions(#[Permission.integrationsManage])
  op createOAuthAttemptCompletion(
    @path workspaceId: EntityId,
    @body body: SiteCompleteConnectionOAuthInput,
  ): ConnectionResource | SiteErrorResponse;

  /** Revoke the Provider authorization for a Connection after releasing its live subscription. */
  @segment("authorization")
  @delete
  @autoRoute
  @requiresPermissions(#[Permission.integrationsManage])
  op deleteAuthorization(...ResourceParameters<ConnectionResource>):
    | NoContentResponse
    | SiteErrorResponse;
}

namespace SiteConnections {
  /** Preview the fields in a page from the connected store. */
  @action("customer-import/previews")
  @post
  @autoRoute
  @requiresPermissions(#[
    Permission.integrationsManage,
    Permission.contactsImport
  ])
  op createCustomerImportPreview(
    ...ResourceParameters<ConnectionResource>,

    @doc("Stable Import stream identifier declared by the Data source.")
    @query
    streamId: string,

    @body body: CustomerImportPageInput,
  ): CustomerImportPreview | SiteErrorResponse;

  /** Read the saved import mode and the fields selected for manual import. */
  @segment("customer-import")
  @get
  @autoRoute
  @requiresPermissions(#[
    Permission.integrationsManage,
    Permission.contactsImport
  ])
  op getCustomerImport(
    ...ResourceParameters<ConnectionResource>,

    @doc("Stable Import stream identifier declared by the Data source.")
    @query
    streamId: string,
  ): CustomerImportSettings | SiteErrorResponse;

  /** Save the import mode and the fields selected for manual import. The answer reads back what was saved. */
  @segment("customer-import")
  @put
  @autoRoute
  @requiresPermissions(#[
    Permission.integrationsManage,
    Permission.contactsImport
  ])
  op updateCustomerImport(
    ...ResourceParameters<ConnectionResource>,

    @doc("Stable Import stream identifier declared by the Data source.")
    @query
    streamId: string,

    @body body: SetCustomerImportInput,
  ): CustomerImportSettings | SiteErrorResponse;

  /** Import one page of customers using the saved configuration. */
  @action("customer-import/run")
  @post
  @autoRoute
  @requiresPermissions(#[
    Permission.integrationsManage,
    Permission.contactsImport
  ])
  op runCustomerImport(
    ...ResourceParameters<ConnectionResource>,

    @doc("Stable Import stream identifier declared by the Data source.")
    @query
    streamId: string,

    @body body: RunCustomerImportInput,
  ): CustomerImportPage | SiteErrorResponse;

  /** Read the saved configuration and progress of a historical Event stream. */
  @segment("event-import")
  @get
  @autoRoute
  @requiresPermissions(#[Permission.integrationsManage])
  op getEventImport(
    ...ResourceParameters<ConnectionResource>,

    @doc("Stable Import stream identifier declared by the Data source.")
    @query
    streamId: string,
  ): EventImportSettings | SiteErrorResponse;

  /** Save the configuration of a historical Event stream. */
  @segment("event-import")
  @put
  @autoRoute
  @requiresPermissions(#[Permission.integrationsManage])
  op updateEventImport(
    ...ResourceParameters<ConnectionResource>,

    @doc("Stable Import stream identifier declared by the Data source.")
    @query
    streamId: string,

    @body body: SetEventImportInput,
  ): EventImportSettings | SiteErrorResponse;

  /** Import one page of historical Events using the saved configuration. */
  @action("event-import/run")
  @post
  @autoRoute
  @requiresPermissions(#[Permission.integrationsManage])
  op runEventImport(
    ...ResourceParameters<ConnectionResource>,

    @doc("Stable Import stream identifier declared by the Data source.")
    @query
    streamId: string,

    @body body: RunEventImportInput,
  ): EventImportProgress | SiteErrorResponse;
}

namespace SiteConnections {
  /** Read the saved progress of this store's historical order import. */
  @segment("order-import")
  @get
  @autoRoute
  @requiresPermissions(#[Permission.integrationsManage])
  op getOrderImport(
    ...ResourceParameters<ConnectionResource>,

    @doc("Stable Import stream identifier declared by the Data source.")
    @query
    streamId: string,
  ): OrderImportProgress | SiteErrorResponse;

  /** Import the next page of historical orders, resuming at the saved checkpoint. */
  @action("order-import/run")
  @post
  @autoRoute
  @requiresPermissions(#[Permission.integrationsManage])
  op runOrderImport(
    ...ResourceParameters<ConnectionResource>,

    @doc("Stable Import stream identifier declared by the Data source.")
    @query
    streamId: string,

    @body body: RunOrderImportInput,
  ): OrderImportProgress | SiteErrorResponse;
}

namespace SiteConnections {
  /** Read a page of verified order deliveries for this Connection, newest first, with the total counted for this Connection (ADR 0342). */
  @segment("order-events")
  @get
  @autoRoute
  @requiresPermissions(#[Permission.integrationsManage])
  op listStoreOrderEvents(
    ...ResourceParameters<ConnectionResource>,
    ...PageQuery,
  ): Page<StoreOrderEvent> | SiteErrorResponse;

  /** Requeue a store order delivery that exhausted its processing retries; a delivery that is not failed is refused with 409. An order delivery has its own id, so it is addressed on its own: its list stays under the Connection. */
  // An order delivery is addressed by `{orderEventId}` and has no resource model on this surface.
  @route("/workspaces/{workspaceId}/order-events/{orderEventId}/retry")
  @post
  @requiresPermissions(#[Permission.integrationsManage])
  op retryStoreOrderEvent(
    @path workspaceId: EntityId,
    @path orderEventId: EntityId,
  ): NoContentResponse | SiteErrorResponse;

  /** Drop a failed store order delivery without applying it; its order data is deleted. Addressed on its own like a retry. */
  // An order delivery is addressed by `{orderEventId}` and has no resource model on this surface.
  @route("/workspaces/{workspaceId}/order-events/{orderEventId}/discard")
  @post
  @requiresPermissions(#[Permission.integrationsManage])
  op discardStoreOrderEvent(
    @path workspaceId: EntityId,
    @path orderEventId: EntityId,
  ): NoContentResponse | SiteErrorResponse;

  /** Acknowledge a Conflict, keeping the fact already accepted. */
  // An order delivery is addressed by `{orderEventId}` and has no resource model on this surface.
  @route("/workspaces/{workspaceId}/order-events/{orderEventId}/acknowledge")
  @post
  @requiresPermissions(#[Permission.integrationsManage])
  op acknowledgeStoreOrderEvent(
    @path workspaceId: EntityId,
    @path orderEventId: EntityId,
  ): NoContentResponse | SiteErrorResponse;
}

/** The access of an account that is not saved yet, and what to look up with it. */
model PreviewSenderOptionsInput {
  providerId: string;
  authorization: ConnectionSettings;
  lookup: ConnectionOptionsInput;
}

model AccountOptionsLookup is OmitProperties<ConnectionOptionsInput, "channel">;

model PreviewAccountOptionsInput {
  providerId: string;
  authorization: ConnectionSettings;
  lookup: AccountOptionsLookup;
}

model FirstSenderGenericConfig is OmitProperties<
  SiteGenericConfigInput,
  "connectionId"
>;

/** A sender whose Connection is the one being created with it. */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union FirstSenderConfigInput {
  generic: FirstSenderGenericConfig,
}

/** The first sender of a new account: a sender whose Connection is the account the request creates. */
model FirstSenderInput {
  ...OmitProperties<SiteCreateIntegrationInput, "config" | "inbound">;
  config: FirstSenderConfigInput;
}

/** Authorize a Provider account and save its first sender in one write. A refused authorization answers 400 with a field error under `/authorization`, a refused sender one under `/sender`, and nothing is saved. An account that sends nothing (a store, an event source) takes no sender. */
model SiteCreateConnectionInput {
  ...AuthorizeConnectionInput;
  sender?: FirstSenderInput;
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

  connectionActivity: SiteConnectionActivity[];
}

/** Last activity observed for one Connection. */
model SiteConnectionActivity {
  connectionId: EntityId;
  lastActivityAt: Timestamp | null;
}

@tag("Site Data sources")
namespace SiteDataSources {
  /** Read the summaries of configured services in the Workspace. */
  @action("data-sources")
  @autoRoute
  @get
  @requiresPermissions(#[])
  op list(...ResourceParameters<SiteWorkspaceResource>):
    | {
        @statusCode statusCode: 200;
        @body body: SiteDataSourceSummary[];
      }
    | SiteErrorResponse;
}

/** The receiving address for this Connection, or null until verification material is saved. */
model SiteReception {
  address: string | null;

  /** Selected consent question IDs keyed by form ID. */
  consentQuestions: ConnectionSettings;
}

model SiteReceptionInput {
  settings: ConnectionSettings;

  /** Selected consent question IDs keyed by form ID. Omit a form to collect no consent from it. */
  consentQuestions: ConnectionSettings;
}

namespace SiteConnections {
  @segment("reception")
  @get
  @autoRoute
  @requiresPermissions(#[Permission.integrationsManage])
  op getReception(...ResourceParameters<ConnectionResource>):
    | SiteReception
    | SiteErrorResponse;

  /** Save the write-only settings needed to verify direct callbacks. */
  @segment("reception")
  @put
  @autoRoute
  @requiresPermissions(#[Permission.integrationsManage])
  op putReception(
    ...ResourceParameters<ConnectionResource>,
    @body settings: SiteReceptionInput,
  ): SiteReception | SiteErrorResponse;
}

enum TopicSubscriptionState {
  inactive,
  active,
  pending,
  failed,
}

/** The desired settings and last confirmed state of a topic. */
model SiteTopicSubscription {
  id: string;
  displayName: string;
  parametersSchema: string;
  parameters: ConnectionSettings;
  state: TopicSubscriptionState;
  active: boolean;
  desiredActive: boolean;
  issue?: ConnectionCheckIssue;
  canActivate: boolean;
  canRemove: boolean;
}

model SiteTopicSubscriptionChange {
  active: boolean;
  parameters: ConnectionSettings;
}

namespace SiteConnections {
  @segment("topic-subscriptions")
  @autoRoute
  @get
  @requiresPermissions(#[Permission.integrationsManage])
  op listTopicSubscriptions(...ResourceParameters<ConnectionResource>):
    | {
        @statusCode statusCode: 200;
        @body body: SiteTopicSubscription[];
      }
    | SiteErrorResponse;

  @autoRoute
  @put
  @requiresPermissions(#[Permission.integrationsManage])
  op putTopicSubscription(
    ...ResourceParameters<ConnectionResource>,

    @segment("topic-subscriptions")
    @path
    topicId: string,

    @body change: SiteTopicSubscriptionChange,
  ): SiteTopicSubscription | SiteErrorResponse;
}
