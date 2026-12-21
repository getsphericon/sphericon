<?php

namespace Sphericon\Generated\Broadcasts;

use Microsoft\Kiota\Abstractions\BaseRequestConfiguration;
use Microsoft\Kiota\Abstractions\RequestOption;
use Sphericon\Generated\Models\BroadcastChannel;

/**
 * Configuration for the request such as headers, query parameters, and middleware options.
*/
class BroadcastsRequestBuilderGetRequestConfiguration extends BaseRequestConfiguration 
{
    /**
     * @var BroadcastsRequestBuilderGetQueryParameters|null $queryParameters Request query parameters
    */
    public ?BroadcastsRequestBuilderGetQueryParameters $queryParameters = null;
    
    /**
     * Instantiates a new BroadcastsRequestBuilderGetRequestConfiguration and sets the default values.
     * @param array<string, array<string>|string>|null $headers Request headers
     * @param array<RequestOption>|null $options Request options
     * @param BroadcastsRequestBuilderGetQueryParameters|null $queryParameters Request query parameters
    */
    public function __construct(?array $headers = null, ?array $options = null, ?BroadcastsRequestBuilderGetQueryParameters $queryParameters = null) {
        parent::__construct($headers ?? [], $options ?? []);
        $this->queryParameters = $queryParameters;
    }

    /**
     * Instantiates a new BroadcastsRequestBuilderGetQueryParameters.
     * @param bool|null $archived true lists the archived broadcasts instead of the kept ones; the default hides them
     * @param BroadcastChannel|null $channel Only the broadcasts on this Channel; every Channel when absent
     * @param int|null $page The number of the page, from 1: 1 when absent. A page past the last one is empty
     * @param int|null $pageSize Most items on the page: 25 when absent, at most 100; a larger size is refused
     * @return BroadcastsRequestBuilderGetQueryParameters
    */
    public static function createQueryParameters(?bool $archived = null, ?BroadcastChannel $channel = null, ?int $page = null, ?int $pageSize = null): BroadcastsRequestBuilderGetQueryParameters {
        return new BroadcastsRequestBuilderGetQueryParameters($archived, $channel, $page, $pageSize);
    }

}
