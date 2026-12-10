<?php

namespace Sphericon\Generated\Automations\Item\SkippedEntries;

use Microsoft\Kiota\Abstractions\BaseRequestConfiguration;
use Microsoft\Kiota\Abstractions\RequestOption;

/**
 * Configuration for the request such as headers, query parameters, and middleware options.
*/
class SkippedEntriesRequestBuilderGetRequestConfiguration extends BaseRequestConfiguration 
{
    /**
     * @var SkippedEntriesRequestBuilderGetQueryParameters|null $queryParameters Request query parameters
    */
    public ?SkippedEntriesRequestBuilderGetQueryParameters $queryParameters = null;
    
    /**
     * Instantiates a new SkippedEntriesRequestBuilderGetRequestConfiguration and sets the default values.
     * @param array<string, array<string>|string>|null $headers Request headers
     * @param array<RequestOption>|null $options Request options
     * @param SkippedEntriesRequestBuilderGetQueryParameters|null $queryParameters Request query parameters
    */
    public function __construct(?array $headers = null, ?array $options = null, ?SkippedEntriesRequestBuilderGetQueryParameters $queryParameters = null) {
        parent::__construct($headers ?? [], $options ?? []);
        $this->queryParameters = $queryParameters;
    }

    /**
     * Instantiates a new SkippedEntriesRequestBuilderGetQueryParameters.
     * @param string|null $contactId Only the skipped entries of this contact
     * @param string|null $cursor The `nextCursor` of the page before, opaque; absent for the first page
     * @param int|null $limit Most items on the page: 25 when absent, at most 100; a larger limit is refused
     * @return SkippedEntriesRequestBuilderGetQueryParameters
    */
    public static function createQueryParameters(?string $contactId = null, ?string $cursor = null, ?int $limit = null): SkippedEntriesRequestBuilderGetQueryParameters {
        return new SkippedEntriesRequestBuilderGetQueryParameters($contactId, $cursor, $limit);
    }

}
