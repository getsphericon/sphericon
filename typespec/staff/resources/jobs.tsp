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
  op list(...CursorQuery, @query state?: string): StaffJobList | Problem;

  @get
  @route("/jobs/{id}")
  op get(@path id: EntityId): StaffJob | Problem;

  @post
  @route("/jobs/{id}/retry")
  op retry(@path id: EntityId): NoContentResponse | Problem;

  @post
  @route("/jobs/{id}/cancel")
  op cancel(@path id: EntityId): NoContentResponse | Problem;

  @delete
  @route("/jobs/{id}")
  op delete(@path id: EntityId): NoContentResponse | Problem;

  @get
  @route("/queues")
  op listQueues(): StaffJobQueueList | Problem;

  @put
  @route("/queues/{name}/pause")
  op pauseQueue(@path name: string): NoContentResponse | Problem;

  @put
  @route("/queues/{name}/resume")
  op resumeQueue(@path name: string): NoContentResponse | Problem;
}
