// Package sendingdomaindeletion is the use case that deletes a Sending domain (ADR 0102, ADR
// 0049). A Sending domain is in Live use while a Broadcast or an Automation above the
// sendingdomains module will still send email from an address on it (ADR 0099), or a live On-site form
// sends the confirmation email from one (ADR 0428); deleting it runs
// the Removal check (internal/domain/orchestration/removalcheck), which refuses with a
// *liveuse.Error naming the work if any sends from it. The rest is the module's unchecked removal,
// sendingdomainsunchecked.Module, which only a use case may import (ADR 0110) and which keeps every
// rule of the domain's own row (ADR 0145): the use case locks, opens the deletion, checks and
// applies it.
package sendingdomaindeletion

import (
	"context"
	"time"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/removalcheck"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingdomains/sendingdomainsunchecked"
	"github.com/getsphericon/sphericon/internal/infra/events"
)

// UseCase deletes a Sending domain. Every call receives the Workspace-scoped client (ADR 0017)
// built by the entry point; the use case opens the transaction the modules it calls join.
type UseCase struct {
	bus       *events.Bus
	check     *removalcheck.Module
	unchecked *sendingdomainsunchecked.Module
}

// New builds the Sending domain deletion use case over the Removal check; now is the Instance
// clock, which the unchecked removal it builds stamps the discard by.
func New(bus *events.Bus, check *removalcheck.Module, now func() time.Time) *UseCase {
	return &UseCase{bus: bus, check: check, unchecked: sendingdomainsunchecked.New(now)}
}

// Delete discards a Sending domain for good (ADR 0049): it leaves the lists and is never
// restored, and the record of mail sent from it stays. Its Live use (ADR 0099) refuses the delete
// with the Removal check's *liveuse.Error naming that work. A domain is used through the domain of
// a From address, not an id: a scheduled or sending Broadcast, the live version of an active
// Automation or a version an unfinished Enrollment stands on uses the domain of the From its email
// goes out with, its own or, without one, the From of the Integration it goes through (an
// Automation step carries none). A live On-site form that asks for an email uses the domain of the
// confirmation email while marketing email goes only to a Verified address. A sent or failed Broadcast is history and does not block. Deleting
// a deleted domain changes nothing; an unknown id is sendingdomains.ErrNotFound. The read, the
// check and the discard hold the Workspace's lock (ADR 0099), so no work becomes live between them.
func (u *UseCase) Delete(ctx context.Context, s *scoped.Scoped, id int64) error {
	return u.bus.WithinWorkspaceLockTx(ctx, s, func(wl *scoped.WorkspaceLocked) error {
		deletion, err := u.unchecked.DeletionIn(ctx, wl, id)
		if err != nil || deletion.Done() {
			return err
		}
		if err := u.check.SendingDomain(ctx, wl, deletion.Domain()); err != nil {
			return err
		}
		return u.unchecked.ApplyDeletion(ctx, wl, deletion)
	})
}
