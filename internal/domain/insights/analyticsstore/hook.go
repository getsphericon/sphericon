package analyticsstore

import (
	"context"
	"fmt"
	"slices"

	entgo "entgo.io/ent"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/vocabulary/analyticsremovalkind"
)

// removalChunk is how many removals one INSERT records.
const removalChunk = 1000

// row is a deleted row's id and the Workspace that owned it.
type row struct {
	ID          int64 `json:"id"`
	WorkspaceID int64 `json:"workspace_id"`
}

// Hook is the ent hook of the application's client (Client.Use): a hard delete of an Event, an Order,
// an Order movement, a Tag or a row of ad spend, the rows the store or a Warehouse feed (ADR 0417) copies, records one
// removal for each row it deletes, in the transaction of the delete (one the hook opens when the delete
// runs in none), so the copy drops the row too: its loader reads only what is written or still there,
// and a delete writes nothing to read.
// The deletes of a Workspace's final erasure record none (ErasingWorkspace). The hook reads the rows
// a delete matches across Workspaces on the client of the mutation, which is why this package is on
// the list of the packages that do so in docs/architecture/workspace-scoping.md.
func Hook(next entgo.Mutator) entgo.Mutator {
	return entgo.MutateFunc(func(ctx context.Context, m entgo.Mutation) (entgo.Value, error) {
		if !m.Op().Is(entgo.OpDelete|entgo.OpDeleteOne) || erasingWorkspace(ctx) {
			return next.Mutate(ctx, m)
		}
		kind, client, matched, ok := removal(m)
		if !ok {
			return next.Mutate(ctx, m)
		}
		return db.InTransaction(ctx, m, func(ctx context.Context, _ *db.Tx) (entgo.Value, error) {
			var rows []row
			if err := matched.Scan(ctx, &rows); err != nil {
				return nil, fmt.Errorf("reading the %s rows a delete removes: %w", m.Type(), err)
			}
			v, err := next.Mutate(ctx, m)
			if err != nil {
				return v, err
			}
			if err := record(ctx, client, kind, rows); err != nil {
				return v, fmt.Errorf("recording the removals of %s rows: %w", m.Type(), err)
			}
			return v, nil
		})
	})
}

// scanner reads the rows of a query into v.
type scanner interface {
	Scan(ctx context.Context, v any) error
}

// removal is, for a delete of a row that is copied, the kind of its removal, the client of the
// mutation and the read of the rows the delete matches; ok is false for any other mutation.
func removal(m entgo.Mutation) (kind analyticsremovalkind.Kind, client *ent.Client, matched scanner, ok bool) {
	switch mu := m.(type) {
	case *ent.EventMutation:
		q := scoped.NewUnscoped(mu.Client()).Event.Query().Where(mu.Predicates()...)
		return analyticsremovalkind.Event, mu.Client(), q.Select("id", "workspace_id"), true
	case *ent.OrderMutation:
		q := scoped.NewUnscoped(mu.Client()).Order.Query().Where(mu.Predicates()...)
		return analyticsremovalkind.Order, mu.Client(), q.Select("id", "workspace_id"), true
	case *ent.OrderMovementMutation:
		q := scoped.NewUnscoped(mu.Client()).OrderMovement.Query().Where(mu.Predicates()...)
		return analyticsremovalkind.OrderMovement, mu.Client(), q.Select("id", "workspace_id"), true
	case *ent.TagMutation:
		q := scoped.NewUnscoped(mu.Client()).Tag.Query().Where(mu.Predicates()...)
		return analyticsremovalkind.Tag, mu.Client(), q.Select("id", "workspace_id"), true
	case *ent.AdSpendMutation:
		q := scoped.NewUnscoped(mu.Client()).AdSpend.Query().Where(mu.Predicates()...)
		return analyticsremovalkind.AdSpend, mu.Client(), q.Select("id", "workspace_id"), true
	}
	return "", nil, nil, false
}

// record records a removal of kind for each of rows.
func record(ctx context.Context, client *ent.Client, kind analyticsremovalkind.Kind, rows []row) error {
	unscoped := scoped.NewUnscoped(client)
	for chunk := range slices.Chunk(rows, removalChunk) {
		creates := make([]*ent.AnalyticsRemovalCreate, len(chunk))
		for i, r := range chunk {
			creates[i] = unscoped.AnalyticsRemoval.Create().SetWorkspaceID(r.WorkspaceID).SetKind(kind).SetSubjectID(r.ID)
		}
		if err := unscoped.AnalyticsRemoval.CreateBulk(creates...).Exec(ctx); err != nil {
			return err
		}
	}
	return nil
}
