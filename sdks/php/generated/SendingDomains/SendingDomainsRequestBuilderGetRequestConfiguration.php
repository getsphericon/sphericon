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
     * @param string|null $cursor The `nextCursor` of the page before, opaque; absent for the first page
     * @param int|null $limit Most items on the page: 25 when absent, at most 100; a larger limit is refused
     * @return SendingDomainsRequestBuilderGetQueryParameters
    */
    public static function createQueryParameters(?string $cursor = null, ?int $limit = null): SendingDomainsRequestBuilderGetQueryParameters {
        return new SendingDomainsRequestBuilderGetQueryParameters($cursor, $limit);
    }

}
