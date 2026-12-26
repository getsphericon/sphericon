package channelstop

import (
	"context"
	"fmt"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/confirmations"
	"github.com/getsphericon/sphericon/internal/domain/contacts/stateless/consentorder"
	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

// stopRefusedWhatsApp records the Channel-wide opt-out of a number Meta refused to send to because
// the person stopped the business's marketing (ADR 0077), and, like every opt-out of everything,
// deletes the number's Confirmation. A stop older than the number's opt-out state changes nothing
// (ADR 0154).
func (m *Module) stopRefusedWhatsApp(ctx context.Context, s *ent.Scoped, stop *sendingevents.WhatsAppStopObserved, at time.Time) error {
	via, err := viaOf(stop.Via)
	if err != nil {
		return err
	}
	occurred := consentorder.At(at)
	change, err := m.unsubs.Add(ctx, s, unsubscribes.OptOut{
		Channel: channels.WhatsApp, Destination: stop.Phone, Source: sendingsource.Everything(), Via: via, At: occurred,
	})
	if err != nil || change.ID == 0 {
		return err
	}
	if err := m.confirmations.Withdraw(ctx, s, confirmations.WithdrawInput{Channel: channels.WhatsApp, Destination: stop.Phone, At: occurred}); err != nil {
		return fmt.Errorf("drop confirmation: %w", err)
	}
	return nil
}
