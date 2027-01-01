// Package broadcastsunchecked holds the broadcasts writes that only a use case coordinates (ADR 0110).
package broadcastsunchecked

import (
	"context"

	"github.com/getsphericon/sphericon/ent/broadcastrecipient"
	"github.com/getsphericon/sphericon/ent/scoped"
)

// Module moves the owner's rows in a Contact merge.
type Module struct{}

// New builds the unchecked operations.
func New() *Module { return &Module{} }

// MergeIn moves the merged Contact's history to the survivor under both Contact locks (ADR 0128).
func (m *Module) MergeIn(ctx context.Context, s *scoped.Scoped, from, to int64) error {
	// An audience that reached both keeps both deliveries and only one link to the survivor.
	var held []int64
	err := s.BroadcastRecipient().Query().Where(broadcastrecipient.ContactID(to)).Select(broadcastrecipient.FieldBroadcastID).Scan(ctx, &held)
	if err != nil {
		return err
	}
	if len(held) > 0 {
		if err := s.BroadcastRecipient().Update().Where(broadcastrecipient.ContactID(from), broadcastrecipient.BroadcastIDIn(held...)).ClearContactID().Exec(ctx); err != nil {
			return err
		}
	}
	return s.BroadcastRecipient().Update().Where(broadcastrecipient.ContactID(from)).SetContactID(to).Exec(ctx)
}
