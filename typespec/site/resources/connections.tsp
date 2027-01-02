using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;

namespace Sphericon;

@@parentResource(ConnectionResource, SiteWorkspaceResource);

/**
 * Request body for updating a Connection from the frontend. It takes what an update takes, and the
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

  /** How many Business event deliveries a paused Connection keeps to process when it is resumed; zero while it is not paused. */
  waitingDeliveries: int64;

  /** What became of the account's won deals; absent for a Provider that reports none. */
  wonDeals?: ConnectionWonDeals;

  /** The people the service said are subscribed and whose consent is recorded; absent while there are none and nobody vouches for them. */
  subscribers?: ConnectionSubscribers;

  /** Whether running the import of the Connection's customers again brings subscribers the count leaves out: it was last run by a release that did not keep them. */
  subscribersUnread: boolean;
}

/** What a Member is told of the subscribers a Connection brought (ADR 0428). */
model ConnectionSubscribers {
  /** How many of them have an email address that is not verified, so no marketing email goes to it while the Workspace asks for a Verified address. */
  unverified: int64;

  /** Whether the app still brings the addresses in line with the setting, so the count still changes. */
  applying: boolean;
}

/** What a Member is told of counting won deals as Orders (ADR 0426). */
model ConnectionWonDeals {
  /** Whether what tells of deals is on: a topic subscription, an Import stream of Events, or the event reception of a Provider that has no topics. Without one no won deal arrives. True also while the Provider cannot be asked what it offers. */
  arriving: boolean;

  /** How many deals won since the counting began made no Order, for want of an amount or of a currency an Order takes. */
  withoutOrder: int64;

  /** Whether the Workspace has Orders of another origin: a purchase that both report is counted twice. */
  otherOrders: boolean;
}

/** The first business rule preventing a Connection from being deleted. */
enum ConnectionDeleteBlocker {
  managed,
  topicSubscriptions,
  adAudiences,
  senders,
}

model SiteConnectionDependencies {
  ...ConnectionDependencies;

  /** Ad audiences keep lists through the Connection, or have one still to be deleted there (ADR 0402). */
  adAudiences: boolean;

  /** Business event deliveries waiting or failed, which deleting the Connection discards. */
  discardedDeliveries: int64;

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
model SiteEventSourceUrls {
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

  /** The forms belong to the account of a Connection: they are read per Connection. */
  accountConsentForms: boolean;
}

model SiteConsentForm {
  id: string;
  displayName: string;
  questions: SiteConsentQuestion[];
}

/** The forms of a Connection's account. */
model SiteConsentFormList {
  forms: SiteConsentForm[];

  /** The account has more forms than the list holds. */
  incomplete: boolean;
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

  /** How the stream's later changes are read again; absent of a stream a Member imports again by hand. */
  reconciliation?: SiteStreamReconciliation;
}

model SiteStreamReconciliation {
  /** The time between two reads of the changes. */
  everyMinutes: int32;

  /** Whether the reads go on while the live topic of the stream is subscribed, rather than after an import. */
  whileSubscribed: boolean;
}

model SiteDataSourceDefinition {
  receiveEvents?: SiteEventReception;
  subscriptionTopics: SiteSubscriptionTopic[];
  importStreams: SiteImportStream[];
}

/** What an Ad platform says of the lists it takes. */
model SiteAdAudienceDefinition {
  /** The smallest list the platform shows ads to. */
  minimumMembers: int32;
}

/** What a Provider says of the ad spend it tells (ADR 0427). */
model SiteAdSpendDefinition {
  /** How many days back it tells its figures; 0 when it names no limit. */
  historyDays: int32;

  /** The right the account needs, named as the Provider's own console names it. */
  permission: string;
}

model SiteProviderCatalogEntry {
  ...ProviderCatalogEntry;

  /** The JSON Schema of a sender's fields for each sending Capability the Provider offers, keyed by Capability. */
  useSchemas: Record<string>;

  /** The Channels the Provider sends on, as its use schemas say: what its accounts can send, whether or not any sender exists yet. */
  sendingChannels: IntegrationChannel[];

  /** Whether the Provider sends messages, on a Channel the app has or not. One that does is among the Sending providers, any other among the outside services (ADR 0422). */
  sends: boolean;

  /** Whether the Provider is used through a Connection for what it does besides sending, whatever holds its setup back now, such as the Member's role or an OAuth app the operator has not configured (ADR 0422). A customer data platform, connected by the Keys of its inputs, and a guide are not. */
  takesConnections: boolean;

  sendersPerAccount: ProviderSendersPerAccount;

  /** The Provider's word for an account, singular. */
  accountNoun: string;

  accountNounPlural: string;

  /** The permission an account needs for its send quota to be read, named as the Provider names it; absent when the Provider names none. */
  sendQuotaPermission?: string;

  /** The app implements the Provider itself: it has no account to connect. */
  builtIn: boolean;

  inboundAdapters: SiteProviderInboundAdapter[];

  /** How an account is set up, in place of the per-Provider `setup`. */
  setupKind: ProviderSetupKind;

  /** The steps an account's page shows after its credentials, from the Channels, Capabilities and Inbound adapters of the Provider and never from its id. */
  setupSteps: ProviderSetupStep[];

  /** SHA-256 of the catalog PNG, empty when the adapter has no usable logo. */
  logoHash: string;

  /** Where the platform posts, on the origin of the Instance's inbound addresses (SPHERICON_INGEST_URL). */
  eventSourceUrls?: SiteEventSourceUrls;

  /** The Event source setup status, independently of other Capabilities. */
  eventSourceSetup?: ProviderSetup;

  /** Data source actions declared by the installed Provider. */
  dataSource?: SiteDataSourceDefinition;

  /** Present for an Ad platform: a Provider whose Connections take Ad audiences (ADR 0402). */
  adAudiences?: SiteAdAudienceDefinition;

  /** Present for a Provider that tells what its ad accounts spent (ADR 0427). */
  adSpend?: SiteAdSpendDefinition;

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

  /**
   * The settings the Provider's OAuth flow starts from, under the names of its account schema, the one
   * that identifies the account among them. A Connection authorized again keeps what is left out.
   */
  authorization?: ConnectionAuthorizationInput;

  connectionId?: EntityId;
}

model SiteConnectionOAuthRedirect {
  authorizationUrl: string;
}

model SiteCompleteConnectionOAuthInput {
  /** The original query string from the Provider redirect, including its signature. */
  @secret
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

/** An Import stream of a Connection, named by the stable identifier its Data source declares. */
@resource("import-streams")
@segment("import-streams")
model SiteConnectionImportStream {
  /** Stable Import stream identifier declared by the Data source. */
  @key("streamId")
  id: string;
}

@@parentResource(SiteConnectionImportStream, ConnectionResource);

/** The import of one stream of a Connection: a background run of the app that reads it page by page (ADR 0350). */
@tag("Site Connections")
namespace SiteStreamImports {
  /** Read the saved configuration of an import and the progress of its run, whoever started it. */
  @segment("import")
  @get
  @autoRoute
  @requiresPermissions(#[])
  op get(...ResourceParameters<SiteConnectionImportStream>):
    | StreamImport
    | SiteErrorResponse;

  /** Save what the import reads. Changed settings stop a run and forget its position. A stream of customers also takes Contact import permission. */
  @segment("import")
  @put
  @autoRoute
  @requiresPermissions(#[Permission.integrationsManage])
  op update(
    ...ResourceParameters<SiteConnectionImportStream>,
    @body body: SetStreamImportInput,
  ): StreamImport | SiteErrorResponse;

  /** Start a run from the beginning with the saved configuration. Refused while one runs. A stream of customers also takes Contact import permission. */
  @action("import/start")
  @post
  @autoRoute
  @requiresPermissions(#[Permission.integrationsManage])
  op start(...ResourceParameters<SiteConnectionImportStream>):
    | StreamImport
    | SiteErrorResponse;

  /** Stop reading until resumed; the position is kept. Pausing an import that does not run changes nothing. A stream of customers also takes Contact import permission. */
  @action("import/pause")
  @post
  @autoRoute
  @requiresPermissions(#[Permission.integrationsManage])
  op pause(...ResourceParameters<SiteConnectionImportStream>):
    | StreamImport
    | SiteErrorResponse;

  /** Go on from the saved position of a paused or failed run. Resuming one that runs changes nothing. A stream of customers also takes Contact import permission. */
  @action("import/resume")
  @post
  @autoRoute
  @requiresPermissions(#[Permission.integrationsManage])
  op resume(...ResourceParameters<SiteConnectionImportStream>):
    | StreamImport
    | SiteErrorResponse;

  /** List the Sync runs of a stream, newest first: its imports and its reconciliations (ADR 0350). */
  @segment("sync-runs")
  @list
  @get
  @autoRoute
  @requiresPermissions(#[])
  op listSyncRuns(
    ...ResourceParameters<SiteConnectionImportStream>,
    ...PageQuery,
  ): Page<SyncRun> | SiteErrorResponse;

  /** Preview the fields in a page of a stream of customers. */
  @action("import/previews")
  @post
  @autoRoute
  @requiresPermissions(#[
    Permission.integrationsManage,
    Permission.contactsImport
  ])
  op createPreview(
    ...ResourceParameters<SiteConnectionImportStream>,
    @body body: CustomerImportPageInput,
  ): CustomerImportPreview | SiteErrorResponse;
}

namespace SiteConnections {
  /** Read a page of Business event deliveries of this Connection, newest first, with the total counted for this Connection (ADR 0342). */
  @segment("business-event-deliveries")
  @list
  @get
  @autoRoute
  @requiresPermissions(#[Permission.integrationsManage])
  op listBusinessEventDeliveries(
    ...ResourceParameters<ConnectionResource>,
    ...PageQuery,
  ): Page<BusinessEventDelivery> | SiteErrorResponse;

  /** Requeue a Business event delivery that exhausted its processing retries; a delivery that is not failed is refused with 409. A delivery has its own id, so it is addressed on its own: its list stays under the Connection. */
  // A delivery is addressed by `{businessEventDeliveryId}` and has no resource model on this surface.
  @route("/workspaces/{workspaceId}/business-event-deliveries/{businessEventDeliveryId}/retry")
  @post
  @requiresPermissions(#[Permission.integrationsManage])
  op retryBusinessEventDelivery(
    @path workspaceId: EntityId,
    @path businessEventDeliveryId: EntityId,
  ): NoContentResponse | SiteErrorResponse;

  /** Drop a failed Business event delivery without applying what is left of it; its event data is deleted. Addressed on its own like a retry. */
  // A delivery is addressed by `{businessEventDeliveryId}` and has no resource model on this surface.
  @route("/workspaces/{workspaceId}/business-event-deliveries/{businessEventDeliveryId}/discard")
  @post
  @requiresPermissions(#[Permission.integrationsManage])
  op discardBusinessEventDelivery(
    @path workspaceId: EntityId,
    @path businessEventDeliveryId: EntityId,
  ): NoContentResponse | SiteErrorResponse;

  /** Acknowledge a Conflict, keeping the fact already accepted. */
  // A delivery is addressed by `{businessEventDeliveryId}` and has no resource model on this surface.
  @route("/workspaces/{workspaceId}/business-event-deliveries/{businessEventDeliveryId}/acknowledge")
  @post
  @requiresPermissions(#[Permission.integrationsManage])
  op acknowledgeBusinessEventDelivery(
    @path workspaceId: EntityId,
    @path businessEventDeliveryId: EntityId,
  ): NoContentResponse | SiteErrorResponse;
}

/** The access of an account that is not saved yet, and what to look up with it. */
model PreviewSenderOptionsInput {
  providerId: string;
  authorization: ConnectionAuthorizationInput;
  lookup: ConnectionOptionsInput;
}

model AccountOptionsLookup is OmitProperties<ConnectionOptionsInput, "channel">;

model PreviewAccountOptionsInput {
  providerId: string;
  authorization: ConnectionAuthorizationInput;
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

/** Something the Workspace does with an outside service that sends no messages. */
enum ServiceUse {
  /** An import of the service was started. */
  imports,

  /** An Event source input is on, or a Connection's event reception is set up or has a topic subscription. */
  events,

  /** An Ad audience is not turned off. */
  adAudiences,

  /** A Warehouse feed exists. */
  warehouseFeed,

  /** A Connection reads its ad spend. */
  adSpend,
}

/** Observable activity and configuration across the current Connections and Event source inputs of one outside service. */
model SiteDataSourceSummary {
  providerId: string;

  /** The uses that are on in the Workspace. What the service could do is in the catalog. */
  uses: ServiceUse[];

  connectionCount: int32;
  enabledCount: int32;
  attentionCount: int32;

  /** The Connections whose status is `needs_setup`. */
  needsSetupCount: int32;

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
  /** Read the summaries of the outside services in use in the Workspace: every one that sends no messages, whatever else it does, and an account whose Provider the catalog no longer lists and which has no sender (ADR 0422). */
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

/** The consent question picked in each form of the service: its ID by the ID of the form. */
@openMap
model ConsentQuestionSelection is Record<string>;

/** The event reception of this Connection. */
model SiteReception {
  /**
   * The receiving address. A Connection has it from its creation; one made by an earlier release has
   * none until its verification settings are saved.
   */
  address: string | null;

  /** Whether the verification settings were saved. */
  configured: boolean;

  /** The saved verification settings without the secrets, which are never shown. */
  values: ConnectionSettings;

  /** Selected consent question IDs keyed by form ID. */
  consentQuestions: ConsentQuestionSelection;
}

model SiteReceptionInput {
  /** The verification settings that are not secrets. */
  values: ConnectionSettings;

  /** The verification secrets. One that is left out stays as saved. */
  secrets?: ProviderSecrets;

  /** Selected consent question IDs keyed by form ID. Omit a form to collect no consent from it. */
  consentQuestions: ConsentQuestionSelection;
}

namespace SiteConnections {
  @segment("reception")
  @get
  @autoRoute
  @requiresPermissions(#[Permission.integrationsManage])
  op getReception(...ResourceParameters<ConnectionResource>):
    | SiteReception
    | SiteErrorResponse;

  /** The forms of the Connection's account whose questions can record consent. */
  @segment("consent-forms")
  @get
  @autoRoute
  @requiresPermissions(#[Permission.integrationsManage])
  op listConsentForms(...ResourceParameters<ConnectionResource>):
    | {
        @statusCode statusCode: 200;
        @body body: SiteConsentFormList;
      }
    | SiteErrorResponse;

  /** Save the settings needed to verify direct callbacks. A secret left out stays as saved. */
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

/** The settings of a topic, by the property names of its `parametersSchema`. None of them is a secret. */
@openMap
model TopicParameters is Record<string>;

/** The desired settings and last confirmed state of a topic. */
model SiteTopicSubscription {
  id: string;
  displayName: string;
  parametersSchema: string;
  parameters: TopicParameters;
  state: TopicSubscriptionState;
  active: boolean;
  desiredActive: boolean;
  issue?: ConnectionCheckIssue;
  canActivate: boolean;
  canRemove: boolean;

  /**
   * False when the service no longer offers the topic: it cannot be changed, only removed here,
   * and the service may keep the registration it made.
   */
  offered: boolean;
}

model SiteTopicSubscriptionChange {
  active: boolean;
  parameters: TopicParameters;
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
