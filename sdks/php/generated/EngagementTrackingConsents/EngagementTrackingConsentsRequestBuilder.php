<?php

namespace Sphericon\Generated\EngagementTrackingConsents;

use Exception;
use Http\Promise\Promise;
use Microsoft\Kiota\Abstractions\BaseRequestBuilder;
use Microsoft\Kiota\Abstractions\HttpMethod;
use Microsoft\Kiota\Abstractions\RequestAdapter;
use Microsoft\Kiota\Abstractions\RequestInformation;
use Sphericon\Generated\EngagementTrackingConsents\Item\WithEngagementTrackingConsentItemRequestBuilder;
use Sphericon\Generated\Models\EngagementTrackingConsentPage;
use Sphericon\Generated\Models\ProblemDetails;

/**
 * Builds and executes requests for operations under /engagement-tracking-consents
*/
class EngagementTrackingConsentsRequestBuilder extends BaseRequestBuilder 
{
    /**
     * Gets an item from the Sphericon/Generated.engagementTrackingConsents.item collection
     * @param string $engagementTrackingConsentId The id of the engagement tracking consent
     * @return WithEngagementTrackingConsentItemRequestBuilder
    */
    public function byEngagementTrackingConsentId(string $engagementTrackingConsentId): WithEngagementTrackingConsentItemRequestBuilder {
        $urlTplParams = $this->pathParameters;
        $urlTplParams['engagementTrackingConsentId'] = $engagementTrackingConsentId;
        return new WithEngagementTrackingConsentItemRequestBuilder($urlTplParams, $this->requestAdapter);
    }

    /**
     * Instantiates a new EngagementTrackingConsentsRequestBuilder and sets the default values.
     * @param array<string, mixed>|string $pathParametersOrRawUrl Path parameters for the request or a String representing the raw URL.
     * @param RequestAdapter $requestAdapter The request adapter to use to execute the requests.
    */
    public function __construct($pathParametersOrRawUrl, RequestAdapter $requestAdapter) {
        parent::__construct($requestAdapter, [], '{+baseurl}/engagement-tracking-consents{?page,pageSize}');
        if (is_array($pathParametersOrRawUrl)) {
            $this->pathParameters = $pathParametersOrRawUrl;
        } else {
            $this->pathParameters = ['request-raw-url' => $pathParametersOrRawUrl];
        }
    }

    /**
     * List the Engagement tracking consents that are recorded, a page at a time. The list has no address filter: an address is looked up with `POST /destination-lookups`.
     * @param EngagementTrackingConsentsRequestBuilderGetRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<EngagementTrackingConsentPage|null>
     * @throws Exception
    */
    public function get(?EngagementTrackingConsentsRequestBuilderGetRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toGetRequestInformation($requestConfiguration);
        $errorMappings = [
                '429' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendAsync($requestInfo, [EngagementTrackingConsentPage::class, 'createFromDiscriminatorValue'], $errorMappings);
    }

    /**
     * List the Engagement tracking consents that are recorded, a page at a time. The list has no address filter: an address is looked up with `POST /destination-lookups`.
     * @param EngagementTrackingConsentsRequestBuilderGetRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toGetRequestInformation(?EngagementTrackingConsentsRequestBuilderGetRequestConfiguration $requestConfiguration = null): RequestInformation {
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
     * Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
     * @param string $rawUrl The raw URL to use for the request builder.
     * @return EngagementTrackingConsentsRequestBuilder
    */
    public function withUrl(string $rawUrl): EngagementTrackingConsentsRequestBuilder {
        return new EngagementTrackingConsentsRequestBuilder($rawUrl, $this->requestAdapter);
    }

}
