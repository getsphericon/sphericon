<?php

namespace Sphericon\Generated\Contacts\Item\DataExports;

use Exception;
use Http\Promise\Promise;
use Microsoft\Kiota\Abstractions\BaseRequestBuilder;
use Microsoft\Kiota\Abstractions\HttpMethod;
use Microsoft\Kiota\Abstractions\RequestAdapter;
use Microsoft\Kiota\Abstractions\RequestInformation;
use Sphericon\Generated\Models\ContactExportDocument;
use Sphericon\Generated\Models\ProblemDetails;

/**
 * Builds and executes requests for operations under /contacts/{contactId}/data-exports
*/
class DataExportsRequestBuilder extends BaseRequestBuilder 
{
    /**
     * Instantiates a new DataExportsRequestBuilder and sets the default values.
     * @param array<string, mixed>|string $pathParametersOrRawUrl Path parameters for the request or a String representing the raw URL.
     * @param RequestAdapter $requestAdapter The request adapter to use to execute the requests.
    */
    public function __construct($pathParametersOrRawUrl, RequestAdapter $requestAdapter) {
        parent::__construct($requestAdapter, [], '{+baseurl}/contacts/{contactId}/data-exports');
        if (is_array($pathParametersOrRawUrl)) {
            $this->pathParameters = $pathParametersOrRawUrl;
        } else {
            $this->pathParameters = ['request-raw-url' => $pathParametersOrRawUrl];
        }
    }

    /**
     * Export everything held about one contact as a streamed JSON download: thecontact, its custom fields, tags, visitors, all events, its opt-outs(unsubscribes, suppressions, confirmations) and delivery metadata. Renderedmessage bodies are not included. The download is `application/json`, a`ContactExportDocument`.
     * @param DataExportsRequestBuilderPostRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<ContactExportDocument|null>
     * @throws Exception
    */
    public function post(?DataExportsRequestBuilderPostRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toPostRequestInformation($requestConfiguration);
        $errorMappings = [
                '429' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendAsync($requestInfo, [ContactExportDocument::class, 'createFromDiscriminatorValue'], $errorMappings);
    }

    /**
     * Export everything held about one contact as a streamed JSON download: thecontact, its custom fields, tags, visitors, all events, its opt-outs(unsubscribes, suppressions, confirmations) and delivery metadata. Renderedmessage bodies are not included. The download is `application/json`, a`ContactExportDocument`.
     * @param DataExportsRequestBuilderPostRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toPostRequestInformation(?DataExportsRequestBuilderPostRequestConfiguration $requestConfiguration = null): RequestInformation {
        $requestInfo = new RequestInformation();
        $requestInfo->urlTemplate = $this->urlTemplate;
        $requestInfo->pathParameters = $this->pathParameters;
        $requestInfo->httpMethod = HttpMethod::POST;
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
     * @return DataExportsRequestBuilder
    */
    public function withUrl(string $rawUrl): DataExportsRequestBuilder {
        return new DataExportsRequestBuilder($rawUrl, $this->requestAdapter);
    }

}
