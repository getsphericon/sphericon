<?php

namespace Sphericon\Generated\Contacts\Lookups;

use Exception;
use Http\Promise\Promise;
use Microsoft\Kiota\Abstractions\BaseRequestBuilder;
use Microsoft\Kiota\Abstractions\HttpMethod;
use Microsoft\Kiota\Abstractions\RequestAdapter;
use Microsoft\Kiota\Abstractions\RequestInformation;
use Sphericon\Generated\Models\LookupContactInput;
use Sphericon\Generated\Models\LookupContactResult;
use Sphericon\Generated\Models\ProblemDetails;

/**
 * Builds and executes requests for operations under /contacts/lookups
*/
class LookupsRequestBuilder extends BaseRequestBuilder 
{
    /**
     * Instantiates a new LookupsRequestBuilder and sets the default values.
     * @param array<string, mixed>|string $pathParametersOrRawUrl Path parameters for the request or a String representing the raw URL.
     * @param RequestAdapter $requestAdapter The request adapter to use to execute the requests.
    */
    public function __construct($pathParametersOrRawUrl, RequestAdapter $requestAdapter) {
        parent::__construct($requestAdapter, [], '{+baseurl}/contacts/lookups');
        if (is_array($pathParametersOrRawUrl)) {
            $this->pathParameters = $pathParametersOrRawUrl;
        } else {
            $this->pathParameters = ['request-raw-url' => $pathParametersOrRawUrl];
        }
    }

    /**
     * Find the contact that holds an email address, a phone number or a subject id, without readingthrough the list. The key travels in the body. It only reads.
     * @param LookupContactInput $body The alias key that names the Contact to look up
     * @param LookupsRequestBuilderPostRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<LookupContactResult|null>
     * @throws Exception
    */
    public function post(LookupContactInput $body, ?LookupsRequestBuilderPostRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toPostRequestInformation($body, $requestConfiguration);
        $errorMappings = [
                '429' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendAsync($requestInfo, [LookupContactResult::class, 'createFromDiscriminatorValue'], $errorMappings);
    }

    /**
     * Find the contact that holds an email address, a phone number or a subject id, without readingthrough the list. The key travels in the body. It only reads.
     * @param LookupContactInput $body The alias key that names the Contact to look up
     * @param LookupsRequestBuilderPostRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toPostRequestInformation(LookupContactInput $body, ?LookupsRequestBuilderPostRequestConfiguration $requestConfiguration = null): RequestInformation {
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
     * @return LookupsRequestBuilder
    */
    public function withUrl(string $rawUrl): LookupsRequestBuilder {
        return new LookupsRequestBuilder($rawUrl, $this->requestAdapter);
    }

}
