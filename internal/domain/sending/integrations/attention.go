package integrations

import (
	"context"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/integration"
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

// adapterTaking are the email providers whose Integration reads its callbacks with an Inbound
// adapter the member chooses (kindOf); the Test inbox has no callbacks.
var adapterTaking = []providers.Provider{providers.SMTP, providers.SES}

// WithoutInboundAdapter reads the enabled email Integrations of the Workspace that name no Inbound
// adapter, though their provider takes one: no bounce or complaint of their mail comes back (ADR
// 0232).
func (m *Module) WithoutInboundAdapter(ctx context.Context, s *ent.Scoped) ([]*ent.Integration, error) {
	return s.Integration().Query().Where(
		Live(), integration.ChannelEQ(channels.Email), integration.ProviderIn(adapterTaking...), integration.InboundAdapterIsNil(),
	).Order(ent.Asc(integration.FieldID)).All(ctx)
}
