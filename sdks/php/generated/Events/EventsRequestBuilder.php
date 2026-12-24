<?php

namespace Sphericon\Generated\Events;

use Exception;
use Http\Promise\Promise;
use Microsoft\Kiota\Abstractions\BaseRequestBuilder;
use Microsoft\Kiota\Abstractions\HttpMethod;
use Microsoft\Kiota\Abstractions\RequestAdapter;
use Microsoft\Kiota\Abstractions\RequestInformation;
use Sphericon\Generated\Events\Actions\ActionsRequestBuilder;
use Sphericon\Generated\Events\Item\WithEventItemRequestBuilder;
use Sphericon\Generated\Events\Properties\PropertiesRequestBuilder;
use Sphericon\Generated\Models\EventPage;
use Sphericon\Generated\Models\ProblemDetails;
use Sphericon\Generated\Models\RecordEventsInput;
use Sphericon\Generated\Models\RecordEventsResult;

/**
 * Builds and executes requests for operations under /events
*/
class EventsRequestBuilder extends BaseRequestBuilder 
{
    /**
     * The actions property
    */
    public function actions(): ActionsRequestBuilder {
        return new ActionsRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The properties property
    */
    public function properties(): PropertiesRequestBuilder {
        return new PropertiesRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * Gets an item from the Sphericon/Generated.events.item collection
     * @param string $eventId Unique identifier
     * @return WithEventItemRequestBuilder
    */
    public function byEventId(string $eventId): WithEventItemRequestBuilder {
        $urlTplParams = $this->pathParameters;
        $urlTplParams['eventId'] = $eventId;
        return new WithEventItemRequestBuilder($urlTplParams, $this->requestAdapter);
    }

    /**
     * Instantiates a new EventsRequestBuilder and sets the default values.
     * @param array<string, mixed>|string $pathParametersOrRawUrl Path parameters for the request or a String representing the raw URL.
     * @param RequestAdapter $requestAdapter The request adapter to use to execute the requests.
    */
    public function __construct($pathParametersOrRawUrl, RequestAdapter $requestAdapter) {
        parent::__construct($requestAdapter, [], '{+baseurl}/events{?action,automationId,broadcastId,contactId,includeMachine,page,pageSize}');
        if (is_array($pathParametersOrRawUrl)) {
            $this->pathParameters = $pathParametersOrRawUrl;
        } else {
            $this->pathParameters = ['request-raw-url' => $pathParametersOrRawUrl];
        }
    }

    /**
     * List the Workspace's Events, the last recorded first: a customer's own and the System events,such as a message opened or a Contact created. A row says what happened, to which Contact andwhen; read the Event for its properties.
     * @param EventsRequestBuilderGetRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<EventPage|null>
     * @throws Exception
    */
    public function get(?EventsRequestBuilderGetRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toGetRequestInformation($requestConfiguration);
        $errorMappings = [
                '429' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendAsync($requestInfo, [EventPage::class, 'createFromDiscriminatorValue'], $errorMappings);
    }

    /**
     * Record one Event or many, at most 1000. The answer is `200` with a result per Event, inrequest order: a failing Event does not affect the others, and each failed one carries itserror shaped like a problem. A request that is refused as a whole (a body that is not valid,more than 1000 Events) is a `400` problem. With `backfill: true` the Events are history.The Events are written as the HTTP API Data source. A Contact an Event creates is a claimwithout consent: it is not a confirmation of a subscription. The consent a customer collectedis recorded only through `POST /confirmations`.
     * @param RecordEventsInput $body Request body for recording events
     * @param EventsRequestBuilderPostRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<RecordEventsResult|null>
     * @throws Exception
    */
    public function post(RecordEventsInput $body, ?EventsRequestBuilderPostRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toPostRequestInformation($body, $requestConfiguration);
        $errorMappings = [
                '429' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendAsync($requestInfo, [RecordEventsResult::class, 'createFromDiscriminatorValue'], $errorMappings);
    }

    /**
     * List the Workspace's Events, the last recorded first: a customer's own and the System events,such as a message opened or a Contact created. A row says what happened, to which Contact andwhen; read the Event for its properties.
     * @param EventsRequestBuilderGetRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toGetRequestInformation(?EventsRequestBuilderGetRequestConfiguration $requestConfiguration = null): RequestInformation {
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
     * Record one Event or many, at most 1000. The answer is `200` with a result per Event, inrequest order: a failing Event does not affect the others, and each failed one carries itserror shaped like a problem. A request that is refused as a whole (a body that is not valid,more than 1000 Events) is a `400` problem. With `backfill: true` the Events are history.The Events are written as the HTTP API Data source. A Contact an Event creates is a claimwithout consent: it is not a confirmation of a subscription. The consent a customer collectedis recorded only through `POST /confirmations`.
     * @param RecordEventsInput $body Request body for recording events
     * @param EventsRequestBuilderPostRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toPostRequestInformation(RecordEventsInput $body, ?EventsRequestBuilderPostRequestConfiguration $requestConfiguration = null): RequestInformation {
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
     * @return EventsRequestBuilder
    */
    public function withUrl(string $rawUrl): EventsRequestBuilder {
        return new EventsRequestBuilder($rawUrl, $this->requestAdapter);
    }

}
