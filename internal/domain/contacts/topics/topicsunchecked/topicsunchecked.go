// Package topicsunchecked holds the topics module's unchecked archive (ADR 0110, ADR 0145):
// archiving a Topic asks whether an Automation or a Broadcast still sends under it, modules above
// topics, so that check is the use case internal/usecase/topicarchiving's, the one kind of package
// easement lets import this one, and which builds its Module. Every rule of the Topic's own row
// stays here. The topics module does not import it.
package topicsunchecked

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/topics"
	"github.com/getsphericon/sphericon/internal/infra/db"
)

// Module is the topics module's unchecked archive.
type Module struct {
	catalogue *topics.Module
}

// New builds the unchecked archive over the module it reads the Topic from.
func New(catalogue *topics.Module) *Module { return &Module{catalogue: catalogue} }

// ArchiveIn puts the Topic aside (ADR 0100) and returns it, in the transaction l holds the
// Workspace's lock in, without asking whether an Automation or a Broadcast belongs to it: that is the
// use case's Removal check, run before in the same transaction. An archived Topic takes no new
// sender and leaves the Preference page, and its opt-outs go on stopping messages. A missing Topic
// is topics.ErrNotFound; archiving an archived one changes nothing.
func (m *Module) ArchiveIn(ctx context.Context, l *scoped.WorkspaceLocked, id int64) (*ent.Topic, error) {
	ws := l.Scope()
	row, err := m.catalogue.Get(ctx, ws, id)
	if err != nil {
		return nil, err
	}
	if row.ArchivedAt == nil {
		if err := ws.Topic().Archive(ctx, id, m.catalogue.Now()); err != nil {
			return nil, db.NotFoundAs(err, topics.ErrNotFound)
		}
	}
	return m.catalogue.Get(ctx, ws, id)
}
