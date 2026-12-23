<?php

namespace Sphericon\Generated\BusinessEventDeliveries\Item;

use Exception;
use Http\Promise\Promise;
use Microsoft\Kiota\Abstractions\BaseRequestBuilder;
use Microsoft\Kiota\Abstractions\HttpMethod;
use Microsoft\Kiota\Abstractions\RequestAdapter;
use Microsoft\Kiota\Abstractions\RequestInformation;
use Sphericon\Generated\BusinessEventDeliveries\Item\Retry\RetryRequestBuilder;
use Sphericon\Generated\Models\BusinessEventDeliveryResource;
use Sphericon\Generated\Models\ProblemDetails;

/**
 * Builds and executes requests for operations under /business-event-deliveries/{businessEventDeliveryId}
*/
class WithBusinessEventDeliveryItemRequestBuilder extends BaseRequestBuilder 
{
    /**
     * The retry property
    */
    public function retry(): RetryRequestBuilder {
        return new RetryRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * Instantiates a new WithBusinessEventDeliveryItemRequestBuilder and sets the default values.
     * @param array<string, mixed>|string $pathParametersOrRawUrl Path parameters for the request or a String representing the raw URL.
     * @param RequestAdapter $requestAdapter The request adapter to use to execute the requests.
    */
    public function __construct($pathParametersOrRawUrl, RequestAdapter $requestAdapter) {
        parent::__construct($requestAdapter, [], '{+baseurl}/business-event-deliveries/{businessEventDeliveryId}');
        if (is_array($pathParametersOrRawUrl)) {
            $this->pathParameters = $pathParametersOrRawUrl;
        } else {
            $this->pathParameters = ['request-raw-url' => $pathParametersOrRawUrl];
        }
    }

    /**
     * Read one Business event delivery with its operations in the order received.
     * @param WithBusinessEventDeliveryItemRequestBuilderGetRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<BusinessEventDeliveryResource|null>
     * @throws Exception
    */
    public function get(?WithBusinessEventDeliveryItemRequestBuilderGetRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toGetRequestInformation($requestConfiguration);
        $errorMappings = [
                '429' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendAsync($requestInfo, [BusinessEventDeliveryResource::class, 'createFromDiscriminatorValue'], $errorMappings);
    }

    /**
     * Read one Business event delivery with its operations in the order received.
     * @param WithBusinessEventDeliveryItemRequestBuilderGetRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toGetRequestInformation(?WithBusinessEventDeliveryItemRequestBuilderGetRequestConfiguration $requestConfiguration = null): RequestInformation {
        $requestInfo = new RequestInformation();
        $requestInfo->urlTemplate = $this->urlTemplate;
        $requestInfo->pathParameters = $this->pathParameters;
        $requestInfo->httpMethod = HttpMethod::GET;
        if ($requestConfiguration !== null) {
            $requestInfo->addHeaders($requestConfiguration->headers);
            $requestInfo->addRequestOptions(...$requestConfiguration->options);
        }
        $requestInfo->tryAddHeader('Accept', "application/json");
        return $requestInfo;
    }

    /**
     * Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
     * @param string $rawUrl The raw URL to use for the request builder.
     * @return WithBusinessEventDeliveryItemRequestBuilder
    */
    public function withUrl(string $rawUrl): WithBusinessEventDeliveryItemRequestBuilder {
        return new WithBusinessEventDeliveryItemRequestBuilder($rawUrl, $this->requestAdapter);
    }

}
