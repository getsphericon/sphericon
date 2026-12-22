// Package providerfeatures classifies operations offered by installed adapters.
package providerfeatures

import (
	"slices"
	"time"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"
)

const (
	// reconciliationFloor is the shortest time between two reconciliations of a stream, whatever its
	// manifest asks for: each one costs the service requests, and a lost webhook waits no longer for
	// it than this.
	reconciliationFloor = 5 * time.Minute
	// reconciliationDefault is that time for a stream whose manifest declares none.
	reconciliationDefault = time.Hour
)

// ReconciledStreams reports the streams whose changes the app reads again on a schedule (ADR 0350):
// those whose adapter can read the changes of a period.
func ReconciledStreams(source *v1.DataSourceDefinition) []*v1.ImportStream {
	var streams []*v1.ImportStream
	for _, stream := range source.GetImportStreams() {
		if stream.GetReadsChanges() {
			streams = append(streams, stream)
		}
	}
	return streams
}

// OffersStream says whether the source still declares the stream and, unless syncMode is blank,
// still reads it in that mode.
func OffersStream(source *v1.DataSourceDefinition, id, syncMode string) bool {
	return slices.ContainsFunc(source.GetImportStreams(), func(stream *v1.ImportStream) bool {
		return stream.GetId() == id && (syncMode == "" || OffersSyncMode(stream, syncMode))
	})
}

// OffersSyncMode says whether the stream declares the sync mode.
func OffersSyncMode(stream *v1.ImportStream, syncMode string) bool {
	return slices.Contains(stream.GetSyncModes(), syncMode)
}

// ReconciliationInterval is how long after a reconciliation of a reconciled stream the next one is
// due: its manifest's interval, held above the floor.
func ReconciliationInterval(stream *v1.ImportStream) time.Duration {
	if stream.GetReconcileInterval() == nil {
		return reconciliationDefault
	}
	return max(stream.GetReconcileInterval().AsDuration(), reconciliationFloor)
}
