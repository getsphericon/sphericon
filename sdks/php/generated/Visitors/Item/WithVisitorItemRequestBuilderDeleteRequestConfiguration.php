<?php

namespace Sphericon\Generated\Visitors\Item;

use Microsoft\Kiota\Abstractions\BaseRequestConfiguration;
use Microsoft\Kiota\Abstractions\RequestOption;

/**
 * Configuration for the request such as headers, query parameters, and middleware options.
*/
class WithVisitorItemRequestBuilderDeleteRequestConfiguration extends BaseRequestConfiguration 
{
    /**
     * @var WithVisitorItemRequestBuilderDeleteQueryParameters|null $queryParameters Request query parameters
    */
    public ?WithVisitorItemRequestBuilderDeleteQueryParameters $queryParameters = null;
    
    /**
     * Instantiates a new WithVisitorItemRequestBuilderDeleteRequestConfiguration and sets the default values.
     * @param array<string, array<string>|string>|null $headers Request headers
     * @param array<RequestOption>|null $options Request options
     * @param WithVisitorItemRequestBuilderDeleteQueryParameters|null $queryParameters Request query parameters
    */
    public function __construct(?array $headers = null, ?array $options = null, ?WithVisitorItemRequestBuilderDeleteQueryParameters $queryParameters = null) {
        parent::__construct($headers ?? [], $options ?? []);
        $this->queryParameters = $queryParameters;
    }

    /**
     * Instantiates a new WithVisitorItemRequestBuilderDeleteQueryParameters.
     * @param string|null $visitorNamespace Whose id `visitorId` is: the tracker's (the default) or a customer data platform's. The same text in two namespaces is two visitors; a platform with no Event source in the Workspace names nothing
     * @return WithVisitorItemRequestBuilderDeleteQueryParameters
    */
    public static function createQueryParameters(?string $visitorNamespace = null): WithVisitorItemRequestBuilderDeleteQueryParameters {
        return new WithVisitorItemRequestBuilderDeleteQueryParameters($visitorNamespace);
    }

}
