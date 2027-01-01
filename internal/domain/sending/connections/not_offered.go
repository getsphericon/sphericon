package connections

import (
	"context"
	"errors"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/ent/connectionimportstream"
	"github.com/getsphericon/sphericon/ent/connectiontopicsubscription"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/domain/sending/providerfeatures"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/customerimportmode"
	"github.com/getsphericon/sphericon/internal/vocabulary/importstream"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// A topic or an Import stream the adapter no longer offers stops alone (ADR 0349). Nothing of it is
// stored: each replica judges the Connection's rows against the manifest it runs when it reads them,
// so replicas of two releases never write over each other's judgment, and what an adapter offers
// again goes on from what the rows kept.

var (
	errStreamNotOffered = validation.Conflict("connections: the service no longer offers the stream", i18n.ErrorsStreamImportNotOffered)
	errTopicNotOffered  = validation.Conflict("connections: the service no longer offers the topic", i18n.ErrorsSubscriptionTopicNotOffered)
)

// NotOffered is a stream or a subscription of a Connection that the adapter no longer offers: one
// of StreamID and TopicID is set, and Name is the one the manifest last gave it.
type NotOffered struct {
	Connection *ent.Connection
	StreamID   string
	TopicID    string
	Name       string
}

// NotOffered lists, for the Workspace's kept Connections that are not paused, the streams they have
// configured or run and the topics they want that their adapter no longer offers.
func (m *Module) NotOffered(ctx context.Context, s *scoped.Scoped) ([]NotOffered, error) {
	return m.notOfferedAmong(ctx, s, connection.Paused(false),
		connection.Or(connection.HasImportStreams(), connection.HasTopicSubscriptions()))
}

// notOfferedAmong is what NotOffered says of the kept Connections that match where.
func (m *Module) notOfferedAmong(ctx context.Context, s *scoped.Scoped, where ...predicate.Connection) ([]NotOffered, error) {
	rows, err := s.Connection().Query().
		Where(append(where, connection.DiscardedAtIsNil())...).
		Order(ent.Asc(connection.FieldID)).
		WithImportStreams(func(q *ent.ConnectionImportStreamQuery) { q.Order(ent.Asc(connectionimportstream.FieldStreamID)) }).
		WithTopicSubscriptions(func(q *ent.ConnectionTopicSubscriptionQuery) {
			q.Order(ent.Asc(connectiontopicsubscription.FieldTopicID))
		}).
		All(ctx)
	if err != nil {
		return nil, err
	}
	var found []NotOffered
	for _, row := range rows {
		source, judged, err := m.declaredSource(ctx, row.ProviderID)
		if err != nil {
			return nil, err
		}
		if !judged {
			continue
		}
		for _, stream := range row.Edges.ImportStreams {
			if streamUsed(stream) && !providerfeatures.OffersStream(source, stream.StreamID, stream.Settings.SyncMode) {
				found = append(found, NotOffered{Connection: row, StreamID: stream.StreamID, Name: stream.DisplayName})
			}
		}
		for _, topic := range row.Edges.TopicSubscriptions {
			if topic.DesiredActive && providercatalog.RequireTopic(source, topic.TopicID) != nil {
				found = append(found, NotOffered{Connection: row, TopicID: topic.TopicID, Name: topic.DisplayName})
			}
		}
	}
	return found, nil
}

// declaredSource is what the Provider's manifest declares of a Data source. judged is false of a
// Provider the catalog does not list, about which nothing can be said.
func (m *Module) declaredSource(ctx context.Context, provider providers.ID) (source *v1.DataSourceDefinition, judged bool, err error) {
	source, err = m.catalog.DataSource(ctx, provider)
	if errors.Is(err, providercatalog.ErrSetupUnsupported) {
		return nil, false, nil
	}
	return source, err == nil, err
}

// streamUsed says whether the Connection uses the stream: it is reconciled, has a run, or is
// configured to read something.
func streamUsed(row *ent.ConnectionImportStream) bool {
	ran := row.ImportState != importstream.Idle
	configured := row.Settings.SyncMode != "" && row.Settings.Mode != customerimportmode.Disabled
	return row.Reconciliation != nil || ran || configured
}

// streamOffered is the judgment of one kept stream of row: false for one its adapter no longer
// declares at all, or, with a sync mode, no longer offers in it. A stream nothing is kept of is not
// judged.
func (m *Module) streamOffered(ctx context.Context, s *scoped.Scoped, row *ent.Connection, streamID string, withSyncMode bool) (bool, error) {
	kept, err := streamRow(ctx, s, row.ID, streamID)
	if err != nil || kept == nil {
		return err == nil, err
	}
	source, judged, err := m.declaredSource(ctx, row.ProviderID)
	if err != nil || !judged {
		return err == nil, err
	}
	mode := ""
	if withSyncMode {
		mode = kept.Settings.SyncMode
	}
	return providerfeatures.OffersStream(source, streamID, mode), nil
}

// requireDeclaredStream refuses a kept stream its adapter no longer declares. It reads only the
// manifest, so that the refusal says why also where the account could not be opened for it.
func (m *Module) requireDeclaredStream(ctx context.Context, s *scoped.Scoped, id int64, streamID string) error {
	row, err := m.readImportConnection(ctx, s, id)
	if err != nil {
		return err
	}
	offered, err := m.streamOffered(ctx, s, row, streamID, false)
	if err == nil && !offered {
		return errStreamNotOffered
	}
	return err
}
