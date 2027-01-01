package integrations

import (
	"context"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	entconnection "github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/ent/integration"
	"github.com/getsphericon/sphericon/ent/integrationproviderstate"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/handedover"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/domain/sending/providerlimit"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// Attention reads Integration conditions that need a Workspace member's attention.
type Attention struct {
	cipher          *secrets.Cipher
	providerCatalog *providercatalog.Module
	limits          *providerlimit.Module
	now             func() time.Time
}

// NewAttention builds the Integration checks at the Instance clock.
func NewAttention(cipher *secrets.Cipher, catalog *providercatalog.Module, limits *providerlimit.Module, now func() time.Time) *Attention {
	return &Attention{cipher: cipher, providerCatalog: catalog, limits: limits, now: now}
}

// OverProviderLimit reads the Connections of the Workspace that a live Integration sends through and
// that sent their Provider limit per day over the last 24 hours at the Provider limit's clock (ADR
// 0327): one entry per Connection however many Integrations go through it.
func (m *Attention) OverProviderLimit(ctx context.Context, s *scoped.Scoped) ([]*ent.Connection, error) {
	rows, err := s.Connection().Query().
		Where(entconnection.Paused(false), entconnection.DiscardedAtIsNil(), entconnection.HasIntegrationsWith(Live())).
		Order(ent.Asc(entconnection.FieldID)).
		WithProviderState().
		All(ctx)
	if err != nil {
		return nil, err
	}
	usage, err := m.limits.Usage(ctx, s)
	if err != nil {
		return nil, err
	}
	return lo.Filter(rows, func(row *ent.Connection, _ int) bool {
		limit := providerlimit.EffectiveOfConnection(row).PerDay.Limit
		return limit != nil && usage[row.ID] >= *limit
	}), nil
}

// Refused reads the live Integrations of the Workspace that the provider refused on their own (ADR
// 0403), each with its provider state.
func (m *Attention) Refused(ctx context.Context, s *scoped.Scoped) ([]*ent.Integration, error) {
	return s.Integration().Query().Where(
		Live(), integration.HasProviderStateWith(integrationproviderstate.ProviderRefusedAtNotNil()),
	).WithProviderState().Order(ent.Asc(integration.FieldID)).All(ctx)
}

// WithoutInboundAdapter reads the enabled email Integrations of the Workspace that name no Inbound
// adapter, though their provider takes one: no bounce or complaint of their mail comes back (ADR
// 0232). The Test inbox has no callbacks.
func (m *Attention) WithoutInboundAdapter(ctx context.Context, s *scoped.Scoped) ([]*ent.Integration, error) {
	rows, err := s.Integration().Query().Where(
		Live(), integration.ChannelEQ(channels.Email), integration.InboundAdapterIsNil(),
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
		provider, err := providerOf(m.cipher, row)
		if err != nil {
			return nil, err
		}
		if len(takes[provider]) > 0 {
			out = append(out, row)
		}
	}
	return out, nil
}

// NumberlessMessages reads the WhatsApp Integrations that received, in the last seven days, a
// message without the number of a person the app knows by their user id (ADR 0155): the contact
// book of the business portfolio is off.
func (m *Attention) NumberlessMessages(ctx context.Context, s *scoped.Scoped) ([]*ent.Integration, error) {
	since := m.now().Add(-7 * 24 * time.Hour)
	return s.Integration().Query().Where(
		Live(), integration.ChannelEQ(channels.WhatsApp),
		integration.HasProviderStateWith(integrationproviderstate.NumberlessMessageAtGTE(since)),
	).Order(ent.Asc(integration.FieldID)).All(ctx)
}

// SilentIngestHooks reads enabled email Integrations that report deliveries but received no
// notice in the last seven days, despite having sent at least 20 emails from seven days ago
// through 24 hours ago. Such a sender's mail goes out while its bounces are lost, so its rates look
// perfect. The limits are fixed and ours: a day is longer than providers take to report a delivery.
// A source that reports only bounces is not judged, as its silence is good news, and neither is SMS,
// where a delivery report depends on the carrier. The provider is not asked whether the subscription
// exists: the credentials may not have the right, and a confirmed subscription may deliver nothing.
// Nor is a fall against the past looked for: it misses the hook that never worked, the commonest case.
func (m *Attention) SilentIngestHooks(ctx context.Context, s *scoped.Scoped) ([]*ent.Integration, error) {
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
		reporting, err := inboundReporting(m.cipher, row)
		if err != nil {
			return nil, err
		}
		if reporting.Deliveries {
			silent = append(silent, row)
		}
	}
	return silent, nil
}
