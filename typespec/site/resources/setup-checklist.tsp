using TypeSpec.Http;
using TypeSpec.OpenAPI;

namespace Sphericon;

/** Where one Setup checklist step stands, read off the Workspace's own data */
enum SiteSetupStepStatus {
  /** Nothing yet */
  todo,

  /** Done */
  done,
}

/** The Setup checklist steps, in the order the checklist shows them; none blocks another */
model SiteSetupSteps {
  /** At least one non-archived Integration other than a Test inbox exists, on any Channel */
  integration: SiteSetupStepStatus;

  /** At least one Contact exists, from any source */
  contact: SiteSetupStepStatus;
}

/** The Workspace's Setup checklist: its steps are read now, never ticked by hand, and the read
 * that first finds every step done stamps the Workspace, which keeps it complete for good */
model SiteSetupProgress {
  steps: SiteSetupSteps;

  /** When every step was first found done; null until then. A step that regresses later does not undo it */
  completedAt: Timestamp | null;
}

@route("/workspaces/{workspaceId}/setup-checklist")
@tag("Site Setup Checklist")
namespace SiteSetupChecklist {
  /** The Workspace's Setup checklist */
  @get
  @requiresPermissions(#[])
  op get(@path workspaceId: EntityId): SiteSetupProgress | Problem;
}
