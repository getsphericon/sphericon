<?php

namespace Sphericon\Generated\Events\Actions;

use Microsoft\Kiota\Abstractions\BaseRequestConfiguration;
use Microsoft\Kiota\Abstractions\RequestOption;

/**
 * Configuration for the request such as headers, query parameters, and middleware options.
*/
class ActionsRequestBuilderGetRequestConfiguration extends BaseRequestConfiguration 
{
    /**
     * @var ActionsRequestBuilderGetQueryParameters|null $queryParameters Request query parameters
    */
    public ?ActionsRequestBuilderGetQueryParameters $queryParameters = null;
    
    /**
     * Instantiates a new ActionsRequestBuilderGetRequestConfiguration and sets the default values.
     * @param array<string, array<string>|string>|null $headers Request headers
     * @param array<RequestOption>|null $options Request options
     * @param ActionsRequestBuilderGetQueryParameters|null $queryParameters Request query parameters
    */
    public function __construct(?array $headers = null, ?array $options = null, ?ActionsRequestBuilderGetQueryParameters $queryParameters = null) {
        parent::__construct($headers ?? [], $options ?? []);
        $this->queryParameters = $queryParameters;
    }

    /**
     * Instantiates a new ActionsRequestBuilderGetQueryParameters.
     * @param int|null $page Page number (1-based)
     * @param int|null $pageSize Page size
     * @return ActionsRequestBuilderGetQueryParameters
    */
    public static function createQueryParameters(?int $page = null, ?int $pageSize = null): ActionsRequestBuilderGetQueryParameters {
        return new ActionsRequestBuilderGetQueryParameters($page, $pageSize);
    }

}
