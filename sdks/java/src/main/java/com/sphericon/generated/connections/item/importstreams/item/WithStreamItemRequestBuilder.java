package com.sphericon.generated.connections.item.importstreams.item;

import com.microsoft.kiota.BaseRequestBuilder;
import com.microsoft.kiota.RequestAdapter;
import com.sphericon.generated.connections.item.importstreams.item.importescaped.ImportRequestBuilder;
import com.sphericon.generated.connections.item.importstreams.item.syncruns.SyncRunsRequestBuilder;
import java.util.HashMap;
import java.util.Objects;
/**
 * Builds and executes requests for operations under /connections/{connectionId}/import-streams/{streamId}
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class WithStreamItemRequestBuilder extends BaseRequestBuilder {
    /**
     * The import property
     * @return a {@link ImportRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public ImportRequestBuilder importEscaped() {
        return new ImportRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * The syncRuns property
     * @return a {@link SyncRunsRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public SyncRunsRequestBuilder syncRuns() {
        return new SyncRunsRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * Instantiates a new {@link WithStreamItemRequestBuilder} and sets the default values.
     * @param pathParameters Path parameters for the request
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public WithStreamItemRequestBuilder(@jakarta.annotation.Nonnull final HashMap<String, Object> pathParameters, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/connections/{connectionId}/import-streams/{streamId}", pathParameters);
    }
    /**
     * Instantiates a new {@link WithStreamItemRequestBuilder} and sets the default values.
     * @param rawUrl The raw URL to use for the request builder.
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public WithStreamItemRequestBuilder(@jakarta.annotation.Nonnull final String rawUrl, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/connections/{connectionId}/import-streams/{streamId}", rawUrl);
    }
}
