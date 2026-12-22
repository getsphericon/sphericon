<?php

namespace Sphericon\Generated\Tokens;

use Microsoft\Kiota\Abstractions\BaseRequestConfiguration;
use Microsoft\Kiota\Abstractions\RequestOption;

/**
 * Configuration for the request such as headers, query parameters, and middleware options.
*/
class TokensRequestBuilderGetRequestConfiguration extends BaseRequestConfiguration 
{
    /**
     * @var TokensRequestBuilderGetQueryParameters|null $queryParameters Request query parameters
    */
    public ?TokensRequestBuilderGetQueryParameters $queryParameters = null;
    
    /**
     * Instantiates a new TokensRequestBuilderGetRequestConfiguration and sets the default values.
     * @param array<string, array<string>|string>|null $headers Request headers
     * @param array<RequestOption>|null $options Request options
     * @param TokensRequestBuilderGetQueryParameters|null $queryParameters Request query parameters
    */
    public function __construct(?array $headers = null, ?array $options = null, ?TokensRequestBuilderGetQueryParameters $queryParameters = null) {
        parent::__construct($headers ?? [], $options ?? []);
        $this->queryParameters = $queryParameters;
    }

    /**
     * Instantiates a new TokensRequestBuilderGetQueryParameters.
     * @param int|null $page The number of the page, from 1: 1 when absent. A page past the last one is empty
     * @param int|null $pageSize Most items on the page: 25 when absent, at most 100; a larger size is refused
     * @return TokensRequestBuilderGetQueryParameters
    */
    public static function createQueryParameters(?int $page = null, ?int $pageSize = null): TokensRequestBuilderGetQueryParameters {
        return new TokensRequestBuilderGetQueryParameters($page, $pageSize);
    }

}
