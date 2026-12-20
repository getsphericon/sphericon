<?php

namespace Sphericon\Generated\Unsubscribes;

use Exception;
use Http\Promise\Promise;
use Microsoft\Kiota\Abstractions\BaseRequestBuilder;
use Microsoft\Kiota\Abstractions\HttpMethod;
use Microsoft\Kiota\Abstractions\RequestAdapter;
use Microsoft\Kiota\Abstractions\RequestInformation;
use Sphericon\Generated\Models\CreateUnsubscribeInput;
use Sphericon\Generated\Models\ProblemDetails;
use Sphericon\Generated\Models\UnsubscribeList;
use Sphericon\Generated\Models\UnsubscribeResource;
use Sphericon\Generated\Unsubscribes\Item\WithUnsubscribeItemRequestBuilder;
use Sphericon\Generated\Unsubscribes\Lift\LiftRequestBuilder;

/**
 * Builds and executes requests for operations under /unsubscribes
*/
class UnsubscribesRequestBuilder extends BaseRequestBuilder 
{
    /**
     * The lift property
    */
    public function lift(): LiftRequestBuilder {
        return new LiftRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * Gets an item from the Sphericon/Generated.unsubscribes.item collection
     * @param string $unsubscribeId The id of the unsubscribe
     * @return WithUnsubscribeItemRequestBuilder
    */
    public function byUnsubscribeId(string $unsubscribeId): WithUnsubscribeItemRequestBuilder {
        $urlTplParams = $this->pathParameters;
        $urlTplParams['unsubscribeId'] = $unsubscribeId;
        return new WithUnsubscribeItemRequestBuilder($urlTplParams, $this->requestAdapter);
    }

    /**
     * Instantiates a new UnsubscribesRequestBuilder and sets the default values.
     * @param array<string, mixed>|string $pathParametersOrRawUrl Path parameters for the request or a String representing the raw URL.
     * @param RequestAdapter $requestAdapter The request adapter to use to execute the requests.
    */
    public function __construct($pathParametersOrRawUrl, RequestAdapter $requestAdapter) {
        parent::__construct($requestAdapter, [], '{+baseurl}/unsubscribes{?cursor,limit}');
        if (is_array($pathParametersOrRawUrl)) {
            $this->pathParameters = $pathParametersOrRawUrl;
        } else {
            $this->pathParameters = ['request-raw-url' => $pathParametersOrRawUrl];
        }
    }

    /**
     * List the Unsubscribes that stand, a page at a time. The list has no address filter: an address is looked up with `POST /destinations/lookup`.
     * @param UnsubscribesRequestBuilderGetRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<UnsubscribeList|null>
     * @throws Exception
    */
    public function get(?UnsubscribesRequestBuilderGetRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toGetRequestInformation($requestConfiguration);
        $errorMappings = [
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendAsync($requestInfo, [UnsubscribeList::class, 'createFromDiscriminatorValue'], $errorMappings);
    }

    /**
     * Record that a destination unsubscribed from a sending source, for an opt-out that reached youby any route. On `email` the request names the `sendingSource` the person left: `broadcasts`,an Automation, a Topic, or `everything`. On `telegram` and `sms` it is `everything`and may be left out. Idempotent. An opt-out recorded by anAPI token has the `via` `api`, which `POST /unsubscribes/lift` can lift; one an Agent connectionrecords is `manual`. A later opt-out by any other route replaces the `via` of a standing `api`one and counts no second unsubscribe. Lifting a Suppression is not available through the API.
     * @param CreateUnsubscribeInput $body Request body for recording an unsubscribe
     * @param UnsubscribesRequestBuilderPostRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<UnsubscribeResource|null>
     * @throws Exception
    */
    public function post(CreateUnsubscribeInput $body, ?UnsubscribesRequestBuilderPostRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toPostRequestInformation($body, $requestConfiguration);
        $errorMappings = [
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendAsync($requestInfo, [UnsubscribeResource::class, 'createFromDiscriminatorValue'], $errorMappings);
    }

    /**
     * List the Unsubscribes that stand, a page at a time. The list has no address filter: an address is looked up with `POST /destinations/lookup`.
     * @param UnsubscribesRequestBuilderGetRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toGetRequestInformation(?UnsubscribesRequestBuilderGetRequestConfiguration $requestConfiguration = null): RequestInformation {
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
     * Record that a destination unsubscribed from a sending source, for an opt-out that reached youby any route. On `email` the request names the `sendingSource` the person left: `broadcasts`,an Automation, a Topic, or `everything`. On `telegram` and `sms` it is `everything`and may be left out. Idempotent. An opt-out recorded by anAPI token has the `via` `api`, which `POST /unsubscribes/lift` can lift; one an Agent connectionrecords is `manual`. A later opt-out by any other route replaces the `via` of a standing `api`one and counts no second unsubscribe. Lifting a Suppression is not available through the API.
     * @param CreateUnsubscribeInput $body Request body for recording an unsubscribe
     * @param UnsubscribesRequestBuilderPostRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toPostRequestInformation(CreateUnsubscribeInput $body, ?UnsubscribesRequestBuilderPostRequestConfiguration $requestConfiguration = null): RequestInformation {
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
     * @return UnsubscribesRequestBuilder
    */
    public function withUrl(string $rawUrl): UnsubscribesRequestBuilder {
        return new UnsubscribesRequestBuilder($rawUrl, $this->requestAdapter);
    }

}
