<?php

namespace Sphericon\Generated\Automations;

use Microsoft\Kiota\Abstractions\BaseRequestConfiguration;
use Microsoft\Kiota\Abstractions\RequestOption;

/**
 * Configuration for the request such as headers, query parameters, and middleware options.
*/
class AutomationsRequestBuilderGetRequestConfiguration extends BaseRequestConfiguration 
{
    /**
     * @var AutomationsRequestBuilderGetQueryParameters|null $queryParameters Request query parameters
    */
    public ?AutomationsRequestBuilderGetQueryParameters $queryParameters = null;
    
    /**
     * Instantiates a new AutomationsRequestBuilderGetRequestConfiguration and sets the default values.
     * @param array<string, array<string>|string>|null $headers Request headers
     * @param array<RequestOption>|null $options Request options
     * @param AutomationsRequestBuilderGetQueryParameters|null $queryParameters Request query parameters
    */
    public function __construct(?array $headers = null, ?array $options = null, ?AutomationsRequestBuilderGetQueryParameters $queryParameters = null) {
        parent::__construct($headers ?? [], $options ?? []);
        $this->queryParameters = $queryParameters;
    }

    /**
     * Instantiates a new AutomationsRequestBuilderGetQueryParameters.
     * @param bool|null $archived true lists the archived automations instead of the kept ones; the default hides them
     * @param int|null $page Page number (1-based)
     * @param int|null $pageSize Page size
     * @return AutomationsRequestBuilderGetQueryParameters
    */
    public static function createQueryParameters(?bool $archived = null, ?int $page = null, ?int $pageSize = null): AutomationsRequestBuilderGetQueryParameters {
        return new AutomationsRequestBuilderGetQueryParameters($archived, $page, $pageSize);
    }

}
