package site

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
)

// A handler's read is entityaccess's finding, worded for a handler; this check leaves it to it.
func read(ctx context.Context, c *ent.Client) (*ent.Broadcast, error) {
	return c.Broadcast.Get(ctx, 1)
}
