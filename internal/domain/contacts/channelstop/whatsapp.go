package channelstop

import (
	"context"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// stopWhatsApp records the Channel-wide opt-out of an observed WhatsApp stop: a STOP, the opt-out
// button, or Meta refusing to send because the person stopped the business's marketing (ADR 0077).
// It is recorded as every other stop of the number is: the Confirmation goes with it, the Contact
// gets whatsapp.unsubscribed, and a stop older than the number's opt-out state changes nothing
// (ADR 0154).
func (m *Module) stopWhatsApp(ctx context.Context, s *ent.Scoped, stop *sendingevents.WhatsAppStopObserved, at time.Time) error {
	return m.recordPhoneStop(ctx, s, phoneStop{Channel: channels.WhatsApp, Phone: stop.Phone, Via: stop.Via, DedupID: stop.DedupID, At: at})
}
