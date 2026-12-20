<?php

namespace Sphericon\Generated\Connections\Item\OrderEvents;

use Exception;
use Http\Promise\Promise;
use Microsoft\Kiota\Abstractions\BaseRequestBuilder;
use Microsoft\Kiota\Abstractions\HttpMethod;
use Microsoft\Kiota\Abstractions\RequestAdapter;
use Microsoft\Kiota\Abstractions\RequestInformation;
use Sphericon\Generated\Connections\Item\OrderEvents\Item\WithOrderEventItemRequestBuilder;
use Sphericon\Generated\Models\ProblemDetails;
use Sphericon\Generated\Models\StoreOrderEventHistory;

/**
 * Builds and executes requests for operations under /connections/{connectionId}/order-events
*/
class OrderEventsRequestBuilder extends BaseRequestBuilder 
{
    /**
     * Gets an item from the Sphericon/Generated.connections.item.orderEvents.item collection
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
        parent::__construct($requestAdapter, [], '{+baseurl}/connections/{connectionId}/order-events{?before}');
        if (is_array($pathParametersOrRawUrl)) {
            $this->pathParameters = $pathParametersOrRawUrl;
        } else {
            $this->pathParameters = ['request-raw-url' => $pathParametersOrRawUrl];
        }
    }

    /**
     * Read a page of verified order deliveries for this Connection, newest first.
     * @param OrderEventsRequestBuilderGetRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<StoreOrderEventHistory|null>
     * @throws Exception
    */
    public function get(?OrderEventsRequestBuilderGetRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toGetRequestInformation($requestConfiguration);
        $errorMappings = [
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendAsync($requestInfo, [StoreOrderEventHistory::class, 'createFromDiscriminatorValue'], $errorMappings);
    }

    /**
     * Read a page of verified order deliveries for this Connection, newest first.
     * @param OrderEventsRequestBuilderGetRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toGetRequestInformation(?OrderEventsRequestBuilderGetRequestConfiguration $requestConfiguration = null): RequestInformation {
        $requestInfo = new RequestInformation();
        $requestInfo->urlTemplate = $this->urlTemplate;
        $requestInfo->pathParameters = $this->pathParameters;
        $requestInfo->httpMethod = HttpMethod::GET;
        if ($requestConfiguration !== null) {
            $requestInfo->addHeaders($requestConfiguration->headers);
            if ($requestConfiguration->queryParameters !== null) {
                $requestInfo->setQueryParameters($requestConfiguration->queryParameters);
            }
            $requestInfo->addRequestOptions(...$requestConfiguration->options);
        }
        $requestInfo->tryAddHeader('Accept', "application/json");
        return $requestInfo;
    }

    /**
     * Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
     * @param string $rawUrl The raw URL to use for the request builder.
     * @return OrderEventsRequestBuilder
    */
    public function withUrl(string $rawUrl): OrderEventsRequestBuilder {
        return new OrderEventsRequestBuilder($rawUrl, $this->requestAdapter);
    }

}
