<?php

namespace Sphericon\Generated\Integrations\Item\KeyRotations;

use Exception;
use Http\Promise\Promise;
use Microsoft\Kiota\Abstractions\BaseRequestBuilder;
use Microsoft\Kiota\Abstractions\HttpMethod;
use Microsoft\Kiota\Abstractions\RequestAdapter;
use Microsoft\Kiota\Abstractions\RequestInformation;
use Sphericon\Generated\Models\IntegrationKeyRotation;
use Sphericon\Generated\Models\ProblemDetails;

/**
 * Builds and executes requests for operations under /integrations/{integrationId}/key-rotations
*/
class KeyRotationsRequestBuilder extends BaseRequestBuilder 
{
    /**
     * Instantiates a new KeyRotationsRequestBuilder and sets the default values.
     * @param array<string, mixed>|string $pathParametersOrRawUrl Path parameters for the request or a String representing the raw URL.
     * @param RequestAdapter $requestAdapter The request adapter to use to execute the requests.
    */
    public function __construct($pathParametersOrRawUrl, RequestAdapter $requestAdapter) {
        parent::__construct($requestAdapter, [], '{+baseurl}/integrations/{integrationId}/key-rotations');
        if (is_array($pathParametersOrRawUrl)) {
            $this->pathParameters = $pathParametersOrRawUrl;
        } else {
            $this->pathParameters = ['request-raw-url' => $pathParametersOrRawUrl];
        }
    }

    /**
     * Replace the Integration's hook key. The new key takes over at once; the previous hook URL keeps accepting callbacks for 24 hours, so the new one can be pasted into the provider meanwhile. A hook URL registered at the Provider follows the new key at once (the Provider's refusal is a 400). A rotation during an overlap is refused with 409, whose body names when that rotation started and until when its previous key works; a deleted integration answers 404. Needs a person: hidden from MCP.
     * @param KeyRotationsRequestBuilderPostRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<IntegrationKeyRotation|null>
     * @throws Exception
    */
    public function post(?KeyRotationsRequestBuilderPostRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toPostRequestInformation($requestConfiguration);
        $errorMappings = [
                '429' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendAsync($requestInfo, [IntegrationKeyRotation::class, 'createFromDiscriminatorValue'], $errorMappings);
    }

    /**
     * Replace the Integration's hook key. The new key takes over at once; the previous hook URL keeps accepting callbacks for 24 hours, so the new one can be pasted into the provider meanwhile. A hook URL registered at the Provider follows the new key at once (the Provider's refusal is a 400). A rotation during an overlap is refused with 409, whose body names when that rotation started and until when its previous key works; a deleted integration answers 404. Needs a person: hidden from MCP.
     * @param KeyRotationsRequestBuilderPostRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toPostRequestInformation(?KeyRotationsRequestBuilderPostRequestConfiguration $requestConfiguration = null): RequestInformation {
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
     * @return KeyRotationsRequestBuilder
    */
    public function withUrl(string $rawUrl): KeyRotationsRequestBuilder {
        return new KeyRotationsRequestBuilder($rawUrl, $this->requestAdapter);
    }

}
