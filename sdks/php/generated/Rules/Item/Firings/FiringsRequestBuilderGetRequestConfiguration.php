<?php

namespace Sphericon\Generated\Rules\Item\Firings;

use Microsoft\Kiota\Abstractions\BaseRequestConfiguration;
use Microsoft\Kiota\Abstractions\RequestOption;

/**
 * Configuration for the request such as headers, query parameters, and middleware options.
*/
class FiringsRequestBuilderGetRequestConfiguration extends BaseRequestConfiguration 
{
    /**
     * @var FiringsRequestBuilderGetQueryParameters|null $queryParameters Request query parameters
    */
    public ?FiringsRequestBuilderGetQueryParameters $queryParameters = null;
    
    /**
     * Instantiates a new FiringsRequestBuilderGetRequestConfiguration and sets the default values.
     * @param array<string, array<string>|string>|null $headers Request headers
     * @param array<RequestOption>|null $options Request options
     * @param FiringsRequestBuilderGetQueryParameters|null $queryParameters Request query parameters
    */
    public function __construct(?array $headers = null, ?array $options = null, ?FiringsRequestBuilderGetQueryParameters $queryParameters = null) {
        parent::__construct($headers ?? [], $options ?? []);
        $this->queryParameters = $queryParameters;
    }

    /**
     * Instantiates a new FiringsRequestBuilderGetQueryParameters.
     * @param int|null $page Page number (1-based)
     * @param int|null $pageSize Page size
     * @return FiringsRequestBuilderGetQueryParameters
    */
    public static function createQueryParameters(?int $page = null, ?int $pageSize = null): FiringsRequestBuilderGetQueryParameters {
        return new FiringsRequestBuilderGetQueryParameters($page, $pageSize);
    }

}
