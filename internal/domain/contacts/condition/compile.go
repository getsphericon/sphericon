package condition

import (
	"context"

	"github.com/getsphericon/sphericon/ent/predicate"
)

// Each entry of a tree compiles itself (node): a group through its entries, a leaf by the test of its
// kind. The compile of a leaf with a test of some length is declared with that test.

func (g group) compile(ctx context.Context, c *compiler) (predicate.Contact, error) {
	return c.group(ctx, g)
}

func (l channelStateLeaf) compile(context.Context, *compiler) (predicate.Contact, error) {
	return l.contact(), nil
}

func (l engagementTrackingLeaf) compile(context.Context, *compiler) (predicate.Contact, error) {
	return l.contact(), nil
}
