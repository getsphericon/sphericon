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
     * @param string|null $cursor The `nextCursor` of the page before, opaque; absent for the first page
     * @param int|null $limit Most items on the page: 25 when absent, at most 100; a larger limit is refused
     * @return FiringsRequestBuilderGetQueryParameters
    */
    public static function createQueryParameters(?string $cursor = null, ?int $limit = null): FiringsRequestBuilderGetQueryParameters {
        return new FiringsRequestBuilderGetQueryParameters($cursor, $limit);
    }

}
