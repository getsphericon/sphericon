package integrations

import (
	"context"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/integration"
	"github.com/getsphericon/sphericon/ent/integrationproviderstate"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/internal/domain/sending/handedover"
	"github.com/getsphericon/sphericon/internal/domain/sending/providerlimit"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// ProviderStanding is an enabled Integration as its provider last reported on it, and whether it
// sent its Provider limit: what of it Needs attention (ADR 0102).
type ProviderStanding struct {
	Integration *ent.Integration
	// Effective is the ceilings it is held to, with the enforcement and the sandbox its provider
	// last reported.
	Effective providerlimit.Effective
	// RefusedAt is when a send found the provider refusing its credentials, nil while none has.
	RefusedAt *time.Time
	// LimitSpent is whether it sent its Provider limit per day over the last 24 hours.
	LimitSpent bool
}

// ProviderStandings reads the standing of every enabled Integration of the Workspace, as its
// provider last reported it, and whether it sent its Provider limit over the last 24 hours at the
// Provider limit's clock.
func (m *Module) ProviderStandings(ctx context.Context, s *ent.Scoped) ([]ProviderStanding, error) {
	integs, err := s.Integration().Query().Where(Live()).WithProviderState().All(ctx)
	if err != nil {
		return nil, err
	}
	usage, err := m.limits.Usage(ctx, s)
	if err != nil {
		return nil, err
	}
	standings := make([]ProviderStanding, 0, len(integs))
	for _, integ := range integs {
		eff := providerlimit.EffectiveOf(integ)
		limit := eff.PerDay.Limit
		standings = append(standings, ProviderStanding{
			Integration: integ, Effective: eff, RefusedAt: providerlimit.Refused(integ),
			LimitSpent: limit != nil && usage[integ.ID] >= *limit,
		})
	}
	return standings, nil
}

// WithoutInboundAdapter reads the enabled email Integrations of the Workspace that name no Inbound
// adapter, though their provider takes one: no bounce or complaint of their mail comes back (ADR
// 0232). The Test inbox has no callbacks.
func (m *Module) WithoutInboundAdapter(ctx context.Context, s *ent.Scoped) ([]*ent.Integration, error) {
	rows, err := s.Integration().Query().Where(
		Live(), integration.ChannelEQ(channels.Email), integration.ProviderEQ(providers.Generic), integration.InboundAdapterIsNil(),
	).Order(ent.Asc(integration.FieldID)).All(ctx)
	if err != nil {
		return nil, err
	}
	takes, err := m.providerCatalog.InboundAdapters(ctx)
	if err != nil {
		return nil, err
	}
	var out []*ent.Integration
	for _, row := range rows {
		provider, err := m.ProviderOf(ctx, s, row)
		if err != nil {
			return nil, err
		}
		if len(takes[provider]) > 0 {
			out = append(out, row)
		}
	}
	return out, nil
}

// SilentIngestHooks reads enabled email Integrations that report deliveries but received no
// notice in the last seven days, despite having sent at least 20 emails from seven days ago
// through 24 hours ago (ADR 0284).
func (m *Module) SilentIngestHooks(ctx context.Context, s *ent.Scoped) ([]*ent.Integration, error) {
	const minimumSends = 20
	now := m.now()
	start := now.Add(-7 * 24 * time.Hour)
	integs, err := s.Integration().Query().Where(
		Live(), integration.ChannelEQ(channels.Email), integration.InboundAdapterNotNil(),
		integration.Not(integration.HasProviderStateWith(integrationproviderstate.LastDeliveryNoticeAtGTE(start))),
	).Order(ent.Asc(integration.FieldID)).All(ctx)
	if err != nil || len(integs) == 0 {
		return nil, err
	}

	ids := lo.Map(integs, func(row *ent.Integration, _ int) int64 { return row.ID })
	var sent []struct {
		IntegrationID int64 `json:"integration_id"`
		Count         int   `json:"count"`
	}
	err = s.OutboundMessage().Query().Where(
		outboundmessage.IntegrationIDIn(ids...),
		outboundmessage.ChannelEQ(channels.Email),
		handedover.Counted(),
		outboundmessage.SentAtGTE(start),
		outboundmessage.SentAtLTE(now.Add(-24*time.Hour)),
	).GroupBy(outboundmessage.FieldIntegrationID).Aggregate(ent.Count()).Scan(ctx, &sent)
	if err != nil {
		return nil, err
	}
	counts := make(map[int64]int, len(sent))
	for _, row := range sent {
		counts[row.IntegrationID] = row.Count
	}
	var silent []*ent.Integration
	for _, row := range integs {
		if counts[row.ID] < minimumSends {
			continue
		}
		reporting, err := m.InboundReporting(row)
		if err != nil {
			return nil, err
		}
		if reporting.Deliveries {
			silent = append(silent, row)
		}
	}
	return silent, nil
}
