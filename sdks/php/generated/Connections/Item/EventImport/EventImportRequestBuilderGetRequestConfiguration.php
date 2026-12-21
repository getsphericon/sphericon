<?php

namespace Sphericon\Generated\Connections\Item\EventImport;

use Microsoft\Kiota\Abstractions\BaseRequestConfiguration;
use Microsoft\Kiota\Abstractions\RequestOption;

/**
 * Configuration for the request such as headers, query parameters, and middleware options.
*/
class EventImportRequestBuilderGetRequestConfiguration extends BaseRequestConfiguration 
{
    /**
     * @var EventImportRequestBuilderGetQueryParameters|null $queryParameters Request query parameters
    */
    public ?EventImportRequestBuilderGetQueryParameters $queryParameters = null;
    
    /**
     * Instantiates a new EventImportRequestBuilderGetRequestConfiguration and sets the default values.
     * @param array<string, array<string>|string>|null $headers Request headers
     * @param array<RequestOption>|null $options Request options
     * @param EventImportRequestBuilderGetQueryParameters|null $queryParameters Request query parameters
    */
    public function __construct(?array $headers = null, ?array $options = null, ?EventImportRequestBuilderGetQueryParameters $queryParameters = null) {
        parent::__construct($headers ?? [], $options ?? []);
        $this->queryParameters = $queryParameters;
    }

    /**
     * Instantiates a new EventImportRequestBuilderGetQueryParameters.
     * @param string|null $streamId Stable Import stream identifier declared by the Data source.
     * @return EventImportRequestBuilderGetQueryParameters
    */
    public static function createQueryParameters(?string $streamId = null): EventImportRequestBuilderGetQueryParameters {
        return new EventImportRequestBuilderGetQueryParameters($streamId);
    }

}
