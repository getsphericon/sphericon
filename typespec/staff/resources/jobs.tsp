import "../transport/cursor-pages.tsp";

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
// The Staff surface has no resource model with a `@key`: its nouns are hand-written (ADR 0330).  The routes of its operations extend it.
@route("/job-queue")
namespace StaffJobs {
  /** List jobs in the Instance queue, newest first. */
  @list
  @get
  @route("/jobs")
  @requiresStaffPermissions(#[StaffPermission.jobsRead])
  op list(...CursorQuery, @query state?: string): StaffJobList | Problem;

  @get
  @route("/jobs/{jobId}")
  @requiresStaffPermissions(#[StaffPermission.jobsRead])
  op get(@path jobId: EntityId): StaffJob | Problem;

  @post
  @route("/jobs/{jobId}/retry")
  @requiresStaffPermissions(#[StaffPermission.jobsRetry])
  op retry(@path jobId: EntityId): NoContentResponse | Problem;

  @post
  @route("/jobs/{jobId}/cancel")
  @requiresStaffPermissions(#[StaffPermission.jobsCancel])
  op cancel(@path jobId: EntityId): NoContentResponse | Problem;

  @delete
  @route("/jobs/{jobId}")
  @requiresStaffPermissions(#[StaffPermission.jobsDelete])
  op delete(@path jobId: EntityId): NoContentResponse | Problem;

  @get
  @route("/queues")
  @requiresStaffPermissions(#[StaffPermission.jobsRead])
  op listQueues(): StaffJobQueueList | Problem;

  @post
  @route("/queues/{queueName}/pause")
  @requiresStaffPermissions(#[StaffPermission.queuesWrite])
  op pauseQueue(@path queueName: string): NoContentResponse | Problem;

  @post
  @route("/queues/{queueName}/resume")
  @requiresStaffPermissions(#[StaffPermission.queuesWrite])
  op resumeQueue(@path queueName: string): NoContentResponse | Problem;
}
