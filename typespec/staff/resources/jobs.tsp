import "../../common/cursor-pages.tsp";

using TypeSpec.Http;

namespace Sphericon;

/** The current River job state. */
enum StaffJobState {
  available,
  cancelled,
  completed,
  discarded,
  pending,
  retryable,
  running,
  scheduled,
}

/** A job in the Instance queue, without its payload or diagnostics. */
model StaffJob {
  id: EntityId;
  kind: string;
  queue: string;
  state: StaffJobState;
  attempt: int32;
  maxAttempts: int32;
  scheduledAt: Timestamp;
}

model StaffJobList is CursorPage<StaffJob>;

model StaffJobQueue {
  name: string;
  pausedAt: Timestamp | null;
}

model StaffJobQueueList {
  items: StaffJobQueue[];
}

@tag("StaffMember Jobs")
@route("/job-queue")
namespace StaffJobs {
  /** List jobs in the Instance queue, newest first. */
  @get
  @route("/jobs")
  @requiresStaffPermissions(#[StaffPermission.jobsRead])
  op list(...CursorQuery, @query state?: string): StaffJobList | Problem;

  @get
  @route("/jobs/{id}")
  @requiresStaffPermissions(#[StaffPermission.jobsRead])
  op get(@path id: EntityId): StaffJob | Problem;

  @post
  @route("/jobs/{id}/retry")
  @requiresStaffPermissions(#[StaffPermission.jobsRetry])
  op retry(@path id: EntityId): NoContentResponse | Problem;

  @post
  @route("/jobs/{id}/cancel")
  @requiresStaffPermissions(#[StaffPermission.jobsCancel])
  op cancel(@path id: EntityId): NoContentResponse | Problem;

  @delete
  @route("/jobs/{id}")
  @requiresStaffPermissions(#[StaffPermission.jobsDelete])
  op delete(@path id: EntityId): NoContentResponse | Problem;

  @get
  @route("/queues")
  @requiresStaffPermissions(#[StaffPermission.jobsRead])
  op listQueues(): StaffJobQueueList | Problem;

  @put
  @route("/queues/{name}/pause")
  @requiresStaffPermissions(#[StaffPermission.queuesWrite])
  op pauseQueue(@path name: string): NoContentResponse | Problem;

  @put
  @route("/queues/{name}/resume")
  @requiresStaffPermissions(#[StaffPermission.queuesWrite])
  op resumeQueue(@path name: string): NoContentResponse | Problem;
}
