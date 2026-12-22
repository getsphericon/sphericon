package com.sphericon.generated.customfields.item.unreadcount;

import com.microsoft.kiota.BaseRequestBuilder;
import com.microsoft.kiota.BaseRequestConfiguration;
import com.microsoft.kiota.HttpMethod;
import com.microsoft.kiota.QueryParameters;
import com.microsoft.kiota.RequestAdapter;
import com.microsoft.kiota.RequestInformation;
import com.microsoft.kiota.RequestOption;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParsableFactory;
import com.sphericon.generated.models.CustomFieldType;
import com.sphericon.generated.models.CustomFieldUnreadCount;
import com.sphericon.generated.models.ProblemDetails;
import java.util.Collection;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * Builds and executes requests for operations under /custom-fields/{customFieldId}/unread-count
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class UnreadCountRequestBuilder extends BaseRequestBuilder {
    /**
     * Instantiates a new {@link UnreadCountRequestBuilder} and sets the default values.
     * @param pathParameters Path parameters for the request
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public UnreadCountRequestBuilder(@jakarta.annotation.Nonnull final HashMap<String, Object> pathParameters, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/custom-fields/{customFieldId}/unread-count?type={type}", pathParameters);
    }
    /**
     * Instantiates a new {@link UnreadCountRequestBuilder} and sets the default values.
     * @param rawUrl The raw URL to use for the request builder.
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public UnreadCountRequestBuilder(@jakarta.annotation.Nonnull final String rawUrl, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/custom-fields/{customFieldId}/unread-count?type={type}", rawUrl);
    }
    /**
     * Count the Contacts whose stored value for the field a candidate type does not read: what a retype to it leaves out of the field&apos;s tests. Reads only.
     * @return a {@link CustomFieldUnreadCount}
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public CustomFieldUnreadCount get() {
        return get(null);
    }
    /**
     * Count the Contacts whose stored value for the field a candidate type does not read: what a retype to it leaves out of the field&apos;s tests. Reads only.
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link CustomFieldUnreadCount}
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public CustomFieldUnreadCount get(@jakarta.annotation.Nullable final java.util.function.Consumer<GetRequestConfiguration> requestConfiguration) {
        final RequestInformation requestInfo = toGetRequestInformation(requestConfiguration);
        final HashMap<String, ParsableFactory<? extends Parsable>> errorMapping = new HashMap<String, ParsableFactory<? extends Parsable>>();
        errorMapping.put("429", ProblemDetails::createFromDiscriminatorValue);
        errorMapping.put("XXX", ProblemDetails::createFromDiscriminatorValue);
        return this.requestAdapter.send(requestInfo, errorMapping, CustomFieldUnreadCount::createFromDiscriminatorValue);
    }
    /**
     * Count the Contacts whose stored value for the field a candidate type does not read: what a retype to it leaves out of the field&apos;s tests. Reads only.
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toGetRequestInformation() {
        return toGetRequestInformation(null);
    }
    /**
     * Count the Contacts whose stored value for the field a candidate type does not read: what a retype to it leaves out of the field&apos;s tests. Reads only.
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
     * @return a {@link UnreadCountRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public UnreadCountRequestBuilder withUrl(@jakarta.annotation.Nonnull final String rawUrl) {
        Objects.requireNonNull(rawUrl);
        return new UnreadCountRequestBuilder(rawUrl, requestAdapter);
    }
    /**
     * Count the Contacts whose stored value for the field a candidate type does not read: what a retype to it leaves out of the field&apos;s tests. Reads only.
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public class GetQueryParameters implements QueryParameters {
        /**
         * The candidate type
         */
        @jakarta.annotation.Nullable
        public CustomFieldType type;
        /**
         * Extracts the query parameters into a map for the URI template parsing.
         * @return a {@link Map<String, Object>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, Object> toQueryParameters() {
            final Map<String, Object> allQueryParams = new HashMap();
            allQueryParams.put("type", type);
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
