<?php

namespace Sphericon\Generated\Connections\Item\ImportStreams\Item\SyncRuns;

use Exception;
use Http\Promise\Promise;
use Microsoft\Kiota\Abstractions\BaseRequestBuilder;
use Microsoft\Kiota\Abstractions\HttpMethod;
use Microsoft\Kiota\Abstractions\RequestAdapter;
use Microsoft\Kiota\Abstractions\RequestInformation;
use Sphericon\Generated\Models\ProblemDetails;
use Sphericon\Generated\Models\SyncRunPage;

/**
 * Builds and executes requests for operations under /connections/{connectionId}/import-streams/{streamId}/sync-runs
*/
class SyncRunsRequestBuilder extends BaseRequestBuilder 
{
    /**
     * Instantiates a new SyncRunsRequestBuilder and sets the default values.
     * @param array<string, mixed>|string $pathParametersOrRawUrl Path parameters for the request or a String representing the raw URL.
     * @param RequestAdapter $requestAdapter The request adapter to use to execute the requests.
    */
    public function __construct($pathParametersOrRawUrl, RequestAdapter $requestAdapter) {
        parent::__construct($requestAdapter, [], '{+baseurl}/connections/{connectionId}/import-streams/{streamId}/sync-runs{?page,pageSize}');
        if (is_array($pathParametersOrRawUrl)) {
            $this->pathParameters = $pathParametersOrRawUrl;
        } else {
            $this->pathParameters = ['request-raw-url' => $pathParametersOrRawUrl];
        }
    }

    /**
     * List the Sync runs of a stream, newest first: its imports and its reconciliations (ADR 0350). A run is removed 30 days after it finished. A stream of customers also takes `contacts:import` and a stream of Events `events:write`.
     * @param SyncRunsRequestBuilderGetRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<SyncRunPage|null>
     * @throws Exception
    */
    public function get(?SyncRunsRequestBuilderGetRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toGetRequestInformation($requestConfiguration);
        $errorMappings = [
                '429' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendAsync($requestInfo, [SyncRunPage::class, 'createFromDiscriminatorValue'], $errorMappings);
    }

    /**
     * List the Sync runs of a stream, newest first: its imports and its reconciliations (ADR 0350). A run is removed 30 days after it finished. A stream of customers also takes `contacts:import` and a stream of Events `events:write`.
     * @param SyncRunsRequestBuilderGetRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toGetRequestInformation(?SyncRunsRequestBuilderGetRequestConfiguration $requestConfiguration = null): RequestInformation {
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
     * @return SyncRunsRequestBuilder
    */
    public function withUrl(string $rawUrl): SyncRunsRequestBuilder {
        return new SyncRunsRequestBuilder($rawUrl, $this->requestAdapter);
    }

}
