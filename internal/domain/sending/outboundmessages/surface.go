package outboundmessages

import (
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/internal/vocabulary/messagesurface"
)

// SurfaceOf is the Surface that asked for an Outbound message of kind k, as its origin and its
// Events carry it.
func SurfaceOf(k outboundmessage.Kind) messagesurface.Surface {
	switch k {
	case outboundmessage.KindBroadcast:
		return messagesurface.Broadcast
	case outboundmessage.KindAutomation:
		return messagesurface.Automation
	case outboundmessage.KindTransactional:
		return messagesurface.Transactional
	case outboundmessage.KindConfirmation:
		return messagesurface.Confirmation
	case outboundmessage.KindPreference:
		return messagesurface.Preference
	}
	return ""
}
