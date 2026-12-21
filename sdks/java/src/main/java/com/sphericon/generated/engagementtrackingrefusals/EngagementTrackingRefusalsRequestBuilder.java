package com.sphericon.generated.engagementtrackingrefusals;

import com.microsoft.kiota.BaseRequestBuilder;
import com.microsoft.kiota.BaseRequestConfiguration;
import com.microsoft.kiota.HttpMethod;
import com.microsoft.kiota.RequestAdapter;
import com.microsoft.kiota.RequestInformation;
import com.microsoft.kiota.RequestOption;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParsableFactory;
import com.sphericon.generated.models.ProblemDetails;
import com.sphericon.generated.models.RecordedEngagementTrackingConsent;
import com.sphericon.generated.models.RecordEngagementTrackingInput;
import java.util.Collection;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * Builds and executes requests for operations under /engagement-tracking-refusals
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class EngagementTrackingRefusalsRequestBuilder extends BaseRequestBuilder {
    /**
     * Instantiates a new {@link EngagementTrackingRefusalsRequestBuilder} and sets the default values.
     * @param pathParameters Path parameters for the request
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public EngagementTrackingRefusalsRequestBuilder(@jakarta.annotation.Nonnull final HashMap<String, Object> pathParameters, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/engagement-tracking-refusals", pathParameters);
    }
    /**
     * Instantiates a new {@link EngagementTrackingRefusalsRequestBuilder} and sets the default values.
     * @param rawUrl The raw URL to use for the request builder.
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public EngagementTrackingRefusalsRequestBuilder(@jakarta.annotation.Nonnull final String rawUrl, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/engagement-tracking-refusals", rawUrl);
    }
    /**
     * Record that a destination refused to have its opens and clicks tracked, as an `imported`consent collected outside sphericon. A refusal always applies, and is kept in the immutable`&lt;channel&gt;.engagement_tracking_denied` event. An observation that occurred before the consentstanding changes nothing and is answered as `superseded`; of two of the same moment therefusal wins.
     * @param body An Engagement tracking consent the customer collected for a Destination (ADR 0120), recorded as `imported`: a grant or a refusal, by the operation it is sent to
     * @return a {@link RecordedEngagementTrackingConsent}
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public RecordedEngagementTrackingConsent post(@jakarta.annotation.Nonnull final RecordEngagementTrackingInput body) {
        return post(body, null);
    }
    /**
     * Record that a destination refused to have its opens and clicks tracked, as an `imported`consent collected outside sphericon. A refusal always applies, and is kept in the immutable`&lt;channel&gt;.engagement_tracking_denied` event. An observation that occurred before the consentstanding changes nothing and is answered as `superseded`; of two of the same moment therefusal wins.
     * @param body An Engagement tracking consent the customer collected for a Destination (ADR 0120), recorded as `imported`: a grant or a refusal, by the operation it is sent to
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link RecordedEngagementTrackingConsent}
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public RecordedEngagementTrackingConsent post(@jakarta.annotation.Nonnull final RecordEngagementTrackingInput body, @jakarta.annotation.Nullable final java.util.function.Consumer<PostRequestConfiguration> requestConfiguration) {
        Objects.requireNonNull(body);
        final RequestInformation requestInfo = toPostRequestInformation(body, requestConfiguration);
        final HashMap<String, ParsableFactory<? extends Parsable>> errorMapping = new HashMap<String, ParsableFactory<? extends Parsable>>();
        errorMapping.put("429", ProblemDetails::createFromDiscriminatorValue);
        errorMapping.put("XXX", ProblemDetails::createFromDiscriminatorValue);
        return this.requestAdapter.send(requestInfo, errorMapping, RecordedEngagementTrackingConsent::createFromDiscriminatorValue);
    }
    /**
     * Record that a destination refused to have its opens and clicks tracked, as an `imported`consent collected outside sphericon. A refusal always applies, and is kept in the immutable`&lt;channel&gt;.engagement_tracking_denied` event. An observation that occurred before the consentstanding changes nothing and is answered as `superseded`; of two of the same moment therefusal wins.
     * @param body An Engagement tracking consent the customer collected for a Destination (ADR 0120), recorded as `imported`: a grant or a refusal, by the operation it is sent to
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toPostRequestInformation(@jakarta.annotation.Nonnull final RecordEngagementTrackingInput body) {
        return toPostRequestInformation(body, null);
    }
    /**
     * Record that a destination refused to have its opens and clicks tracked, as an `imported`consent collected outside sphericon. A refusal always applies, and is kept in the immutable`&lt;channel&gt;.engagement_tracking_denied` event. An observation that occurred before the consentstanding changes nothing and is answered as `superseded`; of two of the same moment therefusal wins.
     * @param body An Engagement tracking consent the customer collected for a Destination (ADR 0120), recorded as `imported`: a grant or a refusal, by the operation it is sent to
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toPostRequestInformation(@jakarta.annotation.Nonnull final RecordEngagementTrackingInput body, @jakarta.annotation.Nullable final java.util.function.Consumer<PostRequestConfiguration> requestConfiguration) {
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
     * @return a {@link EngagementTrackingRefusalsRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public EngagementTrackingRefusalsRequestBuilder withUrl(@jakarta.annotation.Nonnull final String rawUrl) {
        Objects.requireNonNull(rawUrl);
        return new EngagementTrackingRefusalsRequestBuilder(rawUrl, requestAdapter);
    }
    /**
     * Configuration for the request such as headers, query parameters, and middleware options.
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public class PostRequestConfiguration extends BaseRequestConfiguration {
    }
}
