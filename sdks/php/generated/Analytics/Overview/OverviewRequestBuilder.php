<?php

namespace Sphericon\Generated\Analytics\Overview;

use Exception;
use Http\Promise\Promise;
use Microsoft\Kiota\Abstractions\BaseRequestBuilder;
use Microsoft\Kiota\Abstractions\HttpMethod;
use Microsoft\Kiota\Abstractions\RequestAdapter;
use Microsoft\Kiota\Abstractions\RequestInformation;
use Sphericon\Generated\Models\AnalyticsOverviewResource;
use Sphericon\Generated\Models\ProblemDetails;

/**
 * Builds and executes requests for operations under /analytics/overview
*/
class OverviewRequestBuilder extends BaseRequestBuilder 
{
    /**
     * Instantiates a new OverviewRequestBuilder and sets the default values.
     * @param array<string, mixed>|string $pathParametersOrRawUrl Path parameters for the request or a String representing the raw URL.
     * @param RequestAdapter $requestAdapter The request adapter to use to execute the requests.
    */
    public function __construct($pathParametersOrRawUrl, RequestAdapter $requestAdapter) {
        parent::__construct($requestAdapter, [], '{+baseurl}/analytics/overview{?from,interval,to}');
        if (is_array($pathParametersOrRawUrl)) {
            $this->pathParameters = $pathParametersOrRawUrl;
        } else {
            $this->pathParameters = ['request-raw-url' => $pathParametersOrRawUrl];
        }
    }

    /**
     * Read how the Workspace did over a period and over as many days just before it: Contacts,revenue, and for each Channel what was sent, opened, clicked, lost and earned. Without dates itis the last 30 days, today included. Never add up or average a rate of two Channels, and tell`revenue`, all the sales, from `attributedRevenue`, the ones messages led to. To compare calendarmonths, ask once for all of them with `interval=month`. Needs the analytics:read scope.
     * @param OverviewRequestBuilderGetRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<AnalyticsOverviewResource|null>
     * @throws Exception
    */
    public function get(?OverviewRequestBuilderGetRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toGetRequestInformation($requestConfiguration);
        $errorMappings = [
                '429' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendAsync($requestInfo, [AnalyticsOverviewResource::class, 'createFromDiscriminatorValue'], $errorMappings);
    }

    /**
     * Read how the Workspace did over a period and over as many days just before it: Contacts,revenue, and for each Channel what was sent, opened, clicked, lost and earned. Without dates itis the last 30 days, today included. Never add up or average a rate of two Channels, and tell`revenue`, all the sales, from `attributedRevenue`, the ones messages led to. To compare calendarmonths, ask once for all of them with `interval=month`. Needs the analytics:read scope.
     * @param OverviewRequestBuilderGetRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toGetRequestInformation(?OverviewRequestBuilderGetRequestConfiguration $requestConfiguration = null): RequestInformation {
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
     * @return OverviewRequestBuilder
    */
    public function withUrl(string $rawUrl): OverviewRequestBuilder {
        return new OverviewRequestBuilder($rawUrl, $this->requestAdapter);
    }

}
