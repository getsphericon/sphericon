<?php

namespace Sphericon\Generated\Suppressions;

use Exception;
use Http\Promise\Promise;
use Microsoft\Kiota\Abstractions\BaseRequestBuilder;
use Microsoft\Kiota\Abstractions\HttpMethod;
use Microsoft\Kiota\Abstractions\RequestAdapter;
use Microsoft\Kiota\Abstractions\RequestInformation;
use Sphericon\Generated\Models\CreateSuppressionInput;
use Sphericon\Generated\Models\ProblemDetails;
use Sphericon\Generated\Models\SuppressionPage;
use Sphericon\Generated\Models\SuppressionResource;
use Sphericon\Generated\Suppressions\Item\WithSuppressionItemRequestBuilder;

/**
 * Builds and executes requests for operations under /suppressions
*/
class SuppressionsRequestBuilder extends BaseRequestBuilder 
{
    /**
     * Gets an item from the Sphericon/Generated.suppressions.item collection
     * @param string $suppressionId Unique identifier
     * @return WithSuppressionItemRequestBuilder
    */
    public function bySuppressionId(string $suppressionId): WithSuppressionItemRequestBuilder {
        $urlTplParams = $this->pathParameters;
        $urlTplParams['suppressionId'] = $suppressionId;
        return new WithSuppressionItemRequestBuilder($urlTplParams, $this->requestAdapter);
    }

    /**
     * Instantiates a new SuppressionsRequestBuilder and sets the default values.
     * @param array<string, mixed>|string $pathParametersOrRawUrl Path parameters for the request or a String representing the raw URL.
     * @param RequestAdapter $requestAdapter The request adapter to use to execute the requests.
    */
    public function __construct($pathParametersOrRawUrl, RequestAdapter $requestAdapter) {
        parent::__construct($requestAdapter, [], '{+baseurl}/suppressions{?page,pageSize}');
        if (is_array($pathParametersOrRawUrl)) {
            $this->pathParameters = $pathParametersOrRawUrl;
        } else {
            $this->pathParameters = ['request-raw-url' => $pathParametersOrRawUrl];
        }
    }

    /**
     * List the Suppressions that stand, a page at a time. A lifted one is not listed. The list has no address filter: an address is looked up with `POST /destination-lookups`.
     * @param SuppressionsRequestBuilderGetRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<SuppressionPage|null>
     * @throws Exception
    */
    public function get(?SuppressionsRequestBuilderGetRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toGetRequestInformation($requestConfiguration);
        $errorMappings = [
                '429' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendAsync($requestInfo, [SuppressionPage::class, 'createFromDiscriminatorValue'], $errorMappings);
    }

    /**
     * Suppress a destination so no surface sends to it (a manual Suppression).Idempotent: an already-suppressed destination keeps its existing entry andreason. Lifting a suppression is not available through the API.
     * @param CreateSuppressionInput $body Request body for suppressing a destination
     * @param SuppressionsRequestBuilderPostRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<SuppressionResource|null>
     * @throws Exception
    */
    public function post(CreateSuppressionInput $body, ?SuppressionsRequestBuilderPostRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toPostRequestInformation($body, $requestConfiguration);
        $errorMappings = [
                '429' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendAsync($requestInfo, [SuppressionResource::class, 'createFromDiscriminatorValue'], $errorMappings);
    }

    /**
     * List the Suppressions that stand, a page at a time. A lifted one is not listed. The list has no address filter: an address is looked up with `POST /destination-lookups`.
     * @param SuppressionsRequestBuilderGetRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toGetRequestInformation(?SuppressionsRequestBuilderGetRequestConfiguration $requestConfiguration = null): RequestInformation {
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
     * Suppress a destination so no surface sends to it (a manual Suppression).Idempotent: an already-suppressed destination keeps its existing entry andreason. Lifting a suppression is not available through the API.
     * @param CreateSuppressionInput $body Request body for suppressing a destination
     * @param SuppressionsRequestBuilderPostRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toPostRequestInformation(CreateSuppressionInput $body, ?SuppressionsRequestBuilderPostRequestConfiguration $requestConfiguration = null): RequestInformation {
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
     * @return SuppressionsRequestBuilder
    */
    public function withUrl(string $rawUrl): SuppressionsRequestBuilder {
        return new SuppressionsRequestBuilder($rawUrl, $this->requestAdapter);
    }

}
