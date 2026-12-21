<?php

namespace Sphericon\Generated\Connections\Item\CustomerImport;

use Microsoft\Kiota\Abstractions\BaseRequestConfiguration;
use Microsoft\Kiota\Abstractions\RequestOption;

/**
 * Configuration for the request such as headers, query parameters, and middleware options.
*/
class CustomerImportRequestBuilderGetRequestConfiguration extends BaseRequestConfiguration 
{
    /**
     * @var CustomerImportRequestBuilderGetQueryParameters|null $queryParameters Request query parameters
    */
    public ?CustomerImportRequestBuilderGetQueryParameters $queryParameters = null;
    
    /**
     * Instantiates a new CustomerImportRequestBuilderGetRequestConfiguration and sets the default values.
     * @param array<string, array<string>|string>|null $headers Request headers
     * @param array<RequestOption>|null $options Request options
     * @param CustomerImportRequestBuilderGetQueryParameters|null $queryParameters Request query parameters
    */
    public function __construct(?array $headers = null, ?array $options = null, ?CustomerImportRequestBuilderGetQueryParameters $queryParameters = null) {
        parent::__construct($headers ?? [], $options ?? []);
        $this->queryParameters = $queryParameters;
    }

    /**
     * Instantiates a new CustomerImportRequestBuilderGetQueryParameters.
     * @param string|null $streamId Stable Import stream identifier declared by the Data source.
     * @return CustomerImportRequestBuilderGetQueryParameters
    */
    public static function createQueryParameters(?string $streamId = null): CustomerImportRequestBuilderGetQueryParameters {
        return new CustomerImportRequestBuilderGetQueryParameters($streamId);
    }

}
