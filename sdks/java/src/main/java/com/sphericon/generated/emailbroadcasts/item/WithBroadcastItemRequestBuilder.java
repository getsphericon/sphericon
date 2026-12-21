package com.sphericon.generated.emailbroadcasts.item;

import com.microsoft.kiota.BaseRequestBuilder;
import com.microsoft.kiota.BaseRequestConfiguration;
import com.microsoft.kiota.HttpMethod;
import com.microsoft.kiota.RequestAdapter;
import com.microsoft.kiota.RequestInformation;
import com.microsoft.kiota.RequestOption;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParsableFactory;
import com.sphericon.generated.emailbroadcasts.item.archive.ArchiveRequestBuilder;
import com.sphericon.generated.emailbroadcasts.item.cancel.CancelRequestBuilder;
import com.sphericon.generated.emailbroadcasts.item.report.ReportRequestBuilder;
import com.sphericon.generated.emailbroadcasts.item.review.ReviewRequestBuilder;
import com.sphericon.generated.emailbroadcasts.item.schedule.ScheduleRequestBuilder;
import com.sphericon.generated.emailbroadcasts.item.segment.SegmentRequestBuilder;
import com.sphericon.generated.emailbroadcasts.item.testsend.TestSendRequestBuilder;
import com.sphericon.generated.emailbroadcasts.item.unarchive.UnarchiveRequestBuilder;
import com.sphericon.generated.emailbroadcasts.item.unschedule.UnscheduleRequestBuilder;
import com.sphericon.generated.models.EmailBroadcastResource;
import com.sphericon.generated.models.ProblemDetails;
import com.sphericon.generated.models.UpdateEmailBroadcastInput;
import java.util.Collection;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * Builds and executes requests for operations under /email-broadcasts/{broadcastId}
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
     * The testSend property
     * @return a {@link TestSendRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public TestSendRequestBuilder testSend() {
        return new TestSendRequestBuilder(pathParameters, requestAdapter);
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
        super(requestAdapter, "{+baseurl}/email-broadcasts/{broadcastId}", pathParameters);
    }
    /**
     * Instantiates a new {@link WithBroadcastItemRequestBuilder} and sets the default values.
     * @param rawUrl The raw URL to use for the request builder.
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public WithBroadcastItemRequestBuilder(@jakarta.annotation.Nonnull final String rawUrl, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/email-broadcasts/{broadcastId}", rawUrl);
    }
    /**
     * Read an email broadcast with its content. The answer&apos;s `ETag` is its Revision
     * @return a {@link EmailBroadcastResource}
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public EmailBroadcastResource get() {
        return get(null);
    }
    /**
     * Read an email broadcast with its content. The answer&apos;s `ETag` is its Revision
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link EmailBroadcastResource}
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public EmailBroadcastResource get(@jakarta.annotation.Nullable final java.util.function.Consumer<GetRequestConfiguration> requestConfiguration) {
        final RequestInformation requestInfo = toGetRequestInformation(requestConfiguration);
        final HashMap<String, ParsableFactory<? extends Parsable>> errorMapping = new HashMap<String, ParsableFactory<? extends Parsable>>();
        errorMapping.put("429", ProblemDetails::createFromDiscriminatorValue);
        errorMapping.put("XXX", ProblemDetails::createFromDiscriminatorValue);
        return this.requestAdapter.send(requestInfo, errorMapping, EmailBroadcastResource::createFromDiscriminatorValue);
    }
    /**
     * Update a draft email broadcast by JSON Merge Patch (RFC 7396): a field the body leaves out keeps its value and `null` clears it. Requires `If-Match`. An archived broadcast is a 409, and so is one past draft. The answer&apos;s `ETag` is the new Revision
     * @param body Request body for updating a draft email broadcast
     * @return a {@link EmailBroadcastResource}
     * @throws ProblemDetails When receiving a 412 status code
     * @throws ProblemDetails When receiving a 428 status code
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public EmailBroadcastResource patch(@jakarta.annotation.Nonnull final UpdateEmailBroadcastInput body) {
        return patch(body, null);
    }
    /**
     * Update a draft email broadcast by JSON Merge Patch (RFC 7396): a field the body leaves out keeps its value and `null` clears it. Requires `If-Match`. An archived broadcast is a 409, and so is one past draft. The answer&apos;s `ETag` is the new Revision
     * @param body Request body for updating a draft email broadcast
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link EmailBroadcastResource}
     * @throws ProblemDetails When receiving a 412 status code
     * @throws ProblemDetails When receiving a 428 status code
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public EmailBroadcastResource patch(@jakarta.annotation.Nonnull final UpdateEmailBroadcastInput body, @jakarta.annotation.Nullable final java.util.function.Consumer<PatchRequestConfiguration> requestConfiguration) {
        Objects.requireNonNull(body);
        final RequestInformation requestInfo = toPatchRequestInformation(body, requestConfiguration);
        final HashMap<String, ParsableFactory<? extends Parsable>> errorMapping = new HashMap<String, ParsableFactory<? extends Parsable>>();
        errorMapping.put("412", ProblemDetails::createFromDiscriminatorValue);
        errorMapping.put("428", ProblemDetails::createFromDiscriminatorValue);
        errorMapping.put("429", ProblemDetails::createFromDiscriminatorValue);
        errorMapping.put("XXX", ProblemDetails::createFromDiscriminatorValue);
        return this.requestAdapter.send(requestInfo, errorMapping, EmailBroadcastResource::createFromDiscriminatorValue);
    }
    /**
     * Read an email broadcast with its content. The answer&apos;s `ETag` is its Revision
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toGetRequestInformation() {
        return toGetRequestInformation(null);
    }
    /**
     * Read an email broadcast with its content. The answer&apos;s `ETag` is its Revision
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
     * Update a draft email broadcast by JSON Merge Patch (RFC 7396): a field the body leaves out keeps its value and `null` clears it. Requires `If-Match`. An archived broadcast is a 409, and so is one past draft. The answer&apos;s `ETag` is the new Revision
     * @param body Request body for updating a draft email broadcast
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toPatchRequestInformation(@jakarta.annotation.Nonnull final UpdateEmailBroadcastInput body) {
        return toPatchRequestInformation(body, null);
    }
    /**
     * Update a draft email broadcast by JSON Merge Patch (RFC 7396): a field the body leaves out keeps its value and `null` clears it. Requires `If-Match`. An archived broadcast is a 409, and so is one past draft. The answer&apos;s `ETag` is the new Revision
     * @param body Request body for updating a draft email broadcast
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toPatchRequestInformation(@jakarta.annotation.Nonnull final UpdateEmailBroadcastInput body, @jakarta.annotation.Nullable final java.util.function.Consumer<PatchRequestConfiguration> requestConfiguration) {
        Objects.requireNonNull(body);
        final RequestInformation requestInfo = new RequestInformation(HttpMethod.PATCH, urlTemplate, pathParameters);
        requestInfo.configure(requestConfiguration, PatchRequestConfiguration::new);
        requestInfo.headers.tryAdd("Accept", "application/json");
        requestInfo.setContentFromParsable(requestAdapter, "application/merge-patch+json", body);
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
    /**
     * Configuration for the request such as headers, query parameters, and middleware options.
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public class PatchRequestConfiguration extends BaseRequestConfiguration {
    }
}
