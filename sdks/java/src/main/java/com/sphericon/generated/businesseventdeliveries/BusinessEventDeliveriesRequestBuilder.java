package com.sphericon.generated.businesseventdeliveries;

import com.microsoft.kiota.BaseRequestBuilder;
import com.microsoft.kiota.RequestAdapter;
import com.sphericon.generated.businesseventdeliveries.item.WithBusinessEventDeliveryItemRequestBuilder;
import java.util.HashMap;
import java.util.Objects;
/**
 * Builds and executes requests for operations under /business-event-deliveries
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class BusinessEventDeliveriesRequestBuilder extends BaseRequestBuilder {
    /**
     * Gets an item from the com.sphericon.generated.businessEventDeliveries.item collection
     * @param businessEventDeliveryId Unique identifier
     * @return a {@link WithBusinessEventDeliveryItemRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public WithBusinessEventDeliveryItemRequestBuilder byBusinessEventDeliveryId(@jakarta.annotation.Nonnull final String businessEventDeliveryId) {
        Objects.requireNonNull(businessEventDeliveryId);
        final HashMap<String, Object> urlTplParams = new HashMap<String, Object>(this.pathParameters);
        urlTplParams.put("businessEventDeliveryId", businessEventDeliveryId);
        return new WithBusinessEventDeliveryItemRequestBuilder(urlTplParams, requestAdapter);
    }
    /**
     * Instantiates a new {@link BusinessEventDeliveriesRequestBuilder} and sets the default values.
     * @param pathParameters Path parameters for the request
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public BusinessEventDeliveriesRequestBuilder(@jakarta.annotation.Nonnull final HashMap<String, Object> pathParameters, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/business-event-deliveries", pathParameters);
    }
    /**
     * Instantiates a new {@link BusinessEventDeliveriesRequestBuilder} and sets the default values.
     * @param rawUrl The raw URL to use for the request builder.
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public BusinessEventDeliveriesRequestBuilder(@jakarta.annotation.Nonnull final String rawUrl, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/business-event-deliveries", rawUrl);
    }
}
