package jobs

import (
	"context"
	"log/slog"
	"time"

	"github.com/riverqueue/river"

	"github.com/getsphericon/sphericon/internal/domain/sending/mailboxproviders"
)

// recipientDomainsLookupInterval is how often the recipient domains due a lookup are looked up:
// a domain a new delivery names is counted by Mailbox provider within it (ADR 0185).
const recipientDomainsLookupInterval = time.Hour

// recipientDomainsLookupTimeout bounds one lookup run: a batch of MX queries, each bounded itself.
const recipientDomainsLookupTimeout = 5 * time.Minute

// LookUpRecipientDomainsArgs is the periodic tick that looks the recipient domains due one up.
type LookUpRecipientDomainsArgs struct{}

func (LookUpRecipientDomainsArgs) Kind() string { return "recipient_domains_lookup" }

// LookUpRecipientDomainsWorker reads the Mailbox provider of the recipient domains due a lookup
// through the host's resolver.
type LookUpRecipientDomainsWorker struct {
	river.WorkerDefaults[LookUpRecipientDomainsArgs]

	providers *mailboxproviders.Module
}

// NewLookUpRecipientDomainsWorker builds the lookup's worker over the module.
func NewLookUpRecipientDomainsWorker(providers *mailboxproviders.Module) *LookUpRecipientDomainsWorker {
	return &LookUpRecipientDomainsWorker{providers: providers}
}

func (*LookUpRecipientDomainsWorker) Timeout(*river.Job[LookUpRecipientDomainsArgs]) time.Duration {
	return recipientDomainsLookupTimeout
}

func (w *LookUpRecipientDomainsWorker) Work(ctx context.Context, _ *river.Job[LookUpRecipientDomainsArgs]) error {
	looked, err := w.providers.LookUp(ctx)
	if err != nil {
		return err
	}
	if looked.Answered+looked.Unanswered > 0 {
		slog.InfoContext(ctx, "recipient domains looked up", "answered", looked.Answered, "unanswered", looked.Unanswered)
	}
	return nil
}

// SweepRecipientDomainsArgs is the daily tick that records every recipient domain the delivery
// Events of the retention window or the retained sent email messages name and deletes the records
// of the others (ADR 0185).
type SweepRecipientDomainsArgs struct{}

func (SweepRecipientDomainsArgs) Kind() string { return "recipient_domains_sweep" }

// SweepRecipientDomainsWorker sweeps the recipient domains' records.
type SweepRecipientDomainsWorker struct {
	river.WorkerDefaults[SweepRecipientDomainsArgs]

	providers *mailboxproviders.Module
}

// NewSweepRecipientDomainsWorker builds the sweep's worker over the module.
func NewSweepRecipientDomainsWorker(providers *mailboxproviders.Module) *SweepRecipientDomainsWorker {
	return &SweepRecipientDomainsWorker{providers: providers}
}

// recipientDomainsSweepInterval is how often the recipient domains are swept; the sweep also runs
// at start, so an Instance's first lookups cover the whole retention window at once.
const recipientDomainsSweepInterval = 24 * time.Hour

// recipientDomainsSweepTimeout bounds one sweep: a read of the delivery Events of the whole
// retention window and of the retained sent email messages.
const recipientDomainsSweepTimeout = 10 * time.Minute

func (*SweepRecipientDomainsWorker) Timeout(*river.Job[SweepRecipientDomainsArgs]) time.Duration {
	return recipientDomainsSweepTimeout
}

func (w *SweepRecipientDomainsWorker) Work(ctx context.Context, _ *river.Job[SweepRecipientDomainsArgs]) error {
	swept, err := w.providers.Sweep(ctx)
	if err != nil {
		return err
	}
	slog.InfoContext(ctx, "recipient domains swept", "named", swept.Named, "deleted", swept.Deleted)
	return nil
}
