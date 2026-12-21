<?php

namespace Sphericon\Generated\CustomFields;

use Microsoft\Kiota\Abstractions\BaseRequestConfiguration;
use Microsoft\Kiota\Abstractions\RequestOption;

/**
 * Configuration for the request such as headers, query parameters, and middleware options.
*/
class CustomFieldsRequestBuilderGetRequestConfiguration extends BaseRequestConfiguration 
{
    /**
     * @var CustomFieldsRequestBuilderGetQueryParameters|null $queryParameters Request query parameters
    */
    public ?CustomFieldsRequestBuilderGetQueryParameters $queryParameters = null;
    
    /**
     * Instantiates a new CustomFieldsRequestBuilderGetRequestConfiguration and sets the default values.
     * @param array<string, array<string>|string>|null $headers Request headers
     * @param array<RequestOption>|null $options Request options
     * @param CustomFieldsRequestBuilderGetQueryParameters|null $queryParameters Request query parameters
    */
    public function __construct(?array $headers = null, ?array $options = null, ?CustomFieldsRequestBuilderGetQueryParameters $queryParameters = null) {
        parent::__construct($headers ?? [], $options ?? []);
        $this->queryParameters = $queryParameters;
    }

    /**
     * Instantiates a new CustomFieldsRequestBuilderGetQueryParameters.
     * @param int|null $page The number of the page, from 1: 1 when absent. A page past the last one is empty
     * @param int|null $pageSize Most items on the page: 25 when absent, at most 100; a larger size is refused
     * @return CustomFieldsRequestBuilderGetQueryParameters
    */
    public static function createQueryParameters(?int $page = null, ?int $pageSize = null): CustomFieldsRequestBuilderGetQueryParameters {
        return new CustomFieldsRequestBuilderGetQueryParameters($page, $pageSize);
    }

}
