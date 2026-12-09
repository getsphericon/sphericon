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
     * @param int|null $page Page number (1-based)
     * @param int|null $pageSize Page size
     * @return SegmentsRequestBuilderGetQueryParameters
    */
    public static function createQueryParameters(?bool $archived = null, ?int $page = null, ?int $pageSize = null): SegmentsRequestBuilderGetQueryParameters {
        return new SegmentsRequestBuilderGetQueryParameters($archived, $page, $pageSize);
    }

}
