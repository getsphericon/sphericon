<?php

namespace Sphericon\Generated\Automations\Item\Report;

use Exception;
use Http\Promise\Promise;
use Microsoft\Kiota\Abstractions\BaseRequestBuilder;
use Microsoft\Kiota\Abstractions\HttpMethod;
use Microsoft\Kiota\Abstractions\RequestAdapter;
use Microsoft\Kiota\Abstractions\RequestInformation;
use Sphericon\Generated\Models\AutomationReport;
use Sphericon\Generated\Models\ProblemDetails;

/**
 * Builds and executes requests for operations under /automations/{automationId}/report
*/
class ReportRequestBuilder extends BaseRequestBuilder 
{
    /**
     * Instantiates a new ReportRequestBuilder and sets the default values.
     * @param array<string, mixed>|string $pathParametersOrRawUrl Path parameters for the request or a String representing the raw URL.
     * @param RequestAdapter $requestAdapter The request adapter to use to execute the requests.
    */
    public function __construct($pathParametersOrRawUrl, RequestAdapter $requestAdapter) {
        parent::__construct($requestAdapter, [], '{+baseurl}/automations/{automationId}/report{?from,to,version}');
        if (is_array($pathParametersOrRawUrl)) {
            $this->pathParameters = $pathParametersOrRawUrl;
        } else {
            $this->pathParameters = ['request-raw-url' => $pathParametersOrRawUrl];
        }
    }

    /**
     * Read the report: the engagement of the automation's emails over its whole history, the ordersand revenue credited to it and its Revenue per recipient, and its results over a period of Report days in the Workspace time zone (entered, completed,goal_reached, exited and failed enrollments, their average duration and the revenue credited),each with the period just before it, and each Split of a version (the live one by default) withits paths compared with the first on the goal rate (ADR 0192). Needs the automations:read scope.
     * @param ReportRequestBuilderGetRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<AutomationReport|null>
     * @throws Exception
    */
    public function get(?ReportRequestBuilderGetRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toGetRequestInformation($requestConfiguration);
        $errorMappings = [
                '429' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendAsync($requestInfo, [AutomationReport::class, 'createFromDiscriminatorValue'], $errorMappings);
    }

    /**
     * Read the report: the engagement of the automation's emails over its whole history, the ordersand revenue credited to it and its Revenue per recipient, and its results over a period of Report days in the Workspace time zone (entered, completed,goal_reached, exited and failed enrollments, their average duration and the revenue credited),each with the period just before it, and each Split of a version (the live one by default) withits paths compared with the first on the goal rate (ADR 0192). Needs the automations:read scope.
     * @param ReportRequestBuilderGetRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toGetRequestInformation(?ReportRequestBuilderGetRequestConfiguration $requestConfiguration = null): RequestInformation {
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
     * @return ReportRequestBuilder
    */
    public function withUrl(string $rawUrl): ReportRequestBuilder {
        return new ReportRequestBuilder($rawUrl, $this->requestAdapter);
    }

}
