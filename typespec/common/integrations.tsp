// The Integration models /site and /api show and take the same way: its Channel, provider and
// Provider limit, its config as returned and as written, its write bodies and the Presets.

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

/** SMTP credentials */
model SmtpConfigInput {
  kind: "smtp";

  /** The server's host name */
  @minLength(1)
  host: string;

  port: int32;
  username?: string | null;
  password?: string | null;
  from: EmailAddress;
  fromName?: string | null;
}

/** The https URL of an SES-compatible service's API (e.g. a self-hosted gateway) */
@pattern("^https://\\S+$")
@maxLength(2048)
scalar SesEndpoint extends string;

/** What Amazon SES and an SES-compatible service share, as an update or a create writes it */
model SesAccountInputOf<Secret extends string> {
  /** The region it sends from */
  @minLength(1)
  region: string;

  /** The access key ID; an update takes blank as keeping the stored one, a create requires it */
  accessKeyId: Secret;

  /** The secret access key; an update takes blank as keeping the stored one, a create requires it */
  secretAccessKey: Secret;

  from: EmailAddress;
  fromName?: string | null;

  /** The SES configuration set every send through the Integration names, to route it to a dedicated IP pool. Omit or null to send through the account's default pool; an update that omits it clears it. Saving asks SES whether the set exists, best effort: an unknown set saves with `configurationSetMissing` and is never refused */
  configurationSet?: SesConfigurationSetName | null;
}

/** Amazon SES credentials */
model SesConfigInputOf<Secret extends string> {
  kind: "ses";
  ...SesAccountInputOf<Secret>;
}

/** Amazon SES credentials as an update writes them: a blank secret keeps the stored one */
model SesConfigInput is SesConfigInputOf<KeptSecret>;

/** Amazon SES credentials as a create writes them: its secrets are required */
model CreateSesConfigInput is SesConfigInputOf<NewSecret>;

/** An SES-compatible service's credentials: the Amazon SES ones and its endpoint, required on every write. Its Provider limit is required (the service has no quota call) */
model SesCompatibleConfigInputOf<Secret extends string> {
  kind: "sesCompatible";

  /** The service's API endpoint, an https URL */
  endpoint: SesEndpoint;

  ...SesAccountInputOf<Secret>;
}

/** An SES-compatible service's credentials as an update writes them: a blank secret keeps the stored one while the region, the endpoint and the access key ID stay */
model SesCompatibleConfigInput is SesCompatibleConfigInputOf<KeptSecret>;

/** An SES-compatible service's credentials as a create writes them: its secrets are required */
model CreateSesCompatibleConfigInput is SesCompatibleConfigInputOf<NewSecret>;

/** The Test inbox takes no credentials: a Workspace has at most one */
model InboxConfigInput {
  kind: "inbox";
}

/** A Telegram bot of the Workspace's own, on the `telegram` channel. Saving it checks the token with Telegram and points the bot's webhook at the integration's hook, replacing any webhook the bot had: use a bot dedicated to sphericon */
model TelegramConfigInputOf<Secret extends string> {
  kind: "telegram";

  /** The bot token @BotFather gives (`123456789:AA…`). Blank on an update keeps the stored one, a create requires it; a token of another bot is refused */
  token: Secret;
}

/** A Telegram bot as an update writes it: a blank token keeps the stored one */
model TelegramConfigInput is TelegramConfigInputOf<KeptSecret>;

/** A Telegram bot as a create writes it: its token is required */
model CreateTelegramConfigInput is TelegramConfigInputOf<NewSecret>;

/** A Workspace's own Twilio account on the `sms` channel, sending with an API key. Saving it reads the sender with the credentials (a wrong or revoked key is a 400) and points the sender's inbound messages, and a Messaging Service's delivery reports, at the integration's hook. The Auth Token that signs Twilio's callbacks is the `twilio` Preset's `auth_token` param, required beside an API key, kept and rotated apart from these credentials */
model TwilioApiKeyConfigInputOf<Secret extends string> {
  kind: "twilioApiKey";

  /** The Account SID (`AC…`) */
  @minLength(1)
  accountSid: string;

  /** The API key's SID (`SK…`) to send with */
  @minLength(1)
  apiKeySid: string;

  /** The API key's secret. Write-only: blank on an update keeps the stored one while the Account SID and the API key stay the same, a create requires it */
  secret: Secret;

  /** What messages go out from: a phone number of the account in E.164 (`+15017250604`), an alphanumeric sender ID of up to 11 characters, or a Messaging Service SID (`MG…`) */
  @minLength(1)
  from: string;
}

/** A Workspace's own Twilio account on the `sms` channel, sending with the account's Auth Token, which also signs the callbacks unless the `twilio` Preset's `auth_token` param names another. Saving it reads the sender with the credentials and points the sender's inbound messages at the integration's hook */
model TwilioAuthTokenConfigInputOf<Secret extends string> {
  kind: "twilioAuthToken";

  /** The Account SID (`AC…`) */
  @minLength(1)
  accountSid: string;

  /** The account's Auth Token. Write-only: blank on an update keeps the stored one while the Account SID stays the same, a create requires it */
  secret: Secret;

  /** What messages go out from: a phone number of the account in E.164 (`+15017250604`), an alphanumeric sender ID of up to 11 characters, or a Messaging Service SID (`MG…`) */
  @minLength(1)
  from: string;
}

/** A Twilio account sending with an API key as an update writes it: a blank secret keeps the stored one */
model TwilioApiKeyConfigInput is TwilioApiKeyConfigInputOf<KeptSecret>;

/** A Twilio account sending with an API key as a create writes it: its secret is required */
model CreateTwilioApiKeyConfigInput is TwilioApiKeyConfigInputOf<NewSecret>;

/** A Twilio account sending with its Auth Token as an update writes it: a blank secret keeps the stored one */
model TwilioAuthTokenConfigInput is TwilioAuthTokenConfigInputOf<KeptSecret>;

/** A Twilio account sending with its Auth Token as a create writes it: its secret is required */
model CreateTwilioAuthTokenConfigInput
  is TwilioAuthTokenConfigInputOf<NewSecret>;

/** What an SMS integration's messages go out from */
enum SmsFromKind {
  /** A phone number of the account */
  number,

  /** An alphanumeric sender ID: one-way, replies do not reach it */
  alphanumeric,

  /** A Messaging Service of the account, which picks the number */
  messagingService,
}

/** Provider config submitted by the caller, discriminated by `kind`. */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union IntegrationConfigInput {
  smtp: SmtpConfigInput,
  ses: SesConfigInput,
  sesCompatible: SesCompatibleConfigInput,
  inbox: InboxConfigInput,
  telegram: TelegramConfigInput,
  twilioApiKey: TwilioApiKeyConfigInput,
  twilioAuthToken: TwilioAuthTokenConfigInput,
}

/** Provider config as a create writes it, discriminated by `kind`: what an update takes, with the secrets a create has no stored one of required (ADR 0234) */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union CreateIntegrationConfigInput {
  smtp: SmtpConfigInput,
  ses: CreateSesConfigInput,
  sesCompatible: CreateSesCompatibleConfigInput,
  inbox: InboxConfigInput,
  telegram: CreateTelegramConfigInput,
  twilioApiKey: CreateTwilioApiKeyConfigInput,
  twilioAuthToken: CreateTwilioAuthTokenConfigInput,
}

/** Create an Integration. The provider and channel are derived from `config.kind`. A Test inbox (`inbox`) takes no credentials, never becomes the default by itself, and a second one is refused with 409. A Telegram bot (`telegram`) is checked with Telegram and its webhook set before the save; a refusal is a 400. A Twilio account (`twilioApiKey` or `twilioAuthToken`) is checked with Twilio and its sender's callbacks set before the save; a refusal is a 400 */
@example(#{
  name: "Primary SMTP",
  enabled: true,
  isDefault: true,
  maxPerSecond: 10,
  config: #{
    kind: "smtp",
    host: "smtp.example.com",
    port: 587,
    username: "mailer",
    password: "<smtp password>",
    from: "hello@example.com",
    fromName: "Example",
  },
})
model CreateIntegrationInput {
  /** Blank names it after where it sends from: its host, its region or endpoint, its bot or its sender */
  name: Name;

  enabled?: boolean;

  /** Whether it becomes its Channel's default. The first Integration of a Channel is its default whatever this says, except a Test inbox */
  isDefault?: boolean;

  /** Provider limit: most messages per second (1 to 10 000); omit or null for no limit, except on an SES-compatible service (`sesCompatible`), which requires it */
  maxPerSecond?: MaxPerSecond | null;

  /** Provider limit: most messages per rolling 24 hours (1 to 100 000 000); omit or null for no limit, except on an SES-compatible service (`sesCompatible`), which requires it */
  maxPerDay?: MaxPerDay | null;

  config: CreateIntegrationConfigInput;

  /** Name of a Preset from `presets_list` to read provider callbacks (bounces, complaints) with. A Telegram integration takes none: it always reads its bot's updates with the built-in `telegram` Preset. A Twilio integration always reads its callbacks with the built-in `twilio` Preset, which no other integration takes */
  preset?: string | null;

  /** The Preset's params, validated against its `paramsSchema`: read the schema first. A Telegram integration takes none; a Twilio integration takes the `twilio` Preset's `auth_token`, required beside an API key; one that sends with its Auth Token has its callbacks signed with that token when it is left out */
  params?: JsonObject;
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

  /** Name of a Preset from `presets_list`; null removes it. Changing it requires `params` in full: no secret carries over. A Telegram or Twilio integration's Preset is fixed, and no other integration takes the `telegram` or the `twilio` Preset */
  preset?: string | null;

  /** The Preset's params. A secret that is blank, omitted or `********` stays as saved; a new value rotates it (the old one stays valid until retired): a Twilio integration's `auth_token` rotates this way, leaving its send credentials as they are. A Telegram integration takes none */
  params?: JsonObject;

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

  /** The Test inbox: sends nothing outside and keeps each message as a Captured message */
  inbox,

  /** A Telegram bot, through the Bot API */
  telegram,

  /** A Twilio account, on the `sms` channel */
  twilio,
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

  /** True when SES said, at the last save, that it has no configuration set of that name: SES refuses every message that names it, and a refused message is not sent again, until the set exists. False when no set is named or SES did not answer */
  configurationSetMissing: boolean;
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

  /** True when SES said, at the last save, that it has no configuration set of that name: SES refuses every message that names it, and a refused message is not sent again, until the set exists. False when no set is named or SES did not answer */
  configurationSetMissing: boolean;
}

/** The Test inbox has no settings */
model InboxConfig {
  kind: "inbox";
}

/** A Telegram bot without its token: who it is, as Telegram said when it was connected */
model TelegramConfig {
  kind: "telegram";

  /** The bot's numeric Telegram id */
  botId: int64;

  /** The bot's @username, without the @ */
  username: string;
}

/** A Twilio account that sends with an API key, without its secret */
model TwilioApiKeyConfig {
  kind: "twilioApiKey";

  /** The Account SID */
  accountSid: string;

  /** The API key messages are sent with */
  apiKeySid: string;

  /** What messages go out from */
  from: string;

  /** What kind of sender `from` is */
  fromKind: SmsFromKind;

  /** Whether connecting pointed the sender's callbacks at the hook. False for an alphanumeric sender ID, which receives nothing, and when the credentials may not change the sender: then paste `hookUrl` into Twilio as the sender's inbound and status callback */
  callbacksSet: boolean;
}

/** A Twilio account that sends with its Auth Token, without it */
model TwilioAuthTokenConfig {
  kind: "twilioAuthToken";

  /** The Account SID */
  accountSid: string;

  /** What messages go out from */
  from: string;

  /** What kind of sender `from` is */
  fromKind: SmsFromKind;

  /** Whether connecting pointed the sender's callbacks at the hook. False for an alphanumeric sender ID, which receives nothing, and when the credentials may not change the sender: then paste `hookUrl` into Twilio as the sender's inbound and status callback */
  callbacksSet: boolean;
}

/** Provider config as returned, discriminated by `kind`. Secrets are omitted. */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union IntegrationConfig {
  smtp: SmtpConfig,
  ses: SesConfig,
  sesCompatible: SesCompatibleConfig,
  inbox: InboxConfig,
  telegram: TelegramConfig,
  twilioApiKey: TwilioApiKeyConfig,
  twilioAuthToken: TwilioAuthTokenConfig,
}

/** A Preset: how an Instance verifies and reads one provider's bounce and complaint callbacks */
model PresetResource {
  /** The name an Integration's `preset` refers to */
  name: string;

  /** What the Preset is for */
  description: string;

  /** JSON Schema (draft 2020-12) of the `params` an Integration of this Preset takes. A string marked `writeOnly` is a secret: it is never returned by a read. */
  paramsSchema: JsonObject;
}
