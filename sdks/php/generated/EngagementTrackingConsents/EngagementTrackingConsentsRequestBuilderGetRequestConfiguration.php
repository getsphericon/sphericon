<?php

namespace Sphericon\Generated\EngagementTrackingConsents;

use Microsoft\Kiota\Abstractions\BaseRequestConfiguration;
use Microsoft\Kiota\Abstractions\RequestOption;

/**
 * Configuration for the request such as headers, query parameters, and middleware options.
*/
class EngagementTrackingConsentsRequestBuilderGetRequestConfiguration extends BaseRequestConfiguration 
{
    /**
     * @var EngagementTrackingConsentsRequestBuilderGetQueryParameters|null $queryParameters Request query parameters
    */
    public ?EngagementTrackingConsentsRequestBuilderGetQueryParameters $queryParameters = null;
    
    /**
     * Instantiates a new EngagementTrackingConsentsRequestBuilderGetRequestConfiguration and sets the default values.
     * @param array<string, array<string>|string>|null $headers Request headers
     * @param array<RequestOption>|null $options Request options
     * @param EngagementTrackingConsentsRequestBuilderGetQueryParameters|null $queryParameters Request query parameters
    */
    public function __construct(?array $headers = null, ?array $options = null, ?EngagementTrackingConsentsRequestBuilderGetQueryParameters $queryParameters = null) {
        parent::__construct($headers ?? [], $options ?? []);
        $this->queryParameters = $queryParameters;
    }

    /**
     * Instantiates a new EngagementTrackingConsentsRequestBuilderGetQueryParameters.
     * @param string|null $cursor The `nextCursor` of the page before, opaque; absent for the first page
     * @param int|null $limit Most items on the page: 25 when absent, at most 100; a larger limit is refused
     * @return EngagementTrackingConsentsRequestBuilderGetQueryParameters
    */
    public static function createQueryParameters(?string $cursor = null, ?int $limit = null): EngagementTrackingConsentsRequestBuilderGetQueryParameters {
        return new EngagementTrackingConsentsRequestBuilderGetQueryParameters($cursor, $limit);
    }

}
