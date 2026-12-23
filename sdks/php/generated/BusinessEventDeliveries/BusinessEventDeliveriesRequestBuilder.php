<?php

namespace Sphericon\Generated\BusinessEventDeliveries;

use Microsoft\Kiota\Abstractions\BaseRequestBuilder;
use Microsoft\Kiota\Abstractions\RequestAdapter;
use Sphericon\Generated\BusinessEventDeliveries\Item\WithBusinessEventDeliveryItemRequestBuilder;

/**
 * Builds and executes requests for operations under /business-event-deliveries
*/
class BusinessEventDeliveriesRequestBuilder extends BaseRequestBuilder 
{
    /**
     * Gets an item from the Sphericon/Generated.businessEventDeliveries.item collection
     * @param string $businessEventDeliveryId Unique identifier
     * @return WithBusinessEventDeliveryItemRequestBuilder
    */
    public function byBusinessEventDeliveryId(string $businessEventDeliveryId): WithBusinessEventDeliveryItemRequestBuilder {
        $urlTplParams = $this->pathParameters;
        $urlTplParams['businessEventDeliveryId'] = $businessEventDeliveryId;
        return new WithBusinessEventDeliveryItemRequestBuilder($urlTplParams, $this->requestAdapter);
    }

    /**
     * Instantiates a new BusinessEventDeliveriesRequestBuilder and sets the default values.
     * @param array<string, mixed>|string $pathParametersOrRawUrl Path parameters for the request or a String representing the raw URL.
     * @param RequestAdapter $requestAdapter The request adapter to use to execute the requests.
    */
    public function __construct($pathParametersOrRawUrl, RequestAdapter $requestAdapter) {
        parent::__construct($requestAdapter, [], '{+baseurl}/business-event-deliveries');
        if (is_array($pathParametersOrRawUrl)) {
            $this->pathParameters = $pathParametersOrRawUrl;
        } else {
            $this->pathParameters = ['request-raw-url' => $pathParametersOrRawUrl];
        }
    }

}
