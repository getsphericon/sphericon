<?php

namespace Sphericon\Generated\InitialTokens;

use Exception;
use Http\Promise\Promise;
use Microsoft\Kiota\Abstractions\BaseRequestBuilder;
use Microsoft\Kiota\Abstractions\HttpMethod;
use Microsoft\Kiota\Abstractions\RequestAdapter;
use Microsoft\Kiota\Abstractions\RequestInformation;
use Sphericon\Generated\Models\CreateApiTokenInput;
use Sphericon\Generated\Models\CreateApiTokenResponse;
use Sphericon\Generated\Models\ProblemDetails;

/**
 * Builds and executes requests for operations under /initial-tokens
*/
class InitialTokensRequestBuilder extends BaseRequestBuilder 
{
    /**
     * Instantiates a new InitialTokensRequestBuilder and sets the default values.
     * @param array<string, mixed>|string $pathParametersOrRawUrl Path parameters for the request or a String representing the raw URL.
     * @param RequestAdapter $requestAdapter The request adapter to use to execute the requests.
    */
    public function __construct($pathParametersOrRawUrl, RequestAdapter $requestAdapter) {
        parent::__construct($requestAdapter, [], '{+baseurl}/initial-tokens');
        if (is_array($pathParametersOrRawUrl)) {
            $this->pathParameters = $pathParametersOrRawUrl;
        } else {
            $this->pathParameters = ['request-raw-url' => $pathParametersOrRawUrl];
        }
    }

    /**
     * Create the first API token of a Workspace from the Instance's bootstrap token, without any other credential. The bootstrap token works once: after the call that mints, every call that presents it is refused with 409 `bootstrap_token_spent`, also once the minted token is revoked, and further tokens are created by an Owner or Admin in the console. A refused input does not spend it. It takes no `Idempotency-Key`: keys are kept per API token, and this call is made with none
     * @param CreateApiTokenInput $body The request body
     * @param InitialTokensRequestBuilderPostRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<CreateApiTokenResponse|null>
     * @throws Exception
    */
    public function post(CreateApiTokenInput $body, ?InitialTokensRequestBuilderPostRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toPostRequestInformation($body, $requestConfiguration);
        $errorMappings = [
                '429' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendAsync($requestInfo, [CreateApiTokenResponse::class, 'createFromDiscriminatorValue'], $errorMappings);
    }

    /**
     * Create the first API token of a Workspace from the Instance's bootstrap token, without any other credential. The bootstrap token works once: after the call that mints, every call that presents it is refused with 409 `bootstrap_token_spent`, also once the minted token is revoked, and further tokens are created by an Owner or Admin in the console. A refused input does not spend it. It takes no `Idempotency-Key`: keys are kept per API token, and this call is made with none
     * @param CreateApiTokenInput $body The request body
     * @param InitialTokensRequestBuilderPostRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toPostRequestInformation(CreateApiTokenInput $body, ?InitialTokensRequestBuilderPostRequestConfiguration $requestConfiguration = null): RequestInformation {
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
     * @return InitialTokensRequestBuilder
    */
    public function withUrl(string $rawUrl): InitialTokensRequestBuilder {
        return new InitialTokensRequestBuilder($rawUrl, $this->requestAdapter);
    }

}
