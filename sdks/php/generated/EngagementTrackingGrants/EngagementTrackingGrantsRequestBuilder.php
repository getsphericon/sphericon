<?php

namespace Sphericon\Generated\EngagementTrackingGrants;

use Exception;
use Http\Promise\Promise;
use Microsoft\Kiota\Abstractions\BaseRequestBuilder;
use Microsoft\Kiota\Abstractions\HttpMethod;
use Microsoft\Kiota\Abstractions\RequestAdapter;
use Microsoft\Kiota\Abstractions\RequestInformation;
use Sphericon\Generated\Models\ProblemDetails;
use Sphericon\Generated\Models\RecordedEngagementTrackingConsent;
use Sphericon\Generated\Models\RecordEngagementTrackingInput;

/**
 * Builds and executes requests for operations under /engagement-tracking-grants
*/
class EngagementTrackingGrantsRequestBuilder extends BaseRequestBuilder 
{
    /**
     * Instantiates a new EngagementTrackingGrantsRequestBuilder and sets the default values.
     * @param array<string, mixed>|string $pathParametersOrRawUrl Path parameters for the request or a String representing the raw URL.
     * @param RequestAdapter $requestAdapter The request adapter to use to execute the requests.
    */
    public function __construct($pathParametersOrRawUrl, RequestAdapter $requestAdapter) {
        parent::__construct($requestAdapter, [], '{+baseurl}/engagement-tracking-grants');
        if (is_array($pathParametersOrRawUrl)) {
            $this->pathParameters = $pathParametersOrRawUrl;
        } else {
            $this->pathParameters = ['request-raw-url' => $pathParametersOrRawUrl];
        }
    }

    /**
     * Record that a destination agreed to have its opens and clicks tracked, as an `imported`consent collected outside sphericon (a consent banner, an account setting). It is kept in`<channel>.engagement_tracking_granted` and is refused with a conflict over a standingrefusal: only the person can lift one. An observation that occurred before the consentstanding changes nothing and is answered as `superseded`.
     * @param RecordEngagementTrackingInput $body An Engagement tracking consent the customer collected for a Destination (ADR 0120), recorded as `imported`: a grant or a refusal, by the operation it is sent to
     * @param EngagementTrackingGrantsRequestBuilderPostRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<RecordedEngagementTrackingConsent|null>
     * @throws Exception
    */
    public function post(RecordEngagementTrackingInput $body, ?EngagementTrackingGrantsRequestBuilderPostRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toPostRequestInformation($body, $requestConfiguration);
        $errorMappings = [
                '429' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendAsync($requestInfo, [RecordedEngagementTrackingConsent::class, 'createFromDiscriminatorValue'], $errorMappings);
    }

    /**
     * Record that a destination agreed to have its opens and clicks tracked, as an `imported`consent collected outside sphericon (a consent banner, an account setting). It is kept in`<channel>.engagement_tracking_granted` and is refused with a conflict over a standingrefusal: only the person can lift one. An observation that occurred before the consentstanding changes nothing and is answered as `superseded`.
     * @param RecordEngagementTrackingInput $body An Engagement tracking consent the customer collected for a Destination (ADR 0120), recorded as `imported`: a grant or a refusal, by the operation it is sent to
     * @param EngagementTrackingGrantsRequestBuilderPostRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toPostRequestInformation(RecordEngagementTrackingInput $body, ?EngagementTrackingGrantsRequestBuilderPostRequestConfiguration $requestConfiguration = null): RequestInformation {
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
     * @return EngagementTrackingGrantsRequestBuilder
    */
    public function withUrl(string $rawUrl): EngagementTrackingGrantsRequestBuilder {
        return new EngagementTrackingGrantsRequestBuilder($rawUrl, $this->requestAdapter);
    }

}
