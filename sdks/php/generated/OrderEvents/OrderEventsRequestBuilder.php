<?php

namespace Sphericon\Generated\OrderEvents;

use Microsoft\Kiota\Abstractions\BaseRequestBuilder;
use Microsoft\Kiota\Abstractions\RequestAdapter;
use Sphericon\Generated\OrderEvents\Item\WithOrderEventItemRequestBuilder;

/**
 * Builds and executes requests for operations under /order-events
*/
class OrderEventsRequestBuilder extends BaseRequestBuilder 
{
    /**
     * Gets an item from the Sphericon/Generated.orderEvents.item collection
     * @param string $orderEventId The failed order delivery ID.
     * @return WithOrderEventItemRequestBuilder
    */
    public function byOrderEventId(string $orderEventId): WithOrderEventItemRequestBuilder {
        $urlTplParams = $this->pathParameters;
        $urlTplParams['orderEventId'] = $orderEventId;
        return new WithOrderEventItemRequestBuilder($urlTplParams, $this->requestAdapter);
    }

    /**
     * Instantiates a new OrderEventsRequestBuilder and sets the default values.
     * @param array<string, mixed>|string $pathParametersOrRawUrl Path parameters for the request or a String representing the raw URL.
     * @param RequestAdapter $requestAdapter The request adapter to use to execute the requests.
    */
    public function __construct($pathParametersOrRawUrl, RequestAdapter $requestAdapter) {
        parent::__construct($requestAdapter, [], '{+baseurl}/order-events');
        if (is_array($pathParametersOrRawUrl)) {
            $this->pathParameters = $pathParametersOrRawUrl;
        } else {
            $this->pathParameters = ['request-raw-url' => $pathParametersOrRawUrl];
        }
    }

}
