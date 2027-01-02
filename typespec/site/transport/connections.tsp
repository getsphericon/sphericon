using TypeSpec.Rest;

namespace Sphericon;

/** A named authorization to use a Provider account in this Workspace. */
@resource("connections")
@segment("connections")
@example(exampleConnection)
model ConnectionResource {
  @key("connectionId")
  id: EntityId;

  @untrusted
  name: Name;

  /** The stable Provider identifier. */
  providerId: string;

  /** The version of the stored account settings. */
  settingsVersion: int32;

  /** Whether this Connection suspends every attached use. */
  paused: boolean;

  /** Whether the Instance operator provisioned this Connection. */
  managed: boolean;

  /** Whether Workspace managers may replace its credentials. */
  canChangeAuthorization: boolean;

  /** Whether Workspace managers may pause or resume it. */
  canSetPause: boolean;

  /** Whether Workspace managers may remove it when it has no uses. */
  canDelete: boolean;

  /**
   * Whether a check of its account is not refused as unsupported: the app offers one only then.
   * An account authorized by OAuth is checked, and so is one whose Provider takes account settings,
   * whoever may change them. A Provider that asks nothing of an account, or whose manifest cannot be
   * read, has no check.
   */
  canCheck: boolean;

  /** Provider limit set on the Connection: most messages per second, shared by every Integration through it (ADR 0327); null means none set */
  maxPerSecond: int32 | null;

  /** Provider limit set on the Connection: most messages per rolling 24 hours, shared by every Integration through it; null means none set */
  maxPerDay: int32 | null;

  /** The Provider limit as enforced: the lower of the one set and the quota the provider reports, the one set on a tie */
  providerLimit: ProviderLimitStatus;

  /** Since when the deals won in this CRM are counted as Orders (ADR 0426): one won earlier makes none, whenever it is reported. Null while they are not counted */
  wonDealsCountedSince: Timestamp | null;

  /** Since when an Owner or Admin vouches for the subscribers of this service (ADR 0428): their email addresses count as verified, of those whose consent is recorded. Null while nobody does. Set in the app */
  subscribersVouchedSince: Timestamp | null;

  /** What the provider says about this Connection's account (ADR 0327): read once for every Integration through it, never per Integration. */
  standing: ConnectionStanding;

  /** The one status of the Connection (ADR 0327): the first of its values that holds, in their order. `standing` says why the account is held or warned. */
  status: ConnectionStatus;

  /** What is wrong with one use of the Connection alone, each that holds now, in the order of the values, paused or held or not; empty when nothing is. */
  troubles: ConnectionTrouble[];

  /** The Channels a sender can be added on now; none when `senderBlockedBy` says why. What a check of the account finds is not counted. */
  senderChannels: IntegrationChannel[];

  /** Why no sender can be added now; null when one can. */
  senderBlockedBy: ConnectionSenderBlocker | null;

  /** The revision of the state this answer shows (ADR 0119): an update may carry it, and it is ignored (ADR 0205). What the provider says of the account does not move it, nor does a token refresh or a store synchronization */
  revision: Revision;
}

/** Why a Connection takes no new sender. */
enum ConnectionSenderBlocker {
  /** The Connection is paused. */
  paused,

  /** Its Provider takes one sender per account, and it has it. */
  hasSender,

  /** Its Provider is not available for senders: it is not installed, cannot be set up or sends on no Channel. */
  providerUnavailable,
}

/** A per-second Provider limit the caller may set */
@minValue(1)
@maxValue(10000)
scalar MaxPerSecond extends int32;

/** Where an effective Provider limit comes from */
enum ProviderLimitSource {
  /** Set by the user on the Connection */
  manual,

  /** Reported by the provider */
  provider,
}

/** A reason to look at a Connection's Provider limit. What the provider says about the account (its quota, its standing) is `ConnectionStanding`. */
enum ProviderLimitWarning {
  /** No ceiling applies: sends are not paced and the provider may throttle or block them (never set on a Built-in provider, which sends to no account) */
  unlimited,
}

/** One effective ceiling: the lowest of the set and the reported value, the set one on a tie */
model ProviderLimitValue {
  /** The ceiling in messages; null means this window is not limited */
  limit: int32 | null;

  /** Where the ceiling comes from; null when there is none */
  source: ProviderLimitSource | null;
}

/** The Provider limit as enforced */
model ProviderLimitStatus {
  /** Most messages per second */
  perSecond: ProviderLimitValue;

  /** Most messages per rolling 24 hours */
  perDay: ProviderLimitValue;

  /** Messages sent through the Connection over the last 24 hours, by every Integration through it: what the provider's own quota counts */
  sentLast24h: int32;

  /** Reasons to review the limit; empty when there is nothing to flag */
  warnings: ProviderLimitWarning[];
}

/** What the provider is doing about an account's sending. */
enum ProviderEnforcement {
  /** The provider has the account under review; it still sends. */
  probation,

  /** The provider has stopped the account's sending until it is resumed. */
  shutdown,
}

/** The one status of a Connection, in the order it is decided: the first that holds (ADR 0327). */
enum ConnectionStatus {
  /** A Member paused it: nothing is used through it until it is resumed. It may be held too, as `standing.hold` says. */
  paused,

  /** The app cannot use the stored settings: everything through the Connection is held until a new authorization. */
  settings_unusable,

  /** The provider has stopped the account: every Integration through the Connection is held until it sends again. */
  provider_stopped,

  /** The provider refuses the credentials: every Integration through the Connection is held until they are replaced. */
  provider_refused,

  /** Nothing holds it, and a Member should look: the provider has put the account on probation or in its sandbox or does not answer it, or a Data source lacks an authorization, has a delivery to settle, a topic subscription not confirmed, or a topic or Import stream no longer offered, or its Warehouse feed stopped or keeps failing. What one Integration through it needs is not counted, nor is a quota that could not be read or a spent Provider limit. */
  needs_attention,

  /** Nothing holds it or needs attention, and its event reception is not set up: what verifies the callbacks is not saved. */
  needs_setup,

  /** None of the above. */
  working,
}

/** Something wrong with one use of a Connection alone, a Data source or a Warehouse feed, that a Member should settle. */
enum ConnectionTrouble {
  /** It has no authorization the app can use. */
  unauthorized,

  /** A Business event delivery failed, or is a conflict nobody acknowledged. */
  unsettledDelivery,

  /** The provider has not confirmed a topic subscription. */
  unconfirmedTopic,

  /** Its adapter no longer offers a topic or an Import stream. */
  notOffered,

  /** Its Warehouse feed stopped, or fails for longer than a short outage. A paused one is not told of, nor is that of a paused or held Connection. */
  warehouseFeed,

  /** Its ad spend is not read, or waits for a Member's choice about spend given before (ADR 0427). */
  adSpend,
}

/** A reason to look at a Connection's account. */
enum ConnectionStandingWarning {
  /** The provider's send quota could not be read (no permission, or a compatible service without the call), so only the Provider limit set applies. */
  providerQuotaUnavailable,

  /** The provider has stopped the account: every Integration through the Connection is held until it sends again. */
  providerStopped,

  /** The provider has put the account under review (SES enforcement PROBATION); it still sends. */
  providerProbation,

  /** The account is in the provider's sandbox (SES without production access): it delivers only to verified addresses. */
  providerSandbox,

  /** The provider has not answered the account's sends for an hour: they are put off until it does. */
  providerSilent,
}

/** Why the app cannot use a Connection's stored settings (ADR 0349). */
enum ConnectionSettingsFault {
  /** The stored settings do not open. */
  unreadable,

  /** The settings are of a version the adapter does not read. */
  unsupportedVersion,

  /** The settings fail the adapter's schema. */
  invalid,
}

/** What the provider says about a Connection's account (ADR 0327). A stopped account or refused credentials hold every Integration through the Connection; the rest are warnings. A save of new credentials clears all of it. */
model ConnectionStanding {
  /** The most messages per second the provider reports the account allows; null when it reports none. */
  reportedMaxPerSecond: int32 | null;

  /** The most messages per rolling 24 hours the provider reports the account allows; null when it reports none. */
  reportedMaxPerDay: int32 | null;

  /** What the provider last said it is doing about the account's sending; null is nothing. */
  enforcement: ProviderEnforcement | null;

  /** Whether the provider last said the account is in its sandbox. */
  sandbox: boolean;

  /** When the quota was last read, successfully or not; null before the first read. */
  quotaCheckedAt: Timestamp | null;

  /** When the read first failed, in the failing run it is still in; null while reads succeed. A failed read warns and never lifts an earlier stop. */
  quotaUnavailableSince: Timestamp | null;

  /** Whether the last read succeeded and carried no quota: the provider does not tell it, and only the limit set on the Connection applies. */
  quotaNotReported: boolean;

  /** When a send found the provider refusing the Connection's credentials; null while none has. */
  refusedAt: Timestamp | null;

  /** Why the app cannot use the stored settings, which holds every Integration through the Connection until a new authorization; null while it can. */
  settingsFault: ConnectionSettingsFault | null;

  /** Since when the app cannot use the stored settings; null while it can. */
  settingsStoppedAt: Timestamp | null;

  /** Why the Connection holds every Integration through it, `settings_unusable`, `provider_stopped` or `provider_refused`; null when it holds none. */
  hold: HoldReason | null;

  /** What is worth flagging about the account; empty when nothing is. */
  warnings: ConnectionStandingWarning[];
}

/** The fields of a Connection that are not secrets, by the property names of the Provider's schema. */
@openMap
model ConnectionSettings is Record<string>;

/** A secret of a Provider's schema: a field it marks `writeOnly`. */
// A scalar because `@secret` on a property does not reach the values of a map.
@secret
scalar ProviderSecret extends string;

/** The secrets among a Provider's fields, by the property names of its schema: the ones it marks `writeOnly`. No read shows them, and one left out or blank on an edit keeps the saved one. */
@openMap
model ProviderSecrets is Record<ProviderSecret>;

/** The access to a Provider's account: every field of the Provider's account schema, its secrets apart. A refused field is reported where it was sent: `authorization.values.<property>` or `authorization.secrets.<property>`. */
model ConnectionAuthorizationInput {
  /** The fields that are not secrets. An edit keeps what is left out. */
  values?: ConnectionSettings;

  /** The secrets, the fields the schema marks `writeOnly`. A secret among the `values` is refused. */
  secrets?: ProviderSecrets;
}

/** The account half of a new Connection: its name, Provider and authorization. */
model AuthorizeConnectionInput {
  name: Name;
  providerId: string;
  authorization: ConnectionAuthorizationInput;
}

/** Update the Connection's name and Provider limit. Supplied settings are verified for the same Provider account before saving. */
@example(#{ name: "Production SMS", maxPerSecond: 10 })
model UpdateConnectionInput {
  name: Name;
  authorization?: ConnectionAuthorizationInput;

  /** Provider limit: most messages per second (1 to 10 000) for every Integration through the Connection together; null clears the limit, omit to keep */
  maxPerSecond?: MaxPerSecond | null;

  /** Provider limit: most messages per rolling 24 hours (1 to 100 000 000) for every Integration through the Connection together; null clears the limit, omit to keep */
  maxPerDay?: MaxPerDay | null;

  /** Count the deals won in this CRM from now on as Orders, which messages may then be credited with; one that leaves Won cancels its Order. False makes no more of them and removes none; omit to keep. True is refused for a Provider that reports no won deals */
  countWonDeals?: boolean;

  /** Treat the email addresses of this service's subscribers as verified, those here already and those who come later, of people whose consent is recorded (ADR 0428). False takes that back from the addresses verified this way alone; omit to keep. True is refused while the service has brought no subscriber */
  vouchForSubscribers?: boolean;
}

/** Search the available sender resources on this account. */
@example(#{ channel: IntegrationChannel.sms, field: "from", search: "Support" })
model ConnectionOptionsInput {
  /** The Channel whose sender settings declare this option. */
  channel: IntegrationChannel;

  /** The property in the Channel's sender schema that declares the source. */
  field: string;

  dependencies?: IntegrationOptionDependencies;
  @maxLength(256) search?: string;
  @maxLength(2048) pageToken?: string;
}

model ConnectionOption {
  @untrusted
  value: string;

  @untrusted
  label: string;
}

@example(#{
  options: #[#{ value: "+12025550123", label: "Support" }],
  nextPageToken: "",
})
model ConnectionOptionsPage {
  options: ConnectionOption[];
  nextPageToken: string;
}

/** A sending route that still depends on the Connection. */
model ConnectionSender {
  id: EntityId;

  @untrusted
  name: Name;
}

/** Dependencies that prevent removal of the Connection. */
@example(#{
  senders: #[#{ id: "int_01HZXC1D2E3F4G5H6J7K8M9N0P", name: "Support" }],
  topicSubscriptions: false,
})
model ConnectionDependencies {
  senders: ConnectionSender[];

  /** Topic subscriptions must be released before the Connection can be removed. */
  topicSubscriptions: boolean;
}

/** Whether an account check found the account, a permission or a feature available. */
enum ConnectionCheckState {
  available,
  unavailable,
  `unknown`,
}

/** What an account check found standing in the account's way. */
enum ConnectionCheckIssue {
  unsupported,
  invalidCredentials,
  permissionDenied,
  setupRequired,

  /** The provider refused the request itself and gave no closer reason, so checking again brings the same answer. */
  requestRefused,

  temporarilyUnavailable,
}

/** What a check or a sender's setting found wrong, from a closed set the app's page words itself from the code and the title of the property. */
enum SenderWarningCode {
  /** The Provider has no resource of the name the property holds. */
  settingNotFound,

  /** The sender's settings are of a version its account has left and could not be translated: nothing is sent through it until it is saved again. It concerns no one property, which is empty. */
  settingsOutdated,
}

/** A warning about one setting: a code from a closed set and the property of the Provider's schema it concerns. */
model SenderWarning {
  code: SenderWarningCode;

  /** The property of the Provider's use schema (or account schema) the warning concerns. */
  property: string;
}

/** Whether the provider's delivery callbacks are set up to reach the app. */
enum ConnectionHookState {
  setupRequired,
  configured,
  verified,
}

/** How far a Provider's adapter is along. */
enum ProviderMaturity {
  stable,
  beta,
  experimental,
  deprecated,
}

/** What a Provider is for, as its manifest names it. */
model ProviderCategory {
  /** Stable lowercase identifier, for example `crm`. */
  id: string;

  /** English name, for example `CRM`, shown when the identifier is not known. */
  title: string;
}

/** A capability an installed adapter offers. */
enum ProviderCapability {
  smsSend,
  deliveryCallbacks,
  hookSetup,
  telegramBot,
  emailSend,
  whatsappSend,

  /** The account is a database that takes a Warehouse feed. */
  warehouseFeed,
}

/** How a Workspace sets the Provider up from the catalog, or why it cannot: a setup flow the app understands, or the reason the adapter's manifest or its executor holds it back. */
enum ProviderSetup {
  oauth,
  oauthNotConfigured,

  /** The Provider sends and its account is described by `accountSchema`, whatever it sends. */
  accountSchema,

  eventSource,
  guideOnly,
  unsupportedProvider,

  /** The adapter is deprecated. */
  unavailable,

  upgradeRequired,
  executorUnavailable,
  executorUnconfigured,
  restricted,
  retired,
}

/** Account checks are independent of stored activation state. */
@example(#{
  access: ConnectionCheckState.available,
  permissions: #[],
  features: #[],
  warnings: #[],
})
model ConnectionCheck {
  access: ConnectionCheckState;

  /** Absent when the check found nothing in the account's way. */
  issue?: ConnectionCheckIssue;

  /** The property of the account schema that is wrong; only beside `setupRequired`, when known. */
  setting?: string;

  permissions: ConnectionPermissionCheck[];

  /** `warehouseFeed` is absent for an account with other uses and no feed turned on. */
  features: ConnectionFeatureCheck[];

  importStreams?: ConnectionResourceAccess[];
  subscriptionTopics?: ConnectionResourceAccess[];

  /** What the check found wrong with a setting, by code and property. */
  warnings: SenderWarning[];

  accountBalance?: ConnectionAccountBalance;

  /** What the Provider says of each sender of the account that it is asked about on its own, such as a WhatsApp business phone number (ADR 0403); absent where it asks about none. The check stores what it reads, as the hourly read does. */
  senders?: ConnectionSenderCheck[];
}

/** What a check found of one sender of the account */
model ConnectionSenderCheck {
  integrationId: EntityId;

  /** The Integration's name */
  name: string;

  /** Whether the sender can send: `unavailable` for a number that is not connected, or one the Provider refuses */
  availability: ConnectionCheckState;

  /** Why it cannot, when the Provider says */
  issue?: ConnectionCheckIssue;

  /** The messages a second the Provider takes through this sender; null when it reports none */
  perSecond: int32 | null;

  /** The recipients a day the Provider allows the account this sender belongs to; null when it reports none */
  perDay: int32 | null;
}

model ConnectionResourceAccess {
  id: string;
  availability: ConnectionCheckState;
  issue?: ConnectionCheckIssue;
}

model ConnectionPermissionCheck {
  permission: string;
  availability: ConnectionCheckState;
}

model ConnectionFeatureCheck {
  capability: ProviderCapability;
  availability: ConnectionCheckState;

  /** Absent when the check found nothing in the feature's way. */
  issue?: ConnectionCheckIssue;

  /** The property of the account schema that is wrong; only beside `setupRequired`, when known. */
  setting?: string;

  /** True when `setting` has no value; absent for one whose value is wrong. */
  settingBlank?: boolean;

  /** The rights the account lacks, as the service names them, such as `CREATE VIEW`; only beside `permissionDenied`, when known. */
  missingRights?: string[];

  /** Present for delivery callbacks only. */
  hookState?: ConnectionHookState;

  /** The tables of a Warehouse feed whose names are taken in the database by tables the feed did not make: it needs a database of its own. Present for a Warehouse feed only. */
  foreignTables?: SiteWarehouseFeedTableName[];
}

model ConnectionAccountBalance {
  amount: float64;
  currency: string;
}

/** Why the app cannot take a Provider's setup schema; its page words each itself. */
enum ProviderSchemaProblem {
  /** The schema is not valid JSON Schema 2020-12, or refers outside its own document. */
  doesNotCompile,

  tooLarge,

  /** The root is not an object with properties. */
  rootNotObject,

  /** The root takes properties it does not declare. */
  rootNotClosed,

  /** A property is not a string: settings travel as strings. */
  propertyNotString,

  /** A property's name is not a plain identifier. */
  propertyNameNotPlain,

  /** The root requires a property it does not declare. */
  requiredNotDeclared,
}

/** Why a Provider's setup is `unsupportedProvider`: the problem found in its setup schema. */
model ProviderUnsupported {
  problem: ProviderSchemaProblem;

  /** The property the problem concerns, absent when it concerns the schema as a whole. */
  @untrusted
  property?: string;
}

/** Installed Provider metadata independent of any connected account. */
model ProviderCatalogEntry {
  @untrusted
  iconUrl?: string;

  @untrusted
  setupInstructions?: string;

  providerId: string;
  displayName: string;
  description: string;
  documentationUrl: string;

  /** How far the adapter is along; absent when its manifest names none. */
  maturity?: ProviderMaturity;

  categories: ProviderCategory[];
  capabilities: ProviderCapability[];
  setup: ProviderSetup;

  /** Present when `setup` is `unsupportedProvider` because of a setup schema. */
  unsupported?: ProviderUnsupported;

  accountSchema: string;
}

enum CustomerImportMode {
  disabled,
  all,
  manual,
}

/** Named string values declared by the Import stream. */
@openMap
model ImportStreamParameters is Record<string>;

@example(#{ syncMode: "all", parameters: #{} })
model CustomerImportPageInput {
  syncMode: string;
  parameters: ImportStreamParameters;
  pageToken?: string;
}

model CustomerImportField {
  @untrusted
  key: string;

  @untrusted
  example: string;
}

@example(#{
  fields: #[#{ key: "email", example: "customer@example.com" }],
  nextPageToken: "",
})
model CustomerImportPreview {
  fields: CustomerImportField[];
  nextPageToken: string;
}

/** Where a stream's import stands. */
enum StreamImportState {
  /** Never started, or its settings changed since. */
  idle,

  running,

  /** Paused by a Member, or waiting for its paused Connection. */
  paused,

  complete,

  /** Stopped by a failure that did not pass; it resumes from the last committed page. */
  failed,
}

/** What the run has applied up to its last committed page. */
model StreamImportProgress {
  /** Contacts created, or Events recorded. */
  created: int64;

  /** Contacts updated. */
  updated: int64;

  /** Records left out. */
  skipped: int64;

  /** Order operations processed, or the rows a Warehouse feed sent. */
  processed: int64;
}

/** What runs: a Member's import, the schedule's reconciliation, or a load of a Warehouse feed. */
enum SyncRunKind {
  `import`,
  reconciliation,

  /** A load of one table of a Warehouse feed (ADR 0417). Its counts have only `processed`, the rows sent. */
  warehouseFeed: "warehouse_feed",

  /** A read of a period of ad spend (ADR 0427). Its counts have only `processed`, the rows read. */
  adSpend: "ad_spend",
}

/** Where a Sync run stands, or how it ended. */
enum SyncRunState {
  /** Reading, or waiting to try a page again. */
  running,

  /** Paused by a Member, or waiting for its paused or stopped Connection. */
  paused,

  succeeded,

  /** A read failed. A failed import resumes into the same run; a reconciliation is tried again by
   * itself, and its failed run lasts until its window is read again. So does the failed run of a
   * Warehouse feed's table, until a load succeeds. */
  failed,

  /** Ended short of its end by a change of the settings or by a start from the beginning. */
  stopped,
}

/** Why a read of a Sync run failed, from the app's own closed set. */
enum SyncRunErrorCode {
  authorizationRejected: "authorization_rejected",
  permissionDenied: "permission_denied",

  /** Something has to be put right at the service. A check of the Connection may tell more. */
  setupRequired: "setup_required",

  /** A setting is wrong. A check of the Connection names it. */
  settingsRejected: "settings_rejected",

  /** The names a Warehouse feed uses are taken by tables or views it did not make. */
  foreignTables: "foreign_tables",

  recordsRejected: "records_rejected",
  streamUnsupported: "stream_unsupported",
  serviceUnavailable: "service_unavailable",

  /** The service refused the app's request and gave no closer reason. */
  requestRefused: "request_refused",
}

/** What to do about a failure: try again, authorize the Connection again, or wait. */
enum SyncRunAction {
  retry,
  authorize,
  wait,
}

/** A safe reason of a failed read: it carries no text of the Provider. */
model SyncRunError {
  code: SyncRunErrorCode;
  action: SyncRunAction;
}

/** Why a record was skipped. */
enum SyncRunSkipReason {
  /** The email address is not one, or its domain takes no mail. */
  emailInvalid: "email_invalid",

  phoneInvalid: "phone_invalid",

  /** Another value of the record. */
  dataInvalid: "data_invalid",

  /** A value the record needs is missing or cannot be read, so the adapter could not return it. */
  recordUnreadable: "record_unreadable",

  /** The record is sound and the app has no place for it, such as an amount in points. */
  recordUnsupported: "record_unsupported",

  /** A won deal names another currency than the Order it already made, which stays as it is. */
  orderConflict: "order_conflict",
}

/** A record a run skipped: its id at the service, empty when it has none, and why. */
@example(#{ id: "1042", reason: SyncRunSkipReason.emailInvalid })
model SyncRunSkippedRecord {
  @untrusted
  id: string;

  reason: SyncRunSkipReason;
}

/** One execution of an Import stream (ADR 0350), or one load of a table of a Warehouse feed (ADR 0417), kept for 30 days after it finished. */
@example(#{
  id: "0192f5a1-7c3e-7000-8000-000000000001",
  kind: SyncRunKind.reconciliation,
  runState: SyncRunState.failed,
  startedAt: "2026-01-02T10:00:00Z",
  finishedAt: "2026-01-02T10:00:05Z",
  counts: #{ created: 0, updated: 0, skipped: 0, processed: 0 },
  error: #{
    code: SyncRunErrorCode.serviceUnavailable,
    action: SyncRunAction.wait,
  },
})
model SyncRun {
  id: EntityId;
  kind: SyncRunKind;
  runState: SyncRunState;
  startedAt: Timestamp;

  /** Left out while the run goes on. */
  finishedAt?: Timestamp;

  counts: StreamImportProgress;

  /** The last failed read: of a failed run, or of a running one that waits to try again. */
  error?: SyncRunError;

  /** The last record the run could not take. The run skipped it and went on. */
  lastSkipped?: SyncRunSkippedRecord;
}

/** The saved configuration and the run of one Import stream. */
@example(#{
  state: StreamImportState.running,
  syncMode: "all",
  parameters: #{},
  mode: CustomerImportMode.all,
  fields: #[],
  progress: #{ created: 10, updated: 2, skipped: 1, processed: 0 },
})
model StreamImport {
  state: StreamImportState;

  /** The saved sync mode. Empty before the configuration is saved. */
  syncMode: string;

  parameters: ImportStreamParameters;

  /** Which fields a stream of customers takes; `disabled` for other streams until they are saved. */
  mode: CustomerImportMode;

  fields: string[];
  progress: StreamImportProgress;
}

@example(#{ syncMode: "all", parameters: #{} })
model SetStreamImportInput {
  syncMode: string;
  parameters: ImportStreamParameters;

  /** Required for a stream of customers. */
  mode?: CustomerImportMode;

  /** The fields of the `manual` mode. */
  fields?: string[];
}

/** Outcome of one verified Business event delivery. */
enum BusinessEventDeliveryOutcome {
  ignored,
  pending,
  applied,
  conflict,
  invalid,
  failed,

  /** A delivery dropped without applying it: a failed one by a Member, a waiting or failed one by the deletion of its Connection. */
  discarded,
}

/** What the claim of a person was written without: a core attribute whose trait was no valid value of it, or a phone that cannot be read */
enum BusinessOperationLeftOut {
  phone,
  ...ContactCoreField,
}

enum BusinessOperationKind {
  identify,
  track,
  order,
  other,
}

enum BusinessOperationOutcome {
  pending,
  accepted,
  ignored,
  refused,
  conflict,
  failed,
  discarded,
}

/** Safe diagnostic for one operation, in the order received. */
model BusinessOperation {
  kind: BusinessOperationKind;
  outcome: BusinessOperationOutcome;

  /** A safe reason code for an ignored operation. */
  reason?: string;

  /** When the current object properties were read. Absent for stored occurrence facts. */
  propertiesAsOf?: Timestamp;

  /** The names of what the claim of a person left out, never their values; only an accepted operation that left something out has them. */
  leftOut?: BusinessOperationLeftOut[];
}

/** Safe processing details for a verified Business event delivery. */
model BusinessEventDelivery {
  id: EntityId;
  kind: string;
  outcome: BusinessEventDeliveryOutcome;
  operations?: BusinessOperation[];
  receivedAt: Timestamp;

  /** When a Member acknowledged this Conflict or the deletion of its Connection settled it; only a conflicting delivery has it. */
  acknowledgedAt?: Timestamp;

  /** The User id of the Member who acknowledged this Conflict; absent once that User is erased. */
  acknowledgedBy?: EntityId;
}

const exampleConnection: ConnectionResource = #{
  id: "con_01HZXC1D2E3F4G5H6J7K8M9N0P",
  name: "SMS account",
  providerId: "example-sms",
  settingsVersion: 1,
  paused: false,
  managed: false,
  canChangeAuthorization: true,
  canSetPause: true,
  canDelete: true,
  canCheck: true,
  revision: 1,
  maxPerSecond: 10,
  maxPerDay: null,
  wonDealsCountedSince: null,
  subscribersVouchedSince: null,
  providerLimit: #{
    perSecond: #{ limit: 10, source: ProviderLimitSource.manual },
    perDay: #{ limit: null, source: null },
    sentLast24h: 0,
    warnings: #[],
  },
  standing: #{
    reportedMaxPerSecond: null,
    reportedMaxPerDay: null,
    enforcement: null,
    sandbox: false,
    quotaCheckedAt: null,
    quotaUnavailableSince: null,
    quotaNotReported: false,
    refusedAt: null,
    settingsFault: null,
    settingsStoppedAt: null,
    hold: null,
    warnings: #[],
  },
  status: ConnectionStatus.working,
  troubles: #[],
  senderChannels: #[IntegrationChannel.sms],
  senderBlockedBy: null,
};
