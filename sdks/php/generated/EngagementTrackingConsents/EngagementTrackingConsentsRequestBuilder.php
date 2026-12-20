<?php

namespace Sphericon\Generated\EngagementTrackingConsents;

use Exception;
use Http\Promise\Promise;
use Microsoft\Kiota\Abstractions\BaseRequestBuilder;
use Microsoft\Kiota\Abstractions\HttpMethod;
use Microsoft\Kiota\Abstractions\RequestAdapter;
use Microsoft\Kiota\Abstractions\RequestInformation;
use Sphericon\Generated\EngagementTrackingConsents\Item\WithEngagementTrackingConsentItemRequestBuilder;
use Sphericon\Generated\Models\EngagementTrackingConsentList;
use Sphericon\Generated\Models\ProblemDetails;
use Sphericon\Generated\Models\RecordedEngagementTrackingConsent;
use Sphericon\Generated\Models\RecordEngagementTrackingInput;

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
        parent::__construct($requestAdapter, [], '{+baseurl}/engagement-tracking-consents{?cursor,limit}');
        if (is_array($pathParametersOrRawUrl)) {
            $this->pathParameters = $pathParametersOrRawUrl;
        } else {
            $this->pathParameters = ['request-raw-url' => $pathParametersOrRawUrl];
        }
    }

    /**
     * List the Engagement tracking consents that are recorded, a page at a time. The list has no address filter: an address is looked up with `POST /destinations/lookup`.
     * @param EngagementTrackingConsentsRequestBuilderGetRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<EngagementTrackingConsentList|null>
     * @throws Exception
    */
    public function get(?EngagementTrackingConsentsRequestBuilderGetRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toGetRequestInformation($requestConfiguration);
        $errorMappings = [
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendAsync($requestInfo, [EngagementTrackingConsentList::class, 'createFromDiscriminatorValue'], $errorMappings);
    }

    /**
     * Record whether a destination agreed to have its opens and clicks tracked, as an `imported`consent collected outside sphericon (a consent banner, an account setting). A `denied` alwaysapplies, and is kept in the immutable `<channel>.engagement_tracking_denied` event; a `granted`is kept in `<channel>.engagement_tracking_granted` and is refused with a conflict over a standing`denied`: only the person can lift a refusal. An observation that occurred before the consentstanding changes nothing and is answered as `superseded`; of two of the same moment therefusal wins.
     * @param RecordEngagementTrackingInput $body An Engagement tracking consent the customer collected for a Destination (ADR 0120), recorded as `imported`
     * @param EngagementTrackingConsentsRequestBuilderPostRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<RecordedEngagementTrackingConsent|null>
     * @throws Exception
    */
    public function post(RecordEngagementTrackingInput $body, ?EngagementTrackingConsentsRequestBuilderPostRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toPostRequestInformation($body, $requestConfiguration);
        $errorMappings = [
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendAsync($requestInfo, [RecordedEngagementTrackingConsent::class, 'createFromDiscriminatorValue'], $errorMappings);
    }

    /**
     * List the Engagement tracking consents that are recorded, a page at a time. The list has no address filter: an address is looked up with `POST /destinations/lookup`.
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
     * Record whether a destination agreed to have its opens and clicks tracked, as an `imported`consent collected outside sphericon (a consent banner, an account setting). A `denied` alwaysapplies, and is kept in the immutable `<channel>.engagement_tracking_denied` event; a `granted`is kept in `<channel>.engagement_tracking_granted` and is refused with a conflict over a standing`denied`: only the person can lift a refusal. An observation that occurred before the consentstanding changes nothing and is answered as `superseded`; of two of the same moment therefusal wins.
     * @param RecordEngagementTrackingInput $body An Engagement tracking consent the customer collected for a Destination (ADR 0120), recorded as `imported`
     * @param EngagementTrackingConsentsRequestBuilderPostRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toPostRequestInformation(RecordEngagementTrackingInput $body, ?EngagementTrackingConsentsRequestBuilderPostRequestConfiguration $requestConfiguration = null): RequestInformation {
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
     * @return EngagementTrackingConsentsRequestBuilder
    */
    public function withUrl(string $rawUrl): EngagementTrackingConsentsRequestBuilder {
        return new EngagementTrackingConsentsRequestBuilder($rawUrl, $this->requestAdapter);
    }

}
