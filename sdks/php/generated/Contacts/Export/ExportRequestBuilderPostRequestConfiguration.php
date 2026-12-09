<?php

namespace Sphericon\Generated\Contacts\Export;

use Microsoft\Kiota\Abstractions\BaseRequestConfiguration;
use Microsoft\Kiota\Abstractions\RequestOption;

/**
 * Configuration for the request such as headers, query parameters, and middleware options.
*/
class ExportRequestBuilderPostRequestConfiguration extends BaseRequestConfiguration 
{
    /**
     * @var ExportRequestBuilderPostQueryParameters|null $queryParameters Request query parameters
    */
    public ?ExportRequestBuilderPostQueryParameters $queryParameters = null;
    
    /**
     * Instantiates a new ExportRequestBuilderPostRequestConfiguration and sets the default values.
     * @param array<string, array<string>|string>|null $headers Request headers
     * @param array<RequestOption>|null $options Request options
     * @param ExportRequestBuilderPostQueryParameters|null $queryParameters Request query parameters
    */
    public function __construct(?array $headers = null, ?array $options = null, ?ExportRequestBuilderPostQueryParameters $queryParameters = null) {
        parent::__construct($headers ?? [], $options ?? []);
        $this->queryParameters = $queryParameters;
    }

    /**
     * Instantiates a new ExportRequestBuilderPostQueryParameters.
     * @param string|null $email The contact's email address
     * @param string|null $id The contact's id
     * @return ExportRequestBuilderPostQueryParameters
    */
    public static function createQueryParameters(?string $email = null, ?string $id = null): ExportRequestBuilderPostQueryParameters {
        return new ExportRequestBuilderPostQueryParameters($email, $id);
    }

}
