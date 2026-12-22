<?php

namespace Sphericon\Generated\HttpStepPreviews;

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
 * Builds and executes requests for operations under /http-step-previews
*/
class HttpStepPreviewsRequestBuilder extends BaseRequestBuilder 
{
    /**
     * Instantiates a new HttpStepPreviewsRequestBuilder and sets the default values.
     * @param array<string, mixed>|string $pathParametersOrRawUrl Path parameters for the request or a String representing the raw URL.
     * @param RequestAdapter $requestAdapter The request adapter to use to execute the requests.
    */
    public function __construct($pathParametersOrRawUrl, RequestAdapter $requestAdapter) {
        parent::__construct($requestAdapter, [], '{+baseurl}/http-step-previews');
        if (is_array($pathParametersOrRawUrl)) {
            $this->pathParameters = $pathParametersOrRawUrl;
        } else {
            $this->pathParameters = ['request-raw-url' => $pathParametersOrRawUrl];
        }
    }

    /**
     * Render an HTTP step's body for a Contact and validate it, calling nothing
     * @param DryRunHttpStepInput $body Request body for rendering an HTTP step's body for a Contact
     * @param HttpStepPreviewsRequestBuilderPostRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<DryRunHttpStepResult|null>
     * @throws Exception
    */
    public function post(DryRunHttpStepInput $body, ?HttpStepPreviewsRequestBuilderPostRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toPostRequestInformation($body, $requestConfiguration);
        $errorMappings = [
                '429' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendAsync($requestInfo, [DryRunHttpStepResult::class, 'createFromDiscriminatorValue'], $errorMappings);
    }

    /**
     * Render an HTTP step's body for a Contact and validate it, calling nothing
     * @param DryRunHttpStepInput $body Request body for rendering an HTTP step's body for a Contact
     * @param HttpStepPreviewsRequestBuilderPostRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toPostRequestInformation(DryRunHttpStepInput $body, ?HttpStepPreviewsRequestBuilderPostRequestConfiguration $requestConfiguration = null): RequestInformation {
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
     * @return HttpStepPreviewsRequestBuilder
    */
    public function withUrl(string $rawUrl): HttpStepPreviewsRequestBuilder {
        return new HttpStepPreviewsRequestBuilder($rawUrl, $this->requestAdapter);
    }

}
