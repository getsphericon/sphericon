<?php

namespace Sphericon\Generated\Visitors;

use Microsoft\Kiota\Abstractions\BaseRequestBuilder;
use Microsoft\Kiota\Abstractions\RequestAdapter;
use Sphericon\Generated\Visitors\Item\WithVisitorItemRequestBuilder;

/**
 * Builds and executes requests for operations under /visitors
*/
class VisitorsRequestBuilder extends BaseRequestBuilder 
{
    /**
     * Gets an item from the Sphericon/Generated.visitors.item collection
     * @param string $visitorId The anonymous visitor id
     * @return WithVisitorItemRequestBuilder
    */
    public function byVisitorId(string $visitorId): WithVisitorItemRequestBuilder {
        $urlTplParams = $this->pathParameters;
        $urlTplParams['visitorId'] = $visitorId;
        return new WithVisitorItemRequestBuilder($urlTplParams, $this->requestAdapter);
    }

    /**
     * Instantiates a new VisitorsRequestBuilder and sets the default values.
     * @param array<string, mixed>|string $pathParametersOrRawUrl Path parameters for the request or a String representing the raw URL.
     * @param RequestAdapter $requestAdapter The request adapter to use to execute the requests.
    */
    public function __construct($pathParametersOrRawUrl, RequestAdapter $requestAdapter) {
        parent::__construct($requestAdapter, [], '{+baseurl}/visitors');
        if (is_array($pathParametersOrRawUrl)) {
            $this->pathParameters = $pathParametersOrRawUrl;
        } else {
            $this->pathParameters = ['request-raw-url' => $pathParametersOrRawUrl];
        }
    }

}
