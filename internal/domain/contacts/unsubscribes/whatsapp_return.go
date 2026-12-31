package unsubscribes

import (
	"context"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/unsubscribe"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/kernel/destkey"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

// LiftStart applies a keyword to the Channel stop and, on WhatsApp, to each
// source independently. A later refusal on one source never protects another.
// The returned sources are the WhatsApp Events the caller owes the holder.
func (m *Module) LiftStart(ctx context.Context, s *ent.Scoped, in LiftPhoneInput) (Lift, []sendingsource.Source, error) {
	channel, err := m.LiftPhone(ctx, s, in)
	if err != nil || in.Channel != channels.WhatsApp {
		return channel, nil, err
	}
	var lifted []sendingsource.Source
	if channel.Lifted {
		lifted = append(lifted, sendingsource.Everything())
	}
	rows, err := s.Unsubscribe().Query().Where(
		unsubscribe.ChannelEQ(in.Channel),
		unsubscribe.DestinationIn(destkey.Keys(in.Channel, in.Number)...),
		unsubscribe.SendingSourceNEQ(sendingsource.KindEverything),
	).Order(unsubscribe.BySendingSource(), unsubscribe.ByAutomationID(), unsubscribe.ByTopicID()).All(ctx)
	if err != nil {
		return channel, nil, err
	}
	for _, row := range rows {
		source, err := SourceOf(row)
		if err != nil {
			return channel, nil, err
		}
		deleted, err := m.liftOne(ctx, s, Key{Channel: in.Channel, Destination: in.Number, Source: source}, in.At)
		if err != nil {
			return channel, nil, err
		}
		if deleted {
			lifted = append(lifted, source)
		}
	}
	return channel, lifted, nil
}

// WhatsAppReturn describes the source a keyword, resume or Preference page restored.
type WhatsAppReturn struct {
	Number     string
	Source     sendingsource.Source
	Via        string
	ObservedAt time.Time
	DedupID    string
}

// PublishWhatsAppReturn publishes one Event per lifted source. A keyword can
// lift many sources, each with its own deduplication key.
func (m *Module) PublishWhatsAppReturn(ctx context.Context, s *ent.Scoped, c *ent.Contact, r WhatsAppReturn) error {
	automation, _ := r.Source.AutomationID()
	topic, _ := r.Source.TopicID()
	dedup := r.DedupID
	if dedup != "" {
		dedup += ":" + r.Source.String()
	}
	return m.bus.PublishIn(ctx, s, &contactevents.WhatsAppResubscribed{
		WorkspaceID: s.WorkspaceID(), ContactID: c.ID, Email: lo.FromPtr(c.Email).String(), Phone: r.Number,
		Source: r.Source.Kind(), AutomationID: automation, TopicID: topic, Via: r.Via, DedupID: dedup, ObservedAt: r.ObservedAt,
	})
}
