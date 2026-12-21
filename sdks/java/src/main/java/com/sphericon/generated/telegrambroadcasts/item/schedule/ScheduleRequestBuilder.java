package com.sphericon.generated.telegrambroadcasts.item.schedule;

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
import com.sphericon.generated.models.ScheduleBroadcastInput;
import java.util.Collection;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * Builds and executes requests for operations under /telegram-broadcasts/{broadcastId}/schedule
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class ScheduleRequestBuilder extends BaseRequestBuilder {
    /**
     * Instantiates a new {@link ScheduleRequestBuilder} and sets the default values.
     * @param pathParameters Path parameters for the request
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public ScheduleRequestBuilder(@jakarta.annotation.Nonnull final HashMap<String, Object> pathParameters, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/telegram-broadcasts/{broadcastId}/schedule", pathParameters);
    }
    /**
     * Instantiates a new {@link ScheduleRequestBuilder} and sets the default values.
     * @param rawUrl The raw URL to use for the request builder.
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public ScheduleRequestBuilder(@jakarta.annotation.Nonnull final String rawUrl, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/telegram-broadcasts/{broadcastId}/schedule", rawUrl);
    }
    /**
     * Schedule a draft or scheduled broadcast to send to its audience at a future time, with the checks, the `If-Match` rule and the refusals of `POST /broadcasts/{broadcastId}/schedule`. Requires `If-Match`: a broadcast changed since is a 412 and is not scheduled. Send-class: needs the broadcasts:send scope, and mcp:send over MCP.
     * @param body Request body for scheduling a broadcast. The broadcast&apos;s Revision is the request&apos;s `If-Match`: the one of what the person scheduling was shown, so a broadcast changed since is refused with 412 and is not scheduled.
     * @return a {@link BroadcastSummary}
     * @throws ProblemDetails When receiving a 412 status code
     * @throws ProblemDetails When receiving a 428 status code
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public BroadcastSummary post(@jakarta.annotation.Nonnull final ScheduleBroadcastInput body) {
        return post(body, null);
    }
    /**
     * Schedule a draft or scheduled broadcast to send to its audience at a future time, with the checks, the `If-Match` rule and the refusals of `POST /broadcasts/{broadcastId}/schedule`. Requires `If-Match`: a broadcast changed since is a 412 and is not scheduled. Send-class: needs the broadcasts:send scope, and mcp:send over MCP.
     * @param body Request body for scheduling a broadcast. The broadcast&apos;s Revision is the request&apos;s `If-Match`: the one of what the person scheduling was shown, so a broadcast changed since is refused with 412 and is not scheduled.
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link BroadcastSummary}
     * @throws ProblemDetails When receiving a 412 status code
     * @throws ProblemDetails When receiving a 428 status code
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public BroadcastSummary post(@jakarta.annotation.Nonnull final ScheduleBroadcastInput body, @jakarta.annotation.Nullable final java.util.function.Consumer<PostRequestConfiguration> requestConfiguration) {
        Objects.requireNonNull(body);
        final RequestInformation requestInfo = toPostRequestInformation(body, requestConfiguration);
        final HashMap<String, ParsableFactory<? extends Parsable>> errorMapping = new HashMap<String, ParsableFactory<? extends Parsable>>();
        errorMapping.put("412", ProblemDetails::createFromDiscriminatorValue);
        errorMapping.put("428", ProblemDetails::createFromDiscriminatorValue);
        errorMapping.put("429", ProblemDetails::createFromDiscriminatorValue);
        errorMapping.put("XXX", ProblemDetails::createFromDiscriminatorValue);
        return this.requestAdapter.send(requestInfo, errorMapping, BroadcastSummary::createFromDiscriminatorValue);
    }
    /**
     * Schedule a draft or scheduled broadcast to send to its audience at a future time, with the checks, the `If-Match` rule and the refusals of `POST /broadcasts/{broadcastId}/schedule`. Requires `If-Match`: a broadcast changed since is a 412 and is not scheduled. Send-class: needs the broadcasts:send scope, and mcp:send over MCP.
     * @param body Request body for scheduling a broadcast. The broadcast&apos;s Revision is the request&apos;s `If-Match`: the one of what the person scheduling was shown, so a broadcast changed since is refused with 412 and is not scheduled.
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toPostRequestInformation(@jakarta.annotation.Nonnull final ScheduleBroadcastInput body) {
        return toPostRequestInformation(body, null);
    }
    /**
     * Schedule a draft or scheduled broadcast to send to its audience at a future time, with the checks, the `If-Match` rule and the refusals of `POST /broadcasts/{broadcastId}/schedule`. Requires `If-Match`: a broadcast changed since is a 412 and is not scheduled. Send-class: needs the broadcasts:send scope, and mcp:send over MCP.
     * @param body Request body for scheduling a broadcast. The broadcast&apos;s Revision is the request&apos;s `If-Match`: the one of what the person scheduling was shown, so a broadcast changed since is refused with 412 and is not scheduled.
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toPostRequestInformation(@jakarta.annotation.Nonnull final ScheduleBroadcastInput body, @jakarta.annotation.Nullable final java.util.function.Consumer<PostRequestConfiguration> requestConfiguration) {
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
     * @return a {@link ScheduleRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public ScheduleRequestBuilder withUrl(@jakarta.annotation.Nonnull final String rawUrl) {
        Objects.requireNonNull(rawUrl);
        return new ScheduleRequestBuilder(rawUrl, requestAdapter);
    }
    /**
     * Configuration for the request such as headers, query parameters, and middleware options.
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public class PostRequestConfiguration extends BaseRequestConfiguration {
    }
}
