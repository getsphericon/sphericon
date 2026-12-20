<?php

namespace Sphericon\Generated\Auth\Tokens;

use Exception;
use Http\Promise\Promise;
use Microsoft\Kiota\Abstractions\BaseRequestBuilder;
use Microsoft\Kiota\Abstractions\HttpMethod;
use Microsoft\Kiota\Abstractions\RequestAdapter;
use Microsoft\Kiota\Abstractions\RequestInformation;
use Sphericon\Generated\Auth\Tokens\Bootstrap\BootstrapRequestBuilder;
use Sphericon\Generated\Auth\Tokens\Item\WithTokenItemRequestBuilder;
use Sphericon\Generated\Models\ApiTokenList;
use Sphericon\Generated\Models\CreateApiTokenInput;
use Sphericon\Generated\Models\CreateApiTokenResponse;
use Sphericon\Generated\Models\ProblemDetails;

/**
 * Builds and executes requests for operations under /auth/tokens
*/
class TokensRequestBuilder extends BaseRequestBuilder 
{
    /**
     * The bootstrap property
    */
    public function bootstrap(): BootstrapRequestBuilder {
        return new BootstrapRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * Gets an item from the Sphericon/Generated.auth.tokens.item collection
     * @param string $tokenId The id of the API token
     * @return WithTokenItemRequestBuilder
    */
    public function byTokenId(string $tokenId): WithTokenItemRequestBuilder {
        $urlTplParams = $this->pathParameters;
        $urlTplParams['tokenId'] = $tokenId;
        return new WithTokenItemRequestBuilder($urlTplParams, $this->requestAdapter);
    }

    /**
     * Instantiates a new TokensRequestBuilder and sets the default values.
     * @param array<string, mixed>|string $pathParametersOrRawUrl Path parameters for the request or a String representing the raw URL.
     * @param RequestAdapter $requestAdapter The request adapter to use to execute the requests.
    */
    public function __construct($pathParametersOrRawUrl, RequestAdapter $requestAdapter) {
        parent::__construct($requestAdapter, [], '{+baseurl}/auth/tokens{?cursor,limit}');
        if (is_array($pathParametersOrRawUrl)) {
            $this->pathParameters = $pathParametersOrRawUrl;
        } else {
            $this->pathParameters = ['request-raw-url' => $pathParametersOrRawUrl];
        }
    }

    /**
     * List the Workspace's API tokens, newest first, a page at a time
     * @param TokensRequestBuilderGetRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<ApiTokenList|null>
     * @throws Exception
    */
    public function get(?TokensRequestBuilderGetRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toGetRequestInformation($requestConfiguration);
        $errorMappings = [
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendAsync($requestInfo, [ApiTokenList::class, 'createFromDiscriminatorValue'], $errorMappings);
    }

    /**
     * Create an API token for the Workspace; its secret is shown once, in this answer
     * @param CreateApiTokenInput $body The request body
     * @param TokensRequestBuilderPostRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<CreateApiTokenResponse|null>
     * @throws Exception
    */
    public function post(CreateApiTokenInput $body, ?TokensRequestBuilderPostRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toPostRequestInformation($body, $requestConfiguration);
        $errorMappings = [
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendAsync($requestInfo, [CreateApiTokenResponse::class, 'createFromDiscriminatorValue'], $errorMappings);
    }

    /**
     * List the Workspace's API tokens, newest first, a page at a time
     * @param TokensRequestBuilderGetRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toGetRequestInformation(?TokensRequestBuilderGetRequestConfiguration $requestConfiguration = null): RequestInformation {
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
     * Create an API token for the Workspace; its secret is shown once, in this answer
     * @param CreateApiTokenInput $body The request body
     * @param TokensRequestBuilderPostRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toPostRequestInformation(CreateApiTokenInput $body, ?TokensRequestBuilderPostRequestConfiguration $requestConfiguration = null): RequestInformation {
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
     * @return TokensRequestBuilder
    */
    public function withUrl(string $rawUrl): TokensRequestBuilder {
        return new TokensRequestBuilder($rawUrl, $this->requestAdapter);
    }

}
