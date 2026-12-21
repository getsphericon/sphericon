using TypeSpec.Http;
using TypeSpec.OpenAPI;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;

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

  /** Whether this named sender's route accepts outbound messages. */
  routeReady: boolean;

  /** The reason the route is held, if any. */
  routeHold: HoldReason | null;

  /** Whether marketing email requires a postal address to be added. */
  needsPostalAddress: boolean;

  /** Whether marketing email requires a consent statement to be added. */
  needsConsent: boolean;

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

@tag("Site Setup Checklist")
namespace SiteSetupChecklist {
  /** The Workspace's Setup checklist for the calling Member */
  @get
  @requiresPermissions(#[])
  @action("setup-checklist")
  @autoRoute
  op get(...ResourceParameters<SiteWorkspaceResource>):
    | SiteSetupProgress
    | SiteErrorResponse;

  /** Dismiss the checklist for the calling Member */
  @post
  // A noun two levels under its owner: `@action` names one segment, so `@autoRoute` cannot build it.
  @route("/workspaces/{workspaceId}/setup-checklist/dismiss")
  @requiresPermissions(#[])
  op dismiss(@path workspaceId: EntityId):
    | NoContentResponse
    | SiteErrorResponse;
}
