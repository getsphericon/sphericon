using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;

namespace Sphericon;

/** A named authorization to use a Provider account in this Workspace. */
@resource("connections")
@segment("connections")
@example(exampleConnection)
model ConnectionResource {
  /** The Connection ID. */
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

  /** Provider limit set on the Connection: most messages per second, shared by every Integration through it (ADR 0327); null means none set */
  maxPerSecond: int32 | null;

  /** Provider limit set on the Connection: most messages per rolling 24 hours, shared by every Integration through it; null means none set */
  maxPerDay: int32 | null;

  /** The Provider limit as enforced: the lower of the one set and the quota the provider reports, the one set on a tie */
  providerLimit: ProviderLimitStatus;

  /** What the provider says about this Connection's account (ADR 0327): read once for every Integration through it, never per Integration. */
  standing: ConnectionStanding;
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

  /** When a send found the provider refusing the Connection's credentials; null while none has. */
  refusedAt: Timestamp | null;

  /** Why the Connection holds every Integration through it, `provider_stopped` or `provider_refused`; null when it holds none. */
  hold: HoldReason | null;

  /** What is worth flagging about the account; empty when nothing is. */
  warnings: ConnectionStandingWarning[];
}

/** Write-only account settings. Field names come from the installed Provider manifest. */
@openMap
model ConnectionSettings is Record<string>;

/** The account half of a new Connection: its name, Provider and authorization. */
model AuthorizeConnectionInput {
  name: Name;
  providerId: string;
  authorization: ConnectionSettings;
}

/** Update the Connection's name and Provider limit. Supplied settings are verified for the same Provider account before saving. */
@example(#{ name: "Production SMS", maxPerSecond: 10 })
model UpdateConnectionInput {
  name: Name;
  authorization?: ConnectionSettings;

  /** Provider limit: most messages per second (1 to 10 000) for every Integration through the Connection together; null clears the limit, omit to keep */
  maxPerSecond?: MaxPerSecond | null;

  /** Provider limit: most messages per rolling 24 hours (1 to 100 000 000) for every Integration through the Connection together; null clears the limit, omit to keep */
  maxPerDay?: MaxPerDay | null;
}

enum TopicSubscriptionState {
  inactive,
  active,
  pending,
  failed,
}

/** The desired settings and last confirmed state of a topic. */
@example(#{
  id: "purchase",
  displayName: "Purchase",
  parametersSchema: "",
  parameters: #{},
  state: TopicSubscriptionState.active,
  active: true,
  desiredActive: true,
  canActivate: true,
  canRemove: true,
})
model TopicSubscription {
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

@example(#{ active: true, parameters: #{} })
model TopicSubscriptionChange {
  active: boolean;
  parameters: ConnectionSettings;
}

@example(#{ items: #[] })
model TopicSubscriptionList {
  items: TopicSubscription[];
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
  temporarilyUnavailable,
}

/** What a check or a sender's setting found wrong, from a closed set the console words itself from the code and the title of the property. */
enum SenderWarningCode {
  /** The Provider has no resource of the name the property holds. */
  settingNotFound,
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

/** What a Provider serves, as the catalog groups it. */
enum ProviderCategory {
  messaging,
  sms,
  email,
  chat,
  commerce,
  eventSources,
}

/** A capability an installed adapter offers. */
enum ProviderCapability {
  smsSend,
  deliveryCallbacks,
  hookSetup,
  telegramBot,
  emailSend,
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
  authorizationRequired,
  settingsIncompatible,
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

  permissions: ConnectionPermissionCheck[];
  features: ConnectionFeatureCheck[];

  /** What the check found wrong with a setting, by code and property. */
  warnings: SenderWarning[];

  accountBalance?: ConnectionAccountBalance;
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

  /** Present for delivery callbacks only. */
  hookState?: ConnectionHookState;
}

model ConnectionAccountBalance {
  amount: float64;
  currency: string;
}

/** Why the app cannot take a Provider's setup schema; the console words each itself. */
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

/** Selection and saved progress of a Connection's customer Import stream. */
@example(#{
  mode: CustomerImportMode.all,
  fields: #[],
  syncMode: "all",
  parameters: #{},
  progress: #{
    started: false,
    complete: false,
    failed: false,
    created: 0,
    updated: 0,
    skipped: 0,
  },
})
model CustomerImportSettings {
  mode: CustomerImportMode;
  fields: string[];
  syncMode: string;
  parameters: ImportStreamParameters;
  progress: CustomerImportPage;
}

@example(#{
  mode: CustomerImportMode.all,
  fields: #[],
  syncMode: "all",
  parameters: #{},
})
model SetCustomerImportInput {
  mode: CustomerImportMode;
  fields: string[];
  syncMode: string;
  parameters: ImportStreamParameters;
}

@example(#{ syncMode: "all", parameters: #{} })
model CustomerImportPageInput {
  syncMode: string;
  parameters: ImportStreamParameters;
  pageToken?: string;
}

@example(#{})
model RunCustomerImportInput {
  /** Start another run when the preceding run completed. */
  restart?: boolean;
}

model CustomerImportField {
  @untrusted
  key: string;

  @untrusted
  example: string;
}

@example(#{
  settings: #{
    mode: CustomerImportMode.all,
    fields: #[],
    syncMode: "all",
    parameters: #{},
    progress: #{
      started: false,
      complete: false,
      failed: false,
      created: 0,
      updated: 0,
      skipped: 0,
    },
  },
  fields: #[#{ key: "email", example: "customer@example.com" }],
  nextPageToken: "",
})
model CustomerImportPreview {
  settings: CustomerImportSettings;
  fields: CustomerImportField[];
  nextPageToken: string;
}

/** Counts and status of the saved run. */
@example(#{
  started: true,
  complete: true,
  failed: false,
  created: 10,
  updated: 2,
  skipped: 1,
})
model CustomerImportPage {
  started: boolean;
  complete: boolean;
  failed: boolean;
  created: int64;
  updated: int64;
  skipped: int64;
}

@example(#{ syncMode: "backfill", parameters: #{} })
model RunOrderImportInput {
  syncMode: string;
  parameters: ImportStreamParameters;

  /** Start another run when the preceding run completed. */
  restart?: boolean;
}

/** Saved progress for a Connection's historical order import. */
@example(#{
  started: true,
  complete: false,
  failed: false,
  processed: 100,
  syncMode: "backfill",
  parameters: #{},
})
model OrderImportProgress {
  /** The saved sync mode. Empty before a run is started. */
  syncMode: string;

  parameters: ImportStreamParameters;
  started: boolean;
  complete: boolean;
  failed: boolean;
  processed: int64;
}

/** Outcome of one verified store order delivery. */
enum StoreOrderDeliveryOutcome {
  ignored,
  pending,
  applied,
  conflict,
  invalid,
  failed,

  /** A failed delivery a Member dropped without applying it. */
  discarded,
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
}

const ExampleStoreOrderDelivery: StoreOrderDeliveryResource = #{
  id: "soe_01HZXC1D2E3F4G5H6J7K8M9N0P",
  kind: "order.paid",
  outcome: StoreOrderDeliveryOutcome.applied,
  receivedAt: "2026-03-14T09:30:00Z",
};

/** Safe processing details for a verified Business event delivery. */
@example(ExampleStoreOrderDelivery)
@resource("store-order-deliveries")
@segment("store-order-deliveries")
model StoreOrderDeliveryResource {
  /** Unique identifier */
  @key("storeOrderDeliveryId")
  id: EntityId;

  kind: string;
  outcome: StoreOrderDeliveryOutcome;
  operations?: BusinessOperation[];
  receivedAt: Timestamp;

  /** When a Member acknowledged this Conflict; only a conflicting delivery has it. */
  acknowledgedAt?: Timestamp;

  /** The User id of the Member who acknowledged this Conflict; absent once that User is erased. */
  acknowledgedBy?: EntityId;
}

/** A page of a Connection's Store order deliveries, newest first, with the exact totals (ADR 0342) */
@example(#{ items: #[ExampleStoreOrderDelivery], totalItems: 1, totalPages: 1 })
model StoreOrderDeliveryPage is NumberedPage<StoreOrderDeliveryResource>;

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
  maxPerSecond: 10,
  maxPerDay: null,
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
    refusedAt: null,
    hold: null,
    warnings: #[],
  },
};

/** Saved configuration and progress of a historical Event stream. */
@example(#{
  syncMode: "backfill",
  parameters: #{},
  progress: #{
    started: true,
    complete: false,
    failed: false,
    recorded: 25,
    skipped: 2,
  },
})
model EventImportSettings {
  syncMode: string;
  parameters: ImportStreamParameters;
  progress: EventImportProgress;
}

/** A source-declared historical Event stream configuration. */
@example(#{ syncMode: "backfill", parameters: #{} })
model SetEventImportInput {
  syncMode: string;
  parameters: ImportStreamParameters;
}

/** Run one page from the saved position. */
@example(#{ restart: false })
model RunEventImportInput {
  @doc("Start a new run if the previous run completed.")
  restart?: boolean;
}

/** Progress committed for a single historical Event stream. */
@example(#{
  started: true,
  complete: true,
  failed: false,
  recorded: 29,
  skipped: 2,
})
model EventImportProgress {
  started: boolean;
  complete: boolean;
  failed: boolean;
  recorded: int64;
  skipped: int64;
}
