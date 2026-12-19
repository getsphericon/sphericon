package jobs

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcast"
)

type reader struct{ ent *ent.Client }

// scope is the one read a driver keeps: a row's Workspace id by its id.
func (r reader) scope(ctx context.Context, id int64) (int64, error) {
	b, err := r.ent.Broadcast.Query().Where(broadcast.ID(id)).Select(broadcast.FieldWorkspaceID).Only(ctx)
	if err != nil {
		return 0, err
	}
	return b.WorkspaceID, nil
}

func (r reader) load(ctx context.Context, id int64) (*ent.Broadcast, error) {
	return r.ent.Broadcast.Get(ctx, id) // want `rule 5: load reads Broadcast through ent \(Get\)`
}

func (r reader) wholeRow(ctx context.Context, id int64) (*ent.Broadcast, error) {
	return r.ent.Broadcast.Query().Where(broadcast.ID(id)).Only(ctx) // want `rule 5: wholeRow reads Broadcast through ent \(Query\)`
}

func (r reader) otherColumn(ctx context.Context, id int64) (*ent.Broadcast, error) {
	return r.ent.Broadcast.Query().Where(broadcast.ID(id)).Select(broadcast.FieldName).Only(ctx) // want `rule 5: otherColumn reads Broadcast through ent \(Query\)`
}

func (r reader) otherPredicate(ctx context.Context, name string) (*ent.Broadcast, error) {
	return r.ent.Broadcast.Query().Where(broadcast.Name(name)).Select(broadcast.FieldWorkspaceID).Only(ctx) // want `rule 5: otherPredicate reads Broadcast through ent \(Query\)`
}

func (r reader) manyRows(ctx context.Context, id int64) ([]*ent.Broadcast, error) {
	return r.ent.Broadcast.Query().Where(broadcast.ID(id)).Select(broadcast.FieldWorkspaceID).All(ctx) // want `rule 5: manyRows reads Broadcast through ent \(Query\)`
}

func (r reader) edge(b *ent.Broadcast) *ent.BroadcastQuery {
	return b.QueryRecipients() // want `rule 5: edge reads Broadcast through ent \(QueryRecipients\)`
}

// A write is entityaccess's.
func (r reader) write(id int64) *ent.BroadcastUpdate { return r.ent.Broadcast.UpdateOneID(id) }

func lookup(ctx context.Context, r reader) {
	_ = func() (int64, error) { return r.scope(ctx, 1) }
	_ = func() (*ent.Broadcast, error) { return r.ent.Broadcast.Get(ctx, 1) } // want `rule 5: a function literal reads Broadcast through ent \(Get\)`
}
