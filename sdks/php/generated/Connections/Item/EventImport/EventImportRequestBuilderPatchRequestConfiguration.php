<?php

namespace Sphericon\Generated\Connections\Item\EventImport;

use Microsoft\Kiota\Abstractions\BaseRequestConfiguration;
use Microsoft\Kiota\Abstractions\RequestOption;

/**
 * Configuration for the request such as headers, query parameters, and middleware options.
*/
class EventImportRequestBuilderPatchRequestConfiguration extends BaseRequestConfiguration 
{
    /**
     * @var EventImportRequestBuilderPatchQueryParameters|null $queryParameters Request query parameters
    */
    public ?EventImportRequestBuilderPatchQueryParameters $queryParameters = null;
    
    /**
     * Instantiates a new EventImportRequestBuilderPatchRequestConfiguration and sets the default values.
     * @param array<string, array<string>|string>|null $headers Request headers
     * @param array<RequestOption>|null $options Request options
     * @param EventImportRequestBuilderPatchQueryParameters|null $queryParameters Request query parameters
    */
    public function __construct(?array $headers = null, ?array $options = null, ?EventImportRequestBuilderPatchQueryParameters $queryParameters = null) {
        parent::__construct($headers ?? [], $options ?? []);
        $this->queryParameters = $queryParameters;
    }

    /**
     * Instantiates a new EventImportRequestBuilderPatchQueryParameters.
     * @param string|null $streamId Stable Import stream identifier declared by the Data source.
     * @return EventImportRequestBuilderPatchQueryParameters
    */
    public static function createQueryParameters(?string $streamId = null): EventImportRequestBuilderPatchQueryParameters {
        return new EventImportRequestBuilderPatchQueryParameters($streamId);
    }

}
