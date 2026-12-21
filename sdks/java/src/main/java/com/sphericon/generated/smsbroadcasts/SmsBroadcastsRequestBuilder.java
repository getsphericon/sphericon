package com.sphericon.generated.smsbroadcasts;

import com.microsoft.kiota.BaseRequestBuilder;
import com.microsoft.kiota.BaseRequestConfiguration;
import com.microsoft.kiota.HttpMethod;
import com.microsoft.kiota.RequestAdapter;
import com.microsoft.kiota.RequestInformation;
import com.microsoft.kiota.RequestOption;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParsableFactory;
import com.sphericon.generated.models.CreateSmsBroadcastInput;
import com.sphericon.generated.models.ProblemDetails;
import com.sphericon.generated.models.SmsBroadcastResource;
import com.sphericon.generated.smsbroadcasts.item.WithBroadcastItemRequestBuilder;
import java.util.Collection;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * Builds and executes requests for operations under /sms-broadcasts
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class SmsBroadcastsRequestBuilder extends BaseRequestBuilder {
    /**
     * Gets an item from the com.sphericon.generated.smsBroadcasts.item collection
     * @param broadcastId Unique identifier
     * @return a {@link WithBroadcastItemRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public WithBroadcastItemRequestBuilder byBroadcastId(@jakarta.annotation.Nonnull final String broadcastId) {
        Objects.requireNonNull(broadcastId);
        final HashMap<String, Object> urlTplParams = new HashMap<String, Object>(this.pathParameters);
        urlTplParams.put("broadcastId", broadcastId);
        return new WithBroadcastItemRequestBuilder(urlTplParams, requestAdapter);
    }
    /**
     * Instantiates a new {@link SmsBroadcastsRequestBuilder} and sets the default values.
     * @param pathParameters Path parameters for the request
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public SmsBroadcastsRequestBuilder(@jakarta.annotation.Nonnull final HashMap<String, Object> pathParameters, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/sms-broadcasts", pathParameters);
    }
    /**
     * Instantiates a new {@link SmsBroadcastsRequestBuilder} and sets the default values.
     * @param rawUrl The raw URL to use for the request builder.
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public SmsBroadcastsRequestBuilder(@jakarta.annotation.Nonnull final String rawUrl, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/sms-broadcasts", rawUrl);
    }
    /**
     * Create a draft SMS broadcast
     * @param body Request body for creating an SMS broadcast: an omitted field takes its default. A Workspace with no SMS integration is refused with 400.
     * @return a {@link SmsBroadcastResource}
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public SmsBroadcastResource post(@jakarta.annotation.Nonnull final CreateSmsBroadcastInput body) {
        return post(body, null);
    }
    /**
     * Create a draft SMS broadcast
     * @param body Request body for creating an SMS broadcast: an omitted field takes its default. A Workspace with no SMS integration is refused with 400.
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link SmsBroadcastResource}
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public SmsBroadcastResource post(@jakarta.annotation.Nonnull final CreateSmsBroadcastInput body, @jakarta.annotation.Nullable final java.util.function.Consumer<PostRequestConfiguration> requestConfiguration) {
        Objects.requireNonNull(body);
        final RequestInformation requestInfo = toPostRequestInformation(body, requestConfiguration);
        final HashMap<String, ParsableFactory<? extends Parsable>> errorMapping = new HashMap<String, ParsableFactory<? extends Parsable>>();
        errorMapping.put("429", ProblemDetails::createFromDiscriminatorValue);
        errorMapping.put("XXX", ProblemDetails::createFromDiscriminatorValue);
        return this.requestAdapter.send(requestInfo, errorMapping, SmsBroadcastResource::createFromDiscriminatorValue);
    }
    /**
     * Create a draft SMS broadcast
     * @param body Request body for creating an SMS broadcast: an omitted field takes its default. A Workspace with no SMS integration is refused with 400.
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toPostRequestInformation(@jakarta.annotation.Nonnull final CreateSmsBroadcastInput body) {
        return toPostRequestInformation(body, null);
    }
    /**
     * Create a draft SMS broadcast
     * @param body Request body for creating an SMS broadcast: an omitted field takes its default. A Workspace with no SMS integration is refused with 400.
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toPostRequestInformation(@jakarta.annotation.Nonnull final CreateSmsBroadcastInput body, @jakarta.annotation.Nullable final java.util.function.Consumer<PostRequestConfiguration> requestConfiguration) {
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
     * @return a {@link SmsBroadcastsRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public SmsBroadcastsRequestBuilder withUrl(@jakarta.annotation.Nonnull final String rawUrl) {
        Objects.requireNonNull(rawUrl);
        return new SmsBroadcastsRequestBuilder(rawUrl, requestAdapter);
    }
    /**
     * Configuration for the request such as headers, query parameters, and middleware options.
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public class PostRequestConfiguration extends BaseRequestConfiguration {
    }
}
