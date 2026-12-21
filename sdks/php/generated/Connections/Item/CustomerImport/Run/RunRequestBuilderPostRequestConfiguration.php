<?php

namespace Sphericon\Generated\Connections\Item\CustomerImport\Run;

use Microsoft\Kiota\Abstractions\BaseRequestConfiguration;
use Microsoft\Kiota\Abstractions\RequestOption;

/**
 * Configuration for the request such as headers, query parameters, and middleware options.
*/
class RunRequestBuilderPostRequestConfiguration extends BaseRequestConfiguration 
{
    /**
     * @var RunRequestBuilderPostQueryParameters|null $queryParameters Request query parameters
    */
    public ?RunRequestBuilderPostQueryParameters $queryParameters = null;
    
    /**
     * Instantiates a new RunRequestBuilderPostRequestConfiguration and sets the default values.
     * @param array<string, array<string>|string>|null $headers Request headers
     * @param array<RequestOption>|null $options Request options
     * @param RunRequestBuilderPostQueryParameters|null $queryParameters Request query parameters
    */
    public function __construct(?array $headers = null, ?array $options = null, ?RunRequestBuilderPostQueryParameters $queryParameters = null) {
        parent::__construct($headers ?? [], $options ?? []);
        $this->queryParameters = $queryParameters;
    }

    /**
     * Instantiates a new RunRequestBuilderPostQueryParameters.
     * @param string|null $streamId Stable Import stream identifier declared by the Data source.
     * @return RunRequestBuilderPostQueryParameters
    */
    public static function createQueryParameters(?string $streamId = null): RunRequestBuilderPostQueryParameters {
        return new RunRequestBuilderPostQueryParameters($streamId);
    }

}
