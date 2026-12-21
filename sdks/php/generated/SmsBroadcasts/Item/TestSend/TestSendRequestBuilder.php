<?php

namespace Sphericon\Generated\SmsBroadcasts\Item\TestSend;

use Exception;
use Http\Promise\Promise;
use Microsoft\Kiota\Abstractions\BaseRequestBuilder;
use Microsoft\Kiota\Abstractions\HttpMethod;
use Microsoft\Kiota\Abstractions\RequestAdapter;
use Microsoft\Kiota\Abstractions\RequestInformation;
use Sphericon\Generated\Models\ProblemDetails;
use Sphericon\Generated\Models\TestSendSmsBroadcastInput;

/**
 * Builds and executes requests for operations under /sms-broadcasts/{broadcastId}/test-send
*/
class TestSendRequestBuilder extends BaseRequestBuilder 
{
    /**
     * Instantiates a new TestSendRequestBuilder and sets the default values.
     * @param array<string, mixed>|string $pathParametersOrRawUrl Path parameters for the request or a String representing the raw URL.
     * @param RequestAdapter $requestAdapter The request adapter to use to execute the requests.
    */
    public function __construct($pathParametersOrRawUrl, RequestAdapter $requestAdapter) {
        parent::__construct($requestAdapter, [], '{+baseurl}/sms-broadcasts/{broadcastId}/test-send');
        if (is_array($pathParametersOrRawUrl)) {
            $this->pathParameters = $pathParametersOrRawUrl;
        } else {
            $this->pathParameters = ['request-raw-url' => $pathParametersOrRawUrl];
        }
    }

    /**
     * Send the rendered text of an SMS broadcast with sample merge data to the phone number given, through the broadcast's Integration. Never sends to the audience, and leaves no message and no figure. Answers 204. Through an Agent connection without mcp:send, any phone number is refused with 400 (ADR 0132).
     * @param TestSendSmsBroadcastInput $body Request body for the Test send of an SMS broadcast
     * @param TestSendRequestBuilderPostRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<void|null>
     * @throws Exception
    */
    public function post(TestSendSmsBroadcastInput $body, ?TestSendRequestBuilderPostRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toPostRequestInformation($body, $requestConfiguration);
        $errorMappings = [
                '429' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendNoContentAsync($requestInfo, $errorMappings);
    }

    /**
     * Send the rendered text of an SMS broadcast with sample merge data to the phone number given, through the broadcast's Integration. Never sends to the audience, and leaves no message and no figure. Answers 204. Through an Agent connection without mcp:send, any phone number is refused with 400 (ADR 0132).
     * @param TestSendSmsBroadcastInput $body Request body for the Test send of an SMS broadcast
     * @param TestSendRequestBuilderPostRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toPostRequestInformation(TestSendSmsBroadcastInput $body, ?TestSendRequestBuilderPostRequestConfiguration $requestConfiguration = null): RequestInformation {
        $requestInfo = new RequestInformation();
        $requestInfo->urlTemplate = $this->urlTemplate;
        $requestInfo->pathParameters = $this->pathParameters;
        $requestInfo->httpMethod = HttpMethod::POST;
        if ($requestConfiguration !== null) {
            $requestInfo->addHeaders($requestConfiguration->headers);
            $requestInfo->addRequestOptions(...$requestConfiguration->options);
        }
        $requestInfo->tryAddHeader('Accept', "application/problem+json");
        $requestInfo->setContentFromParsable($this->requestAdapter, "application/json", $body);
        return $requestInfo;
    }

    /**
     * Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
     * @param string $rawUrl The raw URL to use for the request builder.
     * @return TestSendRequestBuilder
    */
    public function withUrl(string $rawUrl): TestSendRequestBuilder {
        return new TestSendRequestBuilder($rawUrl, $this->requestAdapter);
    }

}
