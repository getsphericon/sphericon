using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;
using TypeSpec.OpenAPI;

namespace Sphericon;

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

/** The sender settings of an SMTP, Mailgun or Postmark Connection. */
model SiteConnectedSmtpConfig {
  kind: "connectedSmtp";
  connectionId: EntityId;
  from: EmailAddress;
  fromName: string;
}

@takesTheRead(SiteConnectedSmtpConfig)
model SiteConnectedSmtpConfigInput is SiteConnectedSmtpConfig;

/** The app-owned settings of a sender using an SES Connection. */
@takesTheRead(SiteConnectedSesConfig)
model SiteConnectedSesConfigInput {
  kind: "connectedSes";
  connectionId: EntityId;
  from: EmailAddress;
  fromName: string;
  configurationSet: SiteSesConfigurationSet;
}

model SiteConnectedSesConfig {
  ...SiteConnectedSesConfigInput;
  configurationSetMissing: boolean;
  compatible: boolean;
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

/** An Integration's config as the console reads it, discriminated by `kind` */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union SiteIntegrationConfig {
  connectedSmtp: SiteConnectedSmtpConfig,
  smtp: SiteSmtpConfig,
  ses: SiteSesConfig,
  sesCompatible: SiteSesCompatibleConfig,
  inbox: InboxConfig,
  telegram: SiteTelegramConfig,
  connectedTelegram: ConnectedTelegramConfig,
  twilioApiKey: SiteTwilioApiKeyConfig,
  twilioAuthToken: SiteTwilioAuthTokenConfig,
  connectedSms: ConnectedSmsConfig,
  connectedSes: SiteConnectedSesConfig,
}

/** An Integration's config as the console writes it, discriminated by `kind` */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union SiteIntegrationConfigInput {
  connectedSmtp: SiteConnectedSmtpConfigInput,
  connectedTelegram: ConnectedTelegramConfigInput,
  connectedSms: ConnectedSmsConfigInput,
  connectedSes: SiteConnectedSesConfigInput,
}

/** The Connection and sender settings used to create an Integration */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union SiteCreateIntegrationConfigInput {
  connectedSmtp: SiteConnectedSmtpConfigInput,
  inbox: InboxConfigInput,
  connectedTelegram: ConnectedTelegramConfigInput,
  connectedSms: ConnectedSmsConfigInput,
  connectedSes: SiteConnectedSesConfigInput,
}

// The console reads an Integration's Inbound adapter in the shape it writes it, as it does its
// previous inline config (ADR 0206): a secret is never read back, so the read gives it blank (`''`), which an update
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
  telegram: SiteTelegramInboundInput,
}

/** An Integration's Inbound adapter as a create writes it: what an update takes, with the secrets a create has no stored one of required (ADR 0234) */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "adapter" })
union SiteCreateInboundInput {
  ses: SiteCreateSesInboundInput,
  postmark: SiteCreatePostmarkInboundInput,
  mailgun: SiteCreateMailgunInboundInput,
  twilio: SiteCreateTwilioInboundInput,
  telegram: SiteTelegramInboundInput,
}

/** Connect a provider from the console. The provider and channel are derived from `config.kind`. A Test inbox (`inbox`) takes no credentials, never becomes the default by itself, and a second one is refused with 409. A Telegram bot (`telegram`) is checked with Telegram and its webhook set before the save; a refusal is a 400. A Connection-backed SMS sender is checked against the provider before the save */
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

/** Request body for updating an integration from the console: the /api body without its `revision`, which a console write never names (ADR 0205), without its `config`, which the console saves with `saveCredentials`, and with its own `inbound` */
@takesTheRead(SiteIntegrationResource)
model SiteUpdateIntegrationInput {
  ...OmitProperties<UpdateIntegrationInput, "revision" | "config" | "inbound">;

  /** The Inbound adapter to read provider callbacks with; null removes it, omit to keep. Changing the adapter requires its settings in full: no secret carries over. A blank secret stays as saved; a new value rotates it */
  inbound?: SiteInboundInput | null;
}

/** Save the Connection and settings of an existing sender */
model SiteSaveIntegrationCredentialsInput {
  /** The config, of the Integration's own kind */
  config: SiteIntegrationConfigInput;
}

model EditableSmtpSenderSettings {
  ...SiteConnectedSmtpConfigInput;
}
model EditableSesSenderSettings {
  ...SiteConnectedSesConfigInput;
}
model EditableSmsSenderSettings {
  ...ConnectedSmsConfigInput;
}
model EditableTelegramSenderSettings {
  ...ConnectedTelegramConfigInput;
}

@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union EditableSenderConfig {
  connectedSmtp: EditableSmtpSenderSettings,
  connectedSes: EditableSesSenderSettings,
  connectedSms: EditableSmsSenderSettings,
  connectedTelegram: EditableTelegramSenderSettings,
}

model EditableSenderSettings {
  config: EditableSenderConfig;
}

model SmtpAttachmentSettings {
  ...SetupSmtpSenderConfig;
}
model SesAttachmentSettings {
  ...SetupSesSenderConfig;
}
model TelegramAttachmentSettings {
  ...SetupTelegramSenderConfig;
}

@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union SenderAttachmentSettings {
  connectedSmtp: SmtpAttachmentSettings,
  connectedSes: SesAttachmentSettings,
  connectedTelegram: TelegramAttachmentSettings,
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
  provider: string;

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

  /** True when the provider refused this sender's authorization and sending waits for its Connection to get new credentials or for a save of the sender. */
  authorizationRefused?: boolean;

  /** Provider config, its secrets blank */
  config: SiteIntegrationConfig;

  /** Current sender settings in the save operation's shape, when this Member may edit them. */
  editableSettings?: EditableSenderSettings;

  /** Initial sender settings when the Member must explicitly attach a Connection. */
  attachmentSettings?: SenderAttachmentSettings;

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

  /** Save the integration's Connection and sender settings. A provider that refused a send holds the integration until its settings work again. The Connection must support the same kind of sender. A deleted integration answers 404. Owners and admins only. */
  @action("credentials")
  @put
  @autoRoute
  @requiresPermissions(#[Permission.integrationsManage])
  op saveCredentials(
    ...ResourceParameters<SiteIntegrationResource>,
    @body body: SiteSaveIntegrationCredentialsInput,
  ): SiteIntegrationResource | Problem;

  /** Send a test email to the signed-in User through this Integration. The result identifies any System sender fallback (ADR 0041). A Test send creates no Outbound message and does not complete setup. */
  @action("test-send")
  @post
  @autoRoute
  @requiresPermissions(#[Permission.integrationsManage])
  op testSend(...ResourceParameters<SiteIntegrationResource>):
    | TestSendEmailBroadcastResult
    | Problem;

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
