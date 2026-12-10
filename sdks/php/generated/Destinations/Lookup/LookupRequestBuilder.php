<?php

namespace Sphericon\Generated\Destinations\Lookup;

use Exception;
use Http\Promise\Promise;
use Microsoft\Kiota\Abstractions\BaseRequestBuilder;
use Microsoft\Kiota\Abstractions\HttpMethod;
use Microsoft\Kiota\Abstractions\RequestAdapter;
use Microsoft\Kiota\Abstractions\RequestInformation;
use Sphericon\Generated\Models\DestinationState;
use Sphericon\Generated\Models\LookupDestinationInput;
use Sphericon\Generated\Models\ProblemDetails;

/**
 * Builds and executes requests for operations under /destinations/lookup
*/
class LookupRequestBuilder extends BaseRequestBuilder 
{
    /**
     * Instantiates a new LookupRequestBuilder and sets the default values.
     * @param array<string, mixed>|string $pathParametersOrRawUrl Path parameters for the request or a String representing the raw URL.
     * @param RequestAdapter $requestAdapter The request adapter to use to execute the requests.
    */
    public function __construct($pathParametersOrRawUrl, RequestAdapter $requestAdapter) {
        parent::__construct($requestAdapter, [], '{+baseurl}/destinations/lookup');
        if (is_array($pathParametersOrRawUrl)) {
            $this->pathParameters = $pathParametersOrRawUrl;
        } else {
            $this->pathParameters = ['request-raw-url' => $pathParametersOrRawUrl];
        }
    }

    /**
     * Look up the state of a Destination by its address, which travels in the body so that nopersonal data is in a URL: its Suppression, its Confirmation, its Unsubscribes and itsEngagement tracking consent in one answer. It works for an address no Contact holds, such asone suppressed before the person signed up, and it answers the rows the send path reads. Itonly reads and takes no `Idempotency-Key`.
     * @param LookupDestinationInput $body Request body for looking up a Destination: the address travels in the body, never in a URL
     * @param LookupRequestBuilderPostRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<DestinationState|null>
     * @throws Exception
    */
    public function post(LookupDestinationInput $body, ?LookupRequestBuilderPostRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toPostRequestInformation($body, $requestConfiguration);
        $errorMappings = [
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendAsync($requestInfo, [DestinationState::class, 'createFromDiscriminatorValue'], $errorMappings);
    }

    /**
     * Look up the state of a Destination by its address, which travels in the body so that nopersonal data is in a URL: its Suppression, its Confirmation, its Unsubscribes and itsEngagement tracking consent in one answer. It works for an address no Contact holds, such asone suppressed before the person signed up, and it answers the rows the send path reads. Itonly reads and takes no `Idempotency-Key`.
     * @param LookupDestinationInput $body Request body for looking up a Destination: the address travels in the body, never in a URL
     * @param LookupRequestBuilderPostRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toPostRequestInformation(LookupDestinationInput $body, ?LookupRequestBuilderPostRequestConfiguration $requestConfiguration = null): RequestInformation {
        $requestInfo = new RequestInformation();
        $requestInfo->urlTemplate = $this->urlTemplate;
        $requestInfo->pathParameters = $this->pathParameters;
        $requestInfo->httpMethod = HttpMethod::POST;
        if ($requestConfiguration !== null) {
            $requestInfo->addHeaders($requestConfiguration->headers);
            $requestInfo->addRequestOptions(...$requestConfiguration->options);
        }
        $requestInfo->tryAddHeader('Accept', "application/json");
        $requestInfo->setContentFromParsable($this->requestAdapter, "application/json", $body);
        return $requestInfo;
    }

    /**
     * Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
     * @param string $rawUrl The raw URL to use for the request builder.
     * @return LookupRequestBuilder
    */
    public function withUrl(string $rawUrl): LookupRequestBuilder {
        return new LookupRequestBuilder($rawUrl, $this->requestAdapter);
    }

}
