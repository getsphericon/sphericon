package com.sphericon.generated.telegrambroadcasts.item.unschedule;

import com.microsoft.kiota.BaseRequestBuilder;
import com.microsoft.kiota.BaseRequestConfiguration;
import com.microsoft.kiota.HttpMethod;
import com.microsoft.kiota.RequestAdapter;
import com.microsoft.kiota.RequestInformation;
import com.microsoft.kiota.RequestOption;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParsableFactory;
import com.sphericon.generated.models.BroadcastSummary;
import com.sphericon.generated.models.ProblemDetails;
import java.util.Collection;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * Builds and executes requests for operations under /telegram-broadcasts/{broadcastId}/unschedule
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class UnscheduleRequestBuilder extends BaseRequestBuilder {
    /**
     * Instantiates a new {@link UnscheduleRequestBuilder} and sets the default values.
     * @param pathParameters Path parameters for the request
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public UnscheduleRequestBuilder(@jakarta.annotation.Nonnull final HashMap<String, Object> pathParameters, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/telegram-broadcasts/{broadcastId}/unschedule", pathParameters);
    }
    /**
     * Instantiates a new {@link UnscheduleRequestBuilder} and sets the default values.
     * @param rawUrl The raw URL to use for the request builder.
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public UnscheduleRequestBuilder(@jakarta.annotation.Nonnull final String rawUrl, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/telegram-broadcasts/{broadcastId}/unschedule", rawUrl);
    }
    /**
     * Cancel a scheduled broadcast and return it to draft, dropping its pin of the segment&apos;s version: scheduling again pins the segment&apos;s latest one. Anything but a scheduled broadcast is a 409. Send-class: needs the broadcasts:send scope, and mcp:send over MCP.
     * @return a {@link BroadcastSummary}
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public BroadcastSummary post() {
        return post(null);
    }
    /**
     * Cancel a scheduled broadcast and return it to draft, dropping its pin of the segment&apos;s version: scheduling again pins the segment&apos;s latest one. Anything but a scheduled broadcast is a 409. Send-class: needs the broadcasts:send scope, and mcp:send over MCP.
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link BroadcastSummary}
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public BroadcastSummary post(@jakarta.annotation.Nullable final java.util.function.Consumer<PostRequestConfiguration> requestConfiguration) {
        final RequestInformation requestInfo = toPostRequestInformation(requestConfiguration);
        final HashMap<String, ParsableFactory<? extends Parsable>> errorMapping = new HashMap<String, ParsableFactory<? extends Parsable>>();
        errorMapping.put("429", ProblemDetails::createFromDiscriminatorValue);
        errorMapping.put("XXX", ProblemDetails::createFromDiscriminatorValue);
        return this.requestAdapter.send(requestInfo, errorMapping, BroadcastSummary::createFromDiscriminatorValue);
    }
    /**
     * Cancel a scheduled broadcast and return it to draft, dropping its pin of the segment&apos;s version: scheduling again pins the segment&apos;s latest one. Anything but a scheduled broadcast is a 409. Send-class: needs the broadcasts:send scope, and mcp:send over MCP.
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toPostRequestInformation() {
        return toPostRequestInformation(null);
    }
    /**
     * Cancel a scheduled broadcast and return it to draft, dropping its pin of the segment&apos;s version: scheduling again pins the segment&apos;s latest one. Anything but a scheduled broadcast is a 409. Send-class: needs the broadcasts:send scope, and mcp:send over MCP.
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toPostRequestInformation(@jakarta.annotation.Nullable final java.util.function.Consumer<PostRequestConfiguration> requestConfiguration) {
        final RequestInformation requestInfo = new RequestInformation(HttpMethod.POST, urlTemplate, pathParameters);
        requestInfo.configure(requestConfiguration, PostRequestConfiguration::new);
        requestInfo.headers.tryAdd("Accept", "application/json");
        return requestInfo;
    }
    /**
     * Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
     * @param rawUrl The raw URL to use for the request builder.
     * @return a {@link UnscheduleRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public UnscheduleRequestBuilder withUrl(@jakarta.annotation.Nonnull final String rawUrl) {
        Objects.requireNonNull(rawUrl);
        return new UnscheduleRequestBuilder(rawUrl, requestAdapter);
    }
    /**
     * Configuration for the request such as headers, query parameters, and middleware options.
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public class PostRequestConfiguration extends BaseRequestConfiguration {
    }
}
