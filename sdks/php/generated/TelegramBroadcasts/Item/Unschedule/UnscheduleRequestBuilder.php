<?php

namespace Sphericon\Generated\TelegramBroadcasts\Item\Unschedule;

use Exception;
use Http\Promise\Promise;
use Microsoft\Kiota\Abstractions\BaseRequestBuilder;
use Microsoft\Kiota\Abstractions\HttpMethod;
use Microsoft\Kiota\Abstractions\RequestAdapter;
use Microsoft\Kiota\Abstractions\RequestInformation;
use Sphericon\Generated\Models\BroadcastSummary;
use Sphericon\Generated\Models\ProblemDetails;

/**
 * Builds and executes requests for operations under /telegram-broadcasts/{broadcastId}/unschedule
*/
class UnscheduleRequestBuilder extends BaseRequestBuilder 
{
    /**
     * Instantiates a new UnscheduleRequestBuilder and sets the default values.
     * @param array<string, mixed>|string $pathParametersOrRawUrl Path parameters for the request or a String representing the raw URL.
     * @param RequestAdapter $requestAdapter The request adapter to use to execute the requests.
    */
    public function __construct($pathParametersOrRawUrl, RequestAdapter $requestAdapter) {
        parent::__construct($requestAdapter, [], '{+baseurl}/telegram-broadcasts/{broadcastId}/unschedule');
        if (is_array($pathParametersOrRawUrl)) {
            $this->pathParameters = $pathParametersOrRawUrl;
        } else {
            $this->pathParameters = ['request-raw-url' => $pathParametersOrRawUrl];
        }
    }

    /**
     * Cancel a scheduled broadcast and return it to draft, dropping its pin of the segment's version: scheduling again pins the segment's latest one. Anything but a scheduled broadcast is a 409. Send-class: needs the broadcasts:send scope, and mcp:send over MCP.
     * @param UnscheduleRequestBuilderPostRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<BroadcastSummary|null>
     * @throws Exception
    */
    public function post(?UnscheduleRequestBuilderPostRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toPostRequestInformation($requestConfiguration);
        $errorMappings = [
                '429' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendAsync($requestInfo, [BroadcastSummary::class, 'createFromDiscriminatorValue'], $errorMappings);
    }

    /**
     * Cancel a scheduled broadcast and return it to draft, dropping its pin of the segment's version: scheduling again pins the segment's latest one. Anything but a scheduled broadcast is a 409. Send-class: needs the broadcasts:send scope, and mcp:send over MCP.
     * @param UnscheduleRequestBuilderPostRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toPostRequestInformation(?UnscheduleRequestBuilderPostRequestConfiguration $requestConfiguration = null): RequestInformation {
        $requestInfo = new RequestInformation();
        $requestInfo->urlTemplate = $this->urlTemplate;
        $requestInfo->pathParameters = $this->pathParameters;
        $requestInfo->httpMethod = HttpMethod::POST;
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
     * @return UnscheduleRequestBuilder
    */
    public function withUrl(string $rawUrl): UnscheduleRequestBuilder {
        return new UnscheduleRequestBuilder($rawUrl, $this->requestAdapter);
    }

}
