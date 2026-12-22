<?php

namespace Sphericon\Generated\TelegramBroadcasts\Item\Segment;

use Exception;
use Http\Promise\Promise;
use Microsoft\Kiota\Abstractions\BaseRequestBuilder;
use Microsoft\Kiota\Abstractions\HttpMethod;
use Microsoft\Kiota\Abstractions\RequestAdapter;
use Microsoft\Kiota\Abstractions\RequestInformation;
use Sphericon\Generated\Models\BroadcastSummary;
use Sphericon\Generated\Models\ProblemDetails;
use Sphericon\Generated\Models\SetBroadcastSegmentInput;

/**
 * Builds and executes requests for operations under /telegram-broadcasts/{broadcastId}/segment
*/
class SegmentRequestBuilder extends BaseRequestBuilder 
{
    /**
     * Instantiates a new SegmentRequestBuilder and sets the default values.
     * @param array<string, mixed>|string $pathParametersOrRawUrl Path parameters for the request or a String representing the raw URL.
     * @param RequestAdapter $requestAdapter The request adapter to use to execute the requests.
    */
    public function __construct($pathParametersOrRawUrl, RequestAdapter $requestAdapter) {
        parent::__construct($requestAdapter, [], '{+baseurl}/telegram-broadcasts/{broadcastId}/segment');
        if (is_array($pathParametersOrRawUrl)) {
            $this->pathParameters = $pathParametersOrRawUrl;
        } else {
            $this->pathParameters = ['request-raw-url' => $pathParametersOrRawUrl];
        }
    }

    /**
     * Clear the Segment of a draft broadcast, which leaves its audience to be chosen again: Send and Schedule refuse it with 400 until a Segment is set. Requires `If-Match`. Clearing a cleared Segment changes nothing. An archived broadcast is a 409.
     * @param SegmentRequestBuilderDeleteRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<void|null>
     * @throws Exception
    */
    public function delete(?SegmentRequestBuilderDeleteRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toDeleteRequestInformation($requestConfiguration);
        $errorMappings = [
                '412' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
                '428' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
                '429' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendNoContentAsync($requestInfo, $errorMappings);
    }

    /**
     * Read the Segment the broadcast goes to: the broadcast's summary, whose `segment` is null while its audience is not chosen. The answer's `ETag` is its Revision
     * @param SegmentRequestBuilderGetRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<BroadcastSummary|null>
     * @throws Exception
    */
    public function get(?SegmentRequestBuilderGetRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toGetRequestInformation($requestConfiguration);
        $errorMappings = [
                '429' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendAsync($requestInfo, [BroadcastSummary::class, 'createFromDiscriminatorValue'], $errorMappings);
    }

    /**
     * Set the Segment of a draft broadcast, which chooses its audience. Does not send. Requires `If-Match`. An archived broadcast is a 409.
     * @param SetBroadcastSegmentInput $body Request body for setting a broadcast's Segment. The broadcast's Revision is the request's `If-Match`.
     * @param SegmentRequestBuilderPutRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<BroadcastSummary|null>
     * @throws Exception
    */
    public function put(SetBroadcastSegmentInput $body, ?SegmentRequestBuilderPutRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toPutRequestInformation($body, $requestConfiguration);
        $errorMappings = [
                '412' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
                '428' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
                '429' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendAsync($requestInfo, [BroadcastSummary::class, 'createFromDiscriminatorValue'], $errorMappings);
    }

    /**
     * Clear the Segment of a draft broadcast, which leaves its audience to be chosen again: Send and Schedule refuse it with 400 until a Segment is set. Requires `If-Match`. Clearing a cleared Segment changes nothing. An archived broadcast is a 409.
     * @param SegmentRequestBuilderDeleteRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toDeleteRequestInformation(?SegmentRequestBuilderDeleteRequestConfiguration $requestConfiguration = null): RequestInformation {
        $requestInfo = new RequestInformation();
        $requestInfo->urlTemplate = $this->urlTemplate;
        $requestInfo->pathParameters = $this->pathParameters;
        $requestInfo->httpMethod = HttpMethod::DELETE;
        if ($requestConfiguration !== null) {
            $requestInfo->addHeaders($requestConfiguration->headers);
            $requestInfo->addRequestOptions(...$requestConfiguration->options);
        }
        $requestInfo->tryAddHeader('Accept', "application/problem+json");
        return $requestInfo;
    }

    /**
     * Read the Segment the broadcast goes to: the broadcast's summary, whose `segment` is null while its audience is not chosen. The answer's `ETag` is its Revision
     * @param SegmentRequestBuilderGetRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toGetRequestInformation(?SegmentRequestBuilderGetRequestConfiguration $requestConfiguration = null): RequestInformation {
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
     * Set the Segment of a draft broadcast, which chooses its audience. Does not send. Requires `If-Match`. An archived broadcast is a 409.
     * @param SetBroadcastSegmentInput $body Request body for setting a broadcast's Segment. The broadcast's Revision is the request's `If-Match`.
     * @param SegmentRequestBuilderPutRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toPutRequestInformation(SetBroadcastSegmentInput $body, ?SegmentRequestBuilderPutRequestConfiguration $requestConfiguration = null): RequestInformation {
        $requestInfo = new RequestInformation();
        $requestInfo->urlTemplate = $this->urlTemplate;
        $requestInfo->pathParameters = $this->pathParameters;
        $requestInfo->httpMethod = HttpMethod::PUT;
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
     * @return SegmentRequestBuilder
    */
    public function withUrl(string $rawUrl): SegmentRequestBuilder {
        return new SegmentRequestBuilder($rawUrl, $this->requestAdapter);
    }

}
