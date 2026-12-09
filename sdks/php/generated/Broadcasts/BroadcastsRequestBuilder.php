<?php

namespace Sphericon\Generated\Broadcasts;

use Exception;
use Http\Promise\Promise;
use Microsoft\Kiota\Abstractions\BaseRequestBuilder;
use Microsoft\Kiota\Abstractions\HttpMethod;
use Microsoft\Kiota\Abstractions\RequestAdapter;
use Microsoft\Kiota\Abstractions\RequestInformation;
use Sphericon\Generated\Broadcasts\Email\EmailRequestBuilder;
use Sphericon\Generated\Broadcasts\Item\BroadcastsItemRequestBuilder;
use Sphericon\Generated\Broadcasts\Sms\SmsRequestBuilder;
use Sphericon\Generated\Broadcasts\Telegram\TelegramRequestBuilder;
use Sphericon\Generated\Models\ProblemDetails;

/**
 * Builds and executes requests for operations under /broadcasts
*/
class BroadcastsRequestBuilder extends BaseRequestBuilder 
{
    /**
     * The email property
    */
    public function email(): EmailRequestBuilder {
        return new EmailRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The sms property
    */
    public function sms(): SmsRequestBuilder {
        return new SmsRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The telegram property
    */
    public function telegram(): TelegramRequestBuilder {
        return new TelegramRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * Gets an item from the Sphericon/Generated.broadcasts.item collection
     * @param string $id Unique identifier
     * @return BroadcastsItemRequestBuilder
    */
    public function byId(string $id): BroadcastsItemRequestBuilder {
        $urlTplParams = $this->pathParameters;
        $urlTplParams['id'] = $id;
        return new BroadcastsItemRequestBuilder($urlTplParams, $this->requestAdapter);
    }

    /**
     * Instantiates a new BroadcastsRequestBuilder and sets the default values.
     * @param array<string, mixed>|string $pathParametersOrRawUrl Path parameters for the request or a String representing the raw URL.
     * @param RequestAdapter $requestAdapter The request adapter to use to execute the requests.
    */
    public function __construct($pathParametersOrRawUrl, RequestAdapter $requestAdapter) {
        parent::__construct($requestAdapter, [], '{+baseurl}/broadcasts{?archived,channel,page,pageSize}');
        if (is_array($pathParametersOrRawUrl)) {
            $this->pathParameters = $pathParametersOrRawUrl;
        } else {
            $this->pathParameters = ['request-raw-url' => $pathParametersOrRawUrl];
        }
    }

    /**
     * List the broadcasts of every Channel, each as its summary
     * @param BroadcastsRequestBuilderGetRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<BroadcastsGetResponse|null>
     * @throws Exception
    */
    public function get(?BroadcastsRequestBuilderGetRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toGetRequestInformation($requestConfiguration);
        $errorMappings = [
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendAsync($requestInfo, [BroadcastsGetResponse::class, 'createFromDiscriminatorValue'], $errorMappings);
    }

    /**
     * List the broadcasts of every Channel, each as its summary
     * @param BroadcastsRequestBuilderGetRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toGetRequestInformation(?BroadcastsRequestBuilderGetRequestConfiguration $requestConfiguration = null): RequestInformation {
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
     * Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
     * @param string $rawUrl The raw URL to use for the request builder.
     * @return BroadcastsRequestBuilder
    */
    public function withUrl(string $rawUrl): BroadcastsRequestBuilder {
        return new BroadcastsRequestBuilder($rawUrl, $this->requestAdapter);
    }

}
