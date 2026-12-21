<?php

namespace Sphericon\Generated\Connections\Item\OrderEvents;

use Microsoft\Kiota\Abstractions\BaseRequestConfiguration;
use Microsoft\Kiota\Abstractions\RequestOption;

/**
 * Configuration for the request such as headers, query parameters, and middleware options.
*/
class OrderEventsRequestBuilderGetRequestConfiguration extends BaseRequestConfiguration 
{
    /**
     * @var OrderEventsRequestBuilderGetQueryParameters|null $queryParameters Request query parameters
    */
    public ?OrderEventsRequestBuilderGetQueryParameters $queryParameters = null;
    
    /**
     * Instantiates a new OrderEventsRequestBuilderGetRequestConfiguration and sets the default values.
     * @param array<string, array<string>|string>|null $headers Request headers
     * @param array<RequestOption>|null $options Request options
     * @param OrderEventsRequestBuilderGetQueryParameters|null $queryParameters Request query parameters
    */
    public function __construct(?array $headers = null, ?array $options = null, ?OrderEventsRequestBuilderGetQueryParameters $queryParameters = null) {
        parent::__construct($headers ?? [], $options ?? []);
        $this->queryParameters = $queryParameters;
    }

    /**
     * Instantiates a new OrderEventsRequestBuilderGetQueryParameters.
     * @param string|null $cursor The `nextCursor` of the page before, opaque; absent for the first page
     * @param int|null $limit Most items on the page: 25 when absent, at most 100; a larger limit is refused
     * @return OrderEventsRequestBuilderGetQueryParameters
    */
    public static function createQueryParameters(?string $cursor = null, ?int $limit = null): OrderEventsRequestBuilderGetQueryParameters {
        return new OrderEventsRequestBuilderGetQueryParameters($cursor, $limit);
    }

}
