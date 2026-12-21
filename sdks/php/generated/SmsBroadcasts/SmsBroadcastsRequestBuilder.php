<?php

namespace Sphericon\Generated\SmsBroadcasts;

use Exception;
use Http\Promise\Promise;
use Microsoft\Kiota\Abstractions\BaseRequestBuilder;
use Microsoft\Kiota\Abstractions\HttpMethod;
use Microsoft\Kiota\Abstractions\RequestAdapter;
use Microsoft\Kiota\Abstractions\RequestInformation;
use Sphericon\Generated\Models\CreateSmsBroadcastInput;
use Sphericon\Generated\Models\ProblemDetails;
use Sphericon\Generated\Models\SmsBroadcastResource;
use Sphericon\Generated\SmsBroadcasts\Item\WithBroadcastItemRequestBuilder;

/**
 * Builds and executes requests for operations under /sms-broadcasts
*/
class SmsBroadcastsRequestBuilder extends BaseRequestBuilder 
{
    /**
     * Gets an item from the Sphericon/Generated.smsBroadcasts.item collection
     * @param string $broadcastId Unique identifier
     * @return WithBroadcastItemRequestBuilder
    */
    public function byBroadcastId(string $broadcastId): WithBroadcastItemRequestBuilder {
        $urlTplParams = $this->pathParameters;
        $urlTplParams['broadcastId'] = $broadcastId;
        return new WithBroadcastItemRequestBuilder($urlTplParams, $this->requestAdapter);
    }

    /**
     * Instantiates a new SmsBroadcastsRequestBuilder and sets the default values.
     * @param array<string, mixed>|string $pathParametersOrRawUrl Path parameters for the request or a String representing the raw URL.
     * @param RequestAdapter $requestAdapter The request adapter to use to execute the requests.
    */
    public function __construct($pathParametersOrRawUrl, RequestAdapter $requestAdapter) {
        parent::__construct($requestAdapter, [], '{+baseurl}/sms-broadcasts');
        if (is_array($pathParametersOrRawUrl)) {
            $this->pathParameters = $pathParametersOrRawUrl;
        } else {
            $this->pathParameters = ['request-raw-url' => $pathParametersOrRawUrl];
        }
    }

    /**
     * Create a draft SMS broadcast
     * @param CreateSmsBroadcastInput $body Request body for creating an SMS broadcast: an omitted field takes its default. A Workspace with no SMS integration is refused with 400.
     * @param SmsBroadcastsRequestBuilderPostRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<SmsBroadcastResource|null>
     * @throws Exception
    */
    public function post(CreateSmsBroadcastInput $body, ?SmsBroadcastsRequestBuilderPostRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toPostRequestInformation($body, $requestConfiguration);
        $errorMappings = [
                '429' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendAsync($requestInfo, [SmsBroadcastResource::class, 'createFromDiscriminatorValue'], $errorMappings);
    }

    /**
     * Create a draft SMS broadcast
     * @param CreateSmsBroadcastInput $body Request body for creating an SMS broadcast: an omitted field takes its default. A Workspace with no SMS integration is refused with 400.
     * @param SmsBroadcastsRequestBuilderPostRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toPostRequestInformation(CreateSmsBroadcastInput $body, ?SmsBroadcastsRequestBuilderPostRequestConfiguration $requestConfiguration = null): RequestInformation {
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
     * @return SmsBroadcastsRequestBuilder
    */
    public function withUrl(string $rawUrl): SmsBroadcastsRequestBuilder {
        return new SmsBroadcastsRequestBuilder($rawUrl, $this->requestAdapter);
    }

}
