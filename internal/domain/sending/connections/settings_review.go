package connections

import (
	"context"
	"maps"
	"slices"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// reviewPage is how many Connections a review reads at once, few enough that a row it judges was
// read moments before.
const reviewPage = 100

// SettingsTargets are what a review of the stored settings judges them against, by the Providers the
// selected executor runs. A Provider it cannot run is left out, since nothing can be said of its rows.
func (m *Module) SettingsTargets(ctx context.Context) map[providers.ID]SettingsTarget {
	return lo.MapValues(m.runnableManifests(ctx), func(manifest *v1.ProviderManifest, _ providers.ID) SettingsTarget {
		target := manifestTarget(manifest)
		target.trustNewer = true
		return target
	})
}

// SettingsPage reads the next kept Connections after the id, across Workspaces, of the Providers a
// review has targets for (integrations.Module.ReviewSettings).
func (*Module) SettingsPage(ctx context.Context, u *scoped.Unscoped, targets map[providers.ID]SettingsTarget, after int64) ([]*ent.Connection, error) {
	return u.Connection.Query().
		Where(connection.IDGT(after), connection.ProviderIDIn(slices.Collect(maps.Keys(targets))...), connection.DiscardedAtIsNil()).
		Order(ent.Asc(connection.FieldID)).Limit(reviewPage).
		WithProviderState().Select(judgedFields...).All(ctx)
}

// runnableManifests are the manifests of the Providers the selected executor runs.
func (m *Module) runnableManifests(ctx context.Context) map[providers.ID]*v1.ProviderManifest {
	out := map[providers.ID]*v1.ProviderManifest{}
	for _, observed := range m.executor.Observations(ctx) {
		if observed.Status == "" {
			out[providercatalog.ManifestID(observed.Manifest)] = observed.Manifest
		}
	}
	return out
}
