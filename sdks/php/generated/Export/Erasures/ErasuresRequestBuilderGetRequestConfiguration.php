<?php

namespace Sphericon\Generated\Export\Erasures;

use Microsoft\Kiota\Abstractions\BaseRequestConfiguration;
use Microsoft\Kiota\Abstractions\RequestOption;

/**
 * Configuration for the request such as headers, query parameters, and middleware options.
*/
class ErasuresRequestBuilderGetRequestConfiguration extends BaseRequestConfiguration 
{
    /**
     * @var ErasuresRequestBuilderGetQueryParameters|null $queryParameters Request query parameters
    */
    public ?ErasuresRequestBuilderGetQueryParameters $queryParameters = null;
    
    /**
     * Instantiates a new ErasuresRequestBuilderGetRequestConfiguration and sets the default values.
     * @param array<string, array<string>|string>|null $headers Request headers
     * @param array<RequestOption>|null $options Request options
     * @param ErasuresRequestBuilderGetQueryParameters|null $queryParameters Request query parameters
    */
    public function __construct(?array $headers = null, ?array $options = null, ?ErasuresRequestBuilderGetQueryParameters $queryParameters = null) {
        parent::__construct($headers ?? [], $options ?? []);
        $this->queryParameters = $queryParameters;
    }

    /**
     * Instantiates a new ErasuresRequestBuilderGetQueryParameters.
     * @param string|null $cursor Cursor from the `X-Next-Cursor` header of a previous page; empty reads from the beginning
     * @param int|null $limit Page size
     * @return ErasuresRequestBuilderGetQueryParameters
    */
    public static function createQueryParameters(?string $cursor = null, ?int $limit = null): ErasuresRequestBuilderGetQueryParameters {
        return new ErasuresRequestBuilderGetQueryParameters($cursor, $limit);
    }

}
