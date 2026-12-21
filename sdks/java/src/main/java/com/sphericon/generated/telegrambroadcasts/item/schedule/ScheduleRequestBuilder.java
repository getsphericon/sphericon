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
     * Schedule a draft or scheduled broadcast to send to its audience at a future time. Requires `If-Match`: a broadcast changed since is a 412 and is not scheduled. The answer carries `recipients`, the recipients it would take at that moment (ADR 0149). A draft pins its segment&apos;s latest version: recipients are resolved at send time from that version, so a later edit of the segment changes nothing for it until the broadcast is scheduled again, which pins the then latest version. An archived segment is refused. 409 when the integration it sends through cannot send (disabled or archived, or no default): a draft may name such an integration, only scheduling it is refused, and so is an archived broadcast, and one past draft and scheduled. An email broadcast is a 409 postal_address_required while the Workspace has no postal address (`postalAddress` of `GET /workspace`, set only in the console, ADR 0156) and a 409 consent_statement_required while `consentStatementRequired` of `GET /workspace` is true (stated only in the console, ADR 0268). An email broadcast whose From (its own, else the integration&apos;s) is on no verified sending domain is a 400 naming `content.fromEmail` (ADR 0233). The schedule is a moment (`{kind: &quot;moment&quot;, at}`) or a local time reached in each recipient&apos;s time zone (`{kind: &quot;localTime&quot;, date, time}`, ADR 0157): the send starts when the time comes in UTC+14 and ends when it comes in UTC12, each recipient is sent at the time in its own zone (its Contact&apos;s, else the Workspace&apos;s, else UTC), and a local time that has already come in UTC+14 is a 409 local_time_passed naming the earliest date the time of day can still take. Send-class: needs the broadcasts:send scope, and mcp:send over MCP.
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
     * Schedule a draft or scheduled broadcast to send to its audience at a future time. Requires `If-Match`: a broadcast changed since is a 412 and is not scheduled. The answer carries `recipients`, the recipients it would take at that moment (ADR 0149). A draft pins its segment&apos;s latest version: recipients are resolved at send time from that version, so a later edit of the segment changes nothing for it until the broadcast is scheduled again, which pins the then latest version. An archived segment is refused. 409 when the integration it sends through cannot send (disabled or archived, or no default): a draft may name such an integration, only scheduling it is refused, and so is an archived broadcast, and one past draft and scheduled. An email broadcast is a 409 postal_address_required while the Workspace has no postal address (`postalAddress` of `GET /workspace`, set only in the console, ADR 0156) and a 409 consent_statement_required while `consentStatementRequired` of `GET /workspace` is true (stated only in the console, ADR 0268). An email broadcast whose From (its own, else the integration&apos;s) is on no verified sending domain is a 400 naming `content.fromEmail` (ADR 0233). The schedule is a moment (`{kind: &quot;moment&quot;, at}`) or a local time reached in each recipient&apos;s time zone (`{kind: &quot;localTime&quot;, date, time}`, ADR 0157): the send starts when the time comes in UTC+14 and ends when it comes in UTC12, each recipient is sent at the time in its own zone (its Contact&apos;s, else the Workspace&apos;s, else UTC), and a local time that has already come in UTC+14 is a 409 local_time_passed naming the earliest date the time of day can still take. Send-class: needs the broadcasts:send scope, and mcp:send over MCP.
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
     * Schedule a draft or scheduled broadcast to send to its audience at a future time. Requires `If-Match`: a broadcast changed since is a 412 and is not scheduled. The answer carries `recipients`, the recipients it would take at that moment (ADR 0149). A draft pins its segment&apos;s latest version: recipients are resolved at send time from that version, so a later edit of the segment changes nothing for it until the broadcast is scheduled again, which pins the then latest version. An archived segment is refused. 409 when the integration it sends through cannot send (disabled or archived, or no default): a draft may name such an integration, only scheduling it is refused, and so is an archived broadcast, and one past draft and scheduled. An email broadcast is a 409 postal_address_required while the Workspace has no postal address (`postalAddress` of `GET /workspace`, set only in the console, ADR 0156) and a 409 consent_statement_required while `consentStatementRequired` of `GET /workspace` is true (stated only in the console, ADR 0268). An email broadcast whose From (its own, else the integration&apos;s) is on no verified sending domain is a 400 naming `content.fromEmail` (ADR 0233). The schedule is a moment (`{kind: &quot;moment&quot;, at}`) or a local time reached in each recipient&apos;s time zone (`{kind: &quot;localTime&quot;, date, time}`, ADR 0157): the send starts when the time comes in UTC+14 and ends when it comes in UTC12, each recipient is sent at the time in its own zone (its Contact&apos;s, else the Workspace&apos;s, else UTC), and a local time that has already come in UTC+14 is a 409 local_time_passed naming the earliest date the time of day can still take. Send-class: needs the broadcasts:send scope, and mcp:send over MCP.
     * @param body Request body for scheduling a broadcast. The broadcast&apos;s Revision is the request&apos;s `If-Match`: the one of what the person scheduling was shown, so a broadcast changed since is refused with 412 and is not scheduled.
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toPostRequestInformation(@jakarta.annotation.Nonnull final ScheduleBroadcastInput body) {
        return toPostRequestInformation(body, null);
    }
    /**
     * Schedule a draft or scheduled broadcast to send to its audience at a future time. Requires `If-Match`: a broadcast changed since is a 412 and is not scheduled. The answer carries `recipients`, the recipients it would take at that moment (ADR 0149). A draft pins its segment&apos;s latest version: recipients are resolved at send time from that version, so a later edit of the segment changes nothing for it until the broadcast is scheduled again, which pins the then latest version. An archived segment is refused. 409 when the integration it sends through cannot send (disabled or archived, or no default): a draft may name such an integration, only scheduling it is refused, and so is an archived broadcast, and one past draft and scheduled. An email broadcast is a 409 postal_address_required while the Workspace has no postal address (`postalAddress` of `GET /workspace`, set only in the console, ADR 0156) and a 409 consent_statement_required while `consentStatementRequired` of `GET /workspace` is true (stated only in the console, ADR 0268). An email broadcast whose From (its own, else the integration&apos;s) is on no verified sending domain is a 400 naming `content.fromEmail` (ADR 0233). The schedule is a moment (`{kind: &quot;moment&quot;, at}`) or a local time reached in each recipient&apos;s time zone (`{kind: &quot;localTime&quot;, date, time}`, ADR 0157): the send starts when the time comes in UTC+14 and ends when it comes in UTC12, each recipient is sent at the time in its own zone (its Contact&apos;s, else the Workspace&apos;s, else UTC), and a local time that has already come in UTC+14 is a 409 local_time_passed naming the earliest date the time of day can still take. Send-class: needs the broadcasts:send scope, and mcp:send over MCP.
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
