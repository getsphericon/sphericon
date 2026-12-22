package connections

import (
	"context"
	"log/slog"
	"maps"
	"slices"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/ent/integration"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// reviewPage is how many Connections a review reads at once, few enough that a row it judges was
// read moments before.
const reviewPage = 100

// ReviewSettings judges the stored settings of every kept Connection, across Workspaces, one at a
// time (ADR 0349): an account of an older version than the manifest writes is rewritten with its
// senders, and one whose settings cannot be used is stopped. Each row has a transaction of its own,
// which changes nothing where the row was edited meanwhile, so a review cut short leaves the rest to
// the next one. A Provider the executor cannot run is left alone, since nothing can be said of its
// rows. It returns ctx's error when cut short; a row that fails is logged and left for the next.
func (m *Module) ReviewSettings(ctx context.Context, u *ent.Unscoped, save SaveSenderSettings) error {
	manifests, err := m.runnableManifests(ctx)
	if err != nil || len(manifests) == 0 {
		return err
	}
	ids := slices.Collect(maps.Keys(manifests))
	for after := int64(0); ; {
		rows, err := u.Connection.Query().
			Where(connection.IDGT(after), connection.ProviderIDIn(ids...), connection.DiscardedAtIsNil()).
			Order(ent.Asc(connection.FieldID)).Limit(reviewPage).
			Select(connection.FieldID, connection.FieldWorkspaceID, connection.FieldProviderID, connection.FieldSettingsVersion,
				connection.FieldAuthorizationEncrypted).
			WithImportStreams().WithTopicSubscriptions().
			WithIntegrations(func(q *ent.IntegrationQuery) {
				q.Where(integration.DiscardedAtIsNil()).Select(senderFields...)
			}).WithProviderState().All(ctx)
		if err != nil || len(rows) == 0 {
			return err
		}
		for _, row := range rows {
			after = row.ID
			err := m.reviewRow(ctx, u.Scoped(row.WorkspaceID), manifests[row.ProviderID], row, save)
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if err != nil {
				slog.ErrorContext(ctx, "cannot review the stored settings of a connection", "connection", row.ID, "err", err)
			}
		}
	}
}

func (m *Module) reviewRow(ctx context.Context, s *ent.Scoped, manifest *v1.ProviderManifest, row *ent.Connection, save SaveSenderSettings) error {
	setup, kind := providercatalog.ManifestSetup(manifest)
	check := candidateSettings{executor: m.executor, cipher: m.cipher, manifest: manifest, setup: setup, kind: kind, trustNewer: true}
	found, issue := check.connection(ctx, row)
	// An executor that did not answer says nothing about the row.
	if issue != "" {
		return nil
	}
	// Most rows of most passes are as they were: they cost no transaction.
	writes, err := found.writes(row)
	if err != nil || !writes {
		return err
	}
	err = m.bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped, _ events.Publisher) error {
		return found.record(ctx, ts, row, setup.Version, m.now(), save)
	})
	// A sender saved or removed meanwhile rolls the whole row back.
	if ent.IsNotFound(err) {
		return nil
	}
	return err
}

// runnableManifests are the manifests of the Providers the selected executor runs.
func (m *Module) runnableManifests(ctx context.Context) (map[providers.ID]*v1.ProviderManifest, error) {
	out := map[providers.ID]*v1.ProviderManifest{}
	if router, ok := m.executor.(interface {
		Observations(ctx context.Context) ([]providerexecutor.Observation, error)
	}); ok {
		observations, err := router.Observations(ctx)
		for _, observed := range observations {
			if observed.Status == "" {
				out[providercatalog.ManifestID(observed.Manifest)] = observed.Manifest
			}
		}
		return out, err
	}
	if m.executor == nil {
		return out, nil
	}
	manifests, err := m.executor.ListProviders(ctx)
	for _, manifest := range manifests {
		out[providercatalog.ManifestID(manifest)] = manifest
	}
	return out, err
}
