<?php

namespace Sphericon\Generated\Segments;

use Microsoft\Kiota\Abstractions\BaseRequestConfiguration;
use Microsoft\Kiota\Abstractions\RequestOption;

/**
 * Configuration for the request such as headers, query parameters, and middleware options.
*/
class SegmentsRequestBuilderGetRequestConfiguration extends BaseRequestConfiguration 
{
    /**
     * @var SegmentsRequestBuilderGetQueryParameters|null $queryParameters Request query parameters
    */
    public ?SegmentsRequestBuilderGetQueryParameters $queryParameters = null;
    
    /**
     * Instantiates a new SegmentsRequestBuilderGetRequestConfiguration and sets the default values.
     * @param array<string, array<string>|string>|null $headers Request headers
     * @param array<RequestOption>|null $options Request options
     * @param SegmentsRequestBuilderGetQueryParameters|null $queryParameters Request query parameters
    */
    public function __construct(?array $headers = null, ?array $options = null, ?SegmentsRequestBuilderGetQueryParameters $queryParameters = null) {
        parent::__construct($headers ?? [], $options ?? []);
        $this->queryParameters = $queryParameters;
    }

    /**
     * Instantiates a new SegmentsRequestBuilderGetQueryParameters.
     * @param bool|null $archived true lists the archived resources instead of the kept ones; the default hides them
     * @param int|null $page The number of the page, from 1: 1 when absent. A page past the last one is empty
     * @param int|null $pageSize Most items on the page: 25 when absent, at most 100; a larger size is refused
     * @return SegmentsRequestBuilderGetQueryParameters
    */
    public static function createQueryParameters(?bool $archived = null, ?int $page = null, ?int $pageSize = null): SegmentsRequestBuilderGetQueryParameters {
        return new SegmentsRequestBuilderGetQueryParameters($archived, $page, $pageSize);
    }

}
