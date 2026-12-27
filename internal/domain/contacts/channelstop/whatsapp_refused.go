package channelstop

import (
	"context"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// stopRefusedWhatsApp records the Channel-wide opt-out of a number Meta refused to send to because
// the person stopped the business's marketing (ADR 0077), as every other stop of the number is
// recorded: the Confirmation goes with it, the Contact gets whatsapp.unsubscribed, and a stop older
// than the number's opt-out state changes nothing (ADR 0154).
func (m *Module) stopRefusedWhatsApp(ctx context.Context, s *ent.Scoped, stop *sendingevents.WhatsAppStopObserved, at time.Time) error {
	return m.recordPhoneStop(ctx, s, phoneStop{Channel: channels.WhatsApp, Phone: stop.Phone, Via: stop.Via, DedupID: stop.DedupID, At: at})
}
