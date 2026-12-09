<?php

namespace Sphericon\Generated\Broadcasts\Sms\Item;

use Exception;
use Http\Promise\Promise;
use Microsoft\Kiota\Abstractions\BaseRequestBuilder;
use Microsoft\Kiota\Abstractions\HttpMethod;
use Microsoft\Kiota\Abstractions\RequestAdapter;
use Microsoft\Kiota\Abstractions\RequestInformation;
use Sphericon\Generated\Broadcasts\Sms\Item\TestSend\TestSendRequestBuilder;
use Sphericon\Generated\Models\ProblemDetails;
use Sphericon\Generated\Models\SmsBroadcastResource;
use Sphericon\Generated\Models\UpdateSmsBroadcastInput;

/**
 * Builds and executes requests for operations under /broadcasts/sms/{id}
*/
class SmsItemRequestBuilder extends BaseRequestBuilder 
{
    /**
     * The testSend property
    */
    public function testSend(): TestSendRequestBuilder {
        return new TestSendRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * Instantiates a new SmsItemRequestBuilder and sets the default values.
     * @param array<string, mixed>|string $pathParametersOrRawUrl Path parameters for the request or a String representing the raw URL.
     * @param RequestAdapter $requestAdapter The request adapter to use to execute the requests.
    */
    public function __construct($pathParametersOrRawUrl, RequestAdapter $requestAdapter) {
        parent::__construct($requestAdapter, [], '{+baseurl}/broadcasts/sms/{id}');
        if (is_array($pathParametersOrRawUrl)) {
            $this->pathParameters = $pathParametersOrRawUrl;
        } else {
            $this->pathParameters = ['request-raw-url' => $pathParametersOrRawUrl];
        }
    }

    /**
     * Read an SMS broadcast
     * @param SmsItemRequestBuilderGetRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<SmsBroadcastResource|null>
     * @throws Exception
    */
    public function get(?SmsItemRequestBuilderGetRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toGetRequestInformation($requestConfiguration);
        $errorMappings = [
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendAsync($requestInfo, [SmsBroadcastResource::class, 'createFromDiscriminatorValue'], $errorMappings);
    }

    /**
     * Update a draft SMS broadcast. An archived broadcast is a 409, and so is one past draft.
     * @param UpdateSmsBroadcastInput $body Request body for updating a draft SMS broadcast: an omitted field keeps its value, null clears it
     * @param SmsItemRequestBuilderPutRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<SmsBroadcastResource|null>
     * @throws Exception
    */
    public function put(UpdateSmsBroadcastInput $body, ?SmsItemRequestBuilderPutRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toPutRequestInformation($body, $requestConfiguration);
        $errorMappings = [
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendAsync($requestInfo, [SmsBroadcastResource::class, 'createFromDiscriminatorValue'], $errorMappings);
    }

    /**
     * Read an SMS broadcast
     * @param SmsItemRequestBuilderGetRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toGetRequestInformation(?SmsItemRequestBuilderGetRequestConfiguration $requestConfiguration = null): RequestInformation {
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
     * Update a draft SMS broadcast. An archived broadcast is a 409, and so is one past draft.
     * @param UpdateSmsBroadcastInput $body Request body for updating a draft SMS broadcast: an omitted field keeps its value, null clears it
     * @param SmsItemRequestBuilderPutRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toPutRequestInformation(UpdateSmsBroadcastInput $body, ?SmsItemRequestBuilderPutRequestConfiguration $requestConfiguration = null): RequestInformation {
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
     * @return SmsItemRequestBuilder
    */
    public function withUrl(string $rawUrl): SmsItemRequestBuilder {
        return new SmsItemRequestBuilder($rawUrl, $this->requestAdapter);
    }

}
