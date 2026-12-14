<?php

namespace Sphericon\Generated\CustomFields\Item\UnreadCount;

use Microsoft\Kiota\Abstractions\BaseRequestConfiguration;
use Microsoft\Kiota\Abstractions\RequestOption;
use Sphericon\Generated\Models\CustomFieldType;

/**
 * Configuration for the request such as headers, query parameters, and middleware options.
*/
class UnreadCountRequestBuilderGetRequestConfiguration extends BaseRequestConfiguration 
{
    /**
     * @var UnreadCountRequestBuilderGetQueryParameters|null $queryParameters Request query parameters
    */
    public ?UnreadCountRequestBuilderGetQueryParameters $queryParameters = null;
    
    /**
     * Instantiates a new UnreadCountRequestBuilderGetRequestConfiguration and sets the default values.
     * @param array<string, array<string>|string>|null $headers Request headers
     * @param array<RequestOption>|null $options Request options
     * @param UnreadCountRequestBuilderGetQueryParameters|null $queryParameters Request query parameters
    */
    public function __construct(?array $headers = null, ?array $options = null, ?UnreadCountRequestBuilderGetQueryParameters $queryParameters = null) {
        parent::__construct($headers ?? [], $options ?? []);
        $this->queryParameters = $queryParameters;
    }

    /**
     * Instantiates a new UnreadCountRequestBuilderGetQueryParameters.
     * @param CustomFieldType|null $type The candidate type
     * @return UnreadCountRequestBuilderGetQueryParameters
    */
    public static function createQueryParameters(?CustomFieldType $type = null): UnreadCountRequestBuilderGetQueryParameters {
        return new UnreadCountRequestBuilderGetQueryParameters($type);
    }

}
