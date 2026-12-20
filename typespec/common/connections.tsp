using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;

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

  /** Registration or release may require a retry if the provider call was interrupted. */
  orderSubscriptionState: OrderSubscriptionState;

  /** When a verified order most recently conflicted with an accepted financial fact. */
  lastOrderConflictAt?: Timestamp;
}

enum OrderSubscriptionState {
  inactive,
  registering,
  active,
  releasing,
}

/** Write-only account settings. Field names come from the installed Provider manifest. */
@openMap
model ConnectionSettings is Record<string>;

/** Authorize a Provider account without enabling a sender. */
@example(#{
  name: "SMS account",
  providerId: "example-sms",
  authorization: #{ apiKey: "example-key", apiSecret: "example-secret" },
})
model CreateConnectionInput {
  name: Name;
  providerId: string;
  authorization: ConnectionSettings;
}

/** Update the Connection's name. Supplied settings are verified for the same Provider account before saving. */
@example(#{ name: "Production SMS" })
model UpdateConnectionInput {
  name: Name;
  authorization?: ConnectionSettings;
}

/** Change whether the Connection permits attached uses to run. */
@example(#{ paused: true })
model SetConnectionPauseInput {
  paused: boolean;
}

/** Register or release live paid order delivery. */
@example(#{ active: true })
model SetOrderSubscriptionInput {
  active: boolean;
}

/** Search the available sender resources on this account. */
@example(#{ search: "Support" })
model ConnectionOptionsInput {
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
  orderSubscription: false,
})
model ConnectionDependencies {
  senders: ConnectionSender[];

  /** An order subscription must be released before the Connection can be removed. */
  orderSubscription: boolean;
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
  eventSource,
  commerceSync,
  businessEvents,
  smsSend,
  deliveryCallbacks,
  smsCallbackSetup,
  telegramBot,
  emailSend,
  httpApiGuide,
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

  /** The selected adapter is available and supports Event source intake. */
  eventSourceAvailable?: boolean;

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

/** The saved customer import configuration for a store Connection. */
model CustomerImportSettings {
  mode: CustomerImportMode;
  fields: string[];
}

@example(#{ mode: CustomerImportMode.manual, fields: #["country"] })
model SetCustomerImportInput {
  mode: CustomerImportMode;
  fields: string[];
}

@example(#{})
model CustomerImportPageInput {
  pageToken?: string;
}

model CustomerImportField {
  @untrusted
  key: string;

  @untrusted
  example: string;
}

@example(#{
  settings: #{ mode: CustomerImportMode.manual, fields: #["country"] },
  fields: #[#{ key: "country", example: "US" }],
  nextPageToken: "",
})
model CustomerImportPreview {
  settings: CustomerImportSettings;
  fields: CustomerImportField[];
  nextPageToken: string;
}

/** Counts returned for one page of imported contacts. */
@example(#{ created: 10, updated: 2, skipped: 1, nextPageToken: "" })
model CustomerImportPage {
  created: int32;
  updated: int32;
  skipped: int32;
  nextPageToken: string;
}

/** Saved progress for a Connection's historical order import. */
@example(#{ started: true, complete: false, processed: 100 })
model OrderImportProgress {
  started: boolean;
  complete: boolean;
  processed: int64;
}

/** Outcome of one verified store order delivery. */
enum StoreOrderEventOutcome {
  pending,
  applied,
  conflict,
  invalid,
  failed,
}

/** Safe processing details for a verified store order delivery. */
model StoreOrderEvent {
  id: EntityId;
  kind: string;
  outcome: StoreOrderEventOutcome;
  receivedAt: Timestamp;
}

@example(#{
  items: #[
    #{
      id: "soe_01HZXC1D2E3F4G5H6J7K8M9N0P",
      kind: "order.paid",
      outcome: StoreOrderEventOutcome.applied,
      receivedAt: "2026-03-14T09:30:00Z",
    }
  ],
})
model StoreOrderEventHistory {
  items: StoreOrderEvent[];
  nextBefore?: EntityId;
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
  orderSubscriptionState: OrderSubscriptionState.inactive,
};
