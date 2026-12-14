// Package removals owns the Removals of the Export streams (ADR 0246, GLOSSARY "Removal"): the
// record a row deleted for a reason other than an Erasure leaves, so a consumer of the streams
// learns of the removal. It is written by the consumer of `events.removed` and removed by a
// Workspace's erase, never by age (ADR 0215).
//
// Governed by ee/LICENSE, not the AGPL.
package removals

import (
	"context"
	"fmt"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ee/licensekey"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/removal"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
)

// The unique constraint of the Removals table (ADR 0106): one row per removed row of a stream.
var _ = db.Declare(
	db.Fault("removals_workspace_id_stream_row_id", "a row is inserted ON CONFLICT (workspace_id, stream, row_id), the removed row's own key"),
)

// StreamEvents is the stream a removed Event belonged to, as a Removal names it.
const StreamEvents = "events"

// chunk bounds the Removals one statement inserts, well below the driver's bind-parameter limit.
const chunk = 1000

// Module is the Removals stream's store: the consumer that adds Removals. No Removal is deleted by
// age (ADR 0215).
type Module struct {
	client *ent.Unscoped
	lic    *licensekey.License
}

// New builds the module over the raw client (an envelope carries only a Workspace id, ADR 0017)
// and the license whose `export` feature switches it on.
func New(client *ent.Unscoped, lic *licensekey.License) *Module {
	return &Module{client: client, lic: lic}
}

// Record adds the Removals an events.removed event carries to the Removals stream, one per Event,
// each once: the unique key over the Workspace, the stream and the row id makes a redelivered
// event write nothing more. It is a raw-client entry like the Erasures' (an envelope carries only
// a Workspace id, ADR 0017), run by the stream's consumer of the domain events (ADR 0101).
// Unlicensed, it consumes and discards: an Instance without the `export` feature stores nothing.
func (m *Module) Record(ctx context.Context, env events.Envelope) error {
	if !m.lic.Has(licensekey.FeatureExport) {
		return nil
	}
	ev, err := events.Decode(env)
	if err != nil {
		return err
	}
	removed, ok := ev.(*events.EventsRemoved)
	if !ok {
		return nil
	}
	s := m.client.Scoped(env.WorkspaceID)
	for _, ids := range lo.Chunk(removed.EventIDs, chunk) {
		creates := lo.Map(ids, func(id int64, _ int) *ent.RemovalScopedCreate {
			return s.Removal().Create().SetStream(StreamEvents).SetRowID(id).SetRemovedAt(env.OccurredAt)
		})
		if err := s.Removal().CreateBulk(creates...).
			OnConflictColumns(removal.FieldWorkspaceID, removal.FieldStream, removal.FieldRowID).
			Ignore().
			Exec(ctx); err != nil {
			return fmt.Errorf("record the removed events of %q: %w", env.ID, err)
		}
	}
	return nil
}
