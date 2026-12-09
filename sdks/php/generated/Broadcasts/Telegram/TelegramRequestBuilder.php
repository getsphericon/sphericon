<?php

namespace Sphericon\Generated\Broadcasts\Telegram;

use Exception;
use Http\Promise\Promise;
use Microsoft\Kiota\Abstractions\BaseRequestBuilder;
use Microsoft\Kiota\Abstractions\HttpMethod;
use Microsoft\Kiota\Abstractions\RequestAdapter;
use Microsoft\Kiota\Abstractions\RequestInformation;
use Sphericon\Generated\Broadcasts\Telegram\Item\TelegramItemRequestBuilder;
use Sphericon\Generated\Models\CreateTelegramBroadcastInput;
use Sphericon\Generated\Models\ProblemDetails;
use Sphericon\Generated\Models\TelegramBroadcastResource;

/**
 * Builds and executes requests for operations under /broadcasts/telegram
*/
class TelegramRequestBuilder extends BaseRequestBuilder 
{
    /**
     * Gets an item from the Sphericon/Generated.broadcasts.telegram.item collection
     * @param string $id Unique identifier of the item
     * @return TelegramItemRequestBuilder
    */
    public function byId(string $id): TelegramItemRequestBuilder {
        $urlTplParams = $this->pathParameters;
        $urlTplParams['id'] = $id;
        return new TelegramItemRequestBuilder($urlTplParams, $this->requestAdapter);
    }

    /**
     * Instantiates a new TelegramRequestBuilder and sets the default values.
     * @param array<string, mixed>|string $pathParametersOrRawUrl Path parameters for the request or a String representing the raw URL.
     * @param RequestAdapter $requestAdapter The request adapter to use to execute the requests.
    */
    public function __construct($pathParametersOrRawUrl, RequestAdapter $requestAdapter) {
        parent::__construct($requestAdapter, [], '{+baseurl}/broadcasts/telegram');
        if (is_array($pathParametersOrRawUrl)) {
            $this->pathParameters = $pathParametersOrRawUrl;
        } else {
            $this->pathParameters = ['request-raw-url' => $pathParametersOrRawUrl];
        }
    }

    /**
     * Create a draft Telegram broadcast, which sends on Telegram from then on
     * @param CreateTelegramBroadcastInput $body Request body for creating a Telegram broadcast: an omitted field takes its default
     * @param TelegramRequestBuilderPostRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<TelegramBroadcastResource|null>
     * @throws Exception
    */
    public function post(CreateTelegramBroadcastInput $body, ?TelegramRequestBuilderPostRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toPostRequestInformation($body, $requestConfiguration);
        $errorMappings = [
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendAsync($requestInfo, [TelegramBroadcastResource::class, 'createFromDiscriminatorValue'], $errorMappings);
    }

    /**
     * Create a draft Telegram broadcast, which sends on Telegram from then on
     * @param CreateTelegramBroadcastInput $body Request body for creating a Telegram broadcast: an omitted field takes its default
     * @param TelegramRequestBuilderPostRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toPostRequestInformation(CreateTelegramBroadcastInput $body, ?TelegramRequestBuilderPostRequestConfiguration $requestConfiguration = null): RequestInformation {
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
     * @return TelegramRequestBuilder
    */
    public function withUrl(string $rawUrl): TelegramRequestBuilder {
        return new TelegramRequestBuilder($rawUrl, $this->requestAdapter);
    }

}
