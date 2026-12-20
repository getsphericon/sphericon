package com.sphericon.generated.connections.item.orderevents.item;

import com.microsoft.kiota.BaseRequestBuilder;
import com.microsoft.kiota.RequestAdapter;
import com.sphericon.generated.connections.item.orderevents.item.retry.RetryRequestBuilder;
import java.util.HashMap;
import java.util.Objects;
/**
 * Builds and executes requests for operations under /connections/{connectionId}/order-events/{orderEventId}
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class WithOrderEventItemRequestBuilder extends BaseRequestBuilder {
    /**
     * The retry property
     * @return a {@link RetryRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public RetryRequestBuilder retry() {
        return new RetryRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * Instantiates a new {@link WithOrderEventItemRequestBuilder} and sets the default values.
     * @param pathParameters Path parameters for the request
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public WithOrderEventItemRequestBuilder(@jakarta.annotation.Nonnull final HashMap<String, Object> pathParameters, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/connections/{connectionId}/order-events/{orderEventId}", pathParameters);
    }
    /**
     * Instantiates a new {@link WithOrderEventItemRequestBuilder} and sets the default values.
     * @param rawUrl The raw URL to use for the request builder.
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public WithOrderEventItemRequestBuilder(@jakarta.annotation.Nonnull final String rawUrl, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/connections/{connectionId}/order-events/{orderEventId}", rawUrl);
    }
}
