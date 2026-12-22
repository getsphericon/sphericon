<?php

namespace Sphericon\Generated\TrackingDomains;

use Exception;
use Http\Promise\Promise;
use Microsoft\Kiota\Abstractions\BaseRequestBuilder;
use Microsoft\Kiota\Abstractions\HttpMethod;
use Microsoft\Kiota\Abstractions\RequestAdapter;
use Microsoft\Kiota\Abstractions\RequestInformation;
use Sphericon\Generated\Models\ProblemDetails;
use Sphericon\Generated\Models\SetTrackingDomainInput;
use Sphericon\Generated\Models\TrackingDomainList;
use Sphericon\Generated\Models\TrackingDomainResource;
use Sphericon\Generated\TrackingDomains\Item\WithTrackingDomainItemRequestBuilder;

/**
 * Builds and executes requests for operations under /tracking-domains
*/
class TrackingDomainsRequestBuilder extends BaseRequestBuilder 
{
    /**
     * Gets an item from the Sphericon/Generated.trackingDomains.item collection
     * @param string $trackingDomainId The id of the Tracking domain
     * @return WithTrackingDomainItemRequestBuilder
    */
    public function byTrackingDomainId(string $trackingDomainId): WithTrackingDomainItemRequestBuilder {
        $urlTplParams = $this->pathParameters;
        $urlTplParams['trackingDomainId'] = $trackingDomainId;
        return new WithTrackingDomainItemRequestBuilder($urlTplParams, $this->requestAdapter);
    }

    /**
     * Instantiates a new TrackingDomainsRequestBuilder and sets the default values.
     * @param array<string, mixed>|string $pathParametersOrRawUrl Path parameters for the request or a String representing the raw URL.
     * @param RequestAdapter $requestAdapter The request adapter to use to execute the requests.
    */
    public function __construct($pathParametersOrRawUrl, RequestAdapter $requestAdapter) {
        parent::__construct($requestAdapter, [], '{+baseurl}/tracking-domains');
        if (is_array($pathParametersOrRawUrl)) {
            $this->pathParameters = $pathParametersOrRawUrl;
        } else {
            $this->pathParameters = ['request-raw-url' => $pathParametersOrRawUrl];
        }
    }

    /**
     * List the Workspace's Tracking domains: the current one, the replacement, then the retired ones, every one in one response (ADR 0222). Empty while the Instance offers none.
     * @param TrackingDomainsRequestBuilderGetRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<TrackingDomainList|null>
     * @throws Exception
    */
    public function get(?TrackingDomainsRequestBuilderGetRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toGetRequestInformation($requestConfiguration);
        $errorMappings = [
                '429' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendAsync($requestInfo, [TrackingDomainList::class, 'createFromDiscriminatorValue'], $errorMappings);
    }

    /**
     * Create a Tracking domain of the Workspace. With none it becomes the current one. While the current one serves it becomes the replacement (discarding a pending one) and takes over once it serves. When the current one does not serve, the new one replaces it at once. A host the Workspace already uses is returned as it is; a retired one is brought back. An invalid host or one of the Instance's own is refused; 404 when the Instance offers no Tracking domains.
     * @param SetTrackingDomainInput $body Set the Workspace's Tracking domain
     * @param TrackingDomainsRequestBuilderPostRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<TrackingDomainResource|null>
     * @throws Exception
    */
    public function post(SetTrackingDomainInput $body, ?TrackingDomainsRequestBuilderPostRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toPostRequestInformation($body, $requestConfiguration);
        $errorMappings = [
                '429' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendAsync($requestInfo, [TrackingDomainResource::class, 'createFromDiscriminatorValue'], $errorMappings);
    }

    /**
     * List the Workspace's Tracking domains: the current one, the replacement, then the retired ones, every one in one response (ADR 0222). Empty while the Instance offers none.
     * @param TrackingDomainsRequestBuilderGetRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toGetRequestInformation(?TrackingDomainsRequestBuilderGetRequestConfiguration $requestConfiguration = null): RequestInformation {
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
     * Create a Tracking domain of the Workspace. With none it becomes the current one. While the current one serves it becomes the replacement (discarding a pending one) and takes over once it serves. When the current one does not serve, the new one replaces it at once. A host the Workspace already uses is returned as it is; a retired one is brought back. An invalid host or one of the Instance's own is refused; 404 when the Instance offers no Tracking domains.
     * @param SetTrackingDomainInput $body Set the Workspace's Tracking domain
     * @param TrackingDomainsRequestBuilderPostRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toPostRequestInformation(SetTrackingDomainInput $body, ?TrackingDomainsRequestBuilderPostRequestConfiguration $requestConfiguration = null): RequestInformation {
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
     * @return TrackingDomainsRequestBuilder
    */
    public function withUrl(string $rawUrl): TrackingDomainsRequestBuilder {
        return new TrackingDomainsRequestBuilder($rawUrl, $this->requestAdapter);
    }

}
