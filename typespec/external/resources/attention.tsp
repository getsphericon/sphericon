using TypeSpec.Http;
using TypeSpec.OpenAPI;

namespace Sphericon;

/** The type of object a Needs attention item identifies. */
enum AttentionObjectType {
  sendingDomain,
  sendingDomainEnvelope,
  integration,
  broadcast,
  automation,
  webhookEndpoint,
}

/** The object that needs attention. */
model AttentionObject {
  type: AttentionObjectType;
  id: EntityId;
}

/** One current item in the Workspace's Needs attention report. */
model AttentionItem {
  kind: AttentionKind;
  severity: AttentionSeverity;

  /** The affected object, null when the console's item has no individual object. */
  object: AttentionObject | null;

  /** When the problem began, when known. */
  since: Timestamp | null;
}

model AttentionList {
  items: AttentionItem[];
}

@route("/attention")
@tag("Attention")
namespace Attention {
  /** Read what needs attention in the Workspace, most urgent first. */
  @get
  @effect(Effect.read)
  @requiresScopes(#[ApiTokenScope.attentionRead])
  op get(): AttentionList | Problem;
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
  kind: AttentionWebhookKind;
  object: {
    type: AttentionWebhookObjectType;

    /** Public id of the resource or Workspace. */
    id: string;
  };

  /** When the source became blocked, or when first observed blocked if the source has no start time. */
  startedAt: Timestamp;

  /** When the observer first found the item clear. Present only on needs_attention.resolved. */
  resolvedAt?: Timestamp;
}
