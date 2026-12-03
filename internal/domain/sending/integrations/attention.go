package integrations

import (
	"context"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/integration"
	"github.com/getsphericon/sphericon/internal/domain/sending/providerlimit"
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
	integs, err := s.Integration().Query().Where(integration.Enabled(true)).WithProviderState().All(ctx)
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
