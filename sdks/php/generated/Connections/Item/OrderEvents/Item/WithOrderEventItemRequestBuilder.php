<?php

namespace Sphericon\Generated\Connections\Item\OrderEvents\Item;

use Microsoft\Kiota\Abstractions\BaseRequestBuilder;
use Microsoft\Kiota\Abstractions\RequestAdapter;
use Sphericon\Generated\Connections\Item\OrderEvents\Item\Retry\RetryRequestBuilder;

/**
 * Builds and executes requests for operations under /connections/{connectionId}/order-events/{orderEventId}
*/
class WithOrderEventItemRequestBuilder extends BaseRequestBuilder 
{
    /**
     * The retry property
    */
    public function retry(): RetryRequestBuilder {
        return new RetryRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * Instantiates a new WithOrderEventItemRequestBuilder and sets the default values.
     * @param array<string, mixed>|string $pathParametersOrRawUrl Path parameters for the request or a String representing the raw URL.
     * @param RequestAdapter $requestAdapter The request adapter to use to execute the requests.
    */
    public function __construct($pathParametersOrRawUrl, RequestAdapter $requestAdapter) {
        parent::__construct($requestAdapter, [], '{+baseurl}/connections/{connectionId}/order-events/{orderEventId}');
        if (is_array($pathParametersOrRawUrl)) {
            $this->pathParameters = $pathParametersOrRawUrl;
        } else {
            $this->pathParameters = ['request-raw-url' => $pathParametersOrRawUrl];
        }
    }

}
