package condition

import (
	"context"

	"github.com/getsphericon/sphericon/ent/contact"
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

func (l tagLeaf) compile(context.Context, *compiler) (predicate.Contact, error) {
	return tagRule(l), nil
}

func (l reachLeaf) compile(context.Context, *compiler) (predicate.Contact, error) {
	return present(l.reach(), l.test), nil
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

// telegramReach is a Binding on a Telegram Integration of the Workspace. A Visitor's Binding is no
// Contact's (ADR 0171). Evaluated live; a Binding exists only for a Telegram Integration and goes
// with it, so the existence of one is the test.
func telegramReach() predicate.Contact { return contact.HasBindings() }
