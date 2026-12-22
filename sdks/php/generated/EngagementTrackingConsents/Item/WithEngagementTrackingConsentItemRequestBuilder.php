<?php

namespace Sphericon\Generated\EngagementTrackingConsents\Item;

use Exception;
use Http\Promise\Promise;
use Microsoft\Kiota\Abstractions\BaseRequestBuilder;
use Microsoft\Kiota\Abstractions\HttpMethod;
use Microsoft\Kiota\Abstractions\RequestAdapter;
use Microsoft\Kiota\Abstractions\RequestInformation;
use Sphericon\Generated\Models\EngagementTrackingConsentResource;
use Sphericon\Generated\Models\ProblemDetails;

/**
 * Builds and executes requests for operations under /engagement-tracking-consents/{engagementTrackingConsentId}
*/
class WithEngagementTrackingConsentItemRequestBuilder extends BaseRequestBuilder 
{
    /**
     * Instantiates a new WithEngagementTrackingConsentItemRequestBuilder and sets the default values.
     * @param array<string, mixed>|string $pathParametersOrRawUrl Path parameters for the request or a String representing the raw URL.
     * @param RequestAdapter $requestAdapter The request adapter to use to execute the requests.
    */
    public function __construct($pathParametersOrRawUrl, RequestAdapter $requestAdapter) {
        parent::__construct($requestAdapter, [], '{+baseurl}/engagement-tracking-consents/{engagementTrackingConsentId}');
        if (is_array($pathParametersOrRawUrl)) {
            $this->pathParameters = $pathParametersOrRawUrl;
        } else {
            $this->pathParameters = ['request-raw-url' => $pathParametersOrRawUrl];
        }
    }

    /**
     * Read an Engagement tracking consent by its id, the one a create answered
     * @param WithEngagementTrackingConsentItemRequestBuilderGetRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<EngagementTrackingConsentResource|null>
     * @throws Exception
    */
    public function get(?WithEngagementTrackingConsentItemRequestBuilderGetRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toGetRequestInformation($requestConfiguration);
        $errorMappings = [
                '429' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendAsync($requestInfo, [EngagementTrackingConsentResource::class, 'createFromDiscriminatorValue'], $errorMappings);
    }

    /**
     * Read an Engagement tracking consent by its id, the one a create answered
     * @param WithEngagementTrackingConsentItemRequestBuilderGetRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toGetRequestInformation(?WithEngagementTrackingConsentItemRequestBuilderGetRequestConfiguration $requestConfiguration = null): RequestInformation {
        $requestInfo = new RequestInformation();
        $requestInfo->urlTemplate = $this->urlTemplate;
        $requestInfo->pathParameters = $this->pathParameters;
        $requestInfo->httpMethod = HttpMethod::GET;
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
     * @return WithEngagementTrackingConsentItemRequestBuilder
    */
    public function withUrl(string $rawUrl): WithEngagementTrackingConsentItemRequestBuilder {
        return new WithEngagementTrackingConsentItemRequestBuilder($rawUrl, $this->requestAdapter);
    }

}
