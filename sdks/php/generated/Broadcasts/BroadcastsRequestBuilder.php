<?php

namespace Sphericon\Generated\Broadcasts;

use Exception;
use Http\Promise\Promise;
use Microsoft\Kiota\Abstractions\BaseRequestBuilder;
use Microsoft\Kiota\Abstractions\HttpMethod;
use Microsoft\Kiota\Abstractions\RequestAdapter;
use Microsoft\Kiota\Abstractions\RequestInformation;
use Sphericon\Generated\Broadcasts\Item\WithBroadcastItemRequestBuilder;
use Sphericon\Generated\Models\BroadcastList;
use Sphericon\Generated\Models\ProblemDetails;

/**
 * Builds and executes requests for operations under /broadcasts
*/
class BroadcastsRequestBuilder extends BaseRequestBuilder 
{
    /**
     * Gets an item from the Sphericon/Generated.broadcasts.item collection
     * @param string $broadcastId Unique identifier
     * @return WithBroadcastItemRequestBuilder
    */
    public function byBroadcastId(string $broadcastId): WithBroadcastItemRequestBuilder {
        $urlTplParams = $this->pathParameters;
        $urlTplParams['broadcastId'] = $broadcastId;
        return new WithBroadcastItemRequestBuilder($urlTplParams, $this->requestAdapter);
    }

    /**
     * Instantiates a new BroadcastsRequestBuilder and sets the default values.
     * @param array<string, mixed>|string $pathParametersOrRawUrl Path parameters for the request or a String representing the raw URL.
     * @param RequestAdapter $requestAdapter The request adapter to use to execute the requests.
    */
    public function __construct($pathParametersOrRawUrl, RequestAdapter $requestAdapter) {
        parent::__construct($requestAdapter, [], '{+baseurl}/broadcasts{?archived,channel,cursor,limit}');
        if (is_array($pathParametersOrRawUrl)) {
            $this->pathParameters = $pathParametersOrRawUrl;
        } else {
            $this->pathParameters = ['request-raw-url' => $pathParametersOrRawUrl];
        }
    }

    /**
     * List the broadcasts of every Channel, each as its summary
     * @param BroadcastsRequestBuilderGetRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<BroadcastList|null>
     * @throws Exception
    */
    public function get(?BroadcastsRequestBuilderGetRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toGetRequestInformation($requestConfiguration);
        $errorMappings = [
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendAsync($requestInfo, [BroadcastList::class, 'createFromDiscriminatorValue'], $errorMappings);
    }

    /**
     * Create a draft broadcast. Its `channel` chooses what the body and the answer look like, and what it sends on from then on.
     * @param CreateBroadcastInput $body Request body for creating a broadcast, by its `channel` (ADR 0222). A field that is not its Channel's is refused with 400 and a pointer to it.
     * @param BroadcastsRequestBuilderPostRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<BroadcastResource|null>
     * @throws Exception
    */
    public function post(CreateBroadcastInput $body, ?BroadcastsRequestBuilderPostRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toPostRequestInformation($body, $requestConfiguration);
        $errorMappings = [
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendAsync($requestInfo, [BroadcastResource::class, 'createFromDiscriminatorValue'], $errorMappings);
    }

    /**
     * List the broadcasts of every Channel, each as its summary
     * @param BroadcastsRequestBuilderGetRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toGetRequestInformation(?BroadcastsRequestBuilderGetRequestConfiguration $requestConfiguration = null): RequestInformation {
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
     * Create a draft broadcast. Its `channel` chooses what the body and the answer look like, and what it sends on from then on.
     * @param CreateBroadcastInput $body Request body for creating a broadcast, by its `channel` (ADR 0222). A field that is not its Channel's is refused with 400 and a pointer to it.
     * @param BroadcastsRequestBuilderPostRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toPostRequestInformation(CreateBroadcastInput $body, ?BroadcastsRequestBuilderPostRequestConfiguration $requestConfiguration = null): RequestInformation {
        $requestInfo = new RequestInformation();
        $requestInfo->urlTemplate = $this->urlTemplate;
        $requestInfo->pathParameters = $this->pathParameters;
        $requestInfo->httpMethod = HttpMethod::POST;
        if ($requestConfiguration !== null) {
            $requestInfo->addHeaders($requestConfiguration->headers);
            $requestInfo->addRequestOptions(...$requestConfiguration->options);
        }
        $requestInfo->tryAddHeader('Accept', "application/json");
        $requestInfo->setContentFromParsable($this->requestAdapter, "application/json", $body);
        return $requestInfo;
    }

    /**
     * Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
     * @param string $rawUrl The raw URL to use for the request builder.
     * @return BroadcastsRequestBuilder
    */
    public function withUrl(string $rawUrl): BroadcastsRequestBuilder {
        return new BroadcastsRequestBuilder($rawUrl, $this->requestAdapter);
    }

}
