<?php

namespace Sphericon\Generated\Webhooks\Item\SecretRotations;

use Exception;
use Http\Promise\Promise;
use Microsoft\Kiota\Abstractions\BaseRequestBuilder;
use Microsoft\Kiota\Abstractions\HttpMethod;
use Microsoft\Kiota\Abstractions\RequestAdapter;
use Microsoft\Kiota\Abstractions\RequestInformation;
use Sphericon\Generated\Models\ProblemDetails;
use Sphericon\Generated\Models\WebhookSecretRotation;

/**
 * Builds and executes requests for operations under /webhooks/{webhookId}/secret-rotations
*/
class SecretRotationsRequestBuilder extends BaseRequestBuilder 
{
    /**
     * Instantiates a new SecretRotationsRequestBuilder and sets the default values.
     * @param array<string, mixed>|string $pathParametersOrRawUrl Path parameters for the request or a String representing the raw URL.
     * @param RequestAdapter $requestAdapter The request adapter to use to execute the requests.
    */
    public function __construct($pathParametersOrRawUrl, RequestAdapter $requestAdapter) {
        parent::__construct($requestAdapter, [], '{+baseurl}/webhooks/{webhookId}/secret-rotations');
        if (is_array($pathParametersOrRawUrl)) {
            $this->pathParameters = $pathParametersOrRawUrl;
        } else {
            $this->pathParameters = ['request-raw-url' => $pathParametersOrRawUrl];
        }
    }

    /**
     * Replace the endpoint's signing secret. The new secret signs at once and is shown once in the answer; the previous one signs beside it for 24 hours, the two signatures in one `webhook-signature` header, so a receiver verifies with either while it is redeployed. A rotation during an overlap is refused with 409, whose body names when that rotation started and until when its previous secret signs. Needs a person: hidden from MCP. Needs the webhooks:regenerate scope.
     * @param SecretRotationsRequestBuilderPostRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<WebhookSecretRotation|null>
     * @throws Exception
    */
    public function post(?SecretRotationsRequestBuilderPostRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toPostRequestInformation($requestConfiguration);
        $errorMappings = [
                '429' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendAsync($requestInfo, [WebhookSecretRotation::class, 'createFromDiscriminatorValue'], $errorMappings);
    }

    /**
     * Replace the endpoint's signing secret. The new secret signs at once and is shown once in the answer; the previous one signs beside it for 24 hours, the two signatures in one `webhook-signature` header, so a receiver verifies with either while it is redeployed. A rotation during an overlap is refused with 409, whose body names when that rotation started and until when its previous secret signs. Needs a person: hidden from MCP. Needs the webhooks:regenerate scope.
     * @param SecretRotationsRequestBuilderPostRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toPostRequestInformation(?SecretRotationsRequestBuilderPostRequestConfiguration $requestConfiguration = null): RequestInformation {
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
     * @return SecretRotationsRequestBuilder
    */
    public function withUrl(string $rawUrl): SecretRotationsRequestBuilder {
        return new SecretRotationsRequestBuilder($rawUrl, $this->requestAdapter);
    }

}
