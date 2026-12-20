package events

import (
	"context"
	"strconv"
	"strings"

	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/internal/kernel/drain"

	"github.com/riverqueue/river"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/eventjournalentry"
	"github.com/getsphericon/sphericon/ent/workspace"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
)

// QueuePurger removes what the river job table still holds about a data subject. The Publisher
// handed to Bus.WithinTx implements it over the same transaction, so a purge commits (or rolls
// back) with the state change that asks for it. Erasure is its only caller (ADR 0021); it is a
// separate interface so ordinary producers cannot reach it.
//
// The job deletes go through river's own delete (JobDeleteManyTx) on the same transaction;
// a Where predicate matches the args.
type QueuePurger interface {
	// PurgeEventJobs deletes the Workspace's event consumer jobs (QueueEvents) whose envelope names
	// the Contact by id or by one of its destinations, an address (matched case-insensitively), a
	// phone number or a Telegram user id, as the event's email, phone or Destination, in any state but running: queued, retrying and discarded ones alike. A running
	// (or locked) job is left to finish. One that loads the Contact finds it gone, and one that only
	// writes into the Workspace (the suppression, the Audit log, the Erasures stream) runs to its
	// end. A consumer that sends the envelope's data outward without loading the Contact (the
	// webhooks consumer, the Notify Notices) queues that sending through
	// contactlock.Queueing.WhilePresent, which writes down why this is enough. Financial jobs
	// contain no personal envelope and survive in every state.
	//
	// What that guarantees, and what it does not. It guarantees that a consumer already running when
	// the Erasure starts queues no send after the Erasure commits. It leaves two gaps: (a) a consumer
	// that committed its sends first leaves them queued until the Erasure's purge, a river worker may
	// fetch one in that window, a running send is not purged, and a send that fails is retried with the
	// Contact's data (DeliverWebhookWorker never re-checks the Contact); (b) an event that names its
	// Contact only by a destination (a suppression added or lifted, an SMS stop) has no Contact row to
	// lock, so a running job of it is not held back.
	PurgeEventJobs(ctx context.Context, workspaceID, contactID int64, destinations []string) error
	// PurgeJobs deletes the river jobs of kind of the Workspace whose args integer field key is
	// one of ids.
	// A running job, or one a fetch holds locked to start it, is left to finish: each of these
	// kinds' workers loads the row its args name and ends when it is gone.
	PurgeJobs(ctx context.Context, workspaceID int64, key jobkind.Key, ids []int64) error
	// PurgeDestinationJobs deletes the river jobs of key's kind of the Workspace whose args string
	// field key.Arg is one of destinations, exactly as written. A running (or locked) job is left
	// to finish.
	PurgeDestinationJobs(ctx context.Context, workspaceID int64, key jobkind.DestinationKey, destinations []string) error
	// PurgeWebhookJobs deletes the queued deliveries to the Workspace's own webhook
	// endpoints whose body names the Contact (contactId) or one of its
	// destinations (data.email or data.destination case-insensitively, or data.phone). The body is the event payload
	// the endpoint would receive. A running (or locked) delivery is left to finish.
	PurgeWebhookJobs(ctx context.Context, workspaceID, contactID int64, destinations []string) error
}

// purgeBatch is how many jobs one delete of a purge removes. river deletes at most a batch per
// call (10000 at most), so a purge deletes again until a batch comes back short.
const purgeBatch = 1000

func (p *txPublisher) PurgeJobs(ctx context.Context, workspaceID int64, key jobkind.Key, ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	// The Workspace's containment is what river's GIN index on args serves; the field match then
	// runs over its jobs only, not over every job of the kind.
	return p.deleteJobs(ctx, ofWorkspace(river.NewJobDeleteManyParams().Kinds(key.Kind), workspaceID).
		// raw sql: an integer field of the args matched against a list; river's delete filters
		// stop at a job's own columns.
		Where("(args->>@purge_arg::text)::bigint = any(@purge_ids::bigint[])",
			river.NamedArgs{"purge_arg": key.Arg, "purge_ids": ids}))
}

func (p *txPublisher) PurgeDestinationJobs(ctx context.Context, workspaceID int64, key jobkind.DestinationKey, destinations []string) error {
	if len(destinations) == 0 {
		return nil
	}
	return p.deleteJobs(ctx, ofWorkspace(river.NewJobDeleteManyParams().Kinds(key.Kind), workspaceID).
		// raw sql: a string field of the args matched against a list; river's delete filters stop
		// at a job's own columns.
		Where("args->>@purge_destination_arg::text = any(@purge_destinations::text[])",
			river.NamedArgs{"purge_destination_arg": key.Arg, "purge_destinations": destinations}))
}

func (p *txPublisher) PurgeWebhookJobs(ctx context.Context, workspaceID, contactID int64, destinations []string) error {
	id := ""
	if contactID != 0 {
		id = strconv.FormatInt(contactID, 10)
	}
	// DeliverWebhookArgs.Body is the JSON event payload, kept as JSON in the args, naming the
	// Contact at contactId / data.contactId, the address at data.email, the phone number at
	// data.phone, and the Destination of a message or of a consent at data.destination (a click of
	// a text, consent a number gave before any Contact had it). A delivery names the Workspace of its endpoint (jobkind.Workspace), so the
	// Workspace's deliveries are its endpoints'.
	return p.deleteJobs(ctx, ofWorkspace(river.NewJobDeleteManyParams().Kinds(jobkind.DeliverWebhook.Kind), workspaceID).
		// raw sql: the payload's fields inside the args, the address case-insensitively.
		Where("(args->@purge_body_arg::text->>'contactId' = @purge_contact::text"+
			" OR args->@purge_body_arg::text->'data'->>'contactId' = @purge_contact::text"+
			" OR lower(args->@purge_body_arg::text->'data'->>'email') = any(@purge_addresses::text[])"+
			" OR args->@purge_body_arg::text->'data'->>'phone' = any(@purge_addresses::text[])"+
			" OR lower(args->@purge_body_arg::text->'data'->>'destination') = any(@purge_addresses::text[]))",
			river.NamedArgs{"purge_body_arg": jobkind.DeliverWebhookBodyArg, "purge_contact": id, "purge_addresses": lo.Map(destinations, inEmailCase)}))
}

func (p *txPublisher) PurgeEventJobs(ctx context.Context, workspaceID, contactID int64, destinations []string) error {
	id := ""
	if contactID != 0 {
		id = strconv.FormatInt(contactID, 10) // an event job keeps the envelope, which holds the key
	}
	// An event job's args are its envelope (EventJob): the Workspace at workspaceId, the event's name
	// at name, the event at data, which names the Contact as contactId, the address as email, the
	// phone as phone and the Destination of a message or of a consent as destination. Only an event that names a Contact is matched (ContactNamer).
	return p.deleteJobs(ctx, ofWorkspace(river.NewJobDeleteManyParams().Queues(QueueEvents), workspaceID).
		// raw sql: the event's name inside the args; river's delete filters stop at a job's own columns.
		Where("args->>'name' = any(@purge_event_names::text[])", river.NamedArgs{"purge_event_names": p.bus.registry.contactEventNames()}).
		// raw sql: the event's fields inside the args, the address case-insensitively.
		Where("(args->'data'->>'contactId' = @purge_event_contact::text"+
			" OR lower(args->'data'->>'email') = any(@purge_event_addresses::text[])"+
			" OR args->'data'->>'phone' = any(@purge_event_addresses::text[])"+
			" OR lower(args->'data'->>'destination') = any(@purge_event_addresses::text[]))",
			river.NamedArgs{"purge_event_contact": id, "purge_event_addresses": lo.Map(destinations, inEmailCase)}))
}

// deleteJobs deletes the jobs params selects through river, on the purge's transaction, a batch
// at a time until a batch comes back short. river never deletes a running job, nor one that is
// locked (a fetch about to start it): either is left to finish, and what its worker does then is
// for each purge to say (QueuePurger, WorkspacePurger).
func (p *txPublisher) deleteJobs(ctx context.Context, params *river.JobDeleteManyParams) error {
	if p.bus.jobs == nil {
		return ErrNoJobQueue
	}
	params = params.First(purgeBatch)
	_, err := drain.Batches(purgeBatch, func() (int, error) {
		res, err := p.bus.jobs.JobDeleteManyTx(ctx, p.tx.SQL(), params)
		if err != nil {
			return 0, err
		}
		return len(res.Jobs), nil
	})
	return err
}

// inEmailCase is a Destination in the form it is stored in (lo.Map's iteratee): an address in its
// Email case, a phone number as it is.
func inEmailCase(d string, _ int) string {
	if address, err := emailaddress.Parse(d); err == nil {
		return address.String()
	}
	return strings.ToLower(strings.TrimSpace(d))
}

var _ QueuePurger = (*txPublisher)(nil)

// WorkspacePurger removes what the river job table still holds of a Workspace. Only
// WithinWorkspacePurgeTx hands one out: the erase of a deleted Workspace is its one caller, so no
// producer and no Contact's Erasure can reach it.
type WorkspacePurger interface {
	// PurgeWorkspaceJobs deletes every job of the Workspace, whatever its kind or queue, in any
	// state but running: available, scheduled, retryable, completed, cancelled and discarded
	// alike. A job's Workspace is the args' top-level jobkind.WorkspaceArg, which every job of a
	// Workspace carries (jobkind.Workspace, an event job's envelope); a job of the Instance names
	// none and stays. A running (or locked) job is left to finish, and one that runs again later
	// (a retry) is cancelled before its worker starts, its Workspace being erased (the job
	// runner's worker middleware, jobs.WorkerConfig). Only a job already inside its worker when
	// the tombstone commits can still write a row: a consumer that writes into the envelope's
	// Workspace without loading a row of it (the suppression, the orders, the Audit log, the
	// Erasures stream).
	PurgeWorkspaceJobs(ctx context.Context, workspaceID int64) error
}

// WithinWorkspacePurgeTx is WithinTx for the last transaction of a deleted Workspace's erase
// (workspacedeletion), which removes the Workspace's jobs with the rest of what is left of it, so
// the purge commits (or rolls back) with the tombstone.
func (b *Bus) WithinWorkspacePurgeTx(ctx context.Context, fn func(tx *ent.Client, purger WorkspacePurger) error) error {
	return b.within(ctx, func(tx *ent.Client, pub *txPublisher) error { return fn(tx, pub) })
}

func (p *txPublisher) PurgeWorkspaceJobs(ctx context.Context, workspaceID int64) error {
	// Fence publications and replays before deleting their history and jobs. Once this
	// lock is acquired, earlier publishers committed and the following delete sees them;
	// later ones wait for the tombstone and cannot recreate journal history afterwards.
	if _, err := p.client.Workspace.Query().Where(workspace.ID(workspaceID)).ForUpdate().All(ctx); err != nil {
		return err
	}
	if _, err := p.client.EventJournalEntry.Delete().Where(eventjournalentry.WorkspaceID(workspaceID)).Exec(ctx); err != nil {
		return err
	}
	return p.deleteJobs(ctx, ofWorkspace(river.NewJobDeleteManyParams(), workspaceID))
}

// ofWorkspace narrows params to the jobs of the Workspace: the args' top-level
// jobkind.WorkspaceArg names it.
func ofWorkspace(params *river.JobDeleteManyParams, workspaceID int64) *river.JobDeleteManyParams {
	// raw sql: a field of the args matched by containment, which river's GIN index on args serves;
	// river's delete filters stop at a job's own columns.
	return params.Where("args @> jsonb_build_object(@purge_workspace_arg::text, @purge_workspace_id::bigint)",
		river.NamedArgs{"purge_workspace_arg": jobkind.WorkspaceArg, "purge_workspace_id": workspaceID})
}

var _ WorkspacePurger = (*txPublisher)(nil)
