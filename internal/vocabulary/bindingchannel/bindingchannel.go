// Package bindingchannel names the Channels a Binding can be on: the ones whose Destination a person
// binds to an Integration by starting a conversation, which today is Telegram alone. It is a leaf,
// so the ent schema types the column with it, and a Channel added to it fails the hand-over of
// Bindings until its `<channel>.bound` System event exists.
package bindingchannel

import "github.com/getsphericon/sphericon/internal/vocabulary/closedset"

// Channel is a Channel a Binding can be on.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md).
type Channel string

const (
	// Telegram is a person's Telegram user, bound to the Workspace's own bot.
	Telegram Channel = "telegram"
)

var order = closedset.Order[Channel]{Telegram: 0}

// Values is every Channel a Binding can be on, as an ent enum column takes them.
func (Channel) Values() []string { return order.Values() }
