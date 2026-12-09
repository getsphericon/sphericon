<?php

namespace Sphericon\Generated\Contacts\Erase;

use Microsoft\Kiota\Abstractions\BaseRequestConfiguration;
use Microsoft\Kiota\Abstractions\RequestOption;

/**
 * Configuration for the request such as headers, query parameters, and middleware options.
*/
class EraseRequestBuilderDeleteRequestConfiguration extends BaseRequestConfiguration 
{
    /**
     * @var EraseRequestBuilderDeleteQueryParameters|null $queryParameters Request query parameters
    */
    public ?EraseRequestBuilderDeleteQueryParameters $queryParameters = null;
    
    /**
     * Instantiates a new EraseRequestBuilderDeleteRequestConfiguration and sets the default values.
     * @param array<string, array<string>|string>|null $headers Request headers
     * @param array<RequestOption>|null $options Request options
     * @param EraseRequestBuilderDeleteQueryParameters|null $queryParameters Request query parameters
    */
    public function __construct(?array $headers = null, ?array $options = null, ?EraseRequestBuilderDeleteQueryParameters $queryParameters = null) {
        parent::__construct($headers ?? [], $options ?? []);
        $this->queryParameters = $queryParameters;
    }

    /**
     * Instantiates a new EraseRequestBuilderDeleteQueryParameters.
     * @param string|null $email The email address to erase
     * @param string|null $visitorId The anonymous visitor id to erase
     * @return EraseRequestBuilderDeleteQueryParameters
    */
    public static function createQueryParameters(?string $email = null, ?string $visitorId = null): EraseRequestBuilderDeleteQueryParameters {
        return new EraseRequestBuilderDeleteQueryParameters($email, $visitorId);
    }

}
