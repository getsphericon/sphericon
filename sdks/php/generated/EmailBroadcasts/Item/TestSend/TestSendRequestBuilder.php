<?php

namespace Sphericon\Generated\EmailBroadcasts\Item\TestSend;

use Exception;
use Http\Promise\Promise;
use Microsoft\Kiota\Abstractions\BaseRequestBuilder;
use Microsoft\Kiota\Abstractions\HttpMethod;
use Microsoft\Kiota\Abstractions\RequestAdapter;
use Microsoft\Kiota\Abstractions\RequestInformation;
use Sphericon\Generated\Models\ProblemDetails;
use Sphericon\Generated\Models\TestSendEmailBroadcastInput;
use Sphericon\Generated\Models\TestSendEmailBroadcastResult;

/**
 * Builds and executes requests for operations under /email-broadcasts/{broadcastId}/test-send
*/
class TestSendRequestBuilder extends BaseRequestBuilder 
{
    /**
     * Instantiates a new TestSendRequestBuilder and sets the default values.
     * @param array<string, mixed>|string $pathParametersOrRawUrl Path parameters for the request or a String representing the raw URL.
     * @param RequestAdapter $requestAdapter The request adapter to use to execute the requests.
    */
    public function __construct($pathParametersOrRawUrl, RequestAdapter $requestAdapter) {
        parent::__construct($requestAdapter, [], '{+baseurl}/email-broadcasts/{broadcastId}/test-send');
        if (is_array($pathParametersOrRawUrl)) {
            $this->pathParameters = $pathParametersOrRawUrl;
        } else {
            $this->pathParameters = ['request-raw-url' => $pathParametersOrRawUrl];
        }
    }

    /**
     * Send a rendered preview of an email broadcast with sample merge data to the address given, through the broadcast's Integration. Never sends to the audience, and leaves no message and no figure. It is the mail a send of the broadcast makes, with the unsubscribe footer, the wrapped links and the open pixel inert (ADR 0256), and answers the From address the preview went out from, the `sender` that made it and whether a Test inbox captured it. Through an Agent connection without mcp:send, only to the email address of the User the Agent connection acts for: another address is refused with 400 (ADR 0132).
     * @param TestSendEmailBroadcastInput $body Request body for the Test send of an email broadcast
     * @param TestSendRequestBuilderPostRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<TestSendEmailBroadcastResult|null>
     * @throws Exception
    */
    public function post(TestSendEmailBroadcastInput $body, ?TestSendRequestBuilderPostRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toPostRequestInformation($body, $requestConfiguration);
        $errorMappings = [
                '429' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendAsync($requestInfo, [TestSendEmailBroadcastResult::class, 'createFromDiscriminatorValue'], $errorMappings);
    }

    /**
     * Send a rendered preview of an email broadcast with sample merge data to the address given, through the broadcast's Integration. Never sends to the audience, and leaves no message and no figure. It is the mail a send of the broadcast makes, with the unsubscribe footer, the wrapped links and the open pixel inert (ADR 0256), and answers the From address the preview went out from, the `sender` that made it and whether a Test inbox captured it. Through an Agent connection without mcp:send, only to the email address of the User the Agent connection acts for: another address is refused with 400 (ADR 0132).
     * @param TestSendEmailBroadcastInput $body Request body for the Test send of an email broadcast
     * @param TestSendRequestBuilderPostRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toPostRequestInformation(TestSendEmailBroadcastInput $body, ?TestSendRequestBuilderPostRequestConfiguration $requestConfiguration = null): RequestInformation {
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
     * @return TestSendRequestBuilder
    */
    public function withUrl(string $rawUrl): TestSendRequestBuilder {
        return new TestSendRequestBuilder($rawUrl, $this->requestAdapter);
    }

}
