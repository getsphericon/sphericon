<?php

namespace Sphericon\Generated\Connections\Item\TopicSubscriptions;

use Exception;
use Http\Promise\Promise;
use Microsoft\Kiota\Abstractions\BaseRequestBuilder;
use Microsoft\Kiota\Abstractions\HttpMethod;
use Microsoft\Kiota\Abstractions\RequestAdapter;
use Microsoft\Kiota\Abstractions\RequestInformation;
use Sphericon\Generated\Connections\Item\TopicSubscriptions\Item\WithTopicItemRequestBuilder;
use Sphericon\Generated\Models\ProblemDetails;
use Sphericon\Generated\Models\TopicSubscriptionList;

/**
 * Builds and executes requests for operations under /connections/{connectionId}/topic-subscriptions
*/
class TopicSubscriptionsRequestBuilder extends BaseRequestBuilder 
{
    /**
     * Gets an item from the Sphericon/Generated.connections.item.topicSubscriptions.item collection
     * @param string $topicId The topic identifier declared by the Provider.
     * @return WithTopicItemRequestBuilder
    */
    public function byTopicId(string $topicId): WithTopicItemRequestBuilder {
        $urlTplParams = $this->pathParameters;
        $urlTplParams['topicId'] = $topicId;
        return new WithTopicItemRequestBuilder($urlTplParams, $this->requestAdapter);
    }

    /**
     * Instantiates a new TopicSubscriptionsRequestBuilder and sets the default values.
     * @param array<string, mixed>|string $pathParametersOrRawUrl Path parameters for the request or a String representing the raw URL.
     * @param RequestAdapter $requestAdapter The request adapter to use to execute the requests.
    */
    public function __construct($pathParametersOrRawUrl, RequestAdapter $requestAdapter) {
        parent::__construct($requestAdapter, [], '{+baseurl}/connections/{connectionId}/topic-subscriptions');
        if (is_array($pathParametersOrRawUrl)) {
            $this->pathParameters = $pathParametersOrRawUrl;
        } else {
            $this->pathParameters = ['request-raw-url' => $pathParametersOrRawUrl];
        }
    }

    /**
     * List the account's declared topics and their delivery status.
     * @param TopicSubscriptionsRequestBuilderGetRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<TopicSubscriptionList|null>
     * @throws Exception
    */
    public function get(?TopicSubscriptionsRequestBuilderGetRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toGetRequestInformation($requestConfiguration);
        $errorMappings = [
                '429' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendAsync($requestInfo, [TopicSubscriptionList::class, 'createFromDiscriminatorValue'], $errorMappings);
    }

    /**
     * List the account's declared topics and their delivery status.
     * @param TopicSubscriptionsRequestBuilderGetRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toGetRequestInformation(?TopicSubscriptionsRequestBuilderGetRequestConfiguration $requestConfiguration = null): RequestInformation {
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
     * Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
     * @param string $rawUrl The raw URL to use for the request builder.
     * @return TopicSubscriptionsRequestBuilder
    */
    public function withUrl(string $rawUrl): TopicSubscriptionsRequestBuilder {
        return new TopicSubscriptionsRequestBuilder($rawUrl, $this->requestAdapter);
    }

}
