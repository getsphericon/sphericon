<?php

namespace Sphericon\Generated\Webhooks\Item\TestDeliveries;

use Exception;
use Http\Promise\Promise;
use Microsoft\Kiota\Abstractions\BaseRequestBuilder;
use Microsoft\Kiota\Abstractions\HttpMethod;
use Microsoft\Kiota\Abstractions\RequestAdapter;
use Microsoft\Kiota\Abstractions\RequestInformation;
use Sphericon\Generated\Models\ProblemDetails;
use Sphericon\Generated\Models\TestWebhookInput;
use Sphericon\Generated\Models\WebhookTestResult;

/**
 * Builds and executes requests for operations under /webhooks/{webhookId}/test-deliveries
*/
class TestDeliveriesRequestBuilder extends BaseRequestBuilder 
{
    /**
     * Instantiates a new TestDeliveriesRequestBuilder and sets the default values.
     * @param array<string, mixed>|string $pathParametersOrRawUrl Path parameters for the request or a String representing the raw URL.
     * @param RequestAdapter $requestAdapter The request adapter to use to execute the requests.
    */
    public function __construct($pathParametersOrRawUrl, RequestAdapter $requestAdapter) {
        parent::__construct($requestAdapter, [], '{+baseurl}/webhooks/{webhookId}/test-deliveries');
        if (is_array($pathParametersOrRawUrl)) {
            $this->pathParameters = $pathParametersOrRawUrl;
        } else {
            $this->pathParameters = ['request-raw-url' => $pathParametersOrRawUrl];
        }
    }

    /**
     * Send a sample event of the chosen type, signed as a real delivery, and return the receiver's answer. Does not change the endpoint's failure state. Needs the webhooks:test scope; a sample of a Suppression event also suppressions:write, and one of `audit.entry` audit:read.
     * @param TestWebhookInput $body Request body for sending a sample event to a webhook endpoint
     * @param TestDeliveriesRequestBuilderPostRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<WebhookTestResult|null>
     * @throws Exception
    */
    public function post(TestWebhookInput $body, ?TestDeliveriesRequestBuilderPostRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toPostRequestInformation($body, $requestConfiguration);
        $errorMappings = [
                '429' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendAsync($requestInfo, [WebhookTestResult::class, 'createFromDiscriminatorValue'], $errorMappings);
    }

    /**
     * Send a sample event of the chosen type, signed as a real delivery, and return the receiver's answer. Does not change the endpoint's failure state. Needs the webhooks:test scope; a sample of a Suppression event also suppressions:write, and one of `audit.entry` audit:read.
     * @param TestWebhookInput $body Request body for sending a sample event to a webhook endpoint
     * @param TestDeliveriesRequestBuilderPostRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toPostRequestInformation(TestWebhookInput $body, ?TestDeliveriesRequestBuilderPostRequestConfiguration $requestConfiguration = null): RequestInformation {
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
     * @return TestDeliveriesRequestBuilder
    */
    public function withUrl(string $rawUrl): TestDeliveriesRequestBuilder {
        return new TestDeliveriesRequestBuilder($rawUrl, $this->requestAdapter);
    }

}
