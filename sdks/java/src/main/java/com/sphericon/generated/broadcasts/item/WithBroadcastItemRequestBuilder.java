package com.sphericon.generated.broadcasts.item;

import com.microsoft.kiota.BaseRequestBuilder;
import com.microsoft.kiota.BaseRequestConfiguration;
import com.microsoft.kiota.HttpMethod;
import com.microsoft.kiota.RequestAdapter;
import com.microsoft.kiota.RequestInformation;
import com.microsoft.kiota.RequestOption;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParsableFactory;
import com.sphericon.generated.broadcasts.item.archive.ArchiveRequestBuilder;
import com.sphericon.generated.broadcasts.item.cancel.CancelRequestBuilder;
import com.sphericon.generated.broadcasts.item.report.ReportRequestBuilder;
import com.sphericon.generated.broadcasts.item.review.ReviewRequestBuilder;
import com.sphericon.generated.broadcasts.item.schedule.ScheduleRequestBuilder;
import com.sphericon.generated.broadcasts.item.segment.SegmentRequestBuilder;
import com.sphericon.generated.broadcasts.item.unarchive.UnarchiveRequestBuilder;
import com.sphericon.generated.broadcasts.item.unschedule.UnscheduleRequestBuilder;
import com.sphericon.generated.models.BroadcastSummary;
import com.sphericon.generated.models.ProblemDetails;
import java.util.Collection;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * Builds and executes requests for operations under /broadcasts/{broadcastId}
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class WithBroadcastItemRequestBuilder extends BaseRequestBuilder {
    /**
     * The archive property
     * @return a {@link ArchiveRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public ArchiveRequestBuilder archive() {
        return new ArchiveRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * The cancel property
     * @return a {@link CancelRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public CancelRequestBuilder cancel() {
        return new CancelRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * The report property
     * @return a {@link ReportRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public ReportRequestBuilder report() {
        return new ReportRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * The review property
     * @return a {@link ReviewRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public ReviewRequestBuilder review() {
        return new ReviewRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * The schedule property
     * @return a {@link ScheduleRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public ScheduleRequestBuilder schedule() {
        return new ScheduleRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * The segment property
     * @return a {@link SegmentRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public SegmentRequestBuilder segment() {
        return new SegmentRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * The unarchive property
     * @return a {@link UnarchiveRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public UnarchiveRequestBuilder unarchive() {
        return new UnarchiveRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * The unschedule property
     * @return a {@link UnscheduleRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public UnscheduleRequestBuilder unschedule() {
        return new UnscheduleRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * Instantiates a new {@link WithBroadcastItemRequestBuilder} and sets the default values.
     * @param pathParameters Path parameters for the request
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public WithBroadcastItemRequestBuilder(@jakarta.annotation.Nonnull final HashMap<String, Object> pathParameters, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/broadcasts/{broadcastId}", pathParameters);
    }
    /**
     * Instantiates a new {@link WithBroadcastItemRequestBuilder} and sets the default values.
     * @param rawUrl The raw URL to use for the request builder.
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public WithBroadcastItemRequestBuilder(@jakarta.annotation.Nonnull final String rawUrl, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/broadcasts/{broadcastId}", rawUrl);
    }
    /**
     * Read a broadcast of any Channel as its summary: its Channel, lifecycle and figures, without its content, which `/&lt;channel&gt;-broadcasts/{broadcastId}` answers. The answer&apos;s `ETag` is its Revision
     * @return a {@link BroadcastSummary}
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public BroadcastSummary get() {
        return get(null);
    }
    /**
     * Read a broadcast of any Channel as its summary: its Channel, lifecycle and figures, without its content, which `/&lt;channel&gt;-broadcasts/{broadcastId}` answers. The answer&apos;s `ETag` is its Revision
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link BroadcastSummary}
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public BroadcastSummary get(@jakarta.annotation.Nullable final java.util.function.Consumer<GetRequestConfiguration> requestConfiguration) {
        final RequestInformation requestInfo = toGetRequestInformation(requestConfiguration);
        final HashMap<String, ParsableFactory<? extends Parsable>> errorMapping = new HashMap<String, ParsableFactory<? extends Parsable>>();
        errorMapping.put("429", ProblemDetails::createFromDiscriminatorValue);
        errorMapping.put("XXX", ProblemDetails::createFromDiscriminatorValue);
        return this.requestAdapter.send(requestInfo, errorMapping, BroadcastSummary::createFromDiscriminatorValue);
    }
    /**
     * Read a broadcast of any Channel as its summary: its Channel, lifecycle and figures, without its content, which `/&lt;channel&gt;-broadcasts/{broadcastId}` answers. The answer&apos;s `ETag` is its Revision
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toGetRequestInformation() {
        return toGetRequestInformation(null);
    }
    /**
     * Read a broadcast of any Channel as its summary: its Channel, lifecycle and figures, without its content, which `/&lt;channel&gt;-broadcasts/{broadcastId}` answers. The answer&apos;s `ETag` is its Revision
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toGetRequestInformation(@jakarta.annotation.Nullable final java.util.function.Consumer<GetRequestConfiguration> requestConfiguration) {
        final RequestInformation requestInfo = new RequestInformation(HttpMethod.GET, urlTemplate, pathParameters);
        requestInfo.configure(requestConfiguration, GetRequestConfiguration::new);
        requestInfo.headers.tryAdd("Accept", "application/json");
        return requestInfo;
    }
    /**
     * Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
     * @param rawUrl The raw URL to use for the request builder.
     * @return a {@link WithBroadcastItemRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public WithBroadcastItemRequestBuilder withUrl(@jakarta.annotation.Nonnull final String rawUrl) {
        Objects.requireNonNull(rawUrl);
        return new WithBroadcastItemRequestBuilder(rawUrl, requestAdapter);
    }
    /**
     * Configuration for the request such as headers, query parameters, and middleware options.
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public class GetRequestConfiguration extends BaseRequestConfiguration {
    }
}
