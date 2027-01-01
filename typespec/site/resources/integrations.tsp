using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;

namespace Sphericon;

/** The fields of a sender that are not secrets, by the property names of the Provider's use schema. */
@openMap
model SiteSenderValues is Record<string>;

/** A sender of any Provider as the frontend writes it: the Channel, the Connection (absent for a Built-in provider) and string values checked against the Provider's use schema for the Channel's Capability (ADR 0319). */
@takesTheRead(SiteGenericConfig)
model SiteGenericConfigInput {
  kind: "generic";

  /** The Provider's id, as the provider catalog names it. */
  providerId: string;

  /** The Connection the sender sends through; omitted for a Built-in provider. */
  connectionId?: EntityId;

  /** The Channel the sender sends on. */
  channel: IntegrationChannel;

  /** The sender's fields that are not secrets, each a string, as the use schema for the Channel's Capability describes them. A refused one is reported at `config.values.<property>`. */
  values: SiteSenderValues;

  /** The sender's secrets, the fields the use schema marks `writeOnly`. An edit that leaves one out or blank keeps the saved one. A refused one is reported at `config.secrets.<property>`, and a secret among the `values` is refused. */
  secrets?: ProviderSecrets;
}

/** A sender of any Provider as the frontend reads it. */
model SiteGenericConfig {
  ...OmitProperties<SiteGenericConfigInput, "secrets">;

  /** The address the sender is shown by: the value of the use schema's field annotated `x-identity`. */
  address: string;

  /**
   * How an SMS or a WhatsApp sender's callbacks reach the Integration's hook; absent for a sender of
   * another Channel.
   */
  callbackSetup?: CallbackSetup;

  /**
   * The token to paste into the Provider beside `hookUrl`, where the Provider asks for one; present
   * only while `callbackSetup` is `manual`.
   */
  @secret
  verifyToken?: string;

  /** The Callback setup of the Connection's own address, where the Provider also posts to it; absent elsewhere. */
  accountCallback?: SiteAccountCallback;
}

/** How the callbacks a Provider sends only to the account's address reach the app (ADR 0309). */
model SiteAccountCallback {
  setup: CallbackSetup;

  /** The address to paste into the Provider; present only while `setup` is `manual`. */
  url?: string;

  /** The verify token to paste beside it; present only while `setup` is `manual`. */
  @secret
  verifyToken?: string;
}

/** An Integration's config as the frontend reads it, discriminated by `kind` */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union SiteIntegrationConfig {
  generic: SiteGenericConfig,
}

/** An Integration's config as the frontend writes it, discriminated by `kind` */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union SiteIntegrationConfigInput {
  generic: SiteGenericConfigInput,
}

/** The Connection and sender settings used to create an Integration */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union SiteCreateIntegrationConfigInput {
  generic: SiteGenericConfigInput,
}

/** The Inbound adapter as the frontend writes it: what the read shows, which names no secret (ADR 0206): an update keeps the saved one of each it leaves out. What only a read shows (which secrets are set or rotating) is taken back and ignored */
@takesTheRead(InboundResource)
model SiteInboundInput {
  ...InboundInput;
}

/** Connect a provider from the frontend. The provider and channel are derived from `config.kind`. A Built-in provider's sender (the Test inbox) is a `generic` config with no Connection and never becomes the default by itself. A sender of a Provider that registers a hook URL has it registered at the Provider before the save, and a refusal is a 400. A Connection-backed SMS sender is checked against the provider before the save */
model SiteCreateIntegrationInput {
  /** Blank names it after where it sends from: its host, its region or endpoint, its bot or its sender */
  name?: Name;

  /** Whether it may be used for sending; true when omitted */
  enabled?: boolean;

  /** Whether it becomes its Channel's default. The first Integration of a Channel is its default whatever this says, except a Test inbox */
  isDefault?: boolean;

  config: SiteCreateIntegrationConfigInput;

  /** The Inbound adapter to read provider callbacks with, and its settings. */
  inbound?: SiteInboundInput | null;
}

/** Request body for updating an integration from the frontend: the /api body without its `revision`, which a frontend write never names (ADR 0205), without its `config`, which the frontend saves with `saveCredentials`, and with its own `inbound` */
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

model EditableGenericSenderSettings {
  ...OmitProperties<SiteGenericConfigInput, "secrets">;
}

@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union EditableSenderConfig {
  generic: EditableGenericSenderSettings,
}

model EditableSenderSettings {
  config: EditableSenderConfig;
}

model GenericAttachmentSettings {
  ...OmitProperties<FirstSenderGenericConfig, "secrets">;
}

@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union SenderAttachmentSettings {
  generic: GenericAttachmentSettings,
}

// --- Resource + request bodies ---

/** A replacement of an integration's hook key: the new key takes over at once and the previous hook URL keeps accepting callbacks for 24 hours. */
@resource("key-rotations")
@segment("key-rotations")
@parentResource(SiteIntegrationResource)
model SiteIntegrationKeyRotation {
  /** Unique identifier */
  @key("keyRotationId")
  id: EntityId;
}

/** A started Key rotation, with the integration as it stands under the new key. */
model SiteIntegrationKeyRotationResponse {
  /** The id of the rotation, as `keyRotationId` */
  id: EntityId;

  /** When the rotation started */
  startedAt: Timestamp;

  /** Until when the previous hook URL keeps accepting callbacks */
  previousKeyExpiresAt: Timestamp;

  /** The integration under its new key */
  integration: SiteIntegrationResource;
}

/** A workspace sending-provider integration */
@resource("integrations")
@segment("integrations")
@parentResource(SiteWorkspaceResource)
model SiteIntegrationResource {
  /** Unique identifier */
  @key("integrationId")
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

  /** Why the Connection this sender sends through holds it (ADR 0327): `provider_stopped` or `provider_refused`, the Connection's standing, which holds every sender through it; or `no_connection` for a sender of a Provider that is not a Built-in provider and has no Connection (ADR 0327); null when nothing holds it. The Connection's page says more. */
  connectionHold: HoldReason | null;

  /** Why the Provider holds this sender alone (ADR 0403): `provider_refused` for a blocked number or account of it, its payment, or a number not connected, until the Integration is saved again; null when nothing does. A refusal of the whole account is `connectionHold`. */
  senderHold: HoldReason | null;

  /** The messages a second the Provider takes through this sender, its own Provider limit under its Connection's (ADR 0403), as the Provider reports it; null when it reports none. Nobody sets it by hand. */
  throughputPerSecond: int32 | null;

  /** True when this sender's Provider is a Built-in provider (a sender of one has no Connection): the Provider's own flag, as its manifest sets it. */
  builtIn: boolean;

  /** Whether a Member should look at this sender (ADR 0305), as the server decides it: its Provider refused the authorization, its settings or its Provider limit carry a warning, or a setup step is not done (the Sending domain of its From unverified, the business details of marketing email missing, delivery notifications not set up). A disabled sender asks for no setup. */
  needsAttention: boolean;

  /** Provider config, without its secrets */
  config: SiteIntegrationConfig;

  /** What is wrong with this sender's settings, by code and property; the caller words it. Empty when nothing is. */
  warnings: SenderWarning[];

  /** Current sender settings in the save operation's shape, when this Member may edit them. */
  editableSettings?: EditableSenderSettings;

  /** Initial sender settings when the Member must explicitly attach a Connection. */
  attachmentSettings?: SenderAttachmentSettings;

  /** The Inbound adapter this Integration's provider callbacks are read with, with its settings; null when it names none */
  inbound: InboundResource | null;

  /** The Inbound adapters this Integration's provider lets a caller choose among, as its Provider's manifest lists them: empty where its adapter is fixed by the Provider or it takes none (the Test inbox) */
  inboundAdapters: SiteProviderInboundAdapter[];

  /** Where the provider posts this Integration's callbacks: paste it into the provider. The key in it is an address, not the authentication (the adapter's signature or secret is) */
  hookUrl: string;

  /** When the latest accepted Delivery notice arrived. The value is null until the first notice. */
  lastDeliveryNoticeAt: Timestamp | null;

  /** When the integration was deleted (discarded); null while it is kept. A deleted integration is no longer listed, is read-only and cannot be restored, but stays readable by id for the history that names it; it is never the default, takes no new work, and its hook still reads the provider's callbacks (a hook URL registered at the Provider is released, so it sends none). */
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
    | SiteErrorResponse;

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
    | SiteErrorResponse;

  /** Get an integration by id, deleted or not */
  @readsResource(SiteIntegrationResource)
  @get
  @autoRoute
  @requiresPermissions(#[])
  op get(...ResourceParameters<SiteIntegrationResource>):
    | SiteIntegrationResource
    | SiteErrorResponse;

  /** Update an integration; a deleted one is read-only and answers 404. Owners and admins only. */
  @updatesResource(SiteIntegrationResource)
  @put
  @autoRoute
  @requiresPermissions(#[Permission.integrationsManage])
  op update(
    ...ResourceParameters<SiteIntegrationResource>,
    @body body: SiteUpdateIntegrationInput,
  ): SiteIntegrationResource | SiteErrorResponse;

  /** Save the integration's Connection and sender settings. A provider that refused a send holds the integration until its settings work again. The Connection must support the same kind of sender. Naming another Connection moves the sender there, which a paused Connection refuses with 409; a save that keeps the sender on its Connection is accepted, also while that Connection is paused. A deleted integration answers 404. Owners and admins only. */
  @action("credentials")
  @put
  @autoRoute
  @requiresPermissions(#[Permission.integrationsManage])
  op saveCredentials(
    ...ResourceParameters<SiteIntegrationResource>,
    @body body: SiteSaveIntegrationCredentialsInput,
  ): SiteIntegrationResource | SiteErrorResponse;

  /** Send a test email to the signed-in User through this Integration. The result identifies any System sender fallback (ADR 0041). A Test send creates no Outbound message and does not complete setup. */
  @action("test-send")
  @post
  @autoRoute
  @requiresPermissions(#[Permission.integrationsManage])
  op testSend(...ResourceParameters<SiteIntegrationResource>):
    | TestSendEmailBroadcastResult
    | SiteErrorResponse;

  /** The approved marketing templates of a WhatsApp Integration's Messaging account, read from Meta now: sphericon keeps no copy. An Integration of another Channel is a 404, and Meta's refusal a 400. */
  @segment("whatsapp-templates")
  @get
  @autoRoute
  @requiresPermissions(#[])
  op listWhatsAppTemplates(...ResourceParameters<SiteIntegrationResource>):
    | WhatsAppTemplateList
    | SiteErrorResponse;

  /** Send a WhatsApp template message to the phone number given through this Integration, with sample merge data. It skips Send-eligibility, records nothing on a Contact and leaves no message and no figure. */
  @action("whatsapp-test-send")
  @post
  @autoRoute
  @requiresPermissions(#[])
  op testSendWhatsApp(
    ...ResourceParameters<SiteIntegrationResource>,
    @body body: TestSendWhatsAppInput,
  ): NoContentResponse | SiteErrorResponse;

  /** Check whether the integration owns its callback endpoint without changing it. */
  @segment("hook")
  @get
  @autoRoute
  @requiresPermissions(#[Permission.integrationsManage])
  op inspectHook(...ResourceParameters<SiteIntegrationResource>):
    | HookStatus
    | SiteErrorResponse;

  /** Register a free callback endpoint or release the endpoint this integration owns. */
  @segment("hook")
  @put
  @autoRoute
  @requiresPermissions(#[Permission.integrationsManage])
  op configureHook(
    ...ResourceParameters<SiteIntegrationResource>,
    @body body: HookActionInput,
  ): HookStatus | SiteErrorResponse;

  /** Replace the integration's hook key: the new key takes over at once and the previous hook URL keeps accepting callbacks for 24 hours; a hook URL registered at the Provider follows the new key at once (the Provider's refusal is a 400). Refuses a rotation during an overlap with 409; a deleted integration answers 404. Owners and admins only. */
  @createsResource(SiteIntegrationKeyRotation)
  @post
  @autoRoute
  @requiresPermissions(#[Permission.integrationsManage])
  op createKeyRotation(
    ...ResourceCollectionParameters<SiteIntegrationKeyRotation>,
  ):
    | {
        @statusCode statusCode: 201;
        @body body: SiteIntegrationKeyRotationResponse;
      }
    | SiteErrorResponse;

  /** Delete an integration for good: it leaves the list, gives up the default and is never restored; what it sent keeps its history. Refused with 409 while a scheduled or sending broadcast, or an active email automation through the default, uses it. A hook URL registered at the Provider is released, best effort. Owners and admins only. */
  @deletesResource(SiteIntegrationResource)
  @delete
  @autoRoute
  @requiresPermissions(#[Permission.integrationsManage])
  op delete(...ResourceParameters<SiteIntegrationResource>):
    | NoContentResponse
    | SiteErrorResponse;
}

/** Ownership of this integration's callback endpoint. */
enum HookOwnership {
  free,
  owned,
  held,
  uncertain: "unknown",
  manual,
  unavailable,
}

model HookStatus {
  ownership: HookOwnership;
}

model HookActionInput {
  action: "register" | "release";
}
