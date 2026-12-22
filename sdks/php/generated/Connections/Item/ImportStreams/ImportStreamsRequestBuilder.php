<?php

namespace Sphericon\Generated\Connections\Item\ImportStreams;

use Microsoft\Kiota\Abstractions\BaseRequestBuilder;
use Microsoft\Kiota\Abstractions\RequestAdapter;
use Sphericon\Generated\Connections\Item\ImportStreams\Item\WithStreamItemRequestBuilder;

/**
 * Builds and executes requests for operations under /connections/{connectionId}/import-streams
*/
class ImportStreamsRequestBuilder extends BaseRequestBuilder 
{
    /**
     * Gets an item from the Sphericon/Generated.connections.item.importStreams.item collection
     * @param string $streamId Stable Import stream identifier declared by the Data source.
     * @return WithStreamItemRequestBuilder
    */
    public function byStreamId(string $streamId): WithStreamItemRequestBuilder {
        $urlTplParams = $this->pathParameters;
        $urlTplParams['streamId'] = $streamId;
        return new WithStreamItemRequestBuilder($urlTplParams, $this->requestAdapter);
    }

    /**
     * Instantiates a new ImportStreamsRequestBuilder and sets the default values.
     * @param array<string, mixed>|string $pathParametersOrRawUrl Path parameters for the request or a String representing the raw URL.
     * @param RequestAdapter $requestAdapter The request adapter to use to execute the requests.
    */
    public function __construct($pathParametersOrRawUrl, RequestAdapter $requestAdapter) {
        parent::__construct($requestAdapter, [], '{+baseurl}/connections/{connectionId}/import-streams');
        if (is_array($pathParametersOrRawUrl)) {
            $this->pathParameters = $pathParametersOrRawUrl;
        } else {
            $this->pathParameters = ['request-raw-url' => $pathParametersOrRawUrl];
        }
    }

}
