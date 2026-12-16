<?php

namespace Sphericon\Generated\Topics;

use Microsoft\Kiota\Abstractions\BaseRequestConfiguration;
use Microsoft\Kiota\Abstractions\RequestOption;

/**
 * Configuration for the request such as headers, query parameters, and middleware options.
*/
class TopicsRequestBuilderGetRequestConfiguration extends BaseRequestConfiguration 
{
    /**
     * @var TopicsRequestBuilderGetQueryParameters|null $queryParameters Request query parameters
    */
    public ?TopicsRequestBuilderGetQueryParameters $queryParameters = null;
    
    /**
     * Instantiates a new TopicsRequestBuilderGetRequestConfiguration and sets the default values.
     * @param array<string, array<string>|string>|null $headers Request headers
     * @param array<RequestOption>|null $options Request options
     * @param TopicsRequestBuilderGetQueryParameters|null $queryParameters Request query parameters
    */
    public function __construct(?array $headers = null, ?array $options = null, ?TopicsRequestBuilderGetQueryParameters $queryParameters = null) {
        parent::__construct($headers ?? [], $options ?? []);
        $this->queryParameters = $queryParameters;
    }

    /**
     * Instantiates a new TopicsRequestBuilderGetQueryParameters.
     * @param bool|null $archived true lists the archived resources instead of the kept ones; the default hides them
     * @param string|null $cursor The `nextCursor` of the page before, opaque; absent for the first page
     * @param int|null $limit Most items on the page: 25 when absent, at most 100; a larger limit is refused
     * @return TopicsRequestBuilderGetQueryParameters
    */
    public static function createQueryParameters(?bool $archived = null, ?string $cursor = null, ?int $limit = null): TopicsRequestBuilderGetQueryParameters {
        return new TopicsRequestBuilderGetQueryParameters($archived, $cursor, $limit);
    }

}
