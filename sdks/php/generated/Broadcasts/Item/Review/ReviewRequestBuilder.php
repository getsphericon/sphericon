<?php

namespace Sphericon\Generated\Broadcasts\Item\Review;

use Exception;
use Http\Promise\Promise;
use Microsoft\Kiota\Abstractions\BaseRequestBuilder;
use Microsoft\Kiota\Abstractions\HttpMethod;
use Microsoft\Kiota\Abstractions\RequestAdapter;
use Microsoft\Kiota\Abstractions\RequestInformation;
use Sphericon\Generated\Models\BroadcastReview;
use Sphericon\Generated\Models\ProblemDetails;

/**
 * Builds and executes requests for operations under /broadcasts/{broadcastId}/review
*/
class ReviewRequestBuilder extends BaseRequestBuilder 
{
    /**
     * Instantiates a new ReviewRequestBuilder and sets the default values.
     * @param array<string, mixed>|string $pathParametersOrRawUrl Path parameters for the request or a String representing the raw URL.
     * @param RequestAdapter $requestAdapter The request adapter to use to execute the requests.
    */
    public function __construct($pathParametersOrRawUrl, RequestAdapter $requestAdapter) {
        parent::__construct($requestAdapter, [], '{+baseurl}/broadcasts/{broadcastId}/review');
        if (is_array($pathParametersOrRawUrl)) {
            $this->pathParameters = $pathParametersOrRawUrl;
        } else {
            $this->pathParameters = ['request-raw-url' => $pathParametersOrRawUrl];
        }
    }

    /**
     * Read what scheduling the broadcast would approve (ADR 0132, ADR 0272): every author of a change to it since it was last scheduled or sent, the revision that was read on, the `recipients` it would take now (absent while no audience is chosen) and every reason Schedule would refuse it in `refusals`, each with the code Schedule refuses with and the field at fault. A broadcast that cannot be sent is still answered with 200; only an unknown broadcast is a 404. Schedule and Send keep all their own checks. Not send-class: over MCP no mcp:send.
     * @param ReviewRequestBuilderGetRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<BroadcastReview|null>
     * @throws Exception
    */
    public function get(?ReviewRequestBuilderGetRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toGetRequestInformation($requestConfiguration);
        $errorMappings = [
                '429' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendAsync($requestInfo, [BroadcastReview::class, 'createFromDiscriminatorValue'], $errorMappings);
    }

    /**
     * Read what scheduling the broadcast would approve (ADR 0132, ADR 0272): every author of a change to it since it was last scheduled or sent, the revision that was read on, the `recipients` it would take now (absent while no audience is chosen) and every reason Schedule would refuse it in `refusals`, each with the code Schedule refuses with and the field at fault. A broadcast that cannot be sent is still answered with 200; only an unknown broadcast is a 404. Schedule and Send keep all their own checks. Not send-class: over MCP no mcp:send.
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
