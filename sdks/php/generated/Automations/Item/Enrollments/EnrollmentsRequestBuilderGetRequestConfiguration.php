<?php

namespace Sphericon\Generated\Automations\Item\Enrollments;

use Microsoft\Kiota\Abstractions\BaseRequestConfiguration;
use Microsoft\Kiota\Abstractions\RequestOption;
use Sphericon\Generated\Models\EnrollmentStatus;

/**
 * Configuration for the request such as headers, query parameters, and middleware options.
*/
class EnrollmentsRequestBuilderGetRequestConfiguration extends BaseRequestConfiguration 
{
    /**
     * @var EnrollmentsRequestBuilderGetQueryParameters|null $queryParameters Request query parameters
    */
    public ?EnrollmentsRequestBuilderGetQueryParameters $queryParameters = null;
    
    /**
     * Instantiates a new EnrollmentsRequestBuilderGetRequestConfiguration and sets the default values.
     * @param array<string, array<string>|string>|null $headers Request headers
     * @param array<RequestOption>|null $options Request options
     * @param EnrollmentsRequestBuilderGetQueryParameters|null $queryParameters Request query parameters
    */
    public function __construct(?array $headers = null, ?array $options = null, ?EnrollmentsRequestBuilderGetQueryParameters $queryParameters = null) {
        parent::__construct($headers ?? [], $options ?? []);
        $this->queryParameters = $queryParameters;
    }

    /**
     * Instantiates a new EnrollmentsRequestBuilderGetQueryParameters.
     * @param int|null $page Page number (1-based)
     * @param int|null $pageSize Page size
     * @param EnrollmentStatus|null $status Only Enrollments in this status
     * @return EnrollmentsRequestBuilderGetQueryParameters
    */
    public static function createQueryParameters(?int $page = null, ?int $pageSize = null, ?EnrollmentStatus $status = null): EnrollmentsRequestBuilderGetQueryParameters {
        return new EnrollmentsRequestBuilderGetQueryParameters($page, $pageSize, $status);
    }

}
