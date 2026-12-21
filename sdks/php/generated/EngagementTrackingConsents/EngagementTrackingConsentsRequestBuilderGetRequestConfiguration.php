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
     * @param int|null $page The number of the page, from 1: 1 when absent. A page past the last one is empty
     * @param int|null $pageSize Most items on the page: 25 when absent, at most 100; a larger size is refused
     * @return EngagementTrackingConsentsRequestBuilderGetQueryParameters
    */
    public static function createQueryParameters(?int $page = null, ?int $pageSize = null): EngagementTrackingConsentsRequestBuilderGetQueryParameters {
        return new EngagementTrackingConsentsRequestBuilderGetQueryParameters($page, $pageSize);
    }

}
