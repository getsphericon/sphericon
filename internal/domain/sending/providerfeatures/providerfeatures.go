// Package providerfeatures classifies operations offered by installed adapters.
package providerfeatures

import v1 "github.com/getsphericon/integrations/gen/integration/v1"

// ReconciledOrderStreams reports the Order streams linked to live deliveries.
func ReconciledOrderStreams(source *v1.DataSourceDefinition) []*v1.ImportStream {
	var streams []*v1.ImportStream
	for _, stream := range source.GetImportStreams() {
		if stream.GetReader() == v1.ImportReader_IMPORT_READER_ORDERS && stream.GetLiveTopicId() != "" {
			streams = append(streams, stream)
		}
	}
	return streams
}
