package broadcasts

import (
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/kernel/contenthosts"
)

// hostsOf is every host the Broadcast's messages reach, each once with its uses, then the URLs
// whose host is decided per recipient (ADR 0132): what its content reaches (Content.Hosts), as an
// Automation's send step's is read.
func hostsOf(b *ent.Broadcast) ([]contenthosts.Host, error) {
	content, err := outboundmessages.BroadcastContent(b)
	if err != nil {
		return nil, err
	}
	return contenthosts.List(contenthosts.Of(content.Hosts())), nil
}
