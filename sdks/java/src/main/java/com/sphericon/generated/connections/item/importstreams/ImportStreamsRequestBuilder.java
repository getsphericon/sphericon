package com.sphericon.generated.connections.item.importstreams;

import com.microsoft.kiota.BaseRequestBuilder;
import com.microsoft.kiota.RequestAdapter;
import com.sphericon.generated.connections.item.importstreams.item.WithStreamItemRequestBuilder;
import java.util.HashMap;
import java.util.Objects;
/**
 * Builds and executes requests for operations under /connections/{connectionId}/import-streams
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class ImportStreamsRequestBuilder extends BaseRequestBuilder {
    /**
     * Gets an item from the com.sphericon.generated.connections.item.importStreams.item collection
     * @param streamId Stable Import stream identifier declared by the Data source.
     * @return a {@link WithStreamItemRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public WithStreamItemRequestBuilder byStreamId(@jakarta.annotation.Nonnull final String streamId) {
        Objects.requireNonNull(streamId);
        final HashMap<String, Object> urlTplParams = new HashMap<String, Object>(this.pathParameters);
        urlTplParams.put("streamId", streamId);
        return new WithStreamItemRequestBuilder(urlTplParams, requestAdapter);
    }
    /**
     * Instantiates a new {@link ImportStreamsRequestBuilder} and sets the default values.
     * @param pathParameters Path parameters for the request
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public ImportStreamsRequestBuilder(@jakarta.annotation.Nonnull final HashMap<String, Object> pathParameters, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/connections/{connectionId}/import-streams", pathParameters);
    }
    /**
     * Instantiates a new {@link ImportStreamsRequestBuilder} and sets the default values.
     * @param rawUrl The raw URL to use for the request builder.
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public ImportStreamsRequestBuilder(@jakarta.annotation.Nonnull final String rawUrl, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/connections/{connectionId}/import-streams", rawUrl);
    }
}
