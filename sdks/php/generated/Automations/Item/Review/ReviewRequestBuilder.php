<?php

namespace Sphericon\Generated\Automations\Item\Review;

use Exception;
use Http\Promise\Promise;
use Microsoft\Kiota\Abstractions\BaseRequestBuilder;
use Microsoft\Kiota\Abstractions\HttpMethod;
use Microsoft\Kiota\Abstractions\RequestAdapter;
use Microsoft\Kiota\Abstractions\RequestInformation;
use Sphericon\Generated\Models\AutomationDraftReview;
use Sphericon\Generated\Models\ProblemDetails;

/**
 * Builds and executes requests for operations under /automations/{automationId}/review
*/
class ReviewRequestBuilder extends BaseRequestBuilder 
{
    /**
     * Instantiates a new ReviewRequestBuilder and sets the default values.
     * @param array<string, mixed>|string $pathParametersOrRawUrl Path parameters for the request or a String representing the raw URL.
     * @param RequestAdapter $requestAdapter The request adapter to use to execute the requests.
    */
    public function __construct($pathParametersOrRawUrl, RequestAdapter $requestAdapter) {
        parent::__construct($requestAdapter, [], '{+baseurl}/automations/{automationId}/review');
        if (is_array($pathParametersOrRawUrl)) {
            $this->pathParameters = $pathParametersOrRawUrl;
        } else {
            $this->pathParameters = ['request-raw-url' => $pathParametersOrRawUrl];
        }
    }

    /**
     * Read what publishing the automation would approve (ADR 0132): every author of a change to its draft since it was last published, every host its messages reach and the host of every HTTP step URL the draft adds, and the revision that was read on. Publish does not need it read, but it is refused as Publish would refuse the draft, with the same problem and field (ADR 0203). Not send-class: over MCP no mcp:send. Needs the automations:read scope.
     * @param ReviewRequestBuilderGetRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<AutomationDraftReview|null>
     * @throws Exception
    */
    public function get(?ReviewRequestBuilderGetRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toGetRequestInformation($requestConfiguration);
        $errorMappings = [
                '429' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendAsync($requestInfo, [AutomationDraftReview::class, 'createFromDiscriminatorValue'], $errorMappings);
    }

    /**
     * Read what publishing the automation would approve (ADR 0132): every author of a change to its draft since it was last published, every host its messages reach and the host of every HTTP step URL the draft adds, and the revision that was read on. Publish does not need it read, but it is refused as Publish would refuse the draft, with the same problem and field (ADR 0203). Not send-class: over MCP no mcp:send. Needs the automations:read scope.
     * @param ReviewRequestBuilderGetRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toGetRequestInformation(?ReviewRequestBuilderGetRequestConfiguration $requestConfiguration = null): RequestInformation {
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
     * @return ReviewRequestBuilder
    */
    public function withUrl(string $rawUrl): ReviewRequestBuilder {
        return new ReviewRequestBuilder($rawUrl, $this->requestAdapter);
    }

}
