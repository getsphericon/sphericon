<?php

namespace Sphericon\Generated\Connections\Item\OrderImport;

use Microsoft\Kiota\Abstractions\BaseRequestConfiguration;
use Microsoft\Kiota\Abstractions\RequestOption;

/**
 * Configuration for the request such as headers, query parameters, and middleware options.
*/
class OrderImportRequestBuilderGetRequestConfiguration extends BaseRequestConfiguration 
{
    /**
     * @var OrderImportRequestBuilderGetQueryParameters|null $queryParameters Request query parameters
    */
    public ?OrderImportRequestBuilderGetQueryParameters $queryParameters = null;
    
    /**
     * Instantiates a new OrderImportRequestBuilderGetRequestConfiguration and sets the default values.
     * @param array<string, array<string>|string>|null $headers Request headers
     * @param array<RequestOption>|null $options Request options
     * @param OrderImportRequestBuilderGetQueryParameters|null $queryParameters Request query parameters
    */
    public function __construct(?array $headers = null, ?array $options = null, ?OrderImportRequestBuilderGetQueryParameters $queryParameters = null) {
        parent::__construct($headers ?? [], $options ?? []);
        $this->queryParameters = $queryParameters;
    }

    /**
     * Instantiates a new OrderImportRequestBuilderGetQueryParameters.
     * @param string|null $streamId Stable Import stream identifier declared by the Data source.
     * @return OrderImportRequestBuilderGetQueryParameters
    */
    public static function createQueryParameters(?string $streamId = null): OrderImportRequestBuilderGetQueryParameters {
        return new OrderImportRequestBuilderGetQueryParameters($streamId);
    }

}
