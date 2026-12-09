<?php

namespace Sphericon\Generated\CapturedMessages;

use Microsoft\Kiota\Abstractions\BaseRequestConfiguration;
use Microsoft\Kiota\Abstractions\RequestOption;

/**
 * Configuration for the request such as headers, query parameters, and middleware options.
*/
class CapturedMessagesRequestBuilderGetRequestConfiguration extends BaseRequestConfiguration 
{
    /**
     * @var CapturedMessagesRequestBuilderGetQueryParameters|null $queryParameters Request query parameters
    */
    public ?CapturedMessagesRequestBuilderGetQueryParameters $queryParameters = null;
    
    /**
     * Instantiates a new CapturedMessagesRequestBuilderGetRequestConfiguration and sets the default values.
     * @param array<string, array<string>|string>|null $headers Request headers
     * @param array<RequestOption>|null $options Request options
     * @param CapturedMessagesRequestBuilderGetQueryParameters|null $queryParameters Request query parameters
    */
    public function __construct(?array $headers = null, ?array $options = null, ?CapturedMessagesRequestBuilderGetQueryParameters $queryParameters = null) {
        parent::__construct($headers ?? [], $options ?? []);
        $this->queryParameters = $queryParameters;
    }

    /**
     * Instantiates a new CapturedMessagesRequestBuilderGetQueryParameters.
     * @param int|null $page Page number (1-based)
     * @param int|null $pageSize Page size
     * @return CapturedMessagesRequestBuilderGetQueryParameters
    */
    public static function createQueryParameters(?int $page = null, ?int $pageSize = null): CapturedMessagesRequestBuilderGetQueryParameters {
        return new CapturedMessagesRequestBuilderGetQueryParameters($page, $pageSize);
    }

}
