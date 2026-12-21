<?php

namespace Sphericon\Generated\Connections\Item\CustomerImport;

use Exception;
use Http\Promise\Promise;
use Microsoft\Kiota\Abstractions\BaseRequestBuilder;
use Microsoft\Kiota\Abstractions\HttpMethod;
use Microsoft\Kiota\Abstractions\RequestAdapter;
use Microsoft\Kiota\Abstractions\RequestInformation;
use Sphericon\Generated\Connections\Item\CustomerImport\Previews\PreviewsRequestBuilder;
use Sphericon\Generated\Connections\Item\CustomerImport\Run\RunRequestBuilder;
use Sphericon\Generated\Models\CustomerImportSettings;
use Sphericon\Generated\Models\ProblemDetails;
use Sphericon\Generated\Models\SetCustomerImportInput;

/**
 * Builds and executes requests for operations under /connections/{connectionId}/customer-import
*/
class CustomerImportRequestBuilder extends BaseRequestBuilder 
{
    /**
     * The previews property
    */
    public function previews(): PreviewsRequestBuilder {
        return new PreviewsRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The run property
    */
    public function run(): RunRequestBuilder {
        return new RunRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * Instantiates a new CustomerImportRequestBuilder and sets the default values.
     * @param array<string, mixed>|string $pathParametersOrRawUrl Path parameters for the request or a String representing the raw URL.
     * @param RequestAdapter $requestAdapter The request adapter to use to execute the requests.
    */
    public function __construct($pathParametersOrRawUrl, RequestAdapter $requestAdapter) {
        parent::__construct($requestAdapter, [], '{+baseurl}/connections/{connectionId}/customer-import?streamId={streamId}');
        if (is_array($pathParametersOrRawUrl)) {
            $this->pathParameters = $pathParametersOrRawUrl;
        } else {
            $this->pathParameters = ['request-raw-url' => $pathParametersOrRawUrl];
        }
    }

    /**
     * Read the saved import mode and the fields selected for manual import.
     * @param CustomerImportRequestBuilderGetRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<CustomerImportSettings|null>
     * @throws Exception
    */
    public function get(?CustomerImportRequestBuilderGetRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toGetRequestInformation($requestConfiguration);
        $errorMappings = [
                '429' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendAsync($requestInfo, [CustomerImportSettings::class, 'createFromDiscriminatorValue'], $errorMappings);
    }

    /**
     * Save the import mode and the fields selected for manual import. The answer reads back what was saved.
     * @param SetCustomerImportInput $body The request body
     * @param CustomerImportRequestBuilderPatchRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<CustomerImportSettings|null>
     * @throws Exception
    */
    public function patch(SetCustomerImportInput $body, ?CustomerImportRequestBuilderPatchRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toPatchRequestInformation($body, $requestConfiguration);
        $errorMappings = [
                '429' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendAsync($requestInfo, [CustomerImportSettings::class, 'createFromDiscriminatorValue'], $errorMappings);
    }

    /**
     * Read the saved import mode and the fields selected for manual import.
     * @param CustomerImportRequestBuilderGetRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toGetRequestInformation(?CustomerImportRequestBuilderGetRequestConfiguration $requestConfiguration = null): RequestInformation {
        $requestInfo = new RequestInformation();
        $requestInfo->urlTemplate = $this->urlTemplate;
        $requestInfo->pathParameters = $this->pathParameters;
        $requestInfo->httpMethod = HttpMethod::GET;
        if ($requestConfiguration !== null) {
            $requestInfo->addHeaders($requestConfiguration->headers);
            if ($requestConfiguration->queryParameters !== null) {
                $requestInfo->setQueryParameters($requestConfiguration->queryParameters);
            }
            $requestInfo->addRequestOptions(...$requestConfiguration->options);
        }
        $requestInfo->tryAddHeader('Accept', "application/json");
        return $requestInfo;
    }

    /**
     * Save the import mode and the fields selected for manual import. The answer reads back what was saved.
     * @param SetCustomerImportInput $body The request body
     * @param CustomerImportRequestBuilderPatchRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toPatchRequestInformation(SetCustomerImportInput $body, ?CustomerImportRequestBuilderPatchRequestConfiguration $requestConfiguration = null): RequestInformation {
        $requestInfo = new RequestInformation();
        $requestInfo->urlTemplate = $this->urlTemplate;
        $requestInfo->pathParameters = $this->pathParameters;
        $requestInfo->httpMethod = HttpMethod::PATCH;
        if ($requestConfiguration !== null) {
            $requestInfo->addHeaders($requestConfiguration->headers);
            if ($requestConfiguration->queryParameters !== null) {
                $requestInfo->setQueryParameters($requestConfiguration->queryParameters);
            }
            $requestInfo->addRequestOptions(...$requestConfiguration->options);
        }
        $requestInfo->tryAddHeader('Accept', "application/json");
        $requestInfo->setContentFromParsable($this->requestAdapter, "application/merge-patch+json", $body);
        return $requestInfo;
    }

    /**
     * Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
     * @param string $rawUrl The raw URL to use for the request builder.
     * @return CustomerImportRequestBuilder
    */
    public function withUrl(string $rawUrl): CustomerImportRequestBuilder {
        return new CustomerImportRequestBuilder($rawUrl, $this->requestAdapter);
    }

}
