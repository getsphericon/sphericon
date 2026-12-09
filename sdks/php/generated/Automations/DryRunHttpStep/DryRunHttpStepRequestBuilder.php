<?php

namespace Sphericon\Generated\Automations\DryRunHttpStep;

use Exception;
use Http\Promise\Promise;
use Microsoft\Kiota\Abstractions\BaseRequestBuilder;
use Microsoft\Kiota\Abstractions\HttpMethod;
use Microsoft\Kiota\Abstractions\RequestAdapter;
use Microsoft\Kiota\Abstractions\RequestInformation;
use Sphericon\Generated\Models\DryRunHttpStepInput;
use Sphericon\Generated\Models\DryRunHttpStepResult;
use Sphericon\Generated\Models\ProblemDetails;

/**
 * Builds and executes requests for operations under /automations/dry-run-http-step
*/
class DryRunHttpStepRequestBuilder extends BaseRequestBuilder 
{
    /**
     * Instantiates a new DryRunHttpStepRequestBuilder and sets the default values.
     * @param array<string, mixed>|string $pathParametersOrRawUrl Path parameters for the request or a String representing the raw URL.
     * @param RequestAdapter $requestAdapter The request adapter to use to execute the requests.
    */
    public function __construct($pathParametersOrRawUrl, RequestAdapter $requestAdapter) {
        parent::__construct($requestAdapter, [], '{+baseurl}/automations/dry-run-http-step');
        if (is_array($pathParametersOrRawUrl)) {
            $this->pathParameters = $pathParametersOrRawUrl;
        } else {
            $this->pathParameters = ['request-raw-url' => $pathParametersOrRawUrl];
        }
    }

    /**
     * Render an HTTP step's body for a Contact and validate it, calling nothing
     * @param DryRunHttpStepInput $body Request body for rendering an HTTP step's body for a Contact
     * @param DryRunHttpStepRequestBuilderPostRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<DryRunHttpStepResult|null>
     * @throws Exception
    */
    public function post(DryRunHttpStepInput $body, ?DryRunHttpStepRequestBuilderPostRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toPostRequestInformation($body, $requestConfiguration);
        $errorMappings = [
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendAsync($requestInfo, [DryRunHttpStepResult::class, 'createFromDiscriminatorValue'], $errorMappings);
    }

    /**
     * Render an HTTP step's body for a Contact and validate it, calling nothing
     * @param DryRunHttpStepInput $body Request body for rendering an HTTP step's body for a Contact
     * @param DryRunHttpStepRequestBuilderPostRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toPostRequestInformation(DryRunHttpStepInput $body, ?DryRunHttpStepRequestBuilderPostRequestConfiguration $requestConfiguration = null): RequestInformation {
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
     * @return DryRunHttpStepRequestBuilder
    */
    public function withUrl(string $rawUrl): DryRunHttpStepRequestBuilder {
        return new DryRunHttpStepRequestBuilder($rawUrl, $this->requestAdapter);
    }

}
