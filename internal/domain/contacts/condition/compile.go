package condition

import (
	"context"

	"github.com/getsphericon/sphericon/ent/predicate"
)

// Each entry of a tree compiles itself (node): a group through its entries, a leaf by the test the
// compiler holds for its kind.

func (g group) compile(ctx context.Context, c *compiler) (predicate.Contact, error) {
	return c.group(ctx, g)
}

func (l attributeLeaf) compile(_ context.Context, c *compiler) (predicate.Contact, error) {
	return c.attribute(l)
}

func (l birthdayLeaf) compile(_ context.Context, c *compiler) (predicate.Contact, error) {
	return c.birthday(l)
}

func (l tagLeaf) compile(_ context.Context, c *compiler) (predicate.Contact, error) {
	return c.tagRule(l), nil
}

func (l channelStateLeaf) compile(context.Context, *compiler) (predicate.Contact, error) {
	return l.contact(), nil
}

func (l engagementTrackingLeaf) compile(context.Context, *compiler) (predicate.Contact, error) {
	return l.contact(), nil
}

func (l customFieldLeaf) compile(ctx context.Context, c *compiler) (predicate.Contact, error) {
	return c.custom(ctx, l)
}

func (l eventCountLeaf) compile(ctx context.Context, c *compiler) (predicate.Contact, error) {
	return c.event(ctx, l)
}

func (l propertyLeaf) compile(_ context.Context, c *compiler) (predicate.Contact, error) {
	return c.property(l)
}

func (l stepMessageLeaf) compile(_ context.Context, c *compiler) (predicate.Contact, error) {
	return c.stepMessage(l), nil
}
