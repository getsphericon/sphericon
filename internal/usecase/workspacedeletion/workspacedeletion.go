// Package workspacedeletion is the use case of the Workspace deletion cycle's erase (ADR 0043,
// ADR 0102): erasing a deleted Workspace once its window has passed. Deleting one checks its typed name
// and the Instance activity destination, so it is the module's (workspaces.Module.Delete, ADR 0110),
// and the Memberships answer it, as they list the deleted ones an Owner may restore, with whether
// its Owner is its only one (memberships.Module.DeleteWorkspace, Deleted). Restoring one answers
// the Workspace summary its Owner reads, so it is internal/usecase/workspaceview's. The cycle's
// table, the window with the erase date and the Workspaces past it are the Workspace's own
// (workspaces.DeletionCycle, workspaces.EraseDate, workspaces.Module.DueForErase), and its erase
// move is the module's unchecked operation (workspacesunchecked.Module.TombstoneIn, ADR 0110), which
// keeps the window and finishes a Workspace no longer pending deletion as a no-op: the erase
// removes the Workspace's rows, then, in the last transaction, its jobs in the queue
// (events.Bus.PurgeWorkspaceJobsIn), and writes the tombstone.
//
// The use case takes the raw client: it erases Workspaces that have no scope yet and opens a
// transaction per erase step.
// Each erase step lists a batch of the Workspace's rows of one entity and deletes them itself
// through *ent.Scoped, whichever module owns the table, the Edition's included
// (ADR 0110): no rule of an owner governs the rows of a Workspace past its window. The Images'
// step queues the deletion of their stored files (images.DeleteFilesArgs) in the transaction that
// deletes the rows, so the object store is never called under the transaction's locks.
package workspacedeletion

import (
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/content/images"
	"github.com/getsphericon/sphericon/internal/domain/identity/invitations"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces/workspacesunchecked"
	"github.com/getsphericon/sphericon/internal/domain/insights/analyticsstore"
	"github.com/getsphericon/sphericon/internal/infra/events"
)

// UseCase is the Workspace erase over the raw client and the event bus.
type UseCase struct {
	client     *ent.Client
	bus        *events.Bus
	workspaces *workspaces.Module
	images     *images.Module
	// invitations takes an erased Workspace out of the Invitations that admit to it.
	invitations *invitations.Module
	unchecked   *workspacesunchecked.Module
	// analytics records the removal the Analytics store applies to its copy (ADR 0347).
	analytics *analyticsstore.Module
}

// Modules are what the erase reaches beyond the rows it removes itself: the Workspaces, which list
// the ones due for erase, the image library, which deletes the stored files of their Images, the
// Invitations, which take an erased Workspace out, and the Analytics store, which records the
// removal.
type Modules struct {
	Workspaces  *workspaces.Module
	Images      *images.Module
	Invitations *invitations.Module
	Analytics   *analyticsstore.Module
}

// New returns the use case. now is the Instance clock the window is measured on, which the
// unchecked operations it builds (workspacesunchecked.New) read too.
func New(client *ent.Client, bus *events.Bus, m Modules, now func() time.Time) *UseCase {
	return &UseCase{client: client, bus: bus, workspaces: m.Workspaces, images: m.Images, invitations: m.Invitations, unchecked: workspacesunchecked.New(bus, now), analytics: m.Analytics}
}
