<?php

namespace Sphericon\Generated\Connections\Item\ImportStreams\Item;

use Microsoft\Kiota\Abstractions\BaseRequestBuilder;
use Microsoft\Kiota\Abstractions\RequestAdapter;
use Sphericon\Generated\Connections\Item\ImportStreams\Item\Import\ImportRequestBuilder;
use Sphericon\Generated\Connections\Item\ImportStreams\Item\SyncRuns\SyncRunsRequestBuilder;

/**
 * Builds and executes requests for operations under /connections/{connectionId}/import-streams/{streamId}
*/
class WithStreamItemRequestBuilder extends BaseRequestBuilder 
{
    /**
     * The import property
    */
    public function import(): ImportRequestBuilder {
        return new ImportRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The syncRuns property
    */
    public function syncRuns(): SyncRunsRequestBuilder {
        return new SyncRunsRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * Instantiates a new WithStreamItemRequestBuilder and sets the default values.
     * @param array<string, mixed>|string $pathParametersOrRawUrl Path parameters for the request or a String representing the raw URL.
     * @param RequestAdapter $requestAdapter The request adapter to use to execute the requests.
    */
    public function __construct($pathParametersOrRawUrl, RequestAdapter $requestAdapter) {
        parent::__construct($requestAdapter, [], '{+baseurl}/connections/{connectionId}/import-streams/{streamId}');
        if (is_array($pathParametersOrRawUrl)) {
            $this->pathParameters = $pathParametersOrRawUrl;
        } else {
            $this->pathParameters = ['request-raw-url' => $pathParametersOrRawUrl];
        }
    }

}
