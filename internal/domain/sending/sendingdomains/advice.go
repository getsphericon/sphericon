package sendingdomains

import (
	"context"
	"slices"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/handedover"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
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
func (m *Module) GetDetail(ctx context.Context, s *scoped.Scoped, id int64) (Detail, error) {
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
func (m *Module) recommendSeparateMarketingDomain(ctx context.Context, s *scoped.Scoped, domain string) (bool, error) {
	now := m.now()
	var counts []struct {
		Kind  messagekind.Kind `json:"kind"`
		Count int              `json:"count"`
	}
	err := s.OutboundMessage().Query().
		Where(outboundmessage.SendingDomainEQ(domain), outboundmessage.ChannelEQ(channels.Email),
			handedover.Counted(),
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
		if slices.Contains(handedover.MarketingKinds(), row.Kind) {
			marketing = true
		}
		// Confirmation and Preference emails add to total volume and establish neither stream.
		if row.Kind == messagekind.Transactional {
			transactional = true
		}
	}
	return total > mailstreamAdviceThreshold && marketing && transactional, nil
}
