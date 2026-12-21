package com.sphericon.generated.visitors;

import com.microsoft.kiota.BaseRequestBuilder;
import com.microsoft.kiota.RequestAdapter;
import com.sphericon.generated.visitors.item.WithVisitorItemRequestBuilder;
import java.util.HashMap;
import java.util.Objects;
/**
 * Builds and executes requests for operations under /visitors
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class VisitorsRequestBuilder extends BaseRequestBuilder {
    /**
     * Gets an item from the com.sphericon.generated.visitors.item collection
     * @param visitorId The anonymous visitor id
     * @return a {@link WithVisitorItemRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public WithVisitorItemRequestBuilder byVisitorId(@jakarta.annotation.Nonnull final String visitorId) {
        Objects.requireNonNull(visitorId);
        final HashMap<String, Object> urlTplParams = new HashMap<String, Object>(this.pathParameters);
        urlTplParams.put("visitorId", visitorId);
        return new WithVisitorItemRequestBuilder(urlTplParams, requestAdapter);
    }
    /**
     * Instantiates a new {@link VisitorsRequestBuilder} and sets the default values.
     * @param pathParameters Path parameters for the request
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public VisitorsRequestBuilder(@jakarta.annotation.Nonnull final HashMap<String, Object> pathParameters, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/visitors", pathParameters);
    }
    /**
     * Instantiates a new {@link VisitorsRequestBuilder} and sets the default values.
     * @param rawUrl The raw URL to use for the request builder.
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public VisitorsRequestBuilder(@jakarta.annotation.Nonnull final String rawUrl, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/visitors", rawUrl);
    }
}
