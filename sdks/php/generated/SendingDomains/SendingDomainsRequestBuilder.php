<?php

namespace Sphericon\Generated\SendingDomains;

use Exception;
use Http\Promise\Promise;
use Microsoft\Kiota\Abstractions\BaseRequestBuilder;
use Microsoft\Kiota\Abstractions\HttpMethod;
use Microsoft\Kiota\Abstractions\RequestAdapter;
use Microsoft\Kiota\Abstractions\RequestInformation;
use Sphericon\Generated\Models\CreateSendingDomainInput;
use Sphericon\Generated\Models\ProblemDetails;
use Sphericon\Generated\Models\SendingDomainPage;
use Sphericon\Generated\Models\SendingDomainResource;
use Sphericon\Generated\SendingDomains\Item\WithSendingDomainItemRequestBuilder;
use Sphericon\Generated\SendingDomains\Rates\RatesRequestBuilder;

/**
 * Builds and executes requests for operations under /sending-domains
*/
class SendingDomainsRequestBuilder extends BaseRequestBuilder 
{
    /**
     * The rates property
    */
    public function rates(): RatesRequestBuilder {
        return new RatesRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * Gets an item from the Sphericon/Generated.sendingDomains.item collection
     * @param string $sendingDomainId The Sending domain ID.
     * @return WithSendingDomainItemRequestBuilder
    */
    public function bySendingDomainId(string $sendingDomainId): WithSendingDomainItemRequestBuilder {
        $urlTplParams = $this->pathParameters;
        $urlTplParams['sendingDomainId'] = $sendingDomainId;
        return new WithSendingDomainItemRequestBuilder($urlTplParams, $this->requestAdapter);
    }

    /**
     * Instantiates a new SendingDomainsRequestBuilder and sets the default values.
     * @param array<string, mixed>|string $pathParametersOrRawUrl Path parameters for the request or a String representing the raw URL.
     * @param RequestAdapter $requestAdapter The request adapter to use to execute the requests.
    */
    public function __construct($pathParametersOrRawUrl, RequestAdapter $requestAdapter) {
        parent::__construct($requestAdapter, [], '{+baseurl}/sending-domains{?page,pageSize}');
        if (is_array($pathParametersOrRawUrl)) {
            $this->pathParameters = $pathParametersOrRawUrl;
        } else {
            $this->pathParameters = ['request-raw-url' => $pathParametersOrRawUrl];
        }
    }

    /**
     * List Sending domains, a page at a time
     * @param SendingDomainsRequestBuilderGetRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<SendingDomainPage|null>
     * @throws Exception
    */
    public function get(?SendingDomainsRequestBuilderGetRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toGetRequestInformation($requestConfiguration);
        $errorMappings = [
                '429' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendAsync($requestInfo, [SendingDomainPage::class, 'createFromDiscriminatorValue'], $errorMappings);
    }

    /**
     * Create a Sending domain. The answer holds the DNS records to publish
     * @param CreateSendingDomainInput $body Add a Sending domain; mints the DKIM keypair and returns the DNS records to publish.
     * @param SendingDomainsRequestBuilderPostRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<SendingDomainResource|null>
     * @throws Exception
    */
    public function post(CreateSendingDomainInput $body, ?SendingDomainsRequestBuilderPostRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toPostRequestInformation($body, $requestConfiguration);
        $errorMappings = [
                '429' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendAsync($requestInfo, [SendingDomainResource::class, 'createFromDiscriminatorValue'], $errorMappings);
    }

    /**
     * List Sending domains, a page at a time
     * @param SendingDomainsRequestBuilderGetRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toGetRequestInformation(?SendingDomainsRequestBuilderGetRequestConfiguration $requestConfiguration = null): RequestInformation {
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
     * Create a Sending domain. The answer holds the DNS records to publish
     * @param CreateSendingDomainInput $body Add a Sending domain; mints the DKIM keypair and returns the DNS records to publish.
     * @param SendingDomainsRequestBuilderPostRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toPostRequestInformation(CreateSendingDomainInput $body, ?SendingDomainsRequestBuilderPostRequestConfiguration $requestConfiguration = null): RequestInformation {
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
     * @return SendingDomainsRequestBuilder
    */
    public function withUrl(string $rawUrl): SendingDomainsRequestBuilder {
        return new SendingDomainsRequestBuilder($rawUrl, $this->requestAdapter);
    }

}
