package com.sphericon.generated.events;

import com.microsoft.kiota.BaseRequestBuilder;
import com.microsoft.kiota.BaseRequestConfiguration;
import com.microsoft.kiota.HttpMethod;
import com.microsoft.kiota.RequestAdapter;
import com.microsoft.kiota.RequestInformation;
import com.microsoft.kiota.RequestOption;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParsableFactory;
import com.sphericon.generated.events.actions.ActionsRequestBuilder;
import com.sphericon.generated.models.ProblemDetails;
import com.sphericon.generated.models.RecordEventsInput;
import com.sphericon.generated.models.RecordEventsResult;
import java.util.Collection;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * Builds and executes requests for operations under /events
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class EventsRequestBuilder extends BaseRequestBuilder {
    /**
     * The actions property
     * @return a {@link ActionsRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public ActionsRequestBuilder actions() {
        return new ActionsRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * Instantiates a new {@link EventsRequestBuilder} and sets the default values.
     * @param pathParameters Path parameters for the request
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public EventsRequestBuilder(@jakarta.annotation.Nonnull final HashMap<String, Object> pathParameters, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/events", pathParameters);
    }
    /**
     * Instantiates a new {@link EventsRequestBuilder} and sets the default values.
     * @param rawUrl The raw URL to use for the request builder.
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public EventsRequestBuilder(@jakarta.annotation.Nonnull final String rawUrl, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/events", rawUrl);
    }
    /**
     * Record one Event or many, at most 1000. The answer is `200` with a result per Event, inrequest order: a failing Event does not affect the others, and each failed one carries itserror shaped like a problem. A request that is refused as a whole (a body that is not valid,more than 1000 Events) is a `400` problem. With `backfill: true` the Events are history.The Events are written as the HTTP API Data source. A Contact an Event creates is a claimwithout consent: it is not a confirmation of a subscription. The consent a customer collectedis recorded only through `POST /confirmations`.
     * @param body Request body for recording events
     * @return a {@link RecordEventsResult}
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public RecordEventsResult post(@jakarta.annotation.Nonnull final RecordEventsInput body) {
        return post(body, null);
    }
    /**
     * Record one Event or many, at most 1000. The answer is `200` with a result per Event, inrequest order: a failing Event does not affect the others, and each failed one carries itserror shaped like a problem. A request that is refused as a whole (a body that is not valid,more than 1000 Events) is a `400` problem. With `backfill: true` the Events are history.The Events are written as the HTTP API Data source. A Contact an Event creates is a claimwithout consent: it is not a confirmation of a subscription. The consent a customer collectedis recorded only through `POST /confirmations`.
     * @param body Request body for recording events
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link RecordEventsResult}
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public RecordEventsResult post(@jakarta.annotation.Nonnull final RecordEventsInput body, @jakarta.annotation.Nullable final java.util.function.Consumer<PostRequestConfiguration> requestConfiguration) {
        Objects.requireNonNull(body);
        final RequestInformation requestInfo = toPostRequestInformation(body, requestConfiguration);
        final HashMap<String, ParsableFactory<? extends Parsable>> errorMapping = new HashMap<String, ParsableFactory<? extends Parsable>>();
        errorMapping.put("429", ProblemDetails::createFromDiscriminatorValue);
        errorMapping.put("XXX", ProblemDetails::createFromDiscriminatorValue);
        return this.requestAdapter.send(requestInfo, errorMapping, RecordEventsResult::createFromDiscriminatorValue);
    }
    /**
     * Record one Event or many, at most 1000. The answer is `200` with a result per Event, inrequest order: a failing Event does not affect the others, and each failed one carries itserror shaped like a problem. A request that is refused as a whole (a body that is not valid,more than 1000 Events) is a `400` problem. With `backfill: true` the Events are history.The Events are written as the HTTP API Data source. A Contact an Event creates is a claimwithout consent: it is not a confirmation of a subscription. The consent a customer collectedis recorded only through `POST /confirmations`.
     * @param body Request body for recording events
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toPostRequestInformation(@jakarta.annotation.Nonnull final RecordEventsInput body) {
        return toPostRequestInformation(body, null);
    }
    /**
     * Record one Event or many, at most 1000. The answer is `200` with a result per Event, inrequest order: a failing Event does not affect the others, and each failed one carries itserror shaped like a problem. A request that is refused as a whole (a body that is not valid,more than 1000 Events) is a `400` problem. With `backfill: true` the Events are history.The Events are written as the HTTP API Data source. A Contact an Event creates is a claimwithout consent: it is not a confirmation of a subscription. The consent a customer collectedis recorded only through `POST /confirmations`.
     * @param body Request body for recording events
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toPostRequestInformation(@jakarta.annotation.Nonnull final RecordEventsInput body, @jakarta.annotation.Nullable final java.util.function.Consumer<PostRequestConfiguration> requestConfiguration) {
        Objects.requireNonNull(body);
        final RequestInformation requestInfo = new RequestInformation(HttpMethod.POST, urlTemplate, pathParameters);
        requestInfo.configure(requestConfiguration, PostRequestConfiguration::new);
        requestInfo.headers.tryAdd("Accept", "application/json");
        requestInfo.setContentFromParsable(requestAdapter, "application/json", body);
        return requestInfo;
    }
    /**
     * Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
     * @param rawUrl The raw URL to use for the request builder.
     * @return a {@link EventsRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public EventsRequestBuilder withUrl(@jakarta.annotation.Nonnull final String rawUrl) {
        Objects.requireNonNull(rawUrl);
        return new EventsRequestBuilder(rawUrl, requestAdapter);
    }
    /**
     * Configuration for the request such as headers, query parameters, and middleware options.
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public class PostRequestConfiguration extends BaseRequestConfiguration {
    }
}
