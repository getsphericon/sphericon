<?php

namespace Sphericon\Generated\Connections\Item;

use Exception;
use Http\Promise\Promise;
use Microsoft\Kiota\Abstractions\BaseRequestBuilder;
use Microsoft\Kiota\Abstractions\HttpMethod;
use Microsoft\Kiota\Abstractions\RequestAdapter;
use Microsoft\Kiota\Abstractions\RequestInformation;
use Sphericon\Generated\Connections\Item\Check\CheckRequestBuilder;
use Sphericon\Generated\Connections\Item\Dependencies\DependenciesRequestBuilder;
use Sphericon\Generated\Connections\Item\OrderEvents\OrderEventsRequestBuilder;
use Sphericon\Generated\Connections\Item\OrderImport\OrderImportRequestBuilder;
use Sphericon\Generated\Connections\Item\PreviewCustomerImport\PreviewCustomerImportRequestBuilder;
use Sphericon\Generated\Connections\Item\RevokeOauth\RevokeOauthRequestBuilder;
use Sphericon\Generated\Connections\Item\RunCustomerImport\RunCustomerImportRequestBuilder;
use Sphericon\Generated\Connections\Item\SenderOptions\SenderOptionsRequestBuilder;
use Sphericon\Generated\Connections\Item\SetCustomerImport\SetCustomerImportRequestBuilder;
use Sphericon\Generated\Connections\Item\SetOrderSubscription\SetOrderSubscriptionRequestBuilder;
use Sphericon\Generated\Connections\Item\SetPause\SetPauseRequestBuilder;
use Sphericon\Generated\Models\ConnectionResource;
use Sphericon\Generated\Models\ProblemDetails;
use Sphericon\Generated\Models\UpdateConnectionInput;

/**
 * Builds and executes requests for operations under /connections/{connectionId}
*/
class WithConnectionItemRequestBuilder extends BaseRequestBuilder 
{
    /**
     * The check property
    */
    public function check(): CheckRequestBuilder {
        return new CheckRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The dependencies property
    */
    public function dependencies(): DependenciesRequestBuilder {
        return new DependenciesRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The orderEvents property
    */
    public function orderEvents(): OrderEventsRequestBuilder {
        return new OrderEventsRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The orderImport property
    */
    public function orderImport(): OrderImportRequestBuilder {
        return new OrderImportRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The previewCustomerImport property
    */
    public function previewCustomerImport(): PreviewCustomerImportRequestBuilder {
        return new PreviewCustomerImportRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The revokeOauth property
    */
    public function revokeOauth(): RevokeOauthRequestBuilder {
        return new RevokeOauthRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The runCustomerImport property
    */
    public function runCustomerImport(): RunCustomerImportRequestBuilder {
        return new RunCustomerImportRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The senderOptions property
    */
    public function senderOptions(): SenderOptionsRequestBuilder {
        return new SenderOptionsRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The setCustomerImport property
    */
    public function setCustomerImport(): SetCustomerImportRequestBuilder {
        return new SetCustomerImportRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The setOrderSubscription property
    */
    public function setOrderSubscription(): SetOrderSubscriptionRequestBuilder {
        return new SetOrderSubscriptionRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The setPause property
    */
    public function setPause(): SetPauseRequestBuilder {
        return new SetPauseRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * Instantiates a new WithConnectionItemRequestBuilder and sets the default values.
     * @param array<string, mixed>|string $pathParametersOrRawUrl Path parameters for the request or a String representing the raw URL.
     * @param RequestAdapter $requestAdapter The request adapter to use to execute the requests.
    */
    public function __construct($pathParametersOrRawUrl, RequestAdapter $requestAdapter) {
        parent::__construct($requestAdapter, [], '{+baseurl}/connections/{connectionId}');
        if (is_array($pathParametersOrRawUrl)) {
            $this->pathParameters = $pathParametersOrRawUrl;
        } else {
            $this->pathParameters = ['request-raw-url' => $pathParametersOrRawUrl];
        }
    }

    /**
     * Remove an unused Connection and its authorization.
     * @param WithConnectionItemRequestBuilderDeleteRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<void|null>
     * @throws Exception
    */
    public function delete(?WithConnectionItemRequestBuilderDeleteRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toDeleteRequestInformation($requestConfiguration);
        $errorMappings = [
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendNoContentAsync($requestInfo, $errorMappings);
    }

    /**
     * Read a Connection's metadata.
     * @param WithConnectionItemRequestBuilderGetRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<ConnectionResource|null>
     * @throws Exception
    */
    public function get(?WithConnectionItemRequestBuilderGetRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toGetRequestInformation($requestConfiguration);
        $errorMappings = [
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendAsync($requestInfo, [ConnectionResource::class, 'createFromDiscriminatorValue'], $errorMappings);
    }

    /**
     * Update a Connection. New credentials are checked with the Provider like a new account's: a rejection answers 400 with a field error at `/authorization`. A rename sends none and is not checked.
     * @param UpdateConnectionInput $body Update the Connection's name. Supplied settings are verified for the same Provider account before saving.
     * @param WithConnectionItemRequestBuilderPutRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<ConnectionResource|null>
     * @throws Exception
    */
    public function put(UpdateConnectionInput $body, ?WithConnectionItemRequestBuilderPutRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toPutRequestInformation($body, $requestConfiguration);
        $errorMappings = [
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendAsync($requestInfo, [ConnectionResource::class, 'createFromDiscriminatorValue'], $errorMappings);
    }

    /**
     * Remove an unused Connection and its authorization.
     * @param WithConnectionItemRequestBuilderDeleteRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toDeleteRequestInformation(?WithConnectionItemRequestBuilderDeleteRequestConfiguration $requestConfiguration = null): RequestInformation {
        $requestInfo = new RequestInformation();
        $requestInfo->urlTemplate = $this->urlTemplate;
        $requestInfo->pathParameters = $this->pathParameters;
        $requestInfo->httpMethod = HttpMethod::DELETE;
        if ($requestConfiguration !== null) {
            $requestInfo->addHeaders($requestConfiguration->headers);
            $requestInfo->addRequestOptions(...$requestConfiguration->options);
        }
        $requestInfo->tryAddHeader('Accept', "application/problem+json");
        return $requestInfo;
    }

    /**
     * Read a Connection's metadata.
     * @param WithConnectionItemRequestBuilderGetRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toGetRequestInformation(?WithConnectionItemRequestBuilderGetRequestConfiguration $requestConfiguration = null): RequestInformation {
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
     * Update a Connection. New credentials are checked with the Provider like a new account's: a rejection answers 400 with a field error at `/authorization`. A rename sends none and is not checked.
     * @param UpdateConnectionInput $body Update the Connection's name. Supplied settings are verified for the same Provider account before saving.
     * @param WithConnectionItemRequestBuilderPutRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toPutRequestInformation(UpdateConnectionInput $body, ?WithConnectionItemRequestBuilderPutRequestConfiguration $requestConfiguration = null): RequestInformation {
        $requestInfo = new RequestInformation();
        $requestInfo->urlTemplate = $this->urlTemplate;
        $requestInfo->pathParameters = $this->pathParameters;
        $requestInfo->httpMethod = HttpMethod::PUT;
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
     * @return WithConnectionItemRequestBuilder
    */
    public function withUrl(string $rawUrl): WithConnectionItemRequestBuilder {
        return new WithConnectionItemRequestBuilder($rawUrl, $this->requestAdapter);
    }

}
