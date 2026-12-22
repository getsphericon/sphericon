<?php

namespace Sphericon\Generated\Webhooks\Item\Redeliveries;

use Exception;
use Http\Promise\Promise;
use Microsoft\Kiota\Abstractions\BaseRequestBuilder;
use Microsoft\Kiota\Abstractions\HttpMethod;
use Microsoft\Kiota\Abstractions\RequestAdapter;
use Microsoft\Kiota\Abstractions\RequestInformation;
use Sphericon\Generated\Models\ProblemDetails;
use Sphericon\Generated\Models\RedeliverWebhookInput;
use Sphericon\Generated\Models\WebhookRedelivery;

/**
 * Builds and executes requests for operations under /webhooks/{webhookId}/redeliveries
*/
class RedeliveriesRequestBuilder extends BaseRequestBuilder 
{
    /**
     * Instantiates a new RedeliveriesRequestBuilder and sets the default values.
     * @param array<string, mixed>|string $pathParametersOrRawUrl Path parameters for the request or a String representing the raw URL.
     * @param RequestAdapter $requestAdapter The request adapter to use to execute the requests.
    */
    public function __construct($pathParametersOrRawUrl, RequestAdapter $requestAdapter) {
        parent::__construct($requestAdapter, [], '{+baseurl}/webhooks/{webhookId}/redeliveries');
        if (is_array($pathParametersOrRawUrl)) {
            $this->pathParameters = $pathParametersOrRawUrl;
        } else {
            $this->pathParameters = ['request-raw-url' => $pathParametersOrRawUrl];
        }
    }

    /**
     * Send a kept delivery again, delivered or given up, with the same body and `webhook-id`, so a receiver that already has it drops it, signed at the time of sending. It is one attempt: no retry schedule, and a failure does not count toward disabling the endpoint. Answers `202`; the attempt appears in the attempt list with origin `redelivery`. A disabled endpoint answers `409` (`webhook_endpoint_disabled`); a delivery no longer kept, aged out after 30 days or erased with its Contact, answers `404`. Needs the webhooks:write scope.
     * @param RedeliverWebhookInput $body Request body for redelivering a kept delivery
     * @param RedeliveriesRequestBuilderPostRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<WebhookRedelivery|null>
     * @throws Exception
    */
    public function post(RedeliverWebhookInput $body, ?RedeliveriesRequestBuilderPostRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toPostRequestInformation($body, $requestConfiguration);
        $errorMappings = [
                '429' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendAsync($requestInfo, [WebhookRedelivery::class, 'createFromDiscriminatorValue'], $errorMappings);
    }

    /**
     * Send a kept delivery again, delivered or given up, with the same body and `webhook-id`, so a receiver that already has it drops it, signed at the time of sending. It is one attempt: no retry schedule, and a failure does not count toward disabling the endpoint. Answers `202`; the attempt appears in the attempt list with origin `redelivery`. A disabled endpoint answers `409` (`webhook_endpoint_disabled`); a delivery no longer kept, aged out after 30 days or erased with its Contact, answers `404`. Needs the webhooks:write scope.
     * @param RedeliverWebhookInput $body Request body for redelivering a kept delivery
     * @param RedeliveriesRequestBuilderPostRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toPostRequestInformation(RedeliverWebhookInput $body, ?RedeliveriesRequestBuilderPostRequestConfiguration $requestConfiguration = null): RequestInformation {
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
     * @return RedeliveriesRequestBuilder
    */
    public function withUrl(string $rawUrl): RedeliveriesRequestBuilder {
        return new RedeliveriesRequestBuilder($rawUrl, $this->requestAdapter);
    }

}
