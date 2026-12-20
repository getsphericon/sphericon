<?php

namespace Sphericon\Generated\Connections\Item\RunCustomerImport;

use Exception;
use Http\Promise\Promise;
use Microsoft\Kiota\Abstractions\BaseRequestBuilder;
use Microsoft\Kiota\Abstractions\HttpMethod;
use Microsoft\Kiota\Abstractions\RequestAdapter;
use Microsoft\Kiota\Abstractions\RequestInformation;
use Sphericon\Generated\Models\CustomerImportPage;
use Sphericon\Generated\Models\CustomerImportPageInput;
use Sphericon\Generated\Models\ProblemDetails;

/**
 * Builds and executes requests for operations under /connections/{connectionId}/run-customer-import
*/
class RunCustomerImportRequestBuilder extends BaseRequestBuilder 
{
    /**
     * Instantiates a new RunCustomerImportRequestBuilder and sets the default values.
     * @param array<string, mixed>|string $pathParametersOrRawUrl Path parameters for the request or a String representing the raw URL.
     * @param RequestAdapter $requestAdapter The request adapter to use to execute the requests.
    */
    public function __construct($pathParametersOrRawUrl, RequestAdapter $requestAdapter) {
        parent::__construct($requestAdapter, [], '{+baseurl}/connections/{connectionId}/run-customer-import');
        if (is_array($pathParametersOrRawUrl)) {
            $this->pathParameters = $pathParametersOrRawUrl;
        } else {
            $this->pathParameters = ['request-raw-url' => $pathParametersOrRawUrl];
        }
    }

    /**
     * Import one page of customers using the saved configuration.
     * @param CustomerImportPageInput $body The request body
     * @param RunCustomerImportRequestBuilderPostRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<CustomerImportPage|null>
     * @throws Exception
    */
    public function post(CustomerImportPageInput $body, ?RunCustomerImportRequestBuilderPostRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toPostRequestInformation($body, $requestConfiguration);
        $errorMappings = [
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendAsync($requestInfo, [CustomerImportPage::class, 'createFromDiscriminatorValue'], $errorMappings);
    }

    /**
     * Import one page of customers using the saved configuration.
     * @param CustomerImportPageInput $body The request body
     * @param RunCustomerImportRequestBuilderPostRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toPostRequestInformation(CustomerImportPageInput $body, ?RunCustomerImportRequestBuilderPostRequestConfiguration $requestConfiguration = null): RequestInformation {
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
     * @return RunCustomerImportRequestBuilder
    */
    public function withUrl(string $rawUrl): RunCustomerImportRequestBuilder {
        return new RunCustomerImportRequestBuilder($rawUrl, $this->requestAdapter);
    }

}
