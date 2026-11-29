package broadcasts

import (
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/kernel/contenthosts"
	"github.com/getsphericon/sphericon/internal/kernel/telegramrender"
)

// messageOf is the Broadcast's content as the host extraction of its Channel reads it, its merge
// tags unrendered: an email's body, an SMS's text, a Telegram message's text, image and buttons.
// Each Channel's extraction reads only its own fields, which another Channel leaves unset.
func messageOf(b *ent.Broadcast) contenthosts.Message {
	return contenthosts.Message{
		Channel:  b.Channel,
		HTML:     lo.FromPtr(b.Body),
		Text:     lo.FromPtr(b.Text),
		ImageURL: lo.FromPtr(b.ImageURL),
		Buttons:  lo.Map(b.Buttons, func(button telegramrender.Button, _ int) string { return button.URL }),
	}
}

// hostsOf is every host the Broadcast's messages reach, each once with its uses, then the URLs
// whose host is decided per recipient (ADR 0132).
func hostsOf(b *ent.Broadcast) []contenthosts.Host {
	return contenthosts.List(contenthosts.Of(messageOf(b)))
}
