package outboundmessages

import (
	"github.com/getsphericon/sphericon/internal/vocabulary/messagekind"
	"github.com/getsphericon/sphericon/internal/vocabulary/messagesurface"
)

// SurfaceOf is the Surface that asked for an Outbound message of kind k, as its origin and its
// Events carry it.
func SurfaceOf(k messagekind.Kind) messagesurface.Surface {
	switch k {
	case messagekind.Broadcast:
		return messagesurface.Broadcast
	case messagekind.Automation:
		return messagesurface.Automation
	case messagekind.Transactional:
		return messagesurface.Transactional
	case messagekind.Confirmation:
		return messagesurface.Confirmation
	case messagekind.Preference:
		return messagesurface.Preference
	}
	return ""
}
