package outboundmessagesunchecked

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
)

// MergeIn moves the merged Contact's history to the survivor under both Contact locks (ADR 0128).
func (m *Module) MergeIn(ctx context.Context, s *ent.Scoped, from, to int64) error {
	return s.OutboundMessage().Update().Where(outboundmessage.ContactID(from)).SetContactID(to).Exec(ctx)
}
