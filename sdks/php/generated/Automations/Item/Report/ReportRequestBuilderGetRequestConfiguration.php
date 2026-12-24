<?php

namespace Sphericon\Generated\Automations\Item\Report;

use Microsoft\Kiota\Abstractions\BaseRequestConfiguration;
use Microsoft\Kiota\Abstractions\RequestOption;
use Microsoft\Kiota\Abstractions\Types\Date;

/**
 * Configuration for the request such as headers, query parameters, and middleware options.
*/
class ReportRequestBuilderGetRequestConfiguration extends BaseRequestConfiguration 
{
    /**
     * @var ReportRequestBuilderGetQueryParameters|null $queryParameters Request query parameters
    */
    public ?ReportRequestBuilderGetQueryParameters $queryParameters = null;
    
    /**
     * Instantiates a new ReportRequestBuilderGetRequestConfiguration and sets the default values.
     * @param array<string, array<string>|string>|null $headers Request headers
     * @param array<RequestOption>|null $options Request options
     * @param ReportRequestBuilderGetQueryParameters|null $queryParameters Request query parameters
    */
    public function __construct(?array $headers = null, ?array $options = null, ?ReportRequestBuilderGetQueryParameters $queryParameters = null) {
        parent::__construct($headers ?? [], $options ?? []);
        $this->queryParameters = $queryParameters;
    }

    /**
     * Instantiates a new ReportRequestBuilderGetQueryParameters.
     * @param Date|null $from The first Report day of the results, a date in the Workspace time zone. Without it, the 30 days that end on `to`.
     * @param Date|null $to The last Report day of the results, included, at most 366 days from `from`. Not after today, and today without it.
     * @param int|null $version The version whose Splits are read, by number (defaults to the live one); 404 when the automation has no such published version
     * @return ReportRequestBuilderGetQueryParameters
    */
    public static function createQueryParameters(?Date $from = null, ?Date $to = null, ?int $version = null): ReportRequestBuilderGetQueryParameters {
        return new ReportRequestBuilderGetQueryParameters($from, $to, $version);
    }

}
