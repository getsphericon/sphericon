package channelstop

import (
	"context"
	"fmt"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/consentstamps"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactlock"
	"github.com/getsphericon/sphericon/internal/domain/contacts/stateless/consentorder"
	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/kernel/phone"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

// stopWhatsApp records the Channel-wide opt-out of an observed WhatsApp stop: a STOP, the opt-out
// button, or Meta refusing to send because the person stopped the business's marketing (ADR 0077).
// It is recorded as every other stop of the number is: the Confirmation goes with it, the Contact
// gets whatsapp.unsubscribed, and a stop older than the number's opt-out state changes nothing
// (ADR 0154).
func (m *Module) stopWhatsApp(ctx context.Context, s *scoped.Scoped, stop *sendingevents.WhatsAppStopObserved, at time.Time) error {
	return m.recordPhoneStop(ctx, s, phoneStop{Channel: channels.WhatsApp, Phone: stop.Phone, Via: stop.Via, DedupID: stop.DedupID, At: at})
}

// resumeWhatsApp lifts the number's opt-out: the person resumed marketing in WhatsApp's own control.
// It is read as a START is, in the order it occurred (ADR 0154), but records no Confirmation: the
// control says nothing of consent (ADR 0077). A lifted opt-out of a Contact's number is its
// whatsapp.resubscribed.
func (m *Module) resumeWhatsApp(ctx context.Context, s *scoped.Scoped, resume *sendingevents.WhatsAppResumeObserved, at time.Time) error {
	if phone.IsHash(resume.Phone) {
		_, err := m.unsubs.LiftPhone(ctx, s, unsubscribes.LiftPhoneInput{Channel: channels.WhatsApp, Number: resume.Phone, At: consentorder.At(at)})
		return err
	}
	number, err := unsubscribes.PhoneNumber(resume.Phone)
	if err != nil {
		return err
	}
	lift, err := m.unsubs.LiftPhone(ctx, s, unsubscribes.LiftPhoneInput{Channel: channels.WhatsApp, Number: number, At: consentorder.At(at)})
	if err != nil {
		return err
	}
	if !lift.Admitted {
		return m.superseded.Publish(ctx, s, consentstamps.Everything(channels.WhatsApp, number), contactevents.ConsentSuperseded{
			Observation: events.ObservationStart, DedupID: resume.DedupID, ObservedAt: at,
		})
	}
	if !lift.Lifted {
		return nil
	}
	c, err := contactlock.New().Reference(ctx, s, contact.Phone(number))
	if ent.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("find the number's contact: %w", err)
	}
	return m.unsubs.PublishWhatsAppReturn(ctx, s, c, unsubscribes.WhatsAppReturn{
		Number: number, Source: sendingsource.Everything(),
		Via: events.UnsubscribedByButton, ObservedAt: at, DedupID: resume.DedupID,
	})
}
