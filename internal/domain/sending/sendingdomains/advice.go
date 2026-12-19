package sendingdomains

import (
	"context"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/deliverystate"
	"github.com/getsphericon/sphericon/internal/vocabulary/messagekind"
)

const (
	mailstreamAdviceWindow    = 30 * 24 * time.Hour
	mailstreamAdviceThreshold = 50_000
)

// Detail is a Sending domain with its recommendation based on recent email traffic (ADR 0280).
type Detail struct {
	View

	RecommendSeparateMarketingDomain bool
}

// GetDetail reads a Sending domain with its separate marketing domain recommendation.
func (m *Module) GetDetail(ctx context.Context, s *ent.Scoped, id int64) (Detail, error) {
	view, err := m.Get(ctx, s, id)
	if err != nil {
		return Detail{}, err
	}
	recommend, err := m.recommendSeparateMarketingDomain(ctx, s, view.Domain.Domain)
	if err != nil {
		return Detail{}, err
	}
	return Detail{View: view, RecommendSeparateMarketingDomain: recommend}, nil
}

// One Outbound message records each send. Delivery notices only update its delivery history.
func (m *Module) recommendSeparateMarketingDomain(ctx context.Context, s *ent.Scoped, domain string) (bool, error) {
	now := m.now()
	var counts []struct {
		Kind  messagekind.Kind `json:"kind"`
		Count int              `json:"count"`
	}
	err := s.OutboundMessage().Query().
		Where(outboundmessage.SendingDomainEQ(domain), outboundmessage.ChannelEQ(channels.Email),
			outboundmessage.DeliveryStateEQ(deliverystate.Sent), outboundmessage.Captured(false),
			outboundmessage.SentAtGTE(now.Add(-mailstreamAdviceWindow)), outboundmessage.SentAtLTE(now)).
		GroupBy(outboundmessage.FieldKind).
		Aggregate(ent.Count()).
		Scan(ctx, &counts)
	if err != nil {
		return false, err
	}

	var total int
	var marketing, transactional bool
	for _, row := range counts {
		total += row.Count
		switch row.Kind {
		case messagekind.Broadcast, messagekind.Automation:
			marketing = true
		case messagekind.Transactional:
			transactional = true
		case messagekind.Confirmation, messagekind.Preference:
			// Confirmation and Preference emails add to total volume and establish neither stream.
		}
	}
	return total > mailstreamAdviceThreshold && marketing && transactional, nil
}
