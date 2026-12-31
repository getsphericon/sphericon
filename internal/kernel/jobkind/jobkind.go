// Package jobkind names the field every job of a Workspace names its Workspace at, the uniqueness
// of work queued again while under way, and the queue two modules share. It is a leaf package so
// that the erase of a Workspace can clear the Workspace's jobs without importing the job workers
// (internal/jobs), which pull in the send path.
package jobkind

import (
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
)

// Workspace is embedded by the args of every job that works on one Workspace's rows: it names
// the Workspace at the args' top-level field WorkspaceArg, where the erase of a Workspace finds
// every job the Workspace still has, whatever its kind or queue (events.Bus
// PurgeWorkspaceJobsIn). An event consumer's job names it at the same field through its envelope
// (events.EventJob). A job of the Instance (a periodic sweep, a Notice to a User) carries none.
type Workspace struct {
	WorkspaceID int64 `json:"workspaceId"`
}

// NamesWorkspace marks the args as naming their Workspace.
func (Workspace) NamesWorkspace() {}

// NamesWorkspace is args that name their Workspace at WorkspaceArg, by embedding Workspace or
// events.Envelope: what the registration of a job of a Workspace asks of its args
// (jobextension.OfWorkspace). An envelope of an event of the Instance names none, so the runner
// asks OfWorkspace, not this, for a Workspace that is not 0.
type NamesWorkspace interface{ NamesWorkspace() }

// JobWorkspace is the Workspace the job works on (OfWorkspace).
func (w Workspace) JobWorkspace() int64 { return w.WorkspaceID }

// OfWorkspace is the args of a job of one Workspace: every args type that embeds Workspace. The
// job runner refuses to queue one whose Workspace is 0, which no erase would ever find.
type OfWorkspace interface {
	JobWorkspace() int64
}

// QueueWebhooks isolates outbound webhook delivery from the default queue. Webhook deliveries are
// external HTTP calls (up to webhook.DeliveryTimeout each), so a burst of them must not starve
// broadcast sends and automation steps. It is here because the Webhook endpoints module queues a
// Redelivery into it, and the job runner runs both.
const QueueWebhooks = "webhooks"

// QueueHTTPCalls isolates the jobs that call a third party over HTTP, an Automation's HTTP step
// and a Rule's http Action (ADR 0039): such a call can take its whole timeout and be retried for
// days, so it must neither hold the default queue's automation steps nor the Webhook deliveries'
// queue. It is here because both the Automations and the Rules modules queue into it.
const QueueHTTPCalls = "http_steps"

// QueueStreamReads isolates the reads of Import streams, both imports and reconciliations, and of ad spend. A page of a
// slow service can take its whole timeout, and several such services take every worker of the queue
// (ADR 0351): they may hold up each other, and nothing else.
const QueueStreamReads = "stream_reads"

// QueueAdAudiences isolates the calls of Ad platforms (ADR 0402): a list takes as long as its
// longest call, so it must hold no other work.
const QueueAdAudiences = "ad_audiences"

// QueueWarehouseFeeds isolates the loads of Warehouse feeds (ADR 0417): the first load of a long history
// takes hours, one call after another, and must hold neither sending nor any other work.
const QueueWarehouseFeeds = "warehouse_feeds"

// QueuedOnce is the uniqueness of work that may be queued again while it is still under way, by a
// periodic tick, a recovery or a Member: one job of the args waits or runs at a time, and a job that
// finished does not block the next one, as river's default states (which keep a completed job) would
// until the job is cleaned out.
func QueuedOnce() river.UniqueOpts {
	return river.UniqueOpts{ByArgs: true, ByState: Unfinished()}
}

// Unfinished are the states of a job still under way: it waits, runs or is to be tried again.
func Unfinished() []rivertype.JobState {
	return []rivertype.JobState{
		rivertype.JobStateAvailable,
		rivertype.JobStatePending,
		rivertype.JobStateRetryable,
		rivertype.JobStateRunning,
		rivertype.JobStateScheduled,
	}
}

// WorkspaceArg is the args field that names a job's Workspace (Workspace, events.Envelope).
const WorkspaceArg = "workspaceId"
