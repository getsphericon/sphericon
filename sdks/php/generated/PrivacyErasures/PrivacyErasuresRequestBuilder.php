<?php

namespace Sphericon\Generated\PrivacyErasures;

use Exception;
use Http\Promise\Promise;
use Microsoft\Kiota\Abstractions\BaseRequestBuilder;
use Microsoft\Kiota\Abstractions\HttpMethod;
use Microsoft\Kiota\Abstractions\RequestAdapter;
use Microsoft\Kiota\Abstractions\RequestInformation;
use Sphericon\Generated\Models\PrivacyErasureInput;
use Sphericon\Generated\Models\ProblemDetails;

/**
 * Builds and executes requests for operations under /privacy-erasures
*/
class PrivacyErasuresRequestBuilder extends BaseRequestBuilder 
{
    /**
     * Instantiates a new PrivacyErasuresRequestBuilder and sets the default values.
     * @param array<string, mixed>|string $pathParametersOrRawUrl Path parameters for the request or a String representing the raw URL.
     * @param RequestAdapter $requestAdapter The request adapter to use to execute the requests.
    */
    public function __construct($pathParametersOrRawUrl, RequestAdapter $requestAdapter) {
        parent::__construct($requestAdapter, [], '{+baseurl}/privacy-erasures');
        if (is_array($pathParametersOrRawUrl)) {
            $this->pathParameters = $pathParametersOrRawUrl;
        } else {
            $this->pathParameters = ['request-raw-url' => $pathParametersOrRawUrl];
        }
    }

    /**
     * Erase by email address or phone number (GDPR Art. 17, a Privacy request): the same Erasure as deleting thecontact that holds it. It needs no contact: what else carries the address or number is removed oranonymized, and it succeeds also when nothing holds it. The address travels in the body (ADR 0222). Requires the contacts:erase scope.
     * @param PrivacyErasureInput $body The person a Privacy request erases. The address travels in the body: no address is ever put in a URL (ADR 0222, ADR 0330).
     * @param PrivacyErasuresRequestBuilderPostRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<void|null>
     * @throws Exception
    */
    public function post(PrivacyErasureInput $body, ?PrivacyErasuresRequestBuilderPostRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toPostRequestInformation($body, $requestConfiguration);
        $errorMappings = [
                '429' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendNoContentAsync($requestInfo, $errorMappings);
    }

    /**
     * Erase by email address or phone number (GDPR Art. 17, a Privacy request): the same Erasure as deleting thecontact that holds it. It needs no contact: what else carries the address or number is removed oranonymized, and it succeeds also when nothing holds it. The address travels in the body (ADR 0222). Requires the contacts:erase scope.
     * @param PrivacyErasureInput $body The person a Privacy request erases. The address travels in the body: no address is ever put in a URL (ADR 0222, ADR 0330).
     * @param PrivacyErasuresRequestBuilderPostRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toPostRequestInformation(PrivacyErasureInput $body, ?PrivacyErasuresRequestBuilderPostRequestConfiguration $requestConfiguration = null): RequestInformation {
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
     * @return PrivacyErasuresRequestBuilder
    */
    public function withUrl(string $rawUrl): PrivacyErasuresRequestBuilder {
        return new PrivacyErasuresRequestBuilder($rawUrl, $this->requestAdapter);
    }

}
