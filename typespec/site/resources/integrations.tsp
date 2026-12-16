using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;
using TypeSpec.OpenAPI;

namespace Sphericon;

// The console reads an Integration's config in the shape it writes it (ADR 0206): a secret is
// never read back, so the read gives it blank (`''`), which a write takes as keeping the stored
// one; a text left unset reads `''`, which a write takes as none. What only a read shows (the end of
// an SES access key, the bot Telegram named, the sender's kind) is taken back and ignored.

/** An SES configuration set's name as the console writes it: letters, digits, hyphens and underscores; blank names none */
@maxLength(64)
@pattern("^[A-Za-z0-9_-]*$")
scalar SiteSesConfigurationSet extends string;

/** An SMTP server's settings */
model SiteSmtpConfig {
  kind: "smtp";

  /** The server's host name */
  host: string;

  /** The server's port */
  port: int32;

  /** The user name it signs in with; `''` for a server that takes none */
  username: string;

  /** Never read back: always `''` */
  password: string;

  /** The From address */
  from: EmailAddress;

  /** The From name; `''` while none is set */
  fromName: string;
}

/** An SMTP server's settings as the console writes them */
@takesTheRead(SiteSmtpConfig)
model SiteSmtpConfigInput {
  kind: "smtp";

  /** The server's host name */
  @minLength(1)
  host: string;

  /** The server's port */
  port: int32;

  /** The user name it signs in with; blank for a server that takes none */
  username: string;

  /** The password; blank keeps the stored one while the host, the port and the user name stay */
  password: string;

  /** The From address */
  from: EmailAddress;

  /** The From name; blank for none */
  fromName: string;
}

/** An Amazon SES account's settings */
model SiteSesConfig {
  kind: "ses";

  /** The region it sends from */
  region: string;

  /** Never read back: always `''`; `accessKeyIdLast4` names the stored one */
  accessKeyId: string;

  /** Never read back: always `''` */
  secretAccessKey: string;

  /** The last 4 characters of the stored access key ID, for recognition */
  accessKeyIdLast4: string;

  /** The From address */
  from: EmailAddress;

  /** The From name; `''` while none is set */
  fromName: string;

  /** The SES configuration set every send names; `''` when sends go through the account's default pool */
  configurationSet: SiteSesConfigurationSet;

  /** True when SES said, at the last save, that it has no configuration set of that name: SES refuses every message that names it, and a refused message is not sent again, until the set exists. False when no set is named or SES did not answer */
  configurationSetMissing: boolean;
}

/** An SES-compatible service's settings, at its own endpoint */
model SiteSesCompatibleConfig {
  kind: "sesCompatible";

  /** The service's API endpoint, an https URL */
  endpoint: string;

  /** The region it sends from */
  region: string;

  /** Never read back: always `''`; `accessKeyIdLast4` names the stored one */
  accessKeyId: string;

  /** Never read back: always `''` */
  secretAccessKey: string;

  /** The last 4 characters of the stored access key ID, for recognition */
  accessKeyIdLast4: string;

  /** The From address */
  from: EmailAddress;

  /** The From name; `''` while none is set */
  fromName: string;

  /** The SES configuration set every send names; `''` when sends go through the account's default pool */
  configurationSet: SiteSesConfigurationSet;

  /** True when SES said, at the last save, that it has no configuration set of that name: SES refuses every message that names it, and a refused message is not sent again, until the set exists. False when no set is named or SES did not answer */
  configurationSetMissing: boolean;
}

/** An Amazon SES account's settings as the console writes them */
@takesTheRead(SiteSesConfig)
model SiteSesConfigInputOf<Secret extends string> {
  kind: "ses";
  ...SiteSesAccountInputOf<Secret>;
}

/** An Amazon SES account's settings as a save of the credentials writes them: a blank secret keeps the stored one */
model SiteSesConfigInput is SiteSesConfigInputOf<KeptSecret>;

/** An Amazon SES account's settings as a create writes them: its secrets are required */
model SiteCreateSesConfigInput is SiteSesConfigInputOf<NewSecret>;

/** An SES-compatible service's settings as the console writes them: the Amazon SES ones and its endpoint, required on every write */
@takesTheRead(SiteSesCompatibleConfig)
model SiteSesCompatibleConfigInputOf<Secret extends string> {
  kind: "sesCompatible";

  /** The service's API endpoint, an https URL */
  endpoint: SesEndpoint;

  ...SiteSesAccountInputOf<Secret>;
}

/** An SES-compatible service's settings as a save of the credentials writes them: a blank secret keeps the stored one while the region, the endpoint and the access key ID stay */
model SiteSesCompatibleConfigInput
  is SiteSesCompatibleConfigInputOf<KeptSecret>;

/** An SES-compatible service's settings as a create writes them: its secrets are required */
model SiteCreateSesCompatibleConfigInput
  is SiteSesCompatibleConfigInputOf<NewSecret>;

/** What an Amazon SES account and an SES-compatible service share, as the console writes it */
model SiteSesAccountInputOf<Secret extends string> {
  /** The region it sends from */
  @minLength(1)
  region: string;

  /** The access key ID; a save takes blank as keeping the stored one, a create requires it */
  accessKeyId: Secret;

  /** The secret access key; a save takes blank as keeping the stored one while the region, the endpoint and the access key ID stay */
  secretAccessKey: Secret;

  /** The From address */
  from: EmailAddress;

  /** The From name; blank for none */
  fromName: string;

  /** The SES configuration set every send names, to route it to a dedicated IP pool; blank sends through the account's default pool. Saving asks SES whether the set exists, best effort: an unknown set saves with `configurationSetMissing` and is never refused */
  configurationSet: SiteSesConfigurationSet;
}

/** A Telegram bot of the Workspace's own */
model SiteTelegramConfig {
  kind: "telegram";

  /** Never read back: always `''` */
  token: string;

  /** The bot's numeric Telegram id */
  botId: int64;

  /** The bot's username, as Telegram names it, without its leading at sign */
  username: string;
}

/** A Telegram bot as the console writes it. Saving it checks the token with Telegram and points the bot's webhook at the integration's hook, replacing any webhook the bot had: use a bot dedicated to sphericon */
@takesTheRead(SiteTelegramConfig)
model SiteTelegramConfigInputOf<Secret extends string> {
  kind: "telegram";

  /** The bot token @BotFather gives (`123456789:AA…`). A save takes blank as keeping the stored one, a create requires it; a token of another bot is refused */
  token: Secret;
}

/** A Telegram bot as a save of the credentials writes it: a blank token keeps the stored one */
model SiteTelegramConfigInput is SiteTelegramConfigInputOf<KeptSecret>;

/** A Telegram bot as a create writes it: its token is required */
model SiteCreateTelegramConfigInput is SiteTelegramConfigInputOf<NewSecret>;

/** SMS over HTTP on the `sms` channel. The configured HTTPS endpoint receives a JSON POST using HTTP Basic authentication. */
model SiteSmsHttpConfig {
  kind: "smsHttp";

  /** HTTPS translator endpoint */
  endpoint: string;

  /** HTTP Basic account identifier */
  accountId: SmsHttpAccountId;

  /** Configured sender */
  from: SmsHttpSender;

  /** Never read back: always an empty string */
  secret: string;
}

/** SMS over HTTP credentials */
@takesTheRead(SiteSmsHttpConfig)
model SiteSmsHttpConfigInputOf<Secret extends string> {
  kind: "smsHttp";

  /** HTTPS translator endpoint without user information or a fragment */
  endpoint: string;

  /** HTTP Basic account identifier, without a colon */
  accountId: SmsHttpAccountId;

  /** Configured sender */
  from: SmsHttpSender;

  /** Write-only HTTP Basic secret; blank keeps the stored secret for the same endpoint */
  secret: Secret;
}

/** SMS over HTTP credentials as an update writes them */
model SiteSmsHttpConfigInput is SiteSmsHttpConfigInputOf<KeptSecret>;

/** SMS over HTTP credentials as a create writes them */
model SiteCreateSmsHttpConfigInput is SiteSmsHttpConfigInputOf<NewSecret>;

/** A Workspace's own Twilio account on the `sms` channel, sending with an API key */
model SiteTwilioApiKeyConfig {
  kind: "twilioApiKey";

  /** The Account SID (`AC…`) */
  accountSid: string;

  /** The API key's SID (`SK…`) it sends with */
  apiKeySid: string;

  /** Never read back: always `''` */
  secret: string;

  /** What messages go out from: a phone number of the account in E.164 (`+15017250604`), an alphanumeric sender ID of up to 11 characters, or a Messaging Service SID (`MG…`) */
  from: string;

  /** What kind of sender `from` is */
  fromKind: SmsFromKind;

  /** Whether connecting pointed the sender's callbacks at the hook. False for an alphanumeric sender ID, which receives nothing, and when the credentials may not change the sender: then paste `hookUrl` into Twilio as the sender's inbound and status callback */
  callbacksSet: boolean;
}

/** A Workspace's own Twilio account on the `sms` channel, sending with the account's Auth Token */
model SiteTwilioAuthTokenConfig {
  kind: "twilioAuthToken";

  /** The Account SID (`AC…`) */
  accountSid: string;

  /** Never read back: always `''` */
  secret: string;

  /** What messages go out from: a phone number of the account in E.164 (`+15017250604`), an alphanumeric sender ID of up to 11 characters, or a Messaging Service SID (`MG…`) */
  from: string;

  /** What kind of sender `from` is */
  fromKind: SmsFromKind;

  /** Whether connecting pointed the sender's callbacks at the hook. False for an alphanumeric sender ID, which receives nothing, and when the credentials may not change the sender: then paste `hookUrl` into Twilio as the sender's inbound and status callback */
  callbacksSet: boolean;
}

/** A Twilio account sending with an API key, as the console writes it. Saving it reads the sender with the credentials (a wrong or revoked key is a 400) and points the sender's inbound messages, and a Messaging Service's delivery reports, at the integration's hook */
@takesTheRead(SiteTwilioApiKeyConfig)
model SiteTwilioApiKeyConfigInputOf<Secret extends string> {
  kind: "twilioApiKey";

  /** The Account SID (`AC…`) */
  @minLength(1)
  accountSid: string;

  /** The API key's SID (`SK…`) to send with */
  @minLength(1)
  apiKeySid: string;

  /** The API key's secret. A save takes blank as keeping the stored one while a create requires it, and the Account SID and the API key stay */
  secret: Secret;

  /** What messages go out from: a phone number of the account in E.164 (`+15017250604`), an alphanumeric sender ID of up to 11 characters, or a Messaging Service SID (`MG…`) */
  @minLength(1)
  from: string;
}

/** A Twilio account sending with its Auth Token, as the console writes it. Saving it reads the sender with the credentials and points the sender's inbound messages at the integration's hook */
@takesTheRead(SiteTwilioAuthTokenConfig)
model SiteTwilioAuthTokenConfigInputOf<Secret extends string> {
  kind: "twilioAuthToken";

  /** The Account SID (`AC…`) */
  @minLength(1)
  accountSid: string;

  /** The account's Auth Token. A save takes blank as keeping the stored one while a create requires it, and the Account SID stays. It also signs the callbacks: it becomes the `twilio` adapter's `authToken` setting */
  secret: Secret;

  /** What messages go out from: a phone number of the account in E.164 (`+15017250604`), an alphanumeric sender ID of up to 11 characters, or a Messaging Service SID (`MG…`) */
  @minLength(1)
  from: string;
}

/** A Twilio account sending with an API key as a save of the credentials writes it: a blank secret keeps the stored one */
model SiteTwilioApiKeyConfigInput is SiteTwilioApiKeyConfigInputOf<KeptSecret>;

/** A Twilio account sending with an API key as a create writes it: its secret is required */
model SiteCreateTwilioApiKeyConfigInput
  is SiteTwilioApiKeyConfigInputOf<NewSecret>;

/** A Twilio account sending with its Auth Token as a save of the credentials writes it: a blank secret keeps the stored one */
model SiteTwilioAuthTokenConfigInput
  is SiteTwilioAuthTokenConfigInputOf<KeptSecret>;

/** A Twilio account sending with its Auth Token as a create writes it: its secret is required */
model SiteCreateTwilioAuthTokenConfigInput
  is SiteTwilioAuthTokenConfigInputOf<NewSecret>;

/** An Integration's config as the console reads it, discriminated by `kind` */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union SiteIntegrationConfig {
  smtp: SiteSmtpConfig,
  ses: SiteSesConfig,
  sesCompatible: SiteSesCompatibleConfig,
  inbox: InboxConfig,
  telegram: SiteTelegramConfig,
  twilioApiKey: SiteTwilioApiKeyConfig,
  twilioAuthToken: SiteTwilioAuthTokenConfig,
  smsHttp: SiteSmsHttpConfig,
}

/** An Integration's config as the console writes it, discriminated by `kind` */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union SiteIntegrationConfigInput {
  smtp: SiteSmtpConfigInput,
  ses: SiteSesConfigInput,
  sesCompatible: SiteSesCompatibleConfigInput,
  inbox: InboxConfigInput,
  telegram: SiteTelegramConfigInput,
  twilioApiKey: SiteTwilioApiKeyConfigInput,
  twilioAuthToken: SiteTwilioAuthTokenConfigInput,
  smsHttp: SiteSmsHttpConfigInput,
}

/** An Integration's config as a create writes it, discriminated by `kind`: what a save of the credentials takes, with the secrets a create has no stored one of required (ADR 0234) */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union SiteCreateIntegrationConfigInput {
  smtp: SiteSmtpConfigInput,
  ses: SiteCreateSesConfigInput,
  sesCompatible: SiteCreateSesCompatibleConfigInput,
  inbox: InboxConfigInput,
  telegram: SiteCreateTelegramConfigInput,
  twilioApiKey: SiteCreateTwilioApiKeyConfigInput,
  twilioAuthToken: SiteCreateTwilioAuthTokenConfigInput,
  smsHttp: SiteCreateSmsHttpConfigInput,
}

// The console reads an Integration's Inbound adapter in the shape it writes it, as it does its
// config (ADR 0206): a secret is never read back, so the read gives it blank (`''`), which an update
// takes as keeping the saved one. What only a read shows (which secrets are set or rotating) is
// taken back and ignored.

/** SES's SNS form as the console reads it */
model SiteSesSnsForm {
  form: "sns";

  /** The topic the notifications are read from */
  topic: string;
}

/** SES's event-publishing form as the console reads it */
model SiteSesEventPublishingForm {
  form: "eventPublishing";

  /** The HTTP basic auth user name */
  user: string;

  /** Never read back: always `''` */
  secret: string;

  /** The secret settings that have a stored value */
  secretsSet: SesEventPublishingSecret[];

  /** The secret settings that are rotating: a retiring value is still accepted beside the current one */
  secretsRetiring: SesEventPublishingSecret[];
}

/** The form SES's callbacks are read in, as the console reads it */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "form" })
union SiteSesForm {
  sns: SiteSesSnsForm,
  eventPublishing: SiteSesEventPublishingForm,
}

/** Amazon SES's Inbound adapter as the console reads it */
model SiteSesInbound {
  adapter: "ses";
  form: SiteSesForm;
}

/** Postmark's Inbound adapter as the console reads it */
model SitePostmarkInbound {
  adapter: "postmark";

  /** The basic auth user name the webhook is verified with */
  user: string;

  /** Never read back: always `''` */
  secret: string;

  /** The secret settings that have a stored value */
  secretsSet: PostmarkSecret[];

  /** The secret settings that are rotating: a retiring value is still accepted beside the current one */
  secretsRetiring: PostmarkSecret[];
}

/** Mailgun's Inbound adapter as the console reads it */
model SiteMailgunInbound {
  adapter: "mailgun";

  /** Never read back: always `''` */
  signingKey: string;

  /** The secret settings that have a stored value */
  secretsSet: MailgunSecret[];

  /** The secret settings that are rotating: a retiring value is still accepted beside the current one */
  secretsRetiring: MailgunSecret[];
}

/** Twilio's Inbound adapter as the console reads it */
model SiteTwilioInbound {
  adapter: "twilio";

  /** Never read back: always `''` */
  authToken: string;

  /** The secret settings that have a stored value */
  secretsSet: TwilioSecret[];

  /** The secret settings that are rotating: a retiring value is still accepted beside the current one */
  secretsRetiring: TwilioSecret[];
}

/** The `generic` Inbound adapter as the console reads it */
model SiteGenericInbound {
  adapter: "generic";

  /** Never read back: always `''` */
  secret: string;

  /** What the sender reports besides bounces, delays and drops */
  reports: GenericReport[];

  /** Whether the SMS over HTTP translator forwards Inbound messages */
  receivesReplies: boolean;

  /** The secret settings that have a stored value */
  secretsSet: GenericSecret[];

  /** The secret settings that are rotating: a retiring value is still accepted beside the current one */
  secretsRetiring: GenericSecret[];
}

/** Telegram's Inbound adapter as the console reads it: it has no setting */
model SiteTelegramInbound {
  adapter: "telegram";
}

/** An Integration's Inbound adapter as the console reads it, discriminated by `adapter` */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "adapter" })
union SiteInbound {
  ses: SiteSesInbound,
  postmark: SitePostmarkInbound,
  mailgun: SiteMailgunInbound,
  twilio: SiteTwilioInbound,
  generic: SiteGenericInbound,
  telegram: SiteTelegramInbound,
}

/** SES's SNS form as the console writes it */
@takesTheRead(SiteSesSnsForm)
model SiteSesSnsFormInput {
  ...SesSnsFormInput;
}

/** SES's event-publishing form as the console writes it */
@takesTheRead(SiteSesEventPublishingForm)
model SiteSesEventPublishingFormInputOf<Secret extends string> {
  ...SesEventPublishingFormInputOf<Secret>;
}

/** SES's event-publishing form as an update writes it: a blank secret keeps the saved one */
model SiteSesEventPublishingFormInput
  is SiteSesEventPublishingFormInputOf<KeptSecret>;

/** SES's event-publishing form as a create writes it: its secret is required */
model SiteCreateSesEventPublishingFormInput
  is SiteSesEventPublishingFormInputOf<NewSecret>;

/** The form SES's callbacks are read in, as an update writes it */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "form" })
union SiteSesFormInput {
  sns: SiteSesSnsFormInput,
  eventPublishing: SiteSesEventPublishingFormInput,
}

/** The form SES's callbacks are read in, as a create writes it */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "form" })
union SiteCreateSesFormInput {
  sns: SiteSesSnsFormInput,
  eventPublishing: SiteCreateSesEventPublishingFormInput,
}

/** Amazon SES's Inbound adapter as the console writes it */
@takesTheRead(SiteSesInbound)
model SiteSesInboundInput {
  adapter: "ses";
  form: SiteSesFormInput;
}

/** Amazon SES's Inbound adapter as a create writes it */
model SiteCreateSesInboundInput {
  adapter: "ses";
  form: SiteCreateSesFormInput;
}

/** Postmark's Inbound adapter as the console writes it */
@takesTheRead(SitePostmarkInbound)
model SitePostmarkInboundInputOf<Secret extends string> {
  ...PostmarkInboundInputOf<Secret>;
}

/** Postmark's Inbound adapter as an update writes it: a blank secret keeps the saved one */
model SitePostmarkInboundInput is SitePostmarkInboundInputOf<KeptSecret>;

/** Postmark's Inbound adapter as a create writes it: its secret is required */
model SiteCreatePostmarkInboundInput is SitePostmarkInboundInputOf<NewSecret>;

/** Mailgun's Inbound adapter as the console writes it */
@takesTheRead(SiteMailgunInbound)
model SiteMailgunInboundInputOf<Secret extends string> {
  ...MailgunInboundInputOf<Secret>;
}

/** Mailgun's Inbound adapter as an update writes it: a blank signing key keeps the saved one */
model SiteMailgunInboundInput is SiteMailgunInboundInputOf<KeptSecret>;

/** Mailgun's Inbound adapter as a create writes it: its signing key is required */
model SiteCreateMailgunInboundInput is SiteMailgunInboundInputOf<NewSecret>;

/** Twilio's Inbound adapter as the console writes it */
@takesTheRead(SiteTwilioInbound)
model SiteTwilioInboundInputOf<Secret extends string> {
  ...TwilioInboundInputOf<Secret>;
}

/** Twilio's Inbound adapter as an update writes it: a blank Auth Token keeps the saved one */
model SiteTwilioInboundInput is SiteTwilioInboundInputOf<KeptSecret>;

/** Twilio's Inbound adapter as a create writes it: its Auth Token may be blank for an account that sends with its Auth Token, which signs the callbacks too */
model SiteCreateTwilioInboundInput is SiteTwilioInboundInputOf<KeptSecret>;

/** The `generic` Inbound adapter as the console writes it */
@takesTheRead(SiteGenericInbound)
model SiteGenericInboundInputOf<Secret extends string> {
  ...GenericInboundInputOf<Secret>;
}

/** The `generic` Inbound adapter as an update writes it: a blank secret keeps the saved one */
model SiteGenericInboundInput is SiteGenericInboundInputOf<KeptSecret>;

/** The `generic` Inbound adapter as a create writes it: its secret is required */
model SiteCreateGenericInboundInput is SiteGenericInboundInputOf<NewSecret>;

/** Telegram's Inbound adapter as the console writes it */
@takesTheRead(SiteTelegramInbound)
model SiteTelegramInboundInput {
  ...TelegramInboundInput;
}

/** An Integration's Inbound adapter as an update writes it, discriminated by `adapter`. Changing the adapter requires its settings in full: no secret carries over */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "adapter" })
union SiteInboundInput {
  ses: SiteSesInboundInput,
  postmark: SitePostmarkInboundInput,
  mailgun: SiteMailgunInboundInput,
  twilio: SiteTwilioInboundInput,
  generic: SiteGenericInboundInput,
  telegram: SiteTelegramInboundInput,
}

/** An Integration's Inbound adapter as a create writes it: what an update takes, with the secrets a create has no stored one of required (ADR 0234) */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "adapter" })
union SiteCreateInboundInput {
  ses: SiteCreateSesInboundInput,
  postmark: SiteCreatePostmarkInboundInput,
  mailgun: SiteCreateMailgunInboundInput,
  twilio: SiteCreateTwilioInboundInput,
  generic: SiteCreateGenericInboundInput,
  telegram: SiteTelegramInboundInput,
}

/** Connect a provider from the console. The provider and channel are derived from `config.kind`. A Test inbox (`inbox`) takes no credentials, never becomes the default by itself, and a second one is refused with 409. A Telegram bot (`telegram`) is checked with Telegram and its webhook set before the save; a refusal is a 400. A Twilio account (`twilioApiKey` or `twilioAuthToken`) is checked with Twilio and its sender's callbacks set before the save; a refusal is a 400 */
model SiteCreateIntegrationInput {
  /** Blank names it after where it sends from: its host, its region or endpoint, its bot or its sender */
  name?: Name;

  /** Whether it may be used for sending; true when omitted */
  enabled?: boolean;

  /** Whether it becomes its Channel's default. The first Integration of a Channel is its default whatever this says, except a Test inbox */
  isDefault?: boolean;

  /** Provider limit: most messages per second (1 to 10 000); omit or null for no limit, except on an SES-compatible service (`sesCompatible`), which requires it */
  maxPerSecond?: MaxPerSecond | null;

  /** Provider limit: most messages per rolling 24 hours (1 to 100 000 000); omit or null for no limit, except on an SES-compatible service (`sesCompatible`), which requires it */
  maxPerDay?: MaxPerDay | null;

  config: SiteCreateIntegrationConfigInput;

  /** The Inbound adapter to read provider callbacks with, and its settings. */
  inbound?: SiteCreateInboundInput | null;
}

/** Request body for updating an integration from the console: the /api body without its `revision`, which a console write never names (ADR 0205), without its `config`, which the credentials are saved with (`saveCredentials`), and with its own `inbound` */
@takesTheRead(SiteIntegrationResource)
model SiteUpdateIntegrationInput {
  ...OmitProperties<UpdateIntegrationInput, "revision" | "config" | "inbound">;

  /** The Inbound adapter to read provider callbacks with; null removes it, omit to keep. Changing the adapter requires its settings in full: no secret carries over. A blank secret stays as saved; a new value rotates it */
  inbound?: SiteInboundInput | null;
}

/** Save an Integration's credentials from the console: new ones, or the stored ones again (a blank secret), which the provider checks anew */
@takesTheRead(SiteIntegrationResource)
model SiteSaveIntegrationCredentialsInput {
  /** The config, of the Integration's own kind */
  config: SiteIntegrationConfigInput;
}

// --- Resource + request bodies ---

/** A workspace sending-provider integration */
@resource("integrations")
@segment("integrations")
@parentResource(SiteWorkspaceResource)
model SiteIntegrationResource {
  /** Unique identifier */
  @key
  id: EntityId;

  /** Human-readable label */
  name: string;

  /** Delivery channel */
  channel: IntegrationChannel;

  /** Concrete provider */
  provider: IntegrationProvider;

  /** Whether this integration may be used for sending */
  enabled: boolean;

  /** Whether this is the default provider for its channel */
  isDefault: boolean;

  /** Provider limit: most messages per second; null means no per-second limit */
  maxPerSecond: int32 | null;

  /** Provider limit: most messages per rolling 24 hours; null means no daily limit */
  maxPerDay: int32 | null;

  /** The Provider limit as enforced (manual and provider-reported values) and 24-hour usage */
  providerLimit: ProviderLimitStatus;

  /** Provider config, its secrets blank */
  config: SiteIntegrationConfig;

  /** The Inbound adapter this Integration's provider callbacks are read with, with its settings; null when it names none */
  inbound: SiteInbound | null;

  /** The Inbound adapters this Integration's provider lets a caller choose among: empty where its adapter is fixed (a Telegram bot's, a Twilio account's) or it takes none (the Test inbox) */
  inboundAdapters: InboundAdapterName[];

  /** Where the provider posts this Integration's callbacks: paste it into the provider. The key in it is an address, not the authentication (the adapter's signature or secret is) */
  hookUrl: string;

  /** When the latest accepted Delivery notice arrived. The value is null until the first notice. */
  lastDeliveryNoticeAt: Timestamp | null;

  /** When the integration was deleted (discarded); null while it is kept. A deleted integration is no longer listed, is read-only and cannot be restored, but stays readable by id for the history that names it; it is never the default, takes no new work, and its hook still reads the provider's callbacks (a Telegram bot's webhook is removed, so Telegram sends it none). */
  discardedAt: Timestamp | null;

  /** The revision of the state this answer shows (ADR 0119): an update may carry it, and it is ignored (ADR 0205). A provider's reading of the integration (its quota, standing and refusal) does not move it */
  revision: Revision;

  /** Creation timestamp */
  createdAt: Timestamp;

  /** Last update timestamp */
  updatedAt: Timestamp;
}

// Bespoke (not WorkspaceCrud): `list` returns a bare array, not a paginated
// envelope. Nesting under /workspaces/{workspaceId} comes from @parentResource + @autoRoute.
@tag("Site Integrations")
namespace SiteIntegrations {
  /** List the workspace's sending-provider integrations; a deleted one is not listed */
  @listsResource(SiteIntegrationResource)
  @get
  @autoRoute
  @requiresPermissions(#[])
  op list(...ResourceCollectionParameters<SiteIntegrationResource>):
    | {
        @statusCode statusCode: 200;
        @body body: SiteIntegrationResource[];
      }
    | Problem;

  /** Create an integration. Owners and admins only. */
  @createsResource(SiteIntegrationResource)
  @post
  @autoRoute
  @requiresPermissions(#[Permission.integrationsManage])
  op create(
    ...ResourceCollectionParameters<SiteIntegrationResource>,
    @body body: SiteCreateIntegrationInput,
  ):
    | {
        @statusCode statusCode: 201;
        @body body: SiteIntegrationResource;
      }
    | Problem;

  /** Get an integration by id, deleted or not */
  @readsResource(SiteIntegrationResource)
  @get
  @autoRoute
  @requiresPermissions(#[])
  op get(...ResourceParameters<SiteIntegrationResource>):
    | SiteIntegrationResource
    | Problem;

  /** Update an integration; a deleted one is read-only and answers 404. Owners and admins only. */
  @updatesResource(SiteIntegrationResource)
  @put
  @autoRoute
  @requiresPermissions(#[Permission.integrationsManage])
  op update(
    ...ResourceParameters<SiteIntegrationResource>,
    @body body: SiteUpdateIntegrationInput,
  ): SiteIntegrationResource | Problem;

  /** Save the integration's credentials: new ones, or the stored ones again, which the provider checks anew; a provider that refused them at a send holds the integration until it accepts them here. A config of another kind is refused; a deleted integration answers 404. Owners and admins only. */
  @action("credentials")
  @put
  @autoRoute
  @requiresPermissions(#[Permission.integrationsManage])
  op saveCredentials(
    ...ResourceParameters<SiteIntegrationResource>,
    @body body: SiteSaveIntegrationCredentialsInput,
  ): SiteIntegrationResource | Problem;

  /** Replace the integration's hook key: the old hook URL stops working at once; an enabled Telegram integration's webhook follows it (Telegram's refusal is a 400); a deleted integration answers 404. Owners and admins only. */
  @action("regenerate-key")
  @post
  @autoRoute
  @requiresPermissions(#[Permission.integrationsManage])
  op regenerateKey(...ResourceParameters<SiteIntegrationResource>):
    | SiteIntegrationResource
    | Problem;

  /** Delete an integration for good: it leaves the list, gives up the default and is never restored; what it sent keeps its history. Refused with 409 while a scheduled or sending broadcast, or an active email automation through the default, uses it. A Telegram integration's webhook is removed, best effort. Owners and admins only. */
  @deletesResource(SiteIntegrationResource)
  @delete
  @autoRoute
  @requiresPermissions(#[Permission.integrationsManage])
  op delete(...ResourceParameters<SiteIntegrationResource>):
    | NoContentResponse
    | Problem;
}
