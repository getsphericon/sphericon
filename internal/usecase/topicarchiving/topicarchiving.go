// Package topicarchiving is the use case that archives a Topic (ADR 0276, ADR 0100). A Topic is
// archived unless live work still sends under it: the Removal check
// (internal/domain/orchestration/removalcheck) asks the modules above the Topics, the Automations
// and Broadcasts that belong to it today, and refuses with a *liveuse.Error naming them. The topics module knows
// none of them, so the check runs here, under the Workspace lock, before the module's unchecked
// archive, topicsunchecked, which only a use case may import (ADR 0110), so New builds it, and
// which keeps every rule of the Topic's own row (ADR 0145).
package topicarchiving

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/topics"
	"github.com/getsphericon/sphericon/internal/domain/contacts/topics/topicsunchecked"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/removalcheck"
	"github.com/getsphericon/sphericon/internal/infra/events"
)

// UseCase archives a Topic. Every call receives the Workspace-scoped client (ADR 0017) built by the
// entry point; the use case opens the transaction the modules it calls join.
type UseCase struct {
	bus       *events.Bus
	check     *removalcheck.Module
	unchecked *topicsunchecked.Module
}

// New builds the Topic archive use case over the Removal check and the Topics, whose unchecked
// archive it builds: no other kind of package may import it (ADR 0110).
func New(bus *events.Bus, check *removalcheck.Module, catalogue *topics.Module) *UseCase {
	return &UseCase{bus: bus, check: check, unchecked: topicsunchecked.New(catalogue)}
}

// Archive puts a Topic aside and returns it, unless live work still sends under it: an active
// Automation or a scheduled or sending Broadcast that belongs to it (ADR 0276). Then the Removal check's *liveuse.Error names them. A
// missing Topic is topics.ErrNotFound, and archiving an archived one changes nothing. The check and
// the archive run in one transaction under the Workspace's lock (ADR 0099), which giving an
// Automation a Topic, publishing one and scheduling a Broadcast take too, so none of them starts to send under the Topic
// between the check and the archive.
func (u *UseCase) Archive(ctx context.Context, s *scoped.Scoped, id int64) (*ent.Topic, error) {
	var archived *ent.Topic
	err := u.bus.WithinWorkspaceLockTx(ctx, s, func(wl *scoped.WorkspaceLocked) error {
		if err := u.check.Topic(ctx, wl, id); err != nil {
			return err
		}
		var err error
		archived, err = u.unchecked.ArchiveIn(ctx, wl, id)
		return err
	})
	return archived, err
}
