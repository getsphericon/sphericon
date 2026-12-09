<?php

namespace Sphericon\Generated\SendingDomains;

use Microsoft\Kiota\Abstractions\BaseRequestConfiguration;
use Microsoft\Kiota\Abstractions\RequestOption;

/**
 * Configuration for the request such as headers, query parameters, and middleware options.
*/
class SendingDomainsRequestBuilderGetRequestConfiguration extends BaseRequestConfiguration 
{
    /**
     * @var SendingDomainsRequestBuilderGetQueryParameters|null $queryParameters Request query parameters
    */
    public ?SendingDomainsRequestBuilderGetQueryParameters $queryParameters = null;
    
    /**
     * Instantiates a new SendingDomainsRequestBuilderGetRequestConfiguration and sets the default values.
     * @param array<string, array<string>|string>|null $headers Request headers
     * @param array<RequestOption>|null $options Request options
     * @param SendingDomainsRequestBuilderGetQueryParameters|null $queryParameters Request query parameters
    */
    public function __construct(?array $headers = null, ?array $options = null, ?SendingDomainsRequestBuilderGetQueryParameters $queryParameters = null) {
        parent::__construct($headers ?? [], $options ?? []);
        $this->queryParameters = $queryParameters;
    }

    /**
     * Instantiates a new SendingDomainsRequestBuilderGetQueryParameters.
     * @param int|null $page Page number (1-based)
     * @param int|null $pageSize Page size
     * @return SendingDomainsRequestBuilderGetQueryParameters
    */
    public static function createQueryParameters(?int $page = null, ?int $pageSize = null): SendingDomainsRequestBuilderGetQueryParameters {
        return new SendingDomainsRequestBuilderGetQueryParameters($page, $pageSize);
    }

}
