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
     * @param string|null $before The cursor from the previous page, omitted for the first page.
     * @return OrderEventsRequestBuilderGetQueryParameters
    */
    public static function createQueryParameters(?string $before = null): OrderEventsRequestBuilderGetQueryParameters {
        return new OrderEventsRequestBuilderGetQueryParameters($before);
    }

}
