package jobs

import (
	"context"

	"github.com/riverqueue/river"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/sendingdomain"
	"github.com/getsphericon/sphericon/internal/domain/identity/joindomains"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingdomains"
	"github.com/getsphericon/sphericon/internal/domain/sending/trackingdomains"
	"github.com/getsphericon/sphericon/internal/kernel/jobextension"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
)

// recheckBatchSize bounds how many domains one periodic tick re-checks, so a
// large workspace population can't stall the tick. Domains are picked
// least-recently-checked first, so every domain is reached over successive ticks.
const recheckBatchSize = 100

// --- on-demand single-domain verification (the "Verify" button) ---

type VerifySendingDomainArgs struct {
	jobkind.Workspace

	SendingDomainID int64 `json:"sending_domain_id"`
}

func (VerifySendingDomainArgs) Kind() string { return "sending_domain_verify" }

// InsertOpts queues one check of a domain at a time (jobkind.QueuedOnce): a tick that comes round
// while the last check waits or retries queues none.
func (VerifySendingDomainArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{UniqueOpts: jobkind.QueuedOnce()}
}

type VerifySendingDomainWorker struct {
	river.WorkerDefaults[VerifySendingDomainArgs]

	ent     *ent.Unscoped
	domains *sendingdomains.Module
}

// NewVerifySendingDomainWorker builds the worker that verifies one Sending domain.
func NewVerifySendingDomainWorker(unscoped *ent.Unscoped, domains *sendingdomains.Module) *VerifySendingDomainWorker {
	return &VerifySendingDomainWorker{ent: unscoped, domains: domains}
}

// Work reads the domain's Workspace by its id, before any scope exists, and checks its records in
// that Workspace's scope. Each envelope is read by a job of its own, so that one the Provider has no
// room for now waits alone (ADR 0351). An unknown id is an error.
func (w *VerifySendingDomainWorker) Work(ctx context.Context, job *river.Job[VerifySendingDomainArgs]) error {
	dom, err := w.ent.SendingDomain.Query().Where(sendingdomain.ID(job.Args.SendingDomainID)).Select(sendingdomain.FieldWorkspaceID).Only(ctx)
	if err != nil {
		return err
	}
	integrationIDs, err := w.domains.RecheckRecords(ctx, w.ent.Scoped(dom.WorkspaceID), job.Args.SendingDomainID)
	if err != nil {
		return err
	}
	return jobextension.QueueEach(ctx, integrationIDs, func(integrationID int64) river.JobArgs {
		return ReadSendingDomainEnvelopeArgs{
			WorkspaceID: dom.WorkspaceID, SendingDomainID: job.Args.SendingDomainID, IntegrationID: integrationID,
		}
	})
}

// --- the envelope of a Sending domain at one email Integration (ADR 0184) ---

type ReadSendingDomainEnvelopeArgs struct {
	jobkind.Workspace

	SendingDomainID int64 `json:"sending_domain_id"`
	IntegrationID   int64 `json:"integration_id"`
}

func (ReadSendingDomainEnvelopeArgs) Kind() string { return "sending_domain_envelope_read" }

// InsertOpts queues one read of an envelope at a time (jobkind.QueuedOnce): a check that comes round
// while the last read is put off queues none.
func (ReadSendingDomainEnvelopeArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{UniqueOpts: jobkind.QueuedOnce()}
}

type ReadSendingDomainEnvelopeWorker struct {
	river.WorkerDefaults[ReadSendingDomainEnvelopeArgs]

	ent     *ent.Unscoped
	domains *sendingdomains.Module
}

// NewReadSendingDomainEnvelopeWorker builds the worker that reads one envelope of a Sending domain.
func NewReadSendingDomainEnvelopeWorker(unscoped *ent.Unscoped, domains *sendingdomains.Module) *ReadSendingDomainEnvelopeWorker {
	return &ReadSendingDomainEnvelopeWorker{ent: unscoped, domains: domains}
}

// Work reads the envelope; a read held back for now puts the job off (providerShare).
func (w *ReadSendingDomainEnvelopeWorker) Work(ctx context.Context, job *river.Job[ReadSendingDomainEnvelopeArgs]) error {
	return w.domains.ReadEnvelope(ctx, w.ent.Scoped(job.Args.WorkspaceID), job.Args.SendingDomainID, job.Args.IntegrationID)
}

// --- periodic re-check of all domains (verified is a live property, ADR 0010) ---

type RecheckSendingDomainsArgs struct{}

func (RecheckSendingDomainsArgs) Kind() string { return "sending_domain_recheck" }

type RecheckSendingDomainsWorker struct {
	river.WorkerDefaults[RecheckSendingDomainsArgs]

	schedule *sendingdomains.RecheckSchedule
}

// NewRecheckSendingDomainsWorker builds the worker that queues a check of every Sending domain due one.
func NewRecheckSendingDomainsWorker(schedule *sendingdomains.RecheckSchedule) *RecheckSendingDomainsWorker {
	return &RecheckSendingDomainsWorker{schedule: schedule}
}

// Work fans the periodic tick out into one VerifySendingDomain job per due domain, giving each
// check its own isolation and retry and reusing the path of the "Verify" button.
func (w *RecheckSendingDomainsWorker) Work(ctx context.Context, _ *river.Job[RecheckSendingDomainsArgs]) error {
	due, err := w.schedule.Due(ctx, recheckBatchSize)
	if err != nil {
		return err
	}
	return jobextension.QueueEach(ctx, due, func(row *ent.SendingDomain) river.JobArgs {
		return VerifySendingDomainArgs{WorkspaceID: row.WorkspaceID, SendingDomainID: row.ID}
	})
}

// --- Tracking domains (ADR 0071): one check per verified host, retired ones included ---

type VerifyTrackingDomainArgs struct {
	jobkind.Workspace

	TrackingDomainID int64 `json:"tracking_domain_id"`
}

func (VerifyTrackingDomainArgs) Kind() string { return "tracking_domain_verify" }

// InsertOpts queues one check of a domain at a time (jobkind.QueuedOnce): a tick that comes round
// while the last check waits or retries queues none.
func (VerifyTrackingDomainArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{UniqueOpts: jobkind.QueuedOnce()}
}

type VerifyTrackingDomainWorker struct {
	river.WorkerDefaults[VerifyTrackingDomainArgs]

	ent *ent.Unscoped
	mod *trackingdomains.Module
}

// NewVerifyTrackingDomainWorker builds the worker that checks one Tracking domain.
func NewVerifyTrackingDomainWorker(unscoped *ent.Unscoped, mod *trackingdomains.Module) *VerifyTrackingDomainWorker {
	return &VerifyTrackingDomainWorker{ent: unscoped, mod: mod}
}

// Work checks the host in the scope of the Workspace the job names.
func (w *VerifyTrackingDomainWorker) Work(ctx context.Context, job *river.Job[VerifyTrackingDomainArgs]) error {
	return w.mod.Recheck(ctx, w.ent.Scoped(job.Args.WorkspaceID), job.Args.TrackingDomainID)
}

type RecheckTrackingDomainsArgs struct{}

func (RecheckTrackingDomainsArgs) Kind() string { return "tracking_domain_recheck" }

type RecheckTrackingDomainsWorker struct {
	river.WorkerDefaults[RecheckTrackingDomainsArgs]

	mod *trackingdomains.Module
}

// NewRecheckTrackingDomainsWorker builds the worker that queues a check of the verified tracking hosts due one.
func NewRecheckTrackingDomainsWorker(mod *trackingdomains.Module) *RecheckTrackingDomainsWorker {
	return &RecheckTrackingDomainsWorker{mod: mod}
}

// Work fans the tick out into one VerifyTrackingDomain job per verified host, up to
// recheckBatchSize, least-recently-checked first.
func (w *RecheckTrackingDomainsWorker) Work(ctx context.Context, _ *river.Job[RecheckTrackingDomainsArgs]) error {
	due, err := w.mod.Due(ctx, recheckBatchSize)
	if err != nil {
		return err
	}
	return jobextension.QueueEach(ctx, due, func(row *ent.TrackingDomain) river.JobArgs {
		return VerifyTrackingDomainArgs{WorkspaceID: row.WorkspaceID, TrackingDomainID: row.ID}
	})
}

// --- periodic re-check of verified Join domains (the same shape as the Sending domain one) ---

type VerifyJoinDomainArgs struct {
	jobkind.Workspace

	JoinDomainID int64 `json:"join_domain_id"`
}

func (VerifyJoinDomainArgs) Kind() string { return "join_domain_verify" }

// InsertOpts queues one check of a domain at a time (jobkind.QueuedOnce): a tick that comes round
// while the last check waits or retries queues none.
func (VerifyJoinDomainArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{UniqueOpts: jobkind.QueuedOnce()}
}

type VerifyJoinDomainWorker struct {
	river.WorkerDefaults[VerifyJoinDomainArgs]

	ent *ent.Unscoped
	mod *joindomains.Module
}

// NewVerifyJoinDomainWorker builds the worker that verifies one Join domain.
func NewVerifyJoinDomainWorker(unscoped *ent.Unscoped, mod *joindomains.Module) *VerifyJoinDomainWorker {
	return &VerifyJoinDomainWorker{ent: unscoped, mod: mod}
}

// Work re-checks one domain in the scope of the Workspace the job names. The Owners' mail is sent by
// the module, best-effort.
func (w *VerifyJoinDomainWorker) Work(ctx context.Context, job *river.Job[VerifyJoinDomainArgs]) error {
	_, err := w.mod.Recheck(ctx, w.ent.Scoped(job.Args.WorkspaceID), job.Args.JoinDomainID)
	return err
}

type RecheckJoinDomainsArgs struct{}

func (RecheckJoinDomainsArgs) Kind() string { return "join_domain_recheck" }

type RecheckJoinDomainsWorker struct {
	river.WorkerDefaults[RecheckJoinDomainsArgs]

	mod *joindomains.Module
}

// NewRecheckJoinDomainsWorker builds the worker that queues a check of every Join domain due one.
func NewRecheckJoinDomainsWorker(mod *joindomains.Module) *RecheckJoinDomainsWorker {
	return &RecheckJoinDomainsWorker{mod: mod}
}

// Work fans the tick out into one VerifyJoinDomain job per due domain, up to
// recheckBatchSize, least-recently-checked first.
func (w *RecheckJoinDomainsWorker) Work(ctx context.Context, _ *river.Job[RecheckJoinDomainsArgs]) error {
	due, err := w.mod.Due(ctx, recheckBatchSize)
	if err != nil {
		return err
	}
	return jobextension.QueueEach(ctx, due, func(row *ent.JoinDomain) river.JobArgs {
		return VerifyJoinDomainArgs{WorkspaceID: row.WorkspaceID, JoinDomainID: row.ID}
	})
}
