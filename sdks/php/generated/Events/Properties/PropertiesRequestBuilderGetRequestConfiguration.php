<?php

namespace Sphericon\Generated\Events\Properties;

use Microsoft\Kiota\Abstractions\BaseRequestConfiguration;
use Microsoft\Kiota\Abstractions\RequestOption;

/**
 * Configuration for the request such as headers, query parameters, and middleware options.
*/
class PropertiesRequestBuilderGetRequestConfiguration extends BaseRequestConfiguration 
{
    /**
     * @var PropertiesRequestBuilderGetQueryParameters|null $queryParameters Request query parameters
    */
    public ?PropertiesRequestBuilderGetQueryParameters $queryParameters = null;
    
    /**
     * Instantiates a new PropertiesRequestBuilderGetRequestConfiguration and sets the default values.
     * @param array<string, array<string>|string>|null $headers Request headers
     * @param array<RequestOption>|null $options Request options
     * @param PropertiesRequestBuilderGetQueryParameters|null $queryParameters Request query parameters
    */
    public function __construct(?array $headers = null, ?array $options = null, ?PropertiesRequestBuilderGetQueryParameters $queryParameters = null) {
        parent::__construct($headers ?? [], $options ?? []);
        $this->queryParameters = $queryParameters;
    }

    /**
     * Instantiates a new PropertiesRequestBuilderGetQueryParameters.
     * @param string|null $action The Event action whose last Events are read
     * @return PropertiesRequestBuilderGetQueryParameters
    */
    public static function createQueryParameters(?string $action = null): PropertiesRequestBuilderGetQueryParameters {
        return new PropertiesRequestBuilderGetQueryParameters($action);
    }

}
