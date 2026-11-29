package broadcasts

import (
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/kernel/contenthosts"
)

// messageOf is the Broadcast's content as the host extraction of its Channel reads it: an email's
// body as written, its merge tags unrendered.
func messageOf(b *ent.Broadcast) contenthosts.Message {
	return contenthosts.Message{Channel: b.Channel, HTML: lo.FromPtr(b.Body)}
}

// hostsOf is every host the Broadcast's messages reach, each once with its uses, then the URLs
// whose host is decided per recipient (ADR 0132).
func hostsOf(b *ent.Broadcast) []contenthosts.Host {
	return contenthosts.List(contenthosts.Of(messageOf(b)))
}
