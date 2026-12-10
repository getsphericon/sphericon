<?php

namespace Sphericon\Generated\Contacts\Erasures;

use Exception;
use Http\Promise\Promise;
use Microsoft\Kiota\Abstractions\BaseRequestBuilder;
use Microsoft\Kiota\Abstractions\HttpMethod;
use Microsoft\Kiota\Abstractions\RequestAdapter;
use Microsoft\Kiota\Abstractions\RequestInformation;
use Sphericon\Generated\Models\ContactErasureInput;
use Sphericon\Generated\Models\ProblemDetails;

/**
 * Builds and executes requests for operations under /contacts/erasures
*/
class ErasuresRequestBuilder extends BaseRequestBuilder 
{
    /**
     * Instantiates a new ErasuresRequestBuilder and sets the default values.
     * @param array<string, mixed>|string $pathParametersOrRawUrl Path parameters for the request or a String representing the raw URL.
     * @param RequestAdapter $requestAdapter The request adapter to use to execute the requests.
    */
    public function __construct($pathParametersOrRawUrl, RequestAdapter $requestAdapter) {
        parent::__construct($requestAdapter, [], '{+baseurl}/contacts/erasures');
        if (is_array($pathParametersOrRawUrl)) {
            $this->pathParameters = $pathParametersOrRawUrl;
        } else {
            $this->pathParameters = ['request-raw-url' => $pathParametersOrRawUrl];
        }
    }

    /**
     * Erase a contact by `id`, by `email` (also anonymizes delivery records to an address thatnever had a contact) or by `visitorId` (an anonymous visitor and its events), exactly one ofthe three, named in the body (GDPR Art. 17; ADR 0222). The same rules as deleting by idapply. Requires the contacts:erase scope.
     * @param ContactErasureInput $body The Contact an Erasure names: exactly one of `id`, `email` or `visitorId`.
     * @param ErasuresRequestBuilderPostRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<void|null>
     * @throws Exception
    */
    public function post(ContactErasureInput $body, ?ErasuresRequestBuilderPostRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toPostRequestInformation($body, $requestConfiguration);
        $errorMappings = [
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendNoContentAsync($requestInfo, $errorMappings);
    }

    /**
     * Erase a contact by `id`, by `email` (also anonymizes delivery records to an address thatnever had a contact) or by `visitorId` (an anonymous visitor and its events), exactly one ofthe three, named in the body (GDPR Art. 17; ADR 0222). The same rules as deleting by idapply. Requires the contacts:erase scope.
     * @param ContactErasureInput $body The Contact an Erasure names: exactly one of `id`, `email` or `visitorId`.
     * @param ErasuresRequestBuilderPostRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toPostRequestInformation(ContactErasureInput $body, ?ErasuresRequestBuilderPostRequestConfiguration $requestConfiguration = null): RequestInformation {
        $requestInfo = new RequestInformation();
        $requestInfo->urlTemplate = $this->urlTemplate;
        $requestInfo->pathParameters = $this->pathParameters;
        $requestInfo->httpMethod = HttpMethod::POST;
        if ($requestConfiguration !== null) {
            $requestInfo->addHeaders($requestConfiguration->headers);
            $requestInfo->addRequestOptions(...$requestConfiguration->options);
        }
        $requestInfo->tryAddHeader('Accept', "application/problem+json");
        $requestInfo->setContentFromParsable($this->requestAdapter, "application/json", $body);
        return $requestInfo;
    }

    /**
     * Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
     * @param string $rawUrl The raw URL to use for the request builder.
     * @return ErasuresRequestBuilder
    */
    public function withUrl(string $rawUrl): ErasuresRequestBuilder {
        return new ErasuresRequestBuilder($rawUrl, $this->requestAdapter);
    }

}
