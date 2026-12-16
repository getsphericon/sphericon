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

/** Non-empty HTTP Basic account identifier without a colon. */
@minLength(1)
@pattern("^[^:]+$")
scalar SmsHttpAccountId extends string;

/** The configured sender of an SMS over HTTP Integration. */
@minLength(1)
scalar SmsHttpSender extends string;

/** SMS over HTTP on the `sms` channel. The configured HTTPS endpoint receives a JSON POST using HTTP Basic authentication. */
model SmsHttpConfig {
  kind: "smsHttp";

  /** HTTPS translator endpoint */
  endpoint: string;

  /** HTTP Basic account identifier */
  accountId: SmsHttpAccountId;

  /** Configured sender */
  from: SmsHttpSender;
}

/** SMS over HTTP credentials */
model SmsHttpConfigInputOf<Secret extends string> {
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
model SmsHttpConfigInput is SmsHttpConfigInputOf<KeptSecret>;

/** SMS over HTTP credentials as a create writes them */
model CreateSmsHttpConfigInput is SmsHttpConfigInputOf<NewSecret>;

/** A Workspace's own Twilio account on the `sms` channel, sending with an API key. Saving it reads the sender with the credentials (a wrong or revoked key is a 400) and points the sender's inbound messages, and a Messaging Service's delivery reports, at the integration's hook. The Auth Token that signs Twilio's callbacks is the `twilio` adapter's `authToken` setting (`inbound`), required beside an API key, kept and rotated apart from these credentials */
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

/** A Workspace's own Twilio account on the `sms` channel, sending with the account's Auth Token, which also signs the callbacks unless the `twilio` adapter's `authToken` setting (`inbound`) names another. Saving it reads the sender with the credentials and points the sender's inbound messages at the integration's hook */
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
  smsHttp: SmsHttpConfigInput,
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
  smsHttp: CreateSmsHttpConfigInput,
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

  /** SMS over HTTP, through an HTTPS translator */
  smsHttp,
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
  smsHttp: SmsHttpConfig,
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

/** A kind of Delivery notice a `generic` sender reports besides bounces, delays and drops, which it always may send */
enum GenericReport {
  /** The sender reports complaints */
  complaint,

  /** The sender reports deliveries of email */
  delivery,
}

/** The Inbound adapter names, as an Integration's provider lists the ones it takes */
enum InboundAdapterName {
  ses,
  postmark,
  mailgun,
  twilio,
  generic,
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

/** The name of a secret setting of the `generic` adapter */
enum GenericSecret {
  secret,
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

/** The `generic` Inbound adapter: the one extension point for a provider sphericon does not ship. The sender posts Delivery notices (one, or an array) signed with Standard Webhooks. A bounce reported as `hard` with a status code of a Sender rejection (subject 7 or 6, `x.3.4`, `x.2.3`, `x.1.7`, `x.1.8`, such as `5.7.1`) is read as a Sender rejection and suppresses no one: the code overrides `hard`. A bounce with no code keeps the verdict the sender sent. */
model GenericInboundInputOf<Secret extends string> {
  adapter: "generic";

  /** The `whsec_` secret the sender signs with. Rotates as `secret` of SES's event-publishing form does */
  secret: Secret;

  /** The kinds of notice, besides bounces, delays and drops, that this sender reports: a kind left out is stored but counts in no rate and no run of soft bounces. May be empty */
  reports: GenericReport[];

  /** Whether the SMS over HTTP translator forwards Inbound messages, independently of its Delivery notices. Defaults to false when omitted. */
  receivesReplies?: boolean;
}

/** The `generic` Inbound adapter as an update writes it */
model GenericInboundInput is GenericInboundInputOf<KeptSecret>;

/** The `generic` Inbound adapter as a create writes it */
model CreateGenericInboundInput is GenericInboundInputOf<NewSecret>;

/** The Inbound adapter an Integration reads its provider's callbacks with, and its settings, as an update writes it, discriminated by `adapter`. Changing the adapter requires its settings in full: no secret carries over. An Amazon SES integration may take `ses`; an SMTP integration may also take `postmark`, `mailgun` or `generic`; an SMS over HTTP integration may take `generic`; a Telegram integration always reads with `telegram`, and a Twilio integration with `twilio`, which no other integration takes */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "adapter" })
union InboundInput {
  ses: SesInboundInput,
  postmark: PostmarkInboundInput,
  mailgun: MailgunInboundInput,
  twilio: TwilioInboundInput,
  generic: GenericInboundInput,
  telegram: TelegramInboundInput,
}

/** The Inbound adapter of a create, discriminated by `adapter`: what an update takes, with the secrets a create has no stored one of required (ADR 0234) */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "adapter" })
union CreateInboundInput {
  ses: CreateSesInboundInput,
  postmark: CreatePostmarkInboundInput,
  mailgun: CreateMailgunInboundInput,
  twilio: CreateTwilioInboundInput,
  generic: CreateGenericInboundInput,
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

/** The `generic` Inbound adapter as saved */
model GenericInboundResource {
  adapter: "generic";

  /** Whether the SMS over HTTP translator forwards Inbound messages. */
  receivesReplies: boolean;

  /** What the sender reports besides bounces, delays and drops */
  reports: GenericReport[];

  /** The secret settings that have a stored value, which no read shows */
  secretsSet: GenericSecret[];

  /** The secret settings that are rotating: a retiring value is still accepted beside the current one */
  secretsRetiring: GenericSecret[];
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
  generic: GenericInboundResource,
  telegram: TelegramInboundResource,
}
