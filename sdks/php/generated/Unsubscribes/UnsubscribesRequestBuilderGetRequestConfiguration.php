<?php

namespace Sphericon\Generated\Unsubscribes;

use Microsoft\Kiota\Abstractions\BaseRequestConfiguration;
use Microsoft\Kiota\Abstractions\RequestOption;

/**
 * Configuration for the request such as headers, query parameters, and middleware options.
*/
class UnsubscribesRequestBuilderGetRequestConfiguration extends BaseRequestConfiguration 
{
    /**
     * @var UnsubscribesRequestBuilderGetQueryParameters|null $queryParameters Request query parameters
    */
    public ?UnsubscribesRequestBuilderGetQueryParameters $queryParameters = null;
    
    /**
     * Instantiates a new UnsubscribesRequestBuilderGetRequestConfiguration and sets the default values.
     * @param array<string, array<string>|string>|null $headers Request headers
     * @param array<RequestOption>|null $options Request options
     * @param UnsubscribesRequestBuilderGetQueryParameters|null $queryParameters Request query parameters
    */
    public function __construct(?array $headers = null, ?array $options = null, ?UnsubscribesRequestBuilderGetQueryParameters $queryParameters = null) {
        parent::__construct($headers ?? [], $options ?? []);
        $this->queryParameters = $queryParameters;
    }

    /**
     * Instantiates a new UnsubscribesRequestBuilderGetQueryParameters.
     * @param string|null $cursor The `nextCursor` of the page before, opaque; absent for the first page
     * @param int|null $limit Most items on the page: 25 when absent, at most 100; a larger limit is refused
     * @return UnsubscribesRequestBuilderGetQueryParameters
    */
    public static function createQueryParameters(?string $cursor = null, ?int $limit = null): UnsubscribesRequestBuilderGetQueryParameters {
        return new UnsubscribesRequestBuilderGetQueryParameters($cursor, $limit);
    }

}
