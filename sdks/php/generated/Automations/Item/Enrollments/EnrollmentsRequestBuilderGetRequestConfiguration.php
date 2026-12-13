<?php

namespace Sphericon\Generated\Automations\Item\Enrollments;

use Microsoft\Kiota\Abstractions\BaseRequestConfiguration;
use Microsoft\Kiota\Abstractions\RequestOption;
use Sphericon\Generated\Models\EnrollmentProgressState;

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
     * @param string|null $cursor The `nextCursor` of the page before, opaque; absent for the first page
     * @param int|null $limit Most items on the page: 25 when absent, at most 100; a larger limit is refused
     * @param EnrollmentProgressState|null $progressState Only Enrollments in this progress state
     * @return EnrollmentsRequestBuilderGetQueryParameters
    */
    public static function createQueryParameters(?string $cursor = null, ?int $limit = null, ?EnrollmentProgressState $progressState = null): EnrollmentsRequestBuilderGetQueryParameters {
        return new EnrollmentsRequestBuilderGetQueryParameters($cursor, $limit, $progressState);
    }

}
