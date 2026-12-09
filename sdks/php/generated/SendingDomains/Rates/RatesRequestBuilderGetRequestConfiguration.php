<?php

namespace Sphericon\Generated\SendingDomains\Rates;

use Microsoft\Kiota\Abstractions\BaseRequestConfiguration;
use Microsoft\Kiota\Abstractions\RequestOption;

/**
 * Configuration for the request such as headers, query parameters, and middleware options.
*/
class RatesRequestBuilderGetRequestConfiguration extends BaseRequestConfiguration 
{
    /**
     * @var RatesRequestBuilderGetQueryParameters|null $queryParameters Request query parameters
    */
    public ?RatesRequestBuilderGetQueryParameters $queryParameters = null;
    
    /**
     * Instantiates a new RatesRequestBuilderGetRequestConfiguration and sets the default values.
     * @param array<string, array<string>|string>|null $headers Request headers
     * @param array<RequestOption>|null $options Request options
     * @param RatesRequestBuilderGetQueryParameters|null $queryParameters Request query parameters
    */
    public function __construct(?array $headers = null, ?array $options = null, ?RatesRequestBuilderGetQueryParameters $queryParameters = null) {
        parent::__construct($headers ?? [], $options ?? []);
        $this->queryParameters = $queryParameters;
    }

    /**
     * Instantiates a new RatesRequestBuilderGetQueryParameters.
     * @param int|null $windowDays Trailing window in days (1 to 90)
     * @return RatesRequestBuilderGetQueryParameters
    */
    public static function createQueryParameters(?int $windowDays = null): RatesRequestBuilderGetQueryParameters {
        return new RatesRequestBuilderGetQueryParameters($windowDays);
    }

}
