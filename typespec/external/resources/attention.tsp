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
