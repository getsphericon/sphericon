using TypeSpec.Http;
using TypeSpec.OpenAPI;

namespace Sphericon;

/** Readiness of the sender's marketing route with its configured From */
enum SiteSetupSenderStatus {
  ready,
  pendingDns,
  missingBusinessDetails,
  unavailable,
}

model SiteSetupSender {
  id: EntityId;
  name: string;
  channel: IntegrationChannel;
  status: SiteSetupSenderStatus;

  /** Whether the sender is the default Email Integration and can send Transactional email */
  transactionalReady: boolean;
}

/** Current sending readiness, the caller's dismissal, and the Workspace's permanent completion */
model SiteSetupProgress {
  /** Configured senders that deliver outside the Workspace */
  senders: SiteSetupSender[];

  /** Whether the calling Member dismissed the checklist */
  dismissed: boolean;

  /** When a Provider first accepted a real message; null until then */
  completedAt: Timestamp | null;
}

@route("/workspaces/{workspaceId}/setup-checklist")
@tag("Site Setup Checklist")
namespace SiteSetupChecklist {
  /** The Workspace's Setup checklist for the calling Member */
  @get
  @requiresPermissions(#[])
  op get(@path workspaceId: EntityId): SiteSetupProgress | Problem;

  /** Dismiss the checklist for the calling Member */
  @post
  @route("dismiss")
  @requiresPermissions(#[])
  op dismiss(@path workspaceId: EntityId): NoContentResponse | Problem;
}
