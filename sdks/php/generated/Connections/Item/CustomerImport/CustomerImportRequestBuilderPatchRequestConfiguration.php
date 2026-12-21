<?php

namespace Sphericon\Generated\Connections\Item\CustomerImport;

use Microsoft\Kiota\Abstractions\BaseRequestConfiguration;
use Microsoft\Kiota\Abstractions\RequestOption;

/**
 * Configuration for the request such as headers, query parameters, and middleware options.
*/
class CustomerImportRequestBuilderPatchRequestConfiguration extends BaseRequestConfiguration 
{
    /**
     * @var CustomerImportRequestBuilderPatchQueryParameters|null $queryParameters Request query parameters
    */
    public ?CustomerImportRequestBuilderPatchQueryParameters $queryParameters = null;
    
    /**
     * Instantiates a new CustomerImportRequestBuilderPatchRequestConfiguration and sets the default values.
     * @param array<string, array<string>|string>|null $headers Request headers
     * @param array<RequestOption>|null $options Request options
     * @param CustomerImportRequestBuilderPatchQueryParameters|null $queryParameters Request query parameters
    */
    public function __construct(?array $headers = null, ?array $options = null, ?CustomerImportRequestBuilderPatchQueryParameters $queryParameters = null) {
        parent::__construct($headers ?? [], $options ?? []);
        $this->queryParameters = $queryParameters;
    }

    /**
     * Instantiates a new CustomerImportRequestBuilderPatchQueryParameters.
     * @param string|null $streamId Stable Import stream identifier declared by the Data source.
     * @return CustomerImportRequestBuilderPatchQueryParameters
    */
    public static function createQueryParameters(?string $streamId = null): CustomerImportRequestBuilderPatchQueryParameters {
        return new CustomerImportRequestBuilderPatchQueryParameters($streamId);
    }

}
