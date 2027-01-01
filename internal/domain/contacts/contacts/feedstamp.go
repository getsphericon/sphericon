package contacts

import (
	"context"

	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/infra/events"
)

// FeedStamp has a Warehouse feed send a Contact again (ADR 0417) when what changed is in rows of its own beside
// the Contact, as its Sources are. The Contact itself is as it was, so neither its updated_at nor its revision,
// which the API and its ETag show, moves (entclient.Revision).
type FeedStamp struct{}

// NewFeedStamp builds the operation.
func NewFeedStamp() *FeedStamp { return &FeedStamp{} }

// In stamps the Contact in the transaction s is bound to, that of the change. It locks the row, so it follows
// contactlock's order.
func (*FeedStamp) In(ctx context.Context, s *scoped.Scoped, contactID int64) error {
	// The hook of the stamp puts the transaction in the place of the value (entclient.WrittenXID).
	return events.Unaudited(s).Contact().Update().Where(contact.ID(contactID)).SetWrittenXid(0).Exec(ctx)
}
