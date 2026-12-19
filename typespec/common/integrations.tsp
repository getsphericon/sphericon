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
  configurationSetMissing: boolean;
  compatible: boolean;
}

/** The https URL of an SES-compatible service's API (e.g. a self-hosted gateway) */
@pattern("^https://\\S+$")
@maxLength(2048)
scalar SesEndpoint extends string;

/** The Test inbox takes no credentials: a Workspace has at most one */
model InboxConfigInput {
  kind: "inbox";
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
  connectedSmtp: ConnectedSmtpConfigInput,
  connectedSes: ConnectedSesConfigInput,
  inbox: InboxConfigInput,
  connectedTelegram: ConnectedTelegramConfigInput,
  connectedSms: ConnectedSmsConfigInput,
}

/** Sender settings submitted on creation, discriminated by `kind`. */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union CreateIntegrationConfigInput {
  connectedSmtp: ConnectedSmtpConfigInput,
  connectedSes: ConnectedSesConfigInput,
  inbox: InboxConfigInput,
  connectedTelegram: ConnectedTelegramConfigInput,
  connectedSms: ConnectedSmsConfigInput,
}

/**
 * Create a Sending integration. Authorize the Provider in a Connection first when the sender
 * configuration takes a `connectionId`. The configuration kind determines the Channel and Provider.
 * A Test inbox (`inbox`) needs no credentials. A second Test inbox is refused with 409.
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

  /** Whether it becomes its Channel's default. The first Integration of a Channel is its default whatever this says, except a Test inbox */
  isDefault?: boolean;

  /** Provider limit: most messages per second (1 to 10 000); omit or null for no limit, except on an SES-compatible service (`sesCompatible`), which requires it */
  maxPerSecond?: MaxPerSecond | null;

  /** Provider limit: most messages per rolling 24 hours (1 to 100 000 000); omit or null for no limit, except on an SES-compatible service (`sesCompatible`), which requires it */
  maxPerDay?: MaxPerDay | null;

  config: CreateIntegrationConfigInput;

  /** The Inbound adapter to read provider callbacks with, and its settings. */
  inbound?: CreateInboundInput | null;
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

  /** The Test inbox: sends nothing outside and keeps each message as a Captured message */
  inbox,

  /** A Telegram bot, through the Bot API */
  telegram,

  /** A Twilio account, on the `sms` channel */
  twilio,

  /** An SMS route through a Connection, whichever provider the Connection is of. */
  sms,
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
  connectedSmtp: ConnectedSmtpConfig,
  connectedSes: ConnectedSesConfig,
  smtp: SmtpConfig,
  ses: SesConfig,
  sesCompatible: SesCompatibleConfig,
  inbox: InboxConfig,
  telegram: TelegramConfig,
  connectedTelegram: ConnectedTelegramConfig,
  twilioApiKey: TwilioApiKeyConfig,
  twilioAuthToken: TwilioAuthTokenConfig,
  connectedSms: ConnectedSmsConfig,
}

// --- Inbound adapter (ADR 0254) ---
//
// An Integration reads its provider's callbacks with a built-in Inbound adapter and that adapter's
// own typed settings. They are written as an Integration's `config` is: a union on the adapter's
// name, each arm declaring only its own settings (SES's is itself a union on its `form`), with the
// secrets generic over `KeptSecret` (an update) and `NewSecret` (a create), ADR 0234. A provider's
// adapter is one more arm of each union (docs/architecture/inbound-adapters.md).

/** The ARN of an Amazon SNS topic, `arn:aws:sns:<region>:<account>:<name>` */
@pattern("^arn:aws[a-z-]*:sns:[a-z0-9-]+:\\d+:[A-Za-z0-9_-]+$")
scalar SnsTopicArn extends string;

/** The user name an HTTP basic auth callback is posted with */
@minLength(1)
scalar BasicAuthUser extends string;

/** The Inbound adapter names, as an Integration's provider lists the ones it takes */
enum InboundAdapterName {
  ses,
  postmark,
  mailgun,
  twilio,
  telegram,
}

/** The name of a secret setting of the SES adapter's event-publishing form */
enum SesEventPublishingSecret {
  secret,
}

/** The name of a secret setting of the Postmark adapter */
enum PostmarkSecret {
  secret,
}

/** The name of a secret setting of the Mailgun adapter */
enum MailgunSecret {
  signingKey,
}

/** The name of a secret setting of the Twilio adapter */
enum TwilioSecret {
  authToken,
}

/** SES's SNS form (`sns`): signed notifications of the one topic your SES events are published to. A signed notification from any other topic is refused */
model SesSnsFormInput {
  form: "sns";

  /** The SNS topic your SES events are published to */
  topic: SnsTopicArn;
}

/** SES's event-publishing form (`eventPublishing`): the Amazon EventBridge event that carries an SES event, posted to the hook URL by an EventBridge API destination (or by your own forwarder in the same shape: the SES event as `detail`, and an `id` that stays the same on a retry), verified by HTTP basic auth */
model SesEventPublishingFormInputOf<Secret extends string> {
  form: "eventPublishing";

  /** The HTTP basic auth user name the sender posts with */
  user: BasicAuthUser;

  /** The HTTP basic auth password the sender posts with. Stored encrypted, never returned. On an update blank keeps the saved one while the adapter and form stay the same, and a new one rotates it: the old one stays accepted until it is retired. A create requires it */
  secret: Secret;
}

/** SES's event-publishing form as an update writes it */
model SesEventPublishingFormInput is SesEventPublishingFormInputOf<KeptSecret>;

/** SES's event-publishing form as a create writes it */
model CreateSesEventPublishingFormInput
  is SesEventPublishingFormInputOf<NewSecret>;

/** The form SES's callbacks are read in, with its settings, as an update writes it. Changing the form requires the new form's settings in full: no secret carries over */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "form" })
union SesFormInput {
  sns: SesSnsFormInput,
  eventPublishing: SesEventPublishingFormInput,
}

/** The form SES's callbacks are read in, as a create writes it */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "form" })
union CreateSesFormInput {
  sns: SesSnsFormInput,
  eventPublishing: CreateSesEventPublishingFormInput,
}

/** Amazon SES's Inbound adapter, as an update writes it: its events arrive in an SNS notification or posted as they are, the `form` */
model SesInboundInput {
  adapter: "ses";
  form: SesFormInput;
}

/** Amazon SES's Inbound adapter as a create writes it */
model CreateSesInboundInput {
  adapter: "ses";
  form: CreateSesFormInput;
}

/** Postmark's Inbound adapter: the basic auth user name and password its webhook URL carries. Postmark does not sign webhooks, so basic auth is its documented protection */
model PostmarkInboundInputOf<Secret extends string> {
  adapter: "postmark";

  /** The basic auth user name set in the webhook URL */
  user: BasicAuthUser;

  /** The basic auth password set in the webhook URL. Rotates as `secret` of SES's event-publishing form does */
  secret: Secret;
}

/** Postmark's Inbound adapter as an update writes it */
model PostmarkInboundInput is PostmarkInboundInputOf<KeptSecret>;

/** Postmark's Inbound adapter as a create writes it */
model CreatePostmarkInboundInput is PostmarkInboundInputOf<NewSecret>;

/** Mailgun's Inbound adapter */
model MailgunInboundInputOf<Secret extends string> {
  adapter: "mailgun";

  /** The account-wide HTTP webhook signing key (Mailgun's Settings, API Security; not an API key). Rotates as `secret` of SES's event-publishing form does */
  signingKey: Secret;
}

/** Mailgun's Inbound adapter as an update writes it */
model MailgunInboundInput is MailgunInboundInputOf<KeptSecret>;

/** Mailgun's Inbound adapter as a create writes it */
model CreateMailgunInboundInput is MailgunInboundInputOf<NewSecret>;

/** Twilio's Inbound adapter. Only a Twilio integration takes it, and it takes no other adapter */
model TwilioInboundInputOf<Secret extends string> {
  adapter: "twilio";

  /** The Auth Token of the Twilio account, which signs every callback even when messages are sent with an API key. Rotates as `secret` of SES's event-publishing form does. A Twilio account that sends with its Auth Token has its callbacks signed with that token when a create leaves the adapter out */
  authToken: Secret;
}

/** Twilio's Inbound adapter as an update writes it */
model TwilioInboundInput is TwilioInboundInputOf<KeptSecret>;

/** Twilio's Inbound adapter as a create writes it. Its Auth Token may be left blank only for an account that sends with its Auth Token, which then signs the callbacks too: the server fills it in. With an API key it is required, since a create has no stored one to keep */
model CreateTwilioInboundInput is TwilioInboundInputOf<KeptSecret>;

/** Telegram's Inbound adapter: it has no setting, since the app generates the webhook's secret token and registers it with the bot. A Telegram integration always reads with it: a write may name it, as read, to leave it as it is, and cannot remove it */
model TelegramInboundInput {
  adapter: "telegram";
}

/** The Inbound adapter an Integration reads its provider's callbacks with, and its settings, as an update writes it, discriminated by `adapter`. Changing the adapter requires its settings in full: no secret carries over. An Amazon SES integration may take `ses`; an SMTP integration may also take `postmark` or `mailgun`; a Telegram integration always reads with `telegram`, and a Twilio integration with `twilio`, which no other integration takes */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "adapter" })
union InboundInput {
  ses: SesInboundInput,
  postmark: PostmarkInboundInput,
  mailgun: MailgunInboundInput,
  twilio: TwilioInboundInput,
  telegram: TelegramInboundInput,
}

/** The Inbound adapter of a create, discriminated by `adapter`: what an update takes, with the secrets a create has no stored one of required (ADR 0234) */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "adapter" })
union CreateInboundInput {
  ses: CreateSesInboundInput,
  postmark: CreatePostmarkInboundInput,
  mailgun: CreateMailgunInboundInput,
  twilio: CreateTwilioInboundInput,
  telegram: TelegramInboundInput,
}

/** SES's SNS form as saved */
model SesSnsFormResource {
  form: "sns";

  /** The topic the notifications are read from */
  topic: string;
}

/** SES's event-publishing form as saved */
model SesEventPublishingFormResource {
  form: "eventPublishing";

  /** The HTTP basic auth user name */
  user: string;

  /** The secret settings that have a stored value, which no read shows */
  secretsSet: SesEventPublishingSecret[];

  /** The secret settings that are rotating: a retiring value is still accepted beside the current one */
  secretsRetiring: SesEventPublishingSecret[];
}

/** The form SES's callbacks are read in, as saved */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "form" })
union SesFormResource {
  sns: SesSnsFormResource,
  eventPublishing: SesEventPublishingFormResource,
}

/** Amazon SES's Inbound adapter as saved */
model SesInboundResource {
  adapter: "ses";
  form: SesFormResource;
}

/** Postmark's Inbound adapter as saved */
model PostmarkInboundResource {
  adapter: "postmark";

  /** The basic auth user name the webhook is verified with */
  user: string;

  /** The secret settings that have a stored value, which no read shows */
  secretsSet: PostmarkSecret[];

  /** The secret settings that are rotating: a retiring value is still accepted beside the current one */
  secretsRetiring: PostmarkSecret[];
}

/** Mailgun's Inbound adapter as saved */
model MailgunInboundResource {
  adapter: "mailgun";

  /** The secret settings that have a stored value, which no read shows */
  secretsSet: MailgunSecret[];

  /** The secret settings that are rotating: a retiring value is still accepted beside the current one */
  secretsRetiring: MailgunSecret[];
}

/** Twilio's Inbound adapter as saved */
model TwilioInboundResource {
  adapter: "twilio";

  /** The secret settings that have a stored value, which no read shows */
  secretsSet: TwilioSecret[];

  /** The secret settings that are rotating: a retiring value is still accepted beside the current one */
  secretsRetiring: TwilioSecret[];
}

/** Telegram's Inbound adapter as saved: the webhook's secret token is generated by the app and never shown */
model TelegramInboundResource {
  adapter: "telegram";
}

/** The Inbound adapter an Integration reads its callbacks with, as saved */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "adapter" })
union InboundResource {
  ses: SesInboundResource,
  postmark: PostmarkInboundResource,
  mailgun: MailgunInboundResource,
  twilio: TwilioInboundResource,
  telegram: TelegramInboundResource,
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

/** The settings and callback setup outcome for a Connection-backed SMS sender. */
model ConnectedSmsConfig {
  ...ConnectedSmsConfigInput;
  callbacksSet: boolean;
}
