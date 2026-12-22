<?php

namespace Sphericon\Generated\Connections\Item\ImportStreams\Item\SyncRuns;

use Microsoft\Kiota\Abstractions\BaseRequestConfiguration;
use Microsoft\Kiota\Abstractions\RequestOption;

/**
 * Configuration for the request such as headers, query parameters, and middleware options.
*/
class SyncRunsRequestBuilderGetRequestConfiguration extends BaseRequestConfiguration 
{
    /**
     * @var SyncRunsRequestBuilderGetQueryParameters|null $queryParameters Request query parameters
    */
    public ?SyncRunsRequestBuilderGetQueryParameters $queryParameters = null;
    
    /**
     * Instantiates a new SyncRunsRequestBuilderGetRequestConfiguration and sets the default values.
     * @param array<string, array<string>|string>|null $headers Request headers
     * @param array<RequestOption>|null $options Request options
     * @param SyncRunsRequestBuilderGetQueryParameters|null $queryParameters Request query parameters
    */
    public function __construct(?array $headers = null, ?array $options = null, ?SyncRunsRequestBuilderGetQueryParameters $queryParameters = null) {
        parent::__construct($headers ?? [], $options ?? []);
        $this->queryParameters = $queryParameters;
    }

    /**
     * Instantiates a new SyncRunsRequestBuilderGetQueryParameters.
     * @param int|null $page The number of the page, from 1: 1 when absent. A page past the last one is empty
     * @param int|null $pageSize Most items on the page: 25 when absent, at most 100; a larger size is refused
     * @return SyncRunsRequestBuilderGetQueryParameters
    */
    public static function createQueryParameters(?int $page = null, ?int $pageSize = null): SyncRunsRequestBuilderGetQueryParameters {
        return new SyncRunsRequestBuilderGetQueryParameters($page, $pageSize);
    }

}
