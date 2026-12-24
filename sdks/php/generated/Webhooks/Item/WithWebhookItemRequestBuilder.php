<?php

namespace Sphericon\Generated\Webhooks\Item;

use Exception;
use Http\Promise\Promise;
use Microsoft\Kiota\Abstractions\BaseRequestBuilder;
use Microsoft\Kiota\Abstractions\HttpMethod;
use Microsoft\Kiota\Abstractions\RequestAdapter;
use Microsoft\Kiota\Abstractions\RequestInformation;
use Sphericon\Generated\Models\ProblemDetails;
use Sphericon\Generated\Models\UpdateWebhookInput;
use Sphericon\Generated\Models\WebhookResource;
use Sphericon\Generated\Webhooks\Item\Attempts\AttemptsRequestBuilder;
use Sphericon\Generated\Webhooks\Item\Redeliveries\RedeliveriesRequestBuilder;
use Sphericon\Generated\Webhooks\Item\SecretRotations\SecretRotationsRequestBuilder;
use Sphericon\Generated\Webhooks\Item\TestDeliveries\TestDeliveriesRequestBuilder;

/**
 * Builds and executes requests for operations under /webhooks/{webhookId}
*/
class WithWebhookItemRequestBuilder extends BaseRequestBuilder 
{
    /**
     * The attempts property
    */
    public function attempts(): AttemptsRequestBuilder {
        return new AttemptsRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The redeliveries property
    */
    public function redeliveries(): RedeliveriesRequestBuilder {
        return new RedeliveriesRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The secretRotations property
    */
    public function secretRotations(): SecretRotationsRequestBuilder {
        return new SecretRotationsRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The testDeliveries property
    */
    public function testDeliveries(): TestDeliveriesRequestBuilder {
        return new TestDeliveriesRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * Instantiates a new WithWebhookItemRequestBuilder and sets the default values.
     * @param array<string, mixed>|string $pathParametersOrRawUrl Path parameters for the request or a String representing the raw URL.
     * @param RequestAdapter $requestAdapter The request adapter to use to execute the requests.
    */
    public function __construct($pathParametersOrRawUrl, RequestAdapter $requestAdapter) {
        parent::__construct($requestAdapter, [], '{+baseurl}/webhooks/{webhookId}');
        if (is_array($pathParametersOrRawUrl)) {
            $this->pathParameters = $pathParametersOrRawUrl;
        } else {
            $this->pathParameters = ['request-raw-url' => $pathParametersOrRawUrl];
        }
    }

    /**
     * Delete a Webhook endpoint
     * @param WithWebhookItemRequestBuilderDeleteRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<void|null>
     * @throws Exception
    */
    public function delete(?WithWebhookItemRequestBuilderDeleteRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toDeleteRequestInformation($requestConfiguration);
        $errorMappings = [
                '429' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendNoContentAsync($requestInfo, $errorMappings);
    }

    /**
     * Read a Webhook endpoint by its id. The answer's `ETag` is its Revision
     * @param WithWebhookItemRequestBuilderGetRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<WebhookResource|null>
     * @throws Exception
    */
    public function get(?WithWebhookItemRequestBuilderGetRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toGetRequestInformation($requestConfiguration);
        $errorMappings = [
                '429' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendAsync($requestInfo, [WebhookResource::class, 'createFromDiscriminatorValue'], $errorMappings);
    }

    /**
     * Update a webhook endpoint. Keeping or selecting Suppression events also requires suppressions:write, and `audit.entry` audit:read.
     * @param UpdateWebhookInput $body Request body for updating a webhook endpoint
     * @param WithWebhookItemRequestBuilderPatchRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<WebhookResource|null>
     * @throws Exception
    */
    public function patch(UpdateWebhookInput $body, ?WithWebhookItemRequestBuilderPatchRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toPatchRequestInformation($body, $requestConfiguration);
        $errorMappings = [
                '412' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
                '428' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
                '429' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendAsync($requestInfo, [WebhookResource::class, 'createFromDiscriminatorValue'], $errorMappings);
    }

    /**
     * Delete a Webhook endpoint
     * @param WithWebhookItemRequestBuilderDeleteRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toDeleteRequestInformation(?WithWebhookItemRequestBuilderDeleteRequestConfiguration $requestConfiguration = null): RequestInformation {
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
     * Read a Webhook endpoint by its id. The answer's `ETag` is its Revision
     * @param WithWebhookItemRequestBuilderGetRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toGetRequestInformation(?WithWebhookItemRequestBuilderGetRequestConfiguration $requestConfiguration = null): RequestInformation {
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
     * Update a webhook endpoint. Keeping or selecting Suppression events also requires suppressions:write, and `audit.entry` audit:read.
     * @param UpdateWebhookInput $body Request body for updating a webhook endpoint
     * @param WithWebhookItemRequestBuilderPatchRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toPatchRequestInformation(UpdateWebhookInput $body, ?WithWebhookItemRequestBuilderPatchRequestConfiguration $requestConfiguration = null): RequestInformation {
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
     * @return WithWebhookItemRequestBuilder
    */
    public function withUrl(string $rawUrl): WithWebhookItemRequestBuilder {
        return new WithWebhookItemRequestBuilder($rawUrl, $this->requestAdapter);
    }

}
