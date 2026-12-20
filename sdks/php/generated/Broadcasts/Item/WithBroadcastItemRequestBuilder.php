<?php

namespace Sphericon\Generated\Broadcasts\Item;

use Exception;
use Http\Promise\Promise;
use Microsoft\Kiota\Abstractions\BaseRequestBuilder;
use Microsoft\Kiota\Abstractions\HttpMethod;
use Microsoft\Kiota\Abstractions\RequestAdapter;
use Microsoft\Kiota\Abstractions\RequestInformation;
use Sphericon\Generated\Broadcasts\Item\Archive\ArchiveRequestBuilder;
use Sphericon\Generated\Broadcasts\Item\Cancel\CancelRequestBuilder;
use Sphericon\Generated\Broadcasts\Item\Report\ReportRequestBuilder;
use Sphericon\Generated\Broadcasts\Item\Review\ReviewRequestBuilder;
use Sphericon\Generated\Broadcasts\Item\Schedule\ScheduleRequestBuilder;
use Sphericon\Generated\Broadcasts\Item\Segment\SegmentRequestBuilder;
use Sphericon\Generated\Broadcasts\Item\TestSend\TestSendRequestBuilder;
use Sphericon\Generated\Broadcasts\Item\Unarchive\UnarchiveRequestBuilder;
use Sphericon\Generated\Broadcasts\Item\Unschedule\UnscheduleRequestBuilder;
use Sphericon\Generated\Models\ProblemDetails;

/**
 * Builds and executes requests for operations under /broadcasts/{broadcastId}
*/
class WithBroadcastItemRequestBuilder extends BaseRequestBuilder 
{
    /**
     * The archive property
    */
    public function archive(): ArchiveRequestBuilder {
        return new ArchiveRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The cancel property
    */
    public function cancel(): CancelRequestBuilder {
        return new CancelRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The report property
    */
    public function report(): ReportRequestBuilder {
        return new ReportRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The review property
    */
    public function review(): ReviewRequestBuilder {
        return new ReviewRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The schedule property
    */
    public function schedule(): ScheduleRequestBuilder {
        return new ScheduleRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The segment property
    */
    public function segment(): SegmentRequestBuilder {
        return new SegmentRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The testSend property
    */
    public function testSend(): TestSendRequestBuilder {
        return new TestSendRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The unarchive property
    */
    public function unarchive(): UnarchiveRequestBuilder {
        return new UnarchiveRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The unschedule property
    */
    public function unschedule(): UnscheduleRequestBuilder {
        return new UnscheduleRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * Instantiates a new WithBroadcastItemRequestBuilder and sets the default values.
     * @param array<string, mixed>|string $pathParametersOrRawUrl Path parameters for the request or a String representing the raw URL.
     * @param RequestAdapter $requestAdapter The request adapter to use to execute the requests.
    */
    public function __construct($pathParametersOrRawUrl, RequestAdapter $requestAdapter) {
        parent::__construct($requestAdapter, [], '{+baseurl}/broadcasts/{broadcastId}');
        if (is_array($pathParametersOrRawUrl)) {
            $this->pathParameters = $pathParametersOrRawUrl;
        } else {
            $this->pathParameters = ['request-raw-url' => $pathParametersOrRawUrl];
        }
    }

    /**
     * Read a broadcast of any Channel, with its content in its Channel's shape. The answer's `ETag` is its Revision
     * @param WithBroadcastItemRequestBuilderGetRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<BroadcastResource|null>
     * @throws Exception
    */
    public function get(?WithBroadcastItemRequestBuilderGetRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toGetRequestInformation($requestConfiguration);
        $errorMappings = [
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendAsync($requestInfo, [BroadcastResource::class, 'createFromDiscriminatorValue'], $errorMappings);
    }

    /**
     * Update a draft broadcast by JSON Merge Patch (RFC 7396): a field the body leaves out keeps its value and `null` clears it. The body names the broadcast's `channel`, which cannot change (400). Requires `If-Match`. An archived broadcast is a 409, and so is one past draft. The answer's `ETag` is the new Revision
     * @param UpdateBroadcastInput $body Request body for updating a draft broadcast, a JSON Merge Patch (ADR 0222) by the broadcast's `channel`: a field it leaves out keeps its value and `null` clears it
     * @param WithBroadcastItemRequestBuilderPatchRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<BroadcastResource|null>
     * @throws Exception
    */
    public function patch(UpdateBroadcastInput $body, ?WithBroadcastItemRequestBuilderPatchRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toPatchRequestInformation($body, $requestConfiguration);
        $errorMappings = [
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendAsync($requestInfo, [BroadcastResource::class, 'createFromDiscriminatorValue'], $errorMappings);
    }

    /**
     * Read a broadcast of any Channel, with its content in its Channel's shape. The answer's `ETag` is its Revision
     * @param WithBroadcastItemRequestBuilderGetRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toGetRequestInformation(?WithBroadcastItemRequestBuilderGetRequestConfiguration $requestConfiguration = null): RequestInformation {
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
     * Update a draft broadcast by JSON Merge Patch (RFC 7396): a field the body leaves out keeps its value and `null` clears it. The body names the broadcast's `channel`, which cannot change (400). Requires `If-Match`. An archived broadcast is a 409, and so is one past draft. The answer's `ETag` is the new Revision
     * @param UpdateBroadcastInput $body Request body for updating a draft broadcast, a JSON Merge Patch (ADR 0222) by the broadcast's `channel`: a field it leaves out keeps its value and `null` clears it
     * @param WithBroadcastItemRequestBuilderPatchRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toPatchRequestInformation(UpdateBroadcastInput $body, ?WithBroadcastItemRequestBuilderPatchRequestConfiguration $requestConfiguration = null): RequestInformation {
        $requestInfo = new RequestInformation();
        $requestInfo->urlTemplate = $this->urlTemplate;
        $requestInfo->pathParameters = $this->pathParameters;
        $requestInfo->httpMethod = HttpMethod::PATCH;
        if ($requestConfiguration !== null) {
            $requestInfo->addHeaders($requestConfiguration->headers);
            $requestInfo->addRequestOptions(...$requestConfiguration->options);
        }
        $requestInfo->tryAddHeader('Accept', "application/json");
        $requestInfo->setContentFromParsable($this->requestAdapter, "application/merge-patch+json", $body);
        return $requestInfo;
    }

    /**
     * Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
     * @param string $rawUrl The raw URL to use for the request builder.
     * @return WithBroadcastItemRequestBuilder
    */
    public function withUrl(string $rawUrl): WithBroadcastItemRequestBuilder {
        return new WithBroadcastItemRequestBuilder($rawUrl, $this->requestAdapter);
    }

}
