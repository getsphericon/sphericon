<?php

namespace Sphericon\Generated\Contacts\Exports;

use Exception;
use Http\Promise\Promise;
use Microsoft\Kiota\Abstractions\BaseRequestBuilder;
use Microsoft\Kiota\Abstractions\HttpMethod;
use Microsoft\Kiota\Abstractions\RequestAdapter;
use Microsoft\Kiota\Abstractions\RequestInformation;
use Sphericon\Generated\Models\ContactExportDocument;
use Sphericon\Generated\Models\ContactExportInput;
use Sphericon\Generated\Models\ProblemDetails;

/**
 * Builds and executes requests for operations under /contacts/exports
*/
class ExportsRequestBuilder extends BaseRequestBuilder 
{
    /**
     * Instantiates a new ExportsRequestBuilder and sets the default values.
     * @param array<string, mixed>|string $pathParametersOrRawUrl Path parameters for the request or a String representing the raw URL.
     * @param RequestAdapter $requestAdapter The request adapter to use to execute the requests.
    */
    public function __construct($pathParametersOrRawUrl, RequestAdapter $requestAdapter) {
        parent::__construct($requestAdapter, [], '{+baseurl}/contacts/exports');
        if (is_array($pathParametersOrRawUrl)) {
            $this->pathParameters = $pathParametersOrRawUrl;
        } else {
            $this->pathParameters = ['request-raw-url' => $pathParametersOrRawUrl];
        }
    }

    /**
     * Export everything held about one contact as a streamed JSON download: thecontact, its custom fields, tags, visitors, all events, its opt-outs(unsubscribes, suppressions, confirmations) and delivery metadata. Renderedmessage bodies are not included. The body names the contact by exactly one of`id` or `email`: no address is ever put in a URL (ADR 0222).
     * @param ContactExportInput $body The Contact a Data export names: exactly one of `id` or `email`.
     * @param ExportsRequestBuilderPostRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<ContactExportDocument|null>
     * @throws Exception
    */
    public function post(ContactExportInput $body, ?ExportsRequestBuilderPostRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toPostRequestInformation($body, $requestConfiguration);
        $errorMappings = [
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendAsync($requestInfo, [ContactExportDocument::class, 'createFromDiscriminatorValue'], $errorMappings);
    }

    /**
     * Export everything held about one contact as a streamed JSON download: thecontact, its custom fields, tags, visitors, all events, its opt-outs(unsubscribes, suppressions, confirmations) and delivery metadata. Renderedmessage bodies are not included. The body names the contact by exactly one of`id` or `email`: no address is ever put in a URL (ADR 0222).
     * @param ContactExportInput $body The Contact a Data export names: exactly one of `id` or `email`.
     * @param ExportsRequestBuilderPostRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toPostRequestInformation(ContactExportInput $body, ?ExportsRequestBuilderPostRequestConfiguration $requestConfiguration = null): RequestInformation {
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
     * @return ExportsRequestBuilder
    */
    public function withUrl(string $rawUrl): ExportsRequestBuilder {
        return new ExportsRequestBuilder($rawUrl, $this->requestAdapter);
    }

}
