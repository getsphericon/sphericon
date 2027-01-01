import "../transport/abuse.tsp";

using TypeSpec.Http;
using TypeSpec.OpenAPI;

namespace Sphericon;

/** The type of object a Needs attention item identifies. */
enum AttentionObjectType {
  sendingDomain,
  sendingDomainEnvelope,
  integration,
  connection,
  broadcast,
  broadcastSeries,
  automation,
  webhookEndpoint,
  eventSource,
}

/** A Broadcast that needs attention. */
model AttentionBroadcastObject {
  type: AttentionObjectType.broadcast;
  id: EntityId;

  /** The Channel the Broadcast sends on. */
  channel: BroadcastChannel;
}

/** A Broadcast series that needs attention. */
model AttentionBroadcastSeriesObject {
  type: AttentionObjectType.broadcastSeries;
  id: EntityId;

  /** The Channel the series sends on. */
  channel: BroadcastChannel;
}

/** Any other object that needs attention, of the given `type`. */
model AttentionObjectOf<Type extends AttentionObjectType> {
  type: Type;
  id: EntityId;
}

model AttentionSendingDomainObject
  is AttentionObjectOf<AttentionObjectType.sendingDomain>;
model AttentionSendingDomainEnvelopeObject
  is AttentionObjectOf<AttentionObjectType.sendingDomainEnvelope>;
model AttentionIntegrationObject
  is AttentionObjectOf<AttentionObjectType.integration>;
/** A Connection whose account's standing needs attention (ADR 0327). */
model AttentionConnectionObject
  is AttentionObjectOf<AttentionObjectType.connection>;
model AttentionAutomationObject
  is AttentionObjectOf<AttentionObjectType.automation>;
model AttentionWebhookEndpointObject
  is AttentionObjectOf<AttentionObjectType.webhookEndpoint>;

/** An Event source input that needs attention. */
model AttentionEventSourceObject {
  type: AttentionObjectType.eventSource;
  id: EntityId;

  /** The platform it receives from. */
  platform: EventSourcePlatform;

  /** The affected input's stable id. */
  inputId: EntityId;

  /** The affected input's name. */
  inputName: string;
}

/** The object that needs attention, by `type`. */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "type" })
union AttentionObject {
  broadcast: AttentionBroadcastObject,
  broadcastSeries: AttentionBroadcastSeriesObject,
  sendingDomain: AttentionSendingDomainObject,
  sendingDomainEnvelope: AttentionSendingDomainEnvelopeObject,
  integration: AttentionIntegrationObject,
  connection: AttentionConnectionObject,
  automation: AttentionAutomationObject,
  webhookEndpoint: AttentionWebhookEndpointObject,
  eventSource: AttentionEventSourceObject,
}

/** The Provider limit a `scheduledBroadcastOverProviderLimit` item is about */
model AttentionProviderLimit {
  /** The Connection the Broadcast goes through */
  connectionId: EntityId;

  /** The Connection's name */
  connectionName: string;

  /** The messages per 24 hours its Provider limit lets broadcasts send */
  perDay: int32;
}

/** One current item in the Workspace's Needs attention report. */
model AttentionItem {
  kind: AttentionKind;
  severity: AttentionSeverity;

  /** Automations whose quiet Triggers are explained by this Quiet Event source (ADR 0164). */
  affectedAutomations?: AttentionAutomationObject[];

  /** The affected object, null when the app's item has no individual object. */
  object: AttentionObject | null;

  /** When the problem began, when known. */
  since: Timestamp | null;

  /** How many the item stands for: failed runs of an Automation, the estimated audience of a `scheduledBroadcastOverSendCap` or `scheduledBroadcastOverProviderLimit` Broadcast, the Sender rejections of a `mailboxProviderRejectsSendingDomain` item, 1 for every other kind. */
  count: int32;

  /** The Mailbox provider that rejects the Sending domain's mail, set on a `mailboxProviderRejectsSendingDomain` item only. */
  mailboxProvider: MailboxProvider | null;

  /** The most frequent enhanced status code of the rejections, set on a `mailboxProviderRejectsSendingDomain` item only. The provider's answer is left out: it can quote the recipient's address. */
  statusCode: string | null;

  /** The hard bounces, the messages sent and the Recipients left of a Broadcast held for its bounces, set on a `broadcastHeld` item whose Broadcast is held for them only. */
  bounces: AttentionBounces | null;

  /** The figures of an SMS broadcast held for repeated content refusals (ADR 0290). */
  contentRefusals?: AttentionContentRefusals;

  /** The Import stream a `connectionImportStreamNotOffered` item is about, by its stable identifier */
  streamId?: string;

  /** The name the adapter's manifest last gave that Import stream */
  streamName?: string;

  /** The topic a `connectionTopicNotOffered` item is about, by its stable identifier */
  topicId?: string;

  /** The name the adapter's manifest last gave that topic */
  topicName?: string;

  /** The reason a broadcast is held or an automation cannot send. */
  holdReason?: HoldReason;

  /** When the limits are expected to have let the Broadcast out, set on a `scheduledBroadcastOverSendCap` and a `scheduledBroadcastOverProviderLimit` item only: the same estimate as the Broadcast's progress once it is sending. */
  estimatedCompletionAt?: Timestamp;

  /** The Connection and what its Provider limit lets out, set on a `scheduledBroadcastOverProviderLimit` item only. */
  providerLimit?: AttentionProviderLimit;

  /** The Sending domain, the rate and the counts behind a `deliverabilityWarning` item, one item per Sending domain and rate. */
  abuse: AbuseWarning | null;
}

@example(#{
  items: #[
    #{
      kind: AttentionKind.sendingDomainVerificationLost,
      severity: AttentionSeverity.blocked,
      object: #{ type: AttentionObjectType.sendingDomain, id: "6001" },
      since: "2026-03-13T18:00:00Z",
      count: 1,
      mailboxProvider: null,
      statusCode: null,
      bounces: null,
      abuse: null,
    }
  ],
})
model AttentionList {
  items: AttentionItem[];
}

// A singleton with no id to `@key` (the Instance, the schema, or the Workspace the token acts in), so `@autoRoute` cannot build it. The routes of its operations extend it.
@route("/attention")
@tag("Attention")
namespace Attention {
  /** Read what needs attention in the Workspace, most urgent first. */
  @summary("Read what needs attention")
  @get
  @effect(Effect.read)
  @requiresScopes(#[ApiTokenScope.attentionRead])
  op get(): RateLimited<AttentionList> | ApiProblem;
}

/** The kind a Needs attention webhook delivers. Workspace standing adds two reasons to the report vocabulary. */
enum AttentionWebhookKind {
  ...AttentionKind,
  workspaceSuspended,
  staffHold,
}

/** The affected resource or Workspace. */
enum AttentionWebhookObjectType {
  ...AttentionObjectType,
  workspace,
}

/** The data sent to a receiver of needs_attention.opened or needs_attention.resolved. */
model AttentionWebhookData {
  /** The kind, an open enum (ADR 0345): `AttentionWebhookKind` lists the kinds known today, and a later release may add one, so a receiver accepts a string it does not know and ignores it. It is a plain string, as the generators ogen and Kiota cannot take `anyOf` of a string and its enum. */
  @extension("x-open-enum", "AttentionWebhookKind")
  kind: string;

  object: {
    type: AttentionWebhookObjectType;

    /** Public id of the resource or Workspace. */
    id: string;
  };

  /** When the source became blocked, or when first observed blocked if the source has no start time. */
  startedAt: Timestamp;

  /** When the observer first found the item clear; null on needs_attention.opened. */
  resolvedAt: Timestamp | null;

  /** The hard bounces, the messages sent and the Recipients left of a Broadcast held for its bounces, as they stood when the item opened; null on any other item and on needs_attention.resolved. */
  bounces: AttentionBounces | null;
}
