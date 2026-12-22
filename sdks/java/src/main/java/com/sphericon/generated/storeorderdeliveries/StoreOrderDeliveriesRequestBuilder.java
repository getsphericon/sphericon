package com.sphericon.generated.storeorderdeliveries;

import com.microsoft.kiota.BaseRequestBuilder;
import com.microsoft.kiota.RequestAdapter;
import com.sphericon.generated.storeorderdeliveries.item.WithStoreOrderDeliveryItemRequestBuilder;
import java.util.HashMap;
import java.util.Objects;
/**
 * Builds and executes requests for operations under /store-order-deliveries
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class StoreOrderDeliveriesRequestBuilder extends BaseRequestBuilder {
    /**
     * Gets an item from the com.sphericon.generated.storeOrderDeliveries.item collection
     * @param storeOrderDeliveryId Unique identifier
     * @return a {@link WithStoreOrderDeliveryItemRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public WithStoreOrderDeliveryItemRequestBuilder byStoreOrderDeliveryId(@jakarta.annotation.Nonnull final String storeOrderDeliveryId) {
        Objects.requireNonNull(storeOrderDeliveryId);
        final HashMap<String, Object> urlTplParams = new HashMap<String, Object>(this.pathParameters);
        urlTplParams.put("storeOrderDeliveryId", storeOrderDeliveryId);
        return new WithStoreOrderDeliveryItemRequestBuilder(urlTplParams, requestAdapter);
    }
    /**
     * Instantiates a new {@link StoreOrderDeliveriesRequestBuilder} and sets the default values.
     * @param pathParameters Path parameters for the request
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public StoreOrderDeliveriesRequestBuilder(@jakarta.annotation.Nonnull final HashMap<String, Object> pathParameters, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/store-order-deliveries", pathParameters);
    }
    /**
     * Instantiates a new {@link StoreOrderDeliveriesRequestBuilder} and sets the default values.
     * @param rawUrl The raw URL to use for the request builder.
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public StoreOrderDeliveriesRequestBuilder(@jakarta.annotation.Nonnull final String rawUrl, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/store-order-deliveries", rawUrl);
    }
}
