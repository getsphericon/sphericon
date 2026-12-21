<?php

namespace Sphericon\Generated\Integrations\Item\RegenerateKey;

use Exception;
use Http\Promise\Promise;
use Microsoft\Kiota\Abstractions\BaseRequestBuilder;
use Microsoft\Kiota\Abstractions\HttpMethod;
use Microsoft\Kiota\Abstractions\RequestAdapter;
use Microsoft\Kiota\Abstractions\RequestInformation;
use Sphericon\Generated\Models\IntegrationResource;
use Sphericon\Generated\Models\ProblemDetails;

/**
 * Builds and executes requests for operations under /integrations/{integrationId}/regenerate-key
*/
class RegenerateKeyRequestBuilder extends BaseRequestBuilder 
{
    /**
     * Instantiates a new RegenerateKeyRequestBuilder and sets the default values.
     * @param array<string, mixed>|string $pathParametersOrRawUrl Path parameters for the request or a String representing the raw URL.
     * @param RequestAdapter $requestAdapter The request adapter to use to execute the requests.
    */
    public function __construct($pathParametersOrRawUrl, RequestAdapter $requestAdapter) {
        parent::__construct($requestAdapter, [], '{+baseurl}/integrations/{integrationId}/regenerate-key');
        if (is_array($pathParametersOrRawUrl)) {
            $this->pathParameters = $pathParametersOrRawUrl;
        } else {
            $this->pathParameters = ['request-raw-url' => $pathParametersOrRawUrl];
        }
    }

    /**
     * Replace the Integration's hook key: the old hook URL stops working at once and the new one must be pasted into the provider; a hook URL registered at the Provider follows it (the Provider's refusal is a 400); a deleted integration answers 404. Needs a person: hidden from MCP.
     * @param RegenerateKeyRequestBuilderPostRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<IntegrationResource|null>
     * @throws Exception
    */
    public function post(?RegenerateKeyRequestBuilderPostRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toPostRequestInformation($requestConfiguration);
        $errorMappings = [
                '429' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendAsync($requestInfo, [IntegrationResource::class, 'createFromDiscriminatorValue'], $errorMappings);
    }

    /**
     * Replace the Integration's hook key: the old hook URL stops working at once and the new one must be pasted into the provider; a hook URL registered at the Provider follows it (the Provider's refusal is a 400); a deleted integration answers 404. Needs a person: hidden from MCP.
     * @param RegenerateKeyRequestBuilderPostRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toPostRequestInformation(?RegenerateKeyRequestBuilderPostRequestConfiguration $requestConfiguration = null): RequestInformation {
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
     * @return RegenerateKeyRequestBuilder
    */
    public function withUrl(string $rawUrl): RegenerateKeyRequestBuilder {
        return new RegenerateKeyRequestBuilder($rawUrl, $this->requestAdapter);
    }

}
