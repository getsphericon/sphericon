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
