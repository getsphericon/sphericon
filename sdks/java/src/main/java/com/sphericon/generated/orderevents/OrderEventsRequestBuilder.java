package com.sphericon.generated.orderevents;

import com.microsoft.kiota.BaseRequestBuilder;
import com.microsoft.kiota.RequestAdapter;
import com.sphericon.generated.orderevents.item.WithOrderEventItemRequestBuilder;
import java.util.HashMap;
import java.util.Objects;
/**
 * Builds and executes requests for operations under /order-events
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class OrderEventsRequestBuilder extends BaseRequestBuilder {
    /**
     * Gets an item from the com.sphericon.generated.orderEvents.item collection
     * @param orderEventId The failed order delivery ID.
     * @return a {@link WithOrderEventItemRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public WithOrderEventItemRequestBuilder byOrderEventId(@jakarta.annotation.Nonnull final String orderEventId) {
        Objects.requireNonNull(orderEventId);
        final HashMap<String, Object> urlTplParams = new HashMap<String, Object>(this.pathParameters);
        urlTplParams.put("orderEventId", orderEventId);
        return new WithOrderEventItemRequestBuilder(urlTplParams, requestAdapter);
    }
    /**
     * Instantiates a new {@link OrderEventsRequestBuilder} and sets the default values.
     * @param pathParameters Path parameters for the request
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public OrderEventsRequestBuilder(@jakarta.annotation.Nonnull final HashMap<String, Object> pathParameters, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/order-events", pathParameters);
    }
    /**
     * Instantiates a new {@link OrderEventsRequestBuilder} and sets the default values.
     * @param rawUrl The raw URL to use for the request builder.
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public OrderEventsRequestBuilder(@jakarta.annotation.Nonnull final String rawUrl, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/order-events", rawUrl);
    }
}
