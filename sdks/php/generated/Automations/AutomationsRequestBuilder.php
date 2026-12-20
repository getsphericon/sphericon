<?php

namespace Sphericon\Generated\Automations;

use Exception;
use Http\Promise\Promise;
use Microsoft\Kiota\Abstractions\BaseRequestBuilder;
use Microsoft\Kiota\Abstractions\HttpMethod;
use Microsoft\Kiota\Abstractions\RequestAdapter;
use Microsoft\Kiota\Abstractions\RequestInformation;
use Sphericon\Generated\Automations\DryRunHttpStep\DryRunHttpStepRequestBuilder;
use Sphericon\Generated\Automations\Item\WithAutomationItemRequestBuilder;
use Sphericon\Generated\Models\AutomationList;
use Sphericon\Generated\Models\AutomationResource;
use Sphericon\Generated\Models\CreateAutomationInput;
use Sphericon\Generated\Models\ProblemDetails;

/**
 * Builds and executes requests for operations under /automations
*/
class AutomationsRequestBuilder extends BaseRequestBuilder 
{
    /**
     * The dryRunHttpStep property
    */
    public function dryRunHttpStep(): DryRunHttpStepRequestBuilder {
        return new DryRunHttpStepRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * Gets an item from the Sphericon/Generated.automations.item collection
     * @param string $automationId Unique identifier
     * @return WithAutomationItemRequestBuilder
    */
    public function byAutomationId(string $automationId): WithAutomationItemRequestBuilder {
        $urlTplParams = $this->pathParameters;
        $urlTplParams['automationId'] = $automationId;
        return new WithAutomationItemRequestBuilder($urlTplParams, $this->requestAdapter);
    }

    /**
     * Instantiates a new AutomationsRequestBuilder and sets the default values.
     * @param array<string, mixed>|string $pathParametersOrRawUrl Path parameters for the request or a String representing the raw URL.
     * @param RequestAdapter $requestAdapter The request adapter to use to execute the requests.
    */
    public function __construct($pathParametersOrRawUrl, RequestAdapter $requestAdapter) {
        parent::__construct($requestAdapter, [], '{+baseurl}/automations{?archived,cursor,limit}');
        if (is_array($pathParametersOrRawUrl)) {
            $this->pathParameters = $pathParametersOrRawUrl;
        } else {
            $this->pathParameters = ['request-raw-url' => $pathParametersOrRawUrl];
        }
    }

    /**
     * List resources, newest first, a page at a time (ADR 0222)
     * @param AutomationsRequestBuilderGetRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<AutomationList|null>
     * @throws Exception
    */
    public function get(?AutomationsRequestBuilderGetRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toGetRequestInformation($requestConfiguration);
        $errorMappings = [
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendAsync($requestInfo, [AutomationList::class, 'createFromDiscriminatorValue'], $errorMappings);
    }

    /**
     * Create an inactive Automation. Selecting a Segment Trigger also requires segments:read.
     * @param CreateAutomationInput $body Request body for creating an automation (always created inactive)
     * @param AutomationsRequestBuilderPostRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<AutomationResource|null>
     * @throws Exception
    */
    public function post(CreateAutomationInput $body, ?AutomationsRequestBuilderPostRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toPostRequestInformation($body, $requestConfiguration);
        $errorMappings = [
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendAsync($requestInfo, [AutomationResource::class, 'createFromDiscriminatorValue'], $errorMappings);
    }

    /**
     * List resources, newest first, a page at a time (ADR 0222)
     * @param AutomationsRequestBuilderGetRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toGetRequestInformation(?AutomationsRequestBuilderGetRequestConfiguration $requestConfiguration = null): RequestInformation {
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
     * Create an inactive Automation. Selecting a Segment Trigger also requires segments:read.
     * @param CreateAutomationInput $body Request body for creating an automation (always created inactive)
     * @param AutomationsRequestBuilderPostRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toPostRequestInformation(CreateAutomationInput $body, ?AutomationsRequestBuilderPostRequestConfiguration $requestConfiguration = null): RequestInformation {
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
     * @return AutomationsRequestBuilder
    */
    public function withUrl(string $rawUrl): AutomationsRequestBuilder {
        return new AutomationsRequestBuilder($rawUrl, $this->requestAdapter);
    }

}
