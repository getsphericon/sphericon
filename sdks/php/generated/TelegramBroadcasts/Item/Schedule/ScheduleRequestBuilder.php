<?php

namespace Sphericon\Generated\TelegramBroadcasts\Item\Schedule;

use Exception;
use Http\Promise\Promise;
use Microsoft\Kiota\Abstractions\BaseRequestBuilder;
use Microsoft\Kiota\Abstractions\HttpMethod;
use Microsoft\Kiota\Abstractions\RequestAdapter;
use Microsoft\Kiota\Abstractions\RequestInformation;
use Sphericon\Generated\Models\BroadcastSummary;
use Sphericon\Generated\Models\ProblemDetails;
use Sphericon\Generated\Models\ScheduleBroadcastInput;

/**
 * Builds and executes requests for operations under /telegram-broadcasts/{broadcastId}/schedule
*/
class ScheduleRequestBuilder extends BaseRequestBuilder 
{
    /**
     * Instantiates a new ScheduleRequestBuilder and sets the default values.
     * @param array<string, mixed>|string $pathParametersOrRawUrl Path parameters for the request or a String representing the raw URL.
     * @param RequestAdapter $requestAdapter The request adapter to use to execute the requests.
    */
    public function __construct($pathParametersOrRawUrl, RequestAdapter $requestAdapter) {
        parent::__construct($requestAdapter, [], '{+baseurl}/telegram-broadcasts/{broadcastId}/schedule');
        if (is_array($pathParametersOrRawUrl)) {
            $this->pathParameters = $pathParametersOrRawUrl;
        } else {
            $this->pathParameters = ['request-raw-url' => $pathParametersOrRawUrl];
        }
    }

    /**
     * Schedule a draft or scheduled broadcast to send to its audience at a future time, with the checks, the `If-Match` rule and the refusals of `POST /broadcasts/{broadcastId}/schedule`. Requires `If-Match`: a broadcast changed since is a 412 and is not scheduled. Send-class: needs the broadcasts:send scope, and mcp:send over MCP.
     * @param ScheduleBroadcastInput $body Request body for scheduling a broadcast. The broadcast's Revision is the request's `If-Match`: the one of what the person scheduling was shown, so a broadcast changed since is refused with 412 and is not scheduled.
     * @param ScheduleRequestBuilderPostRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<BroadcastSummary|null>
     * @throws Exception
    */
    public function post(ScheduleBroadcastInput $body, ?ScheduleRequestBuilderPostRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toPostRequestInformation($body, $requestConfiguration);
        $errorMappings = [
                '412' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
                '428' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
                '429' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendAsync($requestInfo, [BroadcastSummary::class, 'createFromDiscriminatorValue'], $errorMappings);
    }

    /**
     * Schedule a draft or scheduled broadcast to send to its audience at a future time, with the checks, the `If-Match` rule and the refusals of `POST /broadcasts/{broadcastId}/schedule`. Requires `If-Match`: a broadcast changed since is a 412 and is not scheduled. Send-class: needs the broadcasts:send scope, and mcp:send over MCP.
     * @param ScheduleBroadcastInput $body Request body for scheduling a broadcast. The broadcast's Revision is the request's `If-Match`: the one of what the person scheduling was shown, so a broadcast changed since is refused with 412 and is not scheduled.
     * @param ScheduleRequestBuilderPostRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toPostRequestInformation(ScheduleBroadcastInput $body, ?ScheduleRequestBuilderPostRequestConfiguration $requestConfiguration = null): RequestInformation {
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
     * @return ScheduleRequestBuilder
    */
    public function withUrl(string $rawUrl): ScheduleRequestBuilder {
        return new ScheduleRequestBuilder($rawUrl, $this->requestAdapter);
    }

}
