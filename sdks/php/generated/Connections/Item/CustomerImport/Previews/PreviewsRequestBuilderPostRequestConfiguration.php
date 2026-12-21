<?php

namespace Sphericon\Generated\Connections\Item\CustomerImport\Previews;

use Microsoft\Kiota\Abstractions\BaseRequestConfiguration;
use Microsoft\Kiota\Abstractions\RequestOption;

/**
 * Configuration for the request such as headers, query parameters, and middleware options.
*/
class PreviewsRequestBuilderPostRequestConfiguration extends BaseRequestConfiguration 
{
    /**
     * @var PreviewsRequestBuilderPostQueryParameters|null $queryParameters Request query parameters
    */
    public ?PreviewsRequestBuilderPostQueryParameters $queryParameters = null;
    
    /**
     * Instantiates a new PreviewsRequestBuilderPostRequestConfiguration and sets the default values.
     * @param array<string, array<string>|string>|null $headers Request headers
     * @param array<RequestOption>|null $options Request options
     * @param PreviewsRequestBuilderPostQueryParameters|null $queryParameters Request query parameters
    */
    public function __construct(?array $headers = null, ?array $options = null, ?PreviewsRequestBuilderPostQueryParameters $queryParameters = null) {
        parent::__construct($headers ?? [], $options ?? []);
        $this->queryParameters = $queryParameters;
    }

    /**
     * Instantiates a new PreviewsRequestBuilderPostQueryParameters.
     * @param string|null $streamId Stable Import stream identifier declared by the Data source.
     * @return PreviewsRequestBuilderPostQueryParameters
    */
    public static function createQueryParameters(?string $streamId = null): PreviewsRequestBuilderPostQueryParameters {
        return new PreviewsRequestBuilderPostQueryParameters($streamId);
    }

}
