package com.sphericon.generated.engagementtrackingconsents;

import com.microsoft.kiota.BaseRequestBuilder;
import com.microsoft.kiota.BaseRequestConfiguration;
import com.microsoft.kiota.HttpMethod;
import com.microsoft.kiota.QueryParameters;
import com.microsoft.kiota.RequestAdapter;
import com.microsoft.kiota.RequestInformation;
import com.microsoft.kiota.RequestOption;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParsableFactory;
import com.sphericon.generated.engagementtrackingconsents.item.WithEngagementTrackingConsentItemRequestBuilder;
import com.sphericon.generated.models.EngagementTrackingConsentList;
import com.sphericon.generated.models.ProblemDetails;
import com.sphericon.generated.models.RecordedEngagementTrackingConsent;
import com.sphericon.generated.models.RecordEngagementTrackingInput;
import java.util.Collection;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * Builds and executes requests for operations under /engagement-tracking-consents
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class EngagementTrackingConsentsRequestBuilder extends BaseRequestBuilder {
    /**
     * Gets an item from the com.sphericon.generated.engagementTrackingConsents.item collection
     * @param engagementTrackingConsentId The id of the engagement tracking consent
     * @return a {@link WithEngagementTrackingConsentItemRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public WithEngagementTrackingConsentItemRequestBuilder byEngagementTrackingConsentId(@jakarta.annotation.Nonnull final String engagementTrackingConsentId) {
        Objects.requireNonNull(engagementTrackingConsentId);
        final HashMap<String, Object> urlTplParams = new HashMap<String, Object>(this.pathParameters);
        urlTplParams.put("engagementTrackingConsentId", engagementTrackingConsentId);
        return new WithEngagementTrackingConsentItemRequestBuilder(urlTplParams, requestAdapter);
    }
    /**
     * Instantiates a new {@link EngagementTrackingConsentsRequestBuilder} and sets the default values.
     * @param pathParameters Path parameters for the request
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public EngagementTrackingConsentsRequestBuilder(@jakarta.annotation.Nonnull final HashMap<String, Object> pathParameters, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/engagement-tracking-consents{?cursor,limit}", pathParameters);
    }
    /**
     * Instantiates a new {@link EngagementTrackingConsentsRequestBuilder} and sets the default values.
     * @param rawUrl The raw URL to use for the request builder.
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public EngagementTrackingConsentsRequestBuilder(@jakarta.annotation.Nonnull final String rawUrl, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/engagement-tracking-consents{?cursor,limit}", rawUrl);
    }
    /**
     * List the Engagement tracking consents that are recorded, a page at a time. The list has no address filter: an address is looked up with `POST /destinations/lookup`.
     * @return a {@link EngagementTrackingConsentList}
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public EngagementTrackingConsentList get() {
        return get(null);
    }
    /**
     * List the Engagement tracking consents that are recorded, a page at a time. The list has no address filter: an address is looked up with `POST /destinations/lookup`.
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link EngagementTrackingConsentList}
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public EngagementTrackingConsentList get(@jakarta.annotation.Nullable final java.util.function.Consumer<GetRequestConfiguration> requestConfiguration) {
        final RequestInformation requestInfo = toGetRequestInformation(requestConfiguration);
        final HashMap<String, ParsableFactory<? extends Parsable>> errorMapping = new HashMap<String, ParsableFactory<? extends Parsable>>();
        errorMapping.put("XXX", ProblemDetails::createFromDiscriminatorValue);
        return this.requestAdapter.send(requestInfo, errorMapping, EngagementTrackingConsentList::createFromDiscriminatorValue);
    }
    /**
     * Record whether a destination agreed to have its opens and clicks tracked, as an `imported`consent collected outside sphericon (a consent banner, an account setting). A `denied` alwaysapplies, and is kept in the immutable `&lt;channel&gt;.engagement_tracking_denied` event; a `granted`is kept in `&lt;channel&gt;.engagement_tracking_granted` and is refused with a conflict over a standing`denied`: only the person can lift a refusal. An observation that occurred before the consentstanding changes nothing and is answered as `superseded`; of two of the same moment therefusal wins.
     * @param body An Engagement tracking consent the customer collected for a Destination (ADR 0120), recorded as `imported`
     * @return a {@link RecordedEngagementTrackingConsent}
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public RecordedEngagementTrackingConsent post(@jakarta.annotation.Nonnull final RecordEngagementTrackingInput body) {
        return post(body, null);
    }
    /**
     * Record whether a destination agreed to have its opens and clicks tracked, as an `imported`consent collected outside sphericon (a consent banner, an account setting). A `denied` alwaysapplies, and is kept in the immutable `&lt;channel&gt;.engagement_tracking_denied` event; a `granted`is kept in `&lt;channel&gt;.engagement_tracking_granted` and is refused with a conflict over a standing`denied`: only the person can lift a refusal. An observation that occurred before the consentstanding changes nothing and is answered as `superseded`; of two of the same moment therefusal wins.
     * @param body An Engagement tracking consent the customer collected for a Destination (ADR 0120), recorded as `imported`
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link RecordedEngagementTrackingConsent}
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public RecordedEngagementTrackingConsent post(@jakarta.annotation.Nonnull final RecordEngagementTrackingInput body, @jakarta.annotation.Nullable final java.util.function.Consumer<PostRequestConfiguration> requestConfiguration) {
        Objects.requireNonNull(body);
        final RequestInformation requestInfo = toPostRequestInformation(body, requestConfiguration);
        final HashMap<String, ParsableFactory<? extends Parsable>> errorMapping = new HashMap<String, ParsableFactory<? extends Parsable>>();
        errorMapping.put("XXX", ProblemDetails::createFromDiscriminatorValue);
        return this.requestAdapter.send(requestInfo, errorMapping, RecordedEngagementTrackingConsent::createFromDiscriminatorValue);
    }
    /**
     * List the Engagement tracking consents that are recorded, a page at a time. The list has no address filter: an address is looked up with `POST /destinations/lookup`.
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toGetRequestInformation() {
        return toGetRequestInformation(null);
    }
    /**
     * List the Engagement tracking consents that are recorded, a page at a time. The list has no address filter: an address is looked up with `POST /destinations/lookup`.
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toGetRequestInformation(@jakarta.annotation.Nullable final java.util.function.Consumer<GetRequestConfiguration> requestConfiguration) {
        final RequestInformation requestInfo = new RequestInformation(HttpMethod.GET, urlTemplate, pathParameters);
        requestInfo.configure(requestConfiguration, GetRequestConfiguration::new, x -> x.queryParameters);
        requestInfo.headers.tryAdd("Accept", "application/json");
        return requestInfo;
    }
    /**
     * Record whether a destination agreed to have its opens and clicks tracked, as an `imported`consent collected outside sphericon (a consent banner, an account setting). A `denied` alwaysapplies, and is kept in the immutable `&lt;channel&gt;.engagement_tracking_denied` event; a `granted`is kept in `&lt;channel&gt;.engagement_tracking_granted` and is refused with a conflict over a standing`denied`: only the person can lift a refusal. An observation that occurred before the consentstanding changes nothing and is answered as `superseded`; of two of the same moment therefusal wins.
     * @param body An Engagement tracking consent the customer collected for a Destination (ADR 0120), recorded as `imported`
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toPostRequestInformation(@jakarta.annotation.Nonnull final RecordEngagementTrackingInput body) {
        return toPostRequestInformation(body, null);
    }
    /**
     * Record whether a destination agreed to have its opens and clicks tracked, as an `imported`consent collected outside sphericon (a consent banner, an account setting). A `denied` alwaysapplies, and is kept in the immutable `&lt;channel&gt;.engagement_tracking_denied` event; a `granted`is kept in `&lt;channel&gt;.engagement_tracking_granted` and is refused with a conflict over a standing`denied`: only the person can lift a refusal. An observation that occurred before the consentstanding changes nothing and is answered as `superseded`; of two of the same moment therefusal wins.
     * @param body An Engagement tracking consent the customer collected for a Destination (ADR 0120), recorded as `imported`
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
     * @return a {@link EngagementTrackingConsentsRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public EngagementTrackingConsentsRequestBuilder withUrl(@jakarta.annotation.Nonnull final String rawUrl) {
        Objects.requireNonNull(rawUrl);
        return new EngagementTrackingConsentsRequestBuilder(rawUrl, requestAdapter);
    }
    /**
     * List the Engagement tracking consents that are recorded, a page at a time. The list has no address filter: an address is looked up with `POST /destinations/lookup`.
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public class GetQueryParameters implements QueryParameters {
        /**
         * The `nextCursor` of the page before, opaque; absent for the first page
         */
        @jakarta.annotation.Nullable
        public String cursor;
        /**
         * Most items on the page: 25 when absent, at most 100; a larger limit is refused
         */
        @jakarta.annotation.Nullable
        public Integer limit;
        /**
         * Extracts the query parameters into a map for the URI template parsing.
         * @return a {@link Map<String, Object>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, Object> toQueryParameters() {
            final Map<String, Object> allQueryParams = new HashMap();
            allQueryParams.put("cursor", cursor);
            allQueryParams.put("limit", limit);
            return allQueryParams;
        }
    }
    /**
     * Configuration for the request such as headers, query parameters, and middleware options.
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public class GetRequestConfiguration extends BaseRequestConfiguration {
        /**
         * Request query parameters
         */
        @jakarta.annotation.Nullable
        public GetQueryParameters queryParameters = new GetQueryParameters();
    }
    /**
     * Configuration for the request such as headers, query parameters, and middleware options.
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public class PostRequestConfiguration extends BaseRequestConfiguration {
    }
}
