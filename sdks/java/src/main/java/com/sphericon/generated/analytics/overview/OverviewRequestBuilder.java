package com.sphericon.generated.analytics.overview;

import com.microsoft.kiota.BaseRequestBuilder;
import com.microsoft.kiota.BaseRequestConfiguration;
import com.microsoft.kiota.HttpMethod;
import com.microsoft.kiota.QueryParameters;
import com.microsoft.kiota.RequestAdapter;
import com.microsoft.kiota.RequestInformation;
import com.microsoft.kiota.RequestOption;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParsableFactory;
import com.sphericon.generated.models.AnalyticsInterval;
import com.sphericon.generated.models.AnalyticsOverviewResource;
import com.sphericon.generated.models.ProblemDetails;
import java.time.LocalDate;
import java.util.Collection;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * Builds and executes requests for operations under /analytics/overview
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class OverviewRequestBuilder extends BaseRequestBuilder {
    /**
     * Instantiates a new {@link OverviewRequestBuilder} and sets the default values.
     * @param pathParameters Path parameters for the request
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public OverviewRequestBuilder(@jakarta.annotation.Nonnull final HashMap<String, Object> pathParameters, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/analytics/overview{?from,interval,to}", pathParameters);
    }
    /**
     * Instantiates a new {@link OverviewRequestBuilder} and sets the default values.
     * @param rawUrl The raw URL to use for the request builder.
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public OverviewRequestBuilder(@jakarta.annotation.Nonnull final String rawUrl, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/analytics/overview{?from,interval,to}", rawUrl);
    }
    /**
     * Read how the Workspace did over a period and over as many days just before it: Contacts,revenue, and for each Channel what was sent, opened, clicked, lost and earned. Without dates itis the last 30 days, today included. Never add up or average a rate of two Channels, and tell`revenue`, all the sales, from `attributedRevenue`, the ones messages led to. To compare calendarmonths, ask once for all of them with `interval=month`. Needs the analytics:read scope.
     * @return a {@link AnalyticsOverviewResource}
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public AnalyticsOverviewResource get() {
        return get(null);
    }
    /**
     * Read how the Workspace did over a period and over as many days just before it: Contacts,revenue, and for each Channel what was sent, opened, clicked, lost and earned. Without dates itis the last 30 days, today included. Never add up or average a rate of two Channels, and tell`revenue`, all the sales, from `attributedRevenue`, the ones messages led to. To compare calendarmonths, ask once for all of them with `interval=month`. Needs the analytics:read scope.
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link AnalyticsOverviewResource}
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public AnalyticsOverviewResource get(@jakarta.annotation.Nullable final java.util.function.Consumer<GetRequestConfiguration> requestConfiguration) {
        final RequestInformation requestInfo = toGetRequestInformation(requestConfiguration);
        final HashMap<String, ParsableFactory<? extends Parsable>> errorMapping = new HashMap<String, ParsableFactory<? extends Parsable>>();
        errorMapping.put("429", ProblemDetails::createFromDiscriminatorValue);
        errorMapping.put("XXX", ProblemDetails::createFromDiscriminatorValue);
        return this.requestAdapter.send(requestInfo, errorMapping, AnalyticsOverviewResource::createFromDiscriminatorValue);
    }
    /**
     * Read how the Workspace did over a period and over as many days just before it: Contacts,revenue, and for each Channel what was sent, opened, clicked, lost and earned. Without dates itis the last 30 days, today included. Never add up or average a rate of two Channels, and tell`revenue`, all the sales, from `attributedRevenue`, the ones messages led to. To compare calendarmonths, ask once for all of them with `interval=month`. Needs the analytics:read scope.
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toGetRequestInformation() {
        return toGetRequestInformation(null);
    }
    /**
     * Read how the Workspace did over a period and over as many days just before it: Contacts,revenue, and for each Channel what was sent, opened, clicked, lost and earned. Without dates itis the last 30 days, today included. Never add up or average a rate of two Channels, and tell`revenue`, all the sales, from `attributedRevenue`, the ones messages led to. To compare calendarmonths, ask once for all of them with `interval=month`. Needs the analytics:read scope.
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
     * Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
     * @param rawUrl The raw URL to use for the request builder.
     * @return a {@link OverviewRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public OverviewRequestBuilder withUrl(@jakarta.annotation.Nonnull final String rawUrl) {
        Objects.requireNonNull(rawUrl);
        return new OverviewRequestBuilder(rawUrl, requestAdapter);
    }
    /**
     * Read how the Workspace did over a period and over as many days just before it: Contacts,revenue, and for each Channel what was sent, opened, clicked, lost and earned. Without dates itis the last 30 days, today included. Never add up or average a rate of two Channels, and tell`revenue`, all the sales, from `attributedRevenue`, the ones messages led to. To compare calendarmonths, ask once for all of them with `interval=month`. Needs the analytics:read scope.
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public class GetQueryParameters implements QueryParameters {
        /**
         * The first Report day, a date in the Workspace time zone. Without it, the 30 days that end on `to`.
         */
        @jakarta.annotation.Nullable
        public LocalDate from;
        /**
         * Adds `series`, the same figures by day (a period of at most 92 days), week or month. The first and the last may be cut by the period.
         */
        @jakarta.annotation.Nullable
        public AnalyticsInterval interval;
        /**
         * The last Report day, included, at most 366 days from `from`. Not after today, and today without it.
         */
        @jakarta.annotation.Nullable
        public LocalDate to;
        /**
         * Extracts the query parameters into a map for the URI template parsing.
         * @return a {@link Map<String, Object>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, Object> toQueryParameters() {
            final Map<String, Object> allQueryParams = new HashMap();
            allQueryParams.put("interval", interval);
            allQueryParams.put("from", from);
            allQueryParams.put("to", to);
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
}
