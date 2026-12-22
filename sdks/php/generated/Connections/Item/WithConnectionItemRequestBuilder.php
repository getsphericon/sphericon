<?php

namespace Sphericon\Generated\Connections\Item;

use Exception;
use Http\Promise\Promise;
use Microsoft\Kiota\Abstractions\BaseRequestBuilder;
use Microsoft\Kiota\Abstractions\HttpMethod;
use Microsoft\Kiota\Abstractions\RequestAdapter;
use Microsoft\Kiota\Abstractions\RequestInformation;
use Sphericon\Generated\Connections\Item\Authorization\AuthorizationRequestBuilder;
use Sphericon\Generated\Connections\Item\Checks\ChecksRequestBuilder;
use Sphericon\Generated\Connections\Item\CustomerImport\CustomerImportRequestBuilder;
use Sphericon\Generated\Connections\Item\Dependencies\DependenciesRequestBuilder;
use Sphericon\Generated\Connections\Item\EventImport\EventImportRequestBuilder;
use Sphericon\Generated\Connections\Item\OrderImport\OrderImportRequestBuilder;
use Sphericon\Generated\Connections\Item\Pause\PauseRequestBuilder;
use Sphericon\Generated\Connections\Item\Resume\ResumeRequestBuilder;
use Sphericon\Generated\Connections\Item\SenderOptions\SenderOptionsRequestBuilder;
use Sphericon\Generated\Connections\Item\StoreOrderDeliveries\StoreOrderDeliveriesRequestBuilder;
use Sphericon\Generated\Connections\Item\TopicSubscriptions\TopicSubscriptionsRequestBuilder;
use Sphericon\Generated\Models\ConnectionResource;
use Sphericon\Generated\Models\ProblemDetails;
use Sphericon\Generated\Models\UpdateConnectionInput;

/**
 * Builds and executes requests for operations under /connections/{connectionId}
*/
class WithConnectionItemRequestBuilder extends BaseRequestBuilder 
{
    /**
     * The authorization property
    */
    public function authorization(): AuthorizationRequestBuilder {
        return new AuthorizationRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The checks property
    */
    public function checks(): ChecksRequestBuilder {
        return new ChecksRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The customerImport property
    */
    public function customerImport(): CustomerImportRequestBuilder {
        return new CustomerImportRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The dependencies property
    */
    public function dependencies(): DependenciesRequestBuilder {
        return new DependenciesRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The eventImport property
    */
    public function eventImport(): EventImportRequestBuilder {
        return new EventImportRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The orderImport property
    */
    public function orderImport(): OrderImportRequestBuilder {
        return new OrderImportRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The pause property
    */
    public function pause(): PauseRequestBuilder {
        return new PauseRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The resume property
    */
    public function resume(): ResumeRequestBuilder {
        return new ResumeRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The senderOptions property
    */
    public function senderOptions(): SenderOptionsRequestBuilder {
        return new SenderOptionsRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The storeOrderDeliveries property
    */
    public function storeOrderDeliveries(): StoreOrderDeliveriesRequestBuilder {
        return new StoreOrderDeliveriesRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The topicSubscriptions property
    */
    public function topicSubscriptions(): TopicSubscriptionsRequestBuilder {
        return new TopicSubscriptionsRequestBuilder($this->pathParameters, $this->requestAdapter);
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
                '429' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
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
                '429' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendAsync($requestInfo, [ConnectionResource::class, 'createFromDiscriminatorValue'], $errorMappings);
    }

    /**
     * Update a Connection. New credentials are checked with the Provider like a new account's: a rejection answers 400 with a field error at `/authorization`. A rename sends none and is not checked.
     * @param UpdateConnectionInput $body Update the Connection's name and Provider limit. Supplied settings are verified for the same Provider account before saving.
     * @param WithConnectionItemRequestBuilderPatchRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<ConnectionResource|null>
     * @throws Exception
    */
    public function patch(UpdateConnectionInput $body, ?WithConnectionItemRequestBuilderPatchRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toPatchRequestInformation($body, $requestConfiguration);
        $errorMappings = [
                '429' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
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
     * @param UpdateConnectionInput $body Update the Connection's name and Provider limit. Supplied settings are verified for the same Provider account before saving.
     * @param WithConnectionItemRequestBuilderPatchRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toPatchRequestInformation(UpdateConnectionInput $body, ?WithConnectionItemRequestBuilderPatchRequestConfiguration $requestConfiguration = null): RequestInformation {
        $requestInfo = new RequestInformation();
        $requestInfo->urlTemplate = $this->urlTemplate;
        $requestInfo->pathParameters = $this->pathParameters;
        $requestInfo->httpMethod = HttpMethod::PATCH;
        if ($requestConfiguration !== null) {
            $requestInfo->addHeaders($requestConfiguration->headers);
            $requestInfo->addRequestOptions(...$requestConfiguration->options);
        }
        $requestInfo->tryAddHeader('Accept', "application/json");
        $requestInfo->setContentFromParsable($this->requestAdapter, "application/merge-patch+json", $body);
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
