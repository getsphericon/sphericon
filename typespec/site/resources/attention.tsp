using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;

namespace Sphericon;

/** The Provider limit a `scheduledBroadcastOverProviderLimit` item is about */
model AttentionProviderLimit {
  /** The Connection the Broadcast goes through */
  connectionId: EntityId;

  /** The Connection's name */
  connectionName: string;

  /** The messages per 24 hours its Provider limit lets broadcasts send */
  perDay: int32;
}

/** A Broadcast a Needs attention item is about, with the Channel whose pages open it */
model SiteAttentionBroadcastSubject {
  type: "broadcast";

  /** The Broadcast's id */
  id: EntityId;

  /** The Broadcast's name */
  name: string;

  /** The Channel the Broadcast sends on */
  channel: BroadcastChannel;
}

/** A Broadcast series a Needs attention item is about */
model SiteAttentionBroadcastSeriesSubject
  is SiteAttentionObjectSubjectOf<"broadcastSeries">;

/** Any other object a Needs attention item is about, of the given `type` */
model SiteAttentionObjectSubjectOf<Type extends string> {
  type: Type;

  /** Its id: a Sending domain, a Sending domain envelope, a Connection, an Automation or a Webhook endpoint, by `type` */
  id: EntityId;

  /** Its name: the domain, the label, the name, or the endpoint's URL */
  name: string;
}

model SiteAttentionSendingDomainSubject
  is SiteAttentionObjectSubjectOf<"sendingDomain">;
model SiteAttentionSendingDomainEnvelopeSubject
  is SiteAttentionObjectSubjectOf<"sendingDomainEnvelope">;
/** An Integration a Needs attention item is about, with the Channel whose settings page holds it */
model SiteAttentionIntegrationSubject {
  ...SiteAttentionObjectSubjectOf<"integration">;

  /** The Channel the Integration sends on */
  channel: IntegrationChannel;
}
/** A Connection a Needs attention item is about: the standing of its account (ADR 0327) */
model SiteAttentionConnectionSubject
  is SiteAttentionObjectSubjectOf<"connection">;
model SiteAttentionAutomationSubject
  is SiteAttentionObjectSubjectOf<"automation">;
model SiteAttentionWebhookEndpointSubject
  is SiteAttentionObjectSubjectOf<"webhookEndpoint">;

/** An Event source input a Needs attention item is about */
model SiteAttentionEventSourceSubject {
  type: "eventSource";

  /** The Event source's id */
  id: EntityId;

  /** The platform it receives from */
  platform: EventSourcePlatform;

  /** The affected input's stable id. */
  inputId: EntityId;

  /** The affected input's name. */
  inputName: string;
}

/** The object a Needs attention item is about, by `type` */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "type" })
union SiteAttentionSubject {
  broadcast: SiteAttentionBroadcastSubject,
  broadcastSeries: SiteAttentionBroadcastSeriesSubject,
  sendingDomain: SiteAttentionSendingDomainSubject,
  sendingDomainEnvelope: SiteAttentionSendingDomainEnvelopeSubject,
  integration: SiteAttentionIntegrationSubject,
  connection: SiteAttentionConnectionSubject,
  automation: SiteAttentionAutomationSubject,
  webhookEndpoint: SiteAttentionWebhookEndpointSubject,
  eventSource: SiteAttentionEventSourceSubject,
}

/** One thing in the Workspace that needs a member's action now */
model SiteAttentionItem {
  kind: AttentionKind;
  severity: AttentionSeverity;

  /** Automations whose quiet Triggers are explained by this Quiet Event source (ADR 0164). */
  affectedAutomations?: SiteAttentionAutomationSubject[];

  /** The object the item is about; null for the Workspace's own Send cap, a deliverability
   * warning and a missing postal address */
  subject: SiteAttentionSubject | null;

  /** How many the item stands for: failed runs of an Automation, the estimated audience of a
   * `scheduledBroadcastOverSendCap` or `scheduledBroadcastOverProviderLimit` Broadcast, the Sender rejections of a
   * `mailboxProviderRejectsSendingDomain` item, 1 for every other kind */
  count: int32;

  /** When the problem began, when that is known */
  since: Timestamp | null;

  /** Why sending is held, set on a `broadcastHeld` item (the Broadcast's own hold reason) and an
   * `automationCannotSend` item (what a send of the Automation would be held for now) only. Only a
   * reason of the object's own source makes an item: a Workspace-level hold is the layout's banner */
  holdReason: HoldReason | null;

  /** What an item whose `holdReason` is `template_unavailable` waits for; null on any other item */
  templateHold: TemplateHoldStanding | null;

  /** The hard bounces, the messages sent and the Recipients left of a Broadcast held for its bounces,
   * set on a `broadcastHeld` item whose `holdReason` is `high_bounces` only */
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

  /** The rate behind a deliverability warning, with the counts: one item per Sending domain and rate */
  abuse: AbuseWarning | null;

  /** The Mailbox provider that rejects the Sending domain's mail, set on a
   * `mailboxProviderRejectsSendingDomain` item only */
  mailboxProvider: MailboxProvider | null;

  /** The most frequent enhanced status code of the rejections, set on a
   * `mailboxProviderRejectsSendingDomain` item only */
  statusCode: string | null;

  /** The provider's latest answer, set on a `mailboxProviderRejectsSendingDomain` item only. It
   * can quote the recipient's address, so `/api` and MCP do not carry it */
  providerAnswer: string | null;

  /** When the limits are expected to have let the Broadcast out, set on a
   * `scheduledBroadcastOverSendCap` and a `scheduledBroadcastOverProviderLimit` item only: the same
   * estimate as the Broadcast's progress once it is sending */
  estimatedCompletionAt: Timestamp | null;

  /** The Connection and what its Provider limit lets out, set on a
   * `scheduledBroadcastOverProviderLimit` item only */
  providerLimit?: AttentionProviderLimit;
}

/** What in the Workspace needs a member's action now, most urgent first and, within a severity,
 * the oldest first. Every item is true at the moment it is read; a Workspace suspension and a
 * Staff hold are not items, the Workspace itself carries them. */
model SiteAttentionList {
  items: SiteAttentionItem[];
}

@tag("Site Attention")
namespace SiteAttention {
  /** What needs attention in the Workspace. Open to every member. */
  @get
  @requiresPermissions(#[])
  @action("attention")
  @autoRoute
  op get(...ResourceParameters<SiteWorkspaceResource>):
    | SiteAttentionList
    | SiteErrorResponse;
}
