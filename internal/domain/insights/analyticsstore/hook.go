package analyticsstore

import (
	"context"
	"fmt"

	entgo "entgo.io/ent"

	"github.com/getsphericon/sphericon/ent"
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

// Hook is the ent hook of the application's client (Client.Use): a hard delete of an Event, an Order
// or an Order movement, the rows the store loads, records one removal for each row it deletes, in the
// transaction of the delete (one the hook opens when the delete runs in none), so the store's copy
// drops the row too: its loader reads only what is written, and a delete writes nothing to read.
// The deletes of a Workspace's final erasure record none (ErasingWorkspace). The hook reads the rows
// a delete matches across Workspaces on the client of the mutation, which is why this package is on
// the list of the packages that do so in docs/architecture/workspace-scoping.md.
func Hook(next entgo.Mutator) entgo.Mutator {
	return entgo.MutateFunc(func(ctx context.Context, m entgo.Mutation) (entgo.Value, error) {
		if !m.Op().Is(entgo.OpDelete|entgo.OpDeleteOne) || erasingWorkspace(ctx) {
			return next.Mutate(ctx, m)
		}
		kind, ok := removedKind(m.Type())
		if !ok {
			return next.Mutate(ctx, m)
		}
		return db.InTransaction(ctx, m, func(ctx context.Context, _ *db.Tx) (entgo.Value, error) {
			rows, err := matched(ctx, m)
			if err != nil {
				return nil, err
			}
			v, err := next.Mutate(ctx, m)
			if err != nil {
				return v, err
			}
			return v, record(ctx, m, kind, rows)
		})
	})
}

// removedKind is the kind of the removal of a row of the entity, and whether the store loads it.
func removedKind(entity string) (analyticsremovalkind.Kind, bool) {
	switch entity {
	case "Event":
		return analyticsremovalkind.Event, true
	case "Order":
		return analyticsremovalkind.Order, true
	case "OrderMovement":
		return analyticsremovalkind.OrderMovement, true
	}
	return "", false
}

// matched reads the rows the delete m matches.
func matched(ctx context.Context, m entgo.Mutation) ([]row, error) {
	var rows []row
	var err error
	switch mu := m.(type) {
	case *ent.EventMutation:
		err = ent.NewUnscoped(mu.Client()).Event.Query().Where(mu.Predicates()...).Select("id", "workspace_id").Scan(ctx, &rows)
	case *ent.OrderMutation:
		err = ent.NewUnscoped(mu.Client()).Order.Query().Where(mu.Predicates()...).Select("id", "workspace_id").Scan(ctx, &rows)
	case *ent.OrderMovementMutation:
		err = ent.NewUnscoped(mu.Client()).OrderMovement.Query().Where(mu.Predicates()...).Select("id", "workspace_id").Scan(ctx, &rows)
	default:
		err = fmt.Errorf("the %s delete is not one the store loads", m.Type())
	}
	if err != nil {
		return nil, fmt.Errorf("reading the %s rows a delete removes: %w", m.Type(), err)
	}
	return rows, nil
}

// record records a removal of kind for each of rows.
func record(ctx context.Context, m entgo.Mutation, kind analyticsremovalkind.Kind, rows []row) error {
	client, ok := m.(interface{ Client() *ent.Client })
	if !ok {
		return fmt.Errorf("the %s delete has no client to record its removals on", m.Type())
	}
	unscoped := ent.NewUnscoped(client.Client())
	for start := 0; start < len(rows); start += removalChunk {
		chunk := rows[start:min(start+removalChunk, len(rows))]
		creates := make([]*ent.AnalyticsRemovalCreate, len(chunk))
		for i, r := range chunk {
			creates[i] = unscoped.AnalyticsRemoval.Create().SetWorkspaceID(r.WorkspaceID).SetKind(kind).SetSubjectID(r.ID)
		}
		if err := unscoped.AnalyticsRemoval.CreateBulk(creates...).Exec(ctx); err != nil {
			return fmt.Errorf("recording the removals of %s rows: %w", m.Type(), err)
		}
	}
	return nil
}
