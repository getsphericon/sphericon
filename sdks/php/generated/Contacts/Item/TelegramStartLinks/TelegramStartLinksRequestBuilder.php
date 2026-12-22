<?php

namespace Sphericon\Generated\Contacts\Item\TelegramStartLinks;

use Exception;
use Http\Promise\Promise;
use Microsoft\Kiota\Abstractions\BaseRequestBuilder;
use Microsoft\Kiota\Abstractions\HttpMethod;
use Microsoft\Kiota\Abstractions\RequestAdapter;
use Microsoft\Kiota\Abstractions\RequestInformation;
use Sphericon\Generated\Models\IssueTelegramStartLinkInput;
use Sphericon\Generated\Models\ProblemDetails;
use Sphericon\Generated\Models\TelegramStartLinkResource;

/**
 * Builds and executes requests for operations under /contacts/{contactId}/telegram-start-links
*/
class TelegramStartLinksRequestBuilder extends BaseRequestBuilder 
{
    /**
     * Instantiates a new TelegramStartLinksRequestBuilder and sets the default values.
     * @param array<string, mixed>|string $pathParametersOrRawUrl Path parameters for the request or a String representing the raw URL.
     * @param RequestAdapter $requestAdapter The request adapter to use to execute the requests.
    */
    public function __construct($pathParametersOrRawUrl, RequestAdapter $requestAdapter) {
        parent::__construct($requestAdapter, [], '{+baseurl}/contacts/{contactId}/telegram-start-links');
        if (is_array($pathParametersOrRawUrl)) {
            $this->pathParameters = $pathParametersOrRawUrl;
        } else {
            $this->pathParameters = ['request-raw-url' => $pathParametersOrRawUrl];
        }
    }

    /**
     * Issue a start link for a contact: `https://t.me/<bot>?start=<token>`. The chat that starts with it binds to the contact, once. Each call issues a new link.
     * @param IssueTelegramStartLinkInput $body Request body for issuing a Telegram start link
     * @param TelegramStartLinksRequestBuilderPostRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<TelegramStartLinkResource|null>
     * @throws Exception
    */
    public function post(IssueTelegramStartLinkInput $body, ?TelegramStartLinksRequestBuilderPostRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toPostRequestInformation($body, $requestConfiguration);
        $errorMappings = [
                '429' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendAsync($requestInfo, [TelegramStartLinkResource::class, 'createFromDiscriminatorValue'], $errorMappings);
    }

    /**
     * Issue a start link for a contact: `https://t.me/<bot>?start=<token>`. The chat that starts with it binds to the contact, once. Each call issues a new link.
     * @param IssueTelegramStartLinkInput $body Request body for issuing a Telegram start link
     * @param TelegramStartLinksRequestBuilderPostRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toPostRequestInformation(IssueTelegramStartLinkInput $body, ?TelegramStartLinksRequestBuilderPostRequestConfiguration $requestConfiguration = null): RequestInformation {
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
     * @return TelegramStartLinksRequestBuilder
    */
    public function withUrl(string $rawUrl): TelegramStartLinksRequestBuilder {
        return new TelegramStartLinksRequestBuilder($rawUrl, $this->requestAdapter);
    }

}
