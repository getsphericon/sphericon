<?php

namespace Sphericon\Generated\Export\Removals;

use Microsoft\Kiota\Abstractions\BaseRequestConfiguration;
use Microsoft\Kiota\Abstractions\RequestOption;

/**
 * Configuration for the request such as headers, query parameters, and middleware options.
*/
class RemovalsRequestBuilderGetRequestConfiguration extends BaseRequestConfiguration 
{
    /**
     * @var RemovalsRequestBuilderGetQueryParameters|null $queryParameters Request query parameters
    */
    public ?RemovalsRequestBuilderGetQueryParameters $queryParameters = null;
    
    /**
     * Instantiates a new RemovalsRequestBuilderGetRequestConfiguration and sets the default values.
     * @param array<string, array<string>|string>|null $headers Request headers
     * @param array<RequestOption>|null $options Request options
     * @param RemovalsRequestBuilderGetQueryParameters|null $queryParameters Request query parameters
    */
    public function __construct(?array $headers = null, ?array $options = null, ?RemovalsRequestBuilderGetQueryParameters $queryParameters = null) {
        parent::__construct($headers ?? [], $options ?? []);
        $this->queryParameters = $queryParameters;
    }

    /**
     * Instantiates a new RemovalsRequestBuilderGetQueryParameters.
     * @param string|null $cursor Cursor from the `X-Next-Cursor` header of a previous page; empty reads from the beginning
     * @param int|null $limit Page size
     * @return RemovalsRequestBuilderGetQueryParameters
    */
    public static function createQueryParameters(?string $cursor = null, ?int $limit = null): RemovalsRequestBuilderGetQueryParameters {
        return new RemovalsRequestBuilderGetQueryParameters($cursor, $limit);
    }

}
