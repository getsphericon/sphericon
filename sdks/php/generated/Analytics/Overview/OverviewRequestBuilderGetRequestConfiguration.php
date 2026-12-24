<?php

namespace Sphericon\Generated\Analytics\Overview;

use Microsoft\Kiota\Abstractions\BaseRequestConfiguration;
use Microsoft\Kiota\Abstractions\RequestOption;
use Microsoft\Kiota\Abstractions\Types\Date;
use Sphericon\Generated\Models\AnalyticsInterval;

/**
 * Configuration for the request such as headers, query parameters, and middleware options.
*/
class OverviewRequestBuilderGetRequestConfiguration extends BaseRequestConfiguration 
{
    /**
     * @var OverviewRequestBuilderGetQueryParameters|null $queryParameters Request query parameters
    */
    public ?OverviewRequestBuilderGetQueryParameters $queryParameters = null;
    
    /**
     * Instantiates a new OverviewRequestBuilderGetRequestConfiguration and sets the default values.
     * @param array<string, array<string>|string>|null $headers Request headers
     * @param array<RequestOption>|null $options Request options
     * @param OverviewRequestBuilderGetQueryParameters|null $queryParameters Request query parameters
    */
    public function __construct(?array $headers = null, ?array $options = null, ?OverviewRequestBuilderGetQueryParameters $queryParameters = null) {
        parent::__construct($headers ?? [], $options ?? []);
        $this->queryParameters = $queryParameters;
    }

    /**
     * Instantiates a new OverviewRequestBuilderGetQueryParameters.
     * @param Date|null $from The first Report day, a date in the Workspace time zone. Without it, the 30 days that end on `to`.
     * @param AnalyticsInterval|null $interval Adds `series`, the same figures by day (a period of at most 92 days), week or month. The first and the last may be cut by the period.
     * @param Date|null $to The last Report day, included, at most 366 days from `from`. Not after today, and today without it.
     * @return OverviewRequestBuilderGetQueryParameters
    */
    public static function createQueryParameters(?Date $from = null, ?AnalyticsInterval $interval = null, ?Date $to = null): OverviewRequestBuilderGetQueryParameters {
        return new OverviewRequestBuilderGetQueryParameters($from, $interval, $to);
    }

}
