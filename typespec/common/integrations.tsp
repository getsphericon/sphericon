// The Integration models /site and /api show and take the same way: its Channel, provider and
// Provider limit, its config as returned and as written, its write bodies.

namespace Sphericon;

/** A per-second Provider limit the caller may set */
@minValue(1)
@maxValue(10000)
scalar MaxPerSecond extends int32;

/** The name of an SES configuration set, as SES names one: letters, digits, hyphens and underscores */
@minLength(1)
@maxLength(64)
@pattern("^[A-Za-z0-9_-]+$")
scalar SesConfigurationSetName extends string;

/** A write-only secret a create sets: never blank, as a create has no stored one to keep (ADR 0234) */
@minLength(1)
scalar NewSecret extends string;

/** A write-only secret an update or a save of the credentials writes: blank keeps the stored one (ADR 0234) */
scalar KeptSecret extends string;

/** The sender settings of an SMTP, Mailgun or Postmark Connection. */
model ConnectedSmtpConfig {
  kind: "connectedSmtp";
  connectionId: EntityId;
  from: EmailAddress;
  fromName: string;
}

model ConnectedSmtpConfigInput is ConnectedSmtpConfig;

/** Sender settings for an Amazon SES or SES-compatible Connection. */
model ConnectedSesConfigInput {
  kind: "connectedSes";
  connectionId: EntityId;
  from: EmailAddress;
  fromName: string;
  configurationSet?: SesConfigurationSetName | null;
}

model ConnectedSesConfig {
  ...OmitProperties<ConnectedSesConfigInput, "configurationSet">;
  configurationSet: SesConfigurationSetName | null;
  compatible: boolean;
}

/** The https URL of an SES-compatible service's API (e.g. a self-hosted gateway) */
@pattern("^https://\\S+$")
@maxLength(2048)
scalar SesEndpoint extends string;

/** The values of a sender's fields, by the property names of the Provider's use schema. */
@openMap
model SenderValues is Record<string>;

/** A sender of any Provider: the Channel, the Connection (absent for a Built-in provider such as the Test inbox) and string values checked against the Provider's use schema for the Channel's Capability. A refused value is reported at `config.values.<property>`. */
model GenericConfigInput {
  kind: "generic";

  /** The Provider's id, as the provider catalog names it. */
  providerId: string;

  /** The Connection the sender sends through; omitted for a Built-in provider. */
  connectionId?: EntityId;

  /** The Channel the sender sends on. */
  channel: IntegrationChannel;

  /** The sender's fields, each a string, as the use schema for the Channel's Capability describes them. */
  values: SenderValues;
}

/** A sender of any Provider as returned. */
model GenericConfig {
  ...GenericConfigInput;

  /** The address the sender is shown by: the value of the use schema's field annotated `x-identity`. */
  address: string;
}

/** Attach a Telegram Connection to a sending route. */
model ConnectedTelegramConfigInput {
  kind: "connectedTelegram";
  connectionId: EntityId;
}

/** The bot's public profile and its Connection. */
model ConnectedTelegramConfig {
  ...ConnectedTelegramConfigInput;
  botId: int64;
  username: string;
}

/** Provider config submitted by the caller, discriminated by `kind`. */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union IntegrationConfigInput {
  connectedSmtp: ConnectedSmtpConfigInput,
  connectedSes: ConnectedSesConfigInput,
  generic: GenericConfigInput,
  connectedTelegram: ConnectedTelegramConfigInput,
  connectedSms: ConnectedSmsConfigInput,
}

/** Sender settings submitted on creation, discriminated by `kind`. */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union CreateIntegrationConfigInput {
  connectedSmtp: ConnectedSmtpConfigInput,
  connectedSes: ConnectedSesConfigInput,
  generic: GenericConfigInput,
  connectedTelegram: ConnectedTelegramConfigInput,
  connectedSms: ConnectedSmsConfigInput,
}

/**
 * Create a Sending integration. Authorize the Provider in a Connection first when the sender
 * configuration takes a `connectionId`. The configuration kind determines the Channel and Provider.
 * A Built-in provider's sender, such as the Test inbox, is a `generic` config with no `connectionId`.
 */
@example(#{
  name: "Primary SMTP",
  enabled: true,
  isDefault: true,
  maxPerSecond: 10,
  config: #{
    kind: "connectedSmtp",
    connectionId: "con_01HZXC1D2E3F4G5H6J7K8M9N0P",
    from: "hello@example.com",
    fromName: "Example",
  },
})
model CreateIntegrationInput {
  /** Blank names it after where it sends from: its host, its region or endpoint, its bot or its sender */
  name: Name;

  enabled?: boolean;

  /** Whether it becomes its Channel's default. The first Integration of a Channel is its default whatever this says, except a Built-in provider's sender such as the Test inbox */
  isDefault?: boolean;

  /** Provider limit: most messages per second (1 to 10 000); omit or null for no limit, except on an SES-compatible service (`sesCompatible`), which requires it */
  maxPerSecond?: MaxPerSecond | null;

  /** Provider limit: most messages per rolling 24 hours (1 to 100 000 000); omit or null for no limit, except on an SES-compatible service (`sesCompatible`), which requires it */
  maxPerDay?: MaxPerDay | null;

  config: CreateIntegrationConfigInput;

  /** The Inbound adapter to read provider callbacks with, and its settings. */
  inbound?: InboundInput | null;
}

/** Update an Integration. Omit `config` to keep stored credentials; blank secret fields inside it keep the stored secret. */
@example(#{ enabled: false })
model UpdateIntegrationInput {
  name?: Name;
  enabled?: boolean;
  isDefault?: boolean;

  /** Provider limit: most messages per second (1 to 10 000); null clears the limit, omit to keep. An SES-compatible service (`sesCompatible`) cannot be left without it */
  maxPerSecond?: MaxPerSecond | null;

  /** Provider limit: most messages per rolling 24 hours (1 to 100 000 000); null clears the limit, omit to keep. An SES-compatible service (`sesCompatible`) cannot be left without it */
  maxPerDay?: MaxPerDay | null;

  config?: IntegrationConfigInput;

  /** The Inbound adapter to read provider callbacks with; null removes it, omit to keep. Changing the adapter requires its settings in full: no secret carries over. A blank secret stays as saved; a new value rotates it */
  inbound?: InboundInput | null;

  /** Stop accepting the retiring value of every rotating secret */
  retireSecrets?: boolean;
}

/** Delivery channel an integration belongs to */
enum IntegrationChannel {
  email,
  sms,

  /** A Workspace's own Telegram bot */
  telegram,
}

/** Concrete sending provider */
enum IntegrationProvider {
  smtp,
  ses,

  /** A Telegram bot, through the Bot API */
  telegram,

  /** An SMS route through a Connection, whichever provider the Connection is of. */
  sms,

  /** A sender of any Provider, checked by the Provider's use schema (ADR 0319). */
  generic,
}

/** Where an effective Provider limit comes from */
enum ProviderLimitSource {
  /** Set by the user on the Integration */
  manual,

  /** Reported by the provider */
  provider,
}

/** A reason to look at an Integration's Provider limit */
enum ProviderLimitWarning {
  /** No ceiling applies: sends are not paced and the provider may throttle or block them (never set on a Test inbox, which sends to no provider) */
  unlimited,

  /** The provider's send quota could not be read (no permission, or a compatible service without the call), so only the manual limit applies */
  providerQuotaUnavailable,

  /** The provider has stopped the account (SES enforcement SHUTDOWN): sends through the Integration are held until it sends again */
  providerStopped,

  /** The provider has put the account under review (SES enforcement PROBATION); it still sends */
  providerProbation,

  /** The account is in the provider's sandbox (SES without production access): it delivers only to verified addresses */
  providerSandbox,
}

/** One effective ceiling: the lowest of the manual and provider values, manual on a tie */
model ProviderLimitValue {
  /** The ceiling in messages; null means this window is not limited */
  limit: int32 | null;

  /** Where the ceiling comes from; null when there is none */
  source: ProviderLimitSource | null;
}

/** The Provider limit as enforced, with the last 24 hours of usage */
model ProviderLimitStatus {
  /** Most messages per second */
  perSecond: ProviderLimitValue;

  /** Most messages per rolling 24 hours */
  perDay: ProviderLimitValue;

  /** Messages the provider accepted from this Integration in the last 24 hours */
  sentLast24h: int32;

  /** Reasons to review the limit; empty when there is nothing to flag */
  warnings: ProviderLimitWarning[];
}

/** SMTP config without the password */
model SmtpConfig {
  kind: "smtp";
  host: string;
  port: int32;
  username: string | null;
  from: EmailAddress;
  fromName: string | null;
}

/** Amazon SES config without the secret access key */
model SesConfig {
  kind: "ses";
  region: string;
  from: EmailAddress;
  fromName: string | null;

  /** Last 4 chars of the access key id, for recognition */
  accessKeyIdLast4: string | null;

  /** The SES configuration set every send names; empty when sends go through the account's default pool */
  configurationSet: SesConfigurationSetName | null;
}

/** An SES-compatible service's config without the secret access key */
model SesCompatibleConfig {
  kind: "sesCompatible";

  /** The service's API endpoint */
  endpoint: string;

  region: string;
  from: EmailAddress;
  fromName: string | null;

  /** Last 4 chars of the access key id, for recognition */
  accessKeyIdLast4: string | null;

  /** The SES configuration set every send names; empty when sends go through the account's default pool */
  configurationSet: SesConfigurationSetName | null;
}

/** A Telegram bot without its token: who it is, as Telegram said when it was connected */
model TelegramConfig {
  kind: "telegram";

  /** The bot's numeric Telegram id */
  botId: int64;

  /** The bot's @username, without the @ */
  username: string;
}

/** Provider config as returned, discriminated by `kind`. Secrets are omitted. */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union IntegrationConfig {
  connectedSmtp: ConnectedSmtpConfig,
  connectedSes: ConnectedSesConfig,
  smtp: SmtpConfig,
  ses: SesConfig,
  sesCompatible: SesCompatibleConfig,
  generic: GenericConfig,
  telegram: TelegramConfig,
  connectedTelegram: ConnectedTelegramConfig,
  connectedSms: ConnectedSmsConfig,
}

// --- Inbound adapter (ADR 0254, ADR 0319) ---
//
// An Integration reads its provider's callbacks with one of the Inbound adapters its Provider's
// manifest lists, and the adapter's settings are the values of the fields of the adapter's
// secret schema. The contract names no adapter and no field: the provider catalog carries the list
// and the schemas (docs/architecture/inbound-adapters.md).

/** The value of each field of an Inbound adapter, by the property names of the adapter's schema in the provider catalog; a secret is a field the schema marks `writeOnly` */
@openMap
model InboundValues is Record<string>;

/** The Inbound adapter to read provider callbacks with, and its settings. Changing the adapter requires its settings in full: no secret carries over. A blank secret stays as saved; a new value rotates it */
model InboundInput {
  /** The adapter's name, as the Provider's manifest in the provider catalog lists it */
  adapter: string;

  values: InboundValues;
}

/** The Inbound adapter an Integration reads its callbacks with, as saved */
model InboundResource {
  /** The adapter's name, as the Provider's manifest in the provider catalog lists it */
  adapter: string;

  /** The settings that are not secrets, by field name */
  values: InboundValues;

  /** The names of the secret fields that have a saved value, which no read shows */
  secretsSet: string[];

  /** The names of the secret fields that are rotating: their old value is still accepted */
  secretsRetiring: string[];
}

/** An SMS sender's settings: the object the Provider's SMS use schema describes (`from` and the fields it depends on). */
@openMap
model SmsSenderSettings is Record<string>;

/** The upstream settings that determine the available resources. */
@openMap
model IntegrationOptionDependencies is Record<string>;

/** The Connection and sender selected for an SMS integration. */
model ConnectedSmsConfigInput {
  kind: "connectedSms";
  connectionId: EntityId;
  settings: SmsSenderSettings;
}

/** How an SMS sender's callbacks reach the Integration's hook (ADR 0308). */
enum CallbackSetup {
  /** The app set the address at the Provider. */
  registered,

  /** The adapter cannot set it, or the Provider would not let it: the hook URL is shown to paste. */
  manual,

  /** The sender has no callback, as an alphanumeric sender ID has none. */
  none,
}

/** The settings and callback setup outcome for a Connection-backed SMS sender. */
model ConnectedSmsConfig {
  ...ConnectedSmsConfigInput;
  callbackSetup: CallbackSetup;
}
