<?php

namespace Sphericon\Generated\Workspace\ControlGroupReport;

use Exception;
use Http\Promise\Promise;
use Microsoft\Kiota\Abstractions\BaseRequestBuilder;
use Microsoft\Kiota\Abstractions\HttpMethod;
use Microsoft\Kiota\Abstractions\RequestAdapter;
use Microsoft\Kiota\Abstractions\RequestInformation;
use Sphericon\Generated\Models\ControlGroupReport;
use Sphericon\Generated\Models\ProblemDetails;

/**
 * Builds and executes requests for operations under /workspace/control-group-report
*/
class ControlGroupReportRequestBuilder extends BaseRequestBuilder 
{
    /**
     * Instantiates a new ControlGroupReportRequestBuilder and sets the default values.
     * @param array<string, mixed>|string $pathParametersOrRawUrl Path parameters for the request or a String representing the raw URL.
     * @param RequestAdapter $requestAdapter The request adapter to use to execute the requests.
    */
    public function __construct($pathParametersOrRawUrl, RequestAdapter $requestAdapter) {
        parent::__construct($requestAdapter, [], '{+baseurl}/workspace/control-group-report');
        if (is_array($pathParametersOrRawUrl)) {
            $this->pathParameters = $pathParametersOrRawUrl;
        } else {
            $this->pathParameters = ['request-raw-url' => $pathParametersOrRawUrl];
        }
    }

    /**
     * Read the Control group report (ADR 0163): per period, the Contacts held back from everymarketing message and the rest, their net revenue per Contact, the share of them that orderedand their Orders per Contact, with each difference (the rest's minus the Control group's) andits 95% confidence interval. Use it, not credited revenue, to tell what the marketing adds: acredited Order may have come anyway. Empty while the Control group was never on; only a personturns it on, resets it or changes its share, in the console.
     * @param ControlGroupReportRequestBuilderGetRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<ControlGroupReport|null>
     * @throws Exception
    */
    public function get(?ControlGroupReportRequestBuilderGetRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toGetRequestInformation($requestConfiguration);
        $errorMappings = [
                '429' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendAsync($requestInfo, [ControlGroupReport::class, 'createFromDiscriminatorValue'], $errorMappings);
    }

    /**
     * Read the Control group report (ADR 0163): per period, the Contacts held back from everymarketing message and the rest, their net revenue per Contact, the share of them that orderedand their Orders per Contact, with each difference (the rest's minus the Control group's) andits 95% confidence interval. Use it, not credited revenue, to tell what the marketing adds: acredited Order may have come anyway. Empty while the Control group was never on; only a personturns it on, resets it or changes its share, in the console.
     * @param ControlGroupReportRequestBuilderGetRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toGetRequestInformation(?ControlGroupReportRequestBuilderGetRequestConfiguration $requestConfiguration = null): RequestInformation {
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
     * @return ControlGroupReportRequestBuilder
    */
    public function withUrl(string $rawUrl): ControlGroupReportRequestBuilder {
        return new ControlGroupReportRequestBuilder($rawUrl, $this->requestAdapter);
    }

}
