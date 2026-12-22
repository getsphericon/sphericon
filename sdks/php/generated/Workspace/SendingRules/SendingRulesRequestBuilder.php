<?php

namespace Sphericon\Generated\Workspace\SendingRules;

use Exception;
use Http\Promise\Promise;
use Microsoft\Kiota\Abstractions\BaseRequestBuilder;
use Microsoft\Kiota\Abstractions\HttpMethod;
use Microsoft\Kiota\Abstractions\RequestAdapter;
use Microsoft\Kiota\Abstractions\RequestInformation;
use Sphericon\Generated\Models\ProblemDetails;
use Sphericon\Generated\Models\SendingRules;

/**
 * Builds and executes requests for operations under /workspace/sending-rules
*/
class SendingRulesRequestBuilder extends BaseRequestBuilder 
{
    /**
     * Instantiates a new SendingRulesRequestBuilder and sets the default values.
     * @param array<string, mixed>|string $pathParametersOrRawUrl Path parameters for the request or a String representing the raw URL.
     * @param RequestAdapter $requestAdapter The request adapter to use to execute the requests.
    */
    public function __construct($pathParametersOrRawUrl, RequestAdapter $requestAdapter) {
        parent::__construct($requestAdapter, [], '{+baseurl}/workspace/sending-rules');
        if (is_array($pathParametersOrRawUrl)) {
            $this->pathParameters = $pathParametersOrRawUrl;
        } else {
            $this->pathParameters = ['request-raw-url' => $pathParametersOrRawUrl];
        }
    }

    /**
     * Read the Workspace's sending rules (ADR 0134, ADR 0137), to explain a marketing message thatwaits or is skipped: a Frequency cap limits the marketing messages one Destination receives perperiod, and a Sending window the hours a marketing text goes out in the recipient's local time.Read-only: only a person changes them, in the console's Workspace settings.
     * @param SendingRulesRequestBuilderGetRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<SendingRules|null>
     * @throws Exception
    */
    public function get(?SendingRulesRequestBuilderGetRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toGetRequestInformation($requestConfiguration);
        $errorMappings = [
                '429' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendAsync($requestInfo, [SendingRules::class, 'createFromDiscriminatorValue'], $errorMappings);
    }

    /**
     * Read the Workspace's sending rules (ADR 0134, ADR 0137), to explain a marketing message thatwaits or is skipped: a Frequency cap limits the marketing messages one Destination receives perperiod, and a Sending window the hours a marketing text goes out in the recipient's local time.Read-only: only a person changes them, in the console's Workspace settings.
     * @param SendingRulesRequestBuilderGetRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toGetRequestInformation(?SendingRulesRequestBuilderGetRequestConfiguration $requestConfiguration = null): RequestInformation {
        $requestInfo = new RequestInformation();
        $requestInfo->urlTemplate = $this->urlTemplate;
        $requestInfo->pathParameters = $this->pathParameters;
        $requestInfo->httpMethod = HttpMethod::GET;
        if ($requestConfiguration !== null) {
            $requestInfo->addHeaders($requestConfiguration->headers);
            $requestInfo->addRequestOptions(...$requestConfiguration->options);
        }
        $requestInfo->tryAddHeader('Accept', "application/json");
        return $requestInfo;
    }

    /**
     * Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
     * @param string $rawUrl The raw URL to use for the request builder.
     * @return SendingRulesRequestBuilder
    */
    public function withUrl(string $rawUrl): SendingRulesRequestBuilder {
        return new SendingRulesRequestBuilder($rawUrl, $this->requestAdapter);
    }

}
