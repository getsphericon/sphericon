<?php

namespace Sphericon\Generated\StoreOrderDeliveries;

use Microsoft\Kiota\Abstractions\BaseRequestBuilder;
use Microsoft\Kiota\Abstractions\RequestAdapter;
use Sphericon\Generated\StoreOrderDeliveries\Item\WithStoreOrderDeliveryItemRequestBuilder;

/**
 * Builds and executes requests for operations under /store-order-deliveries
*/
class StoreOrderDeliveriesRequestBuilder extends BaseRequestBuilder 
{
    /**
     * Gets an item from the Sphericon/Generated.storeOrderDeliveries.item collection
     * @param string $storeOrderDeliveryId Unique identifier
     * @return WithStoreOrderDeliveryItemRequestBuilder
    */
    public function byStoreOrderDeliveryId(string $storeOrderDeliveryId): WithStoreOrderDeliveryItemRequestBuilder {
        $urlTplParams = $this->pathParameters;
        $urlTplParams['storeOrderDeliveryId'] = $storeOrderDeliveryId;
        return new WithStoreOrderDeliveryItemRequestBuilder($urlTplParams, $this->requestAdapter);
    }

    /**
     * Instantiates a new StoreOrderDeliveriesRequestBuilder and sets the default values.
     * @param array<string, mixed>|string $pathParametersOrRawUrl Path parameters for the request or a String representing the raw URL.
     * @param RequestAdapter $requestAdapter The request adapter to use to execute the requests.
    */
    public function __construct($pathParametersOrRawUrl, RequestAdapter $requestAdapter) {
        parent::__construct($requestAdapter, [], '{+baseurl}/store-order-deliveries');
        if (is_array($pathParametersOrRawUrl)) {
            $this->pathParameters = $pathParametersOrRawUrl;
        } else {
            $this->pathParameters = ['request-raw-url' => $pathParametersOrRawUrl];
        }
    }

}
