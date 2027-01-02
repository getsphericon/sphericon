// The Integration models /ui and /api show and take the same way: its Channel, provider and
// config as returned and as written, its write bodies.

namespace Sphericon;

/** The fields of a sender that are not secrets, by the property names of the Provider's use schema. */
@openMap
model SenderValues is Record<string>;

/** A sender of any Provider: the Channel, the Connection it sends through and string values checked against the Provider's use schema for the Channel's Capability (ADR 0319). */
model GenericConfigInput {
  kind: "generic";

  /** The Provider's id, as the provider catalog names it. */
  providerId: string;

  /** The Connection the sender sends through. */
  connectionId?: EntityId;

  /** The Channel the sender sends on. */
  channel: IntegrationChannel;

  /** The sender's fields that are not secrets, each a string, as the use schema for the Channel's Capability describes them. A refused one is reported at `config.values.<property>`. */
  values: SenderValues;

  /** The sender's secrets, the fields the use schema marks `writeOnly`. An edit that leaves one out or blank keeps the saved one. A refused one is reported at `config.secrets.<property>`, and a secret among the `values` is refused. */
  secrets?: ProviderSecrets;
}

/** A sender of any Provider as returned. */
model GenericConfig {
  ...OmitProperties<GenericConfigInput, "secrets">;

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
  accountCallback?: AccountCallback;
}

/** How the callbacks a Provider sends only to the account's address reach the app (ADR 0309). */
model AccountCallback {
  setup: CallbackSetup;

  /** The address to paste into the Provider; present only while `setup` is `manual`. */
  url?: string;

  /** The verify token to paste beside it; present only while `setup` is `manual`. */
  @secret
  verifyToken?: string;
}

/** Provider config submitted by the caller, discriminated by `kind`. */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union IntegrationConfigInput {
  generic: GenericConfigInput,
}

/** Sender settings submitted on creation, discriminated by `kind`. */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union CreateIntegrationConfigInput {
  generic: GenericConfigInput,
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
  config: #{
    kind: "generic",
    providerId: "example-mail",
    connectionId: "con_01HZXC1D2E3F4G5H6J7K8M9N0P",
    channel: IntegrationChannel.email,
    values: #{ from: "hello@example.com", fromName: "Example" },
  },
})
model CreateIntegrationInput {
  /** Blank names it after where it sends from: its host, its region or endpoint, its bot or its sender */
  name: Name;

  enabled?: boolean;

  /** Whether it becomes its Channel's default. The first Integration of a Channel is its default whatever this says, except a Built-in provider's sender such as the Test inbox */
  isDefault?: boolean;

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
  config?: IntegrationConfigInput;

  /** The Inbound adapter to read provider callbacks with; null removes it, omit to keep. Changing the adapter requires its settings in full: no secret carries over. A blank secret stays as saved; a new value rotates it */
  inbound?: InboundInput | null;

  /** Stop accepting the retiring value of every rotating secret */
  retireSecrets?: boolean;
}

/** Delivery channel an integration belongs to */
enum IntegrationChannel {
  ...ConsentChannel,
}

/** Provider config as returned, discriminated by `kind`. Secrets are omitted. */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union IntegrationConfig {
  generic: GenericConfig,
}

// --- Inbound adapter (ADR 0254, ADR 0319) ---
//
// An Integration reads its provider's callbacks with one of the Inbound adapters its Provider's
// manifest lists, and the adapter's settings are the values of the fields of the adapter's
// secret schema. The contract names no adapter and no field: the provider catalog carries the list
// and the schemas (docs/architecture/inbound-adapters.md).

/** The fields of an Inbound adapter that are not secrets, by the property names of the adapter's schema in the provider catalog */
@openMap
model InboundValues is Record<string>;

/** The Inbound adapter to read provider callbacks with, and its settings. Changing the adapter requires its settings in full: no secret carries over. A blank secret stays as saved; a new value rotates it */
model InboundInput {
  /** The adapter's name, as the Provider's manifest in the provider catalog lists it */
  adapter: string;

  /** The fields that are not secrets */
  values: InboundValues;

  /** The secrets, the fields the adapter's schema marks `writeOnly`. A secret among the `values` is refused */
  secrets?: ProviderSecrets;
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

/** The upstream settings that determine the available resources. */
@openMap
model IntegrationOptionDependencies is Record<string>;

/** How the callbacks of an SMS or a WhatsApp sender reach the Integration's hook (ADR 0308). */
enum CallbackSetup {
  /** The app set the address at the Provider. */
  registered,

  /** The app has not confirmed that it set the address: the hook URL is shown to paste. */
  manual,

  /** The sender has no callback, as an alphanumeric sender ID has none. */
  none,
}
